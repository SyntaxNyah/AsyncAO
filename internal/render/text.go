package render

import (
	"errors"
	"math"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/text"
)

// AO chat text colors (TEXT_COLOR field), AO2-Client palette.
//
//nolint:mnd // the AO2 palette, a named data table (rule 9)
var textColors = []sdl.Color{
	{R: 255, G: 255, B: 255, A: 255}, // 0 white
	{R: 0, G: 255, B: 0, A: 255},     // 1 green
	{R: 255, G: 0, B: 0, A: 255},     // 2 red
	{R: 255, G: 165, B: 0, A: 255},   // 3 orange
	{R: 45, G: 150, B: 255, A: 255},  // 4 blue
	{R: 255, G: 255, B: 0, A: 255},   // 5 yellow
	{R: 255, G: 192, B: 203, A: 255}, // 6 pink (legacy)
	{R: 0, G: 255, B: 255, A: 255},   // 7 cyan
	{R: 192, G: 192, B: 192, A: 255}, // 8 gray
}

// TextColorCount is the number of AO chat colors; MS text_color wire values are 0..N-1.
var TextColorCount = len(textColors)

// DefaultDevScale is 100 = no upscaling; exports pin to it so the UI scale can't leak into export resolution.
const DefaultDevScale int32 = 100

// logicalFromDevice converts a device-pixel metric to logical px, as fonts open at pt*(devScale/100).
func logicalFromDevice(device, devScale int32) int32 {
	if devScale <= 0 || devScale == DefaultDevScale {
		return device
	}
	return (device*DefaultDevScale + devScale/2) / devScale
}

// LogicalFromDevice exposes the rounding rule so the ui package can check its copy agrees; no draw path uses it.
func LogicalFromDevice(device, devScale int32) int32 { return logicalFromDevice(device, devScale) }

// deviceFromLogicalAt is the inverse of logicalFromDevice.
func deviceFromLogicalAt(v, devScale int32) int32 {
	if devScale <= 0 || devScale == DefaultDevScale {
		return v
	}
	return (v*devScale + DefaultDevScale/2) / DefaultDevScale
}

// DeviceFromLogicalAt exposes the rounding rule so the ui package can check its copy agrees; no draw path uses it.
func DeviceFromLogicalAt(v, devScale int32) int32 { return deviceFromLogicalAt(v, devScale) }

// deviceExactAt reports whether a texture at devScale draws device-exact at renderPct; both are percents.
func deviceExactAt(renderPct, devScale int32) bool {
	return renderPct > 0 && renderPct != DefaultDevScale && renderPct == devScale
}

// TextColor maps an AO color index to RGBA, white when out of range.
func TextColor(index int) sdl.Color {
	if index < 0 || index >= len(textColors) {
		return textColors[0]
	}
	return textColors[index]
}

// textColorNames parallels textColors, as AO2-Client's set_text_color_dropdown lists names.
var textColorNames = []string{
	"White", "Green", "Red", "Orange", "Blue", "Yellow", "Pink", "Cyan", "Gray",
}

// TextColorNames returns the dropdown options; callers must treat them as read-only.
func TextColorNames() []string { return textColorNames }

// ExtColor is an AsyncAO colour sent as \c<Code> markup: MS text_color must stay 0..8 or strict clients drop it.
// Codes avoid r/b/i, c and digits 0..8, and must match courtroom.ExtColorCodes.
type ExtColor struct {
	Name  string
	Code  byte      // inline letter: \c<Code>
	Color sdl.Color // exact render color
	Wire  int       // nearest standard palette index (0..8) for non-AsyncAO clients
}

