package uikit

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

func wheelTestFrame(c *Ctx, events ...sdl.Event) {
	c.BeginFrame(0)
	c.BeginDraw()
	for _, ev := range events {
		c.HandleEvent(ev)
	}
}

func wheelTestMotion(x, y int32) sdl.Event {
	return &sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: x, Y: y}
}

func wheelTestWheel(ticks int32) sdl.Event {
	return &sdl.MouseWheelEvent{Type: sdl.MOUSEWHEEL, Y: ticks}
}

func wheelTestClick(c *Ctx, x, y int32, button uint8) {
	c.HandleEvent(&sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONDOWN, Button: button, X: x, Y: y})
	c.HandleEvent(&sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONUP, Button: button, X: x, Y: y})
}

func wheelTestOpenDropdown(c *Ctx, id WidgetID, r sdl.Rect, options []string) {
	x, y := r.X+r.W/2, r.Y+r.H/2
	wheelTestFrame(c, wheelTestMotion(x, y))
	wheelTestClick(c, x, y, sdl.BUTTON_LEFT)
	c.Dropdown(id, r, options, 0)
	wheelTestFrame(c, wheelTestMotion(x, y))
	c.Dropdown(id, r, options, 0)
}

func TestWheelGoesToTopmostScrollable(t *testing.T) {
	const (
		regionSize  = int32(200)
		underOffset = int32(20)
		wheelPoint  = int32(50)
		wheelTicks  = int32(3)
	)
	c := &Ctx{}
	top := sdl.Rect{W: regionSize, H: regionSize}
	under := sdl.Rect{X: underOffset, Y: underOffset, W: regionSize, H: regionSize}
	wheelTestFrame(c, wheelTestMotion(wheelPoint, wheelPoint), wheelTestWheel(wheelTicks))

	if got := c.WheelIn(top); got != wheelTicks {
		t.Fatalf("topmost WheelIn = %d, want %d", got, wheelTicks)
	}
	if got := c.WheelIn(under); got != 0 {
		t.Fatalf("WheelIn beneath the topmost region = %d, want 0", got)
	}
}

func TestWheelDoesNotFallThroughModal(t *testing.T) {
	const (
		controlX    = int32(20)
		controlY    = int32(20)
		controlW    = int32(80)
		controlH    = int32(20)
		optionCount = ddMaxVisibleRows + 1
		listInset   = int32(1)
		downTicks   = int32(-1)
	)
	c := drawnCtx(t)
	id := ID("wheel-modal")
	control := sdl.Rect{X: controlX, Y: controlY, W: controlW, H: controlH}
	options := make([]string, optionCount)
	under := sdl.Rect{W: harnessW, H: harnessH}
	wheelTestOpenDropdown(c, id, control, options)
	if got := c.OpenDropdown(); got != id {
		t.Fatalf("open dropdown = %v, want %v", got, id)
	}
	if !c.Modal() {
		t.Fatal("an open dropdown must hold the modal pointer fence")
	}

	listX, listY := control.X+listInset, control.Y+control.H+listInset
	wheelTestFrame(c, wheelTestMotion(listX, listY))
	wheelTestClick(c, listX, listY, sdl.BUTTON_RIGHT)
	c.Dropdown(id, control, options, 0)
	if !c.OverOpenDropdown() {
		t.Fatal("the test point must be over the open list")
	}
	before, ok := c.DropdownRowRightClicked(id)
	if !ok || before != 0 {
		t.Fatalf("row before wheel = %d, ok = %v; want row 0, true", before, ok)
	}

	wheelTestFrame(c, wheelTestMotion(listX, listY), wheelTestWheel(downTicks))
	wheelTestClick(c, listX, listY, sdl.BUTTON_RIGHT)
	c.Dropdown(id, control, options, 0)
	after, ok := c.DropdownRowRightClicked(id)
	if !ok || after != before+1 {
		t.Fatalf("row after wheel = %d, ok = %v; want row %d, true", after, ok, before+1)
	}
	if got := c.WheelIn(under); got != 0 {
		t.Fatalf("WheelIn beneath the open list = %d, want 0", got)
	}

	outsideX, outsideY := int32(harnessW-1), int32(harnessH-1)
	wheelTestFrame(c, wheelTestMotion(outsideX, outsideY), wheelTestWheel(downTicks))
	c.Dropdown(id, control, options, 0)
	if c.OverOpenDropdown() {
		t.Fatal("the outside test point must not be over the open list")
	}
	if got := c.WheelIn(under); got != 0 {
		t.Fatalf("WheelIn beneath the modal outside its list = %d, want 0", got)
	}
}
