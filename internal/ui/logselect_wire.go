package ui

// SDL/ttf wiring for IC/OOC log text selection. The pure model, hit-test and copy extraction are in logselect.go;
// this feeds them from the live logs, renders the highlight and copies on Ctrl+C. It only acts with an active
// selection or a press inside the log.

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// logRowSplit decides whether a log row draws as a bold speaker span (the leading prefix plus the speaker name)
// followed by plain message text, or as one plain-weight run, and where it splits. drawLogLineNamed draws it and
// logPrefixWidth measures it for selection, and neither may re-derive it, or the selection measures a row at plain
// weight while the draw puts a bold speaker on it.
// ok=false means the whole line draws and measures at plain weight via a.Text.LabelEmoji: no speaker, name colours and
// bold both off, speaker not in the line, a line no single face covers (or needing the emoji/mixed-script raster),
// or either segment's width lookup failing.
// boldEnd is a byte offset into line (nameStart+len(speaker)); convert with utf8.RuneCountInString for rune offsets.
// Both width lookups are proven here before either caller commits, so a failing SizeUTF8 on the speaker can't
// leave the prefix painted and then the whole line painted over it.
func logRowSplit(c *uikit.Ctx, font, emojiFont *ttf.Font, line, speaker string, nameOn, bold bool) (nameStart, boldEnd int, ok bool) {
	if speaker == "" || !(nameOn || bold) {
		return 0, 0, false
	}
	// The speaker may follow a leading prefix ("16:11 LowGuy: …") when IC timestamps are on, so locate it by index.
	// The
	// prefix bolds in the line colour, the name bolds and tints, the rest draws plain.
	idx := strings.Index(line, speaker)
	if idx < 0 {
		return 0, 0, false // name not in the line — shouldn't happen; fall back to plain
	}
	// An emoji line or a mixed-script line no single face covers skips the per-speaker split and renders whole via
	// the
	// raster; coverage wins over the tint and bold.
	if (emojiFont != nil && render.NeedsEmojiFallback(line)) || !c.Fonts.CoversFace(font, line) {
		return 0, 0, false
	}
	// Widths come from the memo, never font.SizeUTF8 directly: this runs for every named row every frame, and a raw
	// SizeUTF8 is a cgo call into SDL_ttf's shaper.
	if pre := line[:idx]; pre != "" {
		if _, ok := c.Text.FontWidth(font, pre, bold); !ok {
			return 0, 0, false
		}
	}
	if _, ok := c.Text.FontWidth(font, speaker, bold); !ok {
		return 0, 0, false
	}
	return idx, idx + len(speaker), true
}

// drawLogLineNamed draws one wrapped log line, tinting the speaker's name prefix in its per-speaker colour when
// name colours are on and speaker != "" (the caller passes "" for non-first rows and system lines). The rest draws
// in col; otherwise a plain draw. Shared by the IC and OOC log paths.
func (a *App) drawLogLineNamed(font, emojiFont *ttf.Font, x, y, wrapW int32, line, speaker string, col sdl.Color, ink logNameInk, bold bool) {
	c := a.ctx
	nameOn := ink.tints()
	// logRowSplit proves both segments will measure before anything is drawn, so there is no partial-draw state to
	// fall into the plain-weight fallback below.
	if nameStart, boldEnd, ok := logRowSplit(c, font, emojiFont, line, speaker, nameOn, bold); ok {
		// The weight rides the raster (Text.LabelClippedFont, SDL_ttf STYLE_BOLD), not a second pass one pixel to
		// the
		// right: at a fractional UI scale two copies land on different sub-pixel phases and the name reads doubled.
		// Widths
		// are measured at the same weight, so the message starts where the bold name ends.
		px, used := x, int32(0)
		if pre := line[:nameStart]; pre != "" { // timestamp / leading prefix — bold, line colour
			pw, _ := c.Text.FontWidth(font, pre, bold) // logRowSplit already proved this succeeds
			c.Text.LabelClippedFont(font, px, y, wrapW-used, pre, col, bold)
			px += pw
			used += pw
		}
		nw, _ := c.Text.FontWidth(font, speaker, bold) // logRowSplit already proved this succeeds
		c.Text.LabelClippedFont(font, px, y, wrapW-used, speaker, ink.of(speaker, col), bold)
		used += nw
		c.Text.LabelClippedFont(font, px+nw, y, wrapW-used, line[boldEnd:], col, false)
		return
	}
	// Default path: Text.LabelEmoji is the plain Text.LabelClippedFont for plain text, the cached multi-font raster for emoji.
	a.ctx.Text.LabelEmoji(font, emojiFont, x, y, wrapW, line, col, false)
}

