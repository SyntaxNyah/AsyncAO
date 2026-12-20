package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/helper/value"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	floatProbeW     = int32(8)
	floatProbeH     = int32(8)
	floatProbeInset = int32(5)
	floatProbeGap   = int32(30)
)

func floatLayerProbeApp(t *testing.T) *App {
	t.Helper()
	a := newTestApp(t, fullTestApp, &App{ctx: drawnCtx(t, nil)})
	a.navigation.Go(ScreenCourtroom)
	a.activeState().sess = courtroom.NewOfflineSession()
	a.activeState().room = &courtroom.Courtroom{}
	return a
}

func floatProbeRect(r sdl.Rect, inside bool) sdl.Rect {
	if inside {
		return sdl.Rect{X: r.X + floatProbeInset, Y: r.Y + floatProbeInset, W: floatProbeW, H: floatProbeH}
	}
	return sdl.Rect{X: r.X + r.W + floatProbeGap, Y: r.Y + r.H + floatProbeGap, W: floatProbeW, H: floatProbeH}
}

func floatProbeDraw(a *App, w, h int32, probe sdl.Rect, clicked *bool) func() {
	return func() {
		a.findMouseOwner(w, h)
		*clicked = a.ctx.Input.Pressable(uikit.ID("float-layer-probe"), probe, uikit.PressOpts{}).Clicked
		a.drawFloatingPanels(w, h)
		a.ctx.Frame.Finish()
	}
}

func floatProbeClick(a *App, w, h int32, probe sdl.Rect) bool {
	clicked := false
	draw := floatProbeDraw(a, w, h, probe, &clicked)
	a.ctx.Frame.Begin(0)
	a.ctx.Frame.BeginDraw()
	draw()
	clickOverFrames(a.ctx, probe.X+1, probe.Y+1, draw)
	return clicked
}

func TestFloatingPanelBlocksTheScreenBeneath(t *testing.T) {
	a, cleanup := stageFrameDrivenApp(t)
	defer cleanup()
	lay := a.themeWindowLayout(frameHarnessW, frameHarnessH)
	in, ok := lay.rect("ao2_ic_chat_message")
	if !lay.valid || !ok {
		t.Fatal("the staged courtroom has no themed IC input")
	}
	const closeW = int32(80)
	closeDX := evidPanelDefW - closeW - pad + closeW/2
	closeDY := int32(3) + btnH/2
	a.evidWin = floatWin{
		x: in.X + in.W/2 - closeDX, y: in.Y + in.H/2 - closeDY,
		w: evidPanelDefW, h: evidPanelDefH, placed: true,
	}
	r := a.evidPanelRect(frameHarnessW, frameHarnessH)
	x, y := r.X+closeDX, r.Y+closeDY
	if !uikit.PointIn(x, y, in) {
		t.Fatalf("the evidence Close button at (%d,%d) does not overlap the IC input %+v", x, y, in)
	}
	a.ctx.Focus.Set(uikit.NoWidget)
	driveClickAt(a, x, y)
	if a.ctx.Focus.ID() != icFieldID {
		t.Fatal("test setup: the uncovered IC input did not take the click")
	}
	a.openFloatPanel(floatEvidence)
	a.ctx.Frame.Begin(frameHarnessDt)
	pointAt(a.ctx, x, y)
	a.Frame(frameHarnessDt, frameHarnessW, frameHarnessH)
	a.ctx.Focus.Set(uikit.NoWidget)
	driveClickAt(a, x, y)
	if a.floatPanelOpen(floatID{layer: floatEvidence}) {
		t.Error("the click did not reach the floating window's Close button")
	}
	if a.ctx.Focus.ID() == icFieldID {
		t.Error("the click also reached the courtroom widget beneath the floating window")
	}
	a.ctx.Frame.Begin(frameHarnessDt)
	pointAt(a.ctx, x, y)
	a.Frame(frameHarnessDt, frameHarnessW, frameHarnessH)
	driveClickAt(a, x, y)
	if a.ctx.Focus.ID() != icFieldID {
		t.Error("the closed floating window's layer still blocked the courtroom")
	}
}

