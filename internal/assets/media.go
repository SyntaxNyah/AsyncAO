package assets

import (
	"context"
	"sync"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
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

// Parts is what the media system is made of; every field is required except Uploaded and FailedLately.
type Parts struct {
	Prefs   *config.AssetPreferences
	Cache   *Cache
	Folders *Folders
	Web     *Web
	Hosts   *Hosts
	Decoder *Decoder
	Results *Results
	// Uploaded reports whether a texture is uploaded, under its upload's key: base if probed, full URL if exact.
	Uploaded func(url string) bool
	// FailedLately reports a recent decode failure of base, so one bad asset cannot storm the network.
	FailedLately func(base string) bool
}

// NewMedia starts the media system that answers every asset request, in the order memory, disk cache, the player's
// folders, then the web. The returned function stops it and its workers.
func NewMedia(p Parts) (*media.Manager, func()) {
	ctx, cancel := context.WithCancel(context.Background())
	disk := media.NewPool("disk", mediaDiskWorkers, mediaDiskKept)
	network := media.NewPool("network", mediaNetworkWorkers, 0)
	compute := media.NewPool("compute", DecodeWorkers(), mediaComputeKept)
	remote := media.NewRemoteSource(ctx, downloader{p.Web, p.Cache}, media.DefaultMissingTTL, time.Now)

	var m *media.Manager
	m = media.NewManager(media.Config{
		Chains: map[media.Place]*media.Chain{media.PlaceServer: media.NewChain(
			media.Entry{Source: memorySource{p.Cache}},
			media.Entry{Source: diskSource{p.Cache.index, p.Cache}, Pool: disk},
			media.Entry{Source: p.Folders, Pool: disk, AllFormats: true},
			media.Entry{Source: remoteSource{remote, p.Web, p.Cache}, Pool: network},
		)},
		Formats: map[media.Kind]media.Format{
			media.KindImage: imageFormat{prefs: p.Prefs, decoder: p.Decoder, folders: p.Folders},
			media.KindSound: soundFormat{results: p.Results, folders: p.Folders},
		},
		Candidates: p.Hosts.builder.Build,
		AllFormats: media.EveryFormat,
		Compute:    compute,
		Found:      p.Hosts.found,
		Finished: func(a *media.Asset) {
			if a.State() == media.Missing && p.Web.Offline() {
				m.ForgetAsset(a) // offline says nothing about the file, so it isn't remembered as missing
			}
			p.Results.finished(a)
		},
		Delivered:    p.Results.wake,
		Skip:         p.skip,
		Asked:        p.Hosts.mapCharacter,
		MissingAgain: p.Results.missingAgain,
		ClaimLimit:   imageClaimLimit,
	})
	p.Results.start(m)
	p.Cache.start(m, disk)
	p.Hosts.start(m, remote, disk, network)

	return m, sync.OnceFunc(func() {
		cancel()
		_ = p.Hosts.learned.Close() // before the media system stops, as the snapshot is taken on its goroutine
		m.Close()
		// A worker blocked delivering to a channel nobody drains at exit must not hold the process open.
		go func() {
			disk.Close()
			network.Close()
			compute.Close()
		}()
	})
}

// skip is Config.Skip: an uploaded texture is held already, and one that failed to decode lately is left alone.
func (p Parts) skip(k media.Key) bool {
	if k.Kind == media.KindRaw {
		return false
	}
	if p.Uploaded != nil && p.Uploaded(k.Path) {
		p.Results.uploaded.Add(1)
		return true
	}
	return p.FailedLately != nil && p.FailedLately(k.Path)
}

// IsMissing reports whether base is remembered as found nowhere, so asking again now costs no request; a nil m
// remembers nothing.
func IsMissing(m *media.Manager, base string, t AssetType) bool {
	if m == nil {
		return false
	}
	a := m.Peek(ChainKey(base, t))
	return a != nil && a.State() == media.Missing
}

// ForgetMissing asks again for every missing asset, as when the player's folders may hold them by now. The web's 404
// memory stays (hard rule 6).
func ForgetMissing(m *media.Manager) {
	m.ForgetIf(func(a *media.Asset) bool { return a.State() == media.Missing })
}
