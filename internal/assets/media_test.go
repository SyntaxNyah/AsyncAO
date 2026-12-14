package assets

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/media"
	"github.com/SyntaxNyah/AsyncAO/internal/network"
)

const (
	testTimeout   = 10 * time.Second
	testOrigin    = "http://host.test/base/"
	hungOrigin    = "http://hung.test/base/"
	hungAsks      = 64
	manifestReads = 2
)

// fakeHost plays hosts: it serves a table, answers 404 otherwise, and hangs one chosen prefix.
type fakeHost struct {
	mu     sync.Mutex
	files  map[string][]byte
	asked  []string
	hung   string
	hold   chan struct{}
	broken error
}

func (h *fakeHost) Fetch(ctx context.Context, url string) ([]byte, error) {
	h.mu.Lock()
	h.asked = append(h.asked, url)
	hung, hold, broken := h.hung, h.hold, h.broken
	data, ok := h.files[url]
	h.mu.Unlock()
	if hung != "" && len(url) >= len(hung) && url[:len(hung)] == hung {
		select {
		case <-hold:
		case <-ctx.Done():
		}
		return nil, errors.New("host hung")
	}
	if broken != nil {
		return nil, broken
	}
	if !ok {
		return nil, fmt.Errorf("%w: %s", network.ErrAssetNotFound, url)
	}
	return data, nil
}

func (h *fakeHost) askedFor() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return slices.Clone(h.asked)
}

// nextDecoded waits for the final page of base, releasing partial ones as the upload pump does.
func nextDecoded(t *testing.T, rig *testRig, base string) DecodedAsset {
	t.Helper()
	deadline := time.Now().Add(testTimeout)
	for {
		d, ok := rig.takeDecoded(time.Until(deadline))
		if !ok {
			t.Fatalf("%s was never delivered", base)
		}
		if d.Base != base {
			continue
		}
		if d.Asset != nil && d.Asset.Partial {
			d.Asset.Release()
			continue
		}
		return d
	}
}

func TestMediaDeliversAndLearns(t *testing.T) {
	webp := fixture(t, "sprite_256x192.webp")
	host := &fakeHost{files: map[string][]byte{testOrigin + "c/(a)e.webp": webp}}
	r := newRig(t, host, false)
	base := testOrigin + "c/(a)e"
	r.media.Get(ChainKey(base, AssetTypeCharSprite), media.Now, 0, []string{testOrigin + "c/e"}...)
	d := nextDecoded(t, r, base)
	if d.Err != nil || d.Asset == nil || d.URL != base+".webp" {
		t.Fatalf("url %q err %v", d.URL, d.Err)
	}
}

func TestMediaAsksAgainAfterDelivery(t *testing.T) {
	webp := fixture(t, "sprite_256x192.webp")
	host := &fakeHost{files: map[string][]byte{testOrigin + "e.webp": webp}}
	r := newRig(t, host, false)
	base := testOrigin + "e"
	r.media.Get(ChainKey(base, AssetTypeCharSprite), media.Now, 0)
	nextDecoded(t, r, base)
	deadline := time.Now().Add(testTimeout)
	// An evicted texture asks again and comes back from memory, with no second request.
	var d DecodedAsset
	got := make(chan DecodedAsset, 1)
	go func() { got <- nextDecoded(t, r, base) }()
	for time.Now().Before(deadline) {
		r.media.Get(ChainKey(base, AssetTypeCharSprite), media.Now, 0)
		select {
		case d = <-got:
			if d.Err != nil {
				t.Fatal(d.Err)
			}
			if asked := host.askedFor(); len(asked) != 1 {
				t.Fatalf("asked %v", asked)
			}
			return
		case <-time.After(time.Millisecond):
		}
	}
	t.Fatal("no second delivery")
}

