package uikit

import (
	"slices"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

func TestScreenInputChangesTheNextFrameDrawList(t *testing.T) {
	const (
		buttonWidth  = 100
		buttonHeight = 20
	)
	h := newScreenHarness(t, `<screen name="about"><button id="one">One</button></screen>`,
		`button { width: 100px; height: 20px; background: #000000; } button:hover { background: #ffffff; }`, nil, paintMeasurer{})
	h.ctx.Frame.Begin(frameHarnessDt)
	h.instance.HandleEvent(h.ctx, &sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: -1, Y: -1})
	h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
	before := slices.Clone(h.instance.draw.Ops)
	button := h.node("one")
	rect := h.instance.nodeRect(button)
	if rect.W != buttonWidth || rect.H != buttonHeight {
		t.Fatalf("button rect = %+v, want %dx%d", rect, buttonWidth, buttonHeight)
	}
	h.ctx.Frame.Begin(frameHarnessDt)
	h.instance.HandleEvent(h.ctx, &sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: rect.X + rect.W/2, Y: rect.Y + rect.H/2})
	h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
	if slices.Equal(before, h.instance.draw.Ops) {
		t.Fatal("the event did not change the very next frame's draw list")
	}
	white := style.Color{R: alphaOpaque, G: alphaOpaque, B: alphaOpaque, A: alphaOpaque}
	for _, op := range h.instance.draw.Ops {
		if op.Node == button.box && op.Kind == DrawFill && op.Color == white {
			return
		}
	}
	t.Fatal("the next frame did not contain the hover paint")
}

func TestHitIndexCapFallsBack(t *testing.T) {
	const (
		denseNodes  = 300
		denseSize   = 20
		densePoint  = 5
		denseWindow = 100
	)
	styles := make([]style.Computed, denseNodes+1)
	boxes := make([]layout.Box, denseNodes+1)
	styles[0] = resolvedPaintStyle(t)
	boxes[0].Style = &styles[0]
	boxes[0].Out = layout.Rect{W: denseWindow, H: denseWindow}
	for index := 1; index <= denseNodes; index++ {
		styles[index] = resolvedPaintStyle(t)
		styles[index].Background.Color = style.Color{R: alphaOpaque, A: alphaOpaque}
		boxes[index].Style = &styles[index]
		boxes[index].Out = layout.Rect{W: denseSize, H: denseSize}
		boxes[0].Kids = append(boxes[0].Kids, int32(index))
	}
	tree := layout.Tree{Boxes: boxes}
	var list DrawList
	if !list.Build(&tree, nil) {
		t.Fatal("build")
	}
	point := layout.Point{X: densePoint, Y: densePoint}
	wantNode, wantOK := list.hitTestFull(point, nil)
	gotNode, gotOK := list.HitTest(point)
	if gotNode != wantNode || gotOK != wantOK {
		t.Fatalf("capped HitTest = %d, %v; full walk = %d, %v", gotNode, gotOK, wantNode, wantOK)
	}
	if allocs := testing.AllocsPerRun(screenTestAllocRuns, func() { list.HitTest(point) }); allocs != 0 {
		t.Fatalf("capped fallback allocated %v times", allocs)
	}
}

func TestHitIndexWarmAllocs(t *testing.T) {
	h := newScreenHarness(t, screenTestMarkup, screenTestCSS, nil, paintMeasurer{})
	points := [...]layout.Point{{X: screenTestPointer, Y: screenTestPointer}, {X: screenTestElementW, Y: screenTestPointer}}
	for _, point := range points {
		h.instance.draw.HitTest(point)
	}
	allocs := testing.AllocsPerRun(screenTestAllocRuns, func() {
		for _, point := range points {
			h.instance.draw.HitTest(point)
		}
	})
	if allocs != 0 {
		t.Fatalf("warm indexed hit-tests allocated %v times", allocs)
	}
}

func TestScreenScrollWarmAllocs(t *testing.T) {
	const (
		wheelDown = -1
		wheelUp   = 1
	)
	h := newScreenHarness(t, screenTestMarkup, screenTestCSS, nil, paintMeasurer{})
	motion := sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: screenTestPointer, Y: screenTestPointer}
	wheels := [...]sdl.MouseWheelEvent{
		{Type: sdl.MOUSEWHEEL, Y: wheelDown},
		{Type: sdl.MOUSEWHEEL, Y: wheelUp},
	}
	run := func() {
		for index := range wheels {
			h.begin()
			h.instance.HandleEvent(h.ctx, &motion)
			h.instance.HandleEvent(h.ctx, &wheels[index])
		}
	}
	run()
	if allocs := testing.AllocsPerRun(screenTestAllocRuns, run); allocs != 0 {
		t.Fatalf("warm scrolling allocated %v times", allocs)
	}
}

