package uikit

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/text/texttest"
)

// TestRowLabelLimitIsInertWhenUnarmed is the open–closed evidence: every checkbox
// outside the settings card — the courtroom's, the mod dashboard's, the pickers' —
// must keep drawing its label exactly as before. Unarmed, fitRowLabel is the
// identity for every label in the corpus, however long.
func TestRowLabelLimitIsInertWhenUnarmed(t *testing.T) {
	ren, cleanup := newCaptureHarness(t)
	defer cleanup()
	c, err := NewCtx(ren, nil, texttest.New(t))
	if err != nil {
		t.Fatalf("NewCtx: %v", err)
	}
	defer c.Destroy()

	labels := rowLabelSamples()
	for _, s := range labels {
		shown, fit := c.Text.fitRowLabel(0, s)
		if shown != s || !fit {
			t.Fatalf("unarmed fitRowLabel altered a label (fit=%v): %.40q", fit, s)
		}
	}
	// Same evidence one layer up: the two general label primitives now consult the
	// bound, so their INERTNESS unarmed is what keeps every non-settings screen
	// byte-identical. Zero allocations is the sharp end of that claim — Label runs
	// inside frame draws gated at zero allocs.
	if n := testing.AllocsPerRun(200, func() {
		for _, s := range labels {
			_, _ = c.Text.fitRowLabel(0, s)
		}
	}); n != 0 {
		t.Errorf("unarmed fitRowLabel allocates %.1f/op — it is on every Label draw now, and the frame is gated at zero", n)
	}
}

// TestCheckboxHonoursTheRowLabelLimit is the behavioural replacement for the old
// "Checkbox consults fitRowLabel + onRow" source scan. It drives a real Checkbox
// under an armed row-label limit and observes the DRAWN result: onRow still receives
// the FULL label (the settings-search collect pass indexes the whole sentence), and
// the drawn row is ellipsised — Checkbox registers a hover tooltip carrying the full
// text only when it had to shorten the row (fit=false), which is the one way the full
// sentence stays reachable on screen.
func TestCheckboxHonoursTheRowLabelLimit(t *testing.T) {
	ren, cleanup := newCaptureHarness(t)
	defer cleanup()
	c, err := NewCtx(ren, nil, texttest.New(t))
	if err != nil {
		t.Fatalf("NewCtx: %v", err)
	}
	defer c.Destroy()

	long := rowLabelSamples()[0]
	x, y := int32(200), int32(0)
	right := x + 300
	if c.Text.Width(long) <= right-x {
		t.Fatalf("fixture: the checkbox label is not long enough to overflow a %d px row", right-x)
	}

	var sawLabel string
	var sawY int32
	c.Widgets.onRow = func(label string, y int32) { sawLabel, sawY = label, y }

	// Rest the pointer on the checkbox so the truncation tooltip (the DRAWN signal
	// that a row was shortened) is what we read back.
	pointAt(c, x+1, y)

	prev := c.Text.PushRowLabelLimit(right)
	c.Widgets.Checkbox(ID("long-row"), x, y, long, false)
	c.Text.PopRowLabelLimit(prev)

	if sawLabel != long {
		t.Errorf("onRow received %q, want the FULL label %q — search would stop matching the sentence a row had to shorten", sawLabel, long)
	}
	if sawY != y {
		t.Errorf("onRow y = %d, want %d", sawY, y)
	}
	if c.Input.tipText != long {
		t.Errorf("Checkbox drew the row un-shortened under an armed limit (no truncation tooltip) — the label would run off the card again (F2)")
	}
}

// TestLabelAndLabelClippedHonourTheRowLabelLimit is the behavioural replacement for
// the old "Label/Text.LabelClipped consult fitRowLabel" source scan. Both general label
// primitives must ellipsise under an armed row-label limit; the observable is the
// DRAWN width — Label's return value, and the last blit's dst width for the void
// Text.LabelClipped — never the truncation memo.
func TestLabelAndLabelClippedHonourTheRowLabelLimit(t *testing.T) {
	ren, cleanup := newCaptureHarness(t)
	defer cleanup()
	c, err := NewCtx(ren, nil, texttest.New(t))
	if err != nil {
		t.Fatalf("NewCtx: %v", err)
	}
	defer c.Destroy()

	long := rowLabelSamples()[1]
	x, y := int32(0), int32(0)
	right := int32(300)
	if c.Text.Width(long) <= right-x {
		t.Fatalf("fixture: the label is not long enough to overflow a %d px bound", right-x)
	}
	maxW := c.Text.Width(long) + 500 // a clip WIDER than the full label, so unarmed Text.LabelClipped draws it whole

	// Label reports the width of what it DREW; under the armed limit that is the
	// ellipsised text, which fits the card edge.
	prev := c.Text.PushRowLabelLimit(right)
	labelW := c.Text.Label(x, y, long, ColText)
	c.Text.PopRowLabelLimit(prev)
	if x+labelW > right {
		t.Errorf("Label drew past the armed row-label limit (%d > %d) — a settings help line would run off the card again (F2)", x+labelW, right)
	}

	// Text.LabelClipped is void, so observe the last blit's dst width: armed it must be
	// strictly narrower than unarmed, or it is hard-clipping instead of ellipsising.
	c.Text.LabelClipped(x, y, maxW, long, ColText)
	unarmedW := c.Text.drawDst.W
	prev = c.Text.PushRowLabelLimit(right)
	c.Text.LabelClipped(x, y, maxW, long, ColText)
	armedW := c.Text.drawDst.W
	c.Text.PopRowLabelLimit(prev)
	if armedW >= unarmedW {
		t.Errorf("LabelClipped drew the label as wide armed (%d px) as unarmed (%d px) — it did not ellipsise at the card edge (F2)", armedW, unarmedW)
	}
}

// rowLabelSamples are row labels of the lengths a settings card draws: a long checkbox label, a sentence-length help
// line, and short ones.
func rowLabelSamples() []string {
	return []string{
		"Keep typing in the message box while a message from another player is still being shown",
		"Shown between the enabled parts of a tab's label; leave it blank to join them directly, which reads best with short names and no spaces",
		"Sounds",
		"",
	}
}
