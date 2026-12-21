package ui

import (
	"strconv"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	benchCharSelectRosterRows       = 1000
	benchCharSelectRosterWarmFrames = 4
	benchCharSelectRosterDirection  = 16
	benchCharSelectRosterDirections = 2
	benchCharSelectRosterWarmCycle  = benchCharSelectRosterDirection * benchCharSelectRosterDirections
	benchCharSelectRosterHoverX     = 37
	benchCharSelectRosterHoverY     = 53
	benchCharSelectRosterHoverW     = 400
	benchCharSelectRosterHoverH     = 300
	benchCharSelectRosterHoverLeft  = 20
	benchCharSelectRosterHoverTop   = 150
)

func newCharSelectRosterApp(t testing.TB, rowCount int) *App {
	t.Helper()
	a, cleanup := stageFrameDrivenApp(t)
	t.Cleanup(cleanup)
	pkg, err := theme.LoadDefaultPackage()
	if err != nil {
		t.Fatalf("default theme: %v", err)
	}
	images := uikit.NewTextureImages(a.d.Store, a.d.Media)
	services, _ := newMarkupTestServices(t, a.ctx, pkg, "", a.d.Store, images)
	a.d.ThemePackage, a.d.ThemeImages, a.d.Markup = pkg, images, services
	ensureTestAsyncResult(a, &a.activeScreen().charINIres)
	a.d.Prefs.Update(func(settings *config.Settings) { settings.ThemeLayoutOn = false })
	names := make([]string, rowCount)
	for index := range names {
		names[index] = "Character " + strconv.Itoa(index)
	}
	joinGivingServer(a, names...)
	a.activeState().room = nil
	a.activeScreen().charShowTaken = true
	a.navigation.Go(ScreenCharSelect)
	a.resetWardrobeForSession()
	a.refreshWardrobeView()
	a.charMarkup.init(a)
	deadline := time.Now().Add(aboutTestWait)
	for {
		driveFrame(a)
		_, imageReady := a.d.Store.Get(uikit.ThemeImageKey(pkg.Name, mayoImagePath))
		if a.charMarkup.ready && a.charMarkup.screen != nil && imageReady && !a.charMarkup.screen.Preparing(a.ctx) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("markup roster or theme image did not arrive")
		}
		time.Sleep(aboutTestPollGap)
	}
	driveFrames(a, benchCharSelectRosterWarmFrames)
	return a
}

func newCharSelectRosterBenchmark(b *testing.B) (*App, int32) {
	b.Helper()
	a := newCharSelectRosterApp(b, benchCharSelectRosterRows)
	gap := int32(a.d.Prefs.Load().WardrobeGapPx)
	pitch := a.wardCardH() + gap
	for frame := 0; frame < benchCharSelectRosterWarmCycle; frame++ {
		driveCharSelectRosterFrame(a, pitch, frame)
	}
	driveFrames(a, benchCharSelectRosterWarmFrames)
	return a, pitch
}

func driveCharSelectRosterFrame(a *App, pitch int32, frame int) {
	direction := int32(1)
	if (frame/benchCharSelectRosterDirection)%benchCharSelectRosterDirections != 0 {
		direction = -1
	}
	a.ward.scroll += direction * pitch
	pointAt(a.ctx,
		benchCharSelectRosterHoverLeft+int32(frame*benchCharSelectRosterHoverX%benchCharSelectRosterHoverW),
		benchCharSelectRosterHoverTop+int32(frame*benchCharSelectRosterHoverY%benchCharSelectRosterHoverH))
	driveFrame(a)
}

// BenchmarkCharSelectRoster measures the real Wardrobe frame with 1000 characters,
// one grid row of scroll per frame and a moving hover pointer.
func BenchmarkCharSelectRoster(b *testing.B) {
	a, pitch := newCharSelectRosterBenchmark(b)
	b.ReportAllocs()
	b.ResetTimer()
	for frame := 0; frame < b.N; frame++ {
		driveCharSelectRosterFrame(a, pitch, frame)
	}
}

func BenchmarkCharSelectRosterSteady(b *testing.B) {
	a, _ := newCharSelectRosterBenchmark(b)
	b.ReportAllocs()
	b.ResetTimer()
	for frame := 0; frame < b.N; frame++ {
		driveFrame(a)
	}
}
