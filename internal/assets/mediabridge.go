package assets

import (
	"context"
	"os"
	"sync"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/cache"
	"github.com/SyntaxNyah/AsyncAO/internal/media"
)

const (
	// mediaDiskWorkers serve the disk cache and the player's folders; mediaDiskKept of them take only Now work, so
	// background folder lookups can't hold up the live message.
	mediaDiskWorkers    = 6
	mediaDiskKept       = 2
	mediaNetworkWorkers = 32
	mediaComputeKept    = 1
)

// mediaBridge runs the Manager's requests on internal/media, so every caller moves at once; it goes when callers use media directly.
type mediaBridge struct {
	m       *Manager
	media   *media.Manager
	hosts   *Hosts
	web     *Web
	remote  *media.RemoteSource
	disk    *media.DiskSource
	folders *Folders
	diskP   *media.Pool
	network *media.Pool
	compute *media.Pool
	cancel  context.CancelFunc
	closing sync.Once
	pin     *sceneryPin
}

func newMediaBridge(m *Manager) *mediaBridge {
	ctx, cancel := context.WithCancel(context.Background())
	b := &mediaBridge{m: m, cancel: cancel, folders: m.folders, hosts: m.hosts, web: m.web,
		diskP:   media.NewPool("disk", mediaDiskWorkers, mediaDiskKept),
		network: media.NewPool("network", mediaNetworkWorkers, 0),
		compute: media.NewPool("compute", DecodeWorkers(), mediaComputeKept),
		disk:    media.NewDiskSource(m.disk),
		pin:     newSceneryPin(),
	}
	cfg := media.Config{Candidates: b.hosts.builder.Build, AllFormats: media.EveryFormat, Found: b.hosts.found,
		Finished: b.finished, Delivered: m.NotifyDelivery, Skip: b.skip, Asked: b.hosts.mapCharacter, MissingAgain: b.missingAgain,
		Compute: b.compute, ClaimLimit: imageClaimLimit}
	b.remote = media.NewRemoteSource(ctx, downloader{m.web, b}, media.DefaultMissingTTL, time.Now)
	cfg.Chains = map[media.Place]*media.Chain{media.PlaceServer: media.NewChain(
		media.Entry{Source: bridgeMemory{m.t2, b.pin, m}},
		media.Entry{Source: bridgeDisk{b.disk, m.t2, b.pin, m}, Pool: b.diskP},
		media.Entry{Source: b.folders, Pool: b.diskP, AllFormats: true},
		media.Entry{Source: bridgeRemote{b.remote, b}, Pool: b.network},
	)}
	cfg.Formats = map[media.Kind]media.Format{media.KindImage: bridgeImage{b}, media.KindSound: bridgeSound{b}}
	b.media = media.NewManager(cfg)
	b.scanDisk()
	b.hosts.start(b.media, b.remote, b.diskP, b.network)
	return b
}

// scanDisk fills the disk index; until it lands, a cached file is fetched again, which is only slower.
func (b *mediaBridge) scanDisk() {
	b.media.Run(b.diskP, media.Later, func() any {
		keys, _ := media.ScanDiskIndex(b.m.disk.Root())
		return keys
	}, func(v any) { b.disk.Adopt(v.([]string)) })
}

func classOf(t AssetType) media.Class {
	switch t {
	case AssetTypeCharIcon:
		return media.ClassCharIcon
	case AssetTypeCharSprite, AssetTypeShoutBubble:
		return media.ClassEmote
	case AssetTypeEmoteButton:
		return media.ClassEmotions
	case AssetTypeBackground, AssetTypeDeskOverlay:
		return media.ClassBackground
	case AssetTypeSFX:
		return media.ClassSFX
	case AssetTypeBlip:
		return media.ClassBlips
	case AssetTypeMusic:
		return media.ClassExact
	default:
		return media.ClassMisc
	}
}

func kindOf(t AssetType) media.Kind {
	if t == AssetTypeMusic {
		return media.KindStream
	}
	if t.IsAudio() {
		return media.KindSound
	}
	return media.KindImage
}

// ChainKey is the key a base is asked under; its formats and spellings are the media system's to find.
func ChainKey(base string, t AssetType) media.Key {
	return media.Key{Place: media.PlaceServer, Path: base, Kind: kindOf(t), Class: classOf(t), Tag: uint8(t)}
}

// ExactKey is the key for a complete URL, such as a music track: one file, no formats to try.
func ExactKey(url string, t AssetType) media.Key {
	k := ChainKey(url, t)
	k.Class = media.ClassExact
	return k
}