// TestExtrasBoxVisibility pins when the floating Extras box draws: opened, in a
// live courtroom, and not shadowed by a blocking popup.
func TestExtrasBoxVisibility(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.activeState().sess = courtroom.NewOfflineSession()
	a.activeState().room = &courtroom.Courtroom{}

	a.openFloatPanel(floatExtras)
	if !(a.floatPanelOpen(floatID{layer: floatExtras}) && a.extrasSurfaceLive()) {
		t.Fatal("open box in a live courtroom must be visible")
	}
	a.openJukebox() // a blocking courtroom popup (showEvid is non-blocking now, #5)
	if a.floatPanelOpen(floatID{layer: floatExtras}) && a.extrasSurfaceLive() {
		t.Error("a blocking popup must hide the box (it reappears when that closes)")
	}
	a.closeJukebox()
	a.closeFloatPanel(floatExtras)
	if a.floatPanelOpen(floatID{layer: floatExtras}) && a.extrasSurfaceLive() {
		t.Error("a closed box must not be visible")
	}
}

// TestExtrasBoxLayerBlocksOnlyItsFootprint pins click-through protection without a screen-wide fence.
func TestExtrasBoxLayerBlocksOnlyItsFootprint(t *testing.T) {
	a := floatLayerProbeApp(t)
	a.openFloatPanel(floatExtras)
	const w, h = int32(1280), int32(720)
	r := a.extrasBoxRect(w, h)
	if floatProbeClick(a, w, h, floatProbeRect(r, true)) {
		t.Error("the widget beneath the Extras box received its click")
	}
	if !floatProbeClick(a, w, h, floatProbeRect(r, false)) {
		t.Error("the Extras box blocked a widget outside its footprint")
	}
	a.closeFloatPanel(floatExtras)
	if !floatProbeClick(a, w, h, floatProbeRect(r, true)) {
		t.Error("the closed Extras box still blocked the widget beneath it")
	}
}

// TestExtrasDrag pins title-bar move: a press on the handle starts a drag, the
// box then tracks the cursor by the captured grab offset and is marked placed,
// and release ends the drag.
func TestExtrasDrag(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.activeState().sess = courtroom.NewOfflineSession()
	a.activeState().room = &courtroom.Courtroom{}
	a.openFloatPanel(floatExtras)
	const w, h = int32(1280), int32(720)
	r0 := a.extrasBoxRect(w, h)
	handle := sdl.Rect{X: r0.X, Y: r0.Y, W: r0.W - 30, H: extrasTitleH}

	press(a.ctx)
	pointAt(a.ctx, handle.X+20, handle.Y+10)
	pressed := true
	a.handleExtrasDrag(handle, w, h, &pressed) // press → start drag (grab offset 20,10)
	if !a.extrasDragging {
		t.Fatal("a press on the title bar must start a drag")
	}
	if pressed {
		t.Error("grabbing the title must consume the frame's press edge")
	}

	pointAt(a.ctx, handle.X+120, handle.Y+60) // move +100,+50
	pressed = false
	a.handleExtrasDrag(handle, w, h, &pressed) // continue (no new press)
	if moved := a.extrasBoxRect(w, h); moved.X != r0.X+100 || moved.Y != r0.Y+50 {
		t.Errorf("box at (%d,%d), want (%d,%d) — must track the cursor by the grab offset",
			moved.X, moved.Y, r0.X+100, r0.Y+50)
	}
	if !a.extrasPlaced {
		t.Error("a drag must mark the box placed")
	}

	release(a.ctx)
	a.ctx.Input.TakeClick()
	a.handleExtrasDrag(handle, w, h, &pressed)
	if a.extrasDragging {
		t.Error("release must end the drag")
	}
}

// TestExtrasWidgetTearOff pins the tear-off: a press arms tracking, a drag past
// the threshold pops the widget into its own box (removed from the grid, set as
// the active drag), and that box then tracks the cursor by its grab offset.
func TestExtrasWidgetTearOff(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	const w, h = int32(1280), int32(720)
	cell := sdl.Rect{X: 200, Y: 200, W: 160, H: 34}
	const id = 3

	press(a.ctx)
	pointAt(a.ctx, cell.X+20, cell.Y+15)
	pressed := true
	if a.extrasTearDetect(id, cell, &pressed) {
		t.Fatal("a press without movement must not tear yet")
	}
	if !a.extrasPressing || pressed {
		t.Fatal("the press must arm tear tracking and consume the edge")
	}

	pointAt(a.ctx, pointerX(a.ctx)+extrasTearPx+4, pointerY(a.ctx)) // drag past the threshold
	pressed = false
	if !a.extrasTearDetect(id, cell, &pressed) {
		t.Fatal("dragging past the threshold must tear the widget out")
	}
	if len(a.extrasDetached) != 1 || a.extrasDetached[0].id != id {
		t.Fatalf("torn-off set = %v, want one box for id %d", a.extrasDetached, id)
	}
	if !a.widgetDetached(id) {
		t.Error("the torn widget must be filtered out of the grid")
	}
	if !a.extrasDetachDragging || a.extrasDetachIdx != 0 {
		t.Error("the new box must become the active drag target")
	}

	// The new box tracks the cursor by the grab offset captured at tear time.
	pointAt(a.ctx, 500, 400)
	a.handleDetachedDrag(0, sdl.Rect{}, w, h, &pressed) // continue-drag path (not on the handle)
	r := a.detachedBoxRect(0, w, h)
	if wantX, wantY := int32(500)-detachedBoxW/2, int32(400)-extrasTitleH/2; r.X != wantX || r.Y != wantY {
		t.Errorf("torn box at (%d,%d), want (%d,%d)", r.X, r.Y, wantX, wantY)
	}

	release(a.ctx)
	a.ctx.Input.TakeClick()
	a.handleDetachedDrag(0, sdl.Rect{}, w, h, &pressed)
	if a.extrasDetachDragging {
		t.Error("release must end the detached drag")
	}
}

