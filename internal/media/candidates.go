package media

import (
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"slices"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/network"
)

// ManifestFile is the format list a host publishes at its asset origin.
const ManifestFile = "extensions.json"

// manifestExtCap bounds each list, so a hostile manifest can't grow the search.
const manifestExtCap = 16

// defaultImageOrder is the order for a host with no list of its own; formats that have worked there go ahead of it.
var defaultImageOrder = []string{config.ExtWebP, config.ExtPNG, config.ExtAPNG, config.ExtGIF, config.ExtAVIF, config.ExtJPG}

// defaultAudioOrder is the built-in order for sounds.
var defaultAudioOrder = []string{config.ExtOpus, config.ExtOgg, config.ExtMP3, config.ExtWAV}

// originHints is what is known about one origin's formats.
type originHints struct {
	allowed map[Class][]string
	learned map[Class]map[string]int
}

// CandidateBuilder turns a key into exact files; it is used only on the Manager's goroutine.
type CandidateBuilder struct {
	origins map[string]*originHints
	// extras maps a server's origin to the user's extra hosts, asked in order after it.
	extras map[string][]string
}

// NewCandidateBuilder knows nothing about any origin yet.
func NewCandidateBuilder() *CandidateBuilder {
	return &CandidateBuilder{origins: map[string]*originHints{}, extras: map[string][]string{}}
}

// Uses reports whether any origin asks host as an extra host.
func (b *CandidateBuilder) Uses(host string) bool {
	for _, hosts := range b.extras {
		if slices.Contains(hosts, host) {
			return true
		}
	}
	return false
}

// SetHosts sets the hosts asked, in this order, after origin, and reports whether that changed anything;
// each must be an origin ending in a slash.
func (b *CandidateBuilder) SetHosts(origin string, hosts []string) bool {
	if slices.Equal(b.extras[origin], hosts) {
		return false
	}
	if len(hosts) == 0 {
		delete(b.extras, origin)
		return true
	}
	b.hints(origin)
	b.extras[origin] = slices.Clone(hosts)
	return true
}

func (b *CandidateBuilder) hints(origin string) *originHints {
	h := b.origins[origin]
	if h == nil {
		h = &originHints{allowed: map[Class][]string{}, learned: map[Class]map[string]int{}}
		b.origins[origin] = h
	}
	return h
}

// Build lists the files one name of a key may be: the name in each format, best first, then the same on each extra host
// in its order, as AO2 asks every mount for a name before the next name.
func (b *CandidateBuilder) Build(key Key, name string) []File {
	origin := b.originOf(key)
	files := b.at(key.Class, origin, key.Origin, name)
	extras := b.extras[origin]
	if len(extras) == 0 {
		return files
	}
	if key.Origin == "" {
		// A key holding whole URLs moves to another host by its path under origin.
		rel, ok := strings.CutPrefix(name, origin)
		if !ok {
			return files
		}
		name = rel
	}
	for _, host := range extras {
		files = append(files, b.at(key.Class, host, host, name)...)
	}
	return files
}

// EveryFormat lists one name in every format, in the built-in order, for the player's own files: a host's list and
// what has worked on it describe that host's files, not theirs.
func EveryFormat(key Key, name string) []File {
	return inFormats(key.Class, key.Origin, name, defaultOrder(key.Class))
}

// at lists name under prefix with host's formats.
func (b *CandidateBuilder) at(class Class, host, prefix, name string) []File {
	return inFormats(class, prefix, name, b.order(host, class))
}

// inFormats lists name under prefix in each format of order; an exact name is already one file.
func inFormats(class Class, prefix, name string, order []string) []File {
	if class == ClassExact {
		return []File{File(prefix + name)}
	}
	files := make([]File, 0, len(order))
	for _, ext := range order {
		files = append(files, File(prefix+name+ext))
	}
	return files
}

// defaultOrder is the built-in order for a class.
func defaultOrder(class Class) []string {
	if class == ClassSFX || class == ClassBlips {
		return defaultAudioOrder
	}
	return defaultImageOrder
}

// originOf is the key's own origin, or for a key holding a whole URL, the longest origin known to contain it, then its host.
func (b *CandidateBuilder) originOf(key Key) string {
	if key.Origin != "" {
		return key.Origin
	}
	best := ""
	for origin := range b.origins {
		best = betterOrigin(key, best, origin)
	}
	return originOrHost(key, best)
}

// originAmong is originOf over a list of known origins.
func originAmong(key Key, origins iter.Seq[string]) string {
	if key.Origin != "" {
		return key.Origin
	}
	best := ""
	for origin := range origins {
		best = betterOrigin(key, best, origin)
	}
	return originOrHost(key, best)
}

func betterOrigin(key Key, best, origin string) string {
	if len(origin) > len(best) && strings.HasPrefix(key.Path, origin) {
		return origin
	}
	return best
}

func originOrHost(key Key, origin string) string {
	if origin != "" {
		return origin
	}
	return hostOf(File(key.Path))
}

