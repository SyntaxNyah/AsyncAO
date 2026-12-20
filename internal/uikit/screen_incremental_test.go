package uikit

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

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
