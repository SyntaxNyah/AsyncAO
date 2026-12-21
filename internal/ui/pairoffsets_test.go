package ui

// Pair-panel offset rows: playtest regression pins (Nightingale). The rows
// accept edits three ways (typing, −/+ buttons, mousewheel); while the text
// field is FOCUSED it displays the edit buffer, so a mouse edit must refresh
// that buffer — wheeling never blurs, and the row froze at its old number
// until a click-off ("stay at 0 or whatever value until I click off").

import (
	"fmt"
	"github.com/SyntaxNyah/AsyncAO/internal/text/texttest"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

func testOffsetApp(t *testing.T) *App {
	t.Helper()
	ren, cleanup := newCaptureHarness(t)
	t.Cleanup(cleanup)
	ctx, err := uikit.NewCtx(ren, nil, texttest.New(t))
	if err != nil {
		t.Skipf("kit unavailable: %v", err)
	}
	prefs, err := config.New(filepath.Join(t.TempDir(), config.PrefsFileName))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = prefs.Close() })
	a := newTestApp(t, bareTestApp, &App{ctx: ctx})
	a.d.Prefs = prefs
	a.resetSessionState()
	return a
}

// offsetFrame drives one frame of the offset row at (10,10): field ~(96..152),
// "+" button ~(186..210), all rows y=10..34.
func offsetFrame(a *App, val *int, mx, my int32, click bool, wheel int32) {
	a.ctx.Frame.Begin(16 * time.Millisecond)
	a.ctx.Frame.BeginDraw()
	pointAt(a.ctx, mx, my)
	if click {
		clickAt(a.ctx, mx, my)
	}
	wheelBy(a.ctx, wheel)
	if next := a.offsetControl(uikit.ID("pairoffx"), 10, 10, "Offset X %", *val, &a.activeScreen().pairOffXText, &a.activeScreen().pairLockX); next != *val {
		*val = next
	}
}

// TestOffsetControlWheelRefreshesFocusedBuffer pins the fix: wheel over the
// row with the field focused updates the DISPLAYED buffer immediately (the
// wheel never blurs, so the old code froze the display until a click-off).
func TestOffsetControlWheelRefreshesFocusedBuffer(t *testing.T) {
	a := testOffsetApp(t)
	val := 0
	offsetFrame(a, &val, 120, 20, true, 0) // click INSIDE the field -> focus
	if a.ctx.Focus.ID() != pairOffXFieldID {
		t.Fatalf("field click must focus it, focusID=%d", a.ctx.Focus.ID())
	}
	offsetFrame(a, &val, 120, 20, false, 1) // wheel up over the row, still focused
	if val != offsetStep {
		t.Fatalf("wheel must step the value, got %d want %d", val, offsetStep)
	}
	if a.ctx.Focus.ID() != pairOffXFieldID {
		t.Fatalf("wheeling must not blur, focusID=%d", a.ctx.Focus.ID())
	}
	if want := "5"; a.activeScreen().pairOffXText != want {
		t.Errorf("focused buffer must mirror the wheel edit, buf=%q want %q", a.activeScreen().pairOffXText, want)
	}
}

// TestOffsetControlButtonEditShowsNextFrame pins the −/+ path: the click blurs
// the field (click outside it) and the next frame's mirror shows the value.
func TestOffsetControlButtonEditShowsNextFrame(t *testing.T) {
	a := testOffsetApp(t)
	val := 0
	offsetFrame(a, &val, 120, 20, true, 0) // focus the field
	offsetFrame(a, &val, 190, 20, true, 0) // click "+"
	if val != offsetStep {
		t.Fatalf("+ must step the value, got %d want %d", val, offsetStep)
	}
	offsetFrame(a, &val, 300, 200, false, 0) // idle frame: unfocused mirror
	if want := "5"; a.activeScreen().pairOffXText != want {
		t.Errorf("buffer must show the button edit, buf=%q want %q", a.activeScreen().pairOffXText, want)
	}
}

// TestOffsetControlTypingKeepsPartialInput pins that the mouse-edit refresh
// didn't break typing: a partial "-" in the focused field survives the frame
// (no mouse edit happened, so nothing may stomp the buffer).
func TestOffsetControlTypingKeepsPartialInput(t *testing.T) {
	a := testOffsetApp(t)
	val := 0
	offsetFrame(a, &val, 120, 20, true, 0) // focus the field
	a.ctx.Frame.Begin(16 * time.Millisecond)
	a.ctx.Frame.BeginDraw()
	pointAt(a.ctx, 120, 20)
	typeText(a.ctx, "-") // like SDL text input would deliver
	if next := a.offsetControl(uikit.ID("pairoffx"), 10, 10, "Offset X %", val, &a.activeScreen().pairOffXText, &a.activeScreen().pairLockX); next != val {
		val = next
	}
	if a.activeScreen().pairOffXText != "0-" && a.activeScreen().pairOffXText != "-0" && a.activeScreen().pairOffXText != "-" {
		t.Errorf("partial typed input must survive, buf=%q", a.activeScreen().pairOffXText)
	}
	if val != 0 {
		t.Errorf("an unparseable partial must not commit, val=%d", val)
	}
}

