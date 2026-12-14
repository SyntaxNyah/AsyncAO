package assets

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/media"
	"github.com/SyntaxNyah/AsyncAO/internal/network"
	"github.com/SyntaxNyah/AsyncAO/internal/saver"
)

// learnedSaveDelay is how long after a find learned.json is written, so a busy room writes it once.
const learnedSaveDelay = 10 * time.Second

// errLearnedNotRecalled refuses a write before the saved file was read, which would replace it with this session alone.
var errLearnedNotRecalled = errors.New("assets: learned.json not read yet")

// errMediaStopped refuses a write after the media system stopped.
var errMediaStopped = errors.New("assets: media system stopped")

// Hosts is what is known about each asset host: the formats it lists or was seen to use, the extra hosts asked after
// it, and its missing files. What it learned is kept in learned.json between sessions.
type Hosts struct {
	web     *Web
	builder *media.CandidateBuilder
	// The media system's, set by start before anything is asked.
	media   *media.Manager
	remote  *media.RemoteSource
	network *media.Pool

	// extraStates maps each extra host in use to its media.ManifestState, and extraChanges counts its changes, so a
	// reader can skip it while nothing changed.
	extraStates  sync.Map
	extraChanges atomic.Uint64

	// learned keeps learned.json at learnedPath. recalled and foundEarly are the media goroutine's: whether the saved
	// file was read, and whether something was found before it was.
	learned     *saver.Saver
	learnedPath string
	recalled    bool
	foundEarly  bool
	// learnedHosts mirrors builder.LearnedOrigins for other threads.
	learnedHosts atomic.Int64
}

// NewHosts keeps what it learns in the file learnedPath; "" keeps nothing.
func NewHosts(web *Web, learnedPath string) *Hosts {
	h := &Hosts{web: web, builder: media.NewCandidateBuilder(), learnedPath: learnedPath}
	h.learned = saver.New(learnedPath, learnedSaveDelay, h.encodeLearned)
	return h
}

// start connects h to the media system it serves and reads learned.json on a disk worker.
func (h *Hosts) start(m *media.Manager, remote *media.RemoteSource, disk, network *media.Pool) {
	h.media, h.remote, h.network = m, remote, network
	m.Run(disk, media.Later, func() any {
		var l media.Learned
		if h.learnedPath != "" {
			if data, err := os.ReadFile(h.learnedPath); err == nil {
				l, _ = media.DecodeLearned(data) // a damaged file is a fresh start
			}
		}
		return l.Memory()
	}, func(v any) {
		media.Recall(m, h.builder, remote, v.(media.Memory))
		h.recalled = true
		h.learnedHosts.Store(int64(h.builder.LearnedOrigins()))
		if h.foundEarly {
			h.learned.Changed()
		}
	})
}

// AllowFormats gives origin a format list per asset type, as its extensions.json would, such as a replay archive's
// recorded formats.
func (h *Hosts) AllowFormats(origin string, byType map[AssetType]string) {
	allowed := map[media.Class][]string{}
	for t, ext := range byType {
		if c := classOf(t); c != media.ClassExact && !slices.Contains(allowed[c], ext) {
			allowed[c] = append(allowed[c], ext)
		}
	}
	h.media.Do(func() { h.builder.Allow(origin, allowed) })
}

// AllowManifest gives origin the formats an extensions.json lists, for a host known to publish none; false when it
// doesn't parse.
func (h *Hosts) AllowManifest(origin string, data []byte) bool {
	allowed, err := media.ParseManifest(data)
	if err != nil {
		return false
	}
	h.media.Do(func() { h.builder.Allow(origin, allowed) })
	return true
}

// FetchManifest reads a server's extensions.json straight from its host, so a change is seen and the answer proves it
// is alive.
func (h *Hosts) FetchManifest(ctx context.Context, origin string) ([]byte, error) {
	file := origin + media.ManifestFile
	data, err := h.web.Fetch(ctx, file)
	answered := err == nil || errors.Is(err, network.ErrAssetNotFound) || errors.Is(err, network.ErrUnexpectedStatus)
	var allowed map[media.Class][]string
	if err == nil {
		allowed, _ = media.ParseManifest(data)
	}
	h.media.Do(func() {
		if answered {
			h.remote.Confirm(h.remote.Host(media.File(file)))
		}
		if allowed != nil {
			h.builder.Allow(origin, allowed)
		}
	})
	return data, err
}

