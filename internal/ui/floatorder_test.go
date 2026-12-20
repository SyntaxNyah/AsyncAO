package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// clickStep is closer than any control's size, so a sweep can't miss one.
const clickStep = int32(12)

func overlap(a, b sdl.Rect) sdl.Rect {
	x, y := max(a.X, b.X), max(a.Y, b.Y)
	return sdl.Rect{X: x, Y: y, W: min(a.X+a.W, b.X+b.W) - x, H: min(a.Y+a.H, b.Y+b.H) - y}
}

// styleAfterClicks clicks all over r and reports whether any click changed the player's sprite style.
func styleAfterClicks(a *App, r sdl.Rect, reset func()) bool {
	for y := r.Y + 1; y < r.Y+r.H; y += clickStep {
		for x := r.X + 1; x < r.X+r.W; x += clickStep {
			a.d.Prefs.SetSpriteStyle(config.SpriteStylePref{})
			reset()
			driveFrame(a)
			driveClickAt(a, x, y)
			if a.d.Prefs.Load().MySpriteStyle != (config.SpriteStylePref{}) {
				return true
			}
		}
	}
	return false
}

// restyleAt opens the Restyle window at x, y and returns the part below its title bar.
func restyleAt(a *App, x, y int32) sdl.Rect {
	a.activeScreen().styleBoxPlaced, a.activeScreen().stylePrevOff = true, true
	a.activeScreen().styleBoxX, a.activeScreen().styleBoxY = x, y
	a.openFloatPanel(floatStyle)
	r, _ := a.styleBoxRect(frameHarnessW, frameHarnessH)
	return sdl.Rect{X: r.X, Y: r.Y + extrasTitleH, W: r.W - styleGripW, H: r.H - extrasTitleH}
}

// pinnedX and pinnedY hold a window still: one that was never placed shifts itself off the others.
const pinnedX, pinnedY = int32(300), int32(60)

func placePair(a *App) {
	a.pairWin.placed, a.pairWin.x, a.pairWin.y = true, pinnedX, pinnedY
	a.openFloatPanel(floatPair)
}

func TestClickReachesOnlyTheTopWindow(t *testing.T) {
	const w, h = frameHarnessW, frameHarnessH
	for name, cover := range map[string]struct {
		open func(a *App)
		rect func(a *App) sdl.Rect
	}{
		"pair": {
			open: placePair,
			rect: func(a *App) sdl.Rect { return a.pairPanelRect(w, h) },
		},
		"timer": {
			open: func(a *App) {
				a.timerWin.placed, a.timerWin.x, a.timerWin.y = true, pinnedX, pinnedY
				a.openFloatPanel(floatTimer)
			},
			rect: func(a *App) sdl.Rect { return a.timerPanelRect(w, h) },
		},
		"hotkey sheet": {
			open: func(a *App) { a.openHotkeyCheatSheet() },
			rect: func(a *App) sdl.Rect { return a.hkSheetRect(w, h) },
		},
		"quit dialog": {
			open: func(a *App) { a.openQuitConfirm() },
			rect: func(a *App) sdl.Rect { return sdl.Rect{W: w, H: h} },
		},
		"command palette": {
			open: func(a *App) { a.openPalette(); a.paletteQuery = "no such command" },
			rect: func(a *App) sdl.Rect { return sdl.Rect{W: w, H: h} },
		},
	} {
		t.Run(name, func(t *testing.T) {
			a, cleanup := stageFrameDrivenApp(t)
			t.Cleanup(cleanup)
			body := restyleAt(a, pinnedX+pad, pinnedY+pad)
			driveFrame(a) // Restyle opens first, so the next window lands on top of it
			cover.open(a)
			under := overlap(body, cover.rect(a))
			if under.W < clickStep || under.H < clickStep {
				t.Fatalf("the windows don't overlap: %+v", under)
			}
			if styleAfterClicks(a, under, func() { cover.open(a) }) {
				t.Error("a click on the top window changed a setting in Restyle underneath")
			}
		})
	}

	t.Run("nothing on top", func(t *testing.T) {
		a, cleanup := stageFrameDrivenApp(t)
		t.Cleanup(cleanup)
		if !styleAfterClicks(a, restyleAt(a, pad, pad), func() {}) {
			t.Error("Restyle ignored every click with nothing above it")
		}
	})
}

