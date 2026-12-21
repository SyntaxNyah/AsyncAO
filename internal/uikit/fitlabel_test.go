package uikit

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/text/texttest"
)

// TestFitLabelToFontFitsAtTheDrawnWeight pins the third member of the weighted
// trio from the OUTSIDE: whatever Text.FitLabelToFont returns for bold must actually
// measure within avail AT BOLD. A body that accepted the flag and then measured plain
// (the twin's whole failure mode, and one the theme_layout source gate cannot see
// because the call site would still read correctly) returns a string that overflows
// by the emboldening — so the ellipsis meant to say "there is more" is itself clipped.
func TestFitLabelToFontFitsAtTheDrawnWeight(t *testing.T) {
	ren, cleanup := newCaptureHarness(t)
	defer cleanup()
	c, err := NewCtx(ren, nil, texttest.New(t))
	if err != nil {
		t.Fatalf("NewCtx: %v", err)
	}
	defer c.Destroy()

	const label = "[Cat] Also Sprach Zarathustra (Deluxe Remaster)"
	full, ok := c.Text.FontWidth(c.Fonts.font, label, true)
	if !ok || full <= 0 {
		t.Fatalf("measure failed (ok=%v w=%d)", ok, full)
	}
	// Three quarters of the bold width: comfortably overlong, so the truncation
	// actually runs, and far from the boundary where a one-rune difference decides it.
	avail := full * 3 / 4

	shownPlain := c.Text.FitLabelToFont(c.Fonts.font, label, avail, false)
	plainAtBold, _ := c.Text.FontWidth(c.Fonts.font, shownPlain, true)
	if plainAtBold <= avail {
		t.Skipf("this face emboldens without widening: the plain fit %q already fits %d px at bold", shownPlain, avail)
	}

	shownBold := c.Text.FitLabelToFont(c.Fonts.font, label, avail, true)
	boldAtBold, okb := c.Text.FontWidth(c.Fonts.font, shownBold, true)
	if !okb {
		t.Fatal("measuring the weighted fit failed")
	}
	if boldAtBold > avail {
		t.Errorf("fitLabelToFont(bold) returned %q, %d px wide at bold in %d px of room — it measured with the plain advances",
			shownBold, boldAtBold, avail)
	}
	if shownBold == shownPlain {
		t.Errorf("the weighted fit is identical to the plain one (%q) even though the plain one overflows by %d px at bold — the weight is being dropped",
			shownPlain, plainAtBold-avail)
	}
	// And the unweighted entry point is unchanged: same measure, same result.
	if again := c.Text.FitLabelToFont(c.Fonts.font, label, avail, false); again != shownPlain {
		t.Errorf("fitLabelToFont(%q) = %q but fitLabelToFont(..., false) = %q — the plain path is no longer byte-identical",
			label, shownPlain, again)
	}
}
