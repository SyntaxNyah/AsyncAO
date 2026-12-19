package uikit

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	hvalue "github.com/SyntaxNyah/AsyncAO/internal/helper/value"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
)

// LabelClippedFontAlpha is LabelClippedFont with a per-draw alpha applied by SetAlphaMod on the cached texture. Fading
// by darkening the ink would change textKey and rasterise a new texture every frame. The texture is a shared atlas
// page, so the alpha is restored inline for the next label. Alpha 255 takes the ordinary path.
func (c *Ctx) LabelClippedFontAlpha(font *ttf.Font, x, y, maxW int32, text string, col sdl.Color, alpha uint8) {
	if alpha == alphaOpaque {
		c.LabelClippedFont(font, x, y, maxW, text, col, false)
		return
	}
	t, ok := c.textTexture(text, col, font)
	if !ok {
		return
	}
	w := t.logicalW()
	if w > maxW {
		w = maxW
	}
	_ = t.tex.SetAlphaMod(alpha)
	c.blitLabel(t, x, y, w)
	_ = t.tex.SetAlphaMod(alphaOpaque)
}

// TextWidth measures a label in the chrome font, memoized: each miss is a cgo TTF measure. The memo is purged together
// with the text cache. It measures the logical face, so the width is scale-invariant layout units; caret and selection
// metrics measure the device face instead (devTextWidth, render/text.go:568-570).
func (c *Ctx) TextWidth(text string) int32 {
	if c.font == nil {
		return 0 // headless tests; real Ctx always has the chrome font
	}
	// A panel face measures in its own memo; widthCache holds only the chrome face's advances.
	if c.panelFont != nil {
		return c.panelTextWidth(text)
	}
	// Non-Latin measures on the face it will draw with (ChromeFaceFor); the font-keyed memo carries the face pointer,
	// so a rebuilt chain never leaves a stale width.
	if hasNonASCII(text) {
		if f := c.ChromeFaceFor(text); f != c.font {
			w, _ := c.FontTextWidth(f, text, false)
			return w
		}
	}
	if w, ok := c.widthCache[text]; ok {
		return w
	}
	w, _, err := c.font.SizeUTF8(text)
	if err != nil {
		return 0
	}
	if len(c.widthCache) >= textCacheMax {
		c.widthCache = make(map[string]int32, textCacheMax)
	}
	c.widthCache[text] = int32(w)
	return int32(w)
}

// panelTextWidth is TextWidth on the armed panel face, with the same cap and wholesale reset as widthCache.
func (c *Ctx) panelTextWidth(text string) int32 {
	w, _ := c.FontTextWidth(c.panelFont, text, false)
	return w
}

// FontTextWidth measures text on an explicit face at a weight, memoized by font, text and weight. ok is false when the
// face is nil or SDL_ttf refused. Each SizeUTF8 is a cgo call that shapes the whole string, so per-frame measures must
// come through here.
func (c *Ctx) FontTextWidth(f *ttf.Font, text string, bold bool) (int32, bool) {
	if f == nil {
		return 0, false
	}
	k := panelWidthKey{font: f, text: text, bold: bold}
	if w, ok := c.panelWidth[k]; ok {
		return w, true
	}
	w, err := c.measureLabel(f, text, bold) // the width the label draws at, run by run when mixed
	if err != nil {
		return 0, false
	}
	if c.panelWidth == nil {
		c.panelWidth = make(map[panelWidthKey]int32, textCacheMax)
	} else if len(c.panelWidth) >= textCacheMax {
		c.panelWidth = make(map[panelWidthKey]int32, textCacheMax)
	}
	c.panelWidth[k] = w
	return w, true
}

// devTextWidth measures text on the device chrome face and returns device px, the metric the drawn field texture uses
// at a fractional UI scale. SDL_ttf quantizes each glyph advance per point size, so only a device measure lands the
// caret on the glyph edge (render/text.go:568-570). The memo is capped by textCacheMax and purged with widthCache.
// Callers at 100% must use the widthCache path instead. The map is created lazily because test-built Ctx literals leave
// it nil.
func (c *Ctx) devTextWidth(text string) int32 {
	if c.font == nil {
		return 0 // headless tests; real Ctx always has the chrome font
	}
	if c.panelFont != nil {
		w, _ := c.devTextWidthWeight(c.panelFont, text, false)
		return w
	}
	if w, ok := c.devWidthCache[text]; ok {
		return w
	}
	w, _, err := c.deviceTextFont(c.font).SizeUTF8(text)
	if err != nil {
		return 0
	}
	if c.devWidthCache == nil {
		c.devWidthCache = make(map[string]int32, textCacheMax)
	} else if len(c.devWidthCache) >= textCacheMax {
		c.devWidthCache = make(map[string]int32, textCacheMax)
	}
	c.devWidthCache[text] = int32(w)
	return int32(w)
}

// DrawnTextWidth is text's width in logical px as the label draw lays it out: measured on the device face, then
// converted. Measuring the logical face instead drifts from the drawn texture at every scale but 100%, so a selection
// and the runes it copies would disagree.
func (c *Ctx) DrawnTextWidth(f *ttf.Font, text string, bold bool) int32 {
	w, _ := c.devTextWidthWeight(f, text, bold)
	return uiLogicalFromDevice(w, c.textDevPct)
}

// devTextWidthWeight is FontTextWidth on the device face, in device px. Memoized in logDevWidth; it shares
// panelWidth's purge site (PurgeTextCache).
func (c *Ctx) devTextWidthWeight(f *ttf.Font, text string, bold bool) (int32, bool) {
	if f == nil {
		return 0, false
	}
	k := panelWidthKey{font: f, text: text, bold: bold}
	if w, ok := c.logDevWidth[k]; ok {
		return w, true
	}
	dev := c.deviceTextFont(f)
	if bold {
		dev.SetStyle(ttf.STYLE_BOLD)
		defer dev.SetStyle(ttf.STYLE_NORMAL) // never leave a weight on the shared device face
	}
	w, _, err := dev.SizeUTF8(text)
	if err != nil {
		return 0, false
	}
	if c.logDevWidth == nil {
		c.logDevWidth = make(map[panelWidthKey]int32, textCacheMax)
	} else if len(c.logDevWidth) >= textCacheMax {
		c.logDevWidth = make(map[panelWidthKey]int32, textCacheMax)
	}
	c.logDevWidth[k] = int32(w)
	return int32(w), true
}

// pressedShadePct darkens a control's hover colour while the mouse button holds it down.
const pressedShadePct = 75

// faceColor is a clickable control's fill: idle, hovered, or held down over it.
func faceColor(p PressResult, idle, hover sdl.Color) sdl.Color {
	switch {
	case !p.Hover:
		return idle
	case p.Pressed:
		return ScaleColor(hover, pressedShadePct)
	}
	return hover
}

// thumbHover reports the pointer over a scrollbar or slider that no other widget holds.
func (c *Ctx) thumbHover(grab sdl.Rect) bool { return c.capture == NoWidget && c.Hovering(grab) }

// pressField gives a text field a new press on it, with the keyboard; a new press elsewhere takes the keyboard away.
func (c *Ctx) pressField(id WidgetID, r sdl.Rect) bool {
	if !c.pressFresh {
		return false
	}
	if c.takePress(id, r) {
		c.selectAll = false
		c.focusID = id
		return true
	}
	if c.focusID == id {
		c.selectAll = false
		c.focusID = NoWidget
	}
	return false
}

// Button draws a clickable button; returns true on click. The optional press options default to release activation.
func (c *Ctx) Button(id WidgetID, r sdl.Rect, label string, opts ...PressOpts) bool {
	return c.ButtonCol(id, r, label, ColPanel, ColPanelHi, ColAccent, ColText, opts...)
}

// ButtonCol is Button in explicit colours (bg, hover bg, border, label) — so a
// themed panel can colour its own buttons. Same look, click semantics and cost
// as Button; Button is just ButtonCol in the stock palette.
func (c *Ctx) ButtonCol(id WidgetID, r sdl.Rect, label string, bg, hoverBg, border, text sdl.Color, opts ...PressOpts) bool {
	opt := PressOpts{}
	if len(opts) > 0 {
		opt = opts[0]
	}
	p := c.Pressable(id, r, opt)
	col := faceColor(p, bg, hoverBg)
	// A non-sharp chrome shape draws 9-sliced alpha masks and insets the label by shapeLabelInset so glyphs avoid the
	// corner curve. Sharp, or before the masks are resident, draws plain Fill+Border+label.
	shaped := c.shaped()
	if shaped {
		c.FillShaped(r, col)
		c.BorderShaped(r, border)
	} else {
		c.Fill(r, col)
		c.Border(r, border)
	}
	if t, ok := c.textTexture(label, text, c.ChromeFace()); ok {
		// Clip to the button so tiny themed rects cannot leak the label over neighbours.
		lw, lh := t.logicalW(), uiLogicalFromDevice(t.h, t.devPct)
		w, x := lw, r.X+(r.W-lw)/2
		// A shaped button reserves shapeLabelInset extra px on each side.
		const labelMargin, labelEdge = 8, 4
		clampMargin, edge := int32(labelMargin), int32(labelEdge)
		if shaped {
			clampMargin = labelMargin + 2*shapeLabelInset
			edge = labelEdge + shapeLabelInset
		}
		if maxW := r.W - clampMargin; w > maxW && maxW > 0 {
			w, x = maxW, r.X+edge
		}
		c.blitLabel(t, x, r.Y+(r.H-lh)/2, w)
	}
	return p.Clicked
}

// Checkbox draws a toggle; returns the (possibly flipped) value. CheckboxBoxPx is the tick box side, CheckboxLabelGapPx
// the gap to the label, checkboxTickInsetPx the tick inset. They are named so CheckboxWidth can measure without
// drawing.
const (
	CheckboxBoxPx       = int32(16)
	CheckboxLabelGapPx  = int32(6)
	checkboxTickInsetPx = int32(4)
)

// CheckboxWidth is the total width Checkbox(x, y, label, …) will occupy, box and
// label together. Alloc-free (TextWidth is memoized), so a layout pass may call it.
func (c *Ctx) CheckboxWidth(label string) int32 {
	return checkboxWidthFor(label, c.TextWidth)
}

// checkboxWidthFor is CheckboxWidth with the measurement injected, for layout passes without a renderer.
func checkboxWidthFor(label string, measure func(string) int32) int32 {
	return CheckboxBoxPx + CheckboxLabelGapPx + measure(label)
}

