package uikit

import (
	"github.com/SyntaxNyah/AsyncAO/internal/text/texttest"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	benchAboutScrollWindowW              = int32(2582)
	benchAboutScrollWindowH              = int32(1390)
	benchAboutScrollScalePct             = 135
	benchAboutScrollScale                = 1.35
	benchAboutScrollFrames               = 8
	benchAboutScrollWarmSteps            = 4
	benchAboutEntranceWarmFrames         = 2
	benchAboutScrollInitial              = 0
	benchAboutScrollHoverOffset          = 1500
	benchAboutScrollStartSec             = 1
	benchAboutScrollDirections           = 2
	benchAboutScrollID                   = "about-scroll"
	benchAboutScrollWheelDown            = -1
	benchAboutScrollWheelUp              = 1
	benchAboutScrollSettleCap            = 4096
	benchAboutScrollSettleStable         = 1
	benchAboutScrollEntranceSettleStable = 16
	benchAboutScrollHoverWarm            = 8
	benchAboutScrollStillCap             = 16
)

type aboutBenchMode uint8

const (
	aboutBenchScroll aboutBenchMode = iota
	aboutBenchEntrance
	aboutBenchHover
)

type aboutBenchOptions struct {
	start         time.Time
	warmSteps     int
	initialScroll float32
	hover         bool
}

type aboutBenchTimes struct {
	build  time.Duration
	submit time.Duration
}

func (t *aboutBenchTimes) submitTo(ren *sdl.Renderer) {
	started := time.Now()
	ren.Submit()
	t.submit += time.Since(started)
}

func (t aboutBenchTimes) since(before aboutBenchTimes) aboutBenchTimes {
	return aboutBenchTimes{build: t.build - before.build, submit: t.submit - before.submit}
}

func reportAboutBenchTimes(b *testing.B, elapsed aboutBenchTimes, frames int) {
	b.ReportMetric(float64(elapsed.build)/float64(b.N), "ns/op")
	b.ReportMetric(float64(elapsed.submit)/float64(b.N)/float64(time.Millisecond), "submit-ms/op")
	if frames > 1 {
		b.ReportMetric(float64(elapsed.build)/float64(b.N*frames), "ns/frame")
	}
}

type aboutScrollBenchmark struct {
	instance *ScreenInstance
	ctx      *Ctx
	painter  *Painter
	viewport layout.Rect
	wheels   [benchAboutScrollDirections]sdl.MouseWheelEvent
	motions  [benchAboutScrollDirections]sdl.MouseMotionEvent
	pointer  sdl.MouseMotionEvent
	nextStep int
	now      time.Time
	times    aboutBenchTimes
}

func newAboutScrollBenchmarkWithOptions(b testing.TB, options aboutBenchOptions) (*aboutScrollBenchmark, func()) {
	b.Helper()
	if err := sdl.Init(sdl.INIT_VIDEO | sdl.INIT_EVENTS); err != nil {
		b.Fatalf("SDL init: %v", err)
	}
	if err := ttf.Init(); err != nil {
		sdl.Quit()
		b.Fatalf("SDL_ttf init: %v", err)
	}
	window, err := sdl.CreateWindow("About scroll benchmark", 0, 0, benchAboutScrollWindowW, benchAboutScrollWindowH, sdl.WINDOW_HIDDEN)
	if err != nil {
		ttf.Quit()
		sdl.Quit()
		b.Fatalf("About benchmark window: %v", err)
	}
	renderer, err := sdl.CreateRenderer(window, -1, sdl.RENDERER_SOFTWARE)
	if err != nil {
		window.Destroy()
		ttf.Quit()
		sdl.Quit()
		b.Fatalf("About benchmark renderer: %v", err)
	}
	ctx, err := NewCtx(renderer, nil, texttest.New(b))
	if err != nil {
		renderer.Destroy()
		window.Destroy()
		ttf.Quit()
		sdl.Quit()
		b.Fatalf("About benchmark context: %v", err)
	}
	worker := newSyncRasterWorker()
	ctx.SetRasterWorker(worker)
	cleanup := func() {
		worker.close()
		ctx.Destroy()
		renderer.Destroy()
		window.Destroy()
		ttf.Quit()
		sdl.Quit()
	}
	ctx.Scale.SetUI(benchAboutScrollScalePct)
	ctx.Window.Set(window)
	_ = renderer.SetScale(benchAboutScrollScale, benchAboutScrollScale)
	fixture := buildBenchAboutPaintFixture(b)
	benchmark := &aboutScrollBenchmark{
		instance: fixture.instance,
		ctx:      ctx,
		viewport: layout.Rect{
			W: float32(benchAboutScrollWindowW) / benchAboutScrollScale,
			H: float32(benchAboutScrollWindowH) / benchAboutScrollScale,
		},
		wheels: [benchAboutScrollDirections]sdl.MouseWheelEvent{
			{Type: sdl.MOUSEWHEEL, Y: benchAboutScrollWheelDown},
			{Type: sdl.MOUSEWHEEL, Y: benchAboutScrollWheelUp},
		},
		now: options.start,
	}
	benchmark.painter = NewPainter(ctx, nil, fontSourceFunc(func(_ style.FontKey, text string) *ttf.Font {
		return ctx.Fonts.ChromeFaceFor(text)
	}))
	ctx.Layers.SetWindowRect(sdl.Rect{W: int32(benchmark.viewport.W), H: int32(benchmark.viewport.H)})
	benchmark.instance.BeginFrame(ctx, benchmark.viewport, render.PresentedTime(benchmark.now))
	hasScrollbar := false
	for _, op := range benchmark.instance.draw.Ops {
		hasScrollbar = hasScrollbar || op.Kind == DrawScrollbar
	}
	if !hasScrollbar {
		cleanup()
		b.Fatal("About real-size benchmark has no scrollbar")
	}
	if !benchmark.instance.SetScroll(benchAboutScrollID, layout.Point{Y: options.initialScroll}) {
		cleanup()
		b.Fatal("About scroll area missing")
	}
	rect, ok := benchmark.instance.RectForID(benchAboutScrollID)
	if !ok {
		cleanup()
		b.Fatal("About scroll rectangle missing")
	}
	benchmark.pointer = sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}
	if options.warmSteps == 0 {
		benchmark.frame(-1)
	}
	for index := 0; index < options.warmSteps; index++ {
		if options.hover {
			benchmark.frame(-1)
			continue
		}
		before := benchmark.scrollOffset()
		benchmark.step(index)
		if benchmark.scrollOffset() == before {
			hit := benchmark.instance.hitNode(benchmark.instance.pointer(benchmark.ctx))
			cleanup()
			if hit != nil {
				b.Fatalf("About scroll step %d did not move from %v; pointer hit %q <%s>", index, before, hit.template.id, hit.template.tag)
			}
			b.Fatalf("About scroll step %d did not move from %v; pointer hit no node", index, before)
		}
	}
	if options.hover && !benchmark.findHoverTargets() {
		cleanup()
		b.Fatal("About benchmark found fewer than two visible hover targets")
	}
	benchmark.nextStep = options.warmSteps
	return benchmark, cleanup
}

