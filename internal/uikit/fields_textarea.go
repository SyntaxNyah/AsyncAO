package uikit

import (
	hvalue "github.com/SyntaxNyah/AsyncAO/internal/helper/value"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"unicode/utf8"
)

// editAreaUp/editAreaDown are Fields.TextArea-only caret moves. They extend the editOp space after editWordRight and are
// intercepted before editStep, which is line-agnostic and would treat them as a no-op.
const (
	editAreaUp editOp = editWordRight + 1 + iota
	editAreaDown
)

// TextAreaLine is one laid-out visual line: the text drawn (without the newline) and its [start,end) rune range into the
// full value. hard marks a line that ended with an explicit '\n' rather than a soft wrap.
type TextAreaLine struct {
	text  string
	start int
	end   int
	hard  bool
}

// textAreaBarID names a text area's scrollbar inside the area's id.
const textAreaBarID = "ta"

// Fields.TextArea edits a multiline string in place (id keys focus). Enter inserts a newline instead of submitting;
// Up/Down move between visual lines; long lines soft-wrap and the box scrolls vertically. Returns the new value.
func (fl *Fields) TextArea(id WidgetID, r sdl.Rect, value string, placeholder string) string {
	fl.focus.appendField(id) // Tab-cycle order = draw order
	hover := fl.input.Hovering(r)
	if hover {
		fl.window.SetCursor(sdl.CursorText)
	}
	const padX = int32(6)
	const padY = int32(4)
	innerW := r.W - 2*padX
	if innerW < 1 {
		innerW = 1
	}
	const lineGap = 4
	const lineMinH = 14
	lineH := max(int32(fl.fonts.ChromeFace().Height())+lineGap, lineMinH)
	innerH := r.H - 2*padY
	if innerH < lineH {
		innerH = lineH
	}

	lines := fl.LayoutTextArea(value, innerW)
	// The scrollbar, when there is one, takes presses on itself: the area is drawn first and would take them.
	hit := r
	if int32(len(lines))*lineH > innerH {
		hit.W -= ScrollBarW + scrollGrabSlopPx
	}
	press := fl.pressField(id, hit)
	barID := id.With(textAreaBarID)
	focused := fl.focus.focusID == id
	// The kit keeps one scroll offset, for the area the focus, the wheel or its scrollbar last touched; others draw from
	// the top.
	wheel := fl.input.WheelIn(r)
	if (focused || wheel != 0 || fl.input.capture == barID) && fl.taScrollField != id {
		fl.taScrollField, fl.taScroll = id, 0
	}
	scroll := int32(0)
	if fl.taScrollField == id {
		scroll = fl.taScroll
	}

	if !fl.draw.bareBox {
		fl.draw.Fill(r, ColPanel)
		border := ColTextDim
		if focused {
			border = ColAccent
		}
		fl.draw.Border(r, border)
	}

	rc := utf8.RuneCountInString(value)
	if focused {
		// Fresh focus puts the caret at the end; clamp against a value that shrank; Ctrl+A arms a whole-value
		// selection.
		if fl.taCaretField != id {
			fl.taCaretField = id
			fl.taCaret = rc
			fl.taSelAnchor = -1
		}
		fl.taCaret = hvalue.Clamp(fl.taCaret, 0, rc)
		if fl.taSelAnchor > rc {
			fl.taSelAnchor = rc
		}
		if fl.input.selectAll {
			fl.taSelAnchor, fl.taCaret = 0, rc
			fl.input.clearSelectAll()
		}
	} else if fl.taCaretField == id {
		fl.taCaretField = NoWidget // dropped focus → a future re-focus resets the caret to the end
	}

	// Mouse: press places the caret and anchors a selection; holding drags the caret end; shift+press extends from
	// the
	// current caret (as textField does).
	if press || (fl.input.capture == id && fl.input.MouseDown()) {
		ly := int((fl.input.mouseY - (r.Y + padY) + scroll) / lineH)
		idx := fl.taIndexAt(lines, ly, fl.input.mouseX-(r.X+padX))
		if press {
			if fl.input.shiftHeld {
				if fl.taSelAnchor < 0 {
					fl.taSelAnchor = fl.taCaret
				}
			} else {
				fl.taSelAnchor = idx
			}
		}
		fl.taCaret = idx
	}

	if focused {
		selLo, selHi := fl.taSelRange(rc)
		if fl.input.copyReq {
			if selLo < selHi {
				_ = sdl.SetClipboardText(string([]rune(value)[selLo:selHi]))
			} else if value != "" {
				_ = sdl.SetClipboardText(value)
			}
		}
		if fl.input.cutReq {
			if selLo < selHi {
				_ = sdl.SetClipboardText(string([]rune(value)[selLo:selHi]))
				value, fl.taCaret = editStep(value, fl.taCaret, editInput{op: editDelete, selStart: selLo, selEnd: selHi})
			} else {
				_ = sdl.SetClipboardText(value)
				value, fl.taCaret = "", 0
			}
			fl.taSelAnchor = -1
			fl.input.clearSelectAll()
		} else {
			in := editInput{
				typed:    fl.input.typed + fl.input.pastedRaw, // raw paste keeps the newlines a multiline field is for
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
			case sdl.K_UP:
				in.op = editAreaUp
			case sdl.K_DOWN:
				in.op = editAreaDown
			}
			if in.op == editNone {
				switch {
				case fl.input.wordLeft:
					in.op = editWordLeft
				case fl.input.wordRight:
					in.op = editWordRight
				}
			}
			// Enter is a line break, not submit.
			if fl.input.enter && in.typed == "" && in.op == editNone && !in.back && !in.wordBack && !in.wordFwd {
				in.typed = "\n"
			}
			if in.typed != "" || in.back || in.wordBack || in.wordFwd || in.op != editNone {
				nav := in.op == editLeft || in.op == editRight || in.op == editHome || in.op == editEnd ||
					in.op == editWordLeft || in.op == editWordRight
				extend := nav && in.typed == "" && !in.back && !in.wordBack && !in.wordFwd && fl.input.shiftHeld
				if extend {
					if fl.taSelAnchor < 0 {
						fl.taSelAnchor = fl.taCaret
					}
				} else {
					in.selStart, in.selEnd = selLo, selHi
				}
				if in.op == editAreaUp || in.op == editAreaDown {
					value = fl.taMoveVertical(value, lines, in.op)
				} else {
					value, fl.taCaret = editStep(value, fl.taCaret, in)
				}
				if !extend {
					fl.taSelAnchor = -1
				}
				switch fl.input.keyPressed { // consume nav keys so char keybinds don't also fire
				case sdl.K_LEFT, sdl.K_RIGHT, sdl.K_HOME, sdl.K_END, sdl.K_DELETE, sdl.K_UP, sdl.K_DOWN:
					fl.input.TakeKey()
				}
			}
		}
	}

	// Re-layout after edits so the caret line and scroll track the new text.
	lines = fl.LayoutTextArea(value, innerW)

	// Wheel scroll and keep the caret line visible, then clamp.
	scroll -= wheel * ScrollStepPx
	contentH := int32(len(lines)) * lineH
	if focused {
		cl := fl.taCaretLine(lines, fl.taCaret)
		top := int32(cl)*lineH - scroll
		if top < 0 {
			scroll += top
		}
		if top+lineH > innerH {
			scroll += (top + lineH) - innerH
		}
	}
	if contentH < innerH {
		scroll = 0
	}
	if max := contentH - innerH; scroll > max {
		scroll = max
	}
	if scroll < 0 {
		scroll = 0
	}

	// Draw: selection highlight under the text, then text, then the caret.
	clipPrev := fl.draw.PushClip(sdl.Rect{X: r.X + padX, Y: r.Y + padY, W: innerW, H: innerH})
	selLo, selHi := -1, -1
	if focused {
		selLo, selHi = fl.taSelRange(rc)
	}
	if value == "" && !focused {
		fl.text.Label(r.X+padX, r.Y+padY, placeholder, ColTextDim)
	} else {
		y := r.Y + padY - scroll
		for i := range lines {
			ln := &lines[i]
			dy := y + int32(i)*lineH
			if dy+lineH < r.Y+padY || dy > r.Y+padY+innerH {
				continue
			}
			if selLo >= 0 && selLo < selHi && selLo < ln.end && selHi > ln.start {
				n := utf8.RuneCountInString(ln.text)
				x0 := fl.text.Width(string([]rune(ln.text)[:hvalue.Clamp(selLo-ln.start, 0, n)]))
				x1 := fl.text.Width(string([]rune(ln.text)[:hvalue.Clamp(selHi-ln.start, 0, n)]))
				if x1 > x0 {
					fl.draw.Fill(sdl.Rect{X: r.X + padX + x0, Y: dy, W: x1 - x0, H: lineH},
						selectionColor())
				}
			}
			fl.text.Label(r.X+padX, dy, ln.text, ColText)
		}
	}
	if focused && fl.focus.caretOn && len(lines) > 0 {
		cl := fl.taCaretLine(lines, fl.taCaret)
		if cl < 0 {
			cl = 0
		}
		if cl >= len(lines) {
			cl = len(lines) - 1
		}
		n := utf8.RuneCountInString(lines[cl].text)
		col := hvalue.Clamp(fl.taCaret-lines[cl].start, 0, n)
		cx := r.X + padX + fl.text.Width(string([]rune(lines[cl].text)[:col]))
		fl.draw.Fill(sdl.Rect{X: cx, Y: r.Y + padY + int32(cl)*lineH - scroll, W: 2, H: lineH}, ColText)
	}
	fl.draw.PopClip(clipPrev)

	// Draggable scrollbar on the right.
	track := sdl.Rect{X: r.X + r.W - ScrollBarW, Y: r.Y, W: ScrollBarW, H: r.H}
	scroll = fl.widgets.VScrollbar(barID, track, scroll, contentH, innerH)
	if fl.taScrollField == id || fl.input.capture == barID {
		fl.taScrollField, fl.taScroll = id, scroll
	}

	return value
}

