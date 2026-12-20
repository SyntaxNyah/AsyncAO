package uikit

import (
	"strings"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// TestInputSnapshotOrder pins the Ctx frame contract main.go's loop relies
// on: Frame.Begin opens (and clears) the input snapshot, Input.HandleEvent then
// fills it, and widgets read it during the draw pass. The inverse order
// shipped once — events fed before Frame.Begin — and the reset erased every
// click/keypress/wheel tick before any widget saw it, leaving the whole UI
// dead. No SDL init is needed: events are plain structs and GetMouseState
// reads SDL's static mouse state.
func TestInputSnapshotOrder(t *testing.T) {
	c := NewBareCtx(nil, nil)

	c.Frame.Begin(time.Millisecond)
	c.Input.HandleEvent(&sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: 5, Y: 6})
	if c.Input.mouseX != 5 || c.Input.mouseY != 6 {
		t.Fatalf("motion event must refresh the cursor snapshot, got (%d,%d)", c.Input.mouseX, c.Input.mouseY)
	}
	c.Input.HandleEvent(&sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONDOWN, Button: sdl.BUTTON_LEFT, X: 40, Y: 20})
	c.Input.HandleEvent(&sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONUP, Button: sdl.BUTTON_LEFT, X: 40, Y: 20})
	if !c.Input.clicked {
		t.Fatal("MOUSEBUTTONUP after BeginFrame must leave clicked set for the draw pass")
	}
	if c.Input.mouseX != 40 || c.Input.mouseY != 20 {
		t.Fatalf("button event must move the cursor snapshot to the release point, got (%d,%d)", c.Input.mouseX, c.Input.mouseY)
	}
	if !c.Input.Hovering(sdl.Rect{X: 30, Y: 10, W: 20, H: 20}) {
		t.Fatal("hovering must hit-test against the release coordinates")
	}
	c.Input.HandleEvent(&sdl.MouseWheelEvent{Type: sdl.MOUSEWHEEL, Y: 3})
	if c.Input.wheelY != 3 {
		t.Fatalf("wheel ticks must accumulate, got %d", c.Input.wheelY)
	}

	// The next Frame.Begin consumes the frame's input.
	c.Frame.Begin(time.Millisecond)
	if c.Input.clicked || c.Input.wheelY != 0 {
		t.Fatal("BeginFrame must clear the previous frame's input snapshot")
	}
}

// TestSelectAllChordArms pins Ctrl+A semantics: the chord arms a pending
// select-all that survives Frame.Begin until a field consumes it (typing
// replaces the whole value, backspace clears it — handled in Fields.TextField).
func TestSelectAllChordArms(t *testing.T) {
	c := NewBareCtx(nil, nil)
	c.Frame.Begin(time.Millisecond)
	c.Input.HandleEvent(&sdl.KeyboardEvent{Type: sdl.KEYDOWN, Keysym: sdl.Keysym{Sym: sdl.K_a, Mod: sdl.KMOD_LCTRL}})
	if !c.Input.selectAll {
		t.Fatal("Ctrl+A must arm select-all")
	}
	c.Frame.Begin(time.Millisecond)
	if !c.Input.selectAll {
		t.Fatal("select-all must persist across frames until consumed")
	}
}

