package ui

import (
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// NewCtx loads the embedded Go font and prepares the kit. tabRank orders the fields Tab cycles through; nil keeps
// draw order.
func NewCtx(ren *sdl.Renderer, tabRank func(id string) int) (*Ctx, error) {
	font, err := loadEmbeddedFont(UIFontSize)
	if err != nil {
		return nil, err
	}
	fontBig, err := loadEmbeddedFont(UIFontSizeBig)
	if err != nil {
		return nil, err
	}
	return &Ctx{
		Ren:     ren,
		tabRank: tabRank,
		copies:  render.NewCopyCache(ren),
		font:    font,
		fontBig: fontBig,
		// At 100% the device faces share the logical ones; SetTextDevScale rebuilds them when the UI scale changes.
		fontDev:    font,
		fontBigDev: fontBig,
		textDevPct: DefaultScalePct,
		devScale:   1.0,
		textCache:  map[textKey]cachedText{},
		widthCache: map[string]int32{},
	}, nil
}

// SetWindow attaches the SDL window for attention requests (FlashWindow).
func (c *Ctx) SetWindow(win *sdl.Window) {
	c.win = win
	c.cursorShown = noCursor // a new window shows the system's cursor, whatever c last set
}

// Window is the window c draws into; nil before SetWindow.
func (c *Ctx) Window() *sdl.Window { return c.win }

// SetWindowID names c's window while several are open, so the pointer counts as gone when it is over another one; 0
// while c's is the only window.
func (c *Ctx) SetWindowID(id uint32) { c.winID = id }

// WindowID is the id SetWindowID gave.
func (c *Ctx) WindowID() uint32 { return c.winID }

// SetOrigin says where the corner of c's window is, in the coordinates c draws in: a popup drawn on a shared canvas.
func (c *Ctx) SetOrigin(x, y int32) { c.originX, c.originY = x, y }

// PressInWindow is where the button went down, measured from the window's corner.
func (c *Ctx) PressInWindow() (x, y int32) { return c.downX - c.originX, c.downY - c.originY }

// Mouse is this frame's pointer position in the logical coordinates every hit test uses.
func (c *Ctx) Mouse() (x, y int32) { return c.mouseX, c.mouseY }

// Clicked reports a left click released this frame that nothing has taken yet.
func (c *Ctx) Clicked() bool { return c.clicked }

// TakeClick uses up this frame's left click, so the widgets drawn after see none.
func (c *Ctx) TakeClick() { c.clicked = false }

// RightClicked reports a right click released this frame that nothing has taken yet.
func (c *Ctx) RightClicked() bool { return c.rightClicked }

// TakeRightClick uses up this frame's right click.
func (c *Ctx) TakeRightClick() { c.rightClicked = false }

// DoubleClicked reports that this frame's click was the second in one place.
func (c *Ctx) DoubleClicked() bool { return c.dblClick }

// TakeDoubleClick uses up this frame's double click.
func (c *Ctx) TakeDoubleClick() { c.dblClick = false }

// TripleClicked reports that this frame's click was the third in one place.
func (c *Ctx) TripleClicked() bool { return c.tripleClick }

// TakeTripleClick uses up this frame's triple click.
func (c *Ctx) TakeTripleClick() { c.tripleClick = false }

// ClickCount is how many clicks in one place this one ends: 1, 2 or 3, then 1 again.
func (c *Ctx) ClickCount() int { return c.clickStreak }

// MouseDown reports the left button held.
func (c *Ctx) MouseDown() bool { return c.mouseDown }

// Pressed reports the left button went down this frame.
func (c *Ctx) Pressed() bool { return c.mouseDown && !c.prevMouseDown }

// MiddleHeld reports the middle button held.
func (c *Ctx) MiddleHeld() bool { return c.middleHeld }

// PressPos is where the left button last went down.
func (c *Ctx) PressPos() (x, y int32) { return c.downX, c.downY }

// PressIn reports that the left button last went down inside r.
func (c *Ctx) PressIn(r sdl.Rect) bool { return pointIn(c.downX, c.downY, r) }

// ForgetPress drops where the button went down, so letting go counts as no click on anything.
func (c *Ctx) ForgetPress() { c.downX, c.downY = -1, -1 }

// Modal reports that a modal owns the pointer: every widget outside it reads as not hovered.
func (c *Ctx) Modal() bool { return c.modalOn }

// SetModal claims the pointer for a modal, or gives it back.
func (c *Ctx) SetModal(on bool) { c.modalOn = on }

// ModalToken is the modal state SuspendModal set aside.
type ModalToken struct{ on bool }

// SuspendModal gives the pointer back for a draw under an open modal; RestoreModal claims it again.
func (c *Ctx) SuspendModal() ModalToken {
	t := ModalToken{on: c.modalOn}
	c.modalOn = false
	return t
}

// RestoreModal puts back the modal state SuspendModal set aside.
func (c *Ctx) RestoreModal(t ModalToken) { c.modalOn = t.on }

// CloseDropdown closes the open dropdown and gives the pointer back at the next frame.
func (c *Ctx) CloseDropdown() { c.ddOpen, c.modalRelease = "", true }

// Wheel is this frame's wheel steps, positive away from the user.
func (c *Ctx) Wheel() int32 { return c.wheelY }

// WheelTaken reports that a widget has used the wheel this frame.
func (c *Ctx) WheelTaken() bool { return c.wheelTaken }

// TakeWheel marks the wheel used, so scrolls that check WheelTaken leave it alone.
func (c *Ctx) TakeWheel() { c.wheelTaken = true }

// ClearWheel uses up the wheel for everything drawn after.
func (c *Ctx) ClearWheel() { c.wheelY, c.wheelTaken = 0, true }

// Key is this frame's plain key press, 0 for none or once taken; Ctrl chords arrive on Hotkey instead.
func (c *Ctx) Key() sdl.Keycode { return c.keyPressed }

// TakeKey uses up this frame's key press.
func (c *Ctx) TakeKey() { c.keyPressed = 0 }

// Hotkey is this frame's Ctrl chord that no field handled, 0 for none.
func (c *Ctx) Hotkey() sdl.Keycode { return c.hotkey }

// TakeHotkey uses up this frame's chord.
func (c *Ctx) TakeHotkey() { c.hotkey = 0 }

// Esc reports Escape pressed this frame and not yet taken.
func (c *Ctx) Esc() bool { return c.escPressed }

// TakeEsc uses up this frame's Escape.
func (c *Ctx) TakeEsc() { c.escPressed = false }

// Enter reports Enter pressed this frame and not yet taken.
func (c *Ctx) Enter() bool { return c.enter }

// TakeEnter uses up this frame's Enter.
func (c *Ctx) TakeEnter() { c.enter = false }

// Tab reports Tab pressed this frame, and whether Shift made it go back.
func (c *Ctx) Tab() (pressed, back bool) { return c.tabPressed, c.tabShift }

// TakeTab uses up this frame's Tab, so focus stays where it is.
func (c *Ctx) TakeTab() { c.tabPressed = false }

// CopyRequested reports Ctrl+C this frame that no field took.
func (c *Ctx) CopyRequested() bool { return c.copyReq }

// TakeCopy uses up this frame's Ctrl+C.
func (c *Ctx) TakeCopy() { c.copyReq = false }

// Typed is the text typed this frame that no field has taken.
func (c *Ctx) Typed() string { return c.typed }

// TakeTyped uses up this frame's typed text.
func (c *Ctx) TakeTyped() { c.typed = "" }

// Dropped is the path of a file dropped on the window this frame, "" for none.
func (c *Ctx) Dropped() string { return c.dropped }

// TakeDrop uses up this frame's dropped file.
func (c *Ctx) TakeDrop() { c.dropped = "" }

// Ctrl reports a Ctrl key held.
func (c *Ctx) Ctrl() bool { return c.ctrlHeld }

// Shift reports a Shift key held.
func (c *Ctx) Shift() bool { return c.shiftHeld }

// Alt reports an Alt key held.
func (c *Ctx) Alt() bool { return c.altHeld }

// FullscreenRequested reports the fullscreen key pressed this frame.
func (c *Ctx) FullscreenRequested() bool { return c.fullscreenReq }

// RouteUndoChords turns this frame's Ctrl+Z, Ctrl+Shift+Z and Ctrl+Y into undo or redo for the focused field, so no
// later chord handler sees them; without a focused field they stay on Hotkey.
func (c *Ctx) RouteUndoChords() {
	if c.focusID == "" {
		return
	}
	switch c.hotkey {
	case sdl.K_z:
		c.undoReq, c.redoReq = !c.shiftHeld, c.shiftHeld
		c.hotkey = 0
	case sdl.K_y:
		c.redoReq = true
		c.hotkey = 0
	}
}

// MouseIn reports the pointer inside r, ignoring clips and open modals; hovering is the check that honours them.
func (c *Ctx) MouseIn(r sdl.Rect) bool { return pointIn(c.mouseX, c.mouseY, r) }

// WindowFocused reports whether the window has input focus and isn't minimised, to gate desktop toasts to when you're
// tabbed away. A nil window (headless) reads as focused so tests never toast. Render thread only.
func (c *Ctx) WindowFocused() bool {
	if c.win == nil {
		return true
	}
	f := c.win.GetFlags()
	return f&sdl.WINDOW_INPUT_FOCUS != 0 && f&sdl.WINDOW_MINIMIZED == 0
}

// FlashWindow requests user attention until the window regains focus (AO2-Client's QApplication::alert).
func (c *Ctx) FlashWindow() {
	c.flashCount++
	if c.win != nil {
		_ = c.win.Flash(sdl.FLASH_UNTIL_FOCUSED)
	}
}

// windowDisplayIndex is the index of the display the window sits on, falling back to the primary (0) when unknown.
// Every "which monitor are we on?" caller must use it: reading display N's bounds while recentering on display 0 is the
// multi-monitor bug CenteredWindowPos documents. Render thread only.
func (c *Ctx) windowDisplayIndex() int {
	if c.win == nil {
		return primaryDisplayIndex
	}
	di, err := c.win.GetDisplayIndex()
	if err != nil || di < 0 {
		return primaryDisplayIndex
	}
	return di
}

// WindowDisplayUsable returns the usable size (work area minus the taskbar) of the display the window is on, or (0,0)
// if unknown. The caller clamps a requested size into it (config.ClampWindowSize). Render thread only.
func (c *Ctx) WindowDisplayUsable() (int, int) {
	if c.win == nil {
		return 0, 0
	}
	r, err := sdl.GetDisplayUsableBounds(c.windowDisplayIndex())
	if err != nil {
		return 0, 0
	}
	return int(r.W), int(r.H)
}

// primaryDisplayIndex is SDL's first display, the fallback when the real one is unknown; it is also what the bare
// sdl.WINDOWPOS_CENTERED hard-codes.
const primaryDisplayIndex = 0

// sdlWindowPosDisplayMax is the largest display index SDL's window-position encoding carries.
// SDL_video.h defines SDL_WINDOWPOS_CENTERED_DISPLAY(X) as a bare OR that does not mask X, while
// SDL_SetWindowPosition reads the target from the low 16 bits only (SDL_video.c, `x & 0xFFFF`). An index that overflows
// corrupts the 0x2FFF0000 mask, the value stops reading as centered, and SDL places the window at a garbage absolute
// position off every monitor. CenteredWindowPos is exported and called from cmd/asyncao, so its input isn't limited to
// SDL's own GetDisplayIndex values.
const sdlWindowPosDisplayMax = 0xFFFF

// CenteredWindowPos builds the SDL_WINDOWPOS_CENTERED_DISPLAY(n) value for one display, for SetPosition / CreateWindow.
//
// The bare sdl.WINDOWPOS_CENTERED is not "centre on the current display": it is SDL_WINDOWPOS_CENTERED_DISPLAY(0),
// always display 0, so recentering with it teleports a window dragged to a second monitor back to the primary, with a
// size clamped against the other monitor. An index outside the encodable range degrades to the primary; SDL itself
// clamps a nonexistent in-range index to 0.
func CenteredWindowPos(display int) int32 {
	if display < 0 || display > sdlWindowPosDisplayMax {
		display = primaryDisplayIndex
	}
	return int32(sdl.WINDOWPOS_CENTERED_MASK | uint32(display))
}

// WindowMaximized reports whether the OS window is maximized (false headless). Render thread only.
func (c *Ctx) WindowMaximized() bool {
	if c.win == nil {
		return false
	}
	return c.win.GetFlags()&sdl.WINDOW_MAXIMIZED != 0
}

// UnmaximizeWindow drops a maximized window back to its restored geometry so a following SetSize/SetPosition sticks.
// SDL_SetWindowSize has no maximized guard (SDL_video.c), and WIN_SetWindowSize's SetWindowPos runs against an HWND
// still carrying WS_MAXIMIZE (SDL_windowswindow.c), so Windows keeps the maximized geometry and the resize does
// nothing.
//
// The maximized-only gate is deliberate: SDL_RestoreWindow gates on (MAXIMIZED | MINIMIZED), so calling it blind would
// also pop a minimized window onto the screen. Render thread only.
func (c *Ctx) UnmaximizeWindow() {
	if c.win == nil || c.win.GetFlags()&sdl.WINDOW_MAXIMIZED == 0 {
		return
	}
	c.win.Restore()
}

// WindowSize reports the current window size (0,0 headless). Render thread only.
func (c *Ctx) WindowSize() (int, int) {
	if c.win == nil {
		return 0, 0
	}
	w, h := c.win.GetSize()
	return int(w), int(h)
}

// ResizeWindow sets the windowed size and recenters it on the display it is on (not display 0; see CenteredWindowPos).
// No-op headless; the caller clamps the size first.
//
// Deliberately does not un-maximize: applyFullscreen's leave-fullscreen snap-back shares this call and F11 must not
// change a maximized window's state. App.applyWindowSize owns that. Render thread only.
func (c *Ctx) ResizeWindow(w, h int) {
	if c.win == nil {
		return
	}
	pos := CenteredWindowPos(c.windowDisplayIndex())
	c.win.SetSize(int32(w), int32(h))
	c.win.SetPosition(pos, pos)
}

// SetWindowFullscreen toggles borderless desktop fullscreen (no display-mode change). Render thread only.
func (c *Ctx) SetWindowFullscreen(on bool) {
	if c.win == nil {
		return
	}
	var flags uint32
	if on {
		flags = sdl.WINDOW_FULLSCREEN_DESKTOP
	}
	_ = c.win.SetFullscreen(flags)
}

// notePointerWindow moves the pointer out of a Ctx whose window it is not over. A drag that left the window goes on.
func (c *Ctx) notePointerWindow() {
	away := c.winID != 0 && !c.mouseDown && sdl.GetMouseFocusID() != c.winID
	if away {
		c.mouseX, c.mouseY = -1, -1
	} else if c.pointerAway {
		c.cursorShown = noCursor // the other window may have set another
	}
	c.pointerAway = away
}

// noCursor is no cursor SDL has, so the next one asked for is set.
const noCursor sdl.SystemCursor = -1
