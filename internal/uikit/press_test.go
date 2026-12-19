package uikit

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

var (
	pressTestA     = ID("press-test/a")
	pressTestB     = ID("press-test/b")
	pressTestRectA = sdl.Rect{X: 0, Y: 0, W: 30, H: 30}
	pressTestRectB = sdl.Rect{X: 20, Y: 0, W: 30, H: 30}
)

// pressTestBelow reports whether a widget asked now, under the pointer, would get a click.
func pressTestBelow(c *Ctx) bool {
	return c.Input.Pressable(ID("press-test/below"), sdl.Rect{X: c.Input.mouseX, Y: c.Input.mouseY, W: 1, H: 1}, PressOpts{}).Clicked
}

// pressTestFrame starts a real frame and delivers one pointer event before its draw pass.
func pressTestFrame(c *Ctx, x, y int32, eventType uint32) {
	c.Frame.Begin(0)
	c.Frame.BeginDraw()
	c.Input.HandleEvent(&sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: x, Y: y})
	if eventType != 0 {
		c.Input.HandleEvent(&sdl.MouseButtonEvent{Type: eventType, Button: sdl.BUTTON_LEFT, X: x, Y: y})
	}
}

func TestClickNeedsPressAndReleaseOnSameWidget(t *testing.T) {
	t.Run("release without a press", func(t *testing.T) {
		c := NewBareCtx(nil, nil)
		pressTestFrame(c, 25, 10, sdl.MOUSEBUTTONUP)
		if got := c.Input.Pressable(pressTestB, pressTestRectB, PressOpts{}).Clicked; got {
			t.Fatal("a release with no preceding press clicked a widget")
		}
		if pressTestBelow(c) {
			t.Fatal("a release with no preceding press clicked a widget asked later")
		}
	})

	t.Run("press on one widget and release on another", func(t *testing.T) {
		c := NewBareCtx(nil, nil)
		pressTestFrame(c, 25, 10, sdl.MOUSEBUTTONDOWN)
		c.Input.Pressable(pressTestA, pressTestRectA, PressOpts{})
		c.Input.Pressable(pressTestB, pressTestRectB, PressOpts{})
		pressTestFrame(c, 35, 10, sdl.MOUSEBUTTONUP)
		a := c.Input.Pressable(pressTestA, pressTestRectA, PressOpts{})
		b := c.Input.Pressable(pressTestB, pressTestRectB, PressOpts{})
		if a.Clicked || b.Clicked {
			t.Fatalf("cross-widget release clicked A=%v B=%v", a.Clicked, b.Clicked)
		}
		if pressTestBelow(c) {
			t.Fatal("the captured release clicked a widget asked later")
		}
	})

	t.Run("press and release on the same widget", func(t *testing.T) {
		c := NewBareCtx(nil, nil)
		pressTestFrame(c, 25, 10, sdl.MOUSEBUTTONDOWN)
		if got := c.Input.Pressable(pressTestA, pressTestRectA, PressOpts{}).Clicked; got {
			t.Fatal("an ordinary widget fired on press")
		}
		pressTestFrame(c, 25, 10, sdl.MOUSEBUTTONUP)
		if got := c.Input.Pressable(pressTestA, pressTestRectA, PressOpts{}).Clicked; !got {
			t.Fatal("a press and release on one widget did not click")
		}
	})
}

func TestCaptureKeepsPointerUntilRelease(t *testing.T) {
	c := NewBareCtx(nil, nil)
	pressTestFrame(c, 25, 10, sdl.MOUSEBUTTONDOWN)
	a := c.Input.Pressable(pressTestA, pressTestRectA, PressOpts{})
	b := c.Input.Pressable(pressTestB, pressTestRectB, PressOpts{})
	if !a.Pressed || b.Hover || b.Pressed {
		t.Fatalf("overlapping press: A=%+v B=%+v, want only A pressed", a, b)
	}

	// B is drawn first on later passes. A's capture still wins even when the pointer is only over B.
	pressTestFrame(c, 35, 10, 0)
	b = c.Input.Pressable(pressTestB, pressTestRectB, PressOpts{})
	a = c.Input.Pressable(pressTestA, pressTestRectA, PressOpts{})
	if b.Hover || !a.Pressed {
		t.Fatalf("capture moved to B while held: A=%+v B=%+v", a, b)
	}
	pressTestFrame(c, 35, 10, sdl.MOUSEBUTTONUP)
	if c.Input.Pressable(pressTestB, pressTestRectB, PressOpts{}).Clicked {
		t.Fatal("releasing over B clicked B after the press belonged to A")
	}
	if c.Input.Pressable(pressTestA, pressTestRectA, PressOpts{}).Clicked {
		t.Fatal("releasing outside A clicked A")
	}

	// A fresh press after the release belongs to B normally.
	pressTestFrame(c, 35, 10, sdl.MOUSEBUTTONDOWN)
	c.Input.Pressable(pressTestB, pressTestRectB, PressOpts{})
	pressTestFrame(c, 35, 10, sdl.MOUSEBUTTONUP)
	if !c.Input.Pressable(pressTestB, pressTestRectB, PressOpts{}).Clicked {
		t.Fatal("capture did not end after the button went up")
	}
}

