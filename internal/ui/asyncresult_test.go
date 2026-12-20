package ui

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/netproxy"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	asyncTestTimeout      = 5 * time.Second
	asyncTestPollInterval = time.Millisecond
)

func ensureTestAsyncResult[T any](a *App, target **uikit.AsyncResult[T]) *uikit.AsyncResult[T] {
	if *target == nil {
		*target = uikit.NewAsyncResult[T](a.asyncWake)
	}
	return *target
}

func waitTestAsyncResult[T any](t testing.TB, result *uikit.AsyncResult[T]) {
	t.Helper()
	deadline := time.Now().Add(asyncTestTimeout)
	for result.Busy() {
		if time.Now().After(deadline) {
			t.Fatal("async result did not finish")
		}
		time.Sleep(asyncTestPollInterval)
	}
}

func waitTestWake(t testing.TB, wake <-chan struct{}) {
	t.Helper()
	select {
	case <-wake:
	case <-time.After(asyncTestTimeout):
		t.Fatal("async result did not wake")
	}
}

func startTestAsyncResult[T any](t testing.TB, result *uikit.AsyncResult[T], fn func(context.Context) (T, error)) {
	t.Helper()
	if !result.Start("test operation", fn) {
		t.Fatal("async result refused to start")
	}
	waitTestAsyncResult(t, result)
}

func completeTestAsyncResult[T any](t testing.TB, a *App, target **uikit.AsyncResult[T], value T) *uikit.AsyncResult[T] {
	t.Helper()
	result := ensureTestAsyncResult(a, target)
	startTestAsyncResult(t, result, func(context.Context) (T, error) { return value, nil })
	return result
}

func completeTestCharMeta(t testing.TB, a *App, url string, value charMetaFetch) {
	t.Helper()
	if a.charMetaRes == nil {
		a.charMetaRes = map[string]*uikit.AsyncResult[charMetaFetch]{}
	}
	result := uikit.NewAsyncResult[charMetaFetch](a.asyncWake)
	a.charMetaRes[url] = result
	startTestAsyncResult(t, result, func(context.Context) (charMetaFetch, error) { return value, nil })
}

func completeTestOverlayRoster(t testing.TB, a *App, key string, value overlayRosterFetch) {
	t.Helper()
	if a.overlayRosterRes == nil {
		a.overlayRosterRes = map[string]*uikit.AsyncResult[overlayRosterFetch]{}
	}
	result := uikit.NewAsyncResult[overlayRosterFetch](a.asyncWake)
	a.overlayRosterRes[key] = result
	startTestAsyncResult(t, result, func(context.Context) (overlayRosterFetch, error) { return value, nil })
}

func TestNoOldAsyncPatternLeft(t *testing.T) {
	for _, tc := range []struct {
		name string
		run  func(*testing.T)
	}{
		{"jukebox", testAsyncJukeboxResult},
		{"settings", testAsyncSettingsResults},
		{"browsers", testAsyncBrowseResults},
		{"wardrobe", testAsyncWardrobeResults},
		{"proxy apply", testAsyncProxyApplyResult},
		{"recording save", testAsyncRecordingSaveResult},
		{"export", testAsyncExportResult},
		{"themes folder", testAsyncThemesDirResult},
	} {
		t.Run(tc.name, tc.run)
	}
}

func testAsyncJukeboxResult(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	completeTestAsyncResult(t, a, &a.jukeRes, &config.Jukebox{})
	completeTestAsyncResult(t, a, &a.jukeIORes, "playlists ready")
	a.pollJukebox()
	if a.juke == nil || a.toast.Line(time.Now()) != "playlists ready" {
		t.Fatalf("jukebox results did not land: store=%p line=%q", a.juke, a.toast.Line(time.Now()))
	}
}

func testAsyncSettingsResults(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	settings = newSettingsState(a.asyncWake)
	settings.loaded = true
	savePresetAsync(a.d, "async-test")
	waitTestAsyncResult(t, settings.ioRes[settingsIOSavePreset])
	a.pollSettingsIO()
	if !strings.Contains(settings.statusLine, "Preset saved") {
		t.Fatalf("preset result did not land: %q", settings.statusLine)
	}

	const wantFiles = 3
	completeTestAsyncResult(t, a, &settings.cacheSizeRes, cacheSizes{files: wantFiles})
	settings.cacheMeasuredAt = time.Now()
	a.measureCachesIfDue()
	if settings.cacheSizes.files != wantFiles || settings.cacheMeasuring {
		t.Fatalf("cache measurement did not land: %+v", settings.cacheSizes)
	}

	a.fontPick.loading = true
	completeTestAsyncResult(t, a, &a.fontPick.res, []string{"Face.ttf"})
	a.ensureFontNames()
	if len(a.fontPick.lower) != 1 || a.fontPick.lower[0] != "face.ttf" {
		t.Fatalf("font names did not land: %v", a.fontPick.lower)
	}

	completeTestAsyncResult(t, a, &a.proxyTestRes, netproxy.CheckResult{})
	a.pollProxyTest()
	if !a.proxyTestHave {
		t.Fatal("proxy test result did not land")
	}
}

