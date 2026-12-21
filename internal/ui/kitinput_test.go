package ui

import (
	"github.com/SyntaxNyah/AsyncAO/internal/text/texttest"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// Test input for the kit, fed through Input.HandleEvent as SDL would feed it.

func drawCourtroomTestFrame(a *App, w, h int32) {
	a.ctx.Frame.BeginDraw()
	a.drawCourtroom(w, h)
	a.ctx.Frame.Finish()
}

func drawLayoutEditorTestFrame(a *App, w, h int32, lay *themeLayoutCache) {
	a.ctx.Frame.BeginDraw()
	a.drawLayoutEditor(w, h, lay)
	a.ctx.Frame.Finish()
}

// pointerFixups bounds the steps pointAt takes to land on a logical position at a scaled or offset window.
const pointerFixups = 4

// pointAt moves the pointer to logical (x, y) and returns the window position it used.
func pointAt(c *uikit.Ctx, x, y int32) (devX, devY int32) {
	devX, devY = x, y
	for range pointerFixups {
		c.Input.HandleEvent(&sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: devX, Y: devY})
		mx, my := c.Input.Mouse()
		if mx == x && my == y {
			break
		}
		devX, devY = devX+x-mx, devY+y-my
	}
	return devX, devY
}

// mouseButton sends one button event at logical (x, y).
func mouseButton(c *uikit.Ctx, x, y int32, button uint8, down bool) {
	devX, devY := pointAt(c, x, y)
	ev := &sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONUP, Button: button, X: devX, Y: devY}
	if down {
		ev.Type = sdl.MOUSEBUTTONDOWN
	}
	c.Input.HandleEvent(ev)
}

// pressAt puts the left button down at (x, y).
func pressAt(c *uikit.Ctx, x, y int32) { mouseButton(c, x, y, sdl.BUTTON_LEFT, true) }

// releaseAt lets the left button up at (x, y), which is a click.
func releaseAt(c *uikit.Ctx, x, y int32) { mouseButton(c, x, y, sdl.BUTTON_LEFT, false) }

// freshClickAway is how far from its target clickAt first clicks, so the target click starts a new click streak.
const freshClickAway = 1 << 10

// clickAt presses and releases the left button at (x, y): a single click, never the second of a double click.
func clickAt(c *uikit.Ctx, x, y int32) {
	pressAt(c, x+freshClickAway, y)
	releaseAt(c, x+freshClickAway, y)
	pressAt(c, x, y)
	releaseAt(c, x, y)
	c.Layers.HandleInput()
}

// clickOverFrames presses at (x, y) in one frame and releases in the next, running draw after each, as a real click
// spans frames.
func clickOverFrames(c *uikit.Ctx, x, y int32, draw func()) {
	c.Frame.Begin(0)
	c.Frame.BeginDraw()
	pressAt(c, x, y)
	c.Layers.HandleInput()
	draw()
	c.Frame.Begin(0)
	c.Frame.BeginDraw()
	releaseAt(c, x, y)
	c.Layers.HandleInput()
	draw()
}

// clickReachesBelow reports whether a widget asked now, under the pointer, would get a click: a click nothing took.
// It asks as a widget, so call it last for a gesture.
func clickReachesBelow(c *uikit.Ctx) bool {
	x, y := c.Input.Mouse()
	return c.Input.Pressable(uikit.ID("clickReachesBelow"), sdl.Rect{X: x, Y: y, W: 1, H: 1}, uikit.PressOpts{}).Clicked
}

// click presses and releases the left button where the pointer is.
func click(c *uikit.Ctx) {
	x, y := c.Input.Mouse()
	clickAt(c, x, y)
}

// press puts the left button down where the pointer is.
func press(c *uikit.Ctx) {
	x, y := c.Input.Mouse()
	pressAt(c, x, y)
}

// release lets the left button up where the pointer is.
func release(c *uikit.Ctx) {
	x, y := c.Input.Mouse()
	releaseAt(c, x, y)
}

// widgetFrame starts one frame with the pointer at (x, y) and the left button held or not; letting it up is a click.
func widgetFrame(c *uikit.Ctx, x, y int32, down bool) {
	was := c.Input.MouseDown()
	c.Frame.Begin(frameHarnessDt)
	c.Frame.BeginDraw()
	pointAt(c, x, y)
	switch {
	case down && !was:
		pressAt(c, x, y)
	case !down && was:
		releaseAt(c, x, y)
	}
	c.Layers.HandleInput()
}

// rightClickAt presses and releases the right button at (x, y).
func rightClickAt(c *uikit.Ctx, x, y int32) {
	mouseButton(c, x, y, sdl.BUTTON_RIGHT, true)
	mouseButton(c, x, y, sdl.BUTTON_RIGHT, false)
}

// wheelBy scrolls the wheel by steps.
func wheelBy(c *uikit.Ctx, steps int32) {
	c.Input.HandleEvent(&sdl.MouseWheelEvent{Type: sdl.MOUSEWHEEL, Y: steps})
}

