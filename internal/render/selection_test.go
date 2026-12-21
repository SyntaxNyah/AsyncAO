package render

import "testing"

// Selection geometry pins (chatbox partial-copy): RuneAt maps points to the
// nearest source-rune boundary and LineSpanX maps a source range back to
// pixels, for BOTH raster shapes, with centering honoured — the same
// synthetic-advances style as the PrefixWidth pin.

// twoLinePlain models "hello world" wrapped as "hello" / "world" (the space
// dropped at the wrap): 5 runes per line, one fixed advance u per rune, source ranges
// [0,5) and [6,11), line height 16.
func twoLinePlain(t testing.TB) (*MessageRaster, int32) {
	runs, u := monoRuns(t, "hello", "world")
	return &MessageRaster{
		text:       "hello world",
		lineH:      16,
		lines:      []rasterLine{{run: runs[0], runes: 5}, {run: runs[1], runes: 5}},
		lineRanges: []lineRange{{0, 5}, {6, 11}},
	}, u
}

func TestRuneAtPlain(t *testing.T) {
	m, u := twoLinePlain(t)
	const far = 1000
	cases := []struct {
		x, y int32
		want int
	}{
		{0, 0, 0},          // top-left → first boundary
		{-50, -9, 0},       // above/left clamps
		{u, 5, 1},          // exactly at the 1st boundary of line 0
		{u + u/3, 5, 1},    // left of halfway into rune 1 → boundary 1
		{u + 2*u/3, 5, 2},  // past halfway → boundary 2
		{far, 5, 5},        // past line 0's end → its end boundary (the wrap point)
		{0, 16, 6},         // line 1 starts at source rune 6 (the dropped space sits between)
		{2*u + u/3, 20, 8}, // just left of boundary 2/3's midpoint on line 1 → 6+2
		{far, 90, 11},      // below + right clamps to the very end
	}
	for _, tc := range cases {
		if got := m.RuneAt(tc.x, tc.y); got != tc.want {
			t.Errorf("RuneAt(%d,%d) = %d, want %d", tc.x, tc.y, got, tc.want)
		}
	}
	if got := (&MessageRaster{}).RuneAt(10, 10); got != 0 {
		t.Errorf("empty raster RuneAt = %d, want 0", got)
	}
}

func TestLineSpanXPlain(t *testing.T) {
	m, u := twoLinePlain(t)
	const shift = 10
	// Selection [2, 8): covers "llo" on line 0 and "wo" on line 1.
	if x0, x1, ok := m.LineSpanX(0, 2, 8); !ok || x0 != 2*u || x1 != 5*u {
		t.Errorf("line 0 span = %d..%d ok=%v, want %d..%d true", x0, x1, ok, 2*u, 5*u)
	}
	if x0, x1, ok := m.LineSpanX(1, 2, 8); !ok || x0 != 0 || x1 != 2*u {
		t.Errorf("line 1 span = %d..%d ok=%v, want 0..%d true", x0, x1, ok, 2*u)
	}
	// A selection that never touches line 1.
	if _, _, ok := m.LineSpanX(1, 0, 5); ok {
		t.Error("selection [0,5) must not touch line 1 (its range starts at 6)")
	}
	// Degenerate + out-of-range inputs.
	if _, _, ok := m.LineSpanX(0, 3, 3); ok {
		t.Error("empty selection must be ok=false")
	}
	if _, _, ok := m.LineSpanX(7, 0, 11); ok {
		t.Error("out-of-range line must be ok=false")
	}
	// Centering shifts both ends by the line's offset.
	m.centerOff = []int32{shift, 0}
	if x0, x1, ok := m.LineSpanX(0, 2, 8); !ok || x0 != 2*u+shift || x1 != 5*u+shift {
		t.Errorf("centered line 0 span = %d..%d ok=%v, want %d..%d true", x0, x1, ok, 2*u+shift, 5*u+shift)
	}
	// …and RuneAt un-shifts the click by the same offset: 29 px − 10 center
	// = 19, just left of boundary 2/3's midpoint → boundary 2.
	if got := m.RuneAt(2*u+u/3+shift, 0); got != 2 {
		t.Errorf("centered RuneAt = %d, want 2", got)
	}
}

func TestSelectionGeometryStyled(t *testing.T) {
	// One line, two spans of 2 and 3 runes — the styled/fallback shape; source range [3, 8) (say a wrap dropped runes
	// 0-2 onto an earlier line in a bigger message).
	runs, u := monoRuns(t, "ab", "cde")
	m := &MessageRaster{
		lineH: 14,
		styled: [][]rasterSpan{{
			{run: runs[0], runes: 2, xOffset: 0},
			{run: runs[1], runes: 3, xOffset: 2 * u},
		}},
		lineRanges: []lineRange{{3, 8}},
	}
	// Boundaries land at 0,u,2u,3u,4u,5u.
	if got := m.RuneAt(0, 0); got != 3 {
		t.Errorf("RuneAt(0) = %d, want the line's start rune 3", got)
	}
	if got := m.RuneAt(2*u-u/3, 0); got != 5 { // just short of boundary 2 → source 3+2
		t.Errorf("RuneAt = %d, want 5", got)
	}
	if got := m.RuneAt(50*u, 0); got != 8 {
		t.Errorf("RuneAt past end = %d, want 8", got)
	}
	// Span [4,7): from boundary 1 to boundary 4.
	if x0, x1, ok := m.LineSpanX(0, 4, 7); !ok || x0 != u || x1 != 4*u {
		t.Errorf("styled span = %d..%d ok=%v, want %d..%d true", x0, x1, ok, u, 4*u)
	}
	// Clamping: a selection wider than the line clips to its range.
	if x0, x1, ok := m.LineSpanX(0, 0, 99); !ok || x0 != 0 || x1 != 5*u {
		t.Errorf("clamped span = %d..%d ok=%v, want 0..%d true", x0, x1, ok, 5*u)
	}
}