func TestMediaMissingWarnsAndDoesNotAskAgain(t *testing.T) {
	host := &fakeHost{files: map[string][]byte{}}
	r := newRig(t, host, false)
	base := testOrigin + "none"
	r.media.Get(ChainKey(base, AssetTypeCharSprite), media.Now, 0)
	select {
	case w := <-r.results.Warnings():
		if w.Base != base {
			t.Fatalf("warning for %q", w.Base)
		}
	case <-time.After(testTimeout):
		t.Fatal("no missing warning")
	}
	if !IsMissing(r.media, base, AssetTypeCharSprite) {
		t.Fatal("not remembered as missing")
	}
	asked := len(host.askedFor())
	r.media.Get(ChainKey(base, AssetTypeCharSprite), media.Now, 0)
	select {
	case <-r.results.Warnings():
	case <-time.After(testTimeout):
		t.Fatal("a repeat ask must still warn")
	}
	if got := len(host.askedFor()); got != asked {
		t.Fatalf("a repeat ask cost %d requests", got-asked)
	}
	r.hosts.ForgetMissing(testOrigin)
	if IsMissing(r.media, base, AssetTypeCharSprite) {
		t.Fatal("forgetting left the miss")
	}
}

// A host that can't be reached is counted as a failed fetch, never shown as a broken or missing asset.
func TestMediaTransportFailureIsTransient(t *testing.T) {
	host := &fakeHost{files: map[string][]byte{}, broken: errors.New("refused")}
	r := newRig(t, host, false)
	base := testOrigin + "e"
	r.media.Get(ChainKey(base, AssetTypeCharSprite), media.Now, 0)
	deadline := time.Now().Add(testTimeout)
	for r.results.Failed() == 0 {
		if time.Now().After(deadline) {
			t.Fatal("the failed fetch was never counted")
		}
		time.Sleep(time.Millisecond)
	}
	if IsMissing(r.media, base, AssetTypeCharSprite) {
		t.Error("a failed fetch was remembered as missing")
	}
	if d, ok := r.takeDecoded(0); ok {
		t.Errorf("a failed fetch reached the render thread: %+v", d)
	}
}

// The failure the old pipeline showed: work on a healthy host must not wait behind a hung one.
func TestMediaHungHostDoesNotBlockOtherWork(t *testing.T) {
	webp := fixture(t, "sprite_256x192.webp")
	host := &fakeHost{files: map[string][]byte{testOrigin + "e.webp": webp}, hung: hungOrigin, hold: make(chan struct{})}
	t.Cleanup(func() { close(host.hold) })
	r := newRig(t, host, false)
	for i := range hungAsks {
		r.media.Get(ChainKey(fmt.Sprintf("%sc%d", hungOrigin, i), AssetTypeCharSprite), media.Now, 0)
	}
	base := testOrigin + "e"
	r.media.Get(ChainKey(base, AssetTypeCharSprite), media.Now, 0)
	if d := nextDecoded(t, r, base); d.Err != nil {
		t.Fatal(d.Err)
	}
}

func TestMediaRawWarmsMemorySilently(t *testing.T) {
	host := &fakeHost{files: map[string][]byte{testOrigin + "char.ini": []byte("[Options]")}}
	r := newRig(t, host, false)
	url := testOrigin + "char.ini"
	r.media.Get(RawKey(url), media.Later, media.Quiet)
	deadline := time.Now().Add(testTimeout)
	for !r.t2.Contains(url) {
		if time.Now().After(deadline) {
			t.Fatal("raw file never reached memory")
		}
		time.Sleep(time.Millisecond)
	}
	r.media.Get(RawKey(testOrigin+"none.ini"), media.Later, media.Quiet)
	select {
	case w := <-r.results.Warnings():
		t.Fatalf("raw miss warned: %v", w)
	case <-time.After(settleWait):
	}
}

const settleWait = 50 * time.Millisecond

