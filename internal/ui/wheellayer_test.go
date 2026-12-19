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

// TestHkSheetFencesPointer pins the sheet's screen-pass fence: hovered or
// mid-drag/resize fences, elsewhere doesn't, closed never does.
func TestHkSheetFencesPointer(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	const w, h = int32(1280), int32(720)

	a.showHotkeys = true
	r := a.hkSheetRect(w, h)
	pointAt(a.ctx, r.X+r.W/2, r.Y+r.H/2)
	if !a.hkSheetFencesPointer(w, h) {
		t.Fatal("cursor over the open sheet must fence the screen pass")
	}

	pointAt(a.ctx, r.X-10, r.Y-10)
	if a.hkSheetFencesPointer(w, h) {
		t.Fatal("cursor off the sheet must not fence")
	}

	a.hkWin.dragging = true // a drag in flight keeps the fence even off-rect
	if !a.hkSheetFencesPointer(w, h) {
		t.Fatal("an in-flight sheet drag must keep the fence")
	}
	a.hkWin.dragging = false

	a.showHotkeys = false
	pointAt(a.ctx, r.X+r.W/2, r.Y+r.H/2)
	if a.hkSheetFencesPointer(w, h) {
		t.Fatal("a closed sheet must never fence")
	}
}