// rowLabelKey keys the truncated-label memo: shortening is a per-rune chop-and-measure loop that allocates, and
// settings rows draw every frame.
type rowLabelKey struct {
	label string
	avail int32
}

// PushRowLabelLimit arms a right edge (logical window px) past which a chrome row label must not draw, and returns the
// previous limit for PopRowLabelLimit. 0 disarms. It is a bracket rather than a parameter because the limit belongs to
// the container (the settings card) and Checkbox has hundreds of call sites. Restore it with defer, as PushPanelFont
// does.
func (c *Ctx) PushRowLabelLimit(rightX int32) int32 {
	prev := c.rowLabelRight
	c.rowLabelRight = rightX
	return prev
}

func (c *Ctx) PopRowLabelLimit(prev int32) { c.rowLabelRight = prev }

// fitRowLabel is the label a row should draw at label-origin x under the armed limit: the label itself when it fits,
// otherwise AO2's chop-two-append-ellipsis truncation. fit is false when it had to shorten. The ellipsis shows the
// sentence continues; a hard clip looks like a rendering fault.
func (c *Ctx) fitRowLabel(x int32, label string) (string, bool) {
	if c.rowLabelRight <= 0 || label == "" {
		return label, true
	}
	avail := c.rowLabelRight - x
	if avail <= 0 {
		return label, true // degenerate geometry: draw as before rather than blank the row
	}
	if c.TextWidth(label) <= avail {
		return label, true
	}
	key := rowLabelKey{label: label, avail: avail}
	if s, ok := c.rowLabelMemo[key]; ok {
		return s, false
	}
	s := TruncateLabelTo(label, avail, c.TextWidth)
	if c.rowLabelMemo == nil {
		c.rowLabelMemo = make(map[rowLabelKey]string, rowLabelMemoInit)
	} else if len(c.rowLabelMemo) >= textCacheMax {
		c.rowLabelMemo = make(map[rowLabelKey]string, rowLabelMemoInit) // wholesale reset, same rule as the width memos
	}
	c.rowLabelMemo[key] = s
	return s, false
}

func (c *Ctx) Checkbox(id WidgetID, x, y int32, label string, value bool) bool {
	if c.onRow != nil {
		c.onRow(label, y) // settings-search collect pass (#26 gather): record and draw as normal — the FULL label, so search still matches text the row had to shorten
	}
	const box = CheckboxBoxPx
	// A muted row is overruled by a master toggle upstream: draw it dim and return the value untouched.
	frame, tick, text := ColAccent, ColAccent, ColText
	if c.muted {
		frame, tick, text = ColPanelHi, ColPanelHi, ColTextDim
	}
	labelX := x + box + CheckboxLabelGapPx
	// Honour the container's right edge; unbracketed callers get the label back verbatim.
	shown, fit := c.fitRowLabel(labelX, label)
	w := c.Label(labelX, y, shown, text)
	hit := sdl.Rect{X: x, Y: y, W: box + CheckboxLabelGapPx + w, H: box}
	r := sdl.Rect{X: x, Y: y, W: box, H: box}
	face := ColPanel
	var p PressResult
	if !c.muted {
		p = c.Pressable(id, hit, PressOpts{})
		face = faceColor(p, ColPanel, ColPanelHi)
	}
	c.Fill(r, face)
	c.Border(r, frame)
	if value {
		inner := sdl.Rect{
			X: x + checkboxTickInsetPx, Y: y + checkboxTickInsetPx,
			W: box - 2*checkboxTickInsetPx, H: box - 2*checkboxTickInsetPx,
		}
		c.Fill(inner, tick)
	}
	if !fit {
		c.Tooltip(hit, label) // the sentence the row could not fit is one hover away
	}
	if p.Clicked {
		return !value
	}
	return value
}

// truncateChopRunes and TruncateEllipsis mirror AO2's truncation: chop two characters, append one ellipsis, netting one
// character per pass (courtroom.cpp:6750-6754).
const (
	truncateChopRunes = 2
	TruncateEllipsis  = "…"
)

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

// FitLabelToFont is TruncateLabelTo measured in a specific face, for themed surfaces drawn in a theme font. On
// per-frame paths test the fits case with FontTextWidth first; only an overlong label needs the measure closure. The
// marker is chosen against the same face (EllipsisFor), so a font without U+2026 gets "..." instead of a missing glyph
// box. Bold glyphs are wider, so a bold label is fitted bold.
func (c *Ctx) FitLabelToFont(f *ttf.Font, label string, avail int32, bold bool) string {
	return TruncateLabelToMarker(label, avail, c.EllipsisFor(f), func(s string) int32 {
		w, ok := c.FontTextWidth(f, s, bold)
		if !ok {
			return 0
		}
		return w
	})
}

// CheckboxLabelAvail is the label width inside an AO2 design rect after the tick box and gap.
func (c *Ctx) CheckboxLabelAvail(r sdl.Rect) int32 {
	return r.W - CheckboxBoxPx - CheckboxLabelGapPx
}

// checkboxBoxY vertically centres the tick box in a design rect, floored at the rect's top: ThemeFitNative can shrink
// the rect below the 16 px box.
func checkboxBoxY(r sdl.Rect) int32 {
	if off := (r.H - CheckboxBoxPx) / 2; off > 0 {
		return r.Y + off
	}
	return r.Y
}

// CheckboxIn is Checkbox fitted to a design rect (AO2 set_size_and_pos), for toggles narrower than their label. The box
// is centred vertically (floored at zero) and the label is clipped to the rest.
func (c *Ctx) CheckboxIn(id WidgetID, r sdl.Rect, label string, value bool) bool {
	if c.onRow != nil {
		c.onRow(label, r.Y) // settings-search collect pass, as Checkbox does
	}
	box := CheckboxBoxPx
	b := sdl.Rect{X: r.X, Y: checkboxBoxY(r), W: box, H: box}
	// The hit area is the theme's rect, not the ink, so a truncated label does not shrink the click target. AO2 design
	// rects can overlap (aceattorney2x guard and additive overlap by 58 px); only the first one drawn takes the press.
	p := c.Pressable(id, r, PressOpts{})
	c.Fill(b, faceColor(p, ColPanel, ColPanelHi))
	c.Border(b, ColAccent)
	if value {
		inner := sdl.Rect{
			X: b.X + checkboxTickInsetPx, Y: b.Y + checkboxTickInsetPx,
			W: box - 2*checkboxTickInsetPx, H: box - 2*checkboxTickInsetPx,
		}
		c.Fill(inner, ColAccent)
	}
	if avail := c.CheckboxLabelAvail(r); avail > 0 {
		c.LabelClipped(r.X+box+CheckboxLabelGapPx, b.Y, avail, label, ColText)
	}
	if p.Clicked {
		return !value
	}
	return value
}

// FocusField queues keyboard focus onto a TextField id (AO2-Client focus_ic_input).
func (c *Ctx) FocusField(id WidgetID) { c.focusNext = id }

// Focused is the id of the field that has the keyboard, "" for none.
func (c *Ctx) Focused() WidgetID { return c.focusID }

// Focus gives field id the keyboard now, with its caret shown.
func (c *Ctx) Focus(id WidgetID) {
	c.focusID = id
	c.caretOn, c.caretAcc = true, 0
}

// Blur takes the keyboard from every field and drops the selection.
func (c *Ctx) Blur() {
	c.focusID = NoWidget
	c.selAnchor = -1
}

// PassFocusRequest moves a FocusField request made on c to another Ctx, for a window whose fields live in another.
func (c *Ctx) PassFocusRequest(to *Ctx) {
	if c.focusNext != NoWidget {
		to.FocusField(c.focusNext)
		c.focusNext = NoWidget
	}
}

// CaretShown reports the blinking caret in its visible phase.
func (c *Ctx) CaretShown() bool { return c.caretOn }

// ResetCaret puts the focused field's caret at the end of its text at the next draw.
func (c *Ctx) ResetCaret() { c.caretField = NoWidget }

// OpenDropdown is the id of the open dropdown, "" for none.
func (c *Ctx) OpenDropdown() WidgetID { return c.ddOpen }

// OverOpenDropdown reports the pointer over the open dropdown's list.
func (c *Ctx) OverOpenDropdown() bool {
	return c.ddOpen != NoWidget && PointIn(c.mouseX, c.mouseY, c.ddOpenList)
}

// SetCursor asks for the pointer shape this frame.
func (c *Ctx) SetCursor(shape sdl.SystemCursor) { c.cursor = shape }

// PointerBlocked reports the pointer hidden from everything for a dialog that outlasts one draw.
func (c *Ctx) PointerBlocked() bool { return c.pointerBlocked }

// HoverPreviewTrigger is the rect of the widget whose hover preview is armed; false when none is.
func (c *Ctx) HoverPreviewTrigger() (sdl.Rect, bool) { return c.hoverRect, c.hoverID != NoWidget }

// DisarmHoverPreview stops the hover preview's dwell, so a pointer still on its trigger does not open it again.
func (c *Ctx) DisarmHoverPreview() { c.hoverID = NoWidget }

// SetRowCollector makes every labelled settings row report its label and y to collect; nil stops it.
func (c *Ctx) SetRowCollector(collect func(label string, y int32)) { c.onRow = collect }

// CollectRow reports a labelled row to the row collector, if one is set.
func (c *Ctx) CollectRow(label string, y int32) {
	if c.onRow != nil {
		c.onRow(label, y)
	}
}

// ReserveFieldTail declares px logical pixels at the right edge of the next text field with this id as covered by
// something the caller paints on top (the IC counter, the muted chip), so the value clips before that band. One
// reservation is kept, consumed by the first matching field and cleared by BeginFrame. px <= 0 is a no-op.
func (c *Ctx) ReserveFieldTail(id WidgetID, px int32) {
	if id == NoWidget || px <= 0 {
		return
	}
	c.tailReserveID, c.tailReserveW = id, px
}

// takeFieldTail consumes a pending ReserveFieldTail for id (0 if none or declared for another field).
func (c *Ctx) takeFieldTail(id WidgetID) int32 {
	if c.tailReserveID != id {
		return 0
	}
	w := c.tailReserveW
	c.tailReserveID, c.tailReserveW = NoWidget, 0
	return w
}

