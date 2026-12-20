package uikit

import (
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"strings"
)

// rowLabelMemoInit is the row-label memo's first allocation; textCacheMax caps it.
const rowLabelMemoInit = 64

// Text.LabelClippedFontAlpha is Text.LabelClippedFont with a per-draw alpha applied by SetAlphaMod on the cached texture. Fading
// by darkening the ink would change textKey and rasterise a new texture every frame. The texture is a shared atlas
// page, so the alpha is restored inline for the next label. Alpha 255 takes the ordinary path.
func (tx *Text) LabelClippedFontAlpha(font *ttf.Font, x, y, maxW int32, text string, col sdl.Color, alpha uint8) {
	if alpha == alphaOpaque {
		tx.LabelClippedFont(font, x, y, maxW, text, col, false)
		return
	}
	t, ok := tx.textTexture(text, col, font)
	if !ok {
		return
	}
	w := t.logicalW()
	if w > maxW {
		w = maxW
	}
	_ = t.tex.SetAlphaMod(alpha)
	tx.blitLabel(t, x, y, w)
	_ = t.tex.SetAlphaMod(alphaOpaque)
}

// Width measures a label in the chrome font, memoized: each miss is a cgo TTF measure. The memo is purged together
// with the text cache. It measures the logical face, so the width is scale-invariant layout units; caret and selection
// metrics measure the device face instead (devTextWidth, render/text.go:568-570).
func (tx *Text) Width(text string) int32 {
	if tx.fonts.font == nil {
		return 0 // headless tests; real Ctx always has the chrome font
	}
	// A panel face measures in its own memo; widthCache holds only the chrome face's advances.
	if tx.fonts.panelFont != nil {
		return tx.panelTextWidth(text)
	}
	// Non-Latin measures on the face it will draw with (Fonts.ChromeFaceFor); the font-keyed memo carries the face pointer,
	// so a rebuilt chain never leaves a stale width.
	if hasNonASCII(text) {
		if f := tx.fonts.ChromeFaceFor(text); f != tx.fonts.font {
			w, _ := tx.FontWidth(f, text, false)
			return w
		}
	}
	if w, ok := tx.widthCache[text]; ok {
		return w
	}
	w, _, err := tx.fonts.font.SizeUTF8(text)
	if err != nil {
		return 0
	}
	if len(tx.widthCache) >= textCacheMax {
		tx.widthCache = make(map[string]int32, textCacheMax)
	}
	tx.widthCache[text] = int32(w)
	return int32(w)
}

// panelTextWidth is Text.Width on the armed panel face, with the same cap and wholesale reset as widthCache.
func (tx *Text) panelTextWidth(text string) int32 {
	w, _ := tx.FontWidth(tx.fonts.panelFont, text, false)
	return w
}

// FontWidth measures text on an explicit face at a weight, memoized by font, text and weight. ok is false when the
// face is nil or SDL_ttf refused. Each SizeUTF8 is a cgo call that shapes the whole string, so per-frame measures must
// come through here.
func (tx *Text) FontWidth(f *ttf.Font, text string, bold bool) (int32, bool) {
	if f == nil {
		return 0, false
	}
	k := panelWidthKey{font: f, text: text, bold: bold}
	if w, ok := tx.panelWidth[k]; ok {
		return w, true
	}
	w, err := tx.measureLabel(f, text, bold) // the width the label draws at, run by run when mixed
	if err != nil {
		return 0, false
	}
	if tx.panelWidth == nil {
		tx.panelWidth = make(map[panelWidthKey]int32, textCacheMax)
	} else if len(tx.panelWidth) >= textCacheMax {
		tx.panelWidth = make(map[panelWidthKey]int32, textCacheMax)
	}
	tx.panelWidth[k] = w
	return w, true
}

