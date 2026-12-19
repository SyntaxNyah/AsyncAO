package uikit

import "testing"

// TestInsertRunesAt pins the pure splice: at the caret, clamped, never mid-rune.
func TestInsertRunesAt(t *testing.T) {
	cases := []struct {
		name, s, code string
		at            int
		want          string
	}{
		{"middle", "hello", "X", 2, "heXllo"},
		{"start", "hello", "X", 0, "Xhello"},
		{"end", "hello", "X", 5, "helloX"},
		{"clamp-negative", "hello", "X", -1, "Xhello"},
		{"clamp-over", "hello", "X", 99, "helloX"},
	}
	for _, tc := range cases {
		if got := insertRunesAt(tc.s, tc.at, tc.code); got != tc.want {
			t.Errorf("%s: insertRunesAt(%q, %d, %q) = %q, want %q", tc.name, tc.s, tc.at, tc.code, got, tc.want)
		}
	}
}
