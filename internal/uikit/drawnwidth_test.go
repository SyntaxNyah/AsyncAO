package uikit

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/helper/value"
)

// TestDrawnTextWidthIsTheRasterWidth: at a fractional UI scale, where the logical and device faces round apart,
// DrawnTextWidth is the width of the texture the label draw blits, to the pixel.
func TestDrawnTextWidthIsTheRasterWidth(t *testing.T) {
	const (
		scalePct = 125
		line     = "You may present your evidence to the court whenever you feel it necessary, and you may use it in any area you see fit."
	)
	ren, cleanup := newCaptureHarness(t)
	defer cleanup()
	c, err := NewCtx(ren, nil)
	if err != nil {
		t.Skipf("kit unavailable: %v", err)
	}
	defer c.Destroy()
	c.SetUIScale(scalePct)
	runes := []rune(line)
	for _, n := range []int{len(runes) / 2, len(runes)} {
		tex, ok := c.textTextureBold(string(runes[:n]), ColText, c.font, false)
		if !ok {
			t.Fatalf("the %d-rune prefix did not rasterize", n)
		}
		if got, want := c.DrawnTextWidth(c.font, string(runes[:n]), false), tex.logicalW(); value.Abs(got-want) > 1 {
			t.Errorf("DrawnTextWidth of a %d-rune prefix = %d, the drawn texture is %d px (±1)", n, got, want)
		}
	}
}