// devTextWidth measures text on the device chrome face and returns device px, the metric the drawn field texture uses
// at a fractional UI scale. SDL_ttf quantizes each glyph advance per point size, so only a device measure lands the
// caret on the glyph edge (render/text.go:568-570). The memo is capped by textCacheMax and purged with widthCache.
// Callers at 100% must use the widthCache path instead. The map is created lazily because test-built Ctx literals leave
// it nil.
func (tx *Text) devTextWidth(text string) int32 {
	if tx.fonts.font == nil {
		return 0 // headless tests; real Ctx always has the chrome font
	}
	if tx.fonts.panelFont != nil {
		w, _ := tx.devTextWidthWeight(tx.fonts.panelFont, text, false)
		return w
	}
	if w, ok := tx.devWidthCache[text]; ok {
		return w
	}
	w, _, err := tx.fonts.deviceTextFont(tx.fonts.font).SizeUTF8(text)
	if err != nil {
		return 0
	}
	if tx.devWidthCache == nil {
		tx.devWidthCache = make(map[string]int32, textCacheMax)
	} else if len(tx.devWidthCache) >= textCacheMax {
		tx.devWidthCache = make(map[string]int32, textCacheMax)
	}
	tx.devWidthCache[text] = int32(w)
	return int32(w)
}

// DrawnWidth is text's width in logical px as the label draw lays it out: measured on the device face, then
// converted. Measuring the logical face instead drifts from the drawn texture at every scale but 100%, so a selection
// and the runes it copies would disagree.
func (tx *Text) DrawnWidth(f *ttf.Font, text string, bold bool) int32 {
	w, _ := tx.devTextWidthWeight(f, text, bold)
	return uiLogicalFromDevice(w, tx.scale.textDevPct)
}

// devTextWidthWeight is Text.FontWidth on the device face, in device px. Memoized in logDevWidth; it shares
// panelWidth's purge site (Text.PurgeCache).
func (tx *Text) devTextWidthWeight(f *ttf.Font, text string, bold bool) (int32, bool) {
	if f == nil {
		return 0, false
	}
	k := panelWidthKey{font: f, text: text, bold: bold}
	if w, ok := tx.logDevWidth[k]; ok {
		return w, true
	}
	dev := tx.fonts.deviceTextFont(f)
	if bold {
		previous := dev.GetStyle()
		dev.SetStyle(previous | ttf.STYLE_BOLD)
		defer dev.SetStyle(previous) // never leave a weight on the shared device face
	}
	w, _, err := dev.SizeUTF8(text)
	if err != nil {
		return 0, false
	}
	if tx.logDevWidth == nil {
		tx.logDevWidth = make(map[panelWidthKey]int32, textCacheMax)
	} else if len(tx.logDevWidth) >= textCacheMax {
		tx.logDevWidth = make(map[panelWidthKey]int32, textCacheMax)
	}
	tx.logDevWidth[k] = int32(w)
	return int32(w), true
}

// rowLabelKey keys the truncated-label memo: shortening is a per-rune chop-and-measure loop that allocates, and
// settings rows draw every frame.
type rowLabelKey struct {
	label string
	avail int32
}

// Text.PushRowLabelLimit arms a right edge (logical window px) past which a chrome row label must not draw, and returns the
// previous limit for Text.PopRowLabelLimit. 0 disarms. It is a bracket rather than a parameter because the limit belongs to
// the container (the settings card) and Checkbox has hundreds of call sites. Restore it with defer, as Fonts.PushPanel
// does.
func (tx *Text) PushRowLabelLimit(rightX int32) int32 {
	prev := tx.rowLabelRight
	tx.rowLabelRight = rightX
	return prev
}

func (tx *Text) PopRowLabelLimit(prev int32) { tx.rowLabelRight = prev }

