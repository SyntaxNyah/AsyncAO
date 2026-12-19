package ui

import (
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// TestCloseTopOverlay pins Esc's "back out one layer" behaviour: it closes the
// single topmost overlay (dropdown → modal → floating panel), reports whether it
// closed anything, and leaves the rest for the next press.
func TestCloseTopOverlay(t *testing.T) {
	a := newTestApp(t, fullTestApp, &App{ctx: drawnCtx(t, nil)})

	if a.closeTopOverlay() {
		t.Fatal("nothing open: closeTopOverlay should return false")
	}

	// A floating panel closes and reports true.
	a.activeScreen().showMessages = true
	if !a.closeTopOverlay() || a.activeScreen().showMessages {
		t.Errorf("showMessages should close (closed=%v)", !a.activeScreen().showMessages)
	}

	// Priority: a confirm modal closes before a floating panel.
	a.activeScreen().showMessages = true
	a.activeScreen().banBoxKind = 1
	if !a.closeTopOverlay() {
		t.Fatal("should close the modal")
	}
	if a.activeScreen().banBoxKind != 0 {
		t.Error("ban confirm should close before the panel")
	}
	if !a.activeScreen().showMessages {
		t.Error("the panel must survive until the modal is gone")
	}
	if !a.closeTopOverlay() || a.activeScreen().showMessages {
		t.Error("the next press should close the panel")
	}

	// A dropdown wins over everything.
	a.activeScreen().showMessages = true
	openDropdownList(a.ctx, uikit.ID("swatch"), sdl.Rect{W: 100, H: 30}, []string{"red"})
	a.closeTopOverlay()
	if a.ctx.OpenDropdown() != uikit.NoWidget {
		t.Error("an open dropdown should close first")
	}
	if !a.activeScreen().showMessages {
		t.Error("the panel must survive while a dropdown was open")
	}
}

// TestCapturingKey pins that the Esc handler stands down while a key-bind capture
// is armed (those use Esc to cancel).
func TestCapturingKey(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.macroBind = -1 // mirror the real App default (NewApp sets -1 = no macro armed)
	if a.capturingKey() {
		t.Fatal("fresh app should not be capturing a key (macroBind must default to -1)")
	}
	a.shownameBindFor = "Judge"
	if !a.capturingKey() {
		t.Error("an armed hotkey capture should report capturingKey")
	}
	a.shownameBindFor = ""
	a.macroBind = 0 // 0 = armed (slot 0)
	if !a.capturingKey() {
		t.Error("an armed macro capture should report capturingKey")
	}
}

// TestEscClosedDropdownGivesPointerBack proves Escape removes the list's input layer after the list rebuilds.
func TestEscClosedDropdownGivesPointerBack(t *testing.T) {
	const (
		frame  = time.Millisecond
		inside = 5
	)
	ren, cleanup := newCaptureHarness(t)
	defer cleanup()
	c, err := uikit.NewCtx(ren, nil)
	if err != nil {
		t.Skipf("kit unavailable: %v", err)
	}
	a := newTestApp(t, fullTestApp, &App{ctx: c})
	box := sdl.Rect{X: 10, Y: 10, W: 120, H: 24}
	other := sdl.Rect{X: box.X + inside, Y: box.Y + box.H + inside, W: 40, H: 20}
	options := []string{"one", "two"}
	id := uikit.ID("pick")
	click := func(x, y int32) {
		c.BeginFrame(frame)
		c.HandleEvent(&sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONDOWN, Button: sdl.BUTTON_LEFT, X: x, Y: y})
		c.HandleEvent(&sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONUP, Button: sdl.BUTTON_LEFT, X: x, Y: y})
		c.BeginDraw()
		c.Dropdown(id, box, options, 0)
		c.FinishFrame()
	}
	drawOpen := func() {
		c.BeginFrame(frame)
		c.BeginDraw()
		c.Dropdown(id, box, options, 0)
		c.FinishFrame()
	}
	click(box.X+inside, box.Y+inside)
	drawOpen()
	if c.OpenDropdown() != id {
		t.Fatal("a clicked dropdown did not open")
	}
	drawOpen()
	if c.Hovering(other) {
		t.Fatal("the open list did not block the widget inside its rect")
	}

	a.closeTopOverlay()
	if c.OpenDropdown() != uikit.NoWidget {
		t.Fatal("Esc must close the dropdown")
	}
	c.BeginFrame(frame)
	c.BeginDraw()
	c.FinishFrame()
	c.BeginFrame(frame)
	c.BeginDraw()
	c.HandleEvent(&sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: other.X + inside, Y: other.Y + inside})
	if !c.Hovering(other) {
		t.Fatal("after Esc closed the dropdown and the list rebuilt, the widget stayed blocked")
	}
}