func TestClickOnRestyleDoesNotReachTheExtrasBoxUnderIt(t *testing.T) {
	a, cleanup := stageFrameDrivenApp(t)
	t.Cleanup(cleanup)
	a.openFloatPanel(floatExtras)
	extras := a.extrasBoxRect(frameHarnessW, frameHarnessH)
	body := restyleAt(a, extras.X+pad, extras.Y+pad)
	area := overlap(body, extras)
	ran := false
	for i := range a.extrasWidgets() {
		a.extrasWidgetCache[i].run = func() { ran = true }
	}
	click := func() {
		for y := area.Y + 1; y < area.Y+area.H; y += clickStep {
			for x := area.X + 1; x < area.X+area.W; x += clickStep {
				driveClickAt(a, x, y)
			}
		}
	}
	click()
	if ran {
		t.Error("a click on Restyle also ran an Extras button underneath")
	}
	a.closeFloatPanel(floatStyle)
	click()
	if !ran {
		t.Error("with Restyle closed the Extras buttons must work")
	}
}

// driveHeldMouse runs one real frame with the button held or not.
func driveHeldMouse(a *App, x, y int32, down bool) {
	a.ctx.Frame.Begin(frameHarnessDt)
	pointAt(a.ctx, x, y)
	switch {
	case down && !a.ctx.Input.MouseDown():
		press(a.ctx)
	case !down && a.ctx.Input.MouseDown():
		release(a.ctx)
		a.ctx.Input.TakeClick()
	}
	a.Frame(frameHarnessDt, frameHarnessW, frameHarnessH)
}

func TestPressMovesOnlyTheTopWindow(t *testing.T) {
	a, cleanup := stageFrameDrivenApp(t)
	t.Cleanup(cleanup)
	a.activeScreen().styleBoxPlaced = true
	a.openFloatPanel(floatStyle)
	a.activeScreen().styleBoxX, a.activeScreen().styleBoxY = pinnedX, 0
	driveFrame(a)
	style, _ := a.styleBoxRect(frameHarnessW, frameHarnessH)
	placePair(a)
	a.pairWin.y = style.Y // both title bars under the cursor
	pair := a.pairPanelRect(frameHarnessW, frameHarnessH)

	const moved = int32(60)
	x, y := pair.X+3*pad, pair.Y+extrasTitleH-1 // below the menu bar
	driveHeldMouse(a, x, y, false)
	driveHeldMouse(a, x, y, true)
	driveHeldMouse(a, x+moved, y+moved, true)
	driveHeldMouse(a, x+moved, y+moved, false)
	if got, _ := a.styleBoxRect(frameHarnessW, frameHarnessH); got != style {
		t.Errorf("Restyle moved from %+v to %+v under the Pair window", style, got)
	}
	if got := a.pairPanelRect(frameHarnessW, frameHarnessH); got.X == pair.X {
		t.Error("the Pair window didn't move")
	}
}

func TestHeldPressStaysWithItsWindow(t *testing.T) {
	a, cleanup := stageFrameDrivenApp(t)
	t.Cleanup(cleanup)
	placePair(a)
	pair := a.pairPanelRect(frameHarnessW, frameHarnessH)
	body := restyleAt(a, pad, pair.Y)
	driveFrame(a)

	// Press in Restyle, then drag onto Pair's title bar: Pair must not start moving.
	driveHeldMouse(a, body.X+1, body.Y+1, true)
	for range 2 {
		driveHeldMouse(a, pair.X+pair.W/2, pair.Y+pad, true)
	}
	if a.pairWin.dragging {
		t.Error("a press that began in Restyle started dragging the Pair window")
	}
	driveHeldMouse(a, pair.X+pair.W/2, pair.Y+pad, false)
	driveHeldMouse(a, pair.X+pair.W/2, pair.Y+pad, true)
	if !a.pairWin.dragging {
		t.Error("a new press on Pair's title bar must drag it")
	}
}

