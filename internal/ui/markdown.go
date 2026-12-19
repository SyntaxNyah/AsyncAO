package ui

// Inline markdown for the What's New screen and the update window: **bold**, `code` and [text](link) become the
// chatbox's styled raster spans. Interim: like the chatbox it wraps by the regular weight's widths, and each block owns
// its textures, so only blocks on screen are rasterized.

import (
	"strings"
	"unicode/utf8"

	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

const (
	// markdownRasterMax bounds the block raster cache; each entry owns its textures, so a full cache is dropped whole.
	markdownRasterMax = 64
	markdownBold      = "**"
	markdownLinkMid   = "]("
	// markdownMaxHeading is the deepest heading level read; deeper "#" lines are paragraphs.
	markdownMaxHeading = 3
	// markdownParaGap is the space above a block that follows a blank line.
	markdownParaGap int32 = 8
	// markdownBulletGap separates consecutive bullets so wrapped ones read apart.
	markdownBulletGap int32 = 4
	// markdownBullet marks a bullet block; its text hangs indented past it.
	markdownBullet = "•"
	// markdownHeadingPad is added to the font height for a heading's line.
	markdownHeadingPad = 4
)

// Heading levels, as MarkdownBlock.Level.
const (
	MarkdownTitle   = 1
	MarkdownSection = 2
	MarkdownSub     = 3
)

// markdownKey names one rasterized block: the same source, colour, width and device scale give the same raster.
type markdownKey struct {
	source string
	color  sdl.Color
	wrapW  int32
	dev    int32
}

// parseInlineMarkdown returns line without its markup and the runs over the result's runes, bold where ** was open.
// Backticks are dropped and a link keeps only its text; a ** left open runs to the end of the line.
func parseInlineMarkdown(line string, col sdl.Color) (string, []render.ColorSpan) {
	var b strings.Builder
	var spans []render.ColorSpan
	bold, runLen := false, 0
	flush := func() {
		if runLen > 0 {
			spans = append(spans, render.ColorSpan{Len: runLen, Color: col, Bold: bold})
			runLen = 0
		}
	}
	for i := 0; i < len(line); {
		rest := line[i:]
		switch {
		case strings.HasPrefix(rest, markdownBold):
			flush()
			bold = !bold
			i += len(markdownBold)
		case rest[0] == '`':
			i++
		case rest[0] == '[' && linkEnd(rest) > 0:
			mid := strings.Index(rest, markdownLinkMid)
			text := rest[1:mid]
			b.WriteString(text)
			runLen += utf8.RuneCountInString(text)
			i += linkEnd(rest)
		default:
			r, size := utf8.DecodeRuneInString(rest)
			b.WriteRune(r)
			runLen++
			i += size
		}
	}
	flush()
	return b.String(), spans
}

// MarkdownBlock is one heading, bullet or paragraph of a markdown document; ParseMarkdown fills it and a caller may
// restyle it before drawing.
type MarkdownBlock struct {
	Level      int    // heading level, MarkdownTitle for "# "; 0 for a bullet or paragraph
	Text       string // a heading's text without markup, or a bullet's or paragraph's inline markdown
	Bullet     bool
	AfterBlank bool      // a blank line came before it
	Color      sdl.Color // ParseMarkdown's colour unless the caller restyles the block
	Gap        int32     // space above the block
	Bold       bool      // a heading draws bold
	// estW and estH remember the height estimate at one width, until the block is rasterized and its height is known.
	estW, estH int32
}

// ParseMarkdown splits doc into headings ("#" to "###"), bullets ("- " or "* ") and paragraphs, in col, with a gap above
// a block after a blank line and between bullets. A line that continues a bullet or paragraph is joined to it, so a
// hard-wrapped source reflows and ** spanning lines stays bold.
func ParseMarkdown(doc string, col sdl.Color) []MarkdownBlock {
	var out []MarkdownBlock
	blank := false
	for _, raw := range strings.Split(doc, "\n") {
		line := strings.TrimSpace(strings.TrimRight(raw, "\r"))
		if line == "" {
			blank = true
			continue
		}
		if level := markdownHeadingLevel(line); level > 0 {
			out = append(out, MarkdownBlock{Level: level, Text: plainMarkdown(strings.TrimSpace(line[level+1:])), AfterBlank: blank})
		} else if strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* ") {
			out = append(out, MarkdownBlock{Text: strings.TrimSpace(line[2:]), Bullet: true, AfterBlank: blank})
		} else if n := len(out); n > 0 && out[n-1].Level == 0 && !blank {
			out[n-1].Text += " " + line
		} else {
			out = append(out, MarkdownBlock{Text: line, AfterBlank: blank})
		}
		blank = false
	}
	for i := range out {
		out[i].Color = col
		switch {
		case out[i].AfterBlank:
			out[i].Gap = markdownParaGap
		case out[i].Bullet && i > 0 && out[i-1].Bullet:
			out[i].Gap = markdownBulletGap
		}
	}
	return out
}

