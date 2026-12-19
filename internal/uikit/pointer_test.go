package uikit

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

func TestLayerBlocksPointerWithoutHidingRawState(t *testing.T) {
	c := &Ctx{}
	r := layerTestRect()
	id := ID("layer-pointer")
	layerTestFrame(c, func() {
		c.PushLayer(LayerFloating, id, r)
		c.PopLayer()
	}, layerTestMotion(r.X+1, r.Y+1))
	c.BeginDraw()
	if c.Hovering(r) {
		t.Fatal("the base layer saw the pointer beneath a floating layer")
	}
	c.PushLayer(LayerFloating, id, r)
	if !c.Hovering(r) {
		t.Fatal("the floating layer could not see its own pointer")
	}
	c.PopLayer()
	c.FinishFrame()
	if x, y := c.Mouse(); x != r.X+1 || y != r.Y+1 {
		t.Fatalf("raw Mouse = (%d,%d), want the real pointer", x, y)
	}
}

// TestWheelInSingleConsumer pins that two stacked scroll regions can't both
// take the same frame's wheel: the first hovered WheelIn wins, every later
// one (an overlapped list underneath) reads 0.
func TestWheelInSingleConsumer(t *testing.T) {
	c := &Ctx{mouseX: 50, mouseY: 50, wheelY: 3}
	top := sdl.Rect{X: 0, Y: 0, W: 200, H: 200}
	under := sdl.Rect{X: 0, Y: 0, W: 400, H: 400}

	if got := c.WheelIn(top); got != 3 {
		t.Fatalf("first hovered WheelIn = %d, want 3", got)
	}
	if got := c.WheelIn(under); got != 0 {
		t.Fatalf("second overlapping WheelIn = %d, want 0 (wheel already consumed)", got)
	}
	if !c.wheelTaken {
		t.Error("a consumed wheel must be marked taken for the page-level handlers")
	}

	c2 := &Ctx{mouseX: 300, mouseY: 300, wheelY: -2}
	if got := c2.WheelIn(top); got != 0 {
		t.Fatalf("unhovered WheelIn = %d, want 0", got)
	}
	if got := c2.WheelIn(under); got != -2 {
		t.Fatalf("hovered WheelIn after a miss = %d, want -2", got)
	}
}