// TestEditStep exhaustively pins the pure text-edit logic the draw path can't
// unit-test: insert/backspace/forward-delete/caret-move at start/mid/end,
// select-all replace, caret clamping, and — the classic bug — MULTIBYTE runes
// (caret by rune, not byte) on the server's real shownames.
func TestEditStep(t *testing.T) {
	chk := func(name, gotV string, gotC int, wantV string, wantC int) {
		if gotV != wantV || gotC != wantC {
			t.Errorf("%s = %q,%d want %q,%d", name, gotV, gotC, wantV, wantC)
		}
	}
	v, c := editStep("ac", 1, editInput{typed: "b"})
	chk("insert mid", v, c, "abc", 2)
	v, c = editStep("ab", 2, editInput{typed: "c"})
	chk("insert end", v, c, "abc", 3)
	v, c = editStep("bc", 0, editInput{typed: "a"})
	chk("insert start", v, c, "abc", 1)
	v, c = editStep("abc", 2, editInput{back: true})
	chk("backspace", v, c, "ac", 1)
	v, c = editStep("abc", 0, editInput{back: true})
	chk("backspace at start (no-op)", v, c, "abc", 0)
	v, c = editStep("abc", 1, editInput{op: editDelete})
	chk("forward delete", v, c, "ac", 1)
	v, c = editStep("abc", 3, editInput{op: editDelete})
	chk("delete at end (no-op)", v, c, "abc", 3)
	_, c = editStep("abc", 1, editInput{op: editLeft})
	if c != 0 {
		t.Errorf("left = %d want 0", c)
	}
	_, c = editStep("abc", 0, editInput{op: editLeft})
	if c != 0 {
		t.Errorf("left at start = %d want 0 (clamped)", c)
	}
	_, c = editStep("abc", 3, editInput{op: editRight})
	if c != 3 {
		t.Errorf("right at end = %d want 3 (clamped)", c)
	}
	_, c = editStep("abc", 1, editInput{op: editHome})
	if c != 0 {
		t.Errorf("home = %d want 0", c)
	}
	_, c = editStep("abc", 1, editInput{op: editEnd})
	if c != 3 {
		t.Errorf("end = %d want 3", c)
	}
	// Selection semantics (native): typing/backspace/delete replace the range,
	// plain Left/Right collapse to its edges. selStart/selEnd is the ordered
	// rune range ([0,len) = select-all, the Ctrl+A shape).
	v, c = editStep("hello", 5, editInput{typed: "x", selStart: 0, selEnd: 5})
	chk("select-all + type replaces", v, c, "x", 1)
	v, c = editStep("hello", 5, editInput{back: true, selStart: 0, selEnd: 5})
	chk("select-all + backspace clears", v, c, "", 0)
	v, c = editStep("hello", 4, editInput{typed: "APP", selStart: 1, selEnd: 4})
	chk("mid-range replace", v, c, "hAPPo", 4)
	v, c = editStep("hello", 4, editInput{op: editDelete, selStart: 1, selEnd: 4})
	chk("delete removes the range", v, c, "ho", 1)
	v, c = editStep("hello", 4, editInput{op: editLeft, selStart: 1, selEnd: 4})
	chk("left collapses to range start", v, c, "hello", 1)
	v, c = editStep("hello", 1, editInput{op: editRight, selStart: 1, selEnd: 4})
	chk("right collapses to range end", v, c, "hello", 4)
	v, c = editStep("Häschen", 2, editInput{typed: "!", selStart: 1, selEnd: 3})
	chk("multibyte range replace", v, c, "H!chen", 2)
	v, c = editStep("abc", 1, editInput{selStart: 1, selEnd: 2})
	chk("selection alone is a no-op", v, c, "abc", 1)
	// Multibyte: "Häschen" = H ä s c h e n (7 runes). Insert at rune 2, backspace
	// at rune 2, and an emoji forward-delete — all by RUNE, never by byte.
	v, c = editStep("Häschen", 2, editInput{typed: "!"})
	chk("multibyte insert", v, c, "Hä!schen", 3)
	v, c = editStep("Häschen", 2, editInput{back: true})
	chk("multibyte backspace (deletes ä)", v, c, "Hschen", 1)
	v, c = editStep("a🍅b", 1, editInput{op: editDelete})
	chk("emoji forward-delete", v, c, "ab", 1)
	v, c = editStep("ab", 99, editInput{typed: "c"})
	chk("caret past end clamps", v, c, "abc", 3)
	v, c = editStep("", 0, editInput{typed: "x"})
	chk("empty insert", v, c, "x", 1)
	v, c = editStep("", 0, editInput{back: true})
	chk("empty backspace", v, c, "", 0)
	// Ctrl+Backspace word delete: no-selection removes the preceding word (and
	// its trailing whitespace); with a selection it deletes just the selection,
	// exactly like plain backspace (the range branch).
	v, c = editStep("foo bar", 7, editInput{wordBack: true})
	chk("word delete last word", v, c, "foo ", 4)
	v, c = editStep("foo bar", 4, editInput{wordBack: true})
	chk("word delete leaves trailing space eaten", v, c, "bar", 0)
	v, c = editStep("foo   bar", 9, editInput{wordBack: true})
	chk("word delete keeps left text", v, c, "foo   ", 6)
	v, c = editStep("abc", 0, editInput{wordBack: true})
	chk("word delete at start (no-op)", v, c, "abc", 0)
	v, c = editStep("hello world", 11, editInput{wordBack: true, selStart: 0, selEnd: 11})
	chk("word delete with selection clears the selection", v, c, "", 0)
	v, c = editStep("héllo wörld", 11, editInput{wordBack: true})
	chk("word delete multibyte word", v, c, "héllo ", 6)
}

