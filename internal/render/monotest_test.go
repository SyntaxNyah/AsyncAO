package render

import (
	"testing"

	"golang.org/x/image/font/gofont/gomono"

	"github.com/SyntaxNyah/AsyncAO/internal/text"
	"github.com/SyntaxNyah/AsyncAO/internal/text/texttest"
)

const monoTestSize = 16

// monoRuns shapes each string in a fixed-width face and returns the runs with that face's one-rune advance.
func monoRuns(t testing.TB, strs ...string) ([]*text.Run, int32) {
	t.Helper()
	sys := texttest.New(t)
	face := text.Style{Font: sys.AddFont(gomono.TTF), Size: monoTestSize}
	runs := make([]*text.Run, len(strs))
	for i, s := range strs {
		runs[i] = sys.Shape(s, face)
		if runs[i] == nil {
			t.Fatalf("%q did not shape", s)
		}
	}
	unit := runs[0].Advance(1)
	for i, r := range runs {
		if r.Advance(r.Runes()) != unit*int32(r.Runes()) {
			t.Skipf("run %d is not fixed width", i)
		}
	}
	return runs, unit
}
