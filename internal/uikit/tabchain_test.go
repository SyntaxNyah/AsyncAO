package uikit

import (
	"slices"
	"testing"
)

// TestOrderTabChainIdempotent pins that re-ordering an already-ordered sequence
// is a no-op: Frame.Begin may cycle several times against the SAME fieldSeq when
// the loop skips draw passes, so every pass after the first must see the same
// chain.
func tabTestSeq(names ...string) []WidgetID {
	ids := make([]WidgetID, len(names))
	for i, name := range names {
		ids[i] = ID(name)
	}
	return ids
}

func TestOrderTabChainIdempotent(t *testing.T) {
	seq := tabTestSeq("note", "chat", "name", "search", "msg", "nick")
	orderTabChain(seq, chainRank)
	once := append([]WidgetID(nil), seq...)
	orderTabChain(seq, chainRank)
	orderTabChain(seq, chainRank)
	for i := range seq {
		if seq[i] != once[i] {
			t.Fatalf("repeated orderTabChain = %v, want %v", seq, once)
		}
	}
}

// TestOrderTabChainNoAlloc pins the reorder as allocation-free (fixed stack
// scratch + one copy). It runs on a Tab press, not per frame, but the whole
// input path is held to the same bar as the draw path.
func TestOrderTabChainNoAlloc(t *testing.T) {
	seq := tabTestSeq("note", "chat", "name", "search", "msg", "nick")
	// Idempotent, so repeated runs are valid — each pass does the full scan.
	if n := testing.AllocsPerRun(100, func() { orderTabChain(seq, chainRank) }); n != 0 {
		t.Errorf("orderTabChain allocs = %v, want 0", n)
	}
}

// TestOrderTabChainSpanCapKeepsDrawOrder pins the named bound: a frame whose
// chat span exceeds tabChainSpanCap degrades to the old pure-draw-order
// behaviour instead of shuffling a window it can't hold.
func TestOrderTabChainSpanCapKeepsDrawOrder(t *testing.T) {
	seq := tabTestSeq("msg")
	for i := 0; i < tabChainSpanCap; i++ { // push the last ranked field past the cap
		seq = append(seq, ID("filler"))
	}
	seq = append(seq, ID("chat"))
	want := append([]WidgetID(nil), seq...)
	orderTabChain(seq, chainRank)
	for i := range seq {
		if seq[i] != want[i] {
			t.Fatalf("over-cap sequence was rewritten: %v, want %v", seq, want)
		}
	}
}

// The ranked fields chainRank orders, in chain order.
const (
	rankNick = iota
	rankMsg
	rankChat
	rankName
)

// chainRank ranks a nick, message, chat and name field in that order, like a chat bar, and nothing else.
func chainRank(id WidgetID) int {
	switch id {
	case ID("nick"):
		return rankNick
	case ID("msg"):
		return rankMsg
	case ID("chat"):
		return rankChat
	case ID("name"):
		return rankName
	}
	return TabRankNone
}

func TestCycleField(t *testing.T) {
	seq := tabTestSeq("msg", "chat", "search")
	for _, tc := range []struct {
		cur  WidgetID
		back bool
		want WidgetID
	}{
		{ID("msg"), false, ID("chat")},
		{ID("chat"), false, ID("search")},
		{ID("search"), false, ID("msg")}, // wrap forward
		{ID("chat"), true, ID("msg")},
		{ID("msg"), true, ID("search")}, // wrap backward
		{NoWidget, false, ID("msg")},    // nothing focused → first
		{ID("gone"), false, ID("msg")},  // stale focus → first
	} {
		if got := cycleField(seq, tc.cur, tc.back); got != tc.want {
			t.Errorf("cycleField(%d, back=%v) = %d, want %d", tc.cur, tc.back, got, tc.want)
		}
	}
}

func TestOrderTabChainGathersTheRankedFields(t *testing.T) {
	seq := tabTestSeq("note", "chat", "name", "search", "msg", "nick")
	orderTabChain(seq, chainRank)
	if want := tabTestSeq("note", "nick", "msg", "chat", "name", "search"); !slices.Equal(seq, want) {
		t.Errorf("orderTabChain = %v, want %v", seq, want)
	}
}
