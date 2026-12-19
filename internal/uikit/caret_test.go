package uikit

import (
	"testing"
	"time"
)

// TestNextHoverDue pins the Ctx hover deadlines: a pending Tips.TooltipAfter dwell
// reports its remainder, an already-shown one reports nothing (the reveal
// frame already drew), and the hover-preview dwell honours its enable flag.
func TestNextHoverDue(t *testing.T) {
	c := NewBareCtx(nil, nil)
	if _, ok := c.Tips.NextHoverDue(); ok {
		t.Error("no pending dwells: ok must be false")
	}
	c.Tips.tipHoverID = ID("btn")
	c.Tips.tipHoverSince = time.Now().Add(-tooltipDwell / 2)
	if due, ok := c.Tips.NextHoverDue(); !ok || due <= 0 || due > tooltipDwell/2+50*time.Millisecond {
		t.Errorf("pending tooltip: due = %v ok=%v, want ≈ %v", due, ok, tooltipDwell/2)
	}
	c.Tips.tipHoverSince = time.Now().Add(-2 * tooltipDwell) // already showing
	if _, ok := c.Tips.NextHoverDue(); ok {
		t.Error("a shown tooltip needs no further wakes")
	}
	c.Tips.tipHoverID = NoWidget
	c.Tips.hoverID = ID("emote:x")
	c.Tips.hoverSince = time.Now()
	c.Tips.hoverPreviewDelay = 3 * time.Second
	if _, ok := c.Tips.NextHoverDue(); ok {
		t.Error("hover previews disabled: no dwell to schedule")
	}
	c.Tips.hoverPreviewOn = true
	if due, ok := c.Tips.NextHoverDue(); !ok || due <= 0 || due > 3*time.Second {
		t.Errorf("pending preview dwell: due = %v ok=%v", due, ok)
	}
}

// TestCaretFlipQuery pins the two Ctx caret exposers the loop schedules with.
func TestCaretFlipQuery(t *testing.T) {
	c := NewBareCtx(nil, nil)
	if _, ok := c.Focus.NextCaretFlip(); ok {
		t.Error("no focused field: no caret deadline")
	}
	if _, focused := c.Focus.CaretVisible(); focused {
		t.Error("no focused field: focused must be false")
	}
	c.Focus.Set(ID("f"))
	c.Focus.caretAcc = caretBlink - 100*time.Millisecond
	if due, ok := c.Focus.NextCaretFlip(); !ok || due != 100*time.Millisecond {
		t.Errorf("caret flip due = %v ok=%v, want 100ms", due, ok)
	}
	c.Focus.caretAcc = caretBlink + time.Millisecond // overdue clamps to 0
	if due, ok := c.Focus.NextCaretFlip(); !ok || due != 0 {
		t.Errorf("overdue caret flip = %v ok=%v, want 0", due, ok)
	}
}
