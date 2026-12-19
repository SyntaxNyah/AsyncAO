package uikit

import (
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// Window owns the SDL window and cursor state.
type Window struct {
	// win backs Window.Flash; nil in headless tests, as flashing is best-effort.
	win *sdl.Window
	// winID is the window of this kit while several are open, else 0; pointerAway means the mouse is in another one.
	winID uint32
	// originX and originY are what is at the corner of a popup's window, in the coordinates the popup is drawn with.
	originX, originY int32
	// cursor is the shape this frame's widgets ask for; cursorShown is the one SDL shows. cursorHeld keeps it for as
	// long as the button is down, since a drag often outruns the handle it started on.
	cursor, cursorShown sdl.SystemCursor
	cursorHeld          bool
	cursors             [sdl.CursorCount]*sdl.Cursor
	input               *Input
}

func newWindow(in *Input) *Window { return &Window{input: in} }

func (wn *Window) beginDraw()        { wn.cursor = sdl.CursorArrow }
func (wn *Window) resetCursorShown() { wn.cursorShown = noCursor }

// applyCursor shows the cursor shape this frame asked for. A shape the system lacks keeps the one on screen.
func (wn *Window) applyCursor() {
	if wn.input.pointerAway {
		return
	}
	keep := wn.cursorHeld && wn.input.mouseDown
	wn.cursorHeld = wn.input.mouseDown
	if keep || wn.cursor == wn.cursorShown {
		return
	}
	if wn.cursors[wn.cursor] == nil {
		wn.cursors[wn.cursor] = sdl.CreateSystemCursor(wn.cursor)
	}
	wn.cursorShown = wn.cursor
	if cur := wn.cursors[wn.cursor]; cur != nil {
		_ = sdl.SetCursor(cur)
	}
}

// Window.SetCursor asks for the pointer shape this frame.
func (wn *Window) SetCursor(shape sdl.SystemCursor) { wn.cursor = shape }

// Set attaches the SDL window for attention requests (Window.Flash).
func (wn *Window) Set(win *sdl.Window) {
	wn.win = win
	wn.cursorShown = noCursor // a new window shows the system's cursor, whatever c last set
}

// Handle is the window c draws into; nil before Handle.Set.
func (wn *Window) Handle() *sdl.Window { return wn.win }

// SetID names c's window while several are open, so the pointer counts as gone when it is over another one; 0
// while c's is the only window.
func (wn *Window) SetID(id uint32) { wn.winID = id }

// ID is the id Window.SetID gave.
func (wn *Window) ID() uint32 { return wn.winID }

// Window.SetOrigin says where the corner of c's window is, in the coordinates c draws in: a popup drawn on a shared canvas.
func (wn *Window) SetOrigin(x, y int32) { wn.originX, wn.originY = x, y }

// Window.FullscreenRequested reports the fullscreen key pressed this frame.
func (wn *Window) FullscreenRequested() bool { return wn.input.fullscreenReq }

// Focused reports whether the window has input focus and isn't minimised, to gate desktop toasts to when you're
// tabbed away. A nil window (headless) reads as focused so tests never toast. Render thread only.
func (wn *Window) Focused() bool {
	if wn.win == nil {
		return true
	}
	f := wn.win.GetFlags()
	return f&sdl.WINDOW_INPUT_FOCUS != 0 && f&sdl.WINDOW_MINIMIZED == 0
}

// Flash requests user attention until the window regains focus (AO2-Client's QApplication::alert).
func (wn *Window) Flash() {
	if wn.win != nil {
		_ = wn.win.Flash(sdl.FLASH_UNTIL_FOCUSED)
	}
}

// windowDisplayIndex is the index of the display the window sits on, falling back to the primary (0) when unknown.
// Every "which monitor are we on?" caller must use it: reading display N's bounds while recentering on display 0 is the
// multi-monitor bug CenteredWindowPos documents. Render thread only.
func (wn *Window) windowDisplayIndex() int {
	if wn.win == nil {
		return primaryDisplayIndex
	}
	di, err := wn.win.GetDisplayIndex()
	if err != nil || di < 0 {
		return primaryDisplayIndex
	}
	return di
}

// DisplayUsable returns the usable size (work area minus the taskbar) of the display the window is on, or (0,0)
// if unknown. The caller clamps a requested size into it (config.ClampWindowSize). Render thread only.
func (wn *Window) DisplayUsable() (int, int) {
	if wn.win == nil {
		return 0, 0
	}
	r, err := sdl.GetDisplayUsableBounds(wn.windowDisplayIndex())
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

// Maximized reports whether the OS window is maximized (false headless). Render thread only.
func (wn *Window) Maximized() bool {
	if wn.win == nil {
		return false
	}
	return wn.win.GetFlags()&sdl.WINDOW_MAXIMIZED != 0
}

// Unmaximize drops a maximized window back to its restored geometry so a following SetSize/SetPosition sticks.
// SDL_SetWindowSize has no maximized guard (SDL_video.c), and WIN_SetWindowSize's SetWindowPos runs against an HWND
// still carrying WS_MAXIMIZE (SDL_windowswindow.c), so Windows keeps the maximized geometry and the resize does
// nothing.
//
// The maximized-only gate is deliberate: SDL_RestoreWindow gates on (MAXIMIZED | MINIMIZED), so calling it blind would
// also pop a minimized window onto the screen. Render thread only.
func (wn *Window) Unmaximize() {
	if wn.win == nil || wn.win.GetFlags()&sdl.WINDOW_MAXIMIZED == 0 {
		return
	}
	wn.win.Restore()
}

// Size reports the current window size (0,0 headless). Render thread only.
func (wn *Window) Size() (int, int) {
	if wn.win == nil {
		return 0, 0
	}
	w, h := wn.win.GetSize()
	return int(w), int(h)
}

// Resize sets the windowed size and recenters it on the display it is on (not display 0; see CenteredWindowPos).
// No-op headless; the caller clamps the size first.
//
// Deliberately does not un-maximize: applyFullscreen's leave-fullscreen snap-back shares this call and F11 must not
// change a maximized window's state. App.applyWindowSize owns that. Render thread only.
func (wn *Window) Resize(w, h int) {
	if wn.win == nil {
		return
	}
	pos := CenteredWindowPos(wn.windowDisplayIndex())
	wn.win.SetSize(int32(w), int32(h))
	wn.win.SetPosition(pos, pos)
}

// SetFullscreen toggles borderless desktop fullscreen (no display-mode change). Render thread only.
func (wn *Window) SetFullscreen(on bool) {
	if wn.win == nil {
		return
	}
	var flags uint32
	if on {
		flags = sdl.WINDOW_FULLSCREEN_DESKTOP
	}
	_ = wn.win.SetFullscreen(flags)
}

// noCursor is no cursor SDL has, so the next one asked for is set.
const noCursor sdl.SystemCursor = -1
