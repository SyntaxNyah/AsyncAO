package layout

import (
	"unicode/utf8"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

// TextSizeUnchanged reports whether cached text has the same layout size after a change.
func TextSizeUnchanged(t *Tree, index int32, before, after string, m TextMeasurer) bool {
	if t == nil || index < 0 || int(index) >= len(t.Boxes) || before == "" || after == "" || m == nil {
		return false
	}
	b := &t.Boxes[index]
	cache := &b.scratch.text
	if b.Style == nil || !cache.valid || cache.text != before || cache.metric != metricOf(b.Style) ||
		len(b.Lines) == 0 || b.Style.TextOverflow == style.TextOverflowEllipsis {
		return false
	}
	for _, span := range b.Spans {
		if metricOf(span.Style) != cache.metric {
			return false
		}
	}
	c := context{tree: t, measurer: m, viewport: t.viewport, rootFont: t.rootFont}
	maxWidth, minWidth := measureTextSize(&c, b, after)
	if maxWidth != cache.maxWidth || minWidth != cache.minWidth {
		return false
	}
	oldHeight := float32(0)
	for _, line := range b.Lines {
		oldHeight += line.Height
	}
	newHeight, newLines := measureWrappedTextSize(&c, b, after, b.Content.W)
	return newLines == len(b.Lines) && newHeight == oldHeight
}

func measureWrappedTextSize(c *context, b *Box, text string, width float32) (float32, int) {
	lineHeight := c.lineHeight(b.Style)
	if b.Style.WhiteSpace == style.WhiteSpaceNowrap || width <= 0 {
		return lineHeight, 1
	}
	lineStart := 0
	pos := 0
	lineWidth := float32(0)
	lastSpace := -1
	lines := 0
	for pos < len(text) {
		_, size := utf8.DecodeRuneInString(text[pos:])
		if isTextSpace(text[pos]) {
			lastSpace = pos
		}
		nextWidth := lineWidth + c.measureWidth(b.Style, text[pos:pos+size])
		if nextWidth > width {
			if lastSpace >= lineStart {
				lines++
				lineStart = skipTextSpaces(text, lastSpace)
				pos = lineStart
				lineWidth = 0
				lastSpace = -1
				continue
			}
			if pos > lineStart {
				lines++
				lineStart = pos
				pos = lineStart
				lineWidth = 0
				lastSpace = -1
				continue
			}
		}
		lineWidth = nextWidth
		pos += size
	}
	if lineStart < len(text) {
		lines++
	}
	return float32(lines) * lineHeight, lines
}

func measureTextSize(c *context, b *Box, text string) (maxWidth, minWidth float32) {
	wordWidth := float32(0)
	for pos := 0; pos < len(text); {
		_, size := utf8.DecodeRuneInString(text[pos:])
		advance := c.measureWidth(b.Style, text[pos:pos+size])
		maxWidth += advance
		if isTextSpace(text[pos]) {
			minWidth = max(minWidth, wordWidth)
			wordWidth = 0
		} else {
			wordWidth += advance
		}
		pos += size
	}
	return maxWidth, max(minWidth, wordWidth)
}
