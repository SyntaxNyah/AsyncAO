package layout

import (
	"unicode/utf8"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	defaultLineHeight    = 1.25
	wrapCacheSize        = 4
	maxSharedTextEntries = 4096
	maxSharedWrapEntries = 4096
	maxSharedTextBytes   = 4096
	minSharedTextBytes   = 16
	maxSharedWrapLines   = 64
	sharedTextCacheClock = 1
)

type textMetric struct {
	font         style.FontKey
	lineHeight   style.Length
	whiteSpace   style.WhiteSpace
	textOverflow style.TextOverflow
}

type textStyleRun struct {
	start, end int32
	style      *style.Computed
}

type wrapCacheEntry struct {
	width  float32
	height float32
	lines  []Line
	used   uint64
	valid  bool
}

type textCache struct {
	text       string
	metric     textMetric
	spans      []TextSpan
	metrics    []textMetric
	runs       []textStyleRun
	wraps      [wrapCacheSize]wrapCacheEntry
	valid      bool
	generation uint64
	wrapClock  uint64
	advances   []float32
	offsets    []float32
	maxWidth   float32
	minWidth   float32
}

type sharedTextKey struct {
	text string
	font style.FontKey
}

type sharedWrapKey struct {
	text   string
	metric textMetric
	width  float32
}

type sharedTextEntry struct {
	key      sharedTextKey
	advances []float32
	offsets  []float32
	maxWidth float32
	minWidth float32
	used     uint64
}

type sharedWrapEntry struct {
	key    sharedWrapKey
	lines  []Line
	height float32
	used   uint64
}

