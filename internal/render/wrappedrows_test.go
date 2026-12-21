package render

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/text"
	"github.com/SyntaxNyah/AsyncAO/internal/text/texttest"
)

// The chatbox row pitch. Two wrapped IC lines were drawn almost touching because
// every raster here stacked rows by TTF_FontHeight (ascent+descent, the glyph box)
// while AO2's QTextEdit chatbox steps by the font's LINE SPACING — Qt's
// QFontMetrics::lineSpacing() == leading() + height() (qfontmetrics.html), i.e. the
// glyph box PLUS the designer's inter-line gap. text.System.Measure is the one place that decision is made now.

// leadingFace is a face that HAS a designer's inter-line gap: FreeType derives the line skip as ascender - descender
// + lineGap while the glyph box is ascender - descender alone, so a gap is the minimal way to make them differ.
func leadingFace(t testing.TB, sys *text.System, size int) text.Style {
	t.Helper()
	face := text.Style{Font: sys.AddFont(texttest.LeadingFont(t)), Size: size}
	if m := sys.Measure("", face); m.LineSpacing <= m.Height {
		t.Fatalf("fixture: patched face still reports LineSpacing=%v <= Height=%v; it cannot tell a "+
			"line-spacing pitch from a glyph-box pitch", m.LineSpacing, m.Height)
	}
	return face
}

// TestWrappedMessageRowsClearTheFontsLineSpacing is the DEFECT test: it drives the real
// raster (plain, styled and animated) on a message forced to wrap, with a face whose
// LineSkip and Height DIFFER, and asserts the row advance is the line spacing — never the
// bare glyph box.
func TestWrappedMessageRowsClearTheFontsLineSpacing(t *testing.T) {
	sys, base := newAnimTestFace(t, 18)
	// State the reason this test does not simply use `base`: on the default face the two
	// metrics are equal, so every assertion below would hold for a raster that threw the
	// leading away. If Go Regular ever ships a lineGap this stops being true and the
	// fixture can be simplified — say so rather than leaving the choice unexplained.
	if m := sys.Measure("", base); m.LineSpacing != m.Height {
		t.Logf("note: the default test face now HAS a leading (Height=%v LineSpacing=%v); leadingFace "+
			"could be retired", m.Height, m.LineSpacing)
	}
	font := leadingFace(t, sys, 18)

	// Narrow enough that this text cannot fit on one line at 18pt. The string itself is
	// arbitrary filler — all this test needs of it is that it wraps to two or more rows,
	// which the fixture check below enforces rather than assumes.
	const wrapW = 120
	const str = "the quick brown fox jumps over the lazy dog and naps in the warm afternoon sun"
	pitch := lineSpacing(sys, font)
	box := int32(sys.Measure("", font).Height)
	if pitch <= box {
		t.Fatalf("fixture: pitch %d must exceed the glyph box %d or this test cannot fail", pitch, box)
	}

	white := sdl.Color{R: 255, G: 255, B: 255, A: 255}
	plain, err := Rasterize(sys, font, str, wrapW, white, DefaultDevScale)
	if err != nil {
		t.Fatalf("Rasterize: %v", err)
	}
	styled, err := RasterizeStyled(sys, font, str, []ColorSpan{{Len: len([]rune(str)), Color: white}}, wrapW, DefaultDevScale)
	if err != nil {
		t.Fatalf("RasterizeStyled: %v", err)
	}

	for _, tc := range []struct {
		name string
		m    *MessageRaster
	}{{"plain", plain}, {"styled", styled}} {
		if n := tc.m.Lines(); n < 2 {
			t.Fatalf("%s: fixture did not wrap (%d line(s)) — the two-line case is the whole point", tc.name, n)
		}
		if got := tc.m.LineH(); got != pitch {
			t.Errorf("%s: row advance = %d, want the font's line spacing %d (AO2 QTextEdit steps by "+
				"QFontMetrics::lineSpacing); the glyph box is %d, and stacking by it is what drew two "+
				"IC lines almost touching", tc.name, got, pitch, box)
		}
		if got, want := tc.m.Height(), int32(tc.m.Lines())*tc.m.LineH(); got != want {
			t.Errorf("%s: block height = %d, want rows×pitch = %d (a box sized from this must fit what Draw stacks)", tc.name, got, want)
		}
	}

	// The animated-text raster is the third row-stacking surface (FX chat text) and
	// must agree, or a message gains/loses a leading the moment an effect tag is used.
	at := RasterizeAnimated(sys, font, str, []EffectSpan{{Start: 0, Len: 4, Effect: EffectShake}}, []sdl.Color{white}, wrapW, nil, 0)
	if at.lineH != pitch {
		t.Errorf("AnimatedText row advance = %d, want %d — FX text must not re-space the chatbox", at.lineH, pitch)
	}
}
