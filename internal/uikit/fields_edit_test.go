package uikit

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

var editTestArea = sdl.Rect{X: 10, Y: 10, W: 200, H: 80}

// editFrame draws one text area frame with the chat input wired as the app does: Ctrl+Z / Ctrl+Y arrive as undoReq /
// redoReq before the field is drawn.
func editFrame(c *Ctx, id WidgetID, value, typed string, undo, redo bool) string {
	widgetFrame(c, outsideX, widgetMidY, false)
	c.Focus.focusID = id
	c.Input.typed = typed
	c.Input.undoReq, c.Input.redoReq = undo, redo
	return c.Fields.TextArea(id, editTestArea, value, "")
}

func TestTextAreaUndoAndRedo(t *testing.T) {
	c := newFontCtx(t)
	id := ID("area")
	value := editFrame(c, id, "", "", false, false)
	value = editFrame(c, id, value, "first line", false, false)
	value = editFrame(c, id, value, "\nsecond line", false, false)
	if value != "first line\nsecond line" {
		t.Fatalf("typing gave %q", value)
	}
	value = editFrame(c, id, value, "", true, false)
	if value != "first line" {
		t.Errorf("undo gave %q, want the text before the last edit", value)
	}
	value = editFrame(c, id, value, "", false, true)
	if value != "first line\nsecond line" {
		t.Errorf("redo gave %q, want the undone text back", value)
	}
	value = editFrame(c, id, value, "", true, false)
	value = editFrame(c, id, value, "", true, false)
	if value != "" {
		t.Errorf("undoing every edit gave %q, want empty", value)
	}
}

func TestCopyTextReachesTheClipboard(t *testing.T) {
	c := newFontCtx(t)
	c.Fields.CopyText("selected line")
	got, err := sdl.GetClipboardText()
	if err != nil || got != "selected line" {
		t.Errorf("clipboard = %q, %v; want the copied text", got, err)
	}
}

func TestTextAreaCopiesItsSelectionThroughTheSharedPath(t *testing.T) {
	c := newFontCtx(t)
	id := ID("area")
	value := editFrame(c, id, "", "", false, false)
	value = editFrame(c, id, value, "alpha beta", false, false)
	c.Fields.selAnchor, c.Fields.caret = 0, len("alpha")
	widgetFrame(c, outsideX, widgetMidY, false)
	c.Focus.focusID = id
	c.Input.copyReq = true
	c.Fields.TextArea(id, editTestArea, value, "")
	if got, _ := sdl.GetClipboardText(); got != "alpha" {
		t.Errorf("copy put %q on the clipboard, want the selection", got)
	}
}
