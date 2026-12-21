package ui

import (
	"github.com/SyntaxNyah/AsyncAO/internal/text/texttest"
	"path/filepath"
	"runtime"
	runtimeMetrics "runtime/metrics"
	"slices"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/metrics"
	"github.com/SyntaxNyah/AsyncAO/internal/platform/host"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
)

const (
	benchAboutAppWindowW       = int32(2582)
	benchAboutAppWindowH       = int32(1390)
	benchAboutAppScalePct      = 135
	benchAboutAppScale         = 1.35
	benchAboutAppLogicalW      = int32(1912)
	benchAboutAppLogicalH      = int32(1029)
	benchAboutAppFrames        = 8
	benchAboutAppWarmSteps     = 4
	benchAboutAppInitialScroll = 0
	benchAboutAppWheelDown     = -1
	benchAboutAppWheelUp       = 1
	benchAboutAppDirections    = 2
	benchAboutAppColdFrameCap  = 512
	benchAboutAppP99           = 99
	benchAboutAppPercent       = 100
	benchAboutAppSlowFrame     = 8 * time.Millisecond
	benchAboutAppSettleCap     = 4096
	benchAboutAppSettleStable  = 2
	benchAboutAppSettleGap     = time.Millisecond
	benchAboutAppStillCap      = 16
	benchAboutAppRefresh       = 5560 * time.Microsecond
	benchAboutAppRecordWindow  = 2 * time.Second
	benchAboutAppOpenFrames    = int(benchAboutAppRecordWindow / benchAboutAppRefresh)
	benchAboutAppRecordCap     = 1024
	benchAboutAppScrollCap     = 512
	benchAboutAppFrameBudget   = 4 * time.Millisecond
	benchAboutAppGCMetric      = "/cpu/classes/gc/pause:cpu-seconds"
)

type aboutAppBenchTimes struct {
	build  time.Duration
	submit time.Duration
}

func (t *aboutAppBenchTimes) submitTo(ren *sdl.Renderer) time.Duration {
	started := time.Now()
	ren.Submit()
	elapsed := time.Since(started)
	t.submit += elapsed
	return elapsed
}

func (t aboutAppBenchTimes) since(before aboutAppBenchTimes) aboutAppBenchTimes {
	return aboutAppBenchTimes{build: t.build - before.build, submit: t.submit - before.submit}
}

func reportAboutAppBenchTimes(b *testing.B, elapsed aboutAppBenchTimes, frames int) {
	b.ReportMetric(float64(elapsed.build)/float64(b.N), "ns/op")
	b.ReportMetric(float64(elapsed.submit)/float64(b.N)/float64(time.Millisecond), "submit-ms/op")
	if frames > 1 {
		b.ReportMetric(float64(elapsed.build)/float64(b.N*frames), "ns/frame")
	}
}

type aboutAppScrollBenchmark struct {
	app        *App
	ctx        *uikit.Ctx
	renderer   *sdl.Renderer
	now        time.Time
	wheels     [benchAboutAppDirections]sdl.MouseWheelEvent
	pointer    sdl.MouseMotionEvent
	nextStep   int
	logicalW   int32
	logicalH   int32
	dt         time.Duration
	beforeApp  time.Duration
	appFrame   time.Duration
	lastSubmit time.Duration
	times      aboutAppBenchTimes
}

type aboutAppBenchSession struct {
	active bool
}

// quit leaves a shared SDL session running until the benchmark process exits.
func (s *aboutAppBenchSession) quit() {
	if s != nil {
		return
	}
	ttf.Quit()
	sdl.Quit()
}

type aboutAppBenchOptions struct {
	warmSteps  int
	layoutOnly bool
	lobby      bool
	session    *aboutAppBenchSession
}

func newAboutAppScrollBenchmark(b testing.TB) (*aboutAppScrollBenchmark, func()) {
	b.Helper()
	return newAboutAppScrollBenchmarkWithOptions(b, aboutAppBenchOptions{warmSteps: benchAboutAppWarmSteps})
}