func (b *aboutScrollBenchmark) scrollOffset() float32 {
	for _, node := range b.instance.nodes {
		if node.template.id == benchAboutScrollID && node.box >= 0 && int(node.box) < len(b.instance.scroll) {
			return b.instance.scroll[node.box].Y
		}
	}
	return 0
}

func (b *aboutScrollBenchmark) findHoverTargets() bool {
	count := 0
	var nodes [benchAboutScrollDirections]*instanceNode
	for _, node := range b.instance.nodes {
		if node.template.tag != "button" {
			continue
		}
		rect := b.instance.nodeRect(node)
		point := sdl.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}
		if b.instance.hitNode(layout.Point{X: float32(point.X), Y: float32(point.Y)}) != node {
			continue
		}
		if count == 1 && node.parent == nodes[0].parent {
			continue
		}
		nodes[count] = node
		b.motions[count] = sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: point.X, Y: point.Y}
		count++
		if count == len(b.motions) {
			return true
		}
	}
	return false
}

func (b *aboutScrollBenchmark) frame(index int) {
	started := time.Now()
	b.ctx.Frame.Begin(frameHarnessDt)
	pointAt(b.ctx, b.pointer.X, b.pointer.Y)
	b.now = b.now.Add(frameHarnessDt)
	if index >= 0 {
		b.instance.HandleEvent(b.ctx, &b.wheels[index%len(b.wheels)])
	}
	b.instance.BeginFrame(b.ctx, b.viewport, render.PresentedTime(b.now))
	b.instance.Paint(b.painter)
	b.times.build += time.Since(started)
	b.times.submitTo(b.ctx.Ren)
}

func (b *aboutScrollBenchmark) step(index int) { b.frame(index) }

func (b *aboutScrollBenchmark) hover(index int) {
	started := time.Now()
	b.ctx.Frame.Begin(frameHarnessDt)
	b.now = b.now.Add(frameHarnessDt)
	b.instance.HandleEvent(b.ctx, &b.motions[index%len(b.motions)])
	b.instance.BeginFrame(b.ctx, b.viewport, render.PresentedTime(b.now))
	b.instance.Paint(b.painter)
	b.times.build += time.Since(started)
	b.times.submitTo(b.ctx.Ren)
}

func settleAboutScrollBenchmark(fixture *aboutScrollBenchmark, mode aboutBenchMode) bool {
	if mode == aboutBenchHover {
		for frame := 0; frame < benchAboutScrollHoverWarm; frame++ {
			step := fixture.nextStep
			fixture.nextStep++
			fixture.hover(step)
		}
		return true
	}
	stable := 0
	stableNeeded := benchAboutScrollSettleStable
	if mode == aboutBenchEntrance {
		stableNeeded = benchAboutScrollEntranceSettleStable
	}
	for frame := 0; frame < benchAboutScrollSettleCap; frame++ {
		step := fixture.nextStep
		fixture.nextStep++
		switch mode {
		case aboutBenchScroll:
			fixture.frame(-1) // Let the last warm-up animation finish before measuring animated frames.
		case aboutBenchEntrance:
			fixture.frame(-1)
		case aboutBenchHover:
			fixture.hover(step)
		}
		if !fixture.instance.Preparing(fixture.ctx) && fixture.painter.Effects.Misses == 0 {
			stable++
		} else {
			stable = 0
		}
		if stable >= stableNeeded {
			return true
		}
	}
	return false
}