// TestExtrasReattach pins closing a torn-off box: it's removed, its widget
// returns to the grid, and no drag is left dangling.
func TestExtrasReattach(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.extrasDetached = []detachedWidget{{id: 5, x: 100, y: 100}, {id: 2, x: 200, y: 200}}
	a.extrasDetachDragging = true
	a.reattachWidget(0)
	if len(a.extrasDetached) != 1 || a.extrasDetached[0].id != 2 {
		t.Fatalf("after closing box 0, detached = %v, want one box for id 2", a.extrasDetached)
	}
	if a.widgetDetached(5) {
		t.Error("id 5 must return to the grid")
	}
	if a.extrasDetachDragging {
		t.Error("closing a box must not leave a drag active")
	}
}

// TestDetachedBoxLayerBlocksOnlyItsFootprint pins torn-off click protection and press capture during a drag.
func TestDetachedBoxLayerBlocksOnlyItsFootprint(t *testing.T) {
	a := floatLayerProbeApp(t)
	a.openFloatPanel(floatExtras)
	const w, h = int32(1280), int32(720)
	a.extrasDetached = []detachedWidget{{id: 1, x: 900, y: 600}}
	a.openFloatWindow(floatID{layer: floatTornWidget, item: 1})
	dr := a.detachedBoxRect(0, w, h)
	if uikit.PointIn(dr.X+5, dr.Y+5, a.extrasBoxRect(w, h)) {
		t.Skip("detached box overlaps the main box in this layout")
	}
	if floatProbeClick(a, w, h, floatProbeRect(dr, true)) {
		t.Error("the widget beneath a torn-off box received its click")
	}
	outside := sdl.Rect{X: 5, Y: 5, W: floatProbeW, H: floatProbeH}
	if !floatProbeClick(a, w, h, outside) {
		t.Error("a torn-off box blocked a widget clear of every box")
	}

	clicked := false
	draw := floatProbeDraw(a, w, h, outside, &clicked)
	insideX, insideY := dr.X+floatProbeInset, dr.Y+floatProbeInset
	widgetFrame(a.ctx, insideX, insideY, false)
	draw()
	widgetFrame(a.ctx, insideX, insideY, true)
	draw()
	if !a.extrasDetachDragging {
		t.Fatal("test setup: the title-bar press did not start the torn-off drag")
	}
	widgetFrame(a.ctx, outside.X+1, outside.Y+1, true)
	draw()
	widgetFrame(a.ctx, outside.X+1, outside.Y+1, false)
	draw()
	if clicked {
		t.Error("the release outside a dragged torn-off box clicked the widget beneath")
	}
}

// TestExtrasDetachedPersistsClosed pins that a torn-off layer survives closing the main box.
func TestExtrasDetachedPersistsClosed(t *testing.T) {
	a := floatLayerProbeApp(t)
	const w, h = int32(1280), int32(720)
	a.extrasDetached = []detachedWidget{{id: 1, x: 900, y: 600}}
	a.openFloatWindow(floatID{layer: floatTornWidget, item: 1})
	a.closeFloatPanel(floatExtras)
	dr := a.detachedBoxRect(0, w, h)
	if floatProbeClick(a, w, h, floatProbeRect(dr, true)) {
		t.Error("a torn-off box stopped blocking input when the main box closed")
	}
	mainR := a.extrasBoxRect(w, h)
	if uikit.PointIn(mainR.X+floatProbeInset, mainR.Y+floatProbeInset, dr) {
		t.Skip("main box overlaps the torn-off box in this layout")
	}
	if !floatProbeClick(a, w, h, floatProbeRect(mainR, true)) {
		t.Error("the closed main box still blocked input")
	}
}