// RawKey is the key for a complete URL kept as bytes, such as a char.ini, never decoded.
func RawKey(url string) media.Key {
	return media.Key{Place: media.PlaceServer, Path: url, Kind: media.KindRaw, Class: media.ClassExact}
}

// skip is Config.Skip: an uploaded texture is held already, and one that failed to decode lately is left alone.
func (b *mediaBridge) skip(k media.Key) bool {
	if k.Kind == media.KindRaw {
		return false
	}
	if b.m.t1Contains != nil && b.m.t1Contains(k.Path) {
		b.m.t1Hits.Add(1)
		return true
	}
	return b.m.t1Failed != nil && b.m.t1Failed(k.Path)
}

// missingAgain is Config.MissingAgain: asked again inside its missing time costs no request, and the warning still
// fires.
func (b *mediaBridge) missingAgain(a *media.Asset) {
	if k := a.Key(); k.Kind != media.KindRaw {
		b.m.skipExhausted(k.Path, AssetType(k.Tag), a.Quiet())
	}
}

func (b *mediaBridge) isMissing(base string, t AssetType) bool {
	a := b.media.Peek(ChainKey(base, t))
	return a != nil && a.State() == media.Missing
}

// finished ends a request on the Manager's goroutine, so anything that can block goes to a worker.
func (b *mediaBridge) finished(a *media.Asset) {
	k := a.Key()
	t := AssetType(k.Tag)
	switch a.State() {
	case media.Missing:
		if b.web.Offline() {
			b.media.ForgetAsset(a) // offline says nothing about the file, so it isn't remembered as missing
		}
		if k.Kind == media.KindRaw {
			return
		}
		if a.Quiet() {
			b.m.missing.Add(1)
			return
		}
		b.m.reportMissing(k.Path, t, nil)
	case media.Failed:
		if k.Kind == media.KindRaw {
			return
		}
		err := a.Err()
		if t == AssetTypeMusic {
			b.m.reportMusicFailure(k.Path, err)
		}
		// Counted, never shown as a broken asset: the bytes were never seen, so the next ask tries again.
		b.m.failed.Add(1)
	default:
		// Delivered: from here T1 answers, and an evicted texture has to be able to ask again.
		b.media.ForgetAsset(a)
		if st, ok := a.Result().(media.Stream); ok {
			b.sendStream(k, t, st)
		}
	}
}

// sendStream hands a music track to the audio side; with the hand-off full, the track is closed and dropped.
func (b *mediaBridge) sendStream(k media.Key, t AssetType, st media.Stream) {
	select {
	case b.m.audioCh <- AudioAsset{URL: k.Path, Base: k.Path, Type: t, Stream: st}:
		b.m.NotifyDelivery()
	default:
		st.Close()
	}
}

// CancelRoomWork withdraws everything not started that isn't sticky, when leaving a server.
func (m *Manager) CancelRoomWork() {
	if m == nil {
		return
	}
	m.bridge.media.WithdrawIf(func(a *media.Asset) bool { return !a.Sticky() })
}

// CloseMedia stops the media system and its workers.
func (m *Manager) CloseMedia() {
	if m == nil {
		return
	}
	b := m.bridge
	b.closing.Do(func() {
		b.cancel()
		_ = b.hosts.learned.Close() // before the media system stops, as the snapshot is taken on its goroutine
		b.media.Close()
		// A worker blocked delivering to a channel nobody drains at exit must not hold the process open.
		go func() {
			b.diskP.Close()
			b.network.Close()
			b.compute.Close()
		}()
	})
}

// downloader is Web keeping what it downloads in the disk cache.
type downloader struct {
	*Web
	b *mediaBridge
}

var _ media.Downloader = downloader{}

// PartialFile is where a download arrives.
func (d downloader) PartialFile() (*os.File, error) { return d.b.m.disk.PartialFile() }

// Adopt gives a finished download to the disk cache.
func (d downloader) Adopt(url, path string) {
	if skipDisk(url) {
		_ = os.Remove(path)
		return
	}
	d.b.m.disk.Adopt(url, path)
	d.b.media.Call(func() { d.b.disk.Index(media.File(url)) })
}

// bridgeMemory is T2 as a source, shared with the raw fetch paths, with the pinned room scenery in front.
type bridgeMemory struct {
	t2  *cache.ByteBudgetLRU[string, []byte]
	pin *sceneryPin
	m   *Manager
}