// takeWheel returns this frame's ticks and marks them used when hit and no widget used them yet, else 0.
func (c *Ctx) takeWheel(hit bool) int32 {
	if c.wheelTaken || c.wheelY == 0 || !hit {
		return 0
	}
	c.wheelTaken = true
	return c.wheelY
}

// WheelIn returns this frame's wheel ticks when the cursor is inside r and no earlier widget consumed them, else 0. A
// hit marks the wheel taken, which also blocks every later WheelIn, so stacked surfaces never both scroll. Pre-screen
// overlay handlers run first and win; later draws that should win blind the passes beneath via the pointer block
// (BlockPointer / modalOn).
func (c *Ctx) WheelIn(r sdl.Rect) int32 { return c.takeWheel(c.Hovering(r)) }

// FieldDrewLastFrame reports whether a TextField with this id was painted on the last frame that drew. It reads
// drawnFieldSeq, not fieldSeq: fieldSeq is the list this pass is building and is already emptied by BeginDraw when
// pre-screen callers run. drawnFieldSeq survives skipped frames, which the Tab cycle needs too.
func (c *Ctx) FieldDrewLastFrame(id WidgetID) bool {
	for _, f := range c.drawnFieldSeq {
		if f == id {
			return true
		}
	}
	return false
}

// cycleField picks the next focus target for Tab / Shift+Tab in draw order, wrapping; with nothing focused, the first.
func cycleField(seq []WidgetID, cur WidgetID, back bool) WidgetID {
	for i, id := range seq {
		if id != cur {
			continue
		}
		if back {
			return seq[(i+len(seq)-1)%len(seq)]
		}
		return seq[(i+1)%len(seq)]
	}
	return seq[0]
}

// fieldOpts carries a text field's optional emoji-aware faces, and bare, which skips the field's own background and
// frame for a caller that draws its own. The zero value is the plain framed single-font field.
// TextFieldEmoji passes a fallback-capable primary plus the colour-emoji face (IC / OOC inputs).
type fieldOpts struct {
	primary, emoji *ttf.Font
	bare           bool
}

// TextField edits value in place; id keys focus. Returns (newValue, enterPressed).
func (c *Ctx) TextField(id WidgetID, r sdl.Rect, value string, placeholder string) (string, bool) {
	return c.textField(id, r, value, placeholder, false, fieldOpts{})
}

// TextFieldBare is TextField without its own background and frame, for a field inside a box the caller draws.
func (c *Ctx) TextFieldBare(id WidgetID, r sdl.Rect, value string, placeholder string) (string, bool) {
	return c.textField(id, r, value, placeholder, false, fieldOpts{bare: true})
}

// TextFieldEmoji is TextField that draws emoji and non-Latin runes through the per-glyph fallback raster; plain ASCII
// stays on the single-font path.
func (c *Ctx) TextFieldEmoji(id WidgetID, r sdl.Rect, value, placeholder string, primary, emoji *ttf.Font) (string, bool) {
	return c.textField(id, r, value, placeholder, false, fieldOpts{primary: primary, emoji: emoji})
}

// PasswordField is TextField rendered as asterisks. Ctrl+C/X never put the secret on the clipboard; Ctrl+X still
// clears.
func (c *Ctx) PasswordField(id WidgetID, r sdl.Rect, value string, placeholder string) (string, bool) {
	return c.textField(id, r, value, placeholder, true, fieldOpts{})
}

// PasswordFieldBare is PasswordField without its own background and frame, for a field inside a box the caller draws.
func (c *Ctx) PasswordFieldBare(id WidgetID, r sdl.Rect, value string, placeholder string) (string, bool) {
	return c.textField(id, r, value, placeholder, true, fieldOpts{bare: true})
}

// editOp is a caret movement or forward-delete a text field applies this frame.
type editOp int

const (
	editNone editOp = iota
	editLeft
	editRight
	editHome
	editEnd
	editDelete
	// Word-granular jumps (Ctrl+Left / Ctrl+Right) are ops so textField's one shift-extend rule covers them.
	editWordLeft
	editWordRight
)

// editInput is one frame of edits to a focused text field. selStart/selEnd are a rune range [selStart, selEnd); selEnd
// <= selStart means none.
type editInput struct {
	typed            string // inserted text (typed + pasted)
	back             bool   // backspace (delete the rune before the caret)
	wordBack         bool   // Ctrl+Backspace: delete the preceding word (trailing whitespace + the run before it)
	wordFwd          bool   // Ctrl+Delete: delete the FOLLOWING word (the run after the caret + the whitespace glued to it)
	op               editOp // caret move or forward delete
	selStart, selEnd int    // active selection (rune range); selEnd <= selStart = none
}

// wordDeleteBoundary returns the rune index a Ctrl+Backspace at pos deletes back to: it skips the whitespace run before
// the caret, then the non-whitespace run before that. [result, pos) is removed. Pure and rune-aware; pos <= 0 returns
// 0.
func wordDeleteBoundary(runes []rune, pos int) int {
	if pos > len(runes) {
		pos = len(runes)
	}
	i := pos
	for i > 0 && unicode.IsSpace(runes[i-1]) { // eat the whitespace run before the caret
		i--
	}
	for i > 0 && !unicode.IsSpace(runes[i-1]) { // then eat the non-whitespace word
		i--
	}
	return i
}

// wordForwardBoundary is wordDeleteBoundary's mirror for Ctrl+Delete / Ctrl+Right: the non-whitespace run under the
// caret, then the whitespace after it. [pos, result) is removed for a delete; a jump moves the caret to result.
func wordForwardBoundary(runes []rune, pos int) int {
	if pos < 0 {
		pos = 0
	}
	if pos > len(runes) {
		pos = len(runes) // the clamp its backward twin has: an over-long caret answers the END, not itself
	}
	i := pos
	for i < len(runes) && !unicode.IsSpace(runes[i]) { // the word under/after the caret
		i++
	}
	for i < len(runes) && unicode.IsSpace(runes[i]) { // then the whitespace run after it
		i++
	}
	return i
}

// editStep applies one frame of edits to value at caret (a rune index) and returns the new value and caret. Pure and
// rune-aware, so the edit logic is testable without a renderer. Insert, backspace and delete replace the selection;
// plain Left/Right collapse to its edge; Home/End to the text ends. Shift-extension keeps the anchor outside this
// input; the caller moves only the caret.
func editStep(value string, caret int, in editInput) (string, int) {
	runes := []rune(value)
	caret = hvalue.Clamp(caret, 0, len(runes))
	selA, selB := in.selStart, in.selEnd
	if selA < 0 {
		selA = 0
	}
	if selB > len(runes) {
		selB = len(runes)
	}
	if sel := selB > selA; sel {
		// A word-delete with a selection deletes just the selection, like a plain backspace.
		if in.typed != "" || in.back || in.wordBack || in.wordFwd || in.op == editDelete {
			t := []rune(in.typed)
			out := make([]rune, 0, len(runes)-(selB-selA)+len(t))
			out = append(out, runes[:selA]...)
			out = append(out, t...)
			out = append(out, runes[selB:]...)
			return string(out), selA + len(t)
		}
		switch in.op {
		case editLeft:
			return value, selA // collapse to the selection's left edge
		case editRight:
			return value, selB // …or its right edge
		case editHome:
			return value, 0
		case editEnd:
			return value, len(runes)
		case editWordLeft:
			// A word jump over a selection collapses to that edge, then jumps.
			return value, wordDeleteBoundary(runes, selA)
		case editWordRight:
			return value, wordForwardBoundary(runes, selB)
		}
		return value, caret
	}
	switch {
	case in.typed != "":
		t := []rune(in.typed)
		out := make([]rune, 0, len(runes)+len(t))
		out = append(out, runes[:caret]...)
		out = append(out, t...)
		out = append(out, runes[caret:]...)
		return string(out), caret + len(t)
	case in.wordBack && caret > 0:
		// Ctrl+Backspace: delete the preceding whitespace and word run.
		start := wordDeleteBoundary(runes, caret)
		out := make([]rune, 0, len(runes)-(caret-start))
		out = append(out, runes[:start]...)
		out = append(out, runes[caret:]...)
		return string(out), start
	case in.wordFwd && caret < len(runes):
		// Ctrl+Delete: remove [caret, end of next word); the caret stays.
		end := wordForwardBoundary(runes, caret)
		out := make([]rune, 0, len(runes)-(end-caret))
		out = append(out, runes[:caret]...)
		out = append(out, runes[end:]...)
		return string(out), caret
	case in.back && caret > 0:
		out := make([]rune, 0, len(runes)-1)
		out = append(out, runes[:caret-1]...)
		out = append(out, runes[caret:]...)
		return string(out), caret - 1
	case in.op == editDelete && caret < len(runes):
		out := make([]rune, 0, len(runes)-1)
		out = append(out, runes[:caret]...)
		out = append(out, runes[caret+1:]...)
		return string(out), caret
	case in.op == editLeft && caret > 0:
		caret--
	case in.op == editRight && caret < len(runes):
		caret++
	case in.op == editHome:
		caret = 0
	case in.op == editEnd:
		caret = len(runes)
	case in.op == editWordLeft:
		caret = wordDeleteBoundary(runes, caret)
	case in.op == editWordRight:
		caret = wordForwardBoundary(runes, caret)
	}
	return value, caret
}

