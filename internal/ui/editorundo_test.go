package ui

// Layout-editor undo/redo arrives as a Ctrl chord, which the kit reports as a hotkey, not a key (#96). editorUndoChord
// owns Z/Y while an editor is armed and falls through otherwise.

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

func TestEditorUndoChordRoutesCtrlZY(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.startClassicEdit()
	a.classicOv = map[string][4]float64{slotViewport: {0.1, 0.1, 0.5, 0.5}}
	a.pushClassicUndo()                                        // snapshot BEFORE the "drag"
	a.classicOv[slotViewport] = [4]float64{0.2, 0.2, 0.5, 0.5} // the drag

	keyDown(a.ctx, sdl.K_z, sdl.KMOD_CTRL)
	if !a.editorUndoChord() {
		t.Fatal("Ctrl+Z while editing must be consumed by the editor")
	}
	if a.ctx.Input.Hotkey() != 0 {
		t.Error("consumed chord must zero c.Hotkey()")
	}
	if got := a.classicOv[slotViewport]; got != ([4]float64{0.1, 0.1, 0.5, 0.5}) {
		t.Errorf("undo restored %v, want the pre-drag snapshot", got)
	}

	keyDown(a.ctx, sdl.K_y, sdl.KMOD_CTRL)
	if !a.editorUndoChord() {
		t.Fatal("Ctrl+Y while editing must be consumed by the editor")
	}
	if got := a.classicOv[slotViewport]; got != ([4]float64{0.2, 0.2, 0.5, 0.5}) {
		t.Errorf("redo restored %v, want the dragged state back", got)
	}
}

func TestEditorUndoChordScope(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)

	// No editor armed: the chord falls through to normal hotkey dispatch.
	keyDown(a.ctx, sdl.K_z, sdl.KMOD_CTRL)
	if a.editorUndoChord() {
		t.Fatal("no editor armed — Ctrl+Z must fall through")
	}
	if a.ctx.Input.Hotkey() != sdl.K_z {
		t.Fatal("fall-through must leave the chord for the dispatcher")
	}

	// Armed with EMPTY history: still consumed, so the Ctrl+Y default bind
	// (Reshow hidden sprites) can never fire mid-edit.
	a.startClassicEdit()
	keyDown(a.ctx, sdl.K_y, sdl.KMOD_CTRL)
	if !a.editorUndoChord() || a.ctx.Input.Hotkey() != 0 {
		t.Fatal("an armed editor owns Ctrl+Y even with empty history")
	}

	// Other chords pass untouched while editing.
	keyDown(a.ctx, sdl.K_s, sdl.KMOD_CTRL)
	if a.editorUndoChord() {
		t.Fatal("only Z/Y belong to the editor; other chords must dispatch")
	}
}
