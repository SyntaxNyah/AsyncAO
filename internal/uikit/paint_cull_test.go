package uikit

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	cullTestWindowW           = 120
	cullTestWindowH           = 100
	cullTestBoxSize           = 20
	cullTestInsideX           = 15
	cullTestInsideY           = 15
	cullTestOutsideX          = 205
	cullTestOutsideY          = 15
	cullTestPartialY          = 95
	cullTestScrolledY         = 205
	cullTestOrigin            = 10
	cullTestOutsideOrigin     = 200
	cullTestPartialOrigin     = 90
	cullTestRootTranslate     = 10
	cullTestAnimatedTranslate = 20
)

func cullTestTree(t *testing.T, overflow style.Overflow, outside layout.Rect) layout.Tree {
	t.Helper()
	root := resolvedPaintStyle(t)
	root.Overflow = overflow
	inside := resolvedPaintStyle(t)
	inside.Background.Color = style.Color{G: alphaOpaque, A: alphaOpaque}
	outsideStyle := resolvedPaintStyle(t)
	outsideStyle.Background.Color = style.Color{R: alphaOpaque, A: alphaOpaque}
	window := layout.Rect{W: cullTestWindowW, H: cullTestWindowH}
	return layout.Tree{Boxes: []layout.Box{
		{Style: &root, Kids: []int32{1, 2}, Out: window, Content: window, Clip: window},
		{Style: &inside, Out: layout.Rect{X: cullTestOrigin, Y: cullTestOrigin, W: cullTestBoxSize, H: cullTestBoxSize}, Content: layout.Rect{X: cullTestOrigin, Y: cullTestOrigin, W: cullTestBoxSize, H: cullTestBoxSize}},
		{Style: &outsideStyle, Out: outside, Content: outside},
	}}
}

func clearCullTest(c *Ctx) {
	_ = c.Ren.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
	_ = c.Ren.SetDrawColor(0, 0, 0, alphaOpaque)
	_ = c.Ren.Clear()
}

func TestPaintCullingSkipsWindowAndKeepsVisiblePixels(t *testing.T) {
	c := drawnCtx(t)
	c.Scale.SetUI(DefaultScalePct)
	outside := layout.Rect{X: cullTestOutsideOrigin, Y: cullTestOrigin, W: cullTestBoxSize, H: cullTestBoxSize}
	tree := cullTestTree(t, style.OverflowVisible, outside)
	var list DrawList
	if !list.Build(&tree, nil) {
		t.Fatal("build")
	}
	clearCullTest(c)
	reference := NewPainter(c, nil, nil)
	reference.cull = false
	reference.Paint(&list)
	insideWant := readPaintPixel(t, c.Ren, cullTestInsideX, cullTestInsideY)
	outsideWant := readPaintPixel(t, c.Ren, cullTestOutsideX, cullTestOutsideY)
	if outsideWant[0] != alphaOpaque {
		t.Fatal("unculled reference did not paint the outside box")
	}
	clearCullTest(c)
	NewPainter(c, nil, nil).Paint(&list)
	insideGot := readPaintPixel(t, c.Ren, cullTestInsideX, cullTestInsideY)
	outsideGot := readPaintPixel(t, c.Ren, cullTestOutsideX, cullTestOutsideY)
	if insideGot != insideWant {
		t.Fatalf("visible pixel changed: got %v, want %v", insideGot, insideWant)
	}
	if outsideGot == outsideWant || outsideGot[0] != 0 {
		t.Fatalf("outside pixel was not culled: got %v, unculled %v", outsideGot, outsideWant)
	}
}

func TestAnimatedValuesUseFullHitWalk(t *testing.T) {
	outside := layout.Rect{X: cullTestOutsideOrigin, Y: cullTestOrigin, W: cullTestBoxSize, H: cullTestBoxSize}
	tree := cullTestTree(t, style.OverflowVisible, outside)
	tree.Boxes[0].Translate = layout.Point{X: cullTestRootTranslate}
	var list DrawList
	if !list.Build(&tree, nil) {
		t.Fatal("build")
	}
	list.setValues(0, PaintValues{Fields: PaintValueTranslate, Translate: layout.Point{X: cullTestAnimatedTranslate}})
	if !list.hasAnimatedValues() {
		t.Fatal("animated value was not recorded")
	}
	rect, ok := list.NodeRect(1)
	if !ok {
		t.Fatal("animated node has no rect")
	}
	point := layout.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}
	wantNode, wantOK := list.hitTestFull(point, nil)
	node, ok := list.HitTest(point)
	if !wantOK || node != wantNode || ok != wantOK {
		t.Fatalf("animated HitTest = %d, %v; full walk = %d, %v", node, ok, wantNode, wantOK)
	}
	list.setValues(0, PaintValues{})
	if list.hasAnimatedValues() {
		t.Fatal("cleared animated value is still recorded")
	}
	rect, ok = list.NodeRect(1)
	if !ok {
		t.Fatal("static node has no rect")
	}
	point = layout.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}
	wantNode, wantOK = list.hitTestFull(point, nil)
	node, ok = list.HitTest(point)
	if !wantOK || node != wantNode || ok != wantOK {
		t.Fatalf("static HitTest = %d, %v; full walk = %d, %v", node, ok, wantNode, wantOK)
	}
}

func TestPaintCullingKeepsPartiallyClippedPixels(t *testing.T) {
	c := drawnCtx(t)
	c.Scale.SetUI(DefaultScalePct)
	outside := layout.Rect{X: cullTestOrigin, Y: cullTestPartialOrigin, W: cullTestBoxSize, H: cullTestBoxSize}
	tree := cullTestTree(t, style.OverflowScroll, outside)
	var list DrawList
	if !list.Build(&tree, nil) {
		t.Fatal("build")
	}
	clearCullTest(c)
	reference := NewPainter(c, nil, nil)
	reference.cull = false
	reference.Paint(&list)
	partialWant := readPaintPixel(t, c.Ren, cullTestInsideX, cullTestPartialY)
	outsideWant := readPaintPixel(t, c.Ren, cullTestInsideX, cullTestScrolledY)
	clearCullTest(c)
	NewPainter(c, nil, nil).Paint(&list)
	partialGot := readPaintPixel(t, c.Ren, cullTestInsideX, cullTestPartialY)
	outsideGot := readPaintPixel(t, c.Ren, cullTestInsideX, cullTestScrolledY)
	if partialGot != partialWant {
		t.Fatalf("partially visible pixel changed: got %v, want %v", partialGot, partialWant)
	}
	if outsideGot != outsideWant {
		t.Fatalf("clipped pixel changed: got %v, want %v", outsideGot, outsideWant)
	}
}
