package layout

import (
	"unicode/utf8"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const defaultLineHeight = 1.25

type textMetric struct {
	font         style.FontKey
	lineHeight   style.Length
	whiteSpace   style.WhiteSpace
	textOverflow style.TextOverflow
}

type textCache struct {
	text       string
	metric     textMetric
	spans      []TextSpan
	metrics    []textMetric
	valid      bool
	advances   []float32
	maxWidth   float32
	minWidth   float32
	wrapValid  bool
	wrapWidth  float32
	wrapHeight float32
}

func metricOf(s *style.Computed) textMetric {
	if s == nil {
		return textMetric{}
	}
	return textMetric{
		font: s.Font, lineHeight: s.LineHeight,
		whiteSpace: s.WhiteSpace, textOverflow: s.TextOverflow,
	}
}

func sameMetric(a, b textMetric) bool { return a == b }

func (c *context) ensureText(b *Box) *textCache {
	cache := &b.scratch.text
	metric := metricOf(b.Style)
	valid := cache.valid && cache.text == b.Text && sameMetric(cache.metric, metric) && len(cache.spans) == len(b.Spans)
	if valid {
		for index, span := range b.Spans {
			old := cache.spans[index]
			if old.Start != span.Start || old.End != span.End || old.Style != span.Style ||
				!sameMetric(cache.metrics[index], metricOf(span.Style)) {
				valid = false
				break
			}
		}
	}
	if valid {
		return cache
	}
	cache.text = b.Text
	cache.metric = metric
	cache.spans = append(cache.spans[:0], b.Spans...)
	cache.metrics = cache.metrics[:0]
	for _, span := range b.Spans {
		cache.metrics = append(cache.metrics, metricOf(span.Style))
	}
	cache.valid = true
	cache.wrapValid = false
	cache.advances = cache.advances[:0]
	for len(cache.advances) < len(b.Text) {
		cache.advances = append(cache.advances, 0)
	}
	cache.advances = cache.advances[:len(b.Text)]
	for index := range cache.advances {
		cache.advances[index] = 0
	}
	cache.maxWidth = 0
	spanIndex := 0
	for pos := 0; pos < len(b.Text); {
		for spanIndex < len(b.Spans) && int(b.Spans[spanIndex].End) <= pos {
			spanIndex++
		}
		fontStyle := b.Style
		if spanIndex < len(b.Spans) && int(b.Spans[spanIndex].Start) <= pos && pos < int(b.Spans[spanIndex].End) {
			fontStyle = b.Spans[spanIndex].Style
		}
		_, size := utf8.DecodeRuneInString(b.Text[pos:])
		advance := c.measureWidth(fontStyle, b.Text[pos:pos+size])
		cache.advances[pos] = advance
		cache.maxWidth += advance
		pos += size
	}
	cache.minWidth = minimumWordWidth(b, cache)
	return cache
}

func minimumWordWidth(b *Box, cache *textCache) float32 {
	widest := float32(0)
	for pos := 0; pos < len(b.Text); {
		for pos < len(b.Text) && isTextSpace(b.Text[pos]) {
			_, size := utf8.DecodeRuneInString(b.Text[pos:])
			pos += size
		}
		width := float32(0)
		for pos < len(b.Text) && !isTextSpace(b.Text[pos]) {
			_, size := utf8.DecodeRuneInString(b.Text[pos:])
			width += cache.advances[pos]
			pos += size
		}
		widest = max(widest, width)
	}
	return widest
}

func (c *context) measureWidth(s *style.Computed, text string) float32 {
	if c.measurer == nil || s == nil || text == "" {
		return 0
	}
	width, _ := c.measurer.Measure(s.Font, text, unwrappedWidth)
	return width
}

func (c *context) lineHeight(s *style.Computed) float32 {
	if s == nil {
		return 0
	}
	if height, ok := c.resolveLength(s.LineHeight, s.Font.Size, Rect{}, true, s.Font.Size); ok {
		return height
	}
	if c.measurer != nil {
		return c.measurer.LineHeight(s.Font)
	}
	fontSize := s.Font.Size
	if fontSize <= 0 {
		fontSize = defaultRootFontSize
	}
	return fontSize * defaultLineHeight
}

func (c *context) paragraphIntrinsic(b *Box, along axis, minimum bool) float32 {
	cache := c.ensureText(b)
	if along == horizontal {
		if minimum {
			return cache.minWidth
		}
		return cache.maxWidth
	}
	return c.rangeLineHeight(b, 0, int32(len(b.Text)))
}

func (c *context) rangeLineHeight(b *Box, start, end int32) float32 {
	if start >= end {
		return c.lineHeight(b.Style)
	}
	height := float32(0)
	spanIndex := 0
	for pos := start; pos < end; {
		for spanIndex < len(b.Spans) && b.Spans[spanIndex].End <= pos {
			spanIndex++
		}
		fontStyle := b.Style
		next := end
		if spanIndex < len(b.Spans) {
			span := b.Spans[spanIndex]
			if span.Start <= pos && pos < span.End {
				fontStyle = span.Style
				next = min(end, span.End)
			} else if span.Start > pos {
				next = min(end, span.Start)
			}
		}
		height = max(height, c.lineHeight(fontStyle))
		pos = next
	}
	return height
}

func (c *context) layoutParagraph(index int32, content Rect, autoHeight bool, insets boxInsets) {
	b := &c.tree.Boxes[index]
	textHeight := c.wrapParagraph(b, content.W)
	if autoHeight {
		b.Out.H = textHeight + insets.vertical()
		content = contentRect(b.Out, insets)
	}
	c.positionParagraph(b, content)
	width := content.W
	for _, line := range b.Lines {
		width = max(width, line.Width)
	}
	b.ScrollSize = Point{X: width, Y: max(content.H, textHeight)}
}

func (c *context) positionParagraph(b *Box, content Rect) {
	y := content.Y
	for lineIndex := range b.Lines {
		line := &b.Lines[lineIndex]
		x := content.X
		switch b.Style.TextAlign {
		case style.TextAlignCenter:
			x += max(0, (content.W-line.Width)/2)
		case style.TextAlignRight:
			x += max(0, content.W-line.Width)
		}
		line.Out = Rect{X: x, Y: y, W: line.Width, H: line.Height}
		c.positionRuns(b, line)
		y += line.Height
	}
}

func (c *context) positionRuns(b *Box, line *Line) {
	line.Runs = line.Runs[:0]
	x := line.Out.X
	for pos := 0; pos < len(line.Text); {
		absolute := line.start + int32(pos)
		runStyle := paragraphStyleAt(b, absolute)
		end := pos
		for end < len(line.Text) {
			_, size := utf8.DecodeRuneInString(line.Text[end:])
			next := end + size
			if paragraphStyleAt(b, line.start+int32(next)) != runStyle {
				break
			}
			end = next
		}
		if end == pos {
			_, size := utf8.DecodeRuneInString(line.Text[pos:])
			end = pos + size
		}
		width := textWidth(b, line.start+int32(pos), line.start+int32(end))
		line.Runs = append(line.Runs, TextRun{
			Text: line.Text[pos:end], Style: runStyle,
			Out: Rect{X: x, Y: line.Out.Y, W: width, H: line.Height},
		})
		x += width
		pos = end
	}
	if line.Ellipsis {
		width := textWidth(b, line.start, line.start+int32(len(line.Text)))
		line.Runs = append(line.Runs, TextRun{
			Text: "…", Style: b.Style,
			Out: Rect{X: line.Out.X + width, Y: line.Out.Y, W: line.Width - width, H: line.Height},
		})
	}
}

func paragraphStyleAt(b *Box, pos int32) *style.Computed {
	for _, span := range b.Spans {
		if span.Start <= pos && pos < span.End {
			return span.Style
		}
	}
	return b.Style
}

func (c *context) wrapParagraph(b *Box, width float32) float32 {
	cache := c.ensureText(b)
	if cache.wrapValid && cache.wrapWidth == width {
		return cache.wrapHeight
	}
	b.Lines = b.Lines[:0]
	nowrap := b.Style.WhiteSpace == style.WhiteSpaceNowrap
	if nowrap || width <= 0 {
		c.appendLine(b, 0, int32(len(b.Text)))
		if b.Style.TextOverflow == style.TextOverflowEllipsis && len(b.Lines) == 1 && b.Lines[0].Width > width {
			c.ellipsize(b, 0, width)
		}
	} else {
		c.wrapLines(b, cache, width)
	}
	height := float32(0)
	for _, line := range b.Lines {
		height += line.Height
	}
	cache.wrapWidth = width
	cache.wrapHeight = height
	cache.wrapValid = true
	return height
}

func (c *context) wrapLines(b *Box, cache *textCache, width float32) {
	lineStart := 0
	pos := 0
	lineWidth := float32(0)
	lastSpace := -1
	for pos < len(b.Text) {
		_, size := utf8.DecodeRuneInString(b.Text[pos:])
		if isTextSpace(b.Text[pos]) {
			lastSpace = pos
		}
		nextWidth := lineWidth + cache.advances[pos]
		if nextWidth > width {
			if lastSpace >= lineStart {
				c.appendLine(b, int32(lineStart), int32(lastSpace))
				lineStart = skipTextSpaces(b.Text, lastSpace)
				pos = lineStart
				lineWidth = 0
				lastSpace = -1
				continue
			}
			if pos > lineStart {
				c.appendLine(b, int32(lineStart), int32(pos))
				lineStart = pos
				lineWidth = 0
				lastSpace = -1
				continue
			}
		}
		lineWidth = nextWidth
		pos += size
	}
	if lineStart < len(b.Text) {
		c.appendLine(b, int32(lineStart), int32(len(b.Text)))
	}
}

func (c *context) appendLine(b *Box, start, end int32) *Line {
	for start < end && isTextSpace(b.Text[start]) {
		_, size := utf8.DecodeRuneInString(b.Text[start:])
		start += int32(size)
	}
	for end > start && isTextSpace(b.Text[end-1]) {
		end--
	}
	b.Lines = append(b.Lines, Line{})
	line := &b.Lines[len(b.Lines)-1]
	line.Spans = line.Spans[:0]
	line.Text = b.Text[start:end]
	line.Width = textWidth(b, start, end)
	line.Height = c.rangeLineHeight(b, start, end)
	line.Ellipsis = false
	line.start = start
	for _, span := range b.Spans {
		if span.End <= start || span.Start >= end {
			continue
		}
		line.Spans = append(line.Spans, TextSpan{
			Start: max(span.Start, start) - start,
			End:   min(span.End, end) - start,
			Style: span.Style,
		})
	}
	return line
}

func textWidth(b *Box, start, end int32) float32 {
	cache := &b.scratch.text
	width := float32(0)
	for pos := start; pos < end; {
		_, size := utf8.DecodeRuneInString(b.Text[pos:end])
		width += cache.advances[pos]
		pos += int32(size)
	}
	return width
}

func (c *context) ellipsize(b *Box, lineIndex int, width float32) {
	line := &b.Lines[lineIndex]
	cache := &b.scratch.text
	ellipsisWidth := c.measureWidth(b.Style, "…")
	pos := 0
	lineWidth := float32(0)
	for pos < len(line.Text) {
		_, size := utf8.DecodeRuneInString(line.Text[pos:])
		advance := cache.advances[int(line.start)+pos]
		if lineWidth+advance+ellipsisWidth > width {
			break
		}
		lineWidth += advance
		pos += size
	}
	line.Text = line.Text[:pos]
	line.Width = lineWidth + ellipsisWidth
	line.Ellipsis = true
	spans := line.Spans[:0]
	for _, span := range line.Spans {
		if span.Start >= int32(pos) {
			continue
		}
		span.End = min(span.End, int32(pos))
		spans = append(spans, span)
	}
	line.Spans = spans
}

func isTextSpace(b byte) bool {
	switch b {
	case ' ', '\t', '\n', '\r', '\f':
		return true
	default:
		return false
	}
}

func skipTextSpaces(text string, pos int) int {
	for pos < len(text) && isTextSpace(text[pos]) {
		_, size := utf8.DecodeRuneInString(text[pos:])
		pos += size
	}
	return pos
}