func TestMediaManifestSetsOrderAndIsFetchedFresh(t *testing.T) {
	webp := fixture(t, "sprite_256x192.webp")
	host := &fakeHost{files: map[string][]byte{
		testOrigin + media.ManifestFile: []byte(`{"emote_extensions": [".png", ".webp"]}`),
		testOrigin + "e.webp":           webp,
	}}
	r := newRig(t, host, false)
	for range manifestReads {
		if _, err := r.hosts.FetchManifest(context.Background(), testOrigin); err != nil {
			t.Fatal(err)
		}
	}
	base := testOrigin + "e"
	r.media.Get(ChainKey(base, AssetTypeCharSprite), media.Now, 0)
	nextDecoded(t, r, base)
	want := []string{testOrigin + media.ManifestFile, testOrigin + media.ManifestFile, base + ".png", base + ".webp"}
	if asked := host.askedFor(); !slices.Equal(asked, want) {
		t.Fatalf("asked %v, want %v", asked, want)
	}
}

func TestMediaOfflineRecordsNothing(t *testing.T) {
	webp := fixture(t, "sprite_256x192.webp")
	host := &fakeHost{files: map[string][]byte{testOrigin + "e.webp": webp}}
	r := newRig(t, host, false)
	base := testOrigin + "e"
	r.web.SetOffline(true)
	r.media.Get(ChainKey(base, AssetTypeCharSprite), media.Now, 0)
	select {
	case <-r.results.Warnings():
	case <-time.After(testTimeout):
		t.Fatal("offline request never ended")
	}
	if asked := host.askedFor(); len(asked) != 0 {
		t.Fatalf("offline asked the host: %v", asked)
	}
	time.Sleep(settleWait)
	r.web.SetOffline(false)
	r.media.Get(ChainKey(base, AssetTypeCharSprite), media.Now, 0)
	if d := nextDecoded(t, r, base); d.Err != nil {
		t.Fatalf("a file offline said nothing about was not fetched: %v", d.Err)
	}
}

func TestMediaExtraHostServesWhatTheServerLacks(t *testing.T) {
	const mirror = "http://mirror.test/ao/"
	webp := fixture(t, "sprite_256x192.webp")
	host := &fakeHost{files: map[string][]byte{mirror + "c/e.webp": webp}}
	r := newRig(t, host, false)
	base := testOrigin + "c/e"
	r.media.Get(ChainKey(base, AssetTypeCharSprite), media.Now, 0)
	select {
	case <-r.results.Warnings():
	case <-time.After(testTimeout):
		t.Fatal("no missing warning without the mirror")
	}
	r.hosts.SetExtra(testOrigin, []string{mirror})
	waitUntil(t, "the miss to be forgotten", func() bool { return !IsMissing(r.media, base, AssetTypeCharSprite) })
	r.media.Get(ChainKey(base, AssetTypeCharSprite), media.Now, 0)
	d := nextDecoded(t, r, base)
	if d.Err != nil || d.Asset == nil || d.URL != mirror+"c/e.webp" {
		t.Fatalf("url %q err %v", d.URL, d.Err)
	}
	if !slices.Contains(host.askedFor(), mirror+media.ManifestFile) {
		t.Fatal("the mirror's extensions.json was not read")
	}
	waitUntil(t, "the mirror to report no list", func() bool { return r.hosts.ExtraState(mirror) == media.ManifestAbsent })
}

func TestMediaReportsAnExtraHostsListAndForgetsARemovedHost(t *testing.T) {
	const mirror = "http://mirror.test/ao/"
	host := &fakeHost{files: map[string][]byte{mirror + media.ManifestFile: []byte(`{"emote_extensions": [".png"]}`)}}
	r := newRig(t, host, false)
	if s := r.hosts.ExtraState(mirror); s != media.ManifestUnchecked {
		t.Fatalf("before joining: %d, want unchecked", s)
	}
	r.hosts.SetExtra(testOrigin, []string{mirror})
	waitUntil(t, "the mirror's list to be read", func() bool { return r.hosts.ExtraState(mirror) == media.ManifestRead })
	r.hosts.SetExtra(testOrigin, nil)
	waitUntil(t, "the removed mirror to be forgotten", func() bool { return r.hosts.ExtraState(mirror) == media.ManifestUnchecked })
}
