package ui

// "The text just disappears after Enter" recovery, new engine: every text
// field carries a bounded undo/redo history (fieldhistory.go). Out-of-band
// rewrites — the own-echo IC clear, a chat command, the OOC send, a palette
// template — land in it through the value-changed detector (fieldTrack), so
// Ctrl+Z restores the eaten line and Ctrl+Y re-applies the clear. These pins
// drive the same pure entry points textField uses.

import (
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// TestEchoClearRecoverableViaHistory pins the mainline: the server echo
// clears the box (keep-until-echo), the next fieldTrack records it, and an
// undo step brings the sent line back — a redo re-clears.
func TestEchoClearRecoverableViaHistory(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	c := a.ctx

	a.draftRef().IC, a.draftRef().ICPendingSent = "the eaten line", "the eaten line"
	c.fieldTrack("ic", a.draftRef().IC) // the field drew once with the line (first sight seeds)

	a.noteOwnICEcho()
	if a.draftRef().IC != "" {
		t.Fatalf("echo must clear the input, got %q", a.draftRef().IC)
	}
	h := c.fieldTrack("ic", a.draftRef().IC) // next draw: records the out-of-band clear
	if n := len(h.undo); n != 1 {
		t.Fatalf("the clear must land one undo step, got %d", n)
	}

	snap, ok := h.step(a.draftRef().IC, 0, false) // Ctrl+Z
	if !ok || snap.value != "the eaten line" {
		t.Fatalf("undo must restore the eaten line, got %q ok=%v", snap.value, ok)
	}
	a.draftRef().IC = snap.value

	snap, ok = h.step(a.draftRef().IC, 0, true) // Ctrl+Y
	if !ok || snap.value != "" {
		t.Fatalf("redo must re-apply the clear, got %q ok=%v", snap.value, ok)
	}
}

// TestAO2ColorSpliceAndUndo pins §3.8 select-and-colour, now folded into the IC
// colour dropdown to match AO2's on_text_color_changed (courtroom.cpp:6364-6390):
// captureICColorSel freezes the field's selection while it's still focused, and a
// palette pick from the dropdown wraps exactly those runes in that colour's AO2
// delimiters — surviving the open-click that unfocuses the field. The splice is
// Ctrl+Z-able via the out-of-band history, and a no-selection pick sets the
// whole-message colour like before.
func TestAO2ColorSpliceAndUndo(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	c := a.ctx

	a.draftRef().IC = "hello world"
	c.fieldTrack("ic", a.draftRef().IC) // first sight seeds the detector

	// Focus the IC field and select "world" ([6,11)).
	c.focusID = icFieldID
	c.caretField = icFieldID
	c.selAnchor, c.caret = 6, 11

	// The colour strip captures the live selection BEFORE the dropdown draws.
	a.captureICColorSel()
	if !a.activeScreen().icColorSel.active || a.activeScreen().icColorSel.lo != 6 || a.activeScreen().icColorSel.hi != 11 {
		t.Fatalf("capture = %+v, want {lo:6 hi:11 active:true}", a.activeScreen().icColorSel)
	}
	// The dropdown's open-click unfocuses the field a frame later — the live
	// selection is gone, but the frozen snapshot must still drive the wrap.
	c.focusID = ""

	// Green (palette index 1 in the dropdown) → wraps the selection in the AO2
	// backtick pair. Routed through applyICColorPick (the dropdown-pick path).
	a.applyICColorPick(1)
	if a.draftRef().IC != "hello `world`" {
		t.Fatalf("splice = %q, want \"hello `world`\" (selection wrapped)", a.draftRef().IC)
	}
	// A wrap must NOT change the whole-message colour (AO2 leaves text_color).
	if a.draftRef().ICColor != 0 {
		t.Fatalf("wrap must leave the whole-message colour at default, icColor=%d", a.draftRef().ICColor)
	}

	// The next fieldTrack sees the out-of-band change and records the prior value,
	// so Ctrl+Z restores the un-wrapped line.
	h := c.fieldTrack("ic", a.draftRef().IC)
	if n := len(h.undo); n != 1 {
		t.Fatalf("the splice must land one undo step, got %d", n)
	}
	snap, ok := h.step(a.draftRef().IC, 0, false) // Ctrl+Z
	if !ok || snap.value != "hello world" {
		t.Fatalf("undo must restore the pre-splice line, got %q ok=%v", snap.value, ok)
	}

	// No selection → the pick falls back to the whole-message colour (unchanged
	// dropdown behaviour), leaving the text itself untouched.
	c.focusID = icFieldID
	c.caretField = icFieldID
	c.selAnchor = -1
	a.draftRef().IC = "plain"
	a.captureICColorSel() // focused but no selection → the snapshot clears
	if a.activeScreen().icColorSel.active {
		t.Fatalf("no selection must clear the frozen snapshot, got %+v", a.activeScreen().icColorSel)
	}
	a.applyICColorPick(2) // red
	if a.draftRef().IC != "plain" {
		t.Fatalf("no-selection pick must not alter the text, got %q", a.draftRef().IC)
	}
	if a.draftRef().ICColor != 2 {
		t.Fatalf("no-selection pick must set the whole-message colour, icColor=%d want 2", a.draftRef().ICColor)
	}

	// Palette 0 (Default/white — no AO2 markup) WITH a selection: AO2 warns and
	// does nothing (courtroom.cpp:6370-6375); the text and colour stay untouched.
	a.draftRef().IC = "keep me"
	c.selAnchor, c.caret = 0, 4
	a.captureICColorSel()
	a.applyICColorPick(0)
	if a.draftRef().IC != "keep me" {
		t.Fatalf("palette-0 wrap must be a no-op on the text, got %q", a.draftRef().IC)
	}
	if a.draftRef().ICColor != 2 {
		t.Fatalf("palette-0 pick with a selection must not touch the whole-message colour, icColor=%d", a.draftRef().ICColor)
	}

	// Review-caught hazard: a snapshot armed on the way to clicking some OTHER
	// widget must NOT survive to wrap on a much-later dropdown pick. Unfocused
	// while the colour dropdown is NOT the open widget = stale → the very next
	// capture clears it, and the pick falls back to whole-message behaviour.
	a.draftRef().IC = "stale text"
	c.focusID = icFieldID
	c.caretField = icFieldID
	c.selAnchor, c.caret = 0, 5
	a.captureICColorSel() // armed on the other widget's click frame (field still focused)
	c.focusID = ""        // that click unfocused the field...
	c.ddOpen = ""         // ...and the colour dropdown is not open
	a.captureICColorSel() // the next frame's capture must invalidate
	if a.activeScreen().icColorSel.active {
		t.Fatalf("stale snapshot must clear when unfocused without the colour dropdown open, got %+v", a.activeScreen().icColorSel)
	}
	a.applyICColorPick(1)
	if a.draftRef().IC != "stale text" {
		t.Fatalf("stale-snapshot pick must not splice, got %q", a.draftRef().IC)
	}

	// And the intended survival window: unfocused BECAUSE the colour dropdown is
	// the open one (its open-click stole the focus) → the frozen snapshot stays.
	c.focusID = icFieldID
	c.selAnchor, c.caret = 0, 5
	a.captureICColorSel()
	c.focusID = ""
	c.ddOpen = icColorDDID
	a.captureICColorSel() // the pick-frame capture runs with the dropdown open → keep
	if !a.activeScreen().icColorSel.active {
		t.Fatal("the frozen snapshot must survive while the colour dropdown is open")
	}
	c.ddOpen = ""
}

// TestFieldHistoryCoalesceAndCap pins the burst rule (±1-rune edits inside
// the window collapse into one step; bigger jumps never do) and the bounded
// depth (hard rule 4).
func TestFieldHistoryCoalesceAndCap(t *testing.T) {
	h := &fieldHistory{}
	t0 := time.Now()

	// A typing burst: h → he → hel, 1 rune apart, well inside the window.
	h.record("", 0, "h", t0)
	h.record("h", 1, "he", t0.Add(50*time.Millisecond))
	h.record("he", 2, "hel", t0.Add(100*time.Millisecond))
	if n := len(h.undo); n != 1 {
		t.Fatalf("a typing burst must coalesce into one step, got %d", n)
	}

	// A big jump (the echo clear) inside the window still gets its own step —
	// a burst must never swallow a recoverable line.
	h.record("hel", 3, "", t0.Add(150*time.Millisecond))
	if n := len(h.undo); n != 2 {
		t.Fatalf("a multi-rune change must always push, got %d steps", n)
	}

	// Depth cap: hammer big alternating changes; the stack stays bounded.
	v := ""
	for i := 0; i < fieldUndoDepth*2; i++ {
		next := v + "xx" // ±2 runes → never coalesces
		h.record(v, 0, next, t0.Add(time.Duration(200+i)*time.Millisecond))
		v = next
	}
	if n := len(h.undo); n != fieldUndoDepth {
		t.Fatalf("undo depth = %d, want capped at %d", n, fieldUndoDepth)
	}

	// An edit after an undo forks history: redo dies.
	if _, ok := h.step(v, 0, false); !ok {
		t.Fatal("undo must pop")
	}
	if len(h.redo) != 1 {
		t.Fatalf("undo must feed redo, got %d", len(h.redo))
	}
	h.record(v, 0, v+"y", t0.Add(5*time.Second))
	if len(h.redo) != 0 {
		t.Fatal("a fresh edit must clear redo (history fork)")
	}
}

// TestFieldHistoriesBoundedAndIsolated pins the field-count LRU cap and the
// fresh-session wipe (multi-tab isolation: another session's draft must never
// resurface through a shared field id).
func TestFieldHistoriesBoundedAndIsolated(t *testing.T) {
	c := &Ctx{}
	for i := 0; i < fieldHistFieldsCap+4; i++ {
		id := string(rune('a' + i))
		c.fieldTrack(id, "seed")
	}
	if n := len(c.fieldHists); n != fieldHistFieldsCap {
		t.Fatalf("field histories = %d, want capped at %d", n, fieldHistFieldsCap)
	}

	c.fieldTrack("ic", "tab A draft")
	c.ClearFieldHistoryScope("") // the fresh session hook, for the scope these fields were tracked under
	if len(c.fieldHists) != 0 {
		t.Fatal("ClearFieldHistoryScope must wipe every history of its scope")
	}
	// A fresh track after the wipe starts clean: the other tab's value is not
	// an "external change" to undo into.
	if h := c.fieldTrack("ic", "tab B draft"); len(h.undo) != 0 {
		t.Fatal("a post-wipe track must not record the previous tab's value")
	}
}

// TestUndoChordRouting pins the pre-screen conversion: with a field focused,
// Ctrl+Z/Ctrl+Y (and Ctrl+Shift+Z) become undoReq/redoReq and the raw chord
// is consumed — so a z/y-bound hotkey can't fire while typing. With no focus
// the chord passes through untouched.
func TestUndoChordRouting(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	c := a.ctx

	route := func() { // the App.Frame conversion, verbatim gate
		if c.focusID != "" && !a.classicEdit && !a.layoutEdit {
			switch c.hotkey {
			case sdl.K_z:
				c.undoReq = !c.shiftHeld
				c.redoReq = c.shiftHeld
				c.hotkey = 0
			case sdl.K_y:
				c.redoReq = true
				c.hotkey = 0
			}
		}
	}

	c.focusID, c.hotkey = "ic", sdl.K_z
	route()
	if !c.undoReq || c.redoReq || c.hotkey != 0 {
		t.Fatalf("Ctrl+Z focused: undoReq=%v redoReq=%v hotkey=%v", c.undoReq, c.redoReq, c.hotkey)
	}

	c.undoReq, c.redoReq = false, false
	c.hotkey, c.shiftHeld = sdl.K_z, true
	route()
	if c.undoReq || !c.redoReq || c.hotkey != 0 {
		t.Fatal("Ctrl+Shift+Z focused must route to redo")
	}

	c.undoReq, c.redoReq, c.shiftHeld = false, false, false
	c.focusID, c.hotkey = "", sdl.K_z
	route()
	if c.undoReq || c.redoReq || c.hotkey != sdl.K_z {
		t.Fatal("no focus: the chord must fall through to the dispatcher")
	}
}

// TestWordBoundsAt pins the double-click word rule: a maximal non-space run;
// a boundary landing just past a word steps back onto it (clicking the right
// half of its last letter); only a click INSIDE a space run selects the run;
// clamped at the ends.
func TestWordBoundsAt(t *testing.T) {
	runes := []rune("fix  the broken english") // note the DOUBLE space after "fix"
	// f0 i1 x2 ␣3 ␣4 t5 h6 e7 ␣8 b9..n14 ␣15 e16..h22
	cases := []struct{ idx, lo, hi int }{
		{0, 0, 3},    // "fix"
		{6, 5, 8},    // "the"
		{3, 0, 3},    // boundary right after "fix" → the word, not the gap
		{4, 3, 5},    // inside the double-space run → the run
		{8, 5, 8},    // single space after "the" → "the"
		{22, 16, 23}, // "english", from its last rune
		{99, 16, 23}, // past the end clamps into the last word
	}
	for _, tc := range cases {
		if lo, hi := WordBoundsAt(runes, tc.idx); lo != tc.lo || hi != tc.hi {
			t.Errorf("wordBoundsAt(%d) = [%d,%d) want [%d,%d)", tc.idx, lo, hi, tc.lo, tc.hi)
		}
	}
	if lo, hi := WordBoundsAt(nil, 0); lo != 0 || hi != 0 {
		t.Errorf("empty text = [%d,%d), want [0,0)", lo, hi)
	}
}

// field undo/redo history belongs to its tab: switching away and back keeps the tab's own undo stack, and one
// tab's draft cannot undo into another tab's.
func TestFieldUndoHistoryIsPerTab(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	c := a.ctx
	first := &courtTab{state: &sessionState{serverName: "A", serverKey: "ws://a", sess: courtroom.NewOfflineSession("Phoenix")}}
	second := &courtTab{state: &sessionState{serverName: "B", serverKey: "ws://b", sess: courtroom.NewOfflineSession("Maya")}}
	a.tabs = []*courtTab{first, second}
	a.activeTab = 0
	a.activateTab(1)
	c.fieldTrack("ic", "tab B line")       // seed
	h := c.fieldTrack("ic", "tab B line!") // records the previous value as undoable
	if len(h.undo) != 1 {
		t.Fatalf("setup: tab B undo stack = %d, want 1", len(h.undo))
	}
	a.activateTab(0)
	hA := c.fieldTrack("ic", "tab A draft")
	if len(hA.undo) != 0 {
		t.Fatalf("tab A saw tab B's undo history: %+v", hA.undo)
	}
	a.activateTab(1)
	h = c.fieldTrack("ic", "tab B line!")
	if len(h.undo) != 1 {
		t.Errorf("tab B's undo history was wiped by a tab switch: %d entries, want 1", len(h.undo))
	}
}