func (c *Ctx) textField(id WidgetID, r sdl.Rect, value string, placeholder string, mask bool, fb fieldOpts) (string, bool) {
	c.fieldSeq = append(c.fieldSeq, id) // Tab-cycle order = draw order
	hover := c.Hovering(r)
	if hover {
		c.cursor = sdl.CursorText
	}
	// Out-of-band changes (macro fill, palette template, own-echo IC clear) enter the history here so Ctrl+Z restores
	// them (fieldhistory.go).
	hist := c.fieldTrack(id, value)
	press := c.pressField(id, r)
	focused := c.focusID == id

	if !fb.bare {
		c.Fill(r, ColPanel)
		border := ColTextDim
		if focused {
			border = ColAccent
		}
		c.Border(r, border)
	}

	const padX = 6
	// The value interior, shrunk from the right by a ReserveFieldTail reservation; consumed here so only one field
	// honours it.
	avail := r.W - 2*padX - c.takeFieldTail(id)
	if avail < 0 {
		avail = 0
	}
	// maskOf maps a value to what is drawn (one '*' per rune when masked); caret math measures the display.
	maskOf := func(v string) string {
		if mask && v != "" {
			return strings.Repeat("*", utf8.RuneCountInString(v))
		}
		return v
	}
	if !focused && c.caretField == id {
		c.caretField = NoWidget // dropped focus → a future re-focus resets the caret to the end
	}
	if !focused && c.fieldScrollID == id {
		c.fieldScrollID, c.fieldScroll = NoWidget, 0 // …and the view goes back to head-aligned
	}

	enter := false
	if focused {
		// The caret defaults to the end on a focus change and is clamped every frame: the value can shrink while
		// focused (click-to-pair, macros).
		rc := utf8.RuneCountInString(value)
		if c.caretField != id {
			c.caret = rc
			c.caretField = id
			c.selAnchor = -1 // fresh focus: no selection
		}
		c.caret = hvalue.Clamp(c.caret, 0, rc)
		if c.selAnchor > rc {
			c.selAnchor = rc // value shrank under a live selection
		}
		// Ctrl+A becomes a real whole-value selection.
		if c.selectAll {
			c.selAnchor, c.caret = 0, rc
			c.selectAll = false
		}
		// Mouse: press places the caret and anchors a selection, holding drags the caret end, shift+press extends from
		// the caret. Measured through fieldRaster, the raster the field draws with, so non-Latin text maps clicks to
		// the right rune.
		if press || (c.capture == id && c.mouseDown) {
			pre := maskOf(value)
			preRaster := c.fieldRaster(fb, mask, pre)
			// Use the scroll this field was drawn with last frame, never a re-derived one: re-centring the caret moved
			// the text out from under a drag-selection. A field that does not own the sticky scroll was drawn
			// head-aligned, i.e. 0.
			preScroll := int32(0)
			if c.fieldScrollID == id {
				preScroll = c.fieldScroll
			}
			idx := c.fieldIndexAtX(pre, preRaster, c.mouseX-(r.X+padX)+preScroll)
			if press {
				if c.shiftHeld {
					if c.selAnchor < 0 {
						c.selAnchor = c.caret // shift+click: extend from the old caret
					}
				} else {
					c.selAnchor = idx
				}
			}
			c.caret = idx
		}
		// Double-click selects the word under the caret, triple-click the whole value; a masked field has no words.
		if c.dblClick && hover {
			if mask {
				c.selAnchor, c.caret = 0, rc
			} else {
				lo, hi := WordBoundsAt([]rune(value), c.caret)
				c.selAnchor, c.caret = lo, hi
			}
		}
		if c.tripleClick && hover {
			c.selAnchor, c.caret = 0, rc
		}
		// Ctrl+Z / Ctrl+Y (routed to undoReq/redoReq pre-screen) step this field's history, consumed even when the
		// stack is empty so the chord never reaches a z/y hotkey.
		if c.undoReq || c.redoReq {
			if snap, ok := hist.step(value, c.caret, c.redoReq); ok {
				value = snap.value
				rc = utf8.RuneCountInString(value)
				c.caret = snap.caret
				if c.caret > rc {
					c.caret = rc
				}
				c.selAnchor = -1
			}
			c.undoReq, c.redoReq = false, false
		}
		selLo, selHi := c.fieldSel(rc)
		if c.copyReq && !mask {
			if selLo < selHi { // copy the selection when one exists, else the whole value
				_ = sdl.SetClipboardText(string([]rune(value)[selLo:selHi]))
			} else if value != "" {
				_ = sdl.SetClipboardText(value)
			}
		}
		prevVal, prevCaret := value, c.caret // undo snapshot base for this frame's edits
		switch {
		case c.holdOn && c.holdAcc >= c.holdThreshold && !c.holdFired && value != "":
			// Hold-to-clear: the bound key (default Backspace) held past the threshold wipes the field.
			c.holdFired = true
			value, c.caret = "", 0
			c.selAnchor = -1
		case c.cutReq:
			if selLo < selHi { // native cut: copy + remove the SELECTION when one exists
				if !mask {
					_ = sdl.SetClipboardText(string([]rune(value)[selLo:selHi]))
				}
				value, c.caret = editStep(value, c.caret, editInput{op: editDelete, selStart: selLo, selEnd: selHi})
			} else {
				if value != "" && !mask {
					_ = sdl.SetClipboardText(value)
				}
				value, c.caret = "", 0
			}
			c.selAnchor = -1
			c.selectAll = false
		default:
			// wordBack is gated on the WordDelete pref here, at consumption: with the pref off a focused Ctrl+Backspace
			// is a consumed no-op and cannot reach a Ctrl+Backspace hotkey.
			in := editInput{
				typed:    c.typed + c.pasted,
				back:     c.backspace,
				wordBack: c.wordBack && c.wordDeleteOn,
				wordFwd:  c.wordFwdDel && c.wordDeleteOn,
			}
			switch c.keyPressed {
			case sdl.K_LEFT:
				in.op = editLeft
			case sdl.K_RIGHT:
				in.op = editRight
			case sdl.K_HOME:
				in.op = editHome
			case sdl.K_END:
				in.op = editEnd
			case sdl.K_DELETE:
				in.op = editDelete
			}
			// Ctrl+arrow jumps arrive on their own flags because a Ctrl chord never reaches keyPressed (HandleEvent's
			// ctrl branch returns). A plain arrow this frame wins.
			if in.op == editNone {
				switch {
				case c.wordLeft:
					in.op = editWordLeft
				case c.wordRight:
					in.op = editWordRight
				}
			}
			if in.typed != "" || in.back || in.wordBack || in.wordFwd || in.op != editNone {
				nav := in.op == editLeft || in.op == editRight || in.op == editHome || in.op == editEnd ||
					in.op == editWordLeft || in.op == editWordRight
				extend := nav && in.typed == "" && !in.back && !in.wordBack && !in.wordFwd && c.shiftHeld
				if extend {
					// Shift+arrow/Home/End fixes the anchor and moves only the caret.
					if c.selAnchor < 0 {
						c.selAnchor = c.caret
					}
				} else {
					in.selStart, in.selEnd = selLo, selHi // edits replace / plain nav collapses
				}
				value, c.caret = editStep(value, c.caret, in)
				if !extend {
					c.selAnchor = -1
				}
				switch c.keyPressed { // consume nav keys so char keybinds don't also fire
				case sdl.K_LEFT, sdl.K_RIGHT, sdl.K_HOME, sdl.K_END, sdl.K_DELETE:
					c.keyPressed = 0
				}
			}
		}
		if value != prevVal {
			hist.record(prevVal, prevCaret, value, time.Now()) // the field's own edits feed the history too
		}
		if c.enter {
			enter = true
		}
	}
	// Track the drawn value for the out-of-band detector in both branches; lastCaret is only a restore position.
	hist.lastKnown = value
	if focused {
		hist.lastCaret = c.caret
	}

	display := maskOf(value)
	// The fallback raster the value draws with (nil = single-font path), resolved once so caret x, full width and
	// scroll all use the glyph advances the draw blits.
	fbRaster := c.fieldRaster(fb, mask, display)
	show := display
	col := ColText
	if show == "" && !focused {
		show = placeholder
		col = ColTextDim
	}
	textY := r.Y + (r.H-int32(c.ChromeFace().Height()))/2
	// Horizontal scroll keeps the caret visible once the text overflows; unfocused or fitting fields stay head-aligned.
	fullW := c.fieldPrefixW(display, fbRaster, utf8.RuneCountInString(display))
	scroll, caretX := int32(0), int32(0)
	if focused {
		caretX = c.fieldPrefixW(display, fbRaster, c.caret)
		// Sticky: the view moves only when the caret would leave it. Ownership transfers on focus, so one field's
		// scroll is live.
		if c.fieldScrollID != id {
			c.fieldScrollID, c.fieldScroll = id, 0
		}
		c.fieldScroll = scrollKeep(c.fieldScroll, fullW, caretX, avail)
		scroll = c.fieldScroll
	}
	// At a fractional UI scale the focused ASCII field draws selection, value texture and caret device-exact
	// (devFieldValue): under a fractional SetScale the label would resample at a new phase every keystroke and the
	// caret width would flip between 2 and 3 device px. False at 100% and on the fallback-raster, placeholder and
	// unfocused paths.
	devExact := focused && fbRaster == nil && show == display && deviceExactText(c.textDevPct)

	// Selection highlight under the text: the anchor..caret range, measured through the raster the glyphs draw with.
	selX0, selX1, hasSel := int32(0), int32(0), false
	if focused {
		if selLo, selHi := c.fieldSel(utf8.RuneCountInString(display)); selLo < selHi {
			x0 := c.fieldPrefixW(display, fbRaster, selLo) - scroll
			x1 := c.fieldPrefixW(display, fbRaster, selHi) - scroll
			if x0 < 0 {
				x0 = 0
			}
			if x1 > avail {
				x1 = avail
			}
			if x1 > x0 {
				hasSel, selX0, selX1 = true, x0, x1
				if !devExact {
					c.Fill(sdl.Rect{X: r.X + padX + x0, Y: r.Y + fieldSelInset, W: x1 - x0, H: r.H - 2*fieldSelInset},
						selectionColor())
				}
			}
		}
	}
	if devExact {
		// One SetScale(1,1) bracket for selection, value texture and caret; it skips the scaled selection, value and
		// caret draws below. The caret uses the raw device prefix width (caretXDev) so it lands on the device glyph
		// edge.
		caretXDev := c.caretPixelXDev(show, c.caret)
		c.devFieldValue(r, padX, avail, scroll, caretXDev, textY, show, col, selX0, selX1, hasSel && focused, focused && c.caretOn)
		return value, enter
	}
	// When the field opted in (IC/OOC) and the text has a non-ASCII rune, draw through the per-glyph fallback raster so
	// emoji and non-Latin scripts show glyphs. Plain ASCII stays on the single-font path; caret math is approximate for
	// wide glyphs.
	drawn := false
	if fbRaster != nil && show == display {
		cp := c.PushClip(sdl.Rect{X: r.X + padX, Y: r.Y, W: avail, H: r.H})
		// DrawScaled: fbRaster comes from c.emojiRaster (fieldRaster), which rasterizes its device-sibling faces like
		// the log and showname raster.
		fbRaster.DrawScaled(c.Ren, fbRaster.TotalRunes(), r.X+padX-scroll, r.Y+(r.H-fbRaster.Height())/2, c.RenderScalePct(), &c.clipRect)
		c.PopClip(cp)
		drawn = true
	}
	// A non-ASCII placeholder (empty, unfocused) goes through the same raster on an opted-in field (fb.primary != nil),
	// keyed by the dim colour so value and placeholder rasters never collide.
	if !drawn && show == placeholder && show != "" && fb.primary != nil && !isASCII(show) {
		if m := c.emojiRaster(show, col, fb.primary, fb.emoji, false); m != nil {
			cp := c.PushClip(sdl.Rect{X: r.X + padX, Y: r.Y, W: avail, H: r.H})
			m.DrawScaled(c.Ren, m.TotalRunes(), r.X+padX, r.Y+(r.H-m.Height())/2, c.RenderScalePct(), &c.clipRect)
			c.PopClip(cp)
			drawn = true
		}
	}
	if !drawn {
		if scroll > 0 {
			// Clip to the field interior so the scrolled-off head does not spill left.
			cp := c.PushClip(sdl.Rect{X: r.X + padX, Y: r.Y, W: avail, H: r.H})
			c.Label(r.X+padX-scroll, textY, show, col)
			c.PopClip(cp)
		} else {
			c.LabelClipped(r.X+padX, textY, avail, show, col)
		}
	}
	if focused && c.caretOn {
		c.Fill(sdl.Rect{X: r.X + padX + caretX - scroll, Y: r.Y + fieldCaretInset, W: fieldCaretWLog, H: r.H - 2*fieldCaretInset}, ColText)
	}
	return value, enter
}