func benchmarkAboutScroll(b *testing.B, frames int, mode aboutBenchMode) {
	options := aboutBenchOptions{
		start: time.Unix(benchAboutScrollStartSec, 0), warmSteps: benchAboutScrollWarmSteps, initialScroll: benchAboutScrollInitial,
	}
	switch mode {
	case aboutBenchEntrance:
		options.start = time.Unix(0, 0)
		options.warmSteps = 0
	case aboutBenchHover:
		options.initialScroll = benchAboutScrollHoverOffset
		options.hover = true
	}
	fixture, cleanup := newAboutScrollBenchmarkWithOptions(b, options)
	defer cleanup()
	if mode == aboutBenchEntrance {
		for frame := 0; frame < benchAboutEntranceWarmFrames; frame++ {
			fixture.frame(-1)
		}
	}
	if !settleAboutScrollBenchmark(fixture, mode) {
		b.Fatal("About benchmark raster work did not settle")
	}
	b.ReportAllocs()
	callsBefore := fixture.ctx.Ren.Calls()
	texturesBefore := fixture.ctx.Ren.TextureStats
	var effects EffectStats
	still := 0
	timesBefore := fixture.times
	for b.Loop() {
		for frame := 0; frame < frames; frame++ {
			step := fixture.nextStep
			fixture.nextStep++
			switch mode {
			case aboutBenchScroll:
				before := fixture.scrollOffset()
				fixture.step(step)
				if fixture.scrollOffset() == before {
					still++
					if still >= benchAboutScrollStillCap {
						b.Fatalf("timed About scroll stalled for %d frames at %v", still, before)
					}
				} else {
					still = 0
				}
			case aboutBenchEntrance:
				fixture.frame(-1)
			case aboutBenchHover:
				fixture.hover(step)
			}
			effects.Misses += fixture.painter.Effects.Misses
			effects.Rasters += fixture.painter.Effects.Rasters
			effects.RasterBytes += fixture.painter.Effects.RasterBytes
		}
	}
	reportAboutBenchTimes(b, fixture.times.since(timesBefore), frames)
	textures := sdl.TextureStats{
		Created:        fixture.ctx.Ren.TextureStats.Created - texturesBefore.Created,
		Destroyed:      fixture.ctx.Ren.TextureStats.Destroyed - texturesBefore.Destroyed,
		Updated:        fixture.ctx.Ren.TextureStats.Updated - texturesBefore.Updated,
		UploadedBytes:  fixture.ctx.Ren.TextureStats.UploadedBytes - texturesBefore.UploadedBytes,
		TargetSwitches: fixture.ctx.Ren.TextureStats.TargetSwitches - texturesBefore.TargetSwitches,
	}
	runs := float64(b.N * frames)
	suffix := "/op"
	if frames > 1 {
		suffix = "/frame"
	}
	b.ReportMetric(float64(fixture.ctx.Ren.Calls()-callsBefore)/runs, "sdl-calls"+suffix)
	b.ReportMetric(float64(textures.Created)/runs, "textures-created"+suffix)
	b.ReportMetric(float64(textures.Destroyed)/runs, "textures-destroyed"+suffix)
	b.ReportMetric(float64(textures.Updated)/runs, "textures-updated"+suffix)
	b.ReportMetric(float64(textures.UploadedBytes)/runs, "bytes-uploaded"+suffix)
	b.ReportMetric(float64(textures.TargetSwitches)/runs, "render-target-switches"+suffix)
	b.ReportMetric(float64(effects.Misses)/runs, "effect-misses"+suffix)
	b.ReportMetric(float64(effects.Rasters)/runs, "effect-rasters"+suffix)
	b.ReportMetric(float64(effects.RasterBytes)/runs, "effect-raster-bytes"+suffix)
}

// BenchmarkAboutScrollStep measures input, frame update and a software paint at the real window and display scale.
func BenchmarkAboutScrollStep(b *testing.B) { benchmarkAboutScroll(b, 1, aboutBenchScroll) }

// BenchmarkAboutScrollFrames measures a short alternating animated-scroll sequence with the scrollbar visible.
func BenchmarkAboutScrollFrames(b *testing.B) {
	benchmarkAboutScroll(b, benchAboutScrollFrames, aboutBenchScroll)
}

// BenchmarkAboutEntranceFrames measures the frozen page's opacity and translate entrance after its first paint.
func BenchmarkAboutEntranceFrames(b *testing.B) {
	benchmarkAboutScroll(b, benchAboutScrollFrames, aboutBenchEntrance)
}

// BenchmarkAboutHoverStep measures pointer input, restyle and paint while hover moves between two cards.
func BenchmarkAboutHoverStep(b *testing.B) { benchmarkAboutScroll(b, 1, aboutBenchHover) }