// logNameInk is how a log row colours its speaker's name: a fixed ink, a colour per speaker, or the line's own.
type logNameInk struct {
	perSpeaker bool
	sat, val   float64
	fixed      sdl.Color
	fixedSet   bool
}

// namePctScale turns the saturation and value prefs, in percent, into 0..1.
const namePctScale = 100

// logNameInkPref is the player's name-colour setting as a logNameInk; read it once per frame.
func (a *App) logNameInkPref() logNameInk {
	s := a.d.Prefs.Load()
	if !s.NameColors {
		return logNameInk{}
	}
	return logNameInk{perSpeaker: true, sat: float64(s.NameSat) / namePctScale, val: float64(s.NameVal) / namePctScale}
}

// tints reports whether the name draws in a colour of its own.
func (n logNameInk) tints() bool { return n.fixedSet || n.perSpeaker }

// of is the name's colour on a line drawn in line.
func (n logNameInk) of(speaker string, line sdl.Color) sdl.Color {
	switch {
	case n.fixedSet:
		return n.fixed
	case n.perSpeaker:
		return nameColor(speaker, n.sat, n.val)
	}
	return line
}

const (
	logSelNone = iota
	logSelIC
	logSelOOC
)

// logSelAlpha keeps the highlight translucent so the text reads through it, whatever RGB is picked in Settings.
const logSelAlpha = 96

// highlightFill is the configured selection colour (packed RGB) at the fixed alpha. Read once per frame into
// a.logSelFill while a selection is active, so the line draw never locks prefs.
func (a *App) highlightFill() sdl.Color {
	rgb := a.d.Prefs.Load().HighlightColorRGB()
	return sdl.Color{R: uint8(rgb >> 16), G: uint8(rgb >> 8), B: uint8(rgb), A: logSelAlpha}
}

// logLineCount / logLineText give the shared selection code random access to a log's current wrapped display lines.
// IC (rows with a source entry) and OOC (flat strings) feed it the same way.
func (a *App) logLineCount(which int) int {
	if which == logSelIC {
		return len(a.drawingPane().icWrap)
	}
	return len(a.drawingPane().oocWrap)
}

func (a *App) logLineText(which, i int) string {
	if which == logSelIC {
		if i >= 0 && i < len(a.drawingPane().icWrap) {
			return a.drawingPane().icWrap[i].text
		}
		return ""
	}
	if i >= 0 && i < len(a.drawingPane().oocWrap) {
		return a.drawingPane().oocWrap[i]
	}
	return ""
}