// devFieldValue draws a focused ASCII field's selection, value texture and caret device-exact at a fractional UI scale.
// It reads the renderer's scale, sets SetScale(1,1), draws rects projected by uiDeviceFromLogical (round half up), then
// restores scale and clip (app.go:4366-4378). Render thread, allocation-free: sdl.Rect values and Ctx scratch rects,
// because a &stackRect into a Ren call escapes through cgo. selX0/selX1 are interior-relative logical offsets, already
// clamped; hasSel/caretOn arrive ANDed with focus. caretXDev is the caret's prefix width in raw device px, added to the
// texture's device origin.
func (c *Ctx) devFieldValue(r sdl.Rect, padX, avail, scroll, caretXDev, textY int32, show string, col sdl.Color, selX0, selX1 int32, hasSel, caretOn bool) {
	dev := c.textDevPct
	// The device clip is the field interior in device px. Set the SDL clip directly, not PushClip: the mirror must keep
	// reflecting the ambient logical clip for Hovering(). The prior clip comes from the mirror.
	prevClip, prevOn := c.clipRect, c.clipOn
	clipX := uiDeviceFromLogical(r.X+padX, dev)
	clipY := uiDeviceFromLogical(r.Y, dev)
	clipRt := uiDeviceFromLogical(r.X+padX+avail, dev)
	clipBt := uiDeviceFromLogical(r.Y+r.H, dev)

	// Read the renderer's actual scale to restore it, then flip to 1:1.
	sx, sy := c.Ren.GetScale()
	c.cgoRect = sdl.Rect{X: clipX, Y: clipY, W: clipRt - clipX, H: clipBt - clipY}
	_ = c.Ren.SetScale(1, 1)
	_ = c.Ren.SetClipRect(&c.cgoRect)

	// Selection highlight under the text; both edges are projected independently.
	if hasSel && selX1 > selX0 {
		sx0 := uiDeviceFromLogical(r.X+padX+selX0, dev)
		sx1 := uiDeviceFromLogical(r.X+padX+selX1, dev)
		sTop := uiDeviceFromLogical(r.Y+fieldSelInset, dev)
		sBot := uiDeviceFromLogical(r.Y+r.H-fieldSelInset, dev)
		c.Fill(sdl.Rect{X: sx0, Y: sTop, W: sx1 - sx0, H: sBot - sTop}, selectionColor())
	}

	// ox is the value texture's device origin. The caret uses the same anchor: both are measured on the device face, so
	// caretXDev device px in is the glyph edge. Unit split: the caret uses raw device caretXDev; scroll and selection
	// edges stay on folded-logical widths, where a sub-pixel error only shifts the starting texture column.
	ox := uiDeviceFromLogical(r.X+padX-scroll, dev)

	// Value texture, blitted 1:1 from its device-sized cache entry at the projected origin, so it cannot shimmer as
	// scroll advances.
	if t, ok := c.textTexture(show, col, c.ChromeFace()); ok {
		oy := uiDeviceFromLogical(textY, dev)
		c.drawSrc = sdl.Rect{X: t.src.X, Y: t.src.Y, W: t.w, H: t.h}
		c.drawDst = sdl.Rect{X: ox, Y: oy, W: t.w, H: t.h} // device→device 1:1
		_ = c.Ren.Copy(t.tex, &c.drawSrc, &c.drawDst)
	}

	// Caret over the text at ox + caretXDev. Its width is fieldCaretWLog projected round half up, a constant integer
	// per scale. Y/H use the same fieldCaretInset.
	if caretOn {
		cx := ox + caretXDev
		cTop := uiDeviceFromLogical(r.Y+fieldCaretInset, dev)
		cBot := uiDeviceFromLogical(r.Y+r.H-fieldCaretInset, dev)
		cw := uiDeviceFromLogical(fieldCaretWLog, dev)
		c.Fill(sdl.Rect{X: cx, Y: cTop, W: cw, H: cBot - cTop}, ColText)
	}

	// Restore the ambient render scale first (SDL clip rects are in scaled coordinates), then the prior clip as PopClip
	// would.
	_ = c.Ren.SetScale(sx, sy)
	if prevOn {
		c.cgoRect = prevClip
		_ = c.Ren.SetClipRect(&c.cgoRect)
	} else {
		_ = c.Ren.SetClipRect(nil)
	}
}

// isASCII reports whether s is all 7-bit ASCII, which keeps a plain field on the single-font path.
func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= asciiLimit {
			return false
		}
	}
	return true
}

// fieldRaster returns the fallback raster a text field draws its value with (nil = single-font path), shared by the
// draw and every caret/scroll measurement.
func (c *Ctx) fieldRaster(fb fieldOpts, mask bool, display string) *render.MessageRaster {
	if fb.primary == nil || mask || display == "" || isASCII(display) {
		return nil
	}
	return c.emojiRaster(display, ColText, fb.primary, fb.emoji, false)
}

// fieldPrefixW is the logical width of display's first n runes as the field draws them: the raster's advances when one
// is in play, else the chrome font. On the ASCII path at a fractional scale it measures the device face and folds back,
// so caret, scroll and selection agree. At 100% it uses the logical widthCache.
func (c *Ctx) fieldPrefixW(display string, m *render.MessageRaster, n int) int32 {
	if m != nil {
		return m.PrefixWidth(n)
	}
	if deviceExactText(c.textDevPct) {
		return uiLogicalFromDevice(c.caretPixelXDev(display, n), c.textDevPct)
	}
	return c.caretPixelX(display, n)
}

// fieldIndexAtX maps a click x (relative to the text's left edge) to the nearest rune boundary under the draw metrics.
func (c *Ctx) fieldIndexAtX(display string, m *render.MessageRaster, relX int32) int {
	if m == nil {
		if deviceExactText(c.textDevPct) {
			// Hit-test on the same device-face metric as the caret and selection.
			return c.caretIndexAtXDev(display, relX)
		}
		return c.caretIndexAtX(display, relX)
	}
	if relX <= 0 {
		return 0
	}
	n := m.TotalRunes()
	prevW := int32(0)
	for i := 1; i <= n; i++ {
		w := m.PrefixWidth(i)
		if relX < (prevW+w)/2 {
			return i - 1
		}
		prevW = w
	}
	return n
}

// fieldCaretMarginPx is how much text scrollKeep keeps visible past the caret when it must move the view; a hard 0
// would re-scroll on every keystroke. Logical px.
const fieldCaretMarginPx = int32(16)

// scrollKeep is the sticky keep-the-caret-visible scroll: it returns cur while the caret is inside the interior,
// otherwise moves the view the smallest distance that brings it back (plus fieldCaretMarginPx). Clamped to [0,
// fullW-avail]. Re-centring each frame moved the pressed glyph mid-click or mid-drag.
func scrollKeep(cur, fullW, caretX, avail int32) int32 {
	if fullW <= avail || avail <= 0 {
		return 0 // it all fits: head-aligned, no scroll state to keep
	}
	maxScroll := fullW - avail
	s := cur
	s = hvalue.Clamp(s, 0, maxScroll)
	// The margin never exceeds half the interior, or the two clamps below would oscillate on a narrow box.
	margin := fieldCaretMarginPx
	if half := avail / 2; margin > half {
		margin = half
	}
	if caretX-s < margin { // caret ran off the left edge
		s = caretX - margin
	}
	if caretX-s > avail-margin { // …or the right one
		s = caretX - (avail - margin)
	}
	if s < 0 {
		s = 0
	}
	if m := fullW - avail; s > m {
		s = m
	}
	return s
}

// firstRunes is the first n runes of text.
func firstRunes(text string, n int) string {
	for i := range text {
		if n == 0 {
			return text[:i]
		}
		n--
	}
	return text
}

// caretPixelX is the x-pixel offset of the caret (a rune index) within display.
func (c *Ctx) caretPixelX(display string, caret int) int32 {
	if caret <= 0 || display == "" {
		return 0
	}
	return c.TextWidth(firstRunes(display, caret))
}

// caretIndexAtX returns the rune index nearest pixel relX (relative to the text's left edge), measured on display.
func (c *Ctx) caretIndexAtX(display string, relX int32) int {
	if relX <= 0 || display == "" {
		return 0
	}
	runes := []rune(display)
	prevW := int32(0)
	for i := 1; i <= len(runes); i++ {
		w := c.TextWidth(string(runes[:i]))
		if relX < (prevW+w)/2 {
			return i - 1
		}
		prevW = w
	}
	return len(runes)
}

// caretPixelXDev is caretPixelX on the device chrome face, in raw device px. The caret draw consumes it directly and
// fieldPrefixW folds it for scroll/selection. Only reached at a fractional scale. Returns early so an empty focused
// field stays zero-alloc.
func (c *Ctx) caretPixelXDev(display string, caret int) int32 {
	if caret <= 0 || display == "" {
		return 0
	}
	return c.devTextWidth(firstRunes(display, caret))
}