// TestExtrasResize pins corner-resize: a press on the bottom-right grip starts a
// resize that grows W/H with the drag, a far-inward drag clamps at the minimum,
// and a release ends it.
func TestExtrasResize(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.activeState().sess = courtroom.NewOfflineSession()
	a.activeState().room = &courtroom.Courtroom{}
	a.openFloatPanel(floatExtras)
	const w, h = int32(1280), int32(720)
	r := a.extrasBoxRect(w, h)
	grip := sdl.Rect{X: r.X + r.W - extrasGripSz, Y: r.Y + r.H - extrasGripSz, W: extrasGripSz, H: extrasGripSz}

	press(a.ctx)
	pointAt(a.ctx, grip.X+4, grip.Y+4)
	pressed := true
	a.handleExtrasResize(grip, r, w, h, &pressed)
	if !a.extrasResizing || pressed {
		t.Fatal("a press on the grip must start a resize and consume the edge")
	}

	pointAt(a.ctx, pointerX(a.ctx)+120, pointerY(a.ctx)+90) // drag the corner out by +120,+90
	pressed = false
	a.handleExtrasResize(grip, r, w, h, &pressed)
	if got := a.extrasBoxRect(w, h); got.W != r.W+120 || got.H != r.H+90 {
		t.Errorf("resized to %dx%d, want %dx%d", got.W, got.H, r.W+120, r.H+90)
	}

	pointAt(a.ctx, r.X-500, r.Y-500) // far inward → floor
	a.handleExtrasResize(grip, r, w, h, &pressed)
	if min := a.extrasBoxRect(w, h); min.W != extrasMinW || min.H != extrasMinH {
		t.Errorf("over-shrunk to %dx%d, want the floor %dx%d", min.W, min.H, extrasMinW, extrasMinH)
	}

	release(a.ctx)
	a.ctx.Input.TakeClick()
	a.handleExtrasResize(grip, r, w, h, &pressed)
	if a.extrasResizing {
		t.Error("release must end the resize")
	}
}

// TestDetachedResize pins corner-resize on a torn-off box: a grip press starts a
// resize that grows the box with the drag, a far-inward drag clamps at the
// minimum, and release ends it.
func TestDetachedResize(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.activeState().sess = courtroom.NewOfflineSession()
	a.activeState().room = &courtroom.Courtroom{}
	const w, h = int32(1280), int32(720)
	a.extrasDetached = []detachedWidget{{id: 1, x: 500, y: 300}}
	r := a.detachedBoxRect(0, w, h)
	grip := sdl.Rect{X: r.X + r.W - detachedGripSz, Y: r.Y + r.H - detachedGripSz, W: detachedGripSz, H: detachedGripSz}

	press(a.ctx)
	pointAt(a.ctx, grip.X+3, grip.Y+3)
	pressed := true
	a.handleDetachedResize(0, grip, r, w, h, &pressed)
	if !a.extrasDetachResizing || pressed {
		t.Fatal("a press on the grip must start a resize and consume the edge")
	}

	pointAt(a.ctx, pointerX(a.ctx)+60, pointerY(a.ctx)+40) // drag the corner out by +60,+40
	pressed = false
	a.handleDetachedResize(0, grip, r, w, h, &pressed)
	if got := a.detachedBoxRect(0, w, h); got.W != r.W+60 || got.H != r.H+40 {
		t.Errorf("resized to %dx%d, want %dx%d", got.W, got.H, r.W+60, r.H+40)
	}

	pointAt(a.ctx, r.X-500, r.Y-500) // far inward → floor
	a.handleDetachedResize(0, grip, r, w, h, &pressed)
	if got := a.detachedBoxRect(0, w, h); got.W != detachedMinW || got.H != detachedMinH {
		t.Errorf("over-shrunk to %dx%d, want the floor %dx%d", got.W, got.H, detachedMinW, detachedMinH)
	}

	release(a.ctx)
	a.ctx.Input.TakeClick()
	a.handleDetachedResize(0, grip, r, w, h, &pressed)
	if a.extrasDetachResizing {
		t.Error("release must end the resize")
	}
}

