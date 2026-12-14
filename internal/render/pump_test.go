package render

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/cache"
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/media"
	"github.com/SyntaxNyah/AsyncAO/internal/netproxy"
	"github.com/SyntaxNyah/AsyncAO/internal/network"
)

// buildPumpManager wires a minimal asset manager over the given source —
// the same shape the app uses, enough to fetch + decode + emit on Decoded().
// localMode true = a mount-folder source; false = a real network client.
func buildPumpManager(t *testing.T, source assets.Fetcher, localMode bool) (*assets.Manager, *assets.Folders) {
	t.Helper()
	prefs, err := config.New(filepath.Join(t.TempDir(), config.PrefsFileName))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = prefs.Close() })
	t2, err := cache.NewByteBudgetLRU[string, []byte](cache.DefaultMaxEntries, cache.DefaultT2BudgetBytes, nil)
	if err != nil {
		t.Fatal(err)
	}
	disk, err := cache.NewDiskCache(filepath.Join(t.TempDir(), "assets"), 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(disk.Close)
	decoder := assets.NewDecoder()
	folders := assets.NewFolders()
	if lf, ok := source.(*assets.LocalFetcher); ok && localMode {
		folders.Set(lf.Mounts(), nil)
	}
	mgr := assets.NewManager(assets.ManagerDeps{
		Prefs: prefs, T2: t2, Disk: disk,
		Source: source, Decoder: decoder, Folders: folders,
	})
	t.Cleanup(mgr.CloseMedia)
	return mgr, folders
}