//nolint:mnd // a named colour table (rule 9)
var extColors = []ExtColor{
	{"Purple", 'p', sdl.Color{R: 150, G: 90, B: 245, A: 255}, 4},
	{"Magenta", 'm', sdl.Color{R: 255, G: 70, B: 230, A: 255}, 6},
	{"Teal", 't', sdl.Color{R: 40, G: 200, B: 190, A: 255}, 7},
	{"Lime", 'l', sdl.Color{R: 170, G: 240, B: 70, A: 255}, 1},
	{"Gold", 'g', sdl.Color{R: 255, G: 200, B: 40, A: 255}, 5},
	{"Coral", 'o', sdl.Color{R: 255, G: 120, B: 90, A: 255}, 3},
	{"Sky", 'k', sdl.Color{R: 110, G: 200, B: 255, A: 255}, 4},
	{"Lavender", 'v', sdl.Color{R: 205, G: 170, B: 255, A: 255}, 4},
}

// ExtColorCount and ExtColorAt expose the extended palette (read-only).
func ExtColorCount() int        { return len(extColors) }
func ExtColorAt(i int) ExtColor { return extColors[i] }

// ExtColorByCode resolves an inline \c<code> letter; ok is false for an unknown code.
func ExtColorByCode(code byte) (sdl.Color, bool) {
	for i := range extColors {
		if extColors[i].Code == code {
			return extColors[i].Color, true
		}
	}
	return textColors[0], false
}

// NearestTextColorIndex maps RGB to the closest AO palette index, as MS text_color must stay 0..8.
func NearestTextColorIndex(r, g, b uint8) int {
	best, bestD := 0, math.MaxInt
	for i := range textColors {
		dr := int(textColors[i].R) - int(r)
		dg := int(textColors[i].G) - int(g)
		db := int(textColors[i].B) - int(b)
		if d := dr*dr + dg*dg + db*db; d < bestD {
			best, bestD = i, d
		}
	}
	return best
}

// rasterLine is one wrapped line: its glyph run, drawn in one colour. The run's advances give the reveal and the caret.
type rasterLine struct {
	run   *text.Run
	color sdl.Color
	w     int32
	runes int
}

// advance is the width of the line's first n runes.
func (l *rasterLine) advance(n int) int32 {
	if l.run == nil {
		return 0
	}
	return l.run.Advance(n)
}

// rasterSpan is one same-colour, same-face stretch of a line: its run and x offset.
type rasterSpan struct {
	run     *text.Run
	color   sdl.Color
	w       int32
	runes   int
	xOffset int32
	yOff    int32 // baseline offset within the line (0 for same-font color spans; >0 aligns a shorter-ascent font in the emoji fallback)
}

func (s *rasterSpan) advance(n int) int32 {
	if s.run == nil {
		return 0
	}
	return s.run.Advance(n)
}

// MessageRaster is a message laid out once as glyph runs; Draw reveals by rune count without allocating. One of lines
// or styled.
type MessageRaster struct {
	sys    *text.System
	lines  []rasterLine
	styled [][]rasterSpan // nil unless this is a multi-color message
	lineH  int32
	text   string
	// lineRanges[i] is line i's [start,end) source-rune range; wrap-dropped separators sit between ranges.
	lineRanges []lineRange
	// centerOff[i] centres line i (webAO's "~~" prefix); nil = left-aligned. Set once, by Center.
	centerOff []int32
	// devScale is the device font scale; runs are device-sized, while selection metrics use logical px.
	devScale int32
	// glyphTop and glyphH are the first line's glyph box (ascent to descent) in device rows; glyphH 0 is the whole line.
	glyphTop, glyphH int32
	cgoClip          sdl.Rect // scratch for the device-exact clip re-assert (&local would escape through cgo)
}

// Center aligns lines to the centre of alignW (webAO "~~"); call once after rasterizing.
func (m *MessageRaster) Center(alignW int32) {
	// Line widths are device px, so the centring column must be too.
	if m.devScale > 0 && m.devScale != DefaultDevScale {
		alignW = alignW * m.devScale / DefaultDevScale
	}
	off := func(lineW int32) int32 {
		if d := (alignW - lineW) / 2; d > 0 {
			return d
		}
		return 0
	}
	if m.styled != nil {
		m.centerOff = make([]int32, len(m.styled))
		for i, spans := range m.styled {
			if n := len(spans); n > 0 {
				last := spans[n-1]
				m.centerOff[i] = off(last.xOffset + last.w) // spans tile L→R: last's right edge = line width
			}
		}
		return
	}
	m.centerOff = make([]int32, len(m.lines))
	for i := range m.lines {
		m.centerOff[i] = off(m.lines[i].w)
	}
}