// caretIndexAtXDev is caretIndexAtX on the device-face metric folded to logical: relX is a logical click offset,
// matched against the same folded widths the caret and selection use.
func (c *Ctx) caretIndexAtXDev(display string, relX int32) int {
	if relX <= 0 || display == "" {
		return 0
	}
	runes := []rune(display)
	prevW := int32(0)
	for i := 1; i <= len(runes); i++ {
		w := uiLogicalFromDevice(c.devTextWidth(string(runes[:i])), c.textDevPct)
		if relX < (prevW+w)/2 {
			return i - 1
		}
		prevW = w
	}
	return len(runes)
}

// SetHoldClear stamps the hold-to-clear config for the frame; accumulation runs in BeginFrame and the focused field
// clears.
func (c *Ctx) SetHoldClear(on bool, key sdl.Keycode, threshold time.Duration) {
	c.holdOn, c.holdKey, c.holdThreshold = on, key, threshold
}

// SetWordDelete stamps the Ctrl+Backspace word-delete pref for the frame; textField gates the captured chord on it at
// consumption.
func (c *Ctx) SetWordDelete(on bool) {
	c.wordDeleteOn = on
}

// keyHeld reports whether key is physically down via SDL's live keyboard state, correct even after a missed KEYUP.
func (c *Ctx) keyHeld(key sdl.Keycode) bool {
	if key == sdl.K_UNKNOWN {
		return false
	}
	sc := sdl.GetScancodeFromKey(key)
	state := sdl.GetKeyboardState()
	return int(sc) < len(state) && state[sc] != 0
}

// ddDraw is one deferred dropdown overlay: geometry resolves at Dropdown call time, FinishFrame only paints, so the
// list stacks above later widgets.
type ddDraw struct {
	list    sdl.Rect
	options []string
	cur     int
	scroll  int32
	rowH    int32
	thumbW  int32                     // per-row thumbnail strip width (0 = text-only)
	thumb   func(idx int, r sdl.Rect) // paints the idx-th row's thumbnail (deferred, in FinishFrame)
}

// ddMaxVisibleRows caps an open dropdown list's height; longer lists wheel-scroll.
const ddMaxVisibleRows = 12

// ddNoRow is "the press was not on a row of the open list".
const ddNoRow = -1

// Dropdown is a click-to-open selector. Closed, it shows the current or pending wheel pick and a chevron; open, the list
// paints above everything and the pointer is modally captured. Returns the (possibly new) index and whether it changed.
func (c *Ctx) Dropdown(id WidgetID, r sdl.Rect, options []string, cur int) (int, bool) {
	return c.dropdownEx(id, r, options, cur, 0, 0, nil)
}

// DropdownThumbs is Dropdown with a thumbnail strip on each open row: rowHWant is the open-row height, thumbW the strip
// width, and thumb paints the idx-th image in FinishFrame on the render thread, so on-demand cachedPage/Prefetch is
// safe.
func (c *Ctx) DropdownThumbs(id WidgetID, r sdl.Rect, options []string, cur int, rowHWant, thumbW int32, thumb func(idx int, r sdl.Rect)) (int, bool) {
	return c.dropdownEx(id, r, options, cur, rowHWant, thumbW, thumb)
}

// dropdownPick is one closed-dropdown wheel pick; id == NoWidget means the slot is empty.
type dropdownPick struct {
	id      WidgetID
	index   int
	elapsed time.Duration
	drawn   bool // its dropdown was drawn this pass
}

// keepIfDrawn empties the slot when its dropdown missed a whole draw pass, so a pick never applies on a later screen.
func (p *dropdownPick) keepIfDrawn() {
	if !p.drawn {
		*p = dropdownPick{}
	}
	p.drawn = false
}

// takeDropdownPick returns a finished or settled pick for id once, leaving a newer pending pick intact.
func (c *Ctx) takeDropdownPick(id WidgetID, cur, optionCount int) (int, bool, bool) {
	if id != NoWidget && c.ddFinishedPick.id == id {
		next := hvalue.Clamp(c.ddFinishedPick.index, 0, optionCount-1)
		c.ddFinishedPick = dropdownPick{}
		return next, next != cur, true
	}
	if id != NoWidget && c.ddPendingPick.id == id && c.ddPendingPick.elapsed >= dropdownWheelSettle {
		next := hvalue.Clamp(c.ddPendingPick.index, 0, optionCount-1)
		c.ddPendingPick = dropdownPick{}
		return next, next != cur, true
	}
	return cur, false, false
}

// finishDropdownPick moves the active pick to the single finished slot.
func (c *Ctx) finishDropdownPick() {
	if c.ddPendingPick.id == NoWidget {
		return
	}
	c.ddFinishedPick = c.ddPendingPick
	c.ddFinishedPick.elapsed = 0
	c.ddFinishedPick.drawn = true // its owner may already have drawn this pass
	c.ddPendingPick = dropdownPick{}
}

// wheelDropdownPick applies ticks to a closed dropdown, flushing a different dropdown's active pick first.
func (c *Ctx) wheelDropdownPick(id WidgetID, base, optionCount int, ticks int32) {
	if id == NoWidget {
		return
	}
	if c.ddPendingPick.id != NoWidget && c.ddPendingPick.id != id {
		c.finishDropdownPick()
	}
	base = hvalue.Clamp(base, 0, optionCount-1)
	next := hvalue.Clamp(base-int(ticks), 0, optionCount-1)
	if c.ddPendingPick.id == id {
		c.ddPendingPick.index = next
		c.ddPendingPick.elapsed = 0
		return
	}
	if next != base {
		c.ddPendingPick = dropdownPick{id: id, index: next, drawn: true}
	}
}

func (c *Ctx) dropdownEx(id WidgetID, r sdl.Rect, options []string, cur int, rowHWant, thumbW int32, thumb func(idx int, r sdl.Rect)) (int, bool) {
	if len(options) == 0 {
		if c.ddPendingPick.id == id {
			c.ddPendingPick = dropdownPick{}
		}
		if c.ddFinishedPick.id == id {
			c.ddFinishedPick = dropdownPick{}
		}
		return cur, false
	}
	if cur < 0 || cur >= len(options) {
		cur = 0
	}
	open := c.ddOpen == id
	var control PressResult
	if !open {
		control = c.Pressable(id, r, PressOpts{})
	}
	next, changed, reported := c.takeDropdownPick(id, cur, len(options))
	if c.ddPendingPick.id == id {
		c.ddPendingPick.drawn = true
	}
	if c.ddFinishedPick.id == id {
		c.ddFinishedPick.drawn = true
	}
	shown := cur
	if reported {
		shown = next
	}
	if c.ddPendingPick.id == id {
		shown = hvalue.Clamp(c.ddPendingPick.index, 0, len(options)-1)
	}
	if !open {
		if ticks := c.takeWheel(c.Hovering(r)); ticks != 0 {
			c.wheelDropdownPick(id, shown, len(options), ticks)
			if c.ddPendingPick.id == id {
				shown = c.ddPendingPick.index
			}
		}
		if control.Clicked && c.ddPendingPick.id == id {
			c.finishDropdownPick()
		}
	}

	// Closed control: button chrome with the pick and a chevron.
	bg := ColPanel
	if control.Hover || open {
		bg = ColPanelHi
	}
	if !c.bareBox {
		c.Fill(r, bg)
		c.Border(r, ColAccent)
	}
	labelX := r.X + ddTextPadX
	if thumbW > 0 && thumb != nil { // a thumbnail of the CURRENT pick on the closed control, sized to its height
		const aspectW, aspectH = 4, 3
		tw := (r.H - 2*ddThumbInset) * aspectW / aspectH
		thumb(shown, sdl.Rect{X: r.X + ddThumbInset, Y: r.Y + ddThumbInset, W: tw, H: r.H - 2*ddThumbInset})
		labelX = r.X + ddThumbInset + tw + ddThumbGap
	}
	// The pick can be server or user text, so it goes through the covering path; plain ASCII keeps the texture blit.
	c.labelCoveringCentered(labelX, r.Y, r.H, r.X+r.W-ddArrowLane-labelX, options[shown], ColText)
	if !c.bareBox {
		c.Label(r.X+r.W-ddArrowX, r.Y+(r.H-int32(c.ChromeFace().Height()))/2, "▾", ColTextDim)
	}

	if !open {
		if control.Clicked {
			c.ddOpen = id
			c.ddScroll = 0
		}
		return next, changed
	}

	// Open geometry: as wide as the widest option, below the control, flipped above at the window bottom, shifted left
	// at the right edge.
	rowH := r.H
	rowH = max(rowH, int32(c.ChromeFace().Height())+ddRowPad)
	if rowHWant > rowH { // thumbnail rows want to be taller than the closed control
		rowH = rowHWant
	}
	visible := int32(len(options))
	if visible > ddMaxVisibleRows {
		visible = ddMaxVisibleRows
	}
	listW := r.W
	for _, o := range options {
		if w := c.TextWidth(o) + ddArrowLane + thumbW; w > listW { // leave room for the thumbnail strip
			listW = w
		}
	}
	list := sdl.Rect{X: r.X, Y: r.Y + r.H, W: listW, H: visible * rowH}
	if outW, outH, err := c.Ren.GetOutputSize(); err == nil {
		if limit := c.toLogical(outH); list.Y+list.H > limit && r.Y-list.H >= 0 {
			list.Y = r.Y - list.H
		}
		if limit := c.toLogical(outW); list.X+list.W > limit {
			list.X = limit - list.W
		}
	}

	// Modal capture: while open the dropdown owns the pointer until close releases it (next BeginFrame), so Hovering()
	// is blank for every other widget. The dropdown itself uses raw PointIn().
	c.modalOn = true
	// Publish the open list rect for the app's floating-panel pointer blocking: the list paints above the floating panels, so input must follow
	// while the cursor is over it.
	c.ddOpenList = list

	// Wheel scrolls long lists (raw hit test, since Hovering() is blocked while open).
	contentH := int32(len(options)) * rowH
	if ticks := c.takeWheel(PointIn(c.mouseX, c.mouseY, list)); ticks != 0 {
		c.ddScroll -= ticks * rowH
	}
	if max := contentH - list.H; c.ddScroll > max {
		c.ddScroll = max
	}
	if c.ddScroll < 0 {
		c.ddScroll = 0
	}

	// Interaction resolves now; painting defers. The open list takes every new press, so its release clicks nothing
	// else. A press on the control or away from the list closes it; a row is picked by a press and release on it.
	// Raw hit tests: the dropdown owns the pointer, past the blocking.
	if c.pressFresh && c.capture != id {
		c.capture = id
		c.ddPressRow = ddNoRow
		if PointIn(c.downX, c.downY, list) {
			c.ddPressRow = int((c.downY - list.Y + c.ddScroll) / rowH)
		} else {
			c.ddOpen = NoWidget
			c.modalRelease = true
		}
	}
	if c.clicked && c.capture == id && c.ddOpen == id {
		c.clicked = false
		idx := int((c.mouseY - list.Y + c.ddScroll) / rowH)
		if PointIn(c.mouseX, c.mouseY, list) && idx == c.ddPressRow && idx >= 0 && idx < len(options) {
			next, changed = idx, idx != cur
			c.ddOpen = NoWidget
			c.modalRelease = true
		}
	}
	c.ddDraws = append(c.ddDraws, ddDraw{
		list: list, options: options, cur: next, scroll: c.ddScroll, rowH: rowH,
		thumbW: thumbW, thumb: thumb,
	})
	c.ddHitID, c.ddHitList, c.ddHitRowH, c.ddHitScroll, c.ddHitRows = id, list, rowH, c.ddScroll, len(options)
	return next, changed
}

