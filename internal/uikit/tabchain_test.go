package uikit

import (
	"slices"
	"testing"
)

// TestOrderTabChainIdempotent pins that re-ordering an already-ordered sequence
// is a no-op: BeginFrame may cycle several times against the SAME fieldSeq when
// the loop skips draw passes, so every pass after the first must see the same
// chain.
func TestOrderTabChainIdempotent(t *testing.T) {
	seq := []string{"note", "chat", "name", "search", "msg", "nick"}
	orderTabChain(seq, chainRank)
	once := append([]string(nil), seq...)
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
	seq := []string{"note", "chat", "name", "search", "msg", "nick"}
	// Idempotent, so repeated runs are valid — each pass does the full scan.
	if n := testing.AllocsPerRun(100, func() { orderTabChain(seq, chainRank) }); n != 0 {
		t.Errorf("orderTabChain allocs = %v, want 0", n)
	}
}

// TestOrderTabChainSpanCapKeepsDrawOrder pins the named bound: a frame whose
// chat span exceeds tabChainSpanCap degrades to the old pure-draw-order
// behaviour instead of shuffling a window it can't hold.
func TestOrderTabChainSpanCapKeepsDrawOrder(t *testing.T) {
	seq := []string{"msg"}
	for i := 0; i < tabChainSpanCap; i++ { // push the last ranked field past the cap
		seq = append(seq, "filler")
	}
	seq = append(seq, "chat")
	want := append([]string(nil), seq...)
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
func chainRank(id string) int {
	switch id {
	case "nick":
		return rankNick
	case "msg":
		return rankMsg
	case "chat":
		return rankChat
	case "name":
		return rankName
	}
	return TabRankNone
}

func TestCycleField(t *testing.T) {
	seq := []string{"msg", "chat", "search"}
	for _, tc := range []struct {
		cur  string
		back bool
		want string
	}{
		{"msg", false, "chat"},
		{"chat", false, "search"},
		{"search", false, "msg"}, // wrap forward
		{"chat", true, "msg"},
		{"msg", true, "search"}, // wrap backward
		{"", false, "msg"},      // nothing focused → first
		{"gone", false, "msg"},  // stale focus → first
	} {
		if got := cycleField(seq, tc.cur, tc.back); got != tc.want {
			t.Errorf("cycleField(%q, back=%v) = %q, want %q", tc.cur, tc.back, got, tc.want)
		}
	}
}

func TestOrderTabChainGathersTheRankedFields(t *testing.T) {
	seq := []string{"note", "chat", "name", "search", "msg", "nick"}
	orderTabChain(seq, chainRank)
	if want := []string{"note", "nick", "msg", "chat", "name", "search"}; !slices.Equal(seq, want) {
		t.Errorf("orderTabChain = %v, want %v", seq, want)
	}
}