func TestScreenScrollMatchesFreshLayoutAndHover(t *testing.T) {
	const (
		markup = `<screen name="about"><div id="scroll"><div id="sticky">Title</div><button id="first" class="row">First</button><button id="second" class="row">Second</button><button id="third" class="row">Third</button><button id="fourth" class="row">Fourth</button><button id="fifth" class="row">Fifth</button><button id="sixth" class="row">Sixth</button></div></screen>`
		css    = `
#scroll { width: 320px; height: 100px; overflow: scroll; display: flex; flex-direction: column; }
#sticky { position: sticky; top: 0; height: 20px; flex-shrink: 0; background: #ffffff; }
.row { width: 200px; height: 40px; flex-shrink: 0; background: #ffffff; }
.row:hover { background: #ff0000; }
`
		scrollOffset = 35
	)
	scrolled := newScreenHarness(t, markup, css, nil, paintMeasurer{})
	fresh := newScreenHarness(t, markup, css, nil, paintMeasurer{})
	if !scrolled.instance.SetScroll("scroll", layout.Point{Y: scrollOffset}) {
		t.Fatal("scroll element missing")
	}
	scroll := fresh.node("scroll")
	if scroll == nil {
		t.Fatal("fresh scroll element missing")
	}
	fresh.instance.scroll[scroll.box].Y = scrollOffset
	fresh.instance.tree.Boxes[0].Revision++
	layout.Layout(&fresh.instance.tree, screenTestViewport(), fresh.instance.measurer, fresh.instance.scroll)
	if !fresh.instance.draw.Build(&fresh.instance.tree, fresh.instance.paintNodes) {
		t.Fatal("fresh draw build")
	}
	fresh.instance.layoutNeeded = false
	fresh.instance.paintNeeded = false
	fresh.instance.boxesNeeded = false
	fresh.instance.clearChangedBoxes()
	freshRect, ok := fresh.instance.RectForID("second")
	if !ok {
		t.Fatal("fresh hover target missing")
	}
	point := layout.Point{X: float32(freshRect.X + freshRect.W/2), Y: float32(freshRect.Y + freshRect.H/2)}
	motion := sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: int32(point.X), Y: int32(point.Y)}
	scrolled.ctx.Frame.Begin(frameHarnessDt)
	fresh.ctx.Frame.Begin(frameHarnessDt)
	scrolled.instance.HandleEvent(scrolled.ctx, &motion)
	fresh.instance.HandleEvent(fresh.ctx, &motion)
	scrolled.instance.BeginFrame(scrolled.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
	fresh.instance.BeginFrame(fresh.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
	if !slices.Equal(scrolled.instance.draw.Ops, fresh.instance.draw.Ops) {
		for index := 0; index < min(len(scrolled.instance.draw.Ops), len(fresh.instance.draw.Ops)); index++ {
			got := scrolled.instance.draw.Ops[index]
			want := fresh.instance.draw.Ops[index]
			if got != want {
				t.Fatalf("draw op %d = %+v, fresh = %+v", index, got, want)
			}
		}
		t.Fatalf("draw op count = %d, fresh = %d", len(scrolled.instance.draw.Ops), len(fresh.instance.draw.Ops))
	}
	if len(scrolled.instance.hovered) != len(fresh.instance.hovered) {
		t.Fatalf("hover chain length = %d, fresh = %d", len(scrolled.instance.hovered), len(fresh.instance.hovered))
	}
	for index := range scrolled.instance.hovered {
		got := scrolled.instance.hovered[index]
		want := fresh.instance.hovered[index]
		if got.template.id != want.template.id || got.box != want.box || got.state != want.state {
			t.Errorf("hover %d = %q box %d state %v, fresh = %q box %d state %v",
				index, got.template.id, got.box, got.state, want.template.id, want.box, want.state)
		}
	}
	for _, id := range []string{"sticky", "second"} {
		got, gotOK := scrolled.instance.RectForID(id)
		want, wantOK := fresh.instance.RectForID(id)
		if got != want || gotOK != wantOK {
			t.Errorf("RectForID(%q) = %v, %v; fresh = %v, %v", id, got, gotOK, want, wantOK)
		}
	}
	gotHit := scrolled.instance.hitNode(point)
	wantHit := fresh.instance.hitNode(point)
	if gotHit == nil || wantHit == nil || gotHit.box != wantHit.box {
		t.Errorf("scrolled hit = %v, fresh hit = %v", gotHit, wantHit)
	}
}