func newAboutAppScrollBenchmarkWithOptions(b testing.TB, options aboutAppBenchOptions) (*aboutAppScrollBenchmark, func()) {
	b.Helper()
	session := options.session
	if session == nil || !session.active {
		if err := sdl.Init(sdl.INIT_VIDEO | sdl.INIT_EVENTS); err != nil {
			b.Fatalf("SDL init: %v", err)
		}
		if err := ttf.Init(); err != nil {
			sdl.Quit()
			b.Fatalf("SDL_ttf init: %v", err)
		}
		if session != nil {
			session.active = true
		}
	}
	window, err := sdl.CreateWindow("About App benchmark", 0, 0, benchAboutAppWindowW, benchAboutAppWindowH, sdl.WINDOW_HIDDEN)
	if err != nil {
		session.quit()
		b.Fatalf("About App window: %v", err)
	}
	renderer, err := sdl.CreateRenderer(window, -1, sdl.RENDERER_SOFTWARE)
	if err != nil {
		window.Destroy()
		session.quit()
		b.Fatalf("About App renderer: %v", err)
	}
	ctx, err := uikit.NewCtx(renderer, nil, texttest.New(b))
	if err != nil {
		renderer.Destroy()
		window.Destroy()
		session.quit()
		b.Fatalf("About App context: %v", err)
	}
	ctx.Window.Set(window)
	pkg, err := theme.LoadPackage(filepath.Join("..", "uikit", "testdata", "bench", "about"))
	if err != nil {
		ctx.Destroy()
		renderer.Destroy()
		window.Destroy()
		session.quit()
		b.Fatalf("frozen About theme: %v", err)
	}
	store, err := render.NewTextureStoreBudget(renderer, 0)
	if err != nil {
		ctx.Destroy()
		renderer.Destroy()
		window.Destroy()
		session.quit()
		b.Fatalf("About App texture store: %v", err)
	}
	images := uikit.NewTextureImages(store, nil)
	services, database := newMarkupTestServices(b, ctx, pkg, "", store, images)
	app := newTestApp(b, fullTestApp, &App{ctx: ctx, d: Deps{
		GraphicsName: "test", FontDatabase: database, ThemeImages: images, Markup: services,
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
	if options.lobby {
		app.navigation.Go(ScreenLobby)
	} else {
		app.navigation.Go(ScreenAbout)
	}
	app.about.init(app, func(string) error { return nil })
	deadline := time.Now().Add(aboutTestWait)
	for {
		services.Poll()
		_, imageReady := store.Get(uikit.ThemeImageKey(pkg.Name, mayoImagePath))
		if app.about.screen != nil && imageReady {
			break
		}
		if time.Now().After(deadline) {
			services.Close()
			app.d.Audio.Close()
			store.Purge()
			ctx.Destroy()
			renderer.Destroy()
			window.Destroy()
			session.quit()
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
		services.Close()
		app.CloseFontDatabase()
		app.d.Audio.Close()
		store.Purge()
		ctx.Destroy()
		renderer.Destroy()
		window.Destroy()
		session.quit()
	}
	if options.lobby {
		return fixture, cleanup
	}
	if options.layoutOnly {
		top := app.topChromeH()
		app.about.begin(layout.Rect{Y: float32(top), W: float32(fixture.logicalW), H: float32(max(0, fixture.logicalH-top))}, render.PresentedTime(fixture.now))
	} else {
		fixture.frame(-1)
		fixture.now = fixture.now.Add(time.Second)
	}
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
	for index := 0; index < options.warmSteps; index++ {
		before, _ := app.about.screen.RectForID(aboutTestTitleID)
		fixture.frame(index)
		after, _ := app.about.screen.RectForID(aboutTestTitleID)
		if after.Y == before.Y {
			cleanup()
			b.Fatalf("About App scroll step %d did not move from %d", index, before.Y)
		}
	}
	fixture.nextStep = options.warmSteps
	if !options.layoutOnly {
		stable := 0
		for frame := 0; frame < benchAboutAppSettleCap; frame++ {
			fixture.frame(-1) // Settle the last warm-up animation without adding another wheel target.
			fixture.nextStep++
			if !app.about.screen.Preparing(app.ctx) && app.about.painter.Effects.Misses == 0 {
				stable++
			} else {
				stable = 0
			}
			if stable >= benchAboutAppSettleStable {
				return fixture, cleanup
			}
			time.Sleep(benchAboutAppSettleGap)
		}
		cleanup()
		b.Fatal("About App raster work did not settle")
	}
	return fixture, cleanup
}

func (b *aboutAppScrollBenchmark) frame(index int) {
	dt := b.dt
	if dt <= 0 {
		dt = frameHarnessDt
	}
	started := time.Now()
	b.app.BeginToolFrames(dt)
	b.ctx.Frame.Begin(dt)
	pointAt(b.ctx, b.pointer.X, b.pointer.Y)
	b.now = b.now.Add(dt)
	if index >= 0 {
		b.app.HandleEvent(&b.wheels[index%len(b.wheels)])
	}
	b.app.SetAutoScaleFromWindow(benchAboutAppWindowW, benchAboutAppWindowH)
	scale := float32(b.app.UIScale()) / float32(uikit.DefaultScalePct)
	_ = b.renderer.SetScale(scale, scale)
	_ = b.renderer.SetDrawColor(0, 0, 0, screenBenchmarkOpaqueAlpha)
	_ = b.renderer.Clear()
	appStarted := time.Now()
	b.beforeApp = appStarted.Sub(started)
	b.app.Frame(dt, b.logicalW, b.logicalH)
	appEnd := time.Now()
	b.appFrame = appEnd.Sub(appStarted)
	b.times.build += appEnd.Sub(started)
	b.lastSubmit = b.times.submitTo(b.renderer)
}

func benchmarkAboutAppScroll(b *testing.B, frames int) {
	fixture, cleanup := newAboutAppScrollBenchmark(b)
	defer cleanup()
	b.ReportAllocs()
	callsBefore := fixture.renderer.Calls()
	texturesBefore := fixture.renderer.TextureStats
	var effects uikit.EffectStats
	still := 0
	timesBefore := fixture.times
	for b.Loop() {
		for frame := 0; frame < frames; frame++ {
			step := fixture.nextStep
			fixture.nextStep++
			before, _ := fixture.app.about.screen.RectForID(aboutTestTitleID)
			fixture.frame(step)
			after, _ := fixture.app.about.screen.RectForID(aboutTestTitleID)
			if after.Y == before.Y {
				still++
				if still >= benchAboutAppStillCap {
					b.Fatalf("timed About App scroll stalled for %d frames at %d", still, before.Y)
				}
			} else {
				still = 0
			}
			effects.Misses += fixture.app.about.painter.Effects.Misses
			effects.Rasters += fixture.app.about.painter.Effects.Rasters
			effects.RasterBytes += fixture.app.about.painter.Effects.RasterBytes
		}
	}
	reportAboutAppBenchTimes(b, fixture.times.since(timesBefore), frames)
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

// BenchmarkAboutAppColdOpen measures the first complete App frame from a cold About draw list.
func BenchmarkAboutAppColdOpen(b *testing.B) {
	var total, worst time.Duration
	var worstSteps metrics.FrameSteps
	var totalTimes aboutAppBenchTimes
	for b.Loop() {
		iterationStarted := time.Now()
		fixture, cleanup := newAboutAppScrollBenchmarkWithOptions(b, aboutAppBenchOptions{layoutOnly: true})
		timesBefore := fixture.times
		fixture.frame(-1)
		frameTimes := fixture.times.since(timesBefore)
		total += frameTimes.build
		if frameTimes.build > worst {
			worst = frameTimes.build
			worstSteps = fixture.ctx.FrameSteps
		}
		totalTimes.build += time.Since(iterationStarted) - frameTimes.submit
		totalTimes.submit += frameTimes.submit
		cleanup()
	}
	reportAboutAppBenchTimes(b, totalTimes, 1)
	b.ReportMetric(float64(total)/float64(b.N)/float64(time.Millisecond), "first-frame-ms")
	b.ReportMetric(float64(worst)/float64(time.Millisecond), "max-ms")
	step, stepTime := worstSteps.Worst()
	b.Logf("worst open step=%s step-ms=%.3f steps=%+v", step, float64(stepTime)/float64(time.Millisecond), worstSteps)
}

type aboutAppColdFrame struct {
	step     int
	elapsed  time.Duration
	steps    metrics.FrameSteps
	effects  uikit.EffectStats
	textures sdl.TextureStats
}

// BenchmarkAboutAppColdScroll scrolls a fresh About page to its bottom and reports the worst and p99 frame CPU times.
func BenchmarkAboutAppColdScroll(b *testing.B) {
	all := make([]time.Duration, 0, b.N*benchAboutAppColdFrameCap)
	records := make([]aboutAppColdFrame, 0, b.N*benchAboutAppColdFrameCap)
	var totalTimes aboutAppBenchTimes
	for b.Loop() {
		iterationStarted := time.Now()
		fixture, cleanup := newAboutAppScrollBenchmarkWithOptions(b, aboutAppBenchOptions{layoutOnly: true})
		frames := make([]time.Duration, benchAboutAppColdFrameCap)
		count := 0
		fixture.frame(-1) // Cold open is measured separately; scrolling starts with offscreen caches still cold.
		for step := 1; step < benchAboutAppColdFrameCap; step++ {
			before, _ := fixture.app.about.screen.RectForID(aboutTestTitleID)
			texturesBefore := fixture.renderer.TextureStats
			fixture.app.about.screen.SetScroll(aboutScrollID, layout.Point{Y: float32(step * uikit.ScrollStepPx)})
			buildBefore := fixture.times.build
			fixture.frame(-1)
			elapsed := fixture.times.build - buildBefore
			frames[count] = elapsed
			afterTextures := fixture.renderer.TextureStats
			records = append(records, aboutAppColdFrame{
				step: step, elapsed: elapsed, steps: fixture.ctx.FrameSteps, effects: fixture.app.about.painter.Effects,
				textures: sdl.TextureStats{
					Created: afterTextures.Created - texturesBefore.Created, Destroyed: afterTextures.Destroyed - texturesBefore.Destroyed,
					Updated: afterTextures.Updated - texturesBefore.Updated, UploadedBytes: afterTextures.UploadedBytes - texturesBefore.UploadedBytes,
					TargetSwitches: afterTextures.TargetSwitches - texturesBefore.TargetSwitches,
				},
			})
			count++
			after, _ := fixture.app.about.screen.RectForID(aboutTestTitleID)
			if step > 0 && after.Y == before.Y {
				break
			}
		}
		all = append(all, frames[:count]...)
		totalTimes.build += time.Since(iterationStarted) - fixture.times.submit
		totalTimes.submit += fixture.times.submit
		cleanup()
		if count == benchAboutAppColdFrameCap {
			b.Fatal("About cold scroll did not reach the bottom")
		}
	}
	reportAboutAppBenchTimes(b, totalTimes, 1)
	for _, record := range records {
		if record.elapsed >= benchAboutAppSlowFrame {
			step, stepTime := record.steps.Worst()
			b.Logf("slow step=%d ms=%.3f worst-step=%s step-ms=%.3f steps=%+v effects=%+v textures=%+v",
				record.step, float64(record.elapsed)/float64(time.Millisecond), step, float64(stepTime)/float64(time.Millisecond), record.steps, record.effects, record.textures)
		}
	}
	slices.Sort(all)
	if len(all) == 0 {
		b.Fatal("About cold scroll recorded no frames")
	}
	p99 := all[(len(all)*benchAboutAppP99+benchAboutAppPercent-1)/benchAboutAppPercent-1]
	b.ReportMetric(float64(all[len(all)-1])/float64(time.Millisecond), "max-ms")
	b.ReportMetric(float64(p99)/float64(time.Millisecond), "p99-ms")
	b.ReportMetric(float64(len(all)), "frames")
}

type aboutAppTimedFrame struct {
	phase     string
	frame     int
	elapsed   time.Duration
	total     time.Duration
	beforeApp time.Duration
	appFrame  time.Duration
	submit    time.Duration
	gcPause   time.Duration
	steps     metrics.FrameSteps
}

func worstAboutAppFrame(records []aboutAppTimedFrame, phase string) (aboutAppTimedFrame, bool) {
	var worst aboutAppTimedFrame
	found := false
	for _, record := range records {
		if record.phase == phase && (!found || record.elapsed > worst.elapsed) {
			worst, found = record, true
		}
	}
	return worst, found
}

// BenchmarkAboutAppOpenAndFirstScroll records the real App at 180 Hz from the open through a top-to-bottom wheel scroll.
func BenchmarkAboutAppOpenAndFirstScroll(b *testing.B) {
	var worstOpen, worstScroll time.Duration
	var slowOpen, slowScroll int
	firstMissing := 0
	// The process owns the shared SDL session; every fixture closes its fonts, mixer and renderer.
	session := &aboutAppBenchSession{}
	for iteration := 0; iteration < b.N; iteration++ {
		func() {
			fixture, cleanup := newAboutAppScrollBenchmarkWithOptions(b, aboutAppBenchOptions{lobby: true, session: session})
			defer cleanup()
			fixture.dt = benchAboutAppRefresh
			fixture.frame(-1) // One lobby frame starts preparation before the open request.
			fixture.app.openAbout()
			records := make([]aboutAppTimedFrame, 0, benchAboutAppRecordCap)
			seenAbout := false
			var gcSamples [1]runtimeMetrics.Sample
			gcSamples[0].Name = benchAboutAppGCMetric
			procs := float64(runtime.GOMAXPROCS(0))
			readGC := func() time.Duration {
				runtimeMetrics.Read(gcSamples[:])
				return time.Duration(gcSamples[0].Value.Float64() * float64(time.Second) / procs)
			}
			record := func(phase string, wheel, frame int) {
				started := time.Now()
				gcBefore := readGC()
				fixture.frame(wheel)
				gcPause := readGC() - gcBefore
				total := time.Since(started)
				if phase == "open" && fixture.app.Screen() == ScreenAbout && !seenAbout {
					seenAbout = true
					firstMissing = max(firstMissing, fixture.app.about.painter.Missing)
				}
				elapsed := fixture.beforeApp + fixture.appFrame // Software Submit is the headless fixture's pixel raster, not App CPU.
				if len(records) >= benchAboutAppRecordCap {
					b.Fatal("About frame recording cap reached")
				}
				records = append(records, aboutAppTimedFrame{
					phase: phase, frame: frame, elapsed: elapsed, total: total, beforeApp: fixture.beforeApp,
					appFrame: fixture.appFrame, submit: fixture.lastSubmit, gcPause: gcPause, steps: fixture.ctx.FrameSteps,
				})
				if elapsed > benchAboutAppFrameBudget {
					if phase == "open" {
						slowOpen++
					} else {
						slowScroll++
					}
				}
				time.Sleep(benchAboutAppSettleGap) // Real time lets the real theme worker drain between fake-clock frames.
			}
			for frame := 0; frame < benchAboutAppOpenFrames; frame++ {
				record("open", -1, frame)
			}
			if !seenAbout {
				b.Fatal("About did not open within the two-second recording window")
			}
			rect, ok := fixture.app.about.screen.RectForID(aboutScrollID)
			if !ok {
				b.Fatal("About scroll rectangle missing after open")
			}
			fixture.pointer = sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}
			fixture.app.about.screen.SetScroll(aboutScrollID, layout.Point{Y: benchAboutAppInitialScroll})
			still, moved := 0, false
			for frame := 0; frame < benchAboutAppScrollCap; frame++ {
				before, _ := fixture.app.about.screen.RectForID(aboutTestTitleID)
				record("scroll", 0, frame)
				after, _ := fixture.app.about.screen.RectForID(aboutTestTitleID)
				if after.Y == before.Y {
					still++
				} else {
					still, moved = 0, true
				}
				if still >= benchAboutAppStillCap {
					break
				}
			}
			if !moved || still < benchAboutAppStillCap {
				b.Fatalf("About wheel scroll did not reach the bottom: moved=%t still=%d", moved, still)
			}
			for frame := 0; fixture.app.about.screen.Preparing(fixture.ctx); frame++ {
				if frame >= benchAboutAppScrollCap {
					b.Fatal("About raster work did not drain after the scroll")
				}
				fixture.frame(-1)
				time.Sleep(benchAboutAppSettleGap)
			}
			openWorst, openOK := worstAboutAppFrame(records, "open")
			scrollWorst, scrollOK := worstAboutAppFrame(records, "scroll")
			if !openOK || !scrollOK {
				b.Fatal("About open/scroll recording is incomplete")
			}
			openStep, openStepTime := openWorst.steps.Worst()
			scrollStep, scrollStepTime := scrollWorst.steps.Worst()
			b.Logf("open worst frame=%d cpu-ms=%.3f total=%s before=%s app=%s submit=%s gc=%s step=%s step-ms=%.3f steps=%+v", openWorst.frame, float64(openWorst.elapsed)/float64(time.Millisecond), openWorst.total, openWorst.beforeApp, openWorst.appFrame, openWorst.submit, openWorst.gcPause, openStep, float64(openStepTime)/float64(time.Millisecond), openWorst.steps)
			b.Logf("scroll worst frame=%d cpu-ms=%.3f total=%s before=%s app=%s submit=%s gc=%s step=%s step-ms=%.3f steps=%+v", scrollWorst.frame, float64(scrollWorst.elapsed)/float64(time.Millisecond), scrollWorst.total, scrollWorst.beforeApp, scrollWorst.appFrame, scrollWorst.submit, scrollWorst.gcPause, scrollStep, float64(scrollStepTime)/float64(time.Millisecond), scrollWorst.steps)
			worstOpen = max(worstOpen, openWorst.elapsed)
			worstScroll = max(worstScroll, scrollWorst.elapsed)
		}()
	}
	b.ReportMetric(float64(worstOpen)/float64(time.Millisecond), "open-max-ms")
	b.ReportMetric(float64(worstScroll)/float64(time.Millisecond), "scroll-max-ms")
	b.ReportMetric(float64(slowOpen), "open-frames-over-budget")
	b.ReportMetric(float64(slowScroll), "scroll-frames-over-budget")
	b.ReportMetric(float64(firstMissing), "first-open-missing")
	if firstMissing != 0 {
		b.Errorf("first About frame left %d text or effect items missing", firstMissing)
	}
	if worstOpen > benchAboutAppFrameBudget {
		b.Errorf("About open used %s on the main thread, budget %s", worstOpen, benchAboutAppFrameBudget)
	}
	if worstScroll > benchAboutAppFrameBudget {
		b.Errorf("About first scroll used %s on the main thread, budget %s", worstScroll, benchAboutAppFrameBudget)
	}
}
