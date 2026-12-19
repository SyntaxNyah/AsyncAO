package uikit

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

func TestHidePointerRoundTrip(t *testing.T) {
	const (
		pointerTestX     = int32(100)
		pointerTestY     = int32(50)
		pointerTestWheel = int32(3)
	)
	r := sdl.Rect{X: pointerTestX - 1, Y: pointerTestY - 1, W: layerTestW, H: layerTestH}
	id := ID("hide-pointer-round-trip")
	c := &Ctx{mouseX: pointerTestX, mouseY: pointerTestY, downX: pointerTestX, downY: pointerTestY,
		clicked: true, rightClicked: true, mouseDown: true, pressFresh: true, wheelY: pointerTestWheel, capture: id}
	outer := c.HidePointer()
	inner := c.HidePointer()
	c.RestorePointer(inner)
	x, y := c.Mouse()
	if x != -1 || y != -1 || c.RightClicked() || c.MouseDown() || c.Pressed() || c.WheelIn(r) != 0 {
		t.Fatal("a hidden pointer must be absent from every raw read")
	}
	if c.Pressable(id, r, PressOpts{}).Clicked {
		t.Fatal("a hidden pointer clicked a widget")
	}
	c.RestorePointer(outer)
	x, y = c.Mouse()
	if x != pointerTestX || y != pointerTestY || !c.RightClicked() || !c.MouseDown() || !c.Pressed() || c.WheelIn(r) != pointerTestWheel {
		t.Fatal("restoring the pointer must restore every raw read")
	}
	if !c.Pressable(id, r, PressOpts{}).Clicked {
		t.Fatal("the restored click did not reach its widget")
	}
}

// TestWheelInSingleConsumer pins that two stacked scroll regions can't both
// take the same frame's wheel: the first hovered WheelIn wins, every later
// one (an overlapped list underneath) reads 0.
func TestWheelInSingleConsumer(t *testing.T) {
	c := &Ctx{mouseX: 50, mouseY: 50, wheelY: 3}
	top := sdl.Rect{X: 0, Y: 0, W: 200, H: 200}
	under := sdl.Rect{X: 0, Y: 0, W: 400, H: 400} // fully overlaps `top`

	if got := c.WheelIn(top); got != 3 {
		t.Fatalf("first hovered WheelIn = %d, want 3", got)
	}
	if got := c.WheelIn(under); got != 0 {
		t.Fatalf("second overlapping WheelIn = %d, want 0 (wheel already consumed)", got)
	}
	if !c.wheelTaken {
		t.Error("a consumed wheel must be marked taken for the page-level handlers")
	}

	// A miss must NOT consume: cursor outside the first region leaves the
	// wheel for the region actually under the pointer.
	c2 := &Ctx{mouseX: 300, mouseY: 300, wheelY: -2}
	if got := c2.WheelIn(top); got != 0 {
		t.Fatalf("unhovered WheelIn = %d, want 0", got)
	}
	if got := c2.WheelIn(under); got != -2 {
		t.Fatalf("hovered WheelIn after a miss = %d, want -2", got)
	}
}
