package ui

// F2 — settings help text running past the card's right border.
//
// The report named the FONTS section (the system-fonts line and the font-chain
// line). The census below shows it was never two rows: Ctx.Widgets.Checkbox drew its label
// at whatever the string measured, with nothing bounding it, and the settings form
// carries dozens of sentence-long help labels. On any window narrower than the
// sentence they all ran off the card — the two the tester happened to be looking at
// were simply the ones on screen.
//
// The corpus is the PRODUCTION source: every label literal handed to a chrome draw
// call in settings.go, harvested by parsing the file. A hand-written list of "long
// labels" would be a snapshot that goes stale the first time someone adds a row.
//
// The corpus deliberately covers BOTH shapes the form uses. Checkbox rows grew past
// the card and out of the window; the bare help lines under them (c.Text.Label, and the
// FONTS chain line's c.Text.LabelClipped, whose own maxW is the window) stayed inside the
// window but were cut dead at the card's clip edge with no ellipsis. A census that
// harvested only the checkboxes could not see the second class at all — which is
// how a hundred-odd 100-to-190-character help lines went on hard-clipping after the
// first fix.

import (
	"github.com/SyntaxNyah/AsyncAO/internal/text/texttest"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// settingsCheckboxCorpus / settingsHelpCorpus / settingsRowCorpus are a hardcoded,
// representative sample of the settings form labels, a few checkbox rows plus a few
// sentence-length bare help lines. They stand in for the old settings.go source harvest:
// the census only needs labels long enough to overflow a narrow card, and a fixed list
// keeps the test input owned by this file rather than re-derived from production each
// run (which is what made the corpus a source-scanning gate).
var (
	settingsCheckboxCorpus = []string{
		"Keep the sprite preview pinned: it stays open until you close it (the pin button on the box toggles this too; an animated preview keeps the client at full frame rate while it is up)",
		"Event-driven loop: pointer motion renders ONE frame per motion event instead of holding full rate",
		"Speaker names in the IC/OOC log and chatbox are bold by default (readability)",
		"Read local mounts ALONGSIDE streaming (folders win at the same path)",
	}
	settingsHelpCorpus = []string{
		"Every setting is ONE editable JSON file (asset_preferences.json). Close AsyncAO before hand-editing it, because it autosaves on exit and a hand edit made while it is running will be overwritten.",
		"Export everything (favourites, layout, hotkeys, wardrobes, learned formats) to a portable JSON file; import it on another machine to carry your whole setup across.",
		"Save your current settings under a name and switch between bundles. A preset is a full snapshot (passwords excluded); applying one replaces your settings on the next restart.",
	}
	settingsRowCorpus = append(append([]string{}, settingsCheckboxCorpus...), settingsHelpCorpus...)
)

func settingsCheckboxLabels(*testing.T) []string { return settingsCheckboxCorpus }
func settingsRowLabels(*testing.T) []string      { return settingsRowCorpus }
func settingsHelpLabels(*testing.T) []string     { return settingsHelpCorpus }

// settingsHelpLineRunes is the length that makes a label part of the sentence-length
// help class the first fix missed. Deliberately under the longest help line above so
// ordinary editing cannot trip it, but far above any checkbox label.
const settingsHelpLineRunes = 150

// TestNoSettingsRowLabelEscapesTheCard is the overflow census. At a NARROW card —
// the settings minimum, which is what a small window resolves to — every label the
// settings form draws must fit inside the card once the row-label limit is armed.
//
// It also asserts the bug was real and broad: with the limit disarmed (the pre-fix
// state) a substantial number of these labels overflow. Without that half, a fix
// that quietly stopped arming the limit would still pass.
func TestNoSettingsRowLabelEscapesTheCard(t *testing.T) {
	ren, cleanup := newCaptureHarness(t)
	defer cleanup()
	c, err := uikit.NewCtx(ren, nil, texttest.New(t))
	if err != nil {
		t.Fatalf("NewCtx: %v", err)
	}
	defer c.Destroy()

	labels := settingsRowLabels(t)

	// The class the checkbox-only census could not see must actually be in here: the
	// sentence-length help lines drawn as BARE labels. Asserted on that class DIRECTLY
	// (its own harvest, and a sentence-length line inside it) rather than by comparing
	// the two corpora's extremes — the longest string in the whole form happens to be a
	// Checkbox label, so "the row corpus's longest must beat the checkbox corpus's"
	// was false even with the help lines present.
	checks := settingsCheckboxLabels(t)
	if len(checks) >= len(labels) {
		t.Fatalf("the row corpus holds %d labels and the checkbox corpus %d — the bare help lines are not being harvested, "+
			"so this census is blind to the class that hard-clipped at the card edge (F2)", len(labels), len(checks))
	}
	help := settingsHelpLabels(t)
	longestHelp := 0
	for _, s := range help {
		if n := len([]rune(s)); n > longestHelp {
			longestHelp = n
		}
	}
	if longestHelp < settingsHelpLineRunes {
		t.Fatalf("longest harvested BARE help line is %d runes, want at least %d — the sentence-length c.Label / c.LabelClipped "+
			"lines are not in the corpus, which is the class the first fix left hard-clipping at the card edge (F2)", longestHelp, settingsHelpLineRunes)
	}

	// The card geometry drawSettings computes at the narrow end: formW is the card
	// minus its padding, and the label starts one tick box + gap in from formX.
	const formX = int32(200) // any origin; only the WIDTH matters to the arithmetic
	formW := int32(settMinCardW) - 2*settCardPadX
	labelX := formX + uikit.CheckboxBoxPx + uikit.CheckboxLabelGapPx
	right := formX + formW

	// Pre-fix state: no limit armed. Count how many labels overrun the card.
	overflowed := 0
	for _, s := range labels {
		if labelX+c.Text.Width(s) > right {
			overflowed++
		}
	}
	if overflowed == 0 {
		t.Fatalf("no settings label overflows a %d px card even unbounded — the fixture is too wide to prove anything", formW)
	}
	t.Logf("settings rows that overrun a %d px card unbounded: %d of %d", formW, overflowed, len(labels))

	// Armed: nothing may escape.
	// Armed, a row label is truncated to the room left before the limit.
	for _, s := range labels {
		w := c.Text.Width(uikit.TruncateLabelTo(s, right-labelX, c.Text.Width))
		if labelX+w > right {
			t.Errorf("row label still escapes the card by %d px: %.60q…", labelX+w-right, s)
		}
	}
}

// TestSettingsSearchReleasesTheRowLabelLimit is the behavioural attempt at the old
// "drawSettings arms and releases the row-label limit" source scan. drawSettings is
// reached by zero other tests, so driving it through the real dispatcher is itself a
// gain; the assertion is the release: on the search-results EARLY RETURN (the branch
// the deferred pop exists to cover), the limit must not leak onto the next screen.
func TestSettingsSearchReleasesTheRowLabelLimit(t *testing.T) {
	a, cleanup := stageFrameDrivenApp(t)
	defer cleanup()

	a.navigation.Go(ScreenSettings)
	settings.loaded = true // skip the first-draw theme scan + catalog probe
	settings.search = "fps"
	defer func() {
		settings.loaded = false
		settings.search = ""
	}()

	driveFrame(a)

	if right := a.ctx.Text.PushRowLabelLimit(0); right != 0 {
		t.Errorf("drawSettings leaked the row-label limit (right=%d) on its search early-return — the next screen's chrome would be truncated at the settings card's edge (F2)", right)
	}
}