func (m *MessageRaster) lineOffset(i int) int32 {
	if i < len(m.centerOff) {
		return m.centerOff[i]
	}
	return 0
}

// lineSpacing is face's row advance in device pixels; 0 for a face the text system does not know.
func lineSpacing(sys *text.System, face text.Style) int32 {
	return int32(sys.Measure("", face).LineSpacing)
}

// faceAscent is face's ascent in device pixels.
func faceAscent(sys *text.System, face text.Style) int32 {
	return int32(sys.Measure("", face).Ascent)
}

var errNoRun = errors.New("render: text did not shape")

// segment is a maximal stretch of runes shaped in one face.
type segment struct {
	start, end int
	run        *text.Run
}

// measurer is the widths of a whole text under per-rune faces, for wrapping.
type measurer struct{ segs []segment }

// measureRunes shapes each same-face stretch of runes once; a stretch whose face is unknown measures nothing.
func measureRunes(sys *text.System, faces []text.Style, runes []rune) *measurer {
	m := &measurer{}
	for i := 0; i < len(runes); {
		j := i + 1
		for j < len(runes) && faces[j] == faces[i] {
			j++
		}
		m.segs = append(m.segs, segment{start: i, end: j, run: sys.Shape(string(runes[i:j]), faces[i])})
		i = j
	}
	return m
}

// width is the width of runes[lo:hi]: each face's stretch measured in its own face, as a bold run is wider.
func (m *measurer) width(lo, hi int) int32 {
	var w int32
	for _, s := range m.segs {
		from, to := max(lo, s.start), min(hi, s.end)
		if to > from && s.run != nil {
			w += s.run.Advance(to-s.start) - s.run.Advance(from-s.start)
		}
	}
	return w
}

// sameFace is face repeated n times, for the per-rune wrap.
func sameFace(face text.Style, n int) []text.Style {
	faces := make([]text.Style, n)
	for i := range faces {
		faces[i] = face
	}
	return faces
}

// Rasterize lays text out wrapped to wrapW logical px in a face opened at devScale; once per message.
func Rasterize(sys *text.System, face text.Style, str string, wrapW int32, color sdl.Color, devScale int32) (*MessageRaster, error) {
	if devScale <= 0 {
		devScale = DefaultDevScale
	}
	wrapW = wrapW * devScale / DefaultDevScale // measure the wrap against the DEVICE glyphs
	m := &MessageRaster{sys: sys, text: str, lineH: lineSpacing(sys, face), devScale: devScale}
	if strings.TrimSpace(str) == "" {
		return m, nil
	}
	runes := []rune(str)
	for _, lr := range wrapMeasured(measureRunes(sys, sameFace(face, len(runes)), runes).width, runes, wrapW) {
		rl, err := rasterizeLine(sys, face, string(runes[lr.start:lr.end]), color)
		if err != nil {
			return nil, err
		}
		m.lines = append(m.lines, rl)
		m.lineRanges = append(m.lineRanges, lr)
	}
	return m, nil
}

// LabelRaster lays out a one-line label in face, drawn whole. Its glyph box is the face's height from the top row.
func LabelRaster(sys *text.System, face text.Style, str string, color sdl.Color, devScale int32) (*MessageRaster, error) {
	if devScale <= 0 {
		devScale = DefaultDevScale
	}
	rl, err := rasterizeLine(sys, face, str, color)
	if err != nil {
		return nil, err
	}
	height := int32(sys.Measure("", face).Height)
	m := &MessageRaster{sys: sys, text: str, lineH: height, devScale: devScale, glyphH: height}
	m.lines = []rasterLine{rl}
	m.lineRanges = []lineRange{{start: 0, end: rl.runes}}
	return m, nil
}