// logPrefixWidth measures the first off runes of display row li of log `which` in the same weight(s)
// drawLogLineNamed draws it with; it shares logRowSplit so the two agree on where the bold speaker span ends.
// Used for the two partial-end lines of a selection (interior lines fill the column).
// Measuring at plain weight under-measures a named row by the bold/plain advance delta, so the mouse had to travel
// past the last glyph before hitTestRune concluded the line was fully covered.
// Every partial-row width goes through Text.DrawnWidth, not Text.FontWidth: the two faces are hinted apart and agree only
// at 100% UI scale, and a logical-only measure drifts along a long wrapped row until the highlight and copy land on
// different runes than the ones drawn.
func (a *App) logPrefixWidth(which, li int, text string, font *ttf.Font, runes []rune, off int) int32 {
	c := a.ctx
	if font == nil || off <= 0 {
		return 0
	}
	if off > len(runes) {
		off = len(runes)
	}
	speaker, nameOn, bold := a.logRowNameStyle(which, li)
	if _, boldEndByte, ok := logRowSplit(c, font, a.logRowEmojiFont(which), text, speaker, nameOn, bold); ok {
		// boldEndByte is a byte offset into `text`; runes/off are rune-indexed, so fold it once.
		boldEnd := utf8.RuneCountInString(text[:boldEndByte])
		if off <= boldEnd {
			return c.Text.DrawnWidth(font, string(runes[:off]), bold)
		}
		return c.Text.DrawnWidth(font, string(runes[:boldEnd]), bold) + c.Text.DrawnWidth(font, string(runes[boldEnd:off]), false)
	}
	// No split: the whole row drew and is measured at plain weight (such as a MOTD continuation row).
	return c.Text.DrawnWidth(font, string(runes[:off]), false)
}

// logRowFont is the face one display row of log `which` is drawn in. The IC and OOC logs are separate
// courtroom_fonts.ini elements with their own sizes and families, so the hit-test asks per log.
func (a *App) logRowFont(which int, text string) *ttf.Font {
	if which == logSelIC {
		return a.elemFontFor(uikit.ElemICChatlog, a.logPct, text)
	}
	return a.elemFontFor(uikit.ElemServerChatlog, a.oocPct, text)
}

// logRowEmojiFont is logRowFont's emoji twin: the colour-emoji face at the same resolved scale the row's text draws
// at, so logRowSplit's "needs the per-glyph raster" check matches drawLogLineNamed's.
func (a *App) logRowEmojiFont(which int) *ttf.Font {
	if which == logSelIC {
		return a.elemEmoji(uikit.ElemICChatlog, a.logPct)
	}
	return a.elemEmoji(uikit.ElemServerChatlog, a.oocPct)
}

// logRowBoldPref reports whether log `which` draws speaker names bold: the global BoldNamesOn toggle OR'd with that
// log's theme "*_bold" override (IC and OOC dress separate elements). The draw loop and logRowNameStyle both read it
// through this one function.
func (a *App) logRowBoldPref(which int) bool {
	if which == logSelIC {
		return a.d.Prefs.Load().BoldNamesOn() || a.elemBold(uikit.ElemICChatlog)
	}
	return a.d.Prefs.Load().BoldNamesOn() || a.elemBold(uikit.ElemServerChatlog)
}

// logRowNameStyle resolves the (speaker, nameOn, bold) triple drawLogLineNamed draws display row li of log `which`
// with. OOC bakes its speaker into oocWrapName at wrap time (empty except an entry's first row); IC re-derives it
// each call, since it also depends on the live ghost span (ghosttext.go) and NameColorsOn, which the wrap cache
// doesn't carry. Selection reads it here only, so a continuation row, a ghosted row or name colours being off is
// never measured with a speaker the draw never tinted.
func (a *App) logRowNameStyle(which, li int) (speaker string, nameOn, bold bool) {
	nameOn = a.d.Prefs.Load().NameColors // one global toggle, shared by both logs
	bold = a.logRowBoldPref(which)
	if which != logSelIC {
		if li >= 0 && li < len(a.drawingPane().oocWrapName) {
			speaker = a.drawingPane().oocWrapName[li]
		}
		return speaker, nameOn, bold
	}
	if !nameOn || li < 0 || li >= len(a.drawingPane().icWrap) || !a.icRowIsEntryStart(li) {
		return "", nameOn, bold
	}
	entry := a.drawingPane().icWrap[li].entry
	if a.ghostLogSpan(a.drawingPane().icWrap).ghosted(li, entry) {
		return "", nameOn, bold // not spoken yet: drawn ghostInk-only, the name tint drops with it
	}
	return a.logs().IC()[entry].Speaker, nameOn, bold
}

