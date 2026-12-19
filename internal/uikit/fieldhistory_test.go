package uikit

import (
	"testing"
	"time"
)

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
	c := NewBareCtx(nil, nil)
	for i := 0; i < fieldHistFieldsCap+4; i++ {
		id := ID(string(rune('a' + i)))
		c.Fields.fieldTrack(id, "seed")
	}
	if n := len(c.Fields.fieldHists); n != fieldHistFieldsCap {
		t.Fatalf("field histories = %d, want capped at %d", n, fieldHistFieldsCap)
	}

	c.Fields.fieldTrack(ID("ic"), "tab A draft")
	c.Fields.ClearHistoryScope("") // the fresh session hook, for the scope these fields were tracked under
	if len(c.Fields.fieldHists) != 0 {
		t.Fatal("ClearFieldHistoryScope must wipe every history of its scope")
	}
	// A fresh track after the wipe starts clean: the other tab's value is not
	// an "external change" to undo into.
	if h := c.Fields.fieldTrack(ID("ic"), "tab B draft"); len(h.undo) != 0 {
		t.Fatal("a post-wipe track must not record the previous tab's value")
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
