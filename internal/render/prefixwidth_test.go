package render

import "testing"

// TestPrefixWidthBothShapes pins the text-field caret metric for BOTH raster
// shapes. The regression this guards: RasterizeFallback (non-Latin/emoji field
// text) builds the STYLED shape, and a lines-only PrefixWidth returned 0 for
// it — the drawn caret sat pinned at the field's left edge.
func TestPrefixWidthBothShapes(t *testing.T) {
	runs, u := monoRuns(t, "abc", "de", "fgh")
	plain := &MessageRaster{lines: []rasterLine{{run: runs[0], runes: 3}}}
	for n, want := range map[int]int32{-1: 0, 0: 0, 1: u, 2: 2 * u, 3: 3 * u, 9: 3 * u} {
		if got := plain.PrefixWidth(n); got != want {
			t.Errorf("plain PrefixWidth(%d) = %d, want %d", n, got, want)
		}
	}

	// Styled/fallback shape: two spans on one line (e.g. a Latin run + a Cyrillic run in a different face), each with
	// its own xOffset.
	styled := &MessageRaster{styled: [][]rasterSpan{{
		{run: runs[1], runes: 2, xOffset: 0},
		{run: runs[2], runes: 3, xOffset: 2 * u},
	}}}
	for n, want := range map[int]int32{
		0: 0,
		1: u,     // inside span 1
		2: 2 * u, // span 1 fully revealed
		3: 3 * u, // one rune into span 2
		5: 5 * u, // everything
		8: 5 * u, // clamped past the end
	} {
		if got := styled.PrefixWidth(n); got != want {
			t.Errorf("styled PrefixWidth(%d) = %d, want %d", n, got, want)
		}
	}
	if got := (&MessageRaster{}).PrefixWidth(3); got != 0 {
		t.Errorf("empty raster PrefixWidth = %d, want 0", got)
	}
}
