package assets

import (
	"sync/atomic"

	"github.com/SyntaxNyah/AsyncAO/internal/media"
)

const (
	// audioChanCap bounds the raw-audio handoff to the audio system.
	audioChanCap = 64
	// warningChanCap bounds missing-asset warnings; these may be dropped, results may not.
	warningChanCap = 32
	// musicFailChanCap bounds music-fetch-failure notices, which may drop; sprite failures never report here.
	musicFailChanCap = 8
)

// DecodedAsset is what the render thread gets: decoded frames, or the error that ended the attempt.
type DecodedAsset struct {
	URL   string
	Base  string
	Type  AssetType
	Asset *Decoded
	Err   error
	// FromPack marks bytes from the player's folders; Base is still the server's URL, so never MarkFailed(Base) on
	// them, or a corrupt local file takes the server's good copy offline.
	FromPack bool
}

// Delivery is one decoded page for the render thread, and the request it belongs to.
type Delivery struct {
	DecodedAsset
	asset *media.Asset
	final bool
}

// AudioAsset is what the audio system gets: raw bytes that SDL_mixer decodes.
type AudioAsset struct {
	URL  string
	Base string
	Type AssetType
	Data []byte
	// Stream is a music track, opened where it lies or still downloading, in place of Data; the receiver closes it.
	Stream media.Stream
	// FromPack is as on DecodedAsset; audio skips the upload pump, so the audio loader quarantines itself.
	FromPack bool
}

// Warning reports an asset that was found nowhere.
type Warning struct {
	Base string
	Type AssetType
}

// MusicFailure reports a transient music-fetch failure, never a 404, so the jukebox can say a track did not load.
type MusicFailure struct {
	URL string
	Err error
}

// Results hands what was asked for to the render thread and the audio system, and reports what could not be had.
type Results struct {
	// wake gets a parked frame loop to look; it runs on workers.
	wake          func()
	audio         chan AudioAsset
	warnings      chan Warning
	musicFailures chan MusicFailure
	// media is set by start before anything is asked.
	media    *media.Manager
	uploaded atomic.Int64
	missing  atomic.Int64
	failed   atomic.Int64
}

// NewResults runs wake after each result from any goroutine, so it must be cheap and never block; nil does nothing.
func NewResults(wake func()) *Results {
	if wake == nil {
		wake = func() {}
	}
	return &Results{
		wake:          wake,
		audio:         make(chan AudioAsset, audioChanCap),
		warnings:      make(chan Warning, warningChanCap),
		musicFailures: make(chan MusicFailure, musicFailChanCap),
	}
}

func (r *Results) start(m *media.Manager) { r.media = m }

// Wake gets a parked frame loop to look for results; safe from any goroutine.
func (r *Results) Wake() { r.wake() }

// Take hands the render thread every decoded page waiting, in order; it calls Done on each once through.
func (r *Results) Take(use func(Delivery)) {
	r.media.TakeResults(func(a *media.Asset, v any, final bool) {
		d, ok := v.(DecodedAsset)
		if !ok {
			// Only images need the render thread; anything else is finished here so its claim is freed.
			r.Done(Delivery{asset: a, final: final})
			return
		}
		use(Delivery{DecodedAsset: d, asset: a, final: final})
	})
}

// Done tells the media system the render thread is through with d: the final page finishes its request and forgets it,
// so an evicted texture can ask again.
func (r *Results) Done(d Delivery) {
	if !d.final {
		return
	}
	r.media.Finish(d.asset, nil)
	r.media.ForgetAsset(d.asset)
}

// Audio is the channel the audio system drains for SDL_mixer loads.
func (r *Results) Audio() <-chan AudioAsset { return r.audio }

// Warnings is the channel the interface drains for missing-asset banners.
func (r *Results) Warnings() <-chan Warning { return r.warnings }

// MusicFailures is the channel of transient music-fetch failures, drained on the render thread.
func (r *Results) MusicFailures() <-chan MusicFailure { return r.musicFailures }

// Uploaded counts the asks answered by a texture already uploaded.
func (r *Results) Uploaded() int64 { return r.uploaded.Load() }

// Missing counts the assets found nowhere this session.
func (r *Results) Missing() int64 { return r.missing.Load() }

// Failed counts requests that ended in a fetch failure rather than a missing file.
func (r *Results) Failed() int64 { return r.failed.Load() }

// Warn raises the missing-asset warning, which may be dropped under flood: for an asset found nowhere, or one whose
// bytes decode to nothing, which can't load either.
func (r *Results) Warn(base string, t AssetType) {
	select {
	case r.warnings <- Warning{Base: base, Type: t}:
	default:
	}
}

// missingAgain is Config.MissingAgain: asked again inside its missing time costs no request, and the warning still
// fires, unless it was speculative and nobody asked for it.
func (r *Results) missingAgain(a *media.Asset) {
	if k := a.Key(); k.Kind != media.KindRaw && !a.Quiet() {
		r.Warn(k.Path, AssetType(k.Tag))
	}
}

// finished is Config.Finished; it runs on the media system's goroutine, so nothing in it may block.
func (r *Results) finished(a *media.Asset) {
	k := a.Key()
	t := AssetType(k.Tag)
	switch a.State() {
	case media.Missing:
		if k.Kind == media.KindRaw {
			return
		}
		r.missing.Add(1)
		if !a.Quiet() {
			r.Warn(k.Path, t)
		}
	case media.Failed:
		if k.Kind == media.KindRaw {
			return
		}
		if t == AssetTypeMusic {
			r.musicFailed(k.Path, a.Err())
		}
		// Counted, never shown as a broken asset: the bytes were never seen, so the next ask tries again.
		r.failed.Add(1)
	default:
		// Delivered: from here T1 answers, and an evicted texture has to be able to ask again.
		r.media.ForgetAsset(a)
		if st, ok := a.Result().(media.Stream); ok {
			r.sendStream(k, t, st)
		}
	}
}

// musicFailed may drop: an extra signal, not a result.
func (r *Results) musicFailed(url string, err error) {
	select {
	case r.musicFailures <- MusicFailure{URL: url, Err: err}:
		r.wake()
	default:
	}
}

// sendStream hands a music track to the audio side; with the hand-off full, the track is closed and dropped.
func (r *Results) sendStream(k media.Key, t AssetType, st media.Stream) {
	select {
	case r.audio <- AudioAsset{URL: k.Path, Base: k.Path, Type: t, Stream: st}:
		r.wake()
	default:
		st.Close()
	}
}