func testAsyncBrowseResults(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	demoBrowser = newDemoBrowserState(a.asyncWake)
	a.ctx.Layers.Open(demoBrowserLayerID, uikit.LayerModal, uikit.CloseOpts{Escape: true})
	keep := func(string) bool { return true }
	dir := t.TempDir()

	demoBrowser.keep = keep
	a.navBrowseTo(dir)
	waitTestAsyncResult(t, demoBrowser.res)
	a.drawDemoBrowser(uikit.ID("TestNoOldAsyncPatternLeft/browse"), frameHarnessW, frameHarnessH)
	if demoBrowser.loading {
		t.Fatal("directory result did not land")
	}

	a.d.Prefs.SetLocalAssets(true, []string{dir})
	demoBrowser.merged = true
	a.navBrowseTo(".")
	waitTestAsyncResult(t, demoBrowser.res)
	a.drawDemoBrowser(uikit.ID("TestNoOldAsyncPatternLeft/browse"), frameHarnessW, frameHarnessH)
	if demoBrowser.loading {
		t.Fatal("merged directory result did not land")
	}
}

func testAsyncWardrobeResults(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.startWardrobeLoad()
	waitTestAsyncResult(t, a.ward.storeRes)
	a.pollWardrobe()
	if a.ward.store == nil {
		t.Fatal("wardrobe store did not land")
	}

	a.ward.serverBusy = true
	completeTestAsyncResult(t, a, &a.ward.serverRes, wardrobeListFetch{key: a.activeState().serverKey, names: []string{"Phoenix"}})
	a.pollWardrobe()
	if a.ward.serverBusy || len(a.ward.serverList) != 1 {
		t.Fatalf("wardrobe server list did not land: %v", a.ward.serverList)
	}

	const image = "folder.png"
	result := uikit.NewAsyncResult[wardrobeImageLoad](a.asyncWake)
	a.ward.imageRes[image] = result
	startTestAsyncResult(t, result, func(context.Context) (wardrobeImageLoad, error) {
		return wardrobeImageLoad{name: image, err: errors.New("bad image")}, nil
	})
	a.pollWardrobe()
	if a.ward.images[image] != wardImageFailed {
		t.Fatal("wardrobe image result did not land")
	}

	a.ward.pickFor = "folder"
	completeTestAsyncResult(t, a, &a.ward.pickRes, dialogPick{})
	a.pollWardrobe()
	if a.ward.pickFor != "" {
		t.Fatal("wardrobe pick result did not land")
	}
}

func testAsyncProxyApplyResult(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.proxyApplyRes = uikit.NewAsyncResult[struct{}](a.wakeProxyApply)
	completeTestAsyncResult(t, a, &a.proxyApplyRes, struct{}{})
	a.wakeProxyApply()
	if _, _, ok := a.proxyApplyRes.Take(); ok {
		t.Fatal("proxy apply completion was not taken")
	}
}

func testAsyncRecordingSaveResult(t *testing.T) {
	dir := t.TempDir()
	a := newTestApp(t, fullTestApp, &App{d: Deps{RecordingsDir: dir}})
	const stem = "asyncresult-test"
	name, err := a.saveSceneRecording(&sceneRecording{Version: recordingVersion}, stem)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Remove(filepath.Join(dir, name)) })
	waitTestAsyncResult(t, a.recordingSaveRes)
	a.pollRecordingSave()
	if _, _, ok := a.recordingSaveRes.Take(); ok {
		t.Fatal("recording write result was not taken")
	}
	if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
		t.Fatalf("recording was not written: %v", err)
	}
}

func testAsyncExportResult(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	completeTestAsyncResult(t, a, &a.gifResult, exportResult{msg: "export ready"})
	a.pollGifExport()
	if a.toast.Line(time.Now()) != "export ready" {
		t.Fatalf("export result did not land: %q", a.toast.Line(time.Now()))
	}
}

func testAsyncThemesDirResult(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	completeTestAsyncResult(t, a, &a.themesDirReady, "themes")
	if dir, _, ok := a.themesDirReady.Take(); !ok || dir != "themes" {
		t.Fatalf("themes folder result = %q, %v", dir, ok)
	}
}