// taSelRange returns the ordered (lo, hi) rune selection, or (0,0) when none.
func (fl *Fields) taSelRange(rc int) (int, int) {
	a, b := fl.taSelAnchor, fl.taCaret
	if a < 0 {
		return 0, 0
	}
	if a > b {
		a, b = b, a
	}
	if a < 0 {
		a = 0
	}
	if b > rc {
		b = rc
	}
	return a, b
}

// taMoveVertical moves the caret one visual line up or down, clamping the column to the target line's length. It
// returns the unchanged value and sets the caret.
func (fl *Fields) taMoveVertical(value string, lines []TextAreaLine, op editOp) string {
	caret := fl.taCaret
	li := fl.taCaretLine(lines, caret)
	col := caret - lines[li].start
	ni := li + 1
	if op == editAreaUp {
		ni = li - 1
	}
	if ni < 0 || ni >= len(lines) {
		return value
	}
	nr := utf8.RuneCountInString(lines[ni].text)
	if col > nr {
		col = nr
	}
	fl.taCaret = lines[ni].start + col
	return value
}

// taCaretLine maps a caret rune index to its visual line. A caret at a hard-break boundary belongs to the next
// line (it renders at that line's start); the end of the value belongs to the last line.
func (fl *Fields) taCaretLine(lines []TextAreaLine, caret int) int {
	for i := range lines {
		if caret >= lines[i].start && caret < lines[i].end {
			return i
		}
	}
	for i := range lines {
		if caret == lines[i].end && i < len(lines)-1 {
			return i + 1
		}
	}
	if len(lines) == 0 {
		return 0
	}
	return len(lines) - 1
}

