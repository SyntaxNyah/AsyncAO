package uikit

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// stampOpenDropdown fakes what dropdownEx stamps for an OPEN list, so the
// right-click hit test can be exercised without an SDL renderer.
func stampOpenDropdown(c *Ctx, id WidgetID, list sdl.Rect, rowH int32, rows int, scroll int32) {
	c.Layers.OpenDropdown(id, CloseOpts{})
	c.Dropdowns.ddHitID, c.Dropdowns.ddHitList, c.Dropdowns.ddHitRowH, c.Dropdowns.ddHitRows, c.Dropdowns.ddHitScroll = id, list, rowH, rows, scroll
}

// TestDropdownRowRightClicked pins the ONE additive Ctx method this feature
// added: it answers the row under the pointer for the OPEN list of `id`, and
// CONSUMES the click so it cannot leak to the widget under the list.
func TestDropdownRowRightClicked(t *testing.T) {
	list := sdl.Rect{X: 100, Y: 200, W: 120, H: 120}
	c := NewBareCtx(nil, nil) // 60px into the list → row 2 at rowH 30
	c.Input.mouseX, c.Input.mouseY = 150, 260
	effectsID := ID("effectsdd")
	stampOpenDropdown(c, effectsID, list, 30, 4, 0)

	if _, ok := c.Dropdowns.RowRightClicked(effectsID); ok {
		t.Fatal("no right-click this frame: nothing may fire")
	}
	rightClick(c)
	row, ok := c.Dropdowns.RowRightClicked(effectsID)
	if !ok || row != 2 {
		t.Fatalf("row = %d ok = %v, want row 2", row, ok)
	}
	if c.Input.RightClicked() {
		t.Error("the click must be CONSUMED — an unconsumed one leaks past the modal capture (the app's pointer blocking)")
	}

	// A different id must never answer for this list.
	rightClick(c)
	if _, ok := c.Dropdowns.RowRightClicked(ID("sfxdd")); ok {
		t.Error("a stale stamp answered for another dropdown id")
	}
	// Outside the list rect: not our click.
	pointAt(c, pointerX(c), 900)
	if _, ok := c.Dropdowns.RowRightClicked(effectsID); ok {
		t.Error("a right-click outside the open list must not select a row")
	}
	// A CLOSED list never answers.
	pointAt(c, pointerX(c), 260)
	c.Dropdowns.Close()
	if _, ok := c.Dropdowns.RowRightClicked(effectsID); ok {
		t.Error("a closed dropdown has no rows to right-click")
	}
	// Scrolled lists offset the row index by the scroll, exactly like the
	// left-click hit test inside dropdownEx.
	stampOpenDropdown(c, effectsID, list, 30, 10, 60)
	rightClick(c)
	if row, ok = c.Dropdowns.RowRightClicked(effectsID); !ok || row != 4 {
		t.Errorf("scrolled row = %d ok = %v, want 4", row, ok)
	}
	// An out-of-range index (a click in the list's dead tail) is refused, and the
	// click is NOT consumed — nothing happened, so nothing is swallowed.
	stampOpenDropdown(c, effectsID, list, 30, 1, 0)
	rightClick(c)
	if _, ok = c.Dropdowns.RowRightClicked(effectsID); ok {
		t.Error("a click past the last row must not select one")
	}
	if !c.Input.RightClicked() {
		t.Error("a refused hit must leave the click for whoever else wants it")
	}
}