// DropdownRowRightClicked reports the row index under the pointer when the open list for id was right-clicked, and
// consumes the click so it cannot leak to a widget under the list. Row hit-testing lives in dropdownEx, so this is the
// only way to get a per-row secondary action. Call it in the same frame, right after Dropdown/DropdownThumbs.
func (c *Ctx) DropdownRowRightClicked(id WidgetID) (int, bool) {
	if !c.rightClicked || id == NoWidget || c.ddHitID != id || c.ddOpen != id {
		return 0, false
	}
	if !PointIn(c.mouseX, c.mouseY, c.ddHitList) { // raw hit test: the open list owns the pointer
		return 0, false
	}
	if c.ddHitRowH <= 0 {
		return 0, false
	}
	idx := int((c.mouseY - c.ddHitList.Y + c.ddHitScroll) / c.ddHitRowH)
	if idx < 0 || idx >= c.ddHitRows {
		return 0, false
	}
	c.rightClicked = false
	return idx, true
}

// FinishFrame paints deferred overlays (open dropdown lists). Call after every screen draw of the frame. Tooltip arms a
// one-line hover hint for rect r; DrawTooltip paints it near the cursor at end of frame. It is skipped while a dropdown
// owns the pointer.
func (c *Ctx) Tooltip(r sdl.Rect, text string) {
	if text != "" && !c.modalOn && c.Hovering(r) {
		c.tipText = text
		c.tipAnchor = UnionRect(r, c.tipGroup)
	}
}

// TooltipGroup declares the surface a run of child tooltips belongs to, so the hint stays clear of the whole surface.
// Set it before the children and clear it with TooltipGroup(sdl.Rect{}) after.
func (c *Ctx) TooltipGroup(r sdl.Rect) { c.tipGroup = r }

// tooltipDwell is how long the pointer must rest on a TooltipAfter target before its hint shows.
const tooltipDwell = 2 * time.Second

// TooltipAfter is Tooltip with a dwell: the hint shows after the pointer rests on r (keyed by id) for tooltipDwell.
func (c *Ctx) TooltipAfter(id WidgetID, r sdl.Rect, text string) {
	c.TooltipAfterDelay(id, r, text, tooltipDwell)
}

// TooltipAfterDelay is TooltipAfter with a caller-chosen dwell. One shared timer (tipHoverID/tipHoverSince) backs both;
// moving off r or to another id resets it.
func (c *Ctx) TooltipAfterDelay(id WidgetID, r sdl.Rect, text string, delay time.Duration) {
	if text == "" || c.modalOn || !c.Hovering(r) {
		if c.tipHoverID == id {
			c.tipHoverID = NoWidget
		}
		return
	}
	if c.tipHoverID != id {
		c.tipHoverID = id
		c.tipHoverSince = time.Now()
		c.tipHoverDelay = delay // NextHoverDue schedules the wake off this
		return
	}
	if time.Since(c.tipHoverSince) >= delay {
		c.tipText = text
		c.tipAnchor = UnionRect(r, c.tipGroup)
	}
}

const (
	tooltipMargin = 8   // keep the tooltip box this far inside the window edges
	tooltipPad    = 6   // inner padding around the text
	tooltipLineH  = 18  // wrapped-line pitch
	tooltipMaxLn  = 10  // line cap so a huge description can't wallpaper the screen (WrapText ellipsizes)
	tooltipMaxW   = 460 // preferred max text width before it word-wraps
)

// tipBox places a tooltip of size boxW×boxH near the cursor (mx,my): offset to the lower-right, flipped on overflow,
// then clamped so the whole box stays inside the w×h window. Pure. avoid is the armed tip's anchor (Ctx.tipAnchor).
// tipBox tries the four cursor-relative corners, then two flush placements clear of avoid, and takes the first fully
// on-screen and clear of it. If none qualifies it returns the cursor-relative result, so on-screen always wins. A zero
// avoid gives the cursor-relative placement.
func tipBox(mx, my, boxW, boxH, w, h int32, avoid sdl.Rect) sdl.Rect {
	base := tipBoxDefault(mx, my, boxW, boxH, w, h)
	if avoid.W <= 0 || avoid.H <= 0 {
		return base
	}
	if _, hit := base.Intersect(&avoid); !hit {
		return base
	}
	// Alternatives in order: the other three cursor corners, then flush above and below avoid. The flush ones serve a
	// bottom-corner icon strip, where every cursor-relative corner lands on the strip's neighbours.
	for _, cand := range [...]sdl.Rect{
		tipBoxAt(mx+tipRightX, my-boxH-tipAboveY, boxW, boxH, w, h),
		tipBoxAt(mx-boxW-tipLeftX, my+tipBelowY, boxW, boxH, w, h),
		tipBoxAt(mx-boxW-tipLeftX, my-boxH-tipAboveY, boxW, boxH, w, h),
		tipBoxAt(base.X, avoid.Y-boxH-tooltipMargin, boxW, boxH, w, h),
		tipBoxAt(base.X, avoid.Y+avoid.H+tooltipMargin, boxW, boxH, w, h),
	} {
		if _, hit := cand.Intersect(&avoid); !hit {
			return cand
		}
	}
	return base // nothing dodges it: staying on-screen wins over staying clear
}

// tipBoxDefault is the cursor-relative placement: offset to the lower-right, flip on overflow, then clamp.
func tipBoxDefault(mx, my, boxW, boxH, w, h int32) sdl.Rect {
	x := mx + tipRightX
	if x+boxW > w-tooltipMargin {
		x = mx - boxW - tipLeftX // flip left of the pointer
	}
	if x+boxW > w-tooltipMargin {
		x = w - tooltipMargin - boxW // still over (box wider than the flip room): pin to the right edge
	}
	if x < tooltipMargin {
		x = tooltipMargin
	}
	y := my + tipBelowY
	if y+boxH > h-tooltipMargin {
		y = my - boxH - tipAboveY // flip above the pointer
	}
	if y+boxH > h-tooltipMargin {
		y = h - tooltipMargin - boxH
	}
	if y < tooltipMargin {
		y = tooltipMargin
	}
	return sdl.Rect{X: x, Y: y, W: boxW, H: boxH}
}

// tipBoxAt clamps one candidate top-left inside the window; every alternative shares it so none can escape the window.
func tipBoxAt(x, y, boxW, boxH, w, h int32) sdl.Rect {
	if x+boxW > w-tooltipMargin {
		x = w - tooltipMargin - boxW
	}
	if x < tooltipMargin {
		x = tooltipMargin
	}
	if y+boxH > h-tooltipMargin {
		y = h - tooltipMargin - boxH
	}
	if y < tooltipMargin {
		y = tooltipMargin
	}
	return sdl.Rect{X: x, Y: y, W: boxW, H: boxH}
}

// DrawTooltip paints the armed hover hint near the cursor. Long text word-wraps to a capped width (cached in
// tipWrapText/W) and the box is clamped on-screen. Called last in the frame.
func (c *Ctx) DrawTooltip(w, h int32) {
	if c.tipText == "" {
		return
	}
	// Wrap to the smaller of the preferred max and the window width (minus margins/pad).
	maxW := int32(tooltipMaxW)
	if lim := w - 2*tooltipMargin - 2*tooltipPad; maxW > lim {
		maxW = lim
	}
	maxW = max(maxW, tooltipMinW)
	if c.tipWrapText != c.tipText || c.tipWrapW != maxW { // re-wrap only when the text or width changed
		c.tipWrapLn = c.WrapText(c.tipText, maxW, tooltipMaxLn)
		c.tipWrapText, c.tipWrapW = c.tipText, maxW
	}
	lines := c.tipWrapLn
	if len(lines) == 0 {
		return
	}
	boxW := int32(0)
	for _, ln := range lines {
		if tw := c.TextWidth(ln); tw > boxW {
			boxW = tw
		}
	}
	boxW += 2 * tooltipPad
	boxH := int32(len(lines))*tooltipLineH + 2*tooltipPad
	box := tipBox(c.mouseX, c.mouseY, boxW, boxH, w, h, c.tipAnchor)
	c.Fill(box, sdl.Color{A: tooltipBgAlpha})
	c.Border(box, ColAccent)
	ty := box.Y + tooltipPad
	for _, ln := range lines {
		c.Label(box.X+tooltipPad, ty, ln, ColText)
		ty += tooltipLineH
	}
}

func (c *Ctx) FinishFrame() {
	c.applyCursor()
	for i := range c.ddDraws {
		d := &c.ddDraws[i]
		c.Fill(d.list, ColPanel)
		c.Border(d.list, ColAccent)
		y := d.list.Y - d.scroll
		for idx, opt := range d.options {
			row := sdl.Rect{X: d.list.X, Y: y, W: d.list.W, H: d.rowH}
			y += d.rowH
			if row.Y+row.H <= d.list.Y || row.Y >= d.list.Y+d.list.H {
				continue
			}
			switch {
			case idx == d.cur:
				c.Fill(row, sdl.Color{R: ColAccent.R, G: ColAccent.G, B: ColAccent.B, A: ddCurrentAlpha})
			case c.Hovering(row):
				c.Fill(row, ColPanelHi)
			}
			labelX := row.X + ddTextPadX
			if d.thumbW > 0 && d.thumb != nil { // thumbnail strip down the left; text shifts past it
				d.thumb(idx, sdl.Rect{X: row.X + ddThumbInset, Y: row.Y + ddThumbInset, W: d.thumbW, H: d.rowH - 2*ddThumbInset})
				labelX = row.X + d.thumbW + ddListThumbGap
			}
			// Same as the closed control: an open row can show a saved showname or server name, so it must not box.
			c.labelCoveringCentered(labelX, row.Y, d.rowH, row.X+row.W-labelX-ddTextPadX, opt, ColText)
		}
	}
	c.ddDraws = c.ddDraws[:0]
}

