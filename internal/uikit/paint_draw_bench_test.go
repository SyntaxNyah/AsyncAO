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
	aboutDrawWarmupFrames   = 3
	aboutDrawSettledAfter   = time.Second
	aboutDrawEntranceMid    = 150 * time.Millisecond
	aboutDrawEntranceStep   = 16 * time.Millisecond
	aboutDrawAlternate      = 2
	aboutDrawShadowSizes    = 50
	aboutDrawShadowMinSize  = 64
	aboutDrawShadowOrigin   = 10
	aboutDrawShadowRadius   = 6
	aboutDrawShadowBlur     = 8
	aboutDrawShadowSpread   = 1
	aboutDrawShadowRed      = 32
	aboutDrawShadowGreen    = 64
	aboutDrawShadowBlue     = 96
	aboutDrawShadowAlpha    = 128
	aboutDrawOutsidePointer = -1
)

type aboutDrawBenchmark struct {
	fixture  *aboutPaintFixture
	ctx      *Ctx
	painter  *Painter
	viewport layout.Rect
	times    aboutBenchTimes
}

func newAboutDrawBenchmark(b *testing.B, now time.Time) *aboutDrawBenchmark {
	b.Helper()
	fixture := buildAboutPaintFixture(b)
	ren, cleanup := newCaptureHarness(b)
	b.Cleanup(cleanup)
	ctx, err := NewCtx(ren, nil, texttest.New(b))
	if err != nil {
		b.Fatalf("NewCtx: %v", err)
	}
	b.Cleanup(ctx.Destroy)
	viewport := layout.Rect{W: harnessW, H: harnessH}
	fixture.instance.BeginFrame(ctx, viewport, render.PresentedTime(now))
	fonts := fontSourceFunc(func(_ style.FontKey, text string) *ttf.Font { return ctx.Fonts.ChromeFaceFor(text) })
	return &aboutDrawBenchmark{fixture: fixture, ctx: ctx, painter: NewPainter(ctx, nil, fonts), viewport: viewport}
}

func (f *aboutDrawBenchmark) draw() {
	started := time.Now()
	effectTestClear(f.ctx)
	f.painter.Paint(&f.fixture.instance.draw)
	f.times.build += time.Since(started)
	f.times.submitTo(f.ctx.Ren)
}

func BenchmarkAboutDrawFrame(b *testing.B) {
	fixture := newAboutDrawBenchmark(b, time.Unix(0, 0).Add(aboutDrawSettledAfter))
	for range aboutDrawWarmupFrames {
		fixture.fixture.instance.BeginFrame(fixture.ctx, fixture.viewport, render.PresentedTime(time.Unix(0, 0).Add(aboutDrawSettledAfter)))
		fixture.draw()
	}
	timesBefore := fixture.times
	for b.Loop() {
		fixture.fixture.instance.BeginFrame(fixture.ctx, fixture.viewport, render.PresentedTime(time.Unix(0, 0).Add(aboutDrawSettledAfter)))
		fixture.draw()
	}
	reportAboutBenchTimes(b, fixture.times.since(timesBefore), 1)
}

