package uikit

import (
	hvalue "github.com/SyntaxNyah/AsyncAO/internal/helper/value"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// pressField gives a text field a new press on it, with the keyboard; a new press elsewhere takes the keyboard away.
func (fl *Fields) pressField(id WidgetID, r sdl.Rect) bool {
	if !fl.input.Pressed() {
		return false
	}
	if fl.input.takePress(id, r) {
		fl.input.clearSelectAll()
		fl.focus.setFocusID(id)
		return true
	}
	if fl.focus.focusID == id {
		fl.input.clearSelectAll()
		fl.focus.setFocusID(NoWidget)
	}
	return false
}

// fieldOpts carries a text field's optional emoji-aware faces, and bare, which skips the field's own background and
// frame for a caller that draws its own. The zero value is the plain framed single-font field.
// Fields.TextFieldEmoji passes a fallback-capable primary plus the colour-emoji face (IC / OOC inputs).
type fieldOpts struct {
	primary, emoji *ttf.Font
	bare           bool
}

// Fields.TextField edits value in place; id keys focus. Returns (newValue, enterPressed).
func (fl *Fields) TextField(id WidgetID, r sdl.Rect, value string, placeholder string) (string, bool) {
	return fl.textField(id, r, value, placeholder, false, fieldOpts{})
}

// Fields.TextFieldBare is Fields.TextField without its own background and frame, for a field inside a box the caller draws.
func (fl *Fields) TextFieldBare(id WidgetID, r sdl.Rect, value string, placeholder string) (string, bool) {
	return fl.textField(id, r, value, placeholder, false, fieldOpts{bare: true})
}

// Fields.TextFieldEmoji is Fields.TextField that draws emoji and non-Latin runes through the per-glyph fallback raster; plain ASCII
// stays on the single-font path.
func (fl *Fields) TextFieldEmoji(id WidgetID, r sdl.Rect, value, placeholder string, primary, emoji *ttf.Font) (string, bool) {
	return fl.textField(id, r, value, placeholder, false, fieldOpts{primary: primary, emoji: emoji})
}

// Fields.PasswordField is Fields.TextField rendered as asterisks. Ctrl+C/X never put the secret on the clipboard; Ctrl+X still
// clears.
func (fl *Fields) PasswordField(id WidgetID, r sdl.Rect, value string, placeholder string) (string, bool) {
	return fl.textField(id, r, value, placeholder, true, fieldOpts{})
}

// Fields.PasswordFieldBare is Fields.PasswordField without its own background and frame, for a field inside a box the caller draws.
func (fl *Fields) PasswordFieldBare(id WidgetID, r sdl.Rect, value string, placeholder string) (string, bool) {
	return fl.textField(id, r, value, placeholder, true, fieldOpts{bare: true})
}

// editOp is a caret movement or forward-delete a text field applies this frame.
type editOp int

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

func (fl *Fields) textField(id WidgetID, r sdl.Rect, value string, placeholder string, mask bool, fb fieldOpts) (string, bool) {
	fl.focus.appendField(id) // Tab-cycle order = draw order
	hover := fl.input.Hovering(r)
	if hover {
		fl.window.SetCursor(sdl.CursorText)
	}
	// Out-of-band changes (macro fill, palette template, own-echo IC clear) enter the history here so Ctrl+Z restores
	// them (fields_history.go).
	hist := fl.fieldTrack(id, value)
	press := fl.pressField(id, r)
	focused := fl.focus.focusID == id

	if !fb.bare {
		fl.draw.Fill(r, ColPanel)
		border := ColTextDim
		if focused {
			border = ColAccent
		}
		fl.draw.Border(r, border)
	}

	const padX = 6
	// The value interior, shrunk from the right by a Fields.ReserveTail reservation; consumed here so only one field
	// honours it.
	avail := r.W - 2*padX - fl.takeFieldTail(id)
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
	if !focused && fl.caretField == id {
		fl.caretField = NoWidget // dropped focus → a future re-focus resets the caret to the end
	}
	if !focused && fl.fieldScrollID == id {
		fl.fieldScrollID, fl.fieldScroll = NoWidget, 0 // …and the view goes back to head-aligned
	}

	enter := false
	if focused {
		// The caret defaults to the end on a focus change and is clamped every frame: the value can shrink while
		// focused (click-to-pair, macros).
		rc := utf8.RuneCountInString(value)
		if fl.caretField != id {
			fl.caret = rc
			fl.caretField = id
			fl.selAnchor = -1 // fresh focus: no selection
		}
		fl.caret = hvalue.Clamp(fl.caret, 0, rc)
		if fl.selAnchor > rc {
			fl.selAnchor = rc // value shrank under a live selection
		}
		// Ctrl+A becomes a real whole-value selection.
		if fl.input.selectAll {
			fl.selAnchor, fl.caret = 0, rc
			fl.input.clearSelectAll()
		}
		// Mouse: press places the caret and anchors a selection, holding drags the caret end, shift+press extends from
		// the caret. Measured through fieldRaster, the raster the field draws with, so non-Latin text maps clicks to
		// the right rune.
		if press || (fl.input.capture == id && fl.input.MouseDown()) {
			pre := maskOf(value)
			preRaster := fl.fieldRaster(fb, mask, pre)
			// Use the scroll this field was drawn with last frame, never a re-derived one: re-centring the caret moved
			// the text out from under a drag-selection. A field that does not own the sticky scroll was drawn
			// head-aligned, i.e. 0.
			preScroll := int32(0)
			if fl.fieldScrollID == id {
				preScroll = fl.fieldScroll
			}
			idx := fl.fieldIndexAtX(pre, preRaster, fl.input.mouseX-(r.X+padX)+preScroll)
			if press {
				if fl.input.shiftHeld {
					if fl.selAnchor < 0 {
						fl.selAnchor = fl.caret // shift+click: extend from the old caret
					}
				} else {
					fl.selAnchor = idx
				}
			}
			fl.caret = idx
		}
		// Double-click selects the word under the caret, triple-click the whole value; a masked field has no words.
		if fl.input.DoubleClicked() && hover {
			if mask {
				fl.selAnchor, fl.caret = 0, rc
			} else {
				lo, hi := WordBoundsAt([]rune(value), fl.caret)
				fl.selAnchor, fl.caret = lo, hi
			}
		}
		if fl.input.TripleClicked() && hover {
			fl.selAnchor, fl.caret = 0, rc
		}
		// Ctrl+Z / Ctrl+Y (routed to undoReq/redoReq pre-screen) step this field's history, consumed even when the
		// stack is empty so the chord never reaches a z/y hotkey.
		if fl.input.undoReq || fl.input.redoReq {
			if snap, ok := hist.step(value, fl.caret, fl.input.redoReq); ok {
				value = snap.value
				rc = utf8.RuneCountInString(value)
				fl.caret = snap.caret
				if fl.caret > rc {
					fl.caret = rc
				}
				fl.selAnchor = -1
			}
			fl.input.clearUndoRedo()
		}
		selLo, selHi := fl.fieldSel(rc)
		if fl.input.copyReq && !mask {
			if selLo < selHi { // copy the selection when one exists, else the whole value
				_ = sdl.SetClipboardText(string([]rune(value)[selLo:selHi]))
			} else if value != "" {
				_ = sdl.SetClipboardText(value)
			}
		}
		prevVal, prevCaret := value, fl.caret // undo snapshot base for this frame's edits
		switch {
		case fl.holdOn && fl.holdAcc >= fl.holdThreshold && !fl.holdFired && value != "":
			// Hold-to-clear: the bound key (default Backspace) held past the threshold wipes the field.
			fl.holdFired = true
			value, fl.caret = "", 0
			fl.selAnchor = -1
		case fl.input.cutReq:
			if selLo < selHi { // native cut: copy + remove the SELECTION when one exists
				if !mask {
					_ = sdl.SetClipboardText(string([]rune(value)[selLo:selHi]))
				}
				value, fl.caret = editStep(value, fl.caret, editInput{op: editDelete, selStart: selLo, selEnd: selHi})
			} else {
				if value != "" && !mask {
					_ = sdl.SetClipboardText(value)
				}
				value, fl.caret = "", 0
			}
			fl.selAnchor = -1
			fl.input.clearSelectAll()
		default:
			// wordBack is gated on the WordDelete pref here, at consumption: with the pref off a focused Ctrl+Backspace
			// is a consumed no-op and cannot reach a Ctrl+Backspace hotkey.
			in := editInput{
				typed:    fl.input.typed + fl.input.pasted,
				back:     fl.input.backspace,
				wordBack: fl.input.wordBack && fl.wordDeleteOn,
				wordFwd:  fl.input.wordFwdDel && fl.wordDeleteOn,
			}
			switch fl.input.keyPressed {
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
			// Ctrl+arrow jumps arrive on their own flags because a Ctrl chord never reaches keyPressed (Input.HandleEvent's
			// ctrl branch returns). A plain arrow this frame wins.
			if in.op == editNone {
				switch {
				case fl.input.wordLeft:
					in.op = editWordLeft
				case fl.input.wordRight:
					in.op = editWordRight
				}
			}
			if in.typed != "" || in.back || in.wordBack || in.wordFwd || in.op != editNone {
				nav := in.op == editLeft || in.op == editRight || in.op == editHome || in.op == editEnd ||
					in.op == editWordLeft || in.op == editWordRight
				extend := nav && in.typed == "" && !in.back && !in.wordBack && !in.wordFwd && fl.input.shiftHeld
				if extend {
					// Shift+arrow/Home/End fixes the anchor and moves only the caret.
					if fl.selAnchor < 0 {
						fl.selAnchor = fl.caret
					}
				} else {
					in.selStart, in.selEnd = selLo, selHi // edits replace / plain nav collapses
				}
				value, fl.caret = editStep(value, fl.caret, in)
				if !extend {
					fl.selAnchor = -1
				}
				switch fl.input.keyPressed { // consume nav keys so char keybinds don't also fire
				case sdl.K_LEFT, sdl.K_RIGHT, sdl.K_HOME, sdl.K_END, sdl.K_DELETE:
					fl.input.TakeKey()
				}
			}
		}
		if value != prevVal {
			hist.record(prevVal, prevCaret, value, time.Now()) // the field's own edits feed the history too
		}
		if fl.input.enter {
			enter = true
		}
	}
	// Track the drawn value for the out-of-band detector in both branches; lastCaret is only a restore position.
	hist.lastKnown = value
	if focused {
		hist.lastCaret = fl.caret
	}

	display := maskOf(value)
	// The fallback raster the value draws with (nil = single-font path), resolved once so caret x, full width and
	// scroll all use the glyph advances the draw blits.
	fbRaster := fl.fieldRaster(fb, mask, display)
	show := display
	col := ColText
	if show == "" && !focused {
		show = placeholder
		col = ColTextDim
	}
	textY := r.Y + (r.H-int32(fl.fonts.ChromeFace().Height()))/2
	// Horizontal scroll keeps the caret visible once the text overflows; unfocused or fitting fields stay head-aligned.
	fullW := fl.fieldPrefixW(display, fbRaster, utf8.RuneCountInString(display))
	scroll, caretX := int32(0), int32(0)
	if focused {
		caretX = fl.fieldPrefixW(display, fbRaster, fl.caret)
		// Sticky: the view moves only when the caret would leave it. Ownership transfers on focus, so one field's
		// scroll is live.
		if fl.fieldScrollID != id {
			fl.fieldScrollID, fl.fieldScroll = id, 0
		}
		fl.fieldScroll = scrollKeep(fl.fieldScroll, fullW, caretX, avail)
		scroll = fl.fieldScroll
	}
	// At a fractional UI scale the focused ASCII field draws selection, value texture and caret device-exact
	// (devFieldValue): under a fractional SetScale the label would resample at a new phase every keystroke and the
	// caret width would flip between 2 and 3 device px. False at 100% and on the fallback-raster, placeholder and
	// unfocused paths.
	devExact := focused && fbRaster == nil && show == display && deviceExactText(fl.scale.textDevPct)

	// Selection highlight under the text: the anchor..caret range, measured through the raster the glyphs draw with.
	selX0, selX1, hasSel := int32(0), int32(0), false
	if focused {
		if selLo, selHi := fl.fieldSel(utf8.RuneCountInString(display)); selLo < selHi {
			x0 := fl.fieldPrefixW(display, fbRaster, selLo) - scroll
			x1 := fl.fieldPrefixW(display, fbRaster, selHi) - scroll
			if x0 < 0 {
				x0 = 0
			}
			if x1 > avail {
				x1 = avail
			}
			if x1 > x0 {
				hasSel, selX0, selX1 = true, x0, x1
				if !devExact {
					fl.draw.Fill(sdl.Rect{X: r.X + padX + x0, Y: r.Y + fieldSelInset, W: x1 - x0, H: r.H - 2*fieldSelInset},
						selectionColor())
				}
			}
		}
	}
	if devExact {
		// One SetScale(1,1) bracket for selection, value texture and caret; it skips the scaled selection, value and
		// caret draws below. The caret uses the raw device prefix width (caretXDev) so it lands on the device glyph
		// edge.
		caretXDev := fl.caretPixelXDev(show, fl.caret)
		fl.devFieldValue(r, padX, avail, scroll, caretXDev, textY, show, col, selX0, selX1, hasSel && focused, focused && fl.focus.caretOn)
		return value, enter
	}
	// When the field opted in (IC/OOC) and the text has a non-ASCII rune, draw through the per-glyph fallback raster so
	// emoji and non-Latin scripts show glyphs. Plain ASCII stays on the single-font path; caret math is approximate for
	// wide glyphs.
	drawn := false
	if fbRaster != nil && show == display {
		cp := fl.draw.PushClip(sdl.Rect{X: r.X + padX, Y: r.Y, W: avail, H: r.H})
		// DrawScaled: fbRaster comes from c.Text.emojiRaster (fieldRaster), which rasterizes its device-sibling faces like
		// the log and showname raster.
		fbRaster.DrawScaled(fl.ren, fbRaster.TotalRunes(), r.X+padX-scroll, r.Y+(r.H-fbRaster.Height())/2, fl.scale.RenderPct(), &fl.draw.clipRect)
		fl.draw.PopClip(cp)
		drawn = true
	}
	// A non-ASCII placeholder (empty, unfocused) goes through the same raster on an opted-in field (fb.primary != nil),
	// keyed by the dim colour so value and placeholder rasters never collide.
	if !drawn && show == placeholder && show != "" && fb.primary != nil && !isASCII(show) {
		if m := fl.text.emojiRaster(show, col, fb.primary, fb.emoji, false); m != nil {
			cp := fl.draw.PushClip(sdl.Rect{X: r.X + padX, Y: r.Y, W: avail, H: r.H})
			m.DrawScaled(fl.ren, m.TotalRunes(), r.X+padX, r.Y+(r.H-m.Height())/2, fl.scale.RenderPct(), &fl.draw.clipRect)
			fl.draw.PopClip(cp)
			drawn = true
		}
	}
	if !drawn {
		if scroll > 0 {
			// Clip to the field interior so the scrolled-off head does not spill left.
			cp := fl.draw.PushClip(sdl.Rect{X: r.X + padX, Y: r.Y, W: avail, H: r.H})
			fl.text.Label(r.X+padX-scroll, textY, show, col)
			fl.draw.PopClip(cp)
		} else {
			fl.text.LabelClipped(r.X+padX, textY, avail, show, col)
		}
	}
	if focused && fl.focus.caretOn {
		fl.draw.Fill(sdl.Rect{X: r.X + padX + caretX - scroll, Y: r.Y + fieldCaretInset, W: fieldCaretWLog, H: r.H - 2*fieldCaretInset}, ColText)
	}
	return value, enter
}

// devFieldValue draws a focused ASCII field's selection, value texture and caret device-exact at a fractional UI scale.
// It reads the renderer's scale, sets SetScale(1,1), draws rects projected by uiDeviceFromLogical (round half up), then
// restores scale and clip (app.go:4366-4378). Render thread, allocation-free: sdl.Rect values and Ctx scratch rects,
// because a &stackRect into a Ren call escapes through cgo. selX0/selX1 are interior-relative logical offsets, already
// clamped; hasSel/caretOn arrive ANDed with focus. caretXDev is the caret's prefix width in raw device px, added to the
// texture's device origin.
func (fl *Fields) devFieldValue(r sdl.Rect, padX, avail, scroll, caretXDev, textY int32, show string, col sdl.Color, selX0, selX1 int32, hasSel, caretOn bool) {
	dev := fl.scale.textDevPct
	// The device clip is the field interior in device px. Set the SDL clip directly, not Draw.PushClip: the mirror must keep
	// reflecting the ambient logical clip for Input.Hovering(). The prior clip comes from the mirror.
	prevClip, prevOn := fl.draw.clipRect, fl.draw.clipOn
	clipX := uiDeviceFromLogical(r.X+padX, dev)
	clipY := uiDeviceFromLogical(r.Y, dev)
	clipRt := uiDeviceFromLogical(r.X+padX+avail, dev)
	clipBt := uiDeviceFromLogical(r.Y+r.H, dev)

	// Read the renderer's actual scale to restore it, then flip to 1:1.
	sx, sy := fl.ren.GetScale()
	*fl.draw.cgoScratch() = sdl.Rect{X: clipX, Y: clipY, W: clipRt - clipX, H: clipBt - clipY}
	_ = fl.ren.SetScale(1, 1)
	_ = fl.ren.SetClipRect(fl.draw.cgoScratch())

	// Selection highlight under the text; both edges are projected independently.
	if hasSel && selX1 > selX0 {
		sx0 := uiDeviceFromLogical(r.X+padX+selX0, dev)
		sx1 := uiDeviceFromLogical(r.X+padX+selX1, dev)
		sTop := uiDeviceFromLogical(r.Y+fieldSelInset, dev)
		sBot := uiDeviceFromLogical(r.Y+r.H-fieldSelInset, dev)
		fl.draw.Fill(sdl.Rect{X: sx0, Y: sTop, W: sx1 - sx0, H: sBot - sTop}, selectionColor())
	}

	// ox is the value texture's device origin. The caret uses the same anchor: both are measured on the device face, so
	// caretXDev device px in is the glyph edge. Unit split: the caret uses raw device caretXDev; scroll and selection
	// edges stay on folded-logical widths, where a sub-pixel error only shifts the starting texture column.
	ox := uiDeviceFromLogical(r.X+padX-scroll, dev)

	// Value texture, blitted 1:1 from its device-sized cache entry at the projected origin, so it cannot shimmer as
	// scroll advances.
	if t, ok := fl.text.textTexture(show, col, fl.fonts.ChromeFace()); ok {
		oy := uiDeviceFromLogical(textY, dev)
		src, dst := fl.text.drawSrcScratch(), fl.text.drawDstScratch()
		*src = sdl.Rect{X: t.src.X, Y: t.src.Y, W: t.w, H: t.h}
		*dst = sdl.Rect{X: ox, Y: oy, W: t.w, H: t.h} // device→device 1:1
		_ = fl.ren.Copy(t.tex, src, dst)
	}

	// Caret over the text at ox + caretXDev. Its width is fieldCaretWLog projected round half up, a constant integer
	// per scale. Y/H use the same fieldCaretInset.
	if caretOn {
		cx := ox + caretXDev
		cTop := uiDeviceFromLogical(r.Y+fieldCaretInset, dev)
		cBot := uiDeviceFromLogical(r.Y+r.H-fieldCaretInset, dev)
		cw := uiDeviceFromLogical(fieldCaretWLog, dev)
		fl.draw.Fill(sdl.Rect{X: cx, Y: cTop, W: cw, H: cBot - cTop}, ColText)
	}

	// Restore the ambient render scale first (SDL clip rects are in scaled coordinates), then the prior clip as Draw.PopClip
	// would.
	_ = fl.ren.SetScale(sx, sy)
	if prevOn {
		*fl.draw.cgoScratch() = prevClip
		_ = fl.ren.SetClipRect(fl.draw.cgoScratch())
	} else {
		_ = fl.ren.SetClipRect(nil)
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
func (fl *Fields) fieldRaster(fb fieldOpts, mask bool, display string) *render.MessageRaster {
	if fb.primary == nil || mask || display == "" || isASCII(display) {
		return nil
	}
	return fl.text.emojiRaster(display, ColText, fb.primary, fb.emoji, false)
}

// fieldPrefixW is the logical width of display's first n runes as the field draws them: the raster's advances when one
// is in play, else the chrome font. On the ASCII path at a fractional scale it measures the device face and folds back,
// so caret, scroll and selection agree. At 100% it uses the logical widthCache.
func (fl *Fields) fieldPrefixW(display string, m *render.MessageRaster, n int) int32 {
	if m != nil {
		return m.PrefixWidth(n)
	}
	if deviceExactText(fl.scale.textDevPct) {
		return uiLogicalFromDevice(fl.caretPixelXDev(display, n), fl.scale.textDevPct)
	}
	return fl.caretPixelX(display, n)
}

// fieldIndexAtX maps a click x (relative to the text's left edge) to the nearest rune boundary under the draw metrics.
func (fl *Fields) fieldIndexAtX(display string, m *render.MessageRaster, relX int32) int {
	if m == nil {
		if deviceExactText(fl.scale.textDevPct) {
			// Hit-test on the same device-face metric as the caret and selection.
			return fl.caretIndexAtXDev(display, relX)
		}
		return fl.caretIndexAtX(display, relX)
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
func (fl *Fields) caretPixelX(display string, caret int) int32 {
	if caret <= 0 || display == "" {
		return 0
	}
	return fl.text.Width(firstRunes(display, caret))
}

// caretIndexAtX returns the rune index nearest pixel relX (relative to the text's left edge), measured on display.
func (fl *Fields) caretIndexAtX(display string, relX int32) int {
	if relX <= 0 || display == "" {
		return 0
	}
	runes := []rune(display)
	prevW := int32(0)
	for i := 1; i <= len(runes); i++ {
		w := fl.text.Width(string(runes[:i]))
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
func (fl *Fields) caretPixelXDev(display string, caret int) int32 {
	if caret <= 0 || display == "" {
		return 0
	}
	return fl.text.devTextWidth(firstRunes(display, caret))
}

// caretIndexAtXDev is caretIndexAtX on the device-face metric folded to logical: relX is a logical click offset,
// matched against the same folded widths the caret and selection use.
func (fl *Fields) caretIndexAtXDev(display string, relX int32) int {
	if relX <= 0 || display == "" {
		return 0
	}
	runes := []rune(display)
	prevW := int32(0)
	for i := 1; i <= len(runes); i++ {
		w := uiLogicalFromDevice(fl.text.devTextWidth(string(runes[:i])), fl.scale.textDevPct)
		if relX < (prevW+w)/2 {
			return i - 1
		}
		prevW = w
	}
	return len(runes)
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

// Fields.InsertAtCaret returns value with code inserted at the caret of field id and moves the caret past it; false, with value
// unchanged, when id is not the focused field or its caret is not inside value.
func (fl *Fields) InsertAtCaret(id WidgetID, value, code string) (string, bool) {
	if fl.focus.focusID != id || fl.caret < 0 || fl.caret > utf8.RuneCountInString(value) {
		return value, false
	}
	value = insertRunesAt(value, fl.caret, code)
	fl.selAnchor = -1 // the inserted code is not selected; the caret follows it
	fl.caret += utf8.RuneCountInString(code)
	return value, true
}
