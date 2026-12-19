package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/sfnt"
)

// TestPickFontKeepsThePrimaryFace pins the production picker's rule: the set's first
// face draws every line, whatever the line holds; the glyphs it lacks come from the
// later faces, run by run. A zero-width style marker, a rune no face has, or a rune
// only a later face has never moves the line to another family. The covered flag
// reports whether the first face alone has every rune, invisible ones included: the
// raster gate reads it to send mixed text to the per-run raster.
//
// Hermetic: pickFont only compares and returns the font pointers, never dereferences
// them, so empty sentinels stand in for real faces and this runs with no SDL at all.
func TestPickFontKeepsThePrimaryFace(t *testing.T) {
	const marker = "\u200B\u2060\uFEFF\u200C" // zero-width runes, as a style marker carries

	primary, middle, last := &ttf.Font{}, &ttf.Font{}, &ttf.Font{}
	fonts := []*ttf.Font{primary, middle, last}
	emb := parseCover(goregular.TTF)
	if emb == nil {
		t.Fatal("parseCover(goregular) returned nil — sfnt can't read the embedded font")
	}
	var buf sfnt.Buffer

	const tifinaghYath = "ⵜ" // a VISIBLE rune the embedded face genuinely lacks

	// Ground truth the cases rest on: the embedded face covers 'a', covers NONE of the
	// codec runes, and does NOT cover the tifinagh.
	if !coverHasRune(emb, &buf, 'a') {
		t.Fatal("the embedded face does not cover 'a' — the fixture is broken")
	}
	for _, r := range codecRunes(t) {
		if coverHasRune(emb, &buf, r) {
			t.Fatalf("the embedded face covers codec rune U+%04X — this test would pass for the wrong reason", r)
		}
	}
	if coverHasRune(emb, &buf, []rune(tifinaghYath)[0]) {
		t.Fatal("the embedded face covers U+2D5C — the uncovered cases below would be covered")
	}

	primaryOnly := []*sfnt.Font{emb, nil, nil}
	laterOnly := []*sfnt.Font{nil, emb, nil} // only a fallback face has Latin
	cases := []struct {
		name        string
		cover       []*sfnt.Font
		text        string
		wantCovered bool
	}{
		{"plain latin", primaryOnly, "abc", true},
		{"latin plus a style marker", primaryOnly, "abc" + marker, false},
		{"a marker on its own", primaryOnly, marker, false},
		{"a rune no face has", primaryOnly, tifinaghYath, false},
		{"an uncovered rune among covered ones", primaryOnly, "abc" + tifinaghYath + marker, false},
		{"runes only a fallback face has", laterOnly, "abc", false},
	}
	for _, tc := range cases {
		got, covered := pickFont(fonts, tc.cover, &buf, tc.text)
		if got != primary {
			t.Errorf("%s: pickFont moved the line off the primary face", tc.name)
		}
		if covered != tc.wantCovered {
			t.Errorf("%s: covered = %v, want %v — the raster gate reads this flag", tc.name, covered, tc.wantCovered)
		}
	}

	// pickFont may not allocate. Production reaches it only on a pickIn memo MISS — a
	// string this client has not drawn before at this (set, scale) — so this is not a
	// per-frame cost; it is the cost of every FIRST sighting of a line, which for a
	// busy log is every line. The reused sfnt buffer is what makes zero possible.
	//
	// Both outcomes are measured: a covered line scans every rune, an uncovered one
	// returns at the first rune the first face lacks.
	//
	// Measured through allocsPerFrame, not a bare AllocsPerRun window: that window
	// counts the WHOLE process, so a background burst under two concurrent
	// `go test ./internal/ui` runs read 92/op here (2026-10-20) with no per-call
	// allocation present. A real per-call allocation is in every window, so the
	// retry cannot hide one.
	marked := "abc" + marker // concatenated OUTSIDE the measured closure
	if n := allocsPerFrame(50, 0, func() { pickFont(fonts, primaryOnly, &buf, "abc") }); n != 0 {
		t.Errorf("pickFont allocated %v times per call on a covered line", n)
	}
	if n := allocsPerFrame(50, 0, func() { pickFont(fonts, primaryOnly, &buf, marked) }); n != 0 {
		t.Errorf("pickFont allocated %v times per call on an uncovered line", n)
	}
}