func rasterizeLine(sys *text.System, face text.Style, line string, color sdl.Color) (rasterLine, error) {
	if line == "" {
		return rasterLine{color: color}, nil
	}
	run := sys.Shape(line, face)
	if run == nil {
		return rasterLine{}, errNoRun
	}
	return rasterLine{run: run, color: color, w: int32(run.Metrics().Width), runes: run.Runes()}, nil
}

// ColorSpan styles Len consecutive runes with resolved colours; spans partition the text in order.
type ColorSpan struct {
	Len    int
	Color  sdl.Color
	Bold   bool
	Italic bool
}

// perRuneColors flattens spans to one colour, weight and slant per rune, repeating the last for a short partition.
func perRuneColors(runes []rune, spans []ColorSpan) []ColorSpan {
	out := make([]ColorSpan, len(runes))
	i := 0
	for _, sp := range spans {
		for k := 0; k < sp.Len && i < len(runes); k++ {
			out[i] = ColorSpan{Len: 1, Color: sp.Color, Bold: sp.Bold, Italic: sp.Italic}
			i++
		}
	}
	tail := ColorSpan{Len: 1, Color: glyphWhite}
	if len(spans) > 0 {
		s := spans[len(spans)-1]
		tail = ColorSpan{Len: 1, Color: s.Color, Bold: s.Bold, Italic: s.Italic}
	}
	for ; i < len(runes); i++ {
		out[i] = tail
	}
	return out
}

// styledFaces applies each rune's weight and slant to its face.
func styledFaces(faces []text.Style, styles []ColorSpan) []text.Style {
	out := make([]text.Style, len(faces))
	for i, f := range faces {
		f.Bold, f.Italic = styles[i].Bold, styles[i].Italic
		out[i] = f
	}
	return out
}

type lineRange struct{ start, end int }

// RasterizeStyled lays out a multi-colour message in one face, one run per same-colour stretch; once per message.
func RasterizeStyled(sys *text.System, face text.Style, str string, spans []ColorSpan, wrapW int32, devScale int32) (*MessageRaster, error) {
	if devScale <= 0 {
		devScale = DefaultDevScale
	}
	runes := []rune(str)
	if len(runes) == 0 {
		return &MessageRaster{sys: sys, text: str, lineH: lineSpacing(sys, face), styled: [][]rasterSpan{}, devScale: devScale}, nil
	}
	return rasterizeRuns(sys, str, runes, sameFace(face, len(runes)), spans, wrapW, devScale)
}

// rasterizeRuns is the shared builder of the styled and the mixed-face messages: wrapped lines of spans, a new span at
// each change of face or colour. faces has one entry per rune.
func rasterizeRuns(sys *text.System, str string, runes []rune, faces []text.Style, spans []ColorSpan, wrapW, devScale int32) (*MessageRaster, error) {
	wrapW = wrapW * devScale / DefaultDevScale // measure the wrap against the DEVICE glyphs (see Rasterize)
	styles := perRuneColors(runes, spans)
	faces = styledFaces(faces, styles)
	// Height and ascent over the faces used, as a CJK or emoji face is taller than the embedded one.
	var lineH, ascent int32
	for i, f := range faces {
		if i > 0 && f == faces[i-1] {
			continue
		}
		lineH = max(lineH, lineSpacing(sys, f))
		ascent = max(ascent, faceAscent(sys, f))
	}
	m := &MessageRaster{sys: sys, text: str, lineH: lineH, styled: [][]rasterSpan{}, devScale: devScale}
	for _, lr := range wrapMeasured(measureRunes(sys, faces, runes).width, runes, wrapW) {
		line, err := rasterizeSpans(sys, runes[lr.start:lr.end], faces[lr.start:lr.end], styles[lr.start:lr.end], ascent)
		if err != nil {
			return nil, err
		}
		m.styled = append(m.styled, line)
		m.lineRanges = append(m.lineRanges, lr)
	}
	return m, nil
}