// fitRowLabel is the label a row should draw at label-origin x under the armed limit: the label itself when it fits,
// otherwise AO2's chop-two-append-ellipsis truncation. fit is false when it had to shorten. The ellipsis shows the
// sentence continues; a hard clip looks like a rendering fault.
func (tx *Text) fitRowLabel(x int32, label string) (string, bool) {
	if tx.rowLabelRight <= 0 || label == "" {
		return label, true
	}
	avail := tx.rowLabelRight - x
	if avail <= 0 {
		return label, true // degenerate geometry: draw as before rather than blank the row
	}
	if tx.Width(label) <= avail {
		return label, true
	}
	key := rowLabelKey{label: label, avail: avail}
	if s, ok := tx.rowLabelMemo[key]; ok {
		return s, false
	}
	s := TruncateLabelTo(label, avail, tx.Width)
	if tx.rowLabelMemo == nil {
		tx.rowLabelMemo = make(map[rowLabelKey]string, rowLabelMemoInit)
	} else if len(tx.rowLabelMemo) >= textCacheMax {
		tx.rowLabelMemo = make(map[rowLabelKey]string, rowLabelMemoInit) // wholesale reset, same rule as the width memos
	}
	tx.rowLabelMemo[key] = s
	return s, false
}

// TruncateLabelTo shortens label until it fits avail by chopping two runes and appending "…" (courtroom.cpp:6749-6774
// truncate_label_text). A label that measures exactly avail is left alone, matching AO2's `>` loop condition. If
// chopping would leave only the ellipsis, the original text is kept; this also ends the loop when the ellipsis is wider
// than the rect. Pure, with measure injected.
func TruncateLabelTo(label string, avail int32, measure func(string) int32) string {
	return TruncateLabelToMarker(label, avail, TruncateEllipsis, measure)
}

// TruncateLabelToMarker is TruncateLabelTo with a caller-chosen marker, for themed faces where U+2026 may have no
// glyph. Each pass chops truncateChopFor runes, so it nets one original character narrower; with AO2's marker that is
// two. Exact-fit and lone-marker behave as in TruncateLabelTo.
func TruncateLabelToMarker(label string, avail int32, marker string, measure func(string) int32) string {
	if avail <= 0 || measure(label) <= avail {
		return label
	}
	chop := truncateChopFor(marker)
	out := label
	for measure(out) > avail && out != marker {
		// Chop the current string and re-append the marker, as AO2 does; the previous marker is among the chopped
		// runes, so each pass nets one original rune.
		r := []rune(out)
		if len(r) <= chop {
			return label // would collapse to the marker alone — AO2 keeps the original
		}
		out = string(r[:len(r)-chop]) + marker
	}
	if out == marker {
		return label
	}
	return out
}

// truncateChopFor is how many runes one pass removes so the net loss is one original character: the marker's runes plus
// one. For a single-rune ellipsis that is AO2's chop of two (courtroom.cpp:6750-6754).
func truncateChopFor(marker string) int {
	return len([]rune(marker)) + 1
}

// Text.FitLabelToFont is TruncateLabelTo measured in a specific face, for themed surfaces drawn in a theme font. On
// per-frame paths test the fits case with Text.FontWidth first; only an overlong label needs the measure closure. The
// marker is chosen against the same face (Text.EllipsisFor), so a font without U+2026 gets "..." instead of a missing glyph
// box. Bold glyphs are wider, so a bold label is fitted bold.
func (tx *Text) FitLabelToFont(f *ttf.Font, label string, avail int32, bold bool) string {
	return TruncateLabelToMarker(label, avail, tx.EllipsisFor(f), func(s string) int32 {
		w, ok := tx.FontWidth(f, s, bold)
		if !ok {
			return 0
		}
		return w
	})
}

// Wrap greedily word-wraps s to maxW pixels in the chrome font, capped at maxLines (the last gains an ellipsis).
// Widths use the Text.Width memo; callers cache the result per string.
func (tx *Text) Wrap(s string, maxW int32, maxLines int) []string {
	words := strings.Fields(s)
	if len(words) == 0 {
		return nil
	}
	lines := make([]string, 0, maxLines)
	line := ""
	for _, word := range words {
		candidate := word
		if line != "" {
			candidate = line + " " + word
		}
		if tx.Width(candidate) <= maxW || line == "" {
			line = candidate
			continue
		}
		lines = append(lines, line)
		line = word
		if len(lines) == maxLines {
			lines[maxLines-1] += "…"
			return lines
		}
	}
	return append(lines, line)
}
