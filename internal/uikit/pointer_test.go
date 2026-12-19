package uikit

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// TestBlockPointer pins the round trip: it blanks the live pointer, is
// idempotent (a second block must NOT save the blanked state), and restores the
// original on unblock — the heart of the non-blocking box's input isolation.
func TestBlockPointer(t *testing.T) {
	c := &Ctx{mouseX: 100, mouseY: 50, clicked: true, rightClicked: true, mouseDown: true, wheelY: 3}
	c.BlockPointer()
	if c.mouseX != -1 || c.mouseY != -1 || c.Clicked() || c.RightClicked() || c.MouseDown() || c.Wheel() != 0 {
		t.Fatalf("BlockPointer must blank the pointer, got x=%d clk=%v wheel=%d", c.mouseX, c.Clicked(), c.Wheel())
	}
	c.BlockPointer() // idempotent: must not overwrite the saved real state with the blank
	c.UnblockPointer()
	if c.mouseX != 100 || c.mouseY != 50 || !c.Clicked() || !c.RightClicked() || !c.MouseDown() || c.Wheel() != 3 {
		t.Fatalf("UnblockPointer must restore the original, got x=%d clk=%v wheel=%d", c.mouseX, c.Clicked(), c.Wheel())
	}
	c.UnblockPointer() // no-op when not blocked
	if c.mouseX != 100 {
		t.Fatal("double unblock must be a no-op")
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
	if !c.WheelTaken() {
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
