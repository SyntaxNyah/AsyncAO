package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/tab"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// TestICLogDrawAllocationIsUnaffectedByTheFontDebugReadout is the "zero cost
// when the panel is closed" gate CLAUDE.md rule 11 calls for on this
// diagnostic: measure the REAL per-frame call site
// directly (drawICLogList — the function screens.go's courtroom draw calls
// every frame) and assert the Fonts-tab readout added nothing to it.
//
// allocsPerFrame (not a bare testing.AllocsPerRun) is this package's own
// established idiom for a draw-path gate — see allocgate_test.go's header for
// why a bare AllocsPerRun on a fully-loaded package flakes on an unrelated
// warm-up burst.
func TestICLogDrawAllocationIsUnaffectedByTheFontDebugReadout(t *testing.T) {
	a, cleanup := stageSettledCourtroom(t)
	defer cleanup()

	list := sdl.Rect{X: 0, Y: 0, W: 420, H: 300}
	draw := func() { a.drawICLogList(list, false) }

	if n := gateZeroAlloc(draw); n != 0 {
		t.Fatalf("drawICLogList allocates %.1f/op with the Fonts debug readout in the tree, want 0 — "+
			"the readout must never run on the real per-frame draw path (fix the alloc, don't loosen the gate)", n)
	}
}

// TestICFontPickRowsReadsTheRealCoverageDecisionNotAGuess: icFontPickRows reports what the real pick decided for each
// line, rather than re-deriving "plain ASCII is covered" on its own, so a line no face covers reads uncovered.
//
// It dresses ic_chatlog with its own face at a non-100% scale so the pick is off the single-font fast path (buildSet
// only shares the embedded pointer at exactly 100%/100%).
func TestICFontPickRowsReadsTheRealCoverageDecisionNotAGuess(t *testing.T) {
	a, cleanup := stageSettledCourtroom(t)
	defer cleanup()
	c := a.ctx
	c.Fonts.SetThemeFaces([][]byte{openDyslexicOTF})
	a.themeFonts.e[uikit.ElemICChatlog] = themeElemFont{face: 1, pct: themeFontPct(11)}
	a.themeFaceNames = []string{"OpenDyslexic-Regular.otf"}

	*a.logs() = tab.Logs{}
	a.pushIC(a.activeState(), "Celes: rip", 0, "Celes")

	rows := a.icFontPickRows(nil)
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1", len(rows))
	}
	if !rows[0].covered {
		t.Fatalf("the theme's own Latin face reported uncovered for plain ASCII before any tampering")
	}
	if rows[0].shared {
		t.Fatalf("a DRESSED ic_chatlog face at a non-100%% scale reported the shared embedded-face pointer")
	}
	if rows[0].setName != "ic_chatlog" {
		t.Fatalf("setName = %q, want \"ic_chatlog\" — setIndexOf resolved the row to the wrong element", rows[0].setName)
	}

	// A line in a script neither the theme's face nor the embedded one has.
	*a.logs() = tab.Logs{}
	a.pushIC(a.activeState(), "Celes: ⵜⴰⵎⴰⵣⵉⵖⵜ", 0, "Celes")
	rows = a.icFontPickRows(nil)
	if len(rows) != 1 {
		t.Fatalf("got %d rows for the uncovered line, want 1", len(rows))
	}
	if rows[0].covered {
		t.Fatalf("icFontPickRows reported covered=true for a line no installed face covers — it is guessing")
	}
}
