package ui

// Layered-input regression tests for the update modal and the floating hotkey sheet.

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/update"
)

func TestUpdateModalLayerLifetime(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	c := a.ctx
	const w, h = int32(1280), int32(720)

	a.updateRel = &update.Release{Version: "9.9.9"}
	a.updateShow = true
	pointAt(c, 1, 1)
	c.BeginDraw()
	a.handleUpdateInput(w, h)
	if !c.ModalOpen() {
		t.Fatal("the open update modal must publish its layer before the screen")
	}
	if c.Hovering(sdl.Rect{W: w, H: h}) {
		t.Fatal("the base layer must not hover beneath the update modal")
	}

	a.updateShow = false
	c.BeginDraw()
	a.handleUpdateInput(w, h)
	c.BeginDraw()
	if c.ModalOpen() {
		t.Fatal("the closed update modal left its layer behind")
	}
	c.BeginDraw()
	if c.ModalOpen() {
		t.Fatal("the update modal's layer must stay closed")
	}
}

// TestHkSheetLayerBlocksOnlyItsRect pins the sheet's floating layer and its retirement on Escape.
func TestHkSheetLayerBlocksOnlyItsRect(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.ctx = drawnCtx(t, nil)
	const w, h = int32(1280), int32(720)

	a.showHotkeys = true
	r := a.hkSheetRect(w, h)
	draw := func() { a.drawHotkeyCheatSheet(w, h) }
	a.ctx.BeginFrame(0)
	a.ctx.BeginDraw()
	draw()
	a.ctx.FinishFrame()
	pointAt(a.ctx, r.X+r.W/2, r.Y+r.H/2)
	if a.ctx.Hovering(r) {
		t.Fatal("the base screen saw the pointer beneath the open sheet")
	}

	outside := sdl.Rect{X: r.X - 10, Y: r.Y - 10, W: 20, H: 20}
	pointAt(a.ctx, outside.X, outside.Y)
	a.hkWin.dragging = true
	if !a.ctx.Hovering(outside) {
		t.Fatal("the sheet's rectangle blocked the screen outside its rect during a drag")
	}
	a.hkWin.dragging = false

	driveDrawEscape(a.ctx, draw)
	if a.showHotkeys {
		t.Fatal("Escape did not close the sheet")
	}
	pointAt(a.ctx, r.X+r.W/2, r.Y+r.H/2)
	if !a.ctx.Hovering(r) {
		t.Fatal("the closed sheet's layer still blocks its old rect")
	}
}
