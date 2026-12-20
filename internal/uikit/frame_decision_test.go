package uikit

import "testing"

func TestFrameDecisionReadOnceAtPaint(t *testing.T) {
	c := NewBareCtx(nil, nil)
	id := ID("frame-decision")
	const answer = 42
	calls, recorded := 0, 0
	paint := func() int {
		if c.Frame.Decide(id) {
			calls++
			recorded = answer
		}
		return recorded
	}

	c.Frame.Begin(0)
	if got := paint(); got != answer {
		t.Fatalf("input decision = %d, want %d", got, answer)
	}
	c.Frame.BeginDraw()
	if got := paint(); got != answer {
		t.Fatalf("paint decision = %d, want the recorded %d", got, answer)
	}
	if calls != 1 {
		t.Fatalf("decision computed %d times, want once", calls)
	}
	c.Frame.Finish()
	c.Frame.Begin(0)
	if c.Frame.Decided(id) {
		t.Fatal("the decision survived into the next frame")
	}
}