type sharedTextCache struct {
	texts  []sharedTextEntry
	byText map[sharedTextKey]int
	wraps  []sharedWrapEntry
	byWrap map[sharedWrapKey]int
	clock  uint64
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

func resizeSlice[T any](values []T, size int) []T {
	var zero T
	for len(values) < size {
		values = append(values, zero)
	}
	return values[:size]
}

func (c *context) nextTextClock() uint64 {
	cache := &c.tree.text
	cache.clock++
	if cache.clock == 0 {
		for index := range cache.texts {
			cache.texts[index].used = 0
		}
		for index := range cache.wraps {
			cache.wraps[index].used = 0
		}
		cache.clock = sharedTextCacheClock
	}
	return cache.clock
}

func sharedTextEligible(b *Box) bool {
	return len(b.Text) >= minSharedTextBytes && len(b.Spans) == 0 && len(b.Text) <= maxSharedTextBytes
}

func (c *context) sharedText(b *Box) (*sharedTextEntry, bool) {
	if !sharedTextEligible(b) {
		return nil, false
	}
	cache := &c.tree.text
	key := sharedTextKey{text: b.Text, font: b.Style.Font}
	if index, ok := cache.byText[key]; ok {
		entry := &cache.texts[index]
		entry.used = c.nextTextClock()
		return entry, true
	}
	index := len(cache.texts)
	if index < maxSharedTextEntries {
		cache.texts = append(cache.texts, sharedTextEntry{})
	} else {
		index = 0
		for candidate := 1; candidate < len(cache.texts); candidate++ {
			if cache.texts[candidate].used < cache.texts[index].used {
				index = candidate
			}
		}
		delete(cache.byText, cache.texts[index].key)
	}
	if cache.byText == nil {
		cache.byText = make(map[sharedTextKey]int)
	}
	entry := &cache.texts[index]
	entry.key = key
	entry.advances = resizeSlice(entry.advances, len(b.Text))
	entry.offsets = resizeSlice(entry.offsets, len(b.Text)+1)
	entry.maxWidth = 0
	entry.offsets[0] = 0
	for pos := 0; pos < len(b.Text); {
		_, size := utf8.DecodeRuneInString(b.Text[pos:])
		advance := c.measureWidth(b.Style, b.Text[pos:pos+size])
		entry.advances[pos] = advance
		entry.maxWidth += advance
		pos += size
		entry.offsets[pos] = entry.maxWidth
	}
	entry.minWidth = minimumWordWidth(b.Text, entry.advances)
	entry.used = c.nextTextClock()
	cache.byText[key] = index
	return entry, true
}

func (c *context) cachedSharedWrap(b *Box, width float32) (float32, bool) {
	if !sharedTextEligible(b) {
		return 0, false
	}
	cache := &c.tree.text
	key := sharedWrapKey{text: b.Text, metric: metricOf(b.Style), width: width}
	index, ok := cache.byWrap[key]
	if !ok {
		return 0, false
	}
	entry := &cache.wraps[index]
	entry.used = c.nextTextClock()
	b.Lines = cloneLines(b.Lines, entry.lines)
	return entry.height, true
}

func (c *context) rememberSharedWrap(b *Box, width, height float32) {
	if !sharedTextEligible(b) || len(b.Lines) > maxSharedWrapLines {
		return
	}
	cache := &c.tree.text
	key := sharedWrapKey{text: b.Text, metric: metricOf(b.Style), width: width}
	if index, ok := cache.byWrap[key]; ok {
		entry := &cache.wraps[index]
		entry.lines = cloneLines(entry.lines, b.Lines)
		entry.height = height
		entry.used = c.nextTextClock()
		return
	}
	index := len(cache.wraps)
	if index < maxSharedWrapEntries {
		cache.wraps = append(cache.wraps, sharedWrapEntry{})
	} else {
		index = 0
		for candidate := 1; candidate < len(cache.wraps); candidate++ {
			if cache.wraps[candidate].used < cache.wraps[index].used {
				index = candidate
			}
		}
		delete(cache.byWrap, cache.wraps[index].key)
	}
	if cache.byWrap == nil {
		cache.byWrap = make(map[sharedWrapKey]int)
	}
	entry := &cache.wraps[index]
	entry.key = key
	entry.lines = cloneLines(entry.lines, b.Lines)
	entry.height = height
	entry.used = c.nextTextClock()
	cache.byWrap[key] = index
}

func (c *context) ensureText(b *Box) *textCache {
	cache := &b.scratch.text
	if cache.valid && cache.generation == c.generation {
		return cache
	}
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
		cache.generation = c.generation
		return cache
	}
	if shared, ok := c.sharedText(b); ok {
		cache.text = b.Text
		cache.metric = metric
		cache.spans = cache.spans[:0]
		cache.metrics = cache.metrics[:0]
		cache.valid = true
		cache.generation = c.generation
		for index := range cache.wraps {
			cache.wraps[index].valid = false
		}
		cache.wrapClock = 0
		cache.advances = resizeSlice(cache.advances, len(shared.advances))
		copy(cache.advances, shared.advances)
		cache.offsets = resizeSlice(cache.offsets, len(shared.offsets))
		copy(cache.offsets, shared.offsets)
		cache.runs = append(cache.runs[:0], textStyleRun{start: 0, end: int32(len(b.Text)), style: b.Style})
		cache.maxWidth = shared.maxWidth
		cache.minWidth = shared.minWidth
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
	cache.generation = c.generation
	for index := range cache.wraps {
		cache.wraps[index].valid = false
	}
	cache.wrapClock = 0
	cache.advances = resizeSlice(cache.advances, len(b.Text))
	cache.offsets = resizeSlice(cache.offsets, len(b.Text)+1)
	cache.runs = cache.runs[:0]
	cache.maxWidth = 0
	cache.offsets[0] = 0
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
		end := int32(pos + size)
		if len(cache.runs) > 0 && cache.runs[len(cache.runs)-1].style == fontStyle {
			cache.runs[len(cache.runs)-1].end = end
		} else {
			cache.runs = append(cache.runs, textStyleRun{start: int32(pos), end: end, style: fontStyle})
		}
		advance := c.measureWidth(fontStyle, b.Text[pos:pos+size])
		cache.advances[pos] = advance
		cache.maxWidth += advance
		pos += size
		cache.offsets[pos] = cache.maxWidth
	}
	cache.minWidth = minimumWordWidth(b.Text, cache.advances)
	return cache
}