// taIndexAt maps a click (visual line ly, x px) to a rune index into the value.
func (fl *Fields) taIndexAt(lines []TextAreaLine, ly int, mx int32) int {
	if len(lines) == 0 {
		return 0
	}
	if ly < 0 {
		ly = 0
	}
	if ly >= len(lines) {
		ly = len(lines) - 1
	}
	ln := lines[ly]
	runes := []rune(ln.text)
	for i := range runes {
		if fl.text.Width(string(runes[:i+1])) >= mx {
			return ln.start + i
		}
	}
	return ln.end
}

// Fields.LayoutTextArea lays the value out into visual lines: hard breaks at '\n', then a greedy word wrap at maxW. Each
// line records its [start,end) rune range so caret, click mapping and selection share coordinates.
func (fl *Fields) LayoutTextArea(value string, maxW int32) []TextAreaLine {
	runes := []rune(value)
	const linesInit = 8
	const segInit = 32
	lines := make([]TextAreaLine, 0, linesInit)
	seg := make([]rune, 0, segInit) // the current hard segment (no '\n')
	segStart := 0                   // absolute rune index of seg[0]

	flush := func(hard bool) {
		if len(seg) == 0 {
			// An empty line (two adjacent newlines, or a trailing newline).
			lines = append(lines, TextAreaLine{text: "", start: segStart, end: segStart, hard: hard})
			return
		}
		lo := 0
		for lo < len(seg) {
			hi, lastSpace := lo, -1
			for hi < len(seg) {
				if hi > lo && fl.text.Width(string(seg[lo:hi+1])) > maxW {
					break
				}
				if seg[hi] == ' ' {
					lastSpace = hi
				}
				hi++
			}
			if hi == lo {
				hi = lo + 1 // one overlong word still gets at least one rune per line
			}
			if hi < len(seg) && lastSpace >= lo && lastSpace < hi {
				hi = lastSpace + 1 // prefer breaking at the last space
			}
			lines = append(lines, TextAreaLine{text: string(seg[lo:hi]), start: segStart + lo, end: segStart + hi, hard: false})
			lo = hi
		}
		if hard {
			lines[len(lines)-1].hard = true
		}
	}

	for i := 0; i < len(runes); i++ {
		if runes[i] == '\n' {
			flush(true)
			seg = seg[:0]
			segStart = i + 1
		} else {
			seg = append(seg, runes[i])
		}
	}
	if len(seg) > 0 {
		flush(false)
	} else if len(runes) == 0 || runes[len(runes)-1] == '\n' {
		lines = append(lines, TextAreaLine{text: "", start: segStart, end: segStart, hard: false})
	}
	return lines
}