func writeTestPNG(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	im := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for i := range im.Pix {
		im.Pix[i] = 0xFF // opaque white
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, im); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestPumpUploadsPrefetchByBase pins the assumption the scene export's asset
// pre-warm rides on: Manager.Prefetch(base) → (fetch+decode) → Pump.Frame() makes
// the texture resident in T1 under the SAME base key the warm gate (and the
// viewport) later query with Store.Contains(base). If that key ever drifted, the
// GIF/WebP export would wait out its whole timeout and capture an empty stage —
// the exact "no characters" failure this gate exists to prevent.
func TestPumpUploadsPrefetchByBase(t *testing.T) {
	ren, cleanup := newHeadlessRenderer(t)
	defer cleanup()

	// A local "server" with one real PNG sprite. Derive the on-disk path FROM the
	// URL builder (seg() lowercases/encodes — hand-built paths only match on a
	// case-insensitive FS), exactly like the archive round-trip test.
	dir := t.TempDir()
	local := assets.NewLocalFetcher([]string{dir})
	origin := local.BaseURL()
	urls := courtroom.NewURLBuilder(origin)
	base := urls.Emote("phoenix", "normal", courtroom.EmoteIdle) // the prefixed-spelling identity base
	rel, _ := strings.CutPrefix(base, origin)
	writeTestPNG(t, filepath.Join(dir, filepath.FromSlash(rel+config.ExtPNG)))

	mgr, folders := buildPumpManager(t, local, true)
	// The default probe list is webp-only; this fixture is PNG, so seed the host's
	// learned format (what a real extensions.json / a prior learned hit provides).
	mgr.AllowFormats(local.BaseURL(), map[assets.AssetType]string{assets.AssetTypeCharSprite: config.ExtPNG})

	store, err := NewTextureStoreBudget(ren, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Purge()
	pump := NewPump(store, mgr, folders, nil)

	mgr.Media().Get(assets.ChainKey(base, assets.AssetTypeCharSprite), media.Now, 0) // AssetType: CharSprite (warm-gate prefetch)

	// Pump every "frame" until the async decode lands in T1 — the same loop the
	// export's warm phase runs (Pump.Frame() takes the waiting deliveries each frame).
	deadline := time.Now().Add(3 * time.Second)
	for !store.Contains(base) && time.Now().Before(deadline) {
		pump.Frame()
		time.Sleep(5 * time.Millisecond)
	}
	if !store.Contains(base) {
		t.Fatalf("sprite never became resident under base %q — the export pre-warm would time out on an empty stage", base)
	}
}

// TestPumpTransientErrorsDontPin pins the negative-cache split (live report:
// a flaky mirror behind Cloudflare 5xx'd in bursts and every touched asset
// vanished for decodeFailTTL): a NETWORK-stage failure reaching the pump must
// stay out of the decode negative cache — the asset remains re-demandable the
// moment the origin recovers — while genuinely corrupt bytes still pin.
func TestPumpTransientErrorsDontPin(t *testing.T) {
	ren, cleanup := newHeadlessRenderer(t)
	defer cleanup()

	// Two servers = two hosts, so the sick origin's host backoff can never
	// couple into the corrupt-bytes assertion.
	srvSick := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway) // network-stage failure (sick origin)
	}))
	defer srvSick.Close()
	srvCorrupt := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "these bytes are not an image") // 200 → a real DECODE failure
	}))
	defer srvCorrupt.Close()

	mgr, folders := buildPumpManager(t, network.NewClientNotFoundTTL(0, netproxy.Direct()), false)
	store, err := NewTextureStoreBudget(ren, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Purge()
	pump := NewPump(store, mgr, folders, nil)

	// Sick origin: the fetch (with its bounded retry) fails at the network
	// stage → counted as a failed fetch, NOT pinned.
	sick := srvSick.URL + "/characters/witch/(a)sick"
	mgr.Media().Get(assets.ChainKey(sick, assets.AssetTypeCharSprite), media.Now, 0) // AssetType: CharSprite (test)
	deadline := time.Now().Add(5 * time.Second)
	for mgr.Stats().Failed == 0 && time.Now().Before(deadline) {
		pump.Frame()
		time.Sleep(5 * time.Millisecond)
	}
	if mgr.Stats().Failed == 0 {
		t.Fatal("the network failure was never counted")
	}
	if store.FailedRecently(sick) {
		t.Error("a transient network failure entered the decode negative cache — the asset would stay blank for decodeFailTTL after the origin recovers")
	}

	// Corrupt bytes: a genuine decode failure still pins (the cache's job).
	corrupt := srvCorrupt.URL + "/characters/witch/(a)corrupt"
	mgr.Media().Get(assets.ChainKey(corrupt, assets.AssetTypeCharSprite), media.Now, 0) // AssetType: CharSprite (test)
	deadline = time.Now().Add(5 * time.Second)
	for !store.FailedRecently(corrupt) && time.Now().Before(deadline) {
		pump.Frame()
		time.Sleep(5 * time.Millisecond)
	}
	if !store.FailedRecently(corrupt) {
		t.Error("corrupt bytes never entered the decode negative cache")
	}
}

// TestPumpUndecodableReportsMissing: bytes that arrive but don't decode raise the missing-asset warning, so a message
// waiting on the sprite starts and the stage draws the placeholder instead of waiting out its timeout.
func TestPumpUndecodableReportsMissing(t *testing.T) {
	const (
		waitLimit = 5 * time.Second
		pollEvery = 5 * time.Millisecond
	)
	ren, cleanup := newHeadlessRenderer(t)
	defer cleanup()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "these bytes are not an image")
	}))
	defer srv.Close()

	mgr, folders := buildPumpManager(t, network.NewClientNotFoundTTL(0, netproxy.Direct()), false)
	store, err := NewTextureStoreBudget(ren, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Purge()
	pump := NewPump(store, mgr, folders, nil)

	base := srv.URL + "/characters/patty/(a)embarrassed"
	mgr.Media().Get(assets.ChainKey(base, assets.AssetTypeCharSprite), media.Now, 0) // AssetType: CharSprite (test)
	deadline := time.Now().Add(waitLimit)
	for time.Now().Before(deadline) {
		pump.Frame()
		select {
		case w := <-mgr.Warnings():
			if w.Base != base || w.Type != assets.AssetTypeCharSprite {
				t.Fatalf("warning for %q (%v), want %q as a character sprite", w.Base, w.Type, base)
			}
			return
		default:
		}
		time.Sleep(pollEvery)
	}
	t.Fatal("an undecodable sprite raised no missing-asset warning")
}
