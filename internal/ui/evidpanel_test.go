package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// TestEvidencePanelNonBlocking pins issue #5: the evidence panel is a non-blocking
// floating box now, so opening it does NOT fence the whole courtroom (you can keep
// chatting / follow the log) — only the cursor being OVER the panel fences.
func TestEvidencePanelNonBlocking(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.activeState().sess = courtroom.NewOfflineSession()
	a.activeState().room = &courtroom.Courtroom{}
	const w, h = int32(1000), int32(800)

	a.activeScreen().showEvid = true
	if a.courtModalOpen() {
		t.Error("evidence open must NOT be a blocking modal — chat stays live (#5)")
	}
	r := a.evidPanelRect(w, h)
	pointAt(a.ctx, r.X+5, r.Y+5)
	if !a.boxFencesPointer(w, h) {
		t.Error("cursor over the evidence panel must fence the courtroom (clicks can't leak)")
	}
	pointAt(a.ctx, r.X+r.W+50, r.Y+r.H+50)
	if a.boxFencesPointer(w, h) {
		t.Error("cursor clear of the evidence panel must NOT fence — the courtroom stays live")
	}
	a.activeScreen().showEvid = false
	pointAt(a.ctx, r.X+5, r.Y+5)
	if a.boxFencesPointer(w, h) {
		t.Error("a closed evidence panel must never fence")
	}
}

// TestEvidencePanelDefaultClearsInput pins that the FIRST-OPEN default tucks top-left
// (not centred) so it can't blanket the IC input / log — the practical point of #5
// (keep talking while browsing evidence). Once dragged (placed) the floatWin wins.
func TestEvidencePanelDefaultClearsInput(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	const w, h = int32(1000), int32(800)
	if r := a.evidPanelRect(w, h); r.X != floatWinMargin || r.Y != floatTitleH {
		t.Errorf("first-open evidence rect = %+v, want top-left (X=%d, Y=%d) so the IC input/log stay clear", r, floatWinMargin, floatTitleH)
	}
	a.evidWin = floatWin{x: 300, y: 250, w: 500, h: 400, placed: true}
	if got := a.evidPanelRect(w, h); got.X != 300 || got.Y != 250 {
		t.Errorf("placed evidence rect = %+v, want the dragged spot (300,250)", got)
	}
}

// TestEvidenceMenuOverRowsTakesItsClick: the right-click menu opens over the list, and its rows take the clicks there
// rather than the evidence rows beneath.
func TestEvidenceMenuOverRowsTakesItsClick(t *testing.T) {
	a, cleanup := stageFrameDrivenApp(t)
	defer cleanup()
	const evidenceN = 30 // enough rows to fill the list under the menu
	items := make([]courtroom.EvidenceItem, evidenceN)
	for i := range items {
		items[i].Name = "item"
	}
	a.activeState().sess.Evidence = items
	a.activeScreen().showEvid = true
	r := a.evidPanelRect(frameHarnessW, frameHarnessH)
	scr := a.activeScreen()
	scr.evidIdx = 0
	// Left half, halfway down: inside the list.
	scr.evidCtxMenu, scr.evidCtxX, scr.evidCtxY = true, r.X+2*pad, r.Y+r.H/2
	menu := a.evidenceContextMenuRect()
	present := sdl.Point{
		X: menu.X + menu.W/2,
		Y: menu.Y + evidCtxMenuPad + int32(evidCtxPresent)*(btnH+evidCtxMenuRowG) + btnH/2,
	}
	pressed := false
	clickOverFrames(a.ctx, present.X, present.Y, func() { a.drawEvidencePanel(frameHarnessW, frameHarnessH, &pressed) })
	if !a.draftRef().EvidencePresent {
		t.Error("Present in the menu did not toggle presenting")
	}
	if scr.evidIdx != 0 {
		t.Errorf("the click selected evidence %d beneath the menu, want 0 kept", scr.evidIdx)
	}
}