// MarkdownHeight is the height blocks take at width w; a block not rasterized yet counts at its estimate.
func (c *Ctx) MarkdownHeight(blocks []MarkdownBlock, w int32) int32 {
	total := int32(0)
	for i := range blocks {
		total += blocks[i].Gap + c.markdownBlockHeight(&blocks[i], w)
	}
	return total
}

// DrawMarkdown draws blocks in r, scrolled up by scroll and clipped to r; only blocks on screen are rasterized.
func (c *Ctx) DrawMarkdown(blocks []MarkdownBlock, r sdl.Rect, scroll int32) {
	indent := c.TextWidth(markdownBullet + "  ")
	prev, had := c.pushClip(r)
	defer c.popClip(prev, had)
	y := r.Y - scroll
	for i := range blocks {
		b := &blocks[i]
		y += b.Gap
		if y > r.Y+r.H {
			return
		}
		h := c.markdownBlockHeight(b, r.W)
		if y+h > r.Y {
			switch {
			case b.Level > 0:
				c.LabelClippedFontWeight(c.font, r.X, y, r.W, b.Text, b.Color, b.Bold)
			case b.Bullet:
				c.Label(r.X, y, markdownBullet, b.Color)
				h = c.drawMarkdownText(r.X+indent, y, r.W-indent, b.Text, b.Color)
			default:
				h = c.drawMarkdownText(r.X, y, r.W, b.Text, b.Color)
			}
		}
		y += h
	}
}

// markdownBlockHeight is b's height at width w: one line for a heading, else its raster's or its remembered estimate.
func (c *Ctx) markdownBlockHeight(b *MarkdownBlock, w int32) int32 {
	if b.Level > 0 {
		return int32(c.font.Height()) + markdownHeadingPad
	}
	if b.Bullet {
		w -= c.TextWidth(markdownBullet + "  ")
	}
	if h, ok := c.markdownBuiltHeight(b.Text, b.Color, w); ok {
		return h
	}
	if b.estW != w {
		b.estW, b.estH = w, c.markdownEstimate(b.Text, w)
	}
	return b.estH
}

// markdownHeadingLevel is the level of a "# " to "### " heading line, 0 for any other line.
func markdownHeadingLevel(line string) int {
	for level := 1; level <= markdownMaxHeading; level++ {
		if strings.HasPrefix(line, strings.Repeat("#", level)+" ") {
			return level
		}
	}
	return 0
}

// linkEnd is the byte length of a [text](target) at the start of s, or 0 when s doesn't start with one.
func linkEnd(s string) int {
	mid := strings.Index(s, markdownLinkMid)
	if mid <= 0 {
		return 0
	}
	end := strings.IndexByte(s[mid:], ')')
	if end < 0 {
		return 0
	}
	return mid + end + 1
}

