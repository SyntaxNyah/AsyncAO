package uikit

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

func TestLayerBlocksPointerWithoutHidingRawState(t *testing.T) {
	c := NewBareCtx(nil, nil)
	r := layerTestRect()
	id := ID("layer-pointer")
	c.Layers.Open(id, LayerFloating, CloseOpts{})
	layerTestFrame(c, func() {
		if c.Layers.Begin(id, r) {
			c.Layers.End()
		}
	}, layerTestMotion(r.X+1, r.Y+1))
	c.Frame.BeginDraw()
	if c.Input.Hovering(r) {
		t.Fatal("the base layer saw the pointer beneath a floating layer")
	}
	if !c.Layers.Begin(id, r) {
		t.Fatal("the open floating layer did not begin")
	}
	if !c.Input.Hovering(r) {
		t.Fatal("the floating layer could not see its own pointer")
	}
	c.Layers.End()
	c.Frame.Finish()
	if x, y := c.Input.Mouse(); x != r.X+1 || y != r.Y+1 {
		t.Fatalf("raw Mouse = (%d,%d), want the real pointer", x, y)
	}
}

// TestWheelInSingleConsumer pins that two stacked scroll regions can't both
// take the same frame's wheel: the first hovered Input.WheelIn wins, every later
// one (an overlapped list underneath) reads 0.
func TestWheelInSingleConsumer(t *testing.T) {
	c := NewBareCtx(nil, nil)
	c.Input.mouseX, c.Input.mouseY, c.Input.wheelY = 50, 50, 3
	top := sdl.Rect{X: 0, Y: 0, W: 200, H: 200}
	under := sdl.Rect{X: 0, Y: 0, W: 400, H: 400}

	if got := c.Input.WheelIn(top); got != 3 {
		t.Fatalf("first hovered WheelIn = %d, want 3", got)
	}
	if got := c.Input.WheelIn(under); got != 0 {
		t.Fatalf("second overlapping WheelIn = %d, want 0 (wheel already consumed)", got)
	}
	if !c.Input.wheelTaken {
		t.Error("a consumed wheel must be marked taken for the page-level handlers")
	}

	c2 := NewBareCtx(nil, nil)
	c2.Input.mouseX, c2.Input.mouseY, c2.Input.wheelY = 300, 300, -2
	if got := c2.Input.WheelIn(top); got != 0 {
		t.Fatalf("unhovered WheelIn = %d, want 0", got)
	}
	if got := c2.Input.WheelIn(under); got != -2 {
		t.Fatalf("hovered WheelIn after a miss = %d, want -2", got)
	}
}
