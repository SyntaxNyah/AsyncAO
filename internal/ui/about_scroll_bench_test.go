package ui

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/platform/host"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
)

const (
	benchAboutAppWindowW       = int32(1850)
	benchAboutAppWindowH       = int32(920)
	benchAboutAppScalePct      = 135
	benchAboutAppScale         = 1.35
	benchAboutAppLogicalW      = int32(1370)
	benchAboutAppLogicalH      = int32(681)
	benchAboutAppFrames        = 8
	benchAboutAppWarmSteps     = 4
	benchAboutAppInitialScroll = 0
	benchAboutAppWheelDown     = -1
	benchAboutAppWheelUp       = 1
	benchAboutAppDirections    = 2
)

type aboutAppScrollBenchmark struct {
	app      *App
	ctx      *uikit.Ctx
	renderer *sdl.Renderer
	now      time.Time
	wheels   [benchAboutAppDirections]sdl.MouseWheelEvent
	pointer  sdl.MouseMotionEvent
	logicalW int32
	logicalH int32
}

func newAboutAppScrollBenchmark(b testing.TB) (*aboutAppScrollBenchmark, func()) {
	b.Helper()
	if err := sdl.Init(sdl.INIT_VIDEO | sdl.INIT_EVENTS); err != nil {
		b.Fatalf("SDL init: %v", err)
	}
	if err := ttf.Init(); err != nil {
		sdl.Quit()
		b.Fatalf("SDL_ttf init: %v", err)
	}
	window, err := sdl.CreateWindow("About App benchmark", 0, 0, benchAboutAppWindowW, benchAboutAppWindowH, sdl.WINDOW_HIDDEN)
	if err != nil {
		ttf.Quit()
		sdl.Quit()
		b.Fatalf("About App window: %v", err)
	}
	renderer, err := sdl.CreateRenderer(window, -1, sdl.RENDERER_SOFTWARE)
	if err != nil {
		window.Destroy()
		ttf.Quit()
		sdl.Quit()
		b.Fatalf("About App renderer: %v", err)
	}
	ctx, err := uikit.NewCtx(renderer, nil)
	if err != nil {
		renderer.Destroy()
		window.Destroy()
		ttf.Quit()
		sdl.Quit()
		b.Fatalf("About App context: %v", err)
	}
	ctx.Window.Set(window)
	pkg, err := theme.LoadPackage(filepath.Join("..", "uikit", "testdata", "bench", "about"))
	if err != nil {
		ctx.Destroy()
		renderer.Destroy()
		window.Destroy()
		ttf.Quit()
		sdl.Quit()
		b.Fatalf("frozen About theme: %v", err)
	}
	store, err := render.NewTextureStoreBudget(renderer, 0)
	if err != nil {
		ctx.Destroy()
		renderer.Destroy()
		window.Destroy()
		ttf.Quit()
		sdl.Quit()
		b.Fatalf("About App texture store: %v", err)
	}
	images := uikit.NewTextureImages(store, nil)
	services, database := newMarkupTestServices(b, ctx, pkg, "", store, images)
	app := newTestApp(b, fullTestApp, &App{ctx: ctx, d: Deps{
		GraphicsName: "test", FontDatabase: database, ThemePackage: pkg, ThemeImages: images, Markup: services,
		Store: store, Viewport: render.NewViewport(store, false),
	}})
	addAssets(b, app, assets.NewLocalFetcher([]string{b.TempDir()}), b.TempDir())
	app.d.Pump = render.NewPump(store, app.d.Results, app.d.Cache, app.d.Folders, nil)
	mixer, _ := (host.AudioDevices{}).OpenMixer()
	app.d.Audio = render.NewAudio(app.d.Media, app.d.Results, mixer)
	app.updateChecked = true
	app.activeState().presenceInit = true
	app.uiScalePct = benchAboutAppScalePct
	app.d.Prefs.Update(func(settings *config.Settings) {
		settings.UIScaleAutoOn = false
		settings.UIScalePct = benchAboutAppScalePct
	})
	ctx.Scale.SetUI(benchAboutAppScalePct)
	app.navigation.Go(ScreenAbout)
	app.about.init(app, func(string) error { return nil })
	deadline := time.Now().Add(aboutTestWait)
	for {
		services.Poll()
		_, imageReady := store.Get(uikit.ThemeImageKey(pkg.Name, mayoImagePath))
		if app.about.screen != nil && imageReady {
			break
		}
		if time.Now().After(deadline) {
			app.d.Audio.Close()
			store.Purge()
			ctx.Destroy()
			renderer.Destroy()
			window.Destroy()
			ttf.Quit()
			sdl.Quit()
			b.Fatal("About template or Mayo image did not arrive")
		}
		time.Sleep(aboutTestPollGap)
	}
	fixture := &aboutAppScrollBenchmark{
		app: app, ctx: ctx, renderer: renderer, now: time.Unix(1, 0),
		wheels: [benchAboutAppDirections]sdl.MouseWheelEvent{
			{Type: sdl.MOUSEWHEEL, Y: benchAboutAppWheelDown},
			{Type: sdl.MOUSEWHEEL, Y: benchAboutAppWheelUp},
		},
		logicalW: benchAboutAppLogicalW,
		logicalH: benchAboutAppLogicalH,
	}
	app.d.now = func() time.Time { return fixture.now }
	cleanup := func() {
		app.d.Audio.Close()
		store.Purge()
		ctx.Destroy()
		renderer.Destroy()
		window.Destroy()
		ttf.Quit()
		sdl.Quit()
	}
	fixture.frame(-1)
	fixture.now = fixture.now.Add(time.Second)
	if !app.about.screen.SetScroll(aboutScrollID, layout.Point{Y: benchAboutAppInitialScroll}) {
		cleanup()
		b.Fatal("About scroll area missing")
	}
	rect, ok := app.about.screen.RectForID(aboutScrollID)
	if !ok {
		cleanup()
		b.Fatal("About scroll rectangle missing")
	}
	fixture.pointer = sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}
	for index := 0; index < benchAboutAppWarmSteps; index++ {
		before, _ := app.about.screen.RectForID(aboutTestTitleID)
		fixture.frame(index)
		after, _ := app.about.screen.RectForID(aboutTestTitleID)
		if after.Y == before.Y {
			cleanup()
			b.Fatalf("About App scroll step %d did not move from %d", index, before.Y)
		}
	}
	return fixture, cleanup
}