// rasterizeSpans builds a line's spans, starting a new one when the face or the colour changes; each is dropped to the
// line's shared baseline.
func rasterizeSpans(sys *text.System, runes []rune, faces []text.Style, styles []ColorSpan, ascent int32) ([]rasterSpan, error) {
	var spans []rasterSpan
	var x int32
	for i := 0; i < len(runes); {
		j := i + 1
		for j < len(runes) && faces[j] == faces[i] && styles[j].Color == styles[i].Color {
			j++
		}
		run := sys.Shape(string(runes[i:j]), faces[i])
		if run == nil {
			return nil, errNoRun
		}
		sp := rasterSpan{run: run, color: styles[i].Color, runes: j - i, xOffset: x, yOff: ascent - faceAscent(sys, faces[i]), w: int32(run.Metrics().Width)}
		spans = append(spans, sp)
		x += sp.w
		i = j
	}
	return spans, nil
}

// glyphScale is the factor from the runs' device pixels to the blit's: 1 when exact, else logical.
func (m *MessageRaster) glyphScale(exact bool) float32 {
	if exact || m.devScale == DefaultDevScale {
		return 1
	}
	return float32(DefaultDevScale) / float32(m.devScale)
}

// Draw blits the first visibleRunes runes without allocating; prefer DrawScaled when the scale is known.
func (m *MessageRaster) Draw(ren *sdl.Renderer, visibleRunes int, x, y int32) {
	m.draw(ren, visibleRunes, x, y, false, nil, 1) // scaled path never brackets the scale, so no clip to re-assert
}

// DrawScaled is Draw given the renderer's scale; a match goes device-exact, keeping glyphs stable during the crawl.
func (m *MessageRaster) DrawScaled(ren *sdl.Renderer, visibleRunes int, x, y, renderPct int32, clip *sdl.Rect) {
	m.draw(ren, visibleRunes, x, y, m.deviceExact(renderPct), clip, 1)
}

// DrawScaledOpacity is DrawScaled with every glyph's alpha multiplied by opacity.
func (m *MessageRaster) DrawScaledOpacity(ren *sdl.Renderer, visibleRunes int, x, y, renderPct int32, clip *sdl.Rect, opacity float32) {
	m.draw(ren, visibleRunes, x, y, m.deviceExact(renderPct), clip, opacity)
}

// deviceExact reports whether renderPct equals the raster's scale, needed for a 1:1 blit at the right size.
func (m *MessageRaster) deviceExact(renderPct int32) bool {
	return deviceExactAt(renderPct, m.devScale)
}

// proj maps a device-px measurement into the blit's space: unchanged when exact, else logical.
func (m *MessageRaster) proj(v int32, exact bool) int32 {
	if exact {
		return v
	}
	return logicalFromDevice(v, m.devScale)
}

func (m *MessageRaster) linePitch(exact bool) int32 {
	logical := logicalFromDevice(m.lineH, m.devScale)
	if exact {
		return m.deviceFromLogical(logical)
	}
	return logical
}

// draw is the shared body of Draw and DrawScaled; exact selects the device-exact projection.
func (m *MessageRaster) draw(ren *sdl.Renderer, visibleRunes int, x, y int32, exact bool, clip *sdl.Rect, opacity float32) {
	if exact {
		// The origin uses the same rule as RuneAt, so a click lands on the glyph it points at.
		x, y = m.deviceFromLogical(x), m.deviceFromLogical(y)
		// Drop to 1:1 before re-asserting the clip: backends disagree on when a scaled clip is converted.
		_ = ren.SetScale(1, 1)
		if clip != nil {
			m.cgoClip = sdl.Rect{
				X: m.deviceFromLogical(clip.X), Y: m.deviceFromLogical(clip.Y),
				W: m.deviceFromLogical(clip.W), H: m.deviceFromLogical(clip.H),
			}
			_ = ren.SetClipRect(&m.cgoClip) // scratch field: &local would escape through cgo
		}
	}
	if m.styled != nil {
		m.drawStyled(ren, visibleRunes, x, y, exact, opacity)
	} else {
		m.drawLines(ren, visibleRunes, x, y, exact, opacity)
	}
	if exact {
		// Recompute rather than GetScale through cgo: deviceExact means devScale equals renderPct.
		s := float32(m.devScale) / float32(DefaultDevScale)
		_ = ren.SetScale(s, s)
		if clip != nil {
			// Restore the caller's logical clip under the restored scale, so later draws clip as before on any backend.
			m.cgoClip = *clip
			_ = ren.SetClipRect(&m.cgoClip)
		}
	}
}

