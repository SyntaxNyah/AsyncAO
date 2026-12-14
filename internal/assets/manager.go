package assets

import (
	"strings"
	"sync/atomic"

	"github.com/SyntaxNyah/AsyncAO/internal/cache"
	"github.com/SyntaxNyah/AsyncAO/internal/config"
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

// DecodedAsset is the manager's handoff to the render thread: decoded frames, or the error that ended the attempt.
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

// AudioAsset is the manager's handoff to the audio system: raw bytes that SDL_mixer decodes.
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
	Base  string
	Type  AssetType
	Tried []string
}

// MusicFailure reports a transient music-fetch failure, never a 404, so the jukebox can say a track did not load.
type MusicFailure struct {
	URL string
	Err error
}

// Manager answers asset requests through internal/media, in the order memory, disk cache, the player's folders,
// then the web, and hands results to the render thread and the audio system.
type Manager struct {
	bridge  *mediaBridge
	prefs   *config.AssetPreferences
	t2      *cache.ByteBudgetLRU[string, []byte]
	disk    *cache.DiskCache
	web     *Web
	hosts   *Hosts
	decoder *Decoder
	folders *Folders

	// t1Contains reports whether a texture is uploaded; pass the upload's key: base if probed, full URL if exact.
	t1Contains func(url string) bool
	// t1Failed reports a recent decode failure of base, so one bad asset cannot storm the network.
	t1Failed func(base string) bool

	audioCh     chan AudioAsset
	warningCh   chan Warning
	musicFailCh chan MusicFailure

	// deliveryNotify wakes the event-driven render loop; on workers, so cheap, non-blocking and SDL-free.
	deliveryNotify atomic.Pointer[func()]

	t1Hits   atomic.Int64
	t2Hits   atomic.Int64
	diskHits atomic.Int64
	missing  atomic.Int64
	// failed counts requests that ended in a fetch failure rather than a missing file.
	failed atomic.Int64
}

// skipDisk reports whether url bypasses the disk cache: local:// URLs are already on disk.
func skipDisk(url string) bool { return strings.HasPrefix(url, LocalScheme) }

// ManagerDeps wires a Manager; every field is required except T1Contains and T1Failed.
type ManagerDeps struct {
	Prefs      *config.AssetPreferences
	T2         *cache.ByteBudgetLRU[string, []byte]
	Disk       *cache.DiskCache
	Web        *Web
	Hosts      *Hosts
	Decoder    *Decoder
	Folders    *Folders
	T1Contains func(url string) bool
	T1Failed   func(base string) bool
}

// NewManager builds the Manager and starts its media system; CloseMedia stops it.
func NewManager(deps ManagerDeps) *Manager {
	m := &Manager{
		prefs:       deps.Prefs,
		t2:          deps.T2,
		disk:        deps.Disk,
		web:         deps.Web,
		hosts:       deps.Hosts,
		decoder:     deps.Decoder,
		folders:     deps.Folders,
		t1Contains:  deps.T1Contains,
		t1Failed:    deps.T1Failed,
		audioCh:     make(chan AudioAsset, audioChanCap),
		warningCh:   make(chan Warning, warningChanCap),
		musicFailCh: make(chan MusicFailure, musicFailChanCap),
	}
	m.bridge = newMediaBridge(m)
	return m
}

// SetDeliveryNotify installs or clears the callback fired after each Decoded/Audio delivery, from any goroutine.
func (m *Manager) SetDeliveryNotify(f func()) {
	if f == nil {
		m.deliveryNotify.Store(nil)
		return
	}
	m.deliveryNotify.Store(&f)
}

// NotifyDelivery runs the delivery callback, which wakes a parked frame loop; safe from any goroutine.
func (m *Manager) NotifyDelivery() {
	if f := m.deliveryNotify.Load(); f != nil {
		(*f)()
	}
}

// Media is the media system callers ask directly, with keys from ChainKey and ExactKey.
func (m *Manager) Media() *media.Manager {
	if m == nil {
		return nil
	}
	return m.bridge.media
}

