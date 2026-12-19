package ui

// "The text just disappears after Enter" recovery: every text field carries a bounded undo/redo history, and
// out-of-band rewrites (the own-echo IC clear, a chat command, the OOC send, a palette template, a colour splice)
// land in it, so Ctrl+Z restores the eaten line and Ctrl+Y re-applies the change.

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// driveChord runs one real frame carrying key pressed with the modifiers in mod.
func driveChord(a *App, key sdl.Keycode, mod uint16) {
	a.ctx.Frame.Begin(frameHarnessDt)
	keyDown(a.ctx, key, mod)
	a.Frame(frameHarnessDt, frameHarnessW, frameHarnessH)
}

// selectIC selects runes [lo, hi) of the focused IC input with the keyboard, one key per frame.
func selectIC(a *App, lo, hi int) {
	driveChord(a, sdl.K_HOME, 0)
	for range lo {
		driveChord(a, sdl.K_RIGHT, 0)
	}
	for range hi - lo {
		driveChord(a, sdl.K_RIGHT, sdl.KMOD_SHIFT)
	}
}

// focusedICApp is a courtroom driven by real frames with the IC input focused and holding text.
func focusedICApp(t *testing.T, text string) *App {
	t.Helper()
	a, cleanup := stageFrameDrivenApp(t)
	t.Cleanup(cleanup)
	a.draftRef().IC = text
	a.ctx.Focus.Set(icFieldID)
	driveFrame(a) // the field draws once with the text: first sight seeds its history
	return a
}

// TestEchoClearRecoverableViaHistory: the server echo clears the box (keep-until-echo), the next frame records it,
// Ctrl+Z brings the sent line back, and Ctrl+Y or Ctrl+Shift+Z re-clears.
func TestEchoClearRecoverableViaHistory(t *testing.T) {
	const line = "the eaten line"
	a := focusedICApp(t, line)
	a.draftRef().ICPendingSent = line
	a.noteOwnICEcho()
	if a.draftRef().IC != "" {
		t.Fatalf("echo must clear the input, got %q", a.draftRef().IC)
	}
	driveFrame(a) // the field records the out-of-band clear

	driveChord(a, sdl.K_z, sdl.KMOD_CTRL)
	if a.draftRef().IC != line {
		t.Fatalf("Ctrl+Z must restore the eaten line, got %q", a.draftRef().IC)
	}
	driveChord(a, sdl.K_y, sdl.KMOD_CTRL)
	if a.draftRef().IC != "" {
		t.Fatalf("Ctrl+Y must re-apply the clear, got %q", a.draftRef().IC)
	}
	driveChord(a, sdl.K_z, sdl.KMOD_CTRL)
	driveChord(a, sdl.K_z, sdl.KMOD_CTRL|sdl.KMOD_SHIFT)
	if a.draftRef().IC != "" {
		t.Fatalf("Ctrl+Shift+Z must redo as Ctrl+Y does, got %q", a.draftRef().IC)
	}

	// With nothing focused the chord is a hotkey, not an undo.
	driveChord(a, sdl.K_z, sdl.KMOD_CTRL)
	a.ctx.Focus.Set(uikit.NoWidget)
	driveChord(a, sdl.K_y, sdl.KMOD_CTRL)
	if a.draftRef().IC != line {
		t.Errorf("an unfocused Ctrl+Y reached the IC history, got %q", a.draftRef().IC)
	}
}

