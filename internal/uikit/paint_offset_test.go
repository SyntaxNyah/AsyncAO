package uikit

import (
	"slices"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	offsetTestWidth     = 120
	offsetTestHeight    = 100
	offsetTestBoxW      = 80
	offsetTestBoxH      = 40
	offsetTestDeltaX    = 3
	offsetTestDeltaY    = -20
	offsetTestScale     = 2
	offsetTestPointX    = 9
	offsetTestPointY    = 11
	offsetTestOutsideX  = -5
	offsetTestOutsideY  = 90
	offsetTestSteps     = 6
	offsetTestAlternate = 2
)

func TestOffsetChildrenStickyMatchesFreshLayout(t *testing.T) {
	const (
		viewportSize   = 120
		stickyHeight   = 20
		contentHeight  = 200
		scrollOffset   = 30
		pointNear      = 10
		pointStickyEnd = 25
		pointContent   = 80
		pointOutside   = 200
	)
	newTree := func() (layout.Tree, layout.Scroll) {
		styles := []style.Computed{resolvedPaintStyle(t), resolvedPaintStyle(t), resolvedPaintStyle(t)}
		styles[0].Display = style.DisplayFlex
		styles[0].Flex.Direction = style.FlexColumn
		styles[0].Overflow = style.OverflowScroll
		styles[0].Width = style.Length{Value: viewportSize, Unit: style.Px}
		styles[0].Height = style.Length{Value: viewportSize, Unit: style.Px}
		styles[1].Position = style.PositionSticky
		styles[1].Height = style.Length{Value: stickyHeight, Unit: style.Px}
		styles[1].Background.Color = style.Color{R: alphaOpaque, A: alphaOpaque}
		styles[2].Height = style.Length{Value: contentHeight, Unit: style.Px}
		styles[2].Background.Color = style.Color{B: alphaOpaque, A: alphaOpaque}
		tree := layout.Tree{Boxes: []layout.Box{
			{Style: &styles[0], Kids: []int32{1, 2}},
			{Style: &styles[1], Text: "sticky"},
			{Style: &styles[2], Text: "content"},
		}}
		scroll := make(layout.Scroll, len(tree.Boxes))
		layout.Layout(&tree, layout.Rect{W: viewportSize, H: viewportSize}, paintMeasurer{}, scroll)
		return tree, scroll
	}
	shiftedTree, shiftedScroll := newTree()
	freshTree, freshScroll := newTree()
	var shifted DrawList
	if !shifted.Build(&shiftedTree, nil) {
		t.Fatal("initial build")
	}
	shiftedScroll[0].Y = scrollOffset
	freshScroll[0].Y = scrollOffset
	if !shifted.OffsetChildren(&shiftedTree, 0, layout.Point{Y: -scrollOffset}) {
		t.Fatal("offset sticky subtree")
	}
	layout.Layout(&freshTree, layout.Rect{W: viewportSize, H: viewportSize}, paintMeasurer{}, freshScroll)
	var fresh DrawList
	if !fresh.Build(&freshTree, nil) {
		t.Fatal("fresh build")
	}
	if !slices.Equal(shifted.Ops, fresh.Ops) {
		t.Fatalf("shifted sticky ops differ from fresh layout\nshifted: %+v\nfresh:   %+v", shifted.Ops, fresh.Ops)
	}
	points := [...]layout.Point{
		{X: pointNear, Y: pointNear}, {X: pointNear, Y: pointStickyEnd},
		{X: pointNear, Y: pointContent}, {X: pointOutside, Y: pointOutside},
	}
	for _, point := range points {
		gotNode, gotOK := shifted.HitTest(point)
		wantNode, wantOK := fresh.HitTest(point)
		if gotNode != wantNode || gotOK != wantOK {
			t.Errorf("HitTest(%v) = %d, %v; fresh layout = %d, %v", point, gotNode, gotOK, wantNode, wantOK)
		}
	}
	for node := range freshTree.Boxes {
		gotRect, gotOK := shifted.NodeRect(int32(node))
		wantRect, wantOK := fresh.NodeRect(int32(node))
		if gotRect != wantRect || gotOK != wantOK {
			t.Errorf("NodeRect(%d) = %v, %v; fresh layout = %v, %v", node, gotRect, gotOK, wantRect, wantOK)
		}
	}
}

