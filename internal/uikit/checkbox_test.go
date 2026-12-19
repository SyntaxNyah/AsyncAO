package uikit

import "testing"

// TestCheckboxWidthHasOneFormula guards the split made for the planner: the layout
// pass measures a tick box without a renderer while the widget draws one with, and
// two copies of `box + gap + text` would drift the moment either changed.
func TestCheckboxWidthHasOneFormula(t *testing.T) {
	c := NewBareCtx(nil, nil)
	for _, label := range []string{"Pairs", "Follow", "Legacy snapshot", ""} {
		if got, want := c.Widgets.CheckboxWidth(label), checkboxWidthFor(label, c.Text.Width); got != want {
			t.Errorf("CheckboxWidth(%q) = %d but checkboxWidthFor = %d — the two have drifted", label, got, want)
		}
	}
}