func TestCaptureSurvivesSkippedDrawFrames(t *testing.T) {
	c := NewBareCtx(nil, nil)
	pressTestFrame(c, 25, 10, sdl.MOUSEBUTTONDOWN)
	c.Input.Pressable(pressTestA, pressTestRectA, PressOpts{})

	// Input frames with no draw pass must not forget the owner or offer the press to another widget.
	c.Frame.Begin(0)
	c.Input.HandleEvent(&sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: 35, Y: 10})
	c.Frame.Begin(0)
	c.Input.HandleEvent(&sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONUP, Button: sdl.BUTTON_LEFT, X: 35, Y: 10})
	c.Frame.BeginDraw()
	if c.Input.Pressable(pressTestB, pressTestRectB, PressOpts{}).Clicked {
		t.Fatal("a release after skipped draw frames clicked the widget under the pointer")
	}
}

func TestActOnPressFiresOnPress(t *testing.T) {
	c := NewBareCtx(nil, nil)
	opts := PressOpts{OnPress: true}
	pressTestFrame(c, 25, 10, sdl.MOUSEBUTTONDOWN)
	if !c.Input.Pressable(pressTestA, pressTestRectA, opts).Clicked {
		t.Fatal("act-on-press did not fire while the button was down")
	}
	pressTestFrame(c, 35, 10, sdl.MOUSEBUTTONUP)
	if c.Input.Pressable(pressTestA, pressTestRectA, opts).Clicked {
		t.Fatal("act-on-press fired a second time on release")
	}
	if c.Input.Pressable(pressTestB, pressTestRectB, PressOpts{}).Clicked {
		t.Fatal("the release selected a different widget after act-on-press")
	}
}

func TestPressOnEmptySpaceBlocksReleaseOnWidget(t *testing.T) {
	c := NewBareCtx(nil, nil)
	pressTestFrame(c, 100, 100, sdl.MOUSEBUTTONDOWN)
	pressTestFrame(c, 25, 10, sdl.MOUSEBUTTONUP) // the finished empty pass assigns the press to nobody
	if c.Input.Pressable(pressTestA, pressTestRectA, PressOpts{}).Clicked {
		t.Fatal("a press that began on empty space clicked a widget on release")
	}
}

func TestNoWidgetCannotTakePress(t *testing.T) {
	c := NewBareCtx(nil, nil)
	pressTestFrame(c, 25, 10, sdl.MOUSEBUTTONDOWN)
	if c.Input.Pressable(NoWidget, pressTestRectA, PressOpts{OnPress: true}).Clicked {
		t.Fatal("NoWidget acted as a clickable widget")
	}
	if !c.Input.Pressable(pressTestA, pressTestRectA, PressOpts{OnPress: true}).Clicked {
		t.Fatal("the invalid widget consumed a press needed by the valid widget behind it")
	}
}

func TestClickedPressIsNoLongerNew(t *testing.T) {
	c := NewBareCtx(nil, nil)
	// Press and release in one frame: the click opens a menu drawn later in the same pass.
	pressTestFrame(c, 25, 10, sdl.MOUSEBUTTONDOWN)
	c.Input.HandleEvent(&sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONUP, Button: sdl.BUTTON_LEFT, X: 25, Y: 10})
	if !c.Input.Pressable(pressTestA, pressTestRectA, PressOpts{}).Clicked {
		t.Fatal("a press and release in one frame did not click")
	}
	if c.Input.Pressed() {
		t.Fatal("the press that clicked still counts as new, so what it opened would close on it")
	}
}

func TestPressOutsideLeavesAnotherWidgetsPress(t *testing.T) {
	c := NewBareCtx(nil, nil)
	pressTestFrame(c, 25, 10, sdl.MOUSEBUTTONDOWN)
	c.Input.Pressable(pressTestA, pressTestRectA, PressOpts{})
	menuID := ID("press-outside-menu")
	menu := sdl.Rect{X: 100, Y: 100, W: 30, H: 30}
	c.Layers.Open(menuID, LayerPopover, CloseOpts{OutsidePress: true})
	if !c.Layers.Begin(menuID, menu) {
		t.Fatal("the menu did not open")
	}
	c.Layers.End()
	c.Layers.HandleInput()
	if c.Layers.IsOpen(menuID) {
		t.Fatal("a press outside the menu did not close it")
	}
	if !c.Input.HasCapture(pressTestA) {
		t.Fatal("the menu's click-away took the press from the widget that had it")
	}
	pressTestFrame(c, 25, 10, sdl.MOUSEBUTTONUP)
	if !c.Input.Pressable(pressTestA, pressTestRectA, PressOpts{}).Clicked {
		t.Fatal("the widget lost its click to the menu's click-away")
	}
}