// The row drawn at (offsetRowX, offsetRowY): the field first, then "-", "+" and the lock, each a button wide and a gap
// apart.
const (
	offsetRowX, offsetRowY = int32(10), int32(10)
	offsetFieldX           = offsetRowX + offsetLabelW
	offsetMinusX           = offsetFieldX + offsetFieldW + offsetFieldGap
	offsetPlusX            = offsetMinusX + offsetBtnPx + offsetBtnGap
	offsetLockX            = offsetPlusX + offsetBtnPx + offsetBtnGap
	offsetMidY             = offsetRowY + offsetBtnPx/2
)

// Values for the lock tests: where an offset starts, where a drag or a command asks it to go, and a place far past the
// edge that has to be clamped.
const (
	pastTheEdge        = offsetLimit + 400
	startX, startY     = 10, 20
	draggedX, draggedY = 25, 60
	commandX, commandY = 50, -30
	typedDigit         = "7"
	savedX, savedY     = 37, -62
	focusedX, focusedY = 12, -8
	freeX, freeY       = 30, 40
	lockedYWantedY     = 90
)

// clickOffsetLock presses the row's lock button.
func clickOffsetLock(a *App, val *int) {
	offsetFrame(a, val, offsetLockX+offsetBtnPx/2, offsetMidY, true, 0)
}

// The lock button toggles the axis. A locked axis ignores the buttons, the wheel and typing, which an unlocked one
// follows.
func TestOffsetControlLockHoldsTheValue(t *testing.T) {
	a := testOffsetApp(t)
	lock := &a.activeScreen().pairLockX
	val := 0

	clickOffsetLock(a, &val)
	if !*lock {
		t.Fatal("a click on the lock button did not lock the axis")
	}

	offsetFrame(a, &val, offsetPlusX+offsetBtnPx/2, offsetMidY, true, 0)
	if val != 0 {
		t.Errorf("+ moved a locked axis to %d", val)
	}
	offsetFrame(a, &val, offsetMinusX+offsetBtnPx/2, offsetMidY, true, 0)
	if val != 0 {
		t.Errorf("- moved a locked axis to %d", val)
	}
	offsetFrame(a, &val, offsetFieldX+offsetFieldW/2, offsetMidY, false, 1)
	if val != 0 {
		t.Errorf("the wheel moved a locked axis to %d", val)
	}

	offsetFrame(a, &val, offsetFieldX+offsetFieldW/2, offsetMidY, true, 0) // focus the field
	a.ctx.Frame.Begin(frameHarnessDt)
	a.ctx.Frame.BeginDraw()
	pointAt(a.ctx, offsetFieldX+offsetFieldW/2, offsetMidY)
	typeText(a.ctx, typedDigit)
	val = a.offsetControl(uikit.ID("pairoffx"), offsetRowX, offsetRowY, "Offset X %", val, &a.activeScreen().pairOffXText, lock)
	if val != 0 {
		t.Errorf("typing moved a locked axis to %d", val)
	}
	if got := a.activeScreen().pairOffXText; got != "0" {
		t.Errorf("a locked axis shows %q, want its value 0", got)
	}

	clickOffsetLock(a, &val)
	if *lock {
		t.Fatal("a second click on the lock button did not unlock the axis")
	}
	offsetFrame(a, &val, offsetPlusX+offsetBtnPx/2, offsetMidY, true, 0)
	if val != offsetStep {
		t.Errorf("+ on an unlocked axis gave %d, want %d", val, offsetStep)
	}
}

// Locking one axis leaves the other free: each axis has its own lock.
func TestOffsetLocksAreIndependent(t *testing.T) {
	a := testOffsetApp(t)
	s := a.activeScreen()
	s.pairLockX = true
	a.setPairOffset(freeX, freeY)
	if got := a.draftRef().PairOffX; got != 0 {
		t.Errorf("the locked X moved to %d", got)
	}
	if got := a.draftRef().PairOffY; got != freeY {
		t.Errorf("the free Y is %d, want %d", got, freeY)
	}
	s.pairLockX, s.pairLockY = false, true
	a.setPairOffset(freeX, lockedYWantedY)
	if got, want := [2]int{a.draftRef().PairOffX, a.draftRef().PairOffY}, [2]int{freeX, freeY}; got != want {
		t.Errorf("with Y locked the offset is %v, want %v", got, want)
	}
}