func TestClickThatOpensAWindowDoesNotPressInIt(t *testing.T) {
	a, cleanup := stageFrameDrivenApp(t)
	t.Cleanup(cleanup)
	a.openFloatPanel(floatExtras)
	extras := a.extrasBoxRect(frameHarnessW, frameHarnessH)
	area := sdl.Rect{X: extras.X + pad, Y: extras.Y + extras.H/3, W: extras.W - 4*pad, H: extras.H / 2}
	for i := range a.extrasWidgets() {
		a.extrasWidgetCache[i].run = func() { restyleAt(a, area.X, area.Y) }
	}
	for y := area.Y + extrasTitleH; y < area.Y+area.H; y += clickStep {
		a.closeFloatPanel(floatStyle)
		driveFrame(a)
		driveClickAt(a, area.X+styleBoxPad+1, y)
		if a.d.Prefs.Load().MySpriteStyle != (config.SpriteStylePref{}) {
			t.Fatal("the click that opened Restyle also pressed a control in it")
		}
	}
	if !a.floatPanelOpen(floatID{layer: floatStyle}) {
		t.Error("no click reached an Extras button")
	}
}

func TestWindowClosedMidDragReleasesTheMouse(t *testing.T) {
	a, cleanup := stageFrameDrivenApp(t)
	t.Cleanup(cleanup)
	placePair(a)
	pair := a.pairPanelRect(frameHarnessW, frameHarnessH)
	driveHeldMouse(a, pair.X+pad, pair.Y+pad, true)
	if !a.pairWin.dragging {
		t.Fatal("the Pair window didn't start moving")
	}
	a.closeFloatPanel(floatPair)
	driveHeldMouse(a, 0, 0, false)
	if !styleAfterClicks(a, restyleAt(a, pad, pad), func() {}) {
		t.Error("Restyle is dead after another window closed mid-drag")
	}
}

// styleOverPair opens Pair and then Restyle on top of it, and returns a point inside both, clear of every control.
func styleOverPair(t *testing.T) (a *App, x, y int32) {
	t.Helper()
	a, cleanup := stageFrameDrivenApp(t)
	t.Cleanup(cleanup)
	placePair(a)
	driveFrame(a)
	body := restyleAt(a, pinnedX+pad, pinnedY+pad)
	driveFrame(a)
	return a, body.X + 1, body.Y + 1
}

// front is the window drawn last, over all the others.
func front(a *App) floatLayer {
	floating := a.ctx.Layers.FloatingReverse()
	widget, _, ok := floating.Next()
	if !ok {
		return floatNone
	}
	id, known := a.floatIDForWidget(widget)
	if !known {
		return floatNone
	}
	return id.layer
}

func TestOpenedWindowComesToTheFront(t *testing.T) {
	a, x, y := styleOverPair(t)
	if front(a) != floatStyle || windowAt(a, x, y) != floatStyle {
		t.Error("Restyle opened last but isn't in front")
	}
	a.closeFloatPanel(floatPair)
	driveFrame(a)
	placePair(a)
	driveFrame(a)
	if front(a) != floatPair || windowAt(a, x, y) != floatPair {
		t.Error("the reopened Pair window isn't in front")
	}
}