// found learns the format a key turned up in, and schedules a save.
func (h *Hosts) found(k media.Key, f media.File) {
	h.builder.Found(k, f)
	if !h.recalled {
		h.foundEarly = true
	}
	h.learnedHosts.Store(int64(h.builder.LearnedOrigins()))
	h.learned.Changed()
}

// Learned counts the hosts a format was learned for; safe from any thread.
func (h *Hosts) Learned() int { return int(h.learnedHosts.Load()) }

// ForgetLearned drops every learned format and remembered file, here and in learned.json.
func (h *Hosts) ForgetLearned() {
	h.media.Do(func() {
		h.builder.ForgetLearned()
		h.media.ForgetWinners(func(media.Key, media.File) bool { return true })
		h.learnedHosts.Store(0)
		h.learned.Changed()
	})
}

// encodeLearned snapshots the learned formats and winners on the media system's goroutine for the saver.
func (h *Hosts) encodeLearned() ([]byte, error) {
	var mem media.Memory
	var err error
	ran := h.media.Call(func() {
		if !h.recalled {
			err = errLearnedNotRecalled
			return
		}
		mem = media.Remember(h.media, h.builder, h.remote)
	})
	if !ran {
		return nil, errMediaStopped
	}
	if err != nil {
		return nil, err
	}
	return media.EncodeLearned(mem.Learned())
}

// mapCharacter lists a character's folder at its first sprite or emote button, so everyone who appears is mapped and
// a roster of icons is not.
func (h *Hosts) mapCharacter(k media.Key) {
	t := AssetType(k.Tag)
	if k.Kind == media.KindRaw || t != AssetTypeCharSprite && t != AssetTypeEmoteButton || !strings.HasPrefix(k.Path, "http") {
		return
	}
	if root := media.CharacterRoot(k.Path); root != "" {
		media.MapCharacter(h.media, h.network, h.remote, h.builder, root)
	}
}

// ForgetMissing asks again for origin's missing assets, including the web's 404 memory, leaving other tabs' servers
// alone; "" is every host. It reports how many assets that was.
func (h *Hosts) ForgetMissing(origin string) int {
	if h == nil {
		return 0
	}
	n := 0
	h.media.ForgetIf(func(a *media.Asset) bool {
		match := a.State() == media.Missing && strings.HasPrefix(a.Key().Path, origin)
		if match {
			n++
		}
		return match
	})
	h.media.Do(func() { h.remote.ForgetMissing(origin) })
	return n
}

// SetExtra sets the hosts asked, in order, after origin misses. A changed list reads each host's extensions.json and
// lets files already missing be searched again.
func (h *Hosts) SetExtra(origin string, hosts []string) {
	if h == nil || origin == "" {
		return
	}
	clean := slices.DeleteFunc(config.CleanAssetHosts(hosts), func(host string) bool { return host == origin })
	h.media.Do(func() {
		if !h.builder.SetHosts(origin, clean) {
			return
		}
		// Only hosts still in some list keep a state, so the table stays as small as the lists.
		h.extraStates.Range(func(k, _ any) bool {
			if !h.builder.Uses(k.(string)) {
				h.extraStates.Delete(k)
			}
			return true
		})
		for _, host := range clean {
			h.extraStates.Store(host, media.ManifestUnchecked)
			media.Join(h.media, h.network, h.remote, h.web, h.builder, host, func(s media.ManifestState) {
				if h.builder.Uses(host) {
					h.extraStates.Store(host, s)
					h.extraChanges.Add(1)
				}
			})
		}
		h.media.ForgetIf(func(a *media.Asset) bool {
			return a.State() == media.Missing && strings.HasPrefix(a.Key().Path, origin)
		})
		h.media.ForgetWinners(func(k media.Key, _ media.File) bool { return strings.HasPrefix(k.Path, origin) })
		h.remote.ForgetMissing(origin)
	})
}

// ExtraChanges counts changes to the extra hosts' states.
func (h *Hosts) ExtraChanges() uint64 {
	if h == nil {
		return 0
	}
	return h.extraChanges.Load()
}

// ExtraState says what reading an extra host's extensions.json found; safe from any thread.
func (h *Hosts) ExtraState(host string) media.ManifestState {
	if h == nil {
		return media.ManifestUnchecked
	}
	if v, ok := h.extraStates.Load(host); ok {
		return v.(media.ManifestState)
	}
	return media.ManifestUnchecked
}