// TestAO2ColorSpliceAndUndo pins select-and-colour in the IC colour dropdown, as AO2's on_text_color_changed
// (courtroom.cpp:6364-6390): captureICColorSel freezes the field's selection while it is still focused, a palette pick
// wraps exactly those runes in that colour's AO2 delimiters even after the open-click unfocused the field, the splice
// is Ctrl+Z-able, and a pick with no selection sets the whole-message colour.
func TestAO2ColorSpliceAndUndo(t *testing.T) {
	const worldLo, worldHi = 6, 11
	a := focusedICApp(t, "hello world")
	selectIC(a, worldLo, worldHi)
	a.captureICColorSel()
	if sel := a.activeScreen().icColorSel; !sel.active || sel.lo != worldLo || sel.hi != worldHi {
		t.Fatalf("capture = %+v, want {lo:6 hi:11 active:true}", sel)
	}
	a.ctx.Focus.Set(uikit.NoWidget) // the dropdown's open-click unfocuses the field; the frozen snapshot still drives the wrap
	a.applyICColorPick(1)
	if a.draftRef().IC != "hello `world`" {
		t.Fatalf("splice = %q, want \"hello `world`\" (selection wrapped)", a.draftRef().IC)
	}
	if a.draftRef().ICColor != 0 {
		t.Fatalf("wrap must leave the whole-message colour at default, icColor=%d", a.draftRef().ICColor)
	}
	a.ctx.Focus.Set(icFieldID)
	driveFrame(a) // the field records the splice
	driveChord(a, sdl.K_z, sdl.KMOD_CTRL)
	if a.draftRef().IC != "hello world" {
		t.Fatalf("Ctrl+Z must restore the pre-splice line, got %q", a.draftRef().IC)
	}

	// No selection: the pick sets the whole-message colour and leaves the text alone.
	const red = 2
	a.draftRef().IC = "plain"
	driveFrame(a)
	a.captureICColorSel()
	if a.activeScreen().icColorSel.active {
		t.Fatalf("no selection must clear the frozen snapshot, got %+v", a.activeScreen().icColorSel)
	}
	a.applyICColorPick(red)
	if a.draftRef().IC != "plain" || a.draftRef().ICColor != red {
		t.Fatalf("no-selection pick: text %q colour %d, want \"plain\" and %d", a.draftRef().IC, a.draftRef().ICColor, red)
	}

	// Palette 0 (no AO2 markup) with a selection: AO2 warns and does nothing (courtroom.cpp:6370-6375).
	const keepHi = 4
	a.draftRef().IC = "keep me"
	driveFrame(a)
	selectIC(a, 0, keepHi)
	a.captureICColorSel()
	a.applyICColorPick(0)
	if a.draftRef().IC != "keep me" || a.draftRef().ICColor != red {
		t.Fatalf("palette-0 wrap: text %q colour %d, want both untouched", a.draftRef().IC, a.draftRef().ICColor)
	}

	// A snapshot armed on the way to clicking some OTHER widget must not survive to wrap on a later pick: unfocused
	// while the colour dropdown is not the open one, the next capture clears it.
	const staleHi = 5
	a.draftRef().IC = "stale text"
	driveFrame(a)
	selectIC(a, 0, staleHi)
	a.captureICColorSel()
	a.ctx.Focus.Set(uikit.NoWidget)
	a.captureICColorSel()
	if a.activeScreen().icColorSel.active {
		t.Fatalf("stale snapshot must clear when unfocused without the colour dropdown open, got %+v", a.activeScreen().icColorSel)
	}
	a.applyICColorPick(1)
	if a.draftRef().IC != "stale text" {
		t.Fatalf("stale-snapshot pick must not splice, got %q", a.draftRef().IC)
	}

	// Unfocused because the colour dropdown is the open one: the frozen snapshot stays.
	a.ctx.Focus.Set(icFieldID)
	driveFrame(a)
	selectIC(a, 0, staleHi)
	a.captureICColorSel()
	openDropdownList(a.ctx, icColorDDID, sdl.Rect{X: frameHarnessW / 2, Y: frameHarnessH / 2, W: 100, H: 30}, []string{"white", "green"})
	a.ctx.Focus.Set(uikit.NoWidget)
	a.captureICColorSel()
	if !a.activeScreen().icColorSel.active {
		t.Fatalf("the frozen snapshot must survive while the colour dropdown is open (open id %v, want %v)", a.ctx.Dropdowns.Open(), icColorDDID)
	}
	a.ctx.Dropdowns.Close()
}

// TestFieldUndoHistoryIsPerTab: a field's undo history belongs to its tab, so switching away and back keeps the tab's
// own stack, and one tab's draft cannot undo into another tab's.
func TestFieldUndoHistoryIsPerTab(t *testing.T) {
	a := focusedICApp(t, "tab A draft")
	other := *a.activeState() // a second session in the same courtroom
	other.serverName, other.serverKey = "B", "ws://b"
	second := &courtTab{state: &other, inCourt: true}
	a.tabs = []*courtTab{{state: a.activeState(), inCourt: true}, second}
	a.activeTab = 0
	edit := func(text string) {
		a.ctx.Focus.Set(icFieldID)
		a.draftRef().IC = text
		driveFrame(a)
	}

	a.activateTab(1)
	edit("tab B line")
	edit("tab B line!") // records the previous value as undoable
	if !a.ctx.Fields.DrewLastFrame(icFieldID) {
		t.Fatal("fixture: the second tab's courtroom drew no IC input")
	}
	a.activateTab(0)
	edit("tab A draft")
	driveChord(a, sdl.K_z, sdl.KMOD_CTRL)
	if a.draftRef().IC != "tab A draft" {
		t.Fatalf("tab A undid into %q — it saw another tab's history", a.draftRef().IC)
	}
	a.activateTab(1)
	edit("tab B line!")
	driveChord(a, sdl.K_z, sdl.KMOD_CTRL)
	if a.draftRef().IC != "tab B line" {
		t.Errorf("tab B's undo history was wiped by a tab switch: Ctrl+Z gave %q", a.draftRef().IC)
	}
}
