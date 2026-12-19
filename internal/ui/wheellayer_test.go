package ui

// Layered-input regression tests (playtest: scrolling the What's New modal
// also scrolled the lobby server list behind it — "mouse events don't
// differentiate between layers"). Three pins: the wheel is single-consumer
// per frame, the update modal holds/releases the kit's modal fence, and the
// floating hotkey sheet fences the screen pass while it owns the cursor.

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/update"
)

// TestUpdateModalFence pins the What's New modal's modal-fence lifecycle:
// modalOn while shown (everything underneath pointer-blind, on any screen),
// released the frame after it closes — an un-released modalOn freezes the UI.
func TestUpdateModalFence(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	c := a.ctx

	a.updateRel = &update.Release{Version: "9.9.9"}
	a.updateShow = true
	a.updateModalFence(c)
	if !c.Modal() {
		t.Fatal("open modal must hold the modal fence")
	}
	if c.Hovering(sdl.Rect{X: -100, Y: -100, W: 10000, H: 10000}) {
		t.Fatal("hovering() must be false everywhere under the modal fence")
	}

	a.updateShow = false // Close / click-away / Esc
	a.updateModalFence(c)
	if c.Modal() {
		t.Fatal("closing the modal must release the fence")
	}
	// And a second pass stays released (no flip-flop).
	a.updateModalFence(c)
	if c.Modal() {
		t.Fatal("fence must stay released while the modal is closed")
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