// logPointAt maps a pixel position to a selection point: the wrapped-line index from the scroll-adjusted y, and the
// rune offset from a binary search over that one line's prefix widths.
func (a *App) logPointAt(which int, listX, listY, scroll, lineH, mx, my int32) selPoint {
	n := a.logLineCount(which)
	if n == 0 || lineH <= 0 {
		return selPoint{}
	}
	li := int((my - listY + scroll) / lineH)
	if li < 0 {
		li = 0
	}
	if li >= n {
		li = n - 1
	}
	text := a.logLineText(which, li)
	runes := []rune(text)
	font := a.logRowFont(which, text)
	// A wrap continuation row draws indented, so its rune hit-test starts at the same offset.
	off := hitTestRune(runes, mx-listX-a.logRowIndent(which, li), func(r []rune) int32 {
		return a.logPrefixWidth(which, li, text, font, r, len(r))
	})
	return selPoint{entry: li, off: off}
}

// handleLogSelect runs drag-select, click-to-clear and Ctrl+C for one log. Call it from the log's draw after the
// scroll is final and before the line loop, so a real drag can swallow the frame's click (links/pins then don't
// also fire). No-op when the cursor isn't in this log and nothing is selected.
func (a *App) handleLogSelect(which int, list sdl.Rect, scroll, lineH, wrapW int32) {
	c := a.ctx
	dragID := uikit.ID("App.handleLogSelect").At(which)
	n := a.logLineCount(which)
	if a.logSelActive {
		a.logSelFill = a.highlightFill() // cache once/frame; the per-line draw won't lock
	}
	text := sdl.Rect{X: list.X, Y: list.Y, W: wrapW, H: list.H} // exclude the scrollbar
	inText := c.Input.Hovering(text)
	if a.logSelPressed && n > 0 && inText {
		c.Input.Capture(dragID)
		mx, my, _, _, _ := c.Input.Drag(dragID)
		p := a.logPointAt(which, list.X, list.Y, scroll, lineH, mx, my)
		a.logSelWhich = which
		a.logSelAnchor, a.logSelHead = p, p
		a.logSelActive = true
		a.logSelDragging = true
		a.chatSelActive = false // the log owns the highlight now (don't double-select with the chatbox)
	}
	if a.logSelDragging && a.logSelWhich == which {
		mx, my, _, _, ok := c.Input.Drag(dragID)
		if c.Input.MouseDown() && ok {
			a.logSelHead = a.logPointAt(which, list.X, list.Y, scroll, lineH, mx, my)
		} else if !c.Input.MouseDown() {
			a.logSelDragging = false
			if a.logSelAnchor.equal(a.logSelHead) {
				a.logSelActive = false // a plain click clears the selection
			} else {
				c.Input.TakeClick() // a real drag must not also open a link / pin
				c.Focus.Blur()      // ...and it unfocuses the IC/OOC input, so Ctrl+C copies the SELECTION, not the (still-focused) field
			}
		}
	}
	// Ctrl+C copies the active selection when no text field is focused (a focused field's own copy wins). copyReq is
	// consumed so it fires once.
	if c.Input.CopyRequested() && c.Focus.ID() == uikit.NoWidget && a.logSelActive && a.logSelWhich == which {
		lo, hi := orderSel(a.logSelAnchor, a.logSelHead)
		if !lo.equal(hi) {
			_ = sdl.SetClipboardText(selectedText(func(i int) string { return a.logLineText(which, i) }, lo, hi))
			a.toast.Show("Copied selection to clipboard", time.Now())
		}
		c.Input.TakeCopy()
	}
	// Double-click selects the word under the cursor, triple-click the whole wrapped line; dragging selects any
	// range.
	// Event-gated.
	mx, my := c.Input.Mouse()
	if c.Input.TripleClicked() && n > 0 && inText {
		a.selectLogLine(which, list, scroll, lineH, mx, my)
		c.Input.TakeClick()       // the line is selected — don't also open a link under it
		c.Focus.Blur()            // unfocus so Ctrl+C / right-click copies the selection
		c.Input.TakeTripleClick() // consume: this triple-click was the log's
	}
	if c.Input.DoubleClicked() && n > 0 && inText {
		a.selectLogWord(which, list, scroll, lineH, mx, my)
		c.Input.TakeClick()       // the word is selected — don't also open a link under it
		c.Focus.Blur()            // unfocus so Ctrl+C / right-click copies the selection
		c.Input.TakeDoubleClick() // consume: this double-click was the log's
	}
	// Right-click copies. A deliberate selection wins and is consumed (so a link line's copy-URL and the unread pill
	// don't also fire); otherwise copy the whole line under the cursor without consuming, so an OOC link line still
	// copies its URL after (last write wins). Pin-to-notes has its own chord (default Ctrl+N).
	if c.Input.RightClicked() && n > 0 && inText {
		if a.logSelActive && a.logSelWhich == which {
			lo, hi := orderSel(a.logSelAnchor, a.logSelHead)
			if !lo.equal(hi) {
				_ = sdl.SetClipboardText(selectedText(func(i int) string { return a.logLineText(which, i) }, lo, hi))
				a.toast.Show("Copied selection to clipboard", time.Now())
				c.Input.TakeRightClick()
			}
		}
		if c.Input.RightClicked() { // no selection consumed it: copy the hovered line
			li := a.logPointAt(which, list.X, list.Y, scroll, lineH, mx, my).entry
			if t := a.logLineText(which, li); t != "" {
				_ = sdl.SetClipboardText(t)
				a.toast.Show("Copied line to clipboard", time.Now())
			}
		}
	}
}