// order is the host's own list when it published one, which it expects to be used as written.
// Without one, what has worked goes first, then the built-in order.
func (b *CandidateBuilder) order(origin string, class Class) []string {
	defaults := defaultOrder(class)
	h := b.origins[origin]
	if h == nil {
		return defaults
	}
	if allowed := h.allowed[class]; len(allowed) > 0 {
		return allowed
	}
	counts := h.learned[class]
	if len(counts) == 0 {
		return defaults
	}
	order := slices.Clone(defaults)
	slices.SortStableFunc(order, func(x, y string) int { return counts[y] - counts[x] })
	return order
}

// Found learns a format for the host the file turned up on; it matches Config.Found.
func (b *CandidateBuilder) Found(key Key, f File) {
	if key.Class == ClassExact {
		return
	}
	origin := b.originOf(key)
	for _, host := range b.extras[origin] {
		if strings.HasPrefix(string(f), host) {
			origin = host
			break
		}
	}
	if dot := strings.LastIndexByte(string(f), '.'); dot >= 0 {
		b.Learn(origin, key.Class, string(f[dot:]))
	}
}

// Learn records that a format worked for a class on an origin.
func (b *CandidateBuilder) Learn(origin string, class Class, ext string) {
	h := b.hints(origin)
	if h.learned[class] == nil {
		h.learned[class] = map[string]int{}
	}
	h.learned[class][ext]++
}

// ForgetLearned drops every learned format; the hosts' own lists stay.
func (b *CandidateBuilder) ForgetLearned() {
	for _, h := range b.origins {
		clear(h.learned)
	}
}

// LearnedOrigins counts the origins a format was learned for.
func (b *CandidateBuilder) LearnedOrigins() int {
	n := 0
	for _, h := range b.origins {
		if len(h.learned) > 0 {
			n++
		}
	}
	return n
}

// Allow sets the formats and their order from a host's extensions.json.
func (b *CandidateBuilder) Allow(origin string, allowed map[Class][]string) {
	h := b.hints(origin)
	for class, exts := range allowed {
		h.allowed[class] = exts
	}
}

// ParseManifest reads an extensions.json into ordered format lists per class, ignoring anything unknown.
func ParseManifest(data []byte) (map[Class][]string, error) {
	var raw struct {
		CharIcon   []string `json:"charicon_extensions"`
		Emote      []string `json:"emote_extensions"`
		Emotions   []string `json:"emotions_extensions"`
		Background []string `json:"background_extensions"`
		SFX        []string `json:"sfx_extensions"`
		Blips      []string `json:"blips_extensions"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("media: parsing %s: %w", ManifestFile, err)
	}
	out := map[Class][]string{}
	for class, list := range map[Class][]string{ClassCharIcon: raw.CharIcon, ClassEmote: raw.Emote, ClassEmotions: raw.Emotions,
		ClassBackground: raw.Background, ClassSFX: raw.SFX, ClassBlips: raw.Blips} {
		if clean := cleanExts(list); len(clean) > 0 {
			out[class] = clean
		}
	}
	return out, nil
}

func cleanExts(in []string) []string {
	var out []string
	for _, e := range in {
		e = strings.ToLower(strings.TrimSpace(e))
		// .webp.static and .webp.animated are webAO's pseudo-suffixes for the one .webp file.
		if strings.HasPrefix(e, config.ExtWebP+".") {
			e = config.ExtWebP
		}
		if knownExt(e) && !slices.Contains(out, e) && len(out) < manifestExtCap {
			out = append(out, e)
		}
	}
	return out
}

// ManifestState is what reading a host's extensions.json found.
type ManifestState uint8

// The states a host's format list can be in.
const (
	ManifestUnchecked ManifestState = iota
	ManifestRead
	ManifestAbsent
	ManifestFailed
)

// Join fetches a host's extensions.json on the Network pool. Any answer, even a 404, proves the host is alive.
func Join(m *Manager, pool *Pool, remote *RemoteSource, fetch Fetcher, builder *CandidateBuilder, origin string, done func(ManifestState)) {
	type answer struct {
		data []byte
		err  error
	}
	file := File(origin + ManifestFile)
	m.Run(pool, Now, func() any {
		data, err := fetch.Fetch(remote.ctx, string(file))
		return answer{data, err}
	}, func(v any) {
		a := v.(answer)
		if a.err == nil || isNotFound(a.err) || isStatus(a.err) {
			remote.Confirm(hostOf(file))
		}
		state := ManifestFailed
		switch {
		case isNotFound(a.err):
			state = ManifestAbsent
		case a.err == nil:
			if allowed, err := ParseManifest(a.data); err == nil {
				builder.Allow(origin, allowed)
				state = ManifestRead
			}
		}
		if done != nil {
			done(state)
		}
	})
}

func isNotFound(err error) bool { return errors.Is(err, network.ErrAssetNotFound) }

func isStatus(err error) bool { return errors.Is(err, network.ErrUnexpectedStatus) }