// TestTornWidgetPersistence pins the torn-off-widget survival cycle (FIX 1): a
// persisted torn slot re-tears the widget at its saved rect on the next courtroom
// entry, reattaching clears the slot, and reconstruction ignores unknown / already-
// torn ids without unbounding the set.
func TestTornWidgetPersistence(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	const w, h = int32(1280), int32(720)
	id := 3 // a stable, in-range extrasWidgets() index
	if id >= len(a.extrasWidgets()) {
		t.Fatalf("test id %d out of range (%d widgets)", id, len(a.extrasWidgets()))
	}

	// Tear it out and persist on the gesture end.
	a.extrasDetached = []detachedWidget{{id: id, x: 600, y: 400}}
	want := a.detachedBoxRect(0, w, h)
	a.persistTornWidgetSlot(0, w, h)
	if _, ok := a.classicOv[tornWidgetSlotKey(id)]; !ok {
		t.Fatalf("persist did not write the torn slot into classicOv")
	}
	if _, ok := a.d.Prefs.Load().ClassicLayoutOverrides()[tornWidgetSlotKey(id)]; !ok {
		t.Fatalf("persist did not write the torn slot to prefs")
	}

	// Simulate a relaunch: drop the live boxes, re-arm the latch, reconstruct from
	// the persisted overrides. The widget must re-tear at (approximately) its saved
	// rect (the frac→px round-trip is lossy to the pixel — asserted with tolerance).
	a.extrasDetached = nil
	a.extrasTornRebuilt = false
	a.reconstructTornWidgets(w, h)
	if len(a.extrasDetached) != 1 || a.extrasDetached[0].id != id {
		t.Fatalf("reconstruct = %v, want one box for id %d", a.extrasDetached, id)
	}
	// The frac→px round-trip is resolution-independent but lossy to the pixel (like
	// every classic slot), so allow ±1px rather than demanding an exact rect.
	if got := a.detachedBoxRect(0, w, h); value.Abs(got.X-want.X) > 1 || value.Abs(got.Y-want.Y) > 1 ||
		value.Abs(got.W-want.W) > 1 || value.Abs(got.H-want.H) > 1 {
		t.Errorf("re-torn box = %+v, want ≈ %+v", got, want)
	}

	// The latch is one-shot: a second call must not double-append.
	a.reconstructTornWidgets(w, h)
	if len(a.extrasDetached) != 1 {
		t.Fatalf("second reconstruct double-appended: %v", a.extrasDetached)
	}

	// Reattach clears the slot everywhere (pref + live map) so it won't re-tear.
	a.reattachWidget(0)
	if _, ok := a.classicOv[tornWidgetSlotKey(id)]; ok {
		t.Fatalf("reattach left the slot in classicOv")
	}
	if _, ok := a.d.Prefs.Load().ClassicLayoutOverrides()[tornWidgetSlotKey(id)]; ok {
		t.Fatalf("reattach left the slot in prefs")
	}
	a.extrasTornRebuilt = false
	a.reconstructTornWidgets(w, h)
	if len(a.extrasDetached) != 0 {
		t.Fatalf("a cleared slot must not re-tear, got %v", a.extrasDetached)
	}

	// Unknown / malformed ids are IGNORED (a newer build's widget), not re-torn and
	// not deleted — the set stays bounded to known widgets.
	a.classicOv[tornWidgetSlotKey(9999)] = [4]float64{0.1, 0.1, 0.1, 0.1}
	a.classicOv[tornWidgetSlotPrefix+"junk"] = [4]float64{0.1, 0.1, 0.1, 0.1}
	a.extrasTornRebuilt = false
	a.reconstructTornWidgets(w, h)
	if len(a.extrasDetached) != 0 {
		t.Fatalf("unknown/malformed torn ids must be ignored, got %v", a.extrasDetached)
	}
}

// TestPaletteKeepsTheCourtroomBeneathItDead proves the palette's modal layer blocks the courtroom beneath it.
func TestPaletteKeepsTheCourtroomBeneathItDead(t *testing.T) {
	a, cleanup := stageFrameDrivenApp(t)
	defer cleanup()
	lay := a.themeWindowLayout(frameHarnessW, frameHarnessH)
	in, ok := lay.rect("ao2_ic_chat_message")
	if !lay.valid || !ok {
		t.Fatal("the staged courtroom has no themed IC input")
	}
	x, y := in.X+in.W/2, in.Y+in.H/2
	a.ctx.Focus.Set(uikit.NoWidget)
	driveClickAt(a, x, y)
	if a.ctx.Focus.ID() != icFieldID {
		t.Fatal("test setup: the IC input did not take the click with the palette closed")
	}
	a.ctx.Focus.Set(uikit.NoWidget)
	a.togglePalette()
	a.ctx.Frame.Begin(frameHarnessDt)
	pointAt(a.ctx, x, y)
	a.Frame(frameHarnessDt, frameHarnessW, frameHarnessH)
	driveClickAt(a, x, y)
	if a.ctx.Focus.ID() == icFieldID {
		t.Error("the courtroom beneath the open palette took the click")
	}
}
