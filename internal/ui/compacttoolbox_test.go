package ui

import (
	"github.com/SyntaxNyah/AsyncAO/internal/text/texttest"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// TestCompactToolboxFencesWhatItCovers is the #26 wiring: with the toolbox strip
// expanded, a widget it sits on top of goes inert, while a collapsed toolbox
// publishes nothing (fencing a slim grip's whole strip would eat clicks over empty
// pixels — the mirror of the bug being fixed).
func TestCompactToolboxFencesWhatItCovers(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.hidden = map[string]bool{} // App init seeds this; a bare fixture must too
	const w, h = int32(1280), int32(720)
	c := a.ctx

	strip := a.compactToolboxStripRect(w, h)
	// A theme control button drawn EARLY in the pass, overlapping the strip but
	// sticking out to its left — exactly the "Call Mod under the toolbox" geometry.
	themeBtn := sdl.Rect{X: strip.X - 60, Y: strip.Y, W: strip.W + 60, H: strip.H}
	// Park the cursor on the GRIP (inside the strip, and inside the theme button):
	// one position that exercises the buried widget, the fence and the owner's own
	// hit test at once.
	grip := compactToolboxGripRect(strip)
	pointAt(c, grip.X+grip.W/2, grip.Y+grip.H/2)

	// Pin it open so the expanded case doesn't hinge on hover-halo geometry; the
	// genuinely-collapsed case is exercised further down.
	a.toolboxPinned = true
	if !a.compactToolboxExpanded(strip, grip) {
		t.Fatal("test setup: a pinned toolbox must read as expanded")
	}
	if !c.Input.Hovering(themeBtn) {
		t.Fatal("test setup: the cursor must start over the buried theme button")
	}

	// #101: the floating strip is retired in normal play, so even pinned-open it
	// must publish no fence — there is nothing parked over the theme's buttons to
	// occlude, and the theme button underneath must stay live.
	a.ctx.Frame.ClearDecisions()
	a.fenceCompactToolbox(w, h)
	if a.toolboxDraws {
		t.Errorf("decision must say the strip does NOT paint in normal play: draws=%v", a.toolboxDraws)
	}
	if !c.Input.Hovering(themeBtn) {
		t.Error("the theme button must stay live now the strip is retired")
	}

	// Collapsed: cursor parked far away, nothing pinned → publish nothing.
	a.toolboxPinned = false
	away := sdl.Rect{X: pad, Y: pad, W: strip.W, H: strip.H}
	pointAt(c, away.X, away.Y)
	a.ctx.Frame.ClearDecisions()
	a.fenceCompactToolbox(w, h)
	if !c.Input.Hovering(away) {
		t.Error("a collapsed toolbox blocked a widget away from its strip")
	}

	// Hidden via panelToolbox: drawCompactToolbox early-returns, so must the fence.
	a.toolboxPinned = true
	a.hidden[panelToolbox] = true
	pointAt(c, grip.X+grip.W/2, grip.Y+grip.H/2)
	a.ctx.Frame.ClearDecisions()
	a.fenceCompactToolbox(w, h)
	if !c.Input.Hovering(themeBtn) {
		t.Error("a hidden toolbox blocked the theme button beneath its strip")
	}
	// A layout editor owns the pointer through its window layer and the toolbox draws
	// post-courtroom there, so the in-pass fence must stand down.
	delete(a.hidden, panelToolbox)
	a.startClassicEdit()
	a.ctx.Frame.ClearDecisions()
	a.fenceCompactToolbox(w, h)
	if !c.Input.Hovering(themeBtn) {
		t.Error("the in-pass toolbox layer did not stand down for a layout editor")
	}
	if a.ctx.Frame.Decided(compactToolboxLayerID) {
		t.Error("with an editor armed the POST-courtroom site owns the draw — the in-pass decision must stay unset")
	}
}

// TestCompactToolboxNoFenceUnderCourtroomModal is the draw-vs-fence agreement
// regression. The fence is published at the TOP of the courtroom pass but the
// toolbox paints at the BOTTOM, and drawCourtroomModals returns the pass in
// between: with a modal open and the toolbox pinned, a ~122×22 band of that modal
// used to go click-dead over pixels nothing had painted — precisely what the
// primitive's own header forbids ("publish the rect that is actually PAINTED").
func TestCompactToolboxNoFenceUnderCourtroomModal(t *testing.T) {
	const w, h = int32(1280), int32(720)
	// Every modal in the shared table, so a newly added one can't quietly reopen the
	// hole. Each flag is set on a fresh App: the switch is first-match-wins, and a
	// stale flag would make later cases unreachable.
	for i := range courtroomModals {
		a := newTestApp(t, fullTestApp, nil)
		a.hidden = map[string]bool{}
		a.toolboxPinned = true // expanded, so a fence WOULD be published but for the modal
		if !courtroomModals[i].open(a) {
			// Arm this modal via its own flag. The table holds only the predicate, so
			// set the flags directly through the same fields the predicate reads.
			switch i {
			case 0:
				a.openWardrobe()
			case 1:
				a.openJukebox()
			case 2:
				a.openBgPicker()
			case 3:
				a.openSfxBrowser()
			default:
				t.Fatalf("courtroomModals grew to %d entries — extend this switch", len(courtroomModals))
			}
		}
		if !a.courtroomModalUp() {
			t.Fatalf("modal %d: the predicate must see the flag it was built from", i)
		}
		strip := a.compactToolboxStripRect(w, h)
		pointAt(a.ctx, strip.X+strip.W/2, strip.Y+strip.H/2)
		a.ctx.Frame.ClearDecisions()
		a.fenceCompactToolbox(w, h)
		if !a.ctx.Input.Hovering(strip) {
			t.Errorf("modal %d: the toolbox published a layer for pixels it did not paint", i)
		}
		if a.toolboxDraws {
			t.Errorf("modal %d: the decision must record that the toolbox does NOT paint this frame", i)
		}
	}
}

// TestCompactToolboxDrawsFromExactlyOneSite pins the structural replacement for
// two click consumes that wave 1 put in the chip loop. The
// toolbox has two draw sites — in-pass (courtroom) and post-courtroom (over a
// layout editor) — and handleHotkeys can arm the editor from INSIDE the pass, so
// both could fire on the same frame. Drawing twice hit-tests every chip twice on
// one press, which for the Pin chip means toggling straight back off. The decision is
// what makes them mutually exclusive; without it a consume was papering over it.
func TestCompactToolboxDrawsFromExactlyOneSite(t *testing.T) {
	ren, cleanup := newCaptureHarness(t)
	defer cleanup()
	ctx, err := uikit.NewCtx(ren, nil, texttest.New(t))
	if err != nil {
		t.Skipf("Ctx unavailable: %v", err)
	}
	a := newTestApp(t, fullTestApp, nil)
	a.ctx = ctx
	a.hidden = map[string]bool{}
	a.uiScalePct = 100
	const w, h = int32(1280), int32(720)

	// Park the cursor on the FIRST chip (Pin), which fires in edit mode too — the
	// grip is the editor's drag handle there and deliberately doesn't toggle.
	strip := a.compactToolboxStripRect(w, h)
	grip := compactToolboxGripRect(strip)
	pinChip := sdl.Rect{X: grip.X - compactChipH - 4, Y: grip.Y, W: compactChipH, H: compactChipH}
	chipX, chipY := pinChip.X+pinChip.W/2, pinChip.Y+pinChip.H/2
	a.startClassicEdit() // the post-courtroom site's real context

	// Control: with no in-pass decision, the post-courtroom site owns the draw and the
	// chip fires. (Proves the assertion below isn't vacuous.)
	ctx.Frame.ClearDecisions()
	a.toolboxDraws, a.toolboxExpanded, a.toolboxStrip = false, false, sdl.Rect{}
	clickAt(ctx, chipX, chipY)
	a.drawCompactToolboxOverEditor(w, h)
	if !a.toolboxPinned {
		t.Fatal("test setup: with no in-pass decision the post-courtroom site must draw and its Pin chip must fire")
	}

	// The real case: the in-pass site already drew this frame (a hotkey armed the
	// editor mid-pass). The post-courtroom site must stand down entirely.
	ctx.Frame.Begin(frameHarnessDt)
	ctx.Frame.Decide(compactToolboxLayerID)
	a.toolboxDraws, a.toolboxExpanded, a.toolboxStrip = true, true, strip
	clickAt(ctx, chipX, chipY)
	a.drawCompactToolboxOverEditor(w, h)
	if !a.toolboxPinned {
		t.Error("the toolbox drew twice on one frame: the second pass re-fired the Pin chip and unpinned it")
	}
}

// TestCourtroomModalUpMatchesDraw pins that the predicate and the draw are the
// same list — the whole reason courtroomModals is a table. A modal added to the
// draw but not the predicate is the dead-band bug above; one added to the
// predicate but not the draw blanks the courtroom with nothing on screen.
func TestCourtroomModalUpMatchesDraw(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	if a.courtroomModalUp() {
		t.Fatal("a fresh App has no modal open")
	}
	for i := range courtroomModals {
		if courtroomModals[i].open == nil || courtroomModals[i].draw == nil {
			t.Fatalf("entry %d must carry BOTH the flag and the draw", i)
		}
	}
	// blockingCourtPopup is a DIFFERENT question and must not be mistaken for this
	// one: it adds classicEdit. Pinned so a future "just reuse it" refactor has to
	// confront that.
	a.openSfxBrowser()
	if !a.courtroomModalUp() {
		t.Error("the SFX browser IS in the return-to-top modal set (drawCourtroomModals draws it)")
	}
	a.closeSfxBrowser()
	a.startClassicEdit()
	if a.courtroomModalUp() {
		t.Error("the layout editor is not a return-to-top modal, though blockingCourtPopup counts it")
	}
}