// keyDown presses key with the modifiers in mod held.
func keyDown(c *uikit.Ctx, key sdl.Keycode, mod uint16) {
	c.Input.HandleEvent(&sdl.KeyboardEvent{Type: sdl.KEYDOWN, State: 1, Keysym: sdl.Keysym{Sym: key, Mod: mod}})
}

// holdMods holds the modifiers in mod and nothing else, as the release of an unrelated key reports them.
func holdMods(c *uikit.Ctx, mod uint16) {
	c.Input.HandleEvent(&sdl.KeyboardEvent{Type: sdl.KEYUP, Keysym: sdl.Keysym{Mod: mod}})
}

// typeText commits text as an input method would.
func typeText(c *uikit.Ctx, text string) {
	c.Input.HandleEvent(&sdl.TextInputEvent{Type: sdl.TEXTINPUT, Text: text})
}

// rightClick presses and releases the right button where the pointer is.
func rightClick(c *uikit.Ctx) {
	x, y := c.Input.Mouse()
	rightClickAt(c, x, y)
}

// pointerX and pointerY are the pointer's logical position, one axis at a time.
func pointerX(c *uikit.Ctx) int32 {
	x, _ := c.Input.Mouse()
	return x
}

func pointerY(c *uikit.Ctx) int32 {
	_, y := c.Input.Mouse()
	return y
}

// pendingFocus is the field a Focus.Request request will focus at the next frame, NoWidget for none; it takes the request.
func pendingFocus(c *uikit.Ctx) uikit.WidgetID {
	probe := uikit.NewBareCtx(nil, nil)
	c.Focus.PassRequest(probe)
	probe.Frame.Begin(0)
	return probe.Focus.ID()
}

// armHoverPreview registers trigger r under id as the open hover preview's, as a right-click on it does, and leaves
// the pointer where it was.
func armHoverPreview(c *uikit.Ctx, id uikit.WidgetID, r sdl.Rect) {
	x, y := c.Input.Mouse()
	rightClickAt(c, r.X+r.W/2, r.Y+r.H/2)
	c.Tips.HoverPreview(id, r)
	c.Input.TakeRightClick()
	pointAt(c, x, y)
}

// hoverArmed reports a hover preview trigger registered.
func hoverArmed(c *uikit.Ctx) bool {
	_, armed := c.Tips.HoverPreviewTrigger()
	return armed
}

// drawnCtx is a kit with a headless renderer and the embedded fonts, for tests that draw widgets; tabRank orders its
// Tab chain as in NewCtx.
func drawnCtx(t *testing.T, tabRank func(id uikit.WidgetID) int) *uikit.Ctx {
	t.Helper()
	ren, cleanup := newCaptureHarness(t)
	t.Cleanup(cleanup)
	c, err := uikit.NewCtx(ren, tabRank, texttest.New(t))
	if err != nil {
		t.Skipf("kit unavailable: %v", err)
	}
	t.Cleanup(c.Destroy)
	return c
}

// openDropdownList opens dropdown id over r as a click on it does, and draws it open once so its list takes input;
// c must come from drawnCtx. The list opens below r, one row per option, each r.H tall when the font fits.
func openDropdownList(c *uikit.Ctx, id uikit.WidgetID, r sdl.Rect, options []string) {
	x, y := c.Input.Mouse()
	c.Frame.Begin(0)
	clickAt(c, r.X+r.W/2, r.Y+r.H/2)
	c.Frame.BeginDraw()
	c.Dropdowns.Show(id, r, options, 0)
	c.Frame.Finish()
	c.Frame.Begin(0)
	pointAt(c, x, y)
	c.Frame.BeginDraw()
	c.Dropdowns.Show(id, r, options, 0)
	c.Frame.Finish()
}

// tabPressed reports a Tab press this frame that nothing has taken.
func tabPressed(c *uikit.Ctx) bool {
	pressed, _ := c.Input.Tab()
	return pressed
}

// tabFrom is the field Tab, or Shift+Tab when back, focuses from field from, with fields drawn in seq's order.
func tabFrom(c *uikit.Ctx, seq []string, from uikit.WidgetID, back bool) uikit.WidgetID {
	c.Frame.Begin(0)
	c.Focus.Set(from)
	c.Frame.BeginDraw()
	for _, id := range seq {
		c.Fields.TextField(uikit.ID(id), sdl.Rect{W: 1, H: 1}, "", "")
	}
	var mod uint16
	if back {
		mod = sdl.KMOD_SHIFT
	}
	keyDown(c, sdl.K_TAB, mod)
	c.Frame.Begin(0)
	return c.Focus.ID()
}

// openTestFont opens the font in data at size, for a test that has SDL_ttf running; data must stay referenced while
// the font is open, and the caller closes it before SDL_ttf quits.
func openTestFont(t testing.TB, data []byte, size int) *ttf.Font {
	t.Helper()
	rw, err := sdl.RWFromMem(data)
	if err != nil {
		t.Fatalf("font bytes: %v", err)
	}
	f, err := ttf.OpenFontRW(rw, 1, size)
	if err != nil {
		t.Fatalf("SDL_ttf could not open the font: %v", err)
	}
	return f
}