// Delivery is one decoded page for the render thread, and the request it belongs to.
type Delivery struct {
	DecodedAsset
	asset *media.Asset
	final bool
}

// TakeDeliveries hands the render thread every decoded page waiting, in order; it calls Done on each once through.
func (m *Manager) TakeDeliveries(use func(Delivery)) {
	m.bridge.media.TakeResults(func(a *media.Asset, v any, final bool) {
		d, ok := v.(DecodedAsset)
		if !ok {
			// Only images need the render thread; anything else is finished here so its claim is freed.
			m.Done(Delivery{asset: a, final: final})
			return
		}
		use(Delivery{DecodedAsset: d, asset: a, final: final})
	})
}

// Done tells the media system the render thread is through with d: the final page finishes its request and forgets it,
// so an evicted texture can ask again.
func (m *Manager) Done(d Delivery) {
	if !d.final {
		return
	}
	m.bridge.media.Finish(d.asset, nil)
	m.bridge.media.ForgetAsset(d.asset)
}

// Audio returns the channel the audio system drains for SDL_mixer loads.
func (m *Manager) Audio() <-chan AudioAsset { return m.audioCh }

// Warnings returns the channel the UI drains for missing-asset banners.
func (m *Manager) Warnings() <-chan Warning { return m.warningCh }

// MusicFailures returns the channel of transient music-fetch failures, drained on the render thread.
func (m *Manager) MusicFailures() <-chan MusicFailure { return m.musicFailCh }

// reportMusicFailure is non-blocking and may drop: an extra signal, not a result; callers check for music.
func (m *Manager) reportMusicFailure(url string, err error) {
	select {
	case m.musicFailCh <- MusicFailure{URL: url, Err: err}:
		m.NotifyDelivery()
	default:
	}
}

// IsMissing reports whether base is remembered as found nowhere, so asking again now costs no request; nil-safe.
func (m *Manager) IsMissing(base string, t AssetType) bool {
	if m == nil {
		return false
	}
	return m.bridge.isMissing(base, t)
}

// skipExhausted replaces a request for a missing asset: no fetch, and the warning still fires.
func (m *Manager) skipExhausted(base string, t AssetType, quiet bool) {
	if quiet {
		return // speculative: no one asked for this, so no one hears about it
	}
	m.ReportUndecodable(base, t)
}

// ReportUndecodable raises the missing-asset warning for an asset whose bytes decode to nothing, which can't load either.
func (m *Manager) ReportUndecodable(base string, t AssetType) {
	select {
	case m.warningCh <- Warning{Base: base, Type: t}:
	default:
	}
}

// PurgeCorrupt evicts url from memory and the disk cache so the next demand refetches; url is the full fetch URL.
func (m *Manager) PurgeCorrupt(url string) {
	if url == "" {
		return
	}
	if m.t2 != nil {
		m.t2.Remove(url)
	}
	if !skipDisk(url) && m.disk != nil {
		m.disk.Delete(url)
	}
}

// reportMissing raises the missing-asset warning, which may be dropped under flood.
func (m *Manager) reportMissing(base string, t AssetType, tried []string) {
	m.missing.Add(1)
	w := Warning{Base: base, Type: t, Tried: tried}
	select {
	case m.warningCh <- w:
	default:
	}
}

// ManagerStats is a point-in-time counter snapshot.
type ManagerStats struct {
	T1Hits   int64
	T2Hits   int64
	DiskHits int64
	Missing  int64
	// Failed counts requests that ended in a fetch failure rather than a missing file.
	Failed int64
}

// Stats snapshots the manager's counters.
func (m *Manager) Stats() ManagerStats {
	return ManagerStats{
		T1Hits:   m.t1Hits.Load(),
		T2Hits:   m.t2Hits.Load(),
		DiskHits: m.diskHits.Load(),
		Missing:  m.missing.Load(),
		Failed:   m.failed.Load(),
	}
}