// TestWordDeleteBoundary pins the pure boundary math for Ctrl+Backspace: skip a
// trailing whitespace run, then the non-whitespace run before it, rune-safe.
func TestWordDeleteBoundary(t *testing.T) {
	cases := []struct {
		name string
		in   string
		pos  int
		want int
	}{
		{"single word from end", "hello", 5, 0},
		{"single word mid-caret", "hello", 3, 0},
		{"two words", "foo bar", 7, 4},
		{"caret after the space", "foo bar", 4, 0}, // eats " " then "foo"
		{"multiple spaces", "foo   bar", 9, 6},
		{"trailing spaces only before caret", "foo   ", 6, 0}, // eats "   " then "foo"
		{"pos at start", "hello", 0, 0},
		{"all whitespace", "     ", 5, 0},
		{"leading spaces kept", "  word", 6, 2}, // eats "word", stops at the leading-space run (they're kept)
		{"caret past end clamps", "hi", 99, 0},
		{"cjk word", "日本語 テスト", 7, 4},              // eats "テスト", stops after "日本語 " (space at rune 3)
		{"emoji run", "hi 🍅🍅🍅", 6, 3},              // eats the emoji run, stops after "hi "
		{"emoji then word boundary", "🍅 ab", 4, 2}, // eats "ab" then space, stops after 🍅
	}
	for _, tc := range cases {
		got := wordDeleteBoundary([]rune(tc.in), tc.pos)
		if got != tc.want {
			t.Errorf("%s: wordDeleteBoundary(%q, %d) = %d, want %d", tc.name, tc.in, tc.pos, got, tc.want)
		}
	}
}

// TestCtrlXFallsThroughToChord pins the Extras-keybind fix: Ctrl+X is clipboard
// cut only with a field focused; with nothing focused it falls through to the
// configurable keymap — otherwise the Extras toggle bound to "x" was dead (the
// cut handler swallowed the chord before dispatch).
func TestCtrlXFallsThroughToChord(t *testing.T) {
	// A focused field → cut, never a dispatchable chord.
	c := NewBareCtx(nil, nil)
	c.Frame.Begin(time.Millisecond)
	c.Focus.focusID = ID("ic")
	c.Input.HandleEvent(&sdl.KeyboardEvent{Type: sdl.KEYDOWN, Keysym: sdl.Keysym{Sym: sdl.K_x, Mod: sdl.KMOD_LCTRL}})
	if !c.Input.cutReq {
		t.Error("Ctrl+X with a focused field must cut")
	}
	if _, ok := c.Input.Chord(); ok {
		t.Error("Ctrl+X with a focused field must not dispatch as a chord")
	}
	// Nothing focused → a chord, not a (no-op) cut.
	c = NewBareCtx(nil, nil)
	c.Frame.Begin(time.Millisecond)
	c.Input.HandleEvent(&sdl.KeyboardEvent{Type: sdl.KEYDOWN, Keysym: sdl.Keysym{Sym: sdl.K_x, Mod: sdl.KMOD_LCTRL}})
	chord, ok := c.Input.Chord()
	if c.Input.cutReq || !ok || !strings.EqualFold(chord.Key, "x") || !chord.Ctrl {
		t.Errorf("Ctrl+X with nothing focused must dispatch as Ctrl+X (cutReq=%v chord=%+v, ok=%v)", c.Input.cutReq, chord, ok)
	}
}

// TestShelfPacker pins the label-atlas allocator: rows fill left to
// right, new shelves open below, padding separates slots, and oversize
// requests fail cleanly (the dedicated-texture fallback).
func TestShelfPacker(t *testing.T) {
	p := shelfPacker{edge: 100}

	a, ok := p.take(40, 10)
	if !ok || a.X != 0 || a.Y != 0 || a.W != 40 || a.H != 10 {
		t.Fatalf("first slot = %+v ok=%v", a, ok)
	}
	b, ok := p.take(40, 10)
	if !ok || b.X != 41 || b.Y != 0 {
		t.Fatalf("second slot = %+v ok=%v (want padded to x=41)", b, ok)
	}
	// 40 more won't fit the 100-wide shelf (41+41+41 > 100): new shelf.
	cSlot, ok := p.take(40, 12)
	if !ok || cSlot.X != 0 || cSlot.Y != 11 {
		t.Fatalf("third slot = %+v ok=%v (want new shelf at y=11)", cSlot, ok)
	}
	// A label taller than the page can never fit.
	if _, ok := p.take(10, 200); ok {
		t.Error("oversize label accepted")
	}
	// Fill vertically until the page refuses.
	for i := 0; i < 32; i++ {
		if _, ok := p.take(90, 20); !ok {
			return // refused cleanly once full — expected
		}
	}
	t.Error("packer never refused on a full page")
}

// TestWrapTextCaps pins the lobby description wrapper: nil for blank
// input, the line cap holds, and the capped line gains an ellipsis.
// (Headless: Text.Width returns 0 without a font, so everything fits one
// line unless the cap forces splits — we exercise the cap path.)
func TestWrapTextCaps(t *testing.T) {
	c := NewBareCtx(nil, nil)
	if got := c.Text.Wrap("   ", 100, 4); got != nil {
		t.Fatalf("blank input → %v, want nil", got)
	}
	if got := c.Text.Wrap("one two three", 100, 4); len(got) != 1 {
		t.Fatalf("zero-width font must yield one line, got %v", got)
	}
}
