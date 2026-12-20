package layout

import "github.com/SyntaxNyah/AsyncAO/internal/uikit/style"

func (c *context) resolveFontRelative(unit style.Unit, value float32, font style.FontKey) (float32, bool) {
	if unit == style.Ch {
		width, _ := c.measurer.Measure(font, "0", -1)
		return value * width, width > 0
	}
	measurer, ok := c.measurer.(GlyphMeasurer)
	if !ok {
		return 0, false
	}
	_, height, ok := measurer.GlyphSize(font, "x")
	return value * height, ok && height > 0
}