// selectLogLine selects the whole wrapped line under the cursor in log `which` (triple-click): anchor at its start,
// head at its end, so the highlight and copy paths treat it like a drag.
func (a *App) selectLogLine(which int, list sdl.Rect, scroll, lineH, mx, my int32) {
	li := a.logPointAt(which, list.X, list.Y, scroll, lineH, mx, my).entry
	a.logSelWhich = which
	a.logSelAnchor = selPoint{entry: li, off: 0}
	a.logSelHead = selPoint{entry: li, off: len([]rune(a.logLineText(which, li)))}
	a.logSelActive = true
	a.logSelDragging = false
}

// selectLogWord selects the word under the cursor (double-click): the maximal non-space run around the hit
// boundary, within one wrapped display line. It shares WordBoundsAt with the text fields and chatbox.
func (a *App) selectLogWord(which int, list sdl.Rect, scroll, lineH, mx, my int32) {
	p := a.logPointAt(which, list.X, list.Y, scroll, lineH, mx, my)
	runes := []rune(a.logLineText(which, p.entry))
	lo, hi := uikit.WordBoundsAt(runes, p.off)
	if hi <= lo {
		return // empty line — nothing to select
	}
	a.logSelWhich = which
	a.logSelAnchor = selPoint{entry: p.entry, off: lo}
	a.logSelHead = selPoint{entry: p.entry, off: hi}
	a.logSelActive = true
	a.logSelDragging = false
}

// drawLogSelHighlight fills the selection background behind one display line, before the text. Interior lines fill
// the whole column; only the first and last partial lines measure an offset.
func (a *App) drawLogSelHighlight(which, li int, listX, y, wrapW, lineH int32, text string, font *ttf.Font) {
	if !a.logSelActive || a.logSelWhich != which {
		return
	}
	lo, hi := orderSel(a.logSelAnchor, a.logSelHead)
	if lo.equal(hi) || li < lo.entry || li > hi.entry {
		return
	}
	x0, x1 := listX, listX+wrapW
	runes := []rune(text)
	// The measured endpoints shift by the row's hanging indent, matching where the text draws.
	if li == lo.entry {
		x0 = listX + a.logRowIndent(which, li) + a.logPrefixWidth(which, li, text, font, runes, lo.off)
	}
	if li == hi.entry {
		x1 = listX + a.logRowIndent(which, li) + a.logPrefixWidth(which, li, text, font, runes, hi.off)
	}
	if x1 > x0 {
		a.ctx.Draw.Fill(sdl.Rect{X: x0, Y: y, W: x1 - x0, H: lineH}, a.logSelFill)
	}
}