func (s bridgeMemory) Has(f media.File) media.Answer {
	if s.pin.has(string(f)) || s.t2.Contains(string(f)) {
		return media.Yes
	}
	return media.No
}

func (s bridgeMemory) Data(f media.File) ([]byte, error) {
	if d, ok := s.pin.get(string(f)); ok {
		return d, nil
	}
	if d, ok := s.t2.Get(string(f)); ok {
		s.m.t2Hits.Add(1)
		s.pin.keep(string(f), d)
		return d, nil
	}
	return nil, media.ErrAbsent
}

func (s bridgeMemory) Size() media.Contents {
	return media.Contents{Name: "memory", Entries: s.t2.Len()}
}

// bridgeDisk promotes what it reads into T2; local:// files are already on disk, so it never holds them.
type bridgeDisk struct {
	*media.DiskSource
	t2  *cache.ByteBudgetLRU[string, []byte]
	pin *sceneryPin
	m   *Manager
}

func (s bridgeDisk) Has(f media.File) media.Answer {
	if skipDisk(string(f)) {
		return media.No
	}
	return s.DiskSource.Has(f)
}

func (s bridgeDisk) Observe(f media.File, data []byte, err error) {
	s.DiskSource.Observe(f, data, err)
	if err == nil {
		s.m.diskHits.Add(1)
	}
	if err == nil && len(data) > 0 { // a track opened as a stream brings no bytes
		s.t2.Add(string(f), data, int64(len(data)))
		s.pin.keep(string(f), data)
	}
}

// bridgeRemote keeps what it fetches, and records nothing offline, where every answer is a pretend 404. A local://
// file is never on the web; only a replay archive's own origin is asked here, as its folder answers through Web.
type bridgeRemote struct {
	*media.RemoteSource
	b *mediaBridge
}

func (s bridgeRemote) Has(f media.File) media.Answer {
	if skipDisk(string(f)) && !s.b.web.archiveServes(string(f)) {
		return media.No
	}
	return s.RemoteSource.Has(f)
}

func (s bridgeRemote) Observe(f media.File, data []byte, err error) {
	if s.b.web.Offline() {
		return
	}
	s.RemoteSource.Observe(f, data, err)
	if err == nil && len(data) > 0 { // a download keeps itself, through Adopt
		s.b.m.t2.Add(string(f), data, int64(len(data)))
		s.b.pin.keep(string(f), data)
		if !skipDisk(string(f)) {
			s.b.disk.Keep(f, data)
		}
	}
}

// hitOf returns the URL and folder flag to deliver a hit under.
func (b *mediaBridge) hitOf(hit media.Hit) (string, bool) {
	return string(hit.File), hit.Source == media.Source(b.folders)
}

// bridgeImage decodes on the Compute worker that holds the request; an animation's opening frames go to the render
// thread as early pages, and the last page is the result.
type bridgeImage struct{ b *mediaBridge }

var _ media.Measurer = bridgeImage{}

func (f bridgeImage) OnMainThread() bool { return true }

// Measure claims the decoded size, so background decodes wait while the render thread is behind on uploads.
func (f bridgeImage) Measure(data []byte) int64 {
	return decodeClaim(data, f.b.m.prefs.Load().PreferAnimated)
}

func (f bridgeImage) Decode(k media.Key, hit media.Hit, data []byte, page func(any)) (any, error) {
	url, fromPack := f.b.hitOf(hit)
	t := AssetType(k.Tag)
	m := f.b.m
	var last DecodedAsset
	m.decoder.Decode(DecodeRequest{
		URL:            url,
		Data:           data,
		Type:           t,
		PlayAnimations: m.prefs.Load().PreferAnimated,
		OnDone: func(doneURL string, d *Decoded, err error) {
			decoded := DecodedAsset{URL: doneURL, Base: k.Path, Type: t, Asset: d, Err: err, FromPack: fromPack}
			if d != nil && d.Partial {
				page(decoded)
				return
			}
			last = decoded
		},
	})
	return last, nil
}

// bridgeSound hands the bytes to the audio side, which decodes them itself.
type bridgeSound struct{ b *mediaBridge }

func (f bridgeSound) OnMainThread() bool { return false }

func (f bridgeSound) Decode(k media.Key, hit media.Hit, data []byte, _ func(any)) (any, error) {
	url, fromPack := f.b.hitOf(hit)
	f.b.m.audioCh <- AudioAsset{URL: url, Base: k.Path, Type: AssetType(k.Tag), Data: data, FromPack: fromPack}
	f.b.m.NotifyDelivery()
	return nil, nil
}