// The stage drag and the arrow keys keep a locked axis where it is and move the other one.
func TestOffsetLockHoldsAgainstDragAndArrowKeys(t *testing.T) {
	a := testOffsetApp(t)
	a.activeScreen().pairLockY = true
	a.draftRef().PairOffX, a.draftRef().PairOffY = startX, startY
	a.setPairOffset(draggedX, draggedY)
	if got, want := [2]int{a.draftRef().PairOffX, a.draftRef().PairOffY}, [2]int{draggedX, startY}; got != want {
		t.Errorf("a drag with Y locked left %v, want %v", got, want)
	}
	a.setPairOffset(a.draftRef().PairOffX, a.draftRef().PairOffY+1) // arrow Down
	if got := a.draftRef().PairOffY; got != startY {
		t.Errorf("an arrow key moved the locked Y to %d", got)
	}
	a.setPairOffset(a.draftRef().PairOffX+1, a.draftRef().PairOffY) // arrow Right
	if got := a.draftRef().PairOffX; got != draggedX+1 {
		t.Errorf("an arrow key left the free X at %d, want %d", got, draggedX+1)
	}
	a.setPairOffset(pastTheEdge, startY)
	if got := a.draftRef().PairOffX; got != offsetLimit {
		t.Errorf("a free axis went to %d, want it clamped to %d", got, offsetLimit)
	}
}

// /offset follows the lock too: it sets the free axis and keeps the locked one, and a value it does not give stays.
func TestOffsetCommandKeepsALockedAxis(t *testing.T) {
	a := testOffsetApp(t)
	a.draftRef().PairOffX, a.draftRef().PairOffY = startX, startY
	a.activeScreen().pairLockX = true
	a.handleChatCommand(fmt.Sprintf("/offset %d %d", commandX, commandY))
	if got, want := [2]int{a.draftRef().PairOffX, a.draftRef().PairOffY}, [2]int{startX, commandY}; got != want {
		t.Errorf("/offset with X locked left %v, want %v", got, want)
	}

	a.activeScreen().pairLockX = false
	a.handleChatCommand(fmt.Sprintf("/offset %d", commandX)) // X only: Y stays
	if got, want := [2]int{a.draftRef().PairOffX, a.draftRef().PairOffY}, [2]int{commandX, commandY}; got != want {
		t.Errorf("/offset with one value left %v, want %v", got, want)
	}
}

// Reset Position puts both axes at zero. A lock does not stop it, and it does not clear a lock.
func TestResetPairOffsetZeroesBothAxesEvenWhenLocked(t *testing.T) {
	a := testOffsetApp(t)
	s := a.activeScreen()
	a.draftRef().PairOffX, a.draftRef().PairOffY = savedX, savedY
	s.pairLockX, s.pairLockY = true, true
	a.resetPairOffset()
	if got, want := [2]int{a.draftRef().PairOffX, a.draftRef().PairOffY}, [2]int{0, 0}; got != want {
		t.Errorf("after Reset Position the offset is %v, want %v", got, want)
	}
	if !s.pairLockX || !s.pairLockY {
		t.Error("Reset Position cleared a lock; it should only move the values")
	}
}

// A focused field shows the reset at once, as it does for a drag.
func TestResetPairOffsetRefreshesAFocusedField(t *testing.T) {
	a := testOffsetApp(t)
	a.draftRef().PairOffX, a.draftRef().PairOffY = focusedX, focusedY
	a.ctx.Focus.Set(pairOffXFieldID)
	a.activeScreen().pairOffXText = strconv.Itoa(focusedX)
	a.resetPairOffset()
	if got := a.activeScreen().pairOffXText; got != "0" {
		t.Errorf("the focused X field shows %q after the reset, want 0", got)
	}
}

// At the smallest panel, the stage preview under the rows is still tall enough to be shown. pairPanelMinH is built from
// the row heights drawPairPanel steps by, so a taller row raises the minimum with it.
func TestPairStageStaysAtTheSmallestPanel(t *testing.T) {
	stageH := pairPanelMinH - pairRowsAboveStageH - pad
	if stageH < ghostMinHeightPx {
		t.Errorf("the stage is %d px high at the smallest panel, below the %d px it needs to be shown", stageH, ghostMinHeightPx)
	}
}

// At the smallest panel, the lock button of an offset row ends inside the right column, with the gap to the panel's
// edge that the other rows keep. The row is placed as drawPairPanel places it.
func TestOffsetLockStaysInsideThePairPanelAtItsMinimumWidth(t *testing.T) {
	const columns = 2
	panelW := pairPanelMinW
	rowX := panelW/columns + pad // rx in drawPairPanel
	lockEnd := rowX + offsetLabelW + offsetFieldW + offsetFieldGap + offsetBtnCount*offsetBtnPx + (offsetBtnCount-1)*offsetBtnGap
	if edge := panelW - pad; lockEnd > edge {
		t.Errorf("the lock button ends at %d, past the %d where the panel's right gap starts", lockEnd, edge)
	}
}
