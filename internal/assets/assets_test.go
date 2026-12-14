package assets

import (
	"context"
	"image/color"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/cache"
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/media"
	"github.com/SyntaxNyah/AsyncAO/internal/netproxy"
	"github.com/SyntaxNyah/AsyncAO/internal/network"
)

const managerWait = 5 * time.Second

// testRig wires a full pipeline against an httptest server.
type testRig struct {
	prefs   *config.AssetPreferences
	media   *media.Manager
	stop    func()
	cache   *Cache
	results *Results
	// uploaded and wake may be set before anything is asked.
	uploaded func(string) bool
	wake     func()
	folders  *Folders
	web      *Web
	hosts    *Hosts
	decoder  *Decoder
	disk     *cache.DiskCache
	t2       *cache.ByteBudgetLRU[string, []byte]
	// pending holds pages taken from the media system but not yet read, as TakeDeliveries hands over all at once.
	pending []DecodedAsset
}

// newRig builds the pipeline on source; localMode mounts a LocalFetcher source's folders, as "only use my folders" does.
func newTestPrefs(tb testing.TB) *config.AssetPreferences {
	tb.Helper()
	p, err := config.New(filepath.Join(tb.TempDir(), config.PrefsFileName))
	if err != nil {
		tb.Fatalf("config.New: %v", err)
	}
	tb.Cleanup(func() { _ = p.Close() })
	return p
}

func newRig(tb testing.TB, source Fetcher, localMode bool) *testRig {
	tb.Helper()
	return newRigAt(tb, source, localMode, "")
}

// newRigAt is newRig keeping learned formats and winners in learnedPath.
func newRigAt(tb testing.TB, source Fetcher, localMode bool, learnedPath string) *testRig {
	tb.Helper()
	prefs := newTestPrefs(tb)
	t2, err := cache.NewByteBudgetLRU[string, []byte](cache.DefaultMaxEntries, cache.DefaultT2BudgetBytes, nil)
	if err != nil {
		tb.Fatal(err)
	}
	disk, err := cache.NewDiskCache(filepath.Join(tb.TempDir(), "assets"), 0)
	if err != nil {
		tb.Fatal(err)
	}
	tb.Cleanup(disk.Close)
	decoder := NewDecoder()

	folders := NewFolders()
	if lf, ok := source.(*LocalFetcher); ok && localMode {
		folders.Set(lf.Mounts(), nil)
	}
	web := NewWeb(source)
	hosts := NewHosts(web, learnedPath)
	r := &testRig{prefs: prefs, folders: folders, web: web, hosts: hosts, decoder: decoder, disk: disk, t2: t2, cache: NewCache(t2, disk)}
	r.results = NewResults(func() {
		if r.wake != nil {
			r.wake()
		}
	})
	r.media, r.stop = NewMedia(Parts{
		Prefs:    prefs,
		Cache:    r.cache,
		Results:  r.results,
		Uploaded: func(url string) bool { return r.uploaded != nil && r.uploaded(url) },
		Web:      web,
		Hosts:    hosts,
		Decoder:  decoder,
		Folders:  folders,
	})
	tb.Cleanup(r.stop)
	return r
}