func TestPiecesAndInviteLayersBlockTheWindowBeneath(t *testing.T) {
	const (
		inviteGID      = 1
		inviteOwnerUID = 2
		inviteClickW   = 100
	)
	t.Run("pieces", func(t *testing.T) {
		a, cleanup := stageFrameDrivenApp(t)
		defer cleanup()
		a.toolboxPinned = true
		a.openToolboxPieces()
		a.piecesWin.placed, a.piecesWin.x, a.piecesWin.y = true, pinnedX, pinnedY
		panel := a.toolboxPiecesRect(frameHarnessW, frameHarnessH)
		restyleAt(a, panel.X, panel.Y-extrasTitleH)
		driveFrame(a)
		under := sdl.Rect{X: panel.X, Y: panel.Y, W: clickStep, H: clickStep}
		if styleAfterClicks(a, under, func() {
			a.toolboxPinned = true
			a.openToolboxPieces()
		}) {
			t.Error("a click beneath the pieces panel changed the window under it")
		}
	})
	t.Run("invite", func(t *testing.T) {
		a, cleanup := stageFrameDrivenApp(t)
		defer cleanup()
		r := a.inviteToastRect(frameHarnessW)
		body := restyleAt(a, r.X, r.Y-extrasTitleH)
		driveFrame(a)
		a.queueGroupInvite(inviteGID, "Squad", inviteOwnerUID, "Owner")
		under := overlap(body, r)
		under.W = min(under.W, inviteClickW)
		if under.W < clickStep || under.H < clickStep {
			t.Fatalf("the invite and the window beneath do not overlap: %+v", under)
		}
		if styleAfterClicks(a, under, func() {}) {
			t.Error("a click beneath the invite banner changed the window under it")
		}
	})
}

func TestPressBringsAWindowToTheFront(t *testing.T) {
	a, x, y := styleOverPair(t)
	pair := a.pairPanelRect(frameHarnessW, frameHarnessH)

	driveHeldMouse(a, pair.X+pair.W-pad, pair.Y+pair.H/2, false)
	if front(a) != floatStyle {
		t.Error("moving the mouse over a window must not raise it")
	}
	driveHeldMouse(a, pair.X+pair.W-pad, pair.Y+pair.H/2, true) // a part of Pair that Restyle leaves free
	if front(a) != floatPair {
		t.Fatal("a press on the Pair window didn't bring it to the front")
	}
	driveHeldMouse(a, x, y, true)
	driveHeldMouse(a, x, y, false)
	if front(a) != floatPair || windowAt(a, x, y) != floatPair {
		t.Error("dragging over Restyle changed the order")
	}
}

func TestDialogPressDoesNotReorderTheWindows(t *testing.T) {
	a, _, _ := styleOverPair(t)
	pair := a.pairPanelRect(frameHarnessW, frameHarnessH)
	a.openQuitConfirm()
	driveFrame(a)
	driveHeldMouse(a, pair.X+pair.W-pad, pair.Y+pair.H/2, true)
	if front(a) != floatStyle {
		t.Error("a press on the quit dialog raised a window under it")
	}
}

func TestEscClosesTheFrontWindowFirst(t *testing.T) {
	a, _, _ := styleOverPair(t)
	driveEscape(a)
	if a.floatPanelOpen(floatID{layer: floatStyle}) || !a.floatPanelOpen(floatID{layer: floatPair}) {
		t.Errorf("after one Esc: Restyle open %v, Pair open %v; want only Pair", a.floatPanelOpen(floatID{layer: floatStyle}), a.floatPanelOpen(floatID{layer: floatPair}))
	}
	driveEscape(a)
	if a.floatPanelOpen(floatID{layer: floatPair}) {
		t.Error("the second Esc left Pair open")
	}
}

func TestWindowOrderSurvivesAFullScreenPopup(t *testing.T) {
	a, _, _ := styleOverPair(t)
	a.ctx.Layers.RaiseIn(a.activeLayerScope(), floatID{layer: floatPair}.widgetID())
	a.openBgPicker()
	driveFrame(a)
	a.closeBgPicker()
	driveFrame(a)
	if front(a) != floatPair {
		t.Error("the windows changed order behind the background picker")
	}
}

// windowAt is the topmost window at x, y.
func windowAt(a *App, x, y int32) floatLayer {
	pointAt(a.ctx, x, y)
	return a.floatAtCursor(frameHarnessW, frameHarnessH).layer
}
