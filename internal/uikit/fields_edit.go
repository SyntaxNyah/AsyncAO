package uikit

import (
	"time"
	"unicode/utf8"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// editOpts says how a focused field takes its edits.
type editOpts struct {
	multiline bool
	mask      bool
	lines     []TextAreaLine // the laid-out lines of a multiline field, for Up/Down
}

// CopyText puts text on the clipboard; every copy of selected text, editable or read-only, goes through it.
func (fl *Fields) CopyText(text string) {
	_ = sdl.SetClipboardText(text)
}

// copyRange copies the rune range [lo,hi) of value, or the whole value when the range is empty.
func (fl *Fields) copyRange(value string, lo, hi int) {
	if lo < hi {
		fl.CopyText(string([]rune(value)[lo:hi]))
	} else if value != "" {
		fl.CopyText(value)
	}
}

// focusCaret puts a freshly focused field's caret at its end, clamps caret and anchor to a value that shrank, and
// turns Ctrl+A into a whole-value selection.
func (fl *Fields) focusCaret(id WidgetID, rc int) {
	if fl.caretField != id {
		fl.caret = rc
		fl.caretField = id
		fl.selAnchor = -1
	}
	fl.caret = min(max(fl.caret, 0), rc)
	if fl.selAnchor > rc {
		fl.selAnchor = rc
	}
	if fl.input.selectAll {
		fl.selAnchor, fl.caret = 0, rc
		fl.input.clearSelectAll()
	}
}

// editValue applies this frame's undo, redo, copy, cut, typing and caret keys to the focused field's value. enter
// reports a submit; a multiline field turns Enter into a newline instead.
func (fl *Fields) editValue(hist *fieldHistory, value string, o editOpts) (out string, enter bool) {
	rc := utf8.RuneCountInString(value)
	// Ctrl+Z / Ctrl+Y (routed to undoReq/redoReq pre-screen) step this field's history, consumed even when the
	// stack is empty so the chord never reaches a z/y hotkey.
	if fl.input.undoReq || fl.input.redoReq {
		if snap, ok := hist.step(value, fl.caret, fl.input.redoReq); ok {
			value = snap.value
			rc = utf8.RuneCountInString(value)
			fl.caret = min(snap.caret, rc)
			fl.selAnchor = -1
		}
		fl.input.clearUndoRedo()
	}
	selLo, selHi := fl.fieldSel(rc)
	if fl.input.copyReq && !o.mask {
		fl.copyRange(value, selLo, selHi)
	}
	prevVal, prevCaret := value, fl.caret
	switch {
	case !o.multiline && fl.holdOn && fl.holdAcc >= fl.holdThreshold && !fl.holdFired && value != "":
		fl.holdFired = true
		value, fl.caret = "", 0
		fl.selAnchor = -1
	case fl.input.cutReq:
		if selLo < selHi {
			if !o.mask {
				fl.CopyText(string([]rune(value)[selLo:selHi]))
			}
			value, fl.caret = editStep(value, fl.caret, editInput{op: editDelete, selStart: selLo, selEnd: selHi})
		} else {
			if value != "" && !o.mask {
				fl.CopyText(value)
			}
			value, fl.caret = "", 0
		}
		fl.selAnchor = -1
		fl.input.clearSelectAll()
	default:
		value = fl.typeInto(value, selLo, selHi, o)
	}
	if value != prevVal {
		hist.record(prevVal, prevCaret, value, time.Now())
	}
	return value, fl.input.enter && !o.multiline
}

// typeInto applies typed text, deletes and caret keys.
func (fl *Fields) typeInto(value string, selLo, selHi int, o editOpts) string {
	in := editInput{
		typed: fl.input.typed + fl.input.pasted,
		// wordBack is gated on the WordDelete pref here, at consumption: with the pref off a focused Ctrl+Backspace is
		// a consumed no-op and cannot reach a Ctrl+Backspace hotkey.
		back:     fl.input.backspace,
		wordBack: fl.input.wordBack && fl.wordDeleteOn,
		wordFwd:  fl.input.wordFwdDel && fl.wordDeleteOn,
	}
	if o.multiline {
		in.typed = fl.input.typed + fl.input.pastedRaw // raw paste keeps the newlines a multiline field is for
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
		if o.multiline {
			in.op = editAreaUp
		}
	case sdl.K_DOWN:
		if o.multiline {
			in.op = editAreaDown
		}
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
	if o.multiline && fl.input.enter && in.typed == "" && in.op == editNone && !in.back && !in.wordBack && !in.wordFwd {
		in.typed = "\n"
	}
	if in.typed == "" && !in.back && !in.wordBack && !in.wordFwd && in.op == editNone {
		return value
	}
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
	if in.op == editAreaUp || in.op == editAreaDown {
		fl.moveVertical(o.lines, in.op)
	} else {
		value, fl.caret = editStep(value, fl.caret, in)
	}
	if !extend {
		fl.selAnchor = -1
	}
	switch fl.input.keyPressed { // consume nav keys so char keybinds don't also fire
	case sdl.K_LEFT, sdl.K_RIGHT, sdl.K_HOME, sdl.K_END, sdl.K_DELETE:
		fl.input.TakeKey()
	case sdl.K_UP, sdl.K_DOWN:
		if o.multiline {
			fl.input.TakeKey()
		}
	}
	return value
}