// plainMarkdown is line without its markup, for labels and width estimates.
func plainMarkdown(line string) string {
	text, _ := parseInlineMarkdown(line, sdl.Color{})
	return text
}

// markdownRaster is line rasterized at wrapW logical px with its bold runs, cached; nil when building fails.
func (c *Ctx) markdownRaster(line string, col sdl.Color, wrapW int32) *render.MessageRaster {
	key := markdownKey{source: line, color: col, wrapW: wrapW, dev: c.textDevPct}
	if m, ok := c.markdownCache[key]; ok {
		return m
	}
	text, spans := parseInlineMarkdown(line, col)
	var m *render.MessageRaster
	var err error
	if render.NeedsEmojiFallback(text) || !c.coversFace(c.font, text) {
		if c.emojiLoad != nil {
			c.emojiLoad()
		}
		m, err = render.RasterizeFallback(c.Ren, c.deviceCoverRunes(c.font, DefaultScalePct, []rune(text)),
			c.emojiDeviceFont(DefaultScalePct), text, spans, wrapW, c.textDevPct)
	} else {
		m, err = render.RasterizeStyled(c.Ren, c.deviceTextFont(c.font), text, spans, wrapW, c.textDevPct)
	}
	if err != nil {
		m = nil
	}
	if c.markdownCache == nil {
		c.markdownCache = make(map[markdownKey]*render.MessageRaster, markdownRasterMax)
	} else if len(c.markdownCache) >= markdownRasterMax {
		c.purgeMarkdownCache()
	}
	c.markdownCache[key] = m
	if m != nil {
		c.markdownLineH = m.LineH()
	}
	return m
}

// markdownHeight is the height line takes at wrapW: the raster's when it is built, else markdownEstimate.
func (c *Ctx) markdownHeight(line string, col sdl.Color, wrapW int32) int32 {
	if h, ok := c.markdownBuiltHeight(line, col, wrapW); ok {
		return h
	}
	return c.markdownEstimate(line, wrapW)
}

// markdownBuiltHeight is the height of line's raster at wrapW, when that raster is cached.
func (c *Ctx) markdownBuiltHeight(line string, col sdl.Color, wrapW int32) (int32, bool) {
	m, ok := c.markdownCache[markdownKey{source: line, color: col, wrapW: wrapW, dev: c.textDevPct}]
	if !ok || m == nil {
		return 0, false
	}
	return m.Height(), true
}

// markdownEstimate is line's height from the regular weight's wrap, before its raster exists; callers that lay out
// many blocks cache it per width.
func (c *Ctx) markdownEstimate(line string, wrapW int32) int32 {
	lineH := c.markdownLineH
	if lineH <= 0 && c.font != nil {
		lineH = int32(c.font.Height())
	}
	return int32(max(1, len(c.WrapText(plainMarkdown(line), wrapW, 0)))) * lineH
}

// drawMarkdownText draws line wrapped to wrapW at x, y and returns the height it took; plain text if rasterizing fails.
// Draw inside a pushClip so the raster re-asserts the clip in device pixels.
func (c *Ctx) drawMarkdownText(x, y, wrapW int32, line string, col sdl.Color) int32 {
	m := c.markdownRaster(line, col, wrapW)
	if m == nil {
		c.LabelClipped(x, y, wrapW, plainMarkdown(line), col)
		return c.markdownHeight(line, col, wrapW)
	}
	var clip *sdl.Rect
	if c.clipOn {
		clip = &c.clipRect
	}
	m.DrawScaled(c.Ren, m.TotalRunes(), x, y, c.RenderScalePct(), clip)
	return m.Height()
}

// purgeMarkdownCache destroys every cached block raster; render thread only.
func (c *Ctx) purgeMarkdownCache() {
	for k, m := range c.markdownCache {
		if m != nil {
			m.Destroy()
		}
		delete(c.markdownCache, k)
	}
}