func TestOffsetChildrenMatchesFullBuild(t *testing.T) {
	styles := []style.Computed{resolvedPaintStyle(t), resolvedPaintStyle(t), resolvedPaintStyle(t), resolvedPaintStyle(t)}
	styles[0].Display = style.DisplayFlex
	styles[0].Flex.Direction = style.FlexColumn
	styles[0].Overflow = style.OverflowScroll
	styles[1].Width = style.Length{Value: offsetTestBoxW, Unit: style.Px}
	styles[1].Height = style.Length{Value: offsetTestBoxH, Unit: style.Px}
	styles[1].Scale = [2]float32{offsetTestScale, offsetTestScale}
	styles[1].Background.Color = style.Color{R: alphaOpaque, A: alphaOpaque}
	styles[2].Width = style.Length{Value: offsetTestBoxW, Unit: style.Px}
	styles[2].Height = style.Length{Value: offsetTestBoxH, Unit: style.Px}
	styles[2].Background.Color = style.Color{G: alphaOpaque, A: alphaOpaque}
	styles[3].Width = style.Length{Value: offsetTestBoxW, Unit: style.Px}
	styles[3].Height = style.Length{Value: offsetTestBoxH, Unit: style.Px}
	styles[3].Background.Color = style.Color{B: alphaOpaque, A: alphaOpaque}
	tree := layout.Tree{Boxes: []layout.Box{
		{Style: &styles[0], Kids: []int32{1, 3}},
		{Style: &styles[1], Kids: []int32{2}},
		{Style: &styles[2], Text: "child"},
		{Style: &styles[3]},
	}}
	viewport := layout.Rect{W: offsetTestWidth, H: offsetTestHeight}
	layout.Layout(&tree, viewport, paintMeasurer{}, nil)
	var shifted DrawList
	if !shifted.Build(&tree, nil) {
		t.Fatal("initial build")
	}
	delta := layout.Point{X: offsetTestDeltaX, Y: offsetTestDeltaY}
	points := [...]layout.Point{
		{X: offsetTestPointX, Y: offsetTestPointY},
		{X: offsetTestOutsideX, Y: offsetTestOutsideY},
		{X: offsetTestPointX + shifted.window.W, Y: offsetTestPointY + shifted.window.H},
	}
	for step := 0; step < offsetTestSteps; step++ {
		stepDelta := delta
		if step%offsetTestAlternate == 1 {
			stepDelta.X = -stepDelta.X
			stepDelta.Y = -stepDelta.Y
		}
		if !shifted.OffsetChildren(&tree, 0, stepDelta) {
			t.Fatalf("offset children at step %d", step)
		}
		var full DrawList
		if !full.Build(&tree, nil) {
			t.Fatal("reference build")
		}
		if !slices.Equal(shifted.Ops, full.Ops) {
			t.Fatalf("shifted ops differ from full build at step %d\nshifted: %+v\nfull:    %+v", step, shifted.Ops, full.Ops)
		}
		for _, point := range points {
			gotNode, gotOK := shifted.HitTest(point)
			wantNode, wantOK := full.HitTest(point)
			if gotNode != wantNode || gotOK != wantOK {
				t.Errorf("step %d HitTest(%v) = %d, %v; full build = %d, %v", step, point, gotNode, gotOK, wantNode, wantOK)
			}
		}
		for node := range tree.Boxes {
			gotRect, gotOK := shifted.NodeRect(int32(node))
			wantRect, wantOK := full.NodeRect(int32(node))
			if gotRect != wantRect || gotOK != wantOK {
				t.Errorf("step %d NodeRect(%d) = %v, %v; full build = %v, %v", step, node, gotRect, gotOK, wantRect, wantOK)
			}
		}
	}
}
