package uikit

import (
	"github.com/SyntaxNyah/AsyncAO/internal/text/texttest"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/helper/value"
)

// TestDrawnTextWidthIsTheRasterWidth: at a fractional UI scale, where the logical and device faces round apart,
// Text.DrawnWidth is the width of the texture the label draw blits, to the pixel.
func TestDrawnTextWidthIsTheRasterWidth(t *testing.T) {
	const (
		scalePct = 125
		line     = "You may present your evidence to the court whenever you feel it necessary, and you may use it in any area you see fit."
	)
	ren, cleanup := newCaptureHarness(t)
	defer cleanup()
	c, err := NewCtx(ren, nil, texttest.New(t))
	if err != nil {
		t.Skipf("kit unavailable: %v", err)
	}
	defer c.Destroy()
	c.Scale.SetUI(scalePct)
	runes := []rune(line)
	for _, n := range []int{len(runes) / 2, len(runes)} {
		tex, ok := c.Text.textTextureBold(string(runes[:n]), ColText, c.Fonts.font, false)
		if !ok {
			t.Fatalf("the %d-rune prefix did not rasterize", n)
		}
		if got, want := c.Text.DrawnWidth(c.Fonts.font, string(runes[:n]), false), tex.logicalW(); value.Abs(got-want) > 1 {
			t.Errorf("DrawnTextWidth of a %d-rune prefix = %d, the drawn texture is %d px (±1)", n, got, want)
		}
	}
}