// WrapText greedily word-wraps s to maxW pixels in the chrome font, capped at maxLines (the last gains an ellipsis).
// Widths use the TextWidth memo; callers cache the result per string.
func (c *Ctx) WrapText(s string, maxW int32, maxLines int) []string {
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
		if c.TextWidth(candidate) <= maxW || line == "" {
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

// thumbDrag is a slider's or scrollbar's geometry along the axis its thumb moves on.
type thumbDrag struct {
	mouse, press int32 // the cursor now, and where the button went down
	track, thumb int32 // the track's start and the thumb's length
	span         int32 // how far the thumb can travel
}

// dragThumb returns the value after this frame's drag. Only a press that began on the control takes it. A press on the
// thumb moves it from where it is; one on the bare track brings the thumb's centre there first.
func (c *Ctx) dragThumb(id WidgetID, grab sdl.Rect, value, maxVal int32, d thumbDrag) int32 {
	if !c.mouseDown || d.span <= 0 {
		return value
	}
	if c.takePress(id, grab) {
		c.dragFrom = value
		if at := d.press - d.track - value*d.span/maxVal; at < 0 || at >= d.thumb {
			c.dragFrom = hvalue.Clamp(d.press-d.track-d.thumb/2, 0, d.span) * maxVal / d.span
		}
	}
	if c.capture != id {
		return value
	}
	return hvalue.Clamp(c.dragFrom+(d.mouse-d.press)*maxVal/d.span, 0, maxVal)
}

// VScrollbar draws a proportional vertical scrollbar and returns the scroll offset, updated by thumb drags: pressing
// the track centres the thumb there. content and visible are pixel heights; the result is clamped to [0,
// content-visible]. Draws nothing when everything fits.
func (c *Ctx) VScrollbar(id WidgetID, track sdl.Rect, scroll, content, visible int32) int32 {
	// A degenerate panel gives visible <= 0; with empty content maxScroll is positive and thumbH divides by zero. Guard
	// both: nothing scrolls or draws without content or a viewport.
	if content <= 0 || visible <= 0 {
		return 0
	}
	maxScroll := content - visible
	if maxScroll <= 0 {
		return 0
	}
	scroll = hvalue.Clamp(scroll, 0, maxScroll)

	thumbH := track.H * visible / content
	thumbH = min(max(thumbH, scrollThumbMinPx), track.H) // a track shorter than the minimum thumb: the thumb fills it
	span := track.H - thumbH

	grab := sdl.Rect{X: track.X - scrollGrabSlopPx, Y: track.Y, W: track.W + 2*scrollGrabSlopPx, H: track.H}
	scroll = c.dragThumb(id, grab, scroll, maxScroll, thumbDrag{mouse: c.mouseY, press: c.downY, track: track.Y, thumb: thumbH, span: span})

	if !c.bareBox {
		c.Fill(track, ColPanel)
	}
	thumbY := track.Y + scroll*span/maxScroll
	col := sliderIdleThumbColor()
	if c.bareBox {
		col = ColLineHi
	}
	if c.capture == id || c.thumbHover(grab) {
		col = ColAccent
	}
	c.Fill(sdl.Rect{X: track.X, Y: thumbY, W: track.W, H: thumbH}, col)
	return scroll
}

// Slider draws a horizontal value slider over [0, maxVal] and returns the value. Like VScrollbar it is drag-captured by
// id and hover-gated, and mouse-down on the track jumps the thumb. Any int in range. sliderWheelDivisor sets the wheel
// step to 1/100 of the range (at least 1), so percent sliders step by 1.
const sliderWheelDivisor = 100

func (c *Ctx) Slider(id WidgetID, track sdl.Rect, value, maxVal int32) int32 {
	if maxVal <= 0 {
		return 0
	}
	value = hvalue.Clamp(value, 0, maxVal)
	const sliderThumbW = 10
	span := track.W - sliderThumbW
	if span < 0 {
		span = 0
	}
	grab := sdl.Rect{X: track.X - scrollGrabSlopPx, Y: track.Y - scrollGrabSlopPx, W: track.W + 2*scrollGrabSlopPx, H: track.H + 2*scrollGrabSlopPx}
	value = c.dragThumb(id, grab, value, maxVal, thumbDrag{mouse: c.mouseX, press: c.downX, track: track.X, thumb: sliderThumbW, span: span})
	// Wheel over the track nudges the value by 1/sliderWheelDivisor of the range, at least 1. Claiming the wheel keeps
	// the page beneath from scrolling.
	if ticks := c.takeWheel(c.Hovering(grab)); ticks != 0 {
		step := maxVal / sliderWheelDivisor
		if step < 1 {
			step = 1
		}
		value += ticks * step
		value = hvalue.Clamp(value, 0, maxVal)
	}
	c.Fill(track, ColPanel)
	thumbX := track.X
	if span > 0 {
		thumbX = track.X + value*span/maxVal
	}
	if thumbX > track.X { // filled portion left of the thumb reads as "level"
		c.Fill(sdl.Rect{X: track.X, Y: track.Y, W: thumbX - track.X, H: track.H}, ColPanelHi)
	}
	col := sliderIdleThumbColor()
	if c.capture == id || c.thumbHover(grab) {
		col = ColAccent
	}
	c.Fill(sdl.Rect{X: thumbX, Y: track.Y, W: sliderThumbW, H: track.H}, col)
	return value
}

// HoverPreview tracks dwell time on a widget id and returns true when the full-size preview should show: after the
// hover dwell, or instantly on right-click. The Settings previews toggle gates only the dwell path.
func (c *Ctx) HoverPreview(id WidgetID, r sdl.Rect) bool {
	if !c.Hovering(r) {
		if c.hoverID == id {
			c.hoverID = NoWidget
		}
		return false
	}
	c.hoverRect = r // remember the hovered trigger's rect for the close-on-leave corridor
	if c.rightClicked {
		c.hoverID = id // pin it so close-on-leave keeps the box up after an instant open
		return true
	}
	if !c.hoverPreviewOn {
		// Dwell disabled: never start a preview from hover. hoverID is left alone so a right-click-opened box keeps its
		// trigger (close-on-leave); each trigger clears its own id when the cursor leaves.
		return false
	}
	if c.hoverID != id {
		c.hoverID = id
		c.hoverSince = time.Now()
		return false
	}
	return time.Since(c.hoverSince) >= c.hoverPreviewDelay
}

// SetHoverPreview stamps the per-frame sprite-preview config (enabled + dwell); App.Frame calls it before any screen.
func (c *Ctx) SetHoverPreview(on bool, delay time.Duration) {
	c.hoverPreviewOn = on
	c.hoverPreviewDelay = delay
}

// Destroy frees cached textures and fonts.
func (c *Ctx) Destroy() {
	for i, cur := range c.cursors {
		cur.Destroy()
		c.cursors[i] = nil
	}
	c.PurgeTextCache()
	for _, s := range []*fontSet{&c.chatSet, &c.logSet, &c.listSet} {
		for _, f := range s.fonts {
			if f != c.font && f != nil {
				f.Close()
			}
		}
		s.fonts = nil
	}
	// Device-scaled sets share c.fontDev for their non-shared faces.
	for _, s := range []*fontSet{&c.chatSetDev, &c.logSetDev, &c.listSetDev} {
		for _, f := range s.fonts {
			if f != c.fontDev && f != nil {
				f.Close()
			}
		}
		s.fonts = nil
	}
	c.dropThemeElemSets() // per-element theme sets (#39), same close-guards
	// Device chrome faces close only when not sharing the logical faces (at 100% they share).
	if c.fontDev != nil && c.fontDev != c.font {
		c.fontDev.Close()
	}
	if c.fontBigDev != nil && c.fontBigDev != c.fontBig {
		c.fontBigDev.Close()
	}
	if c.font != nil {
		c.font.Close()
	}
	if c.fontBig != nil {
		c.fontBig.Close()
	}
}

// insertRunesAt returns s with code spliced in at rune offset at (clamped). Pure, so a test can drive it.
func insertRunesAt(s string, at int, code string) string {
	rs := []rune(s)
	at = hvalue.Clamp(at, 0, len(rs))
	out := make([]rune, 0, len(rs)+utf8.RuneCountInString(code))
	out = append(out, rs[:at]...)
	out = append(out, []rune(code)...)
	out = append(out, rs[at:]...)
	return string(out)
}

// InsertAtCaret returns value with code inserted at the caret of field id and moves the caret past it; false, with value
// unchanged, when id is not the focused field or its caret is not inside value.
func (c *Ctx) InsertAtCaret(id WidgetID, value, code string) (string, bool) {
	if c.focusID != id || c.caret < 0 || c.caret > utf8.RuneCountInString(value) {
		return value, false
	}
	value = insertRunesAt(value, c.caret, code)
	c.selAnchor = -1 // the inserted code is not selected; the caret follows it
	c.caret += utf8.RuneCountInString(code)
	return value, true
}

// Resize grip geometry: gripDots dots of gripDot px, gripDotStep apart, the first gripDotFirst px in from the corner.
const (
	gripDots     = 3
	gripDot      = int32(2)
	gripDotStep  = int32(4)
	gripDotFirst = int32(3)
)

// ResizeGrip paints a bottom-right resize handle, a plate with accent dots up the diagonal, and shows the corner
// resize cursor over it.
func (c *Ctx) ResizeGrip(grip sdl.Rect) {
	if c.Hovering(grip) {
		c.SetCursor(sdl.CursorResizeCorner)
	}
	c.Fill(grip, ColPanelHi)
	for i := range int32(gripDots) {
		d := gripDotFirst + i*gripDotStep
		c.Fill(sdl.Rect{X: grip.X + grip.W - d - gripDot, Y: grip.Y + grip.H - d - gripDot, W: gripDot, H: gripDot}, ColAccent)
	}
}