func (m *MessageRaster) drawLines(ren *sdl.Renderer, visibleRunes int, x, y int32, exact bool, opacity float32) {
	remaining := visibleRunes
	lineY := y
	lineStep := m.linePitch(exact) // #77: the folded logical pitch, in the blit's units
	scale := m.glyphScale(exact)
	for i := range m.lines {
		line := &m.lines[i]
		if remaining <= 0 {
			return
		}
		if line.run != nil && line.runes > 0 {
			m.sys.Draw(ren, line.run, x+m.proj(m.lineOffset(i), exact), lineY, paintFor(line.color, opacity, scale, min(remaining, line.runes), line.runes))
		}
		remaining -= line.runes
		lineY += lineStep
	}
}

// paintFor is the paint of the first show of runes runes.
func paintFor(color sdl.Color, opacity, scale float32, show, runes int) text.Paint {
	paint := text.Paint{Color: color, Alpha: opacity, Scale: scale}
	if show < runes {
		paint.Limit = show
	}
	return paint
}

// drawStyled walks lines, then spans, revealing by rune count.
func (m *MessageRaster) drawStyled(ren *sdl.Renderer, visibleRunes int, x, y int32, exact bool, opacity float32) {
	remaining := visibleRunes
	lineY := y
	lineStep := m.linePitch(exact) // #77: the folded logical pitch, in the blit's units
	scale := m.glyphScale(exact)
	for li := range m.styled {
		spans := m.styled[li]
		if remaining <= 0 {
			return
		}
		lineX := x + m.proj(m.lineOffset(li), exact)
		for i := range spans {
			sp := &spans[i]
			if remaining <= 0 {
				break
			}
			if sp.run != nil && sp.runes > 0 {
				// xOffset/yOff are device-px, so they project too; yOff baseline-aligns the emoji fallback.
				m.sys.Draw(ren, sp.run, lineX+m.proj(sp.xOffset, exact), lineY+m.proj(sp.yOff, exact), paintFor(sp.color, opacity, scale, min(remaining, sp.runes), sp.runes))
			}
			remaining -= sp.runes
		}
		lineY += lineStep
	}
}

func (m *MessageRaster) Lines() int {
	if m.styled != nil {
		return len(m.styled)
	}
	return len(m.lines)
}

func (m *MessageRaster) TotalRunes() int {
	total := 0
	if m.styled != nil {
		for _, spans := range m.styled {
			for i := range spans {
				total += spans[i].runes
			}
		}
		return total
	}
	for _, l := range m.lines {
		total += l.runes
	}
	return total
}

// PrefixWidth returns the width of the first n runes on the first line, the text-field caret metric.
func (m *MessageRaster) PrefixWidth(n int) int32 {
	return logicalFromDevice(m.linePrefixW(0, n), m.devScale) // #77: device advances → logical caret metric
}

// Height returns the logical height; it must match Draw's logical step, as device px is too tall above 100%.
func (m *MessageRaster) Height() int32 {
	return int32(m.Lines()) * logicalFromDevice(m.lineH, m.devScale)
}

func (m *MessageRaster) Text() string { return m.text }

// Selection geometry: relative to the Draw origin, using the blits' own advances, so highlights can't drift.

// GlyphBox returns the first line's glyph box, ascent to descent, as a logical offset from the top and a height.
func (m *MessageRaster) GlyphBox() (top, h int32) {
	if m.glyphH <= 0 {
		return 0, m.LineH()
	}
	return logicalFromDevice(m.glyphTop, m.devScale), logicalFromDevice(m.glyphH, m.devScale)
}

// LineH returns Draw's logical line step, so a highlight lines up with the glyphs.
func (m *MessageRaster) LineH() int32 { return logicalFromDevice(m.lineH, m.devScale) }