func minimumWordWidth(text string, advances []float32) float32 {
	widest := float32(0)
	for pos := 0; pos < len(text); {
		for pos < len(text) && isTextSpace(text[pos]) {
			_, size := utf8.DecodeRuneInString(text[pos:])
			pos += size
		}
		width := float32(0)
		for pos < len(text) && !isTextSpace(text[pos]) {
			_, size := utf8.DecodeRuneInString(text[pos:])
			width += advances[pos]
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
	if height, ok := c.resolveLength(s.LineHeight, s.Font.Size, Rect{}, true, s.Font); ok {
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
		content = c.contentRect(index, b.Out, insets)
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
	cache := &b.scratch.text
	x := line.Out.X
	lineEnd := line.start + int32(len(line.Text))
	for _, run := range cache.runs {
		start := max(run.start, line.start)
		end := min(run.end, lineEnd)
		if start >= end {
			continue
		}
		width := textWidth(b, start, end)
		line.Runs = append(line.Runs, TextRun{
			Text: line.Text[start-line.start : end-line.start], Style: run.style,
			Out: Rect{X: x, Y: line.Out.Y, W: width, H: line.Height},
		})
		x += width
	}
	if line.Ellipsis {
		width := textWidth(b, line.start, line.start+int32(len(line.Text)))
		line.Runs = append(line.Runs, TextRun{
			Text: "…", Style: b.Style,
			Out: Rect{X: line.Out.X + width, Y: line.Out.Y, W: line.Width - width, H: line.Height},
		})
	}
}

func (c *context) wrapParagraph(b *Box, width float32) float32 {
	cache := c.ensureText(b)
	if height, ok := c.cachedSharedWrap(b, width); ok {
		return height
	}
	cache.wrapClock++
	hit := -1
	candidate := -1
	oldest := 0
	for index := range cache.wraps {
		entry := &cache.wraps[index]
		if entry.valid && entry.width == width {
			hit = index
			break
		}
		if !entry.valid && candidate < 0 {
			candidate = index
		}
		if entry.used < cache.wraps[oldest].used {
			oldest = index
		}
	}
	if hit >= 0 {
		entry := &cache.wraps[hit]
		entry.used = cache.wrapClock
		b.Lines = cloneLines(b.Lines, entry.lines)
		c.rememberSharedWrap(b, width, entry.height)
		return entry.height
	}
	if candidate < 0 {
		candidate = oldest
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
	entry := &cache.wraps[candidate]
	entry.width = width
	entry.height = height
	entry.used = cache.wrapClock
	entry.valid = true
	entry.lines = cloneLines(entry.lines, b.Lines)
	c.rememberSharedWrap(b, width, height)
	return height
}

func cloneLines(dst, source []Line) []Line {
	dst = dst[:0]
	for _, sourceLine := range source {
		if len(dst) == cap(dst) {
			dst = append(dst, Line{})
		} else {
			dst = dst[:len(dst)+1]
		}
		line := &dst[len(dst)-1]
		spans := line.Spans[:0]
		runs := line.Runs[:0]
		*line = sourceLine
		line.Spans = append(spans, sourceLine.Spans...)
		line.Runs = runs
	}
	return dst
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
	lineIndex := len(b.Lines)
	if lineIndex == cap(b.Lines) {
		b.Lines = append(b.Lines, Line{})
	} else {
		b.Lines = b.Lines[:lineIndex+1]
	}
	line := &b.Lines[lineIndex]
	line.Spans = line.Spans[:0]
	line.Runs = line.Runs[:0]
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
	offsets := b.scratch.text.offsets
	return offsets[end] - offsets[start]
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