func (b *aboutAppScrollBenchmark) frame(index int) {
	b.app.BeginToolFrames(frameHarnessDt)
	b.ctx.Frame.Begin(frameHarnessDt)
	pointAt(b.ctx, b.pointer.X, b.pointer.Y)
	b.now = b.now.Add(frameHarnessDt)
	if index >= 0 {
		b.app.HandleEvent(&b.wheels[index%len(b.wheels)])
	}
	b.app.SetAutoScaleFromWindow(benchAboutAppWindowW, benchAboutAppWindowH)
	scale := float32(b.app.UIScale()) / float32(uikit.DefaultScalePct)
	_ = b.renderer.SetScale(scale, scale)
	_ = b.renderer.SetDrawColor(0, 0, 0, screenBenchmarkOpaqueAlpha)
	_ = b.renderer.Clear()
	b.app.Frame(frameHarnessDt, b.logicalW, b.logicalH)
}

func benchmarkAboutAppScroll(b *testing.B, frames int) {
	fixture, cleanup := newAboutAppScrollBenchmark(b)
	defer cleanup()
	b.ReportAllocs()
	callsBefore := fixture.renderer.Calls()
	texturesBefore := fixture.renderer.TextureStats
	var effects uikit.EffectStats
	b.ResetTimer()
	for index := 0; index < b.N; index++ {
		for frame := 0; frame < frames; frame++ {
			step := index*frames + frame
			before, _ := fixture.app.about.screen.RectForID(aboutTestTitleID)
			fixture.frame(step)
			after, _ := fixture.app.about.screen.RectForID(aboutTestTitleID)
			if after.Y == before.Y {
				b.Fatalf("timed About App scroll step %d did not move from %d", step, before.Y)
			}
			effects.Misses += fixture.app.about.painter.Effects.Misses
			effects.Rasters += fixture.app.about.painter.Effects.Rasters
			effects.RasterBytes += fixture.app.about.painter.Effects.RasterBytes
		}
	}
	b.StopTimer()
	textures := sdl.TextureStats{
		Created:        fixture.renderer.TextureStats.Created - texturesBefore.Created,
		Destroyed:      fixture.renderer.TextureStats.Destroyed - texturesBefore.Destroyed,
		Updated:        fixture.renderer.TextureStats.Updated - texturesBefore.Updated,
		UploadedBytes:  fixture.renderer.TextureStats.UploadedBytes - texturesBefore.UploadedBytes,
		TargetSwitches: fixture.renderer.TextureStats.TargetSwitches - texturesBefore.TargetSwitches,
	}
	runs := float64(b.N * frames)
	suffix := "/op"
	if frames > 1 {
		suffix = "/frame"
		b.ReportMetric(float64(b.Elapsed().Nanoseconds())/runs, "ns/frame")
	}
	b.ReportMetric(float64(fixture.renderer.Calls()-callsBefore)/runs, "sdl-calls"+suffix)
	b.ReportMetric(float64(textures.Created)/runs, "textures-created"+suffix)
	b.ReportMetric(float64(textures.Destroyed)/runs, "textures-destroyed"+suffix)
	b.ReportMetric(float64(textures.Updated)/runs, "textures-updated"+suffix)
	b.ReportMetric(float64(textures.UploadedBytes)/runs, "bytes-uploaded"+suffix)
	b.ReportMetric(float64(textures.TargetSwitches)/runs, "render-target-switches"+suffix)
	b.ReportMetric(float64(effects.Misses)/runs, "effect-misses"+suffix)
	b.ReportMetric(float64(effects.Rasters)/runs, "effect-rasters"+suffix)
	b.ReportMetric(float64(effects.RasterBytes)/runs, "effect-raster-bytes"+suffix)
}

// BenchmarkAboutAppScrollStep measures one wheel step through App.Frame with the real renderer and no Present.
func BenchmarkAboutAppScrollStep(b *testing.B) { benchmarkAboutAppScroll(b, 1) }

// BenchmarkAboutAppScrollFrames measures a short alternating scroll sequence through App.Frame.
func BenchmarkAboutAppScrollFrames(b *testing.B) { benchmarkAboutAppScroll(b, benchAboutAppFrames) }