// LineRange returns line i's [start,end) rune range; a dropped separator sits between ranges.
func (m *MessageRaster) LineRange(i int) (int, int) {
	if i < 0 || i >= len(m.lineRanges) {
		return 0, 0
	}
	lr := m.lineRanges[i]
	return lr.start, lr.end
}

// RowOfRune is rune n's display row, for AO2's ensureCursorVisible (courtroom.cpp:4514-4521).
func (m *MessageRaster) RowOfRune(n int) int {
	if m == nil || len(m.lineRanges) == 0 || n <= 0 {
		return 0
	}
	for i := len(m.lineRanges) - 1; i >= 0; i-- {
		if m.lineRanges[i].start <= n {
			return i
		}
	}
	return 0
}

// linePrefixW is the right edge, in device px from the line's left, of line li's first off drawn runes.
func (m *MessageRaster) linePrefixW(li, off int) int32 {
	if off <= 0 {
		return 0
	}
	if m.styled != nil {
		if li < 0 || li >= len(m.styled) {
			return 0
		}
		w := int32(0)
		remaining := off
		for i := range m.styled[li] {
			sp := &m.styled[li][i]
			show := min(remaining, sp.runes)
			if show > 0 {
				w = sp.xOffset + sp.advance(show) // same x math as drawStyled's dst
			}
			remaining -= sp.runes
			if remaining <= 0 {
				break
			}
		}
		return w
	}
	if li < 0 || li >= len(m.lines) {
		return 0
	}
	line := &m.lines[li]
	return line.advance(min(off, line.runes))
}

// RuneAt maps a point relative to the Draw origin to the nearest rune boundary, clamped to the block.
func (m *MessageRaster) RuneAt(relX, relY int32) int {
	n := len(m.lineRanges)
	if n == 0 || m.lineH <= 0 {
		return 0
	}
	// The caller is in logical px; the walk below is in device px.
	relX, relY = m.deviceFromLogical(relX), m.deviceFromLogical(relY)
	// Use Draw's stacking pitch, not raw lineH: they differ by up to a pixel per line, and the error accumulates.
	pitch := m.linePitch(true)
	if pitch <= 0 {
		pitch = m.lineH
	}
	li := int(relY / pitch)
	if relY < 0 {
		li = 0
	}
	if li >= n {
		li = n - 1
	}
	start, end := m.lineRanges[li].start, m.lineRanges[li].end
	drawn := end - start
	x := relX - m.lineOffset(li)
	if x <= 0 {
		return start
	}
	prevW := int32(0)
	for i := 1; i <= drawn; i++ {
		w := m.linePrefixW(li, i)
		if x < (prevW+w)/2 {
			return start + i - 1
		}
		prevW = w
	}
	return end
}

// deviceFromLogical is the inverse of logicalFromDevice, for mouse points.
func (m *MessageRaster) deviceFromLogical(v int32) int32 {
	return deviceFromLogicalAt(v, m.devScale)
}

// LineSpanX returns line i's x-range for selection [lo,hi); ok=false when it doesn't touch the line.
func (m *MessageRaster) LineSpanX(i, lo, hi int) (int32, int32, bool) {
	if i < 0 || i >= len(m.lineRanges) || hi <= lo {
		return 0, 0, false
	}
	start, end := m.lineRanges[i].start, m.lineRanges[i].end
	if lo < start {
		lo = start
	}
	if hi > end {
		hi = end
	}
	if hi <= lo {
		return 0, 0, false
	}
	off := m.lineOffset(i)
	// Offsets and advances are device px, but the highlight draws in logical space.
	x0 := logicalFromDevice(off+m.linePrefixW(i, lo-start), m.devScale)
	x1 := logicalFromDevice(off+m.linePrefixW(i, hi-start), m.devScale)
	return x0, x1, true
}

// glyphWhite is the default message colour.
var glyphWhite = sdl.Color{R: math.MaxUint8, G: math.MaxUint8, B: math.MaxUint8, A: math.MaxUint8}