// TestResolveFromLocalArchive is the load-bearing round-trip proof for the
// self-contained scene archive: an asset written into a local folder at the
// webAO relative path is resolved back by the SAME candidate chain replay uses,
// and the resolved URL minus the origin is exactly that relative path. If this
// holds, export (write at relpath) and replay (resolve to relpath) are
// symmetric — a bundled .aorec replays with the CDN gone.
func TestResolveFromLocalArchive(t *testing.T) {
	dir := t.TempDir()
	write := func(rel string, data []byte) {
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	local := NewLocalFetcher([]string{dir})
	rig := newRig(t, local, true)

	// Common case: assets bundled as .webp (what a webp-first server serves) —
	// the default probe list IS webp, so it resolves with NO seeding, and the
	// resolved URL minus the origin is exactly the relative path it was written
	// to (export/replay symmetry).
	write("characters/Phoenix/(a)normal.webp", []byte("WEBP"))
	base := local.BaseURL() + "characters/Phoenix/(a)normal"
	found, ok := Resolve(context.Background(), rig.media, base, AssetTypeCharSprite, false)
	url, data := found.URL, found.Data
	if !ok || url != base+config.ExtWebP || string(data) != "WEBP" {
		t.Fatalf("webp archive asset not resolved: ok=%v url=%q", ok, url)
	}
	if rel, _ := strings.CutPrefix(url, local.BaseURL()); rel != "characters/Phoenix/(a)normal.webp" {
		t.Errorf("relpath = %q, want characters/Phoenix/(a)normal.webp", rel)
	}

	// The player's folders are searched in every format, whatever the host's list says, and a hit there teaches the
	// host nothing.
	write("characters/Edgeworth/(a)normal.png", []byte("PNG"))
	pbase := local.BaseURL() + "characters/Edgeworth/(a)normal"
	if f, ok := Resolve(context.Background(), rig.media, pbase, AssetTypeCharSprite, false); !ok || string(f.Data) != "PNG" {
		t.Fatalf("folder .png not resolved: ok=%v url=%q", ok, f.URL)
	}
	if n := rig.hosts.Learned(); n != 0 {
		t.Errorf("folder hits taught %d hosts a format", n)
	}
}

// countingServer serves payloads by exact path and counts every request.
type countingServer struct {
	mu       sync.Mutex
	requests map[string]int
	payloads map[string][]byte
	srv      *httptest.Server
}

func newCountingServer(t *testing.T, payloads map[string][]byte) *countingServer {
	t.Helper()
	cs := &countingServer{requests: map[string]int{}, payloads: payloads}
	cs.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cs.mu.Lock()
		cs.requests[r.URL.Path]++
		cs.mu.Unlock()
		if data, ok := cs.payloads[r.URL.Path]; ok {
			w.Write(data)
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(cs.srv.Close)
	return cs
}

// total counts requests for files; a character folder's listing is mapping's, not a probe for an asset.
func (cs *countingServer) total() int {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	n := 0
	for path, c := range cs.requests {
		if !strings.HasSuffix(path, "/") {
			n += c
		}
	}
	return n
}

// takeDecoded returns the next page delivered within wait, finishing it as the upload pump does.
func (r *testRig) takeDecoded(wait time.Duration) (DecodedAsset, bool) {
	deadline := time.Now().Add(wait)
	for {
		if len(r.pending) > 0 {
			d := r.pending[0]
			r.pending = r.pending[1:]
			return d, true
		}
		r.results.Take(func(d Delivery) {
			r.pending = append(r.pending, d.DecodedAsset)
			r.results.Done(d)
		})
		if len(r.pending) == 0 {
			if !time.Now().Before(deadline) {
				return DecodedAsset{}, false
			}
			time.Sleep(time.Millisecond)
		}
	}
}

func waitDecoded(t *testing.T, r *testRig) DecodedAsset {
	t.Helper()
	d, ok := r.takeDecoded(managerWait)
	if !ok {
		t.Fatal("no decoded asset delivered")
	}
	return d
}

func waitWarning(t *testing.T, r *testRig) Warning {
	t.Helper()
	select {
	case w := <-r.results.Warnings():
		return w
	case <-time.After(managerWait):
		t.Fatal("no warning delivered")
		return Warning{}
	}
}

// TestManagerWebPOnlyServerOneProbePerAsset is integration scenario §15.1:
// fallbacks OFF against a server shipping the preferred format — probe count
// must equal asset count exactly. (Payloads carry PNG magic so the test
// runs without CGO; the decoder sniffs payloads, never extensions.)
func TestManagerWebPOnlyServerOneProbePerAsset(t *testing.T) {
	sprite := encodePNG(t, 8, 8, color.RGBA{G: 255, A: 255})
	cs := newCountingServer(t, map[string][]byte{
		"/characters/phoenix/(a)normal.webp":  sprite,
		"/characters/phoenix/(b)normal.webp":  sprite,
		"/background/court/defenseempty.webp": sprite,
	})
	rig := newRig(t, network.NewClientNotFoundTTL(0, netproxy.Direct()), false)

	bases := []struct {
		base string
		typ  AssetType
	}{
		{cs.srv.URL + "/characters/phoenix/(a)normal", AssetTypeCharSprite},
		{cs.srv.URL + "/characters/phoenix/(b)normal", AssetTypeCharSprite},
		{cs.srv.URL + "/background/court/defenseempty", AssetTypeBackground},
	}
	for _, b := range bases {
		rig.media.Get(ChainKey(b.base, b.typ), media.Now, 0) // AssetType: mixed (test)
	}
	for range bases {
		d := waitDecoded(t, rig)
		if d.Err != nil {
			t.Fatalf("decode error: %v", d.Err)
		}
		d.Asset.Release()
	}

	if got := cs.total(); got != len(bases) {
		t.Errorf("probes = %d, want %d (exactly one per asset, zero fallbacks)", got, len(bases))
	}
}

// TestManagerT1ShortCircuitUsesBaseKey pins the tier-1 fast path: probed
// assets are uploaded under their BASE key (TextureStore.Upload(d.Base, …)),
// so resolve must consult T1 by base — a resident texture costs zero probes
// and zero decodes (spec §8: T1 hit → done). This was once checked per
// candidate URL, extension included, which can never match the store key:
// every re-Prefetch of a visible asset silently re-decoded and re-uploaded.
func TestManagerT1ShortCircuitUsesBaseKey(t *testing.T) {
	icon := encodePNG(t, 4, 4, color.White)
	cs := newCountingServer(t, map[string][]byte{
		"/characters/phoenix/char_icon.png": icon,
	})
	rig := newRig(t, network.NewClientNotFoundTTL(0, netproxy.Direct()), false)
	base := cs.srv.URL + "/characters/phoenix/char_icon"

	// Simulate the render side: textures land keyed by base. Safe to set
	// post-construction (same package, before any Prefetch).
	resident := map[string]bool{}
	rig.uploaded = func(key string) bool { return resident[key] }

	rig.media.Get(ChainKey(base, AssetTypeCharIcon), media.Now, 0) // AssetType: CharIcon
	d := waitDecoded(t, rig)
	if d.Err != nil {
		t.Fatalf("decode error: %v", d.Err)
	}
	d.Asset.Release()
	firstLoad := cs.total()

	resident[base] = true // "uploaded" — keyed by base, like the pump does

	// Re-ask while waiting: a Prefetch submitted during the FIRST pass's
	// tiny deliver→deferred-inflight-Delete window dedupes away WITHOUT
	// consulting T1 (correct — an identical pass is mid-flight). Slow CI
	// runners hit that window (the Linux 2-core runner did); retrying
	// keeps the test deterministic while the probe/decode assertions
	// below still pin the actual contract.
	deadline := time.Now().Add(managerWait)
	for rig.results.Uploaded() == 0 {
		if time.Now().After(deadline) {
			t.Fatal("T1 short-circuit never hit for a resident base")
		}
		rig.media.Get(ChainKey(base, AssetTypeCharIcon), media.Now, 0) // AssetType: CharIcon
		time.Sleep(5 * time.Millisecond)
	}
	if got := cs.total(); got != firstLoad {
		t.Errorf("requests after the T1 hit = %d, want still %d (no re-fetch)", got, firstLoad)
	}
	if d, ok := rig.takeDecoded(0); ok {
		t.Errorf("unexpected re-decode of resident asset: %+v", d)
	}
}

// TestManagerUnprefixedSpriteFallback pins the AO sprite-name chain: packs
// ship "(a)<emote>" files OR bare "<emote>" files (AO2-Client probes the
// prefixed path, then the unprefixed one — CharLayer::load_image). When
// every format of the prefixed base 404s, the same formats probe under the
// bare base, and the asset keeps the PRIMARY (prefixed) identity so scene
// layers and T1 keys never change. Cost: exactly one extra probe, 404-cached.
func TestManagerUnprefixedSpriteFallback(t *testing.T) {
	sprite := encodePNG(t, 8, 8, color.RGBA{R: 200, G: 80, A: 255})
	cs := newCountingServer(t, map[string][]byte{
		"/characters/tung/1.webp": sprite, // bare spelling only — no (a)/(b)
	})
	rig := newRig(t, network.NewClientNotFoundTTL(0, netproxy.Direct()), false)
	primary := cs.srv.URL + "/characters/tung/(a)1"
	bare := cs.srv.URL + "/characters/tung/1"

	resident := map[string]bool{}
	rig.uploaded = func(key string) bool { return resident[key] }

	rig.media.Get(ChainKey(primary, AssetTypeCharSprite), media.Now, 0, []string{bare}...) // AssetType: CharSprite
	d := waitDecoded(t, rig)
	if d.Err != nil {
		t.Fatalf("decode error: %v", d.Err)
	}
	d.Asset.Release()
	if d.Base != primary {
		t.Errorf("delivered base = %q, want the primary identity %q", d.Base, primary)
	}
	firstLoad := cs.total()

	// Resident under the primary key: the next pass is a T1 no-op. Re-issue
	// inside the wait loop (same as TestManagerT1ShortCircuitUsesBaseKey): a pass
	// submitted during the first pass's deliver->deferred-inflight-Delete window
	// dedupes away without consulting T1, and slow CI runners hit that window.
	resident[primary] = true
	deadline := time.Now().Add(managerWait)
	for rig.results.Uploaded() == 0 {
		if time.Now().After(deadline) {
			t.Fatal("T1 short-circuit never hit for the resident primary base")
		}
		rig.media.Get(ChainKey(primary, AssetTypeCharSprite), media.Now, 0, []string{bare}...) // AssetType: CharSprite
		time.Sleep(5 * time.Millisecond)
	}
	if got := cs.total(); got != firstLoad {
		t.Errorf("requests after residency = %d, want still %d", got, firstLoad)
	}
}

// TestManagerPrefetchChain pins the N-spelling generalization (chatbox skins:
// two stems × two casings): links probe in order, a hit on a LATER link still
// delivers under the FIRST link's identity, and blank / duplicate links are
// skipped without a probe.
func TestManagerPrefetchChain(t *testing.T) {
	art := encodePNG(t, 8, 8, color.RGBA{B: 220, A: 255})
	cs := newCountingServer(t, map[string][]byte{
		"/misc/YTTD/chat.png": art, // only the third spelling exists (misc defaults to png)
	})
	rig := newRig(t, network.NewClientNotFoundTTL(0, netproxy.Direct()), false)
	identity := cs.srv.URL + "/misc/yttd/chat"
	alts := []string{
		cs.srv.URL + "/misc/yttd/chatbox",
		"", // blank link: skipped
		cs.srv.URL + "/misc/YTTD/chat",
		cs.srv.URL + "/misc/yttd/chatbox", // duplicate: skipped, no re-probe
	}

	rig.media.Get(ChainKey(identity, AssetTypeMisc), media.Now, 0, alts...) // AssetType: Misc (test chain)
	d := waitDecoded(t, rig)
	if d.Err != nil {
		t.Fatalf("decode error: %v", d.Err)
	}
	d.Asset.Release()
	if d.Base != identity {
		t.Errorf("delivered base = %q, want the chain identity %q", d.Base, identity)
	}
}

// TestManagerAudioBypassesDecode pins §8: audio bytes go to the audio
// channel untouched, never through the image decode pool.
func TestManagerAudioBypassesDecode(t *testing.T) {
	opus := []byte("OggS\x00fake-opus-payload")
	cs := newCountingServer(t, map[string][]byte{
		"/sounds/blips/male.opus": opus,
	})
	rig := newRig(t, network.NewClientNotFoundTTL(0, netproxy.Direct()), false)

	rig.media.Get(ChainKey(cs.srv.URL+"/sounds/blips/male", AssetTypeBlip), media.Now, 0) // AssetType: Blip
	select {
	case a := <-rig.results.Audio():
		if string(a.Data) != string(opus) {
			t.Error("audio payload mangled")
		}
		if a.Type != AssetTypeBlip {
			t.Errorf("audio type = %v", a.Type)
		}
	case <-time.After(managerWait):
		t.Fatal("no audio asset delivered")
	}
	if s := rig.decoder.Stats(); s.Decoded+s.Failed != 0 {
		t.Error("audio payload went through the image decoder")
	}
}

// TestManagerLocalMounts covers the no-streaming legacy mode: assets come
// from user-chosen mount folders (first hit wins), nothing touches the
// network or the T3 cache.
func TestManagerLocalMounts(t *testing.T) {
	mountA := t.TempDir() // higher priority, sparse
	mountB := t.TempDir() // fallback with the actual content

	spriteDir := filepath.Join(mountB, "characters", "phoenix")
	if err := os.MkdirAll(spriteDir, 0o755); err != nil {
		t.Fatal(err)
	}
	sprite := encodePNG(t, 8, 8, color.RGBA{R: 9, A: 255})
	// Stored as .webp path with PNG magic — decoding goes by magic.
	if err := os.WriteFile(filepath.Join(spriteDir, "(a)normal.webp"), sprite, 0o644); err != nil {
		t.Fatal(err)
	}
	// An override in mountA must win for this other asset.
	overrideDir := filepath.Join(mountA, "characters", "phoenix")
	if err := os.MkdirAll(overrideDir, 0o755); err != nil {
		t.Fatal(err)
	}
	override := encodePNG(t, 4, 4, color.RGBA{B: 9, A: 255})
	if err := os.WriteFile(filepath.Join(overrideDir, "(b)normal.webp"), override, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(spriteDir, "(b)normal.webp"), sprite, 0o644); err != nil {
		t.Fatal(err)
	}

	local := NewLocalFetcher([]string{mountA, mountB})
	rig := newRig(t, local, true)
	origin := local.BaseURL()

	rig.media.Get(ChainKey(origin+"characters/phoenix/(a)normal", AssetTypeCharSprite), media.Now, 0) // AssetType: CharSprite
	d := waitDecoded(t, rig)
	if d.Err != nil {
		t.Fatalf("local decode error: %v", d.Err)
	}
	if d.Asset.Width != 8 {
		t.Errorf("got %dx%d, want the mountB sprite", d.Asset.Width, d.Asset.Height)
	}
	d.Asset.Release()

	rig.media.Get(ChainKey(origin+"characters/phoenix/(b)normal", AssetTypeCharSprite), media.Now, 0) // AssetType: CharSprite
	d = waitDecoded(t, rig)
	if d.Err != nil {
		t.Fatalf("local decode error: %v", d.Err)
	}
	if d.Asset.Width != 4 {
		t.Errorf("got %dx%d, want the mountA override (first mount wins)", d.Asset.Width, d.Asset.Height)
	}
	d.Asset.Release()

	// Missing asset → the same §4 warning machinery.
	rig.media.Get(ChainKey(origin+"characters/phoenix/(a)void", AssetTypeCharSprite), media.Now, 0) // AssetType: CharSprite
	w := waitWarning(t, rig)
	if !strings.HasSuffix(w.Base, "(a)void") {
		t.Errorf("warning base = %q", w.Base)
	}
}

func TestLocalFetcherDistinctMountSetsDistinctOrigins(t *testing.T) {
	a := NewLocalFetcher([]string{"/ao/base"})
	b := NewLocalFetcher([]string{"/ao/other"})
	if a.BaseURL() == b.BaseURL() {
		t.Error("different mount sets share an origin: caches would collide")
	}
}

// TestManagerInflightDedup: two prefetches for the same base collapse into
// one pipeline pass (and one decode).
func TestManagerInflightDedup(t *testing.T) {
	sprite := encodePNG(t, 8, 8, color.White)
	cs := newCountingServer(t, map[string][]byte{
		"/characters/godot/(a)normal.webp": sprite,
	})
	rig := newRig(t, network.NewClientNotFoundTTL(0, netproxy.Direct()), false)
	base := cs.srv.URL + "/characters/godot/(a)normal"

	for i := 0; i < 4; i++ {
		rig.media.Get(ChainKey(base, AssetTypeCharSprite), media.Now, 0) // AssetType: CharSprite
	}
	d := waitDecoded(t, rig)
	if d.Err != nil {
		t.Fatal(d.Err)
	}
	d.Asset.Release()

	// No further deliveries expected; give stragglers a moment to misbehave.
	// A second delivery is acceptable only if it was a T2 hit decode (same bytes); more than one upstream probe is not.
	const stragglerWait = 200 * time.Millisecond
	if extra, ok := rig.takeDecoded(stragglerWait); ok && extra.Err == nil && extra.Asset != nil {
		extra.Asset.Release()
	}
	if got := cs.total(); got != 1 {
		t.Errorf("upstream probes = %d, want 1 (inflight dedup + singleflight)", got)
	}
}

// TestManagerPrefetchRawWarmsTiers pins the decode-free raw lane: one
// network probe lands the payload in T2 + disk, and a later synchronous
// Raw is a pure memory hit (hover-warm → instant character pick).
func TestManagerPrefetchRawWarmsTiers(t *testing.T) {
	ini := []byte("[Options]\nside = def\n")
	cs := newCountingServer(t, map[string][]byte{
		"/characters/tung/char.ini": ini,
	})
	rig := newRig(t, network.NewClientNotFoundTTL(0, netproxy.Direct()), false)
	url := cs.srv.URL + "/characters/tung/char.ini"

	rig.media.Get(RawKey(url), media.Later, media.Quiet) // raw text: char.ini
	deadline := time.Now().Add(managerWait)
	for {
		if _, ok := rig.t2.Get(url); ok {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("PrefetchRaw never landed in T2")
		}
		time.Sleep(time.Millisecond)
	}
	if got := cs.total(); got != 1 {
		t.Fatalf("probes = %d, want 1", got)
	}

	data, err := Raw(context.Background(), rig.media, url)
	if err != nil || string(data) != string(ini) {
		t.Fatalf("Raw after warm: %v / %q", err, data)
	}
	if got := cs.total(); got != 1 {
		t.Fatalf("probes after a warmed Raw = %d, want still 1 (memory hit)", got)
	}
}

// TestPurgeCorruptEvictsTiers pins #2: a torn download that passes the fetch
// (200 + bytes) but fails to DECODE poisons T2 and T3 with the corrupt blob;
// PurgeCorrupt must evict both by the FULL fetch URL so the next demand
// refetches clean bytes instead of re-promoting the same bad blob forever.
func TestPurgeCorruptEvictsTiers(t *testing.T) {
	// A 200 response of non-image bytes: fetch succeeds, decode fails
	// non-transiently (DecodeImage only errors on malformed payloads).
	cs := newCountingServer(t, map[string][]byte{
		"/characters/torn/(a)normal.webp": []byte("this is not a valid image payload"),
	})
	rig := newRig(t, network.NewClientNotFoundTTL(0, netproxy.Direct()), false)
	base := cs.srv.URL + "/characters/torn/(a)normal"
	wantURL := base + ".webp" // the format probed first — the T2/T3 key

	rig.media.Get(ChainKey(base, AssetTypeCharSprite), media.Now, 0) // AssetType: CharSprite
	d := waitDecoded(t, rig)
	if d.Err == nil {
		t.Fatal("corrupt payload decoded without error")
	}
	if d.URL != wantURL {
		t.Fatalf("delivered URL = %q, want the fetched %q (the T2/T3 key)", d.URL, wantURL)
	}

	// The corrupt bytes are now resident in T2 and on disk (the fetch stored
	// them before the decode ran). Probe the disk blob by STAT on its shard
	// path (root/<xx>/<xxhash>) — never disk.Get, whose read handle would race
	// the async writer's os.Remove and, on Windows, block the delete.
	if _, ok := rig.t2.Get(wantURL); !ok {
		t.Fatal("precondition: corrupt bytes not in T2")
	}
	key := cache.Key(wantURL)
	blobPath := filepath.Join(rig.disk.Root(), key[:2], key)
	deadline := time.Now().Add(managerWait)
	for {
		if _, err := os.Stat(blobPath); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("precondition: corrupt bytes never landed on disk")
		}
		time.Sleep(time.Millisecond)
	}

	// The pump calls this on the non-transient decode failure.
	rig.cache.Purge(d.URL)

	if _, ok := rig.t2.Get(wantURL); ok {
		t.Error("corrupt bytes survived PurgeCorrupt in T2")
	}
	// Disk delete is async (routed through the writer goroutine).
	deadline = time.Now().Add(managerWait)
	for {
		if _, err := os.Stat(blobPath); os.IsNotExist(err) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("corrupt bytes survived PurgeCorrupt on disk")
		}
		time.Sleep(time.Millisecond)
	}
}

// waitUntil polls done until it holds, failing the test after managerWait.
func waitUntil(t *testing.T, what string, done func() bool) {
	t.Helper()
	waitWithin(t, what, managerWait, done)
}

// waitWithin polls done until it holds, failing the test after wait.
func waitWithin(t *testing.T, what string, wait time.Duration, done func() bool) {
	t.Helper()
	deadline := time.Now().Add(wait)
	for !done() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(time.Millisecond)
	}
}
