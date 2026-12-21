package text_test

import (
	"testing"

	"golang.org/x/image/font/gofont/goregular"

	"github.com/SyntaxNyah/AsyncAO/internal/text"
	"github.com/SyntaxNyah/AsyncAO/internal/text/texttest"
)

const measureSize = 18

// LineSpacing is the baseline-to-baseline step: the glyph box on a font without leading, the box plus the leading on
// one that has it, and never less than the box.
func TestLineSpacingIsTheBaselineToBaselineStep(t *testing.T) {
	s := texttest.New(t)
	plain := text.Style{Font: s.AddFont(goregular.TTF), Size: measureSize}
	leading := text.Style{Font: s.AddFont(texttest.LeadingFont(t)), Size: measureSize}
	p, l := s.Measure("", plain), s.Measure("", leading)
	if p.Height <= 0 || p.Ascent <= 0 || p.Ascent > p.Height {
		t.Fatalf("plain metrics are not a glyph box: %+v", p)
	}
	if p.LineSpacing != p.Height {
		t.Errorf("a font without leading: LineSpacing %v, want the glyph box %v", p.LineSpacing, p.Height)
	}
	if l.LineSpacing <= l.Height {
		t.Errorf("a font with leading: LineSpacing %v must exceed the glyph box %v", l.LineSpacing, l.Height)
	}
	wide, narrow := s.Measure("wide wide wide", plain), s.Measure("w", plain)
	if wide.Width <= narrow.Width || narrow.Width <= 0 {
		t.Errorf("widths do not grow with the text: %v vs %v", wide.Width, narrow.Width)
	}
}
