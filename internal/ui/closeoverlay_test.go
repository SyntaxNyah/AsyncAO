package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

func escapeOverlayTestEvent() sdl.Event {
	return &sdl.KeyboardEvent{Type: sdl.KEYDOWN, Keysym: sdl.Keysym{Sym: sdl.K_ESCAPE}}
}

func escapeOverlayTestClick(x, y int32) []sdl.Event {
	return []sdl.Event{
		&sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONDOWN, Button: sdl.BUTTON_LEFT, X: x, Y: y},
		&sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONUP, Button: sdl.BUTTON_LEFT, X: x, Y: y},
	}
}

func escapeOverlayTestFrame(c *uikit.Ctx, draw func(), events ...sdl.Event) {
	c.Frame.Begin(0)
	for _, ev := range events {
		c.Input.HandleEvent(ev)
	}
	c.Layers.HandleInput()
	c.Frame.BeginDraw()
	draw()
	c.Frame.Finish()
}

func TestEscapeClosesDropdownBeforeDialog(t *testing.T) {
	const (
		windowW  = int32(640)
		windowH  = int32(480)
		controlX = int32(20)
		controlY = int32(20)
		controlW = int32(120)
		controlH = int32(24)
	)
	c := drawnCtx(t, nil)
	dialogID, dropdownID := uikit.ID("escape-dialog"), uikit.ID("escape-dialog-dropdown")
	c.Layers.Open(dialogID, uikit.LayerModal, uikit.CloseOpts{Escape: true})
	control := sdl.Rect{X: controlX, Y: controlY, W: controlW, H: controlH}
	options := []string{"one", "two"}
	draw := func() {
		if _, closed := c.Layers.TakeClosed(dialogID); closed {
			return
		}
		if !c.Layers.Begin(dialogID, sdl.Rect{W: windowW, H: windowH}) {
			return
		}
		defer c.Layers.End()
		c.Dropdowns.Show(dropdownID, control, options, 0)
	}
	escapeOverlayTestFrame(c, draw, escapeOverlayTestClick(controlX+1, controlY+1)...)
	if c.Dropdowns.Open() != dropdownID {
		t.Fatal("the dialog's dropdown did not open")
	}
	escapeOverlayTestFrame(c, draw)
	escapeOverlayTestFrame(c, draw, escapeOverlayTestEvent())
	if c.Dropdowns.Open() != uikit.NoWidget || !c.Layers.IsOpen(dialogID) {
		t.Fatalf("first Escape left dropdown=%v dialog=%v, want only the dropdown closed", c.Dropdowns.Open() != uikit.NoWidget, c.Layers.IsOpen(dialogID))
	}
	escapeOverlayTestFrame(c, draw, escapeOverlayTestEvent())
	if c.Layers.IsOpen(dialogID) {
		t.Fatal("the second Escape did not close the dialog")
	}
}

func TestCapturingKey(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	if a.capturingKey() {
		t.Fatal("fresh app should not be capturing a key")
	}
	a.armKeyCapture(captureShownameKind, "Judge")
	if !a.capturingKey() {
		t.Error("an armed showname capture should report capturingKey")
	}
	a.keyCapture.Cancel()
	a.armKeyCapture(captureMacroKind, "edit")
	if !a.capturingKey() {
		t.Error("an armed macro capture should report capturingKey")
	}
	a.keyCapture.Cancel()
	a.armKeyCapture(captureHotkeyKind, hotkeyToggleToolbox)
	if !a.capturingKey() {
		t.Error("an armed hotkey-sheet capture should report capturingKey")
	}
}

func TestEscapeCancelsHotkeyCaptureAndKeepsSheetOpen(t *testing.T) {
	a, cleanup := stageFrameDrivenApp(t)
	defer cleanup()
	a.openHotkeyCheatSheet()
	a.armKeyCapture(captureHotkeyKind, hotkeyToggleToolbox)
	before := a.actionLabel(hotkeyToggleToolbox)
	driveFrame(a)
	driveEscape(a)
	if a.capturingKey() {
		t.Fatal("Escape did not cancel the hotkey capture")
	}
	if !a.ctx.Layers.IsOpen(hotkeyLayerID) {
		t.Fatal("Escape closed the hotkey sheet instead of only cancelling its capture")
	}
	if after := a.actionLabel(hotkeyToggleToolbox); after != before {
		t.Fatalf("Escape changed the binding from %q to %q", before, after)
	}
}

func TestEscClosedDropdownGivesPointerBack(t *testing.T) {
	const (
		boxX   = int32(10)
		boxY   = int32(10)
		boxW   = int32(120)
		boxH   = int32(24)
		inside = int32(5)
		otherW = int32(40)
		otherH = int32(20)
	)
	c := drawnCtx(t, nil)
	box := sdl.Rect{X: boxX, Y: boxY, W: boxW, H: boxH}
	other := sdl.Rect{X: box.X + inside, Y: box.Y + box.H + inside, W: otherW, H: otherH}
	options := []string{"one", "two"}
	id := uikit.ID("pick")
	draw := func() { c.Dropdowns.Show(id, box, options, 0) }
	escapeOverlayTestFrame(c, draw, escapeOverlayTestClick(box.X+inside, box.Y+inside)...)
	escapeOverlayTestFrame(c, draw)
	if c.Dropdowns.Open() != id {
		t.Fatal("a clicked dropdown did not open")
	}
	escapeOverlayTestFrame(c, draw, escapeOverlayTestEvent())
	if c.Dropdowns.Open() != uikit.NoWidget {
		t.Fatal("Escape did not close the dropdown")
	}
	escapeOverlayTestFrame(c, func() {})
	escapeOverlayTestFrame(c, func() {
		if !c.Input.Hovering(other) {
			t.Error("the widget stayed blocked after the dropdown's layer was retired")
		}
	}, &sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: other.X + inside, Y: other.Y + inside})
}