func BenchmarkAboutDrawHoverFrame(b *testing.B) {
	start := time.Unix(0, 0).Add(aboutDrawSettledAfter)
	fixture := newAboutDrawBenchmark(b, start)
	var events [aboutDrawAlternate]sdl.MouseMotionEvent
	found := false
	for _, node := range fixture.fixture.instance.nodes {
		if node.template.tag != "button" {
			continue
		}
		rect := fixture.fixture.instance.nodeRect(node)
		point := sdl.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}
		if point.X < 0 || point.Y < 0 || point.X >= int32(fixture.viewport.W) || point.Y >= int32(fixture.viewport.H) {
			continue
		}
		if fixture.fixture.instance.hitNode(layout.Point{X: float32(point.X), Y: float32(point.Y)}) != node {
			continue
		}
		events[0] = sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: point.X, Y: point.Y}
		events[1] = sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: aboutDrawOutsidePointer, Y: aboutDrawOutsidePointer}
		found = true
		break
	}
	if !found {
		b.Fatal("no visible About button for hover benchmark")
	}
	for index := range aboutDrawWarmupFrames {
		fixture.fixture.instance.HandleEvent(fixture.ctx, &events[index%len(events)])
		fixture.fixture.instance.BeginFrame(fixture.ctx, fixture.viewport, render.PresentedTime(start))
		fixture.draw()
	}
	index := 0
	timesBefore := fixture.times
	for b.Loop() {
		fixture.fixture.instance.HandleEvent(fixture.ctx, &events[index%len(events)])
		fixture.fixture.instance.BeginFrame(fixture.ctx, fixture.viewport, render.PresentedTime(start))
		fixture.draw()
		index++
	}
	reportAboutBenchTimes(b, fixture.times.since(timesBefore), 1)
}

func BenchmarkAboutDrawEntranceFrame(b *testing.B) {
	start := time.Unix(0, 0)
	fixture := newAboutDrawBenchmark(b, start.Add(aboutDrawEntranceMid))
	for index := range aboutDrawWarmupFrames {
		now := start.Add(aboutDrawEntranceMid + time.Duration(index%aboutDrawAlternate)*aboutDrawEntranceStep)
		fixture.fixture.instance.BeginFrame(fixture.ctx, fixture.viewport, render.PresentedTime(now))
		fixture.draw()
	}
	index := 0
	timesBefore := fixture.times
	for b.Loop() {
		now := start.Add(aboutDrawEntranceMid + time.Duration(index%aboutDrawAlternate)*aboutDrawEntranceStep)
		fixture.fixture.instance.BeginFrame(fixture.ctx, fixture.viewport, render.PresentedTime(now))
		fixture.draw()
		index++
	}
	reportAboutBenchTimes(b, fixture.times.since(timesBefore), 1)
}

func benchmarkShadowSizes(b *testing.B, fullReference bool) {
	ren, cleanup := newCaptureHarness(b)
	b.Cleanup(cleanup)
	ctx, err := NewCtx(ren, nil, texttest.New(b))
	if err != nil {
		b.Fatalf("NewCtx: %v", err)
	}
	b.Cleanup(ctx.Destroy)
	painter := NewPainter(ctx, nil, nil)
	list := &DrawList{Ops: make([]DrawOp, aboutDrawShadowSizes), window: layout.Rect{W: harnessW, H: harnessH}}
	for index := range list.Ops {
		list.Ops[index] = DrawOp{
			Kind:   DrawShadow,
			Rect:   layout.Rect{X: aboutDrawShadowOrigin, Y: aboutDrawShadowOrigin, W: float32(aboutDrawShadowMinSize + index), H: float32(aboutDrawShadowMinSize + aboutDrawShadowSizes - 1 - index)},
			Color:  style.Color{R: aboutDrawShadowRed, G: aboutDrawShadowGreen, B: aboutDrawShadowBlue, A: aboutDrawShadowAlpha},
			Radius: aboutDrawShadowRadius, Blur: aboutDrawShadowBlur, Spread: aboutDrawShadowSpread,
		}
	}
	run := func() {
		if !fullReference {
			painter.Paint(list)
			ren.Submit()
			return
		}
		for index := range list.Ops {
			painter.shadowFull(list.Ops[index])
		}
		ren.Submit()
	}
	if fullReference {
		painter.scale = 1
		painter.transform = identityPaintTransform()
		painter.opacity = 1
		ctx.Draw.device = true
		ctx.Draw.opacity = 1
		_ = ren.SetScale(1, 1)
	}
	for range aboutDrawWarmupFrames {
		run()
	}
	for b.Loop() {
		run()
	}
}

func BenchmarkShadowSizes(b *testing.B) {
	benchmarkShadowSizes(b, false)
}

func BenchmarkShadowSizesFullReference(b *testing.B) {
	benchmarkShadowSizes(b, true)
}
