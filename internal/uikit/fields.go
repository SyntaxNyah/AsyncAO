package uikit

import (
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"time"
)

// Fields owns text editing state.
type Fields struct {
	// Text-field selection: the anchor (rune index) in the focused field, -1 = none; the caret is the moving end.
	selAnchor  int
	caret      int      // caret position (RUNE index) in the focused field's value
	caretField WidgetID // which field the caret belongs to (NoWidget = none); focus change resets it
	// Per-field undo/redo histories: bounded map + LRU order. fieldHistScope identifies the tab whose histories are
	// being tracked, so each tab keeps its own undo/redo across switches and drafts cannot undo into another tab.
	fieldHists     map[fieldHistKey]*fieldHistory
	fieldHistUse   []fieldHistKey
	fieldHistScope string
	// Hold-to-clear: holding holdKey for holdThreshold wipes the focused field. holdAcc uses SDL live state, so a
	// missed KEYUP can't strand it.
	holdOn        bool
	holdKey       sdl.Keycode
	holdThreshold time.Duration
	holdAcc       time.Duration
	holdFired     bool
	// wordDeleteOn mirrors the WordDelete pref, stamped per frame, as textField has no Prefs handle. Config state, not
	// reset.
	wordDeleteOn bool
	// The focused field's sticky horizontal scroll: it moves only when the caret would leave the view (scrollKeep), so
	// text doesn't slide under the cursor during a drag-selection. Resets with focus.
	fieldScrollID WidgetID
	fieldScroll   int32
	// Right-gutter reservation for the next text field with this id (Fields.ReserveTail), so its text clips before a
	// widget painted inside its box. A single value, as a map would allocate on the draw path; cleared each Frame.Begin.
	tailReserveID WidgetID
	tailReserveW  int32
	// Multiline Fields.TextArea state: taCaret/taSelAnchor are rune indices, taScroll is in pixels, taCaretField owns the
	// caret. Focus is shared with Fields.TextField, but the caret lives here so the single-line math stays independent.
	taCaret      int
	taSelAnchor  int
	taCaretField WidgetID
	taScroll     int32
	// taScrollField is the text area taScroll belongs to.
	taScrollField WidgetID
	ren           *sdl.Renderer
	draw          *Draw
	focus         *Focus
	fonts         *Fonts
	input         *Input
	scale         *Scale
	text          *Text
	widgets       *Widgets
	window        *Window
}

func newFields(ren *sdl.Renderer, dr *Draw, fc *Focus, fo *Fonts, in *Input, sc *Scale, tx *Text, wg *Widgets, wn *Window) *Fields {
	return &Fields{ren: ren, draw: dr, focus: fc, fonts: fo, input: in, scale: sc, text: tx, widgets: wg, window: wn}
}

func (fl *Fields) beginFrame() {
	fl.tailReserveID, fl.tailReserveW = NoWidget, 0
}

func (fl *Fields) clearSelection() { fl.selAnchor = -1 }

// ResetCaret puts the focused field's caret at the end of its text at the next draw.
func (fl *Fields) ResetCaret() { fl.caretField = NoWidget }

func (fl *Fields) advance(dt time.Duration, ctrlHeld bool) {
	// Hold-to-clear timer, using holdKey/holdOn stamped last frame. !ctrlHeld: Ctrl+key is a chord, and with Backspace
	// bound holding Ctrl+Backspace would wipe the field instead of deleting words.
	if fl.holdOn && fl.input.keyHeld(fl.holdKey) && !ctrlHeld {
		fl.holdAcc += dt
	} else {
		fl.holdAcc = 0
		fl.holdFired = false
	}
}

// fieldCaretWLog is the caret's logical width, projected to a constant device width so it can't flicker at
// fractional scale.
const fieldCaretWLog = 2

// fieldSelInset and fieldCaretInset keep a text field's selection and caret off its top and bottom edges.
const fieldSelInset = 3

const fieldCaretInset = 4

// ReserveTail declares px logical pixels at the right edge of the next text field with this id as covered by
// something the caller paints on top (the IC counter, the muted chip), so the value clips before that band. One
// reservation is kept, consumed by the first matching field and cleared by Frame.Begin. px <= 0 is a no-op.
func (fl *Fields) ReserveTail(id WidgetID, px int32) {
	if id == NoWidget || px <= 0 {
		return
	}
	fl.tailReserveID, fl.tailReserveW = id, px
}

// takeFieldTail consumes a pending Fields.ReserveTail for id (0 if none or declared for another field).
func (fl *Fields) takeFieldTail(id WidgetID) int32 {
	if fl.tailReserveID != id {
		return 0
	}
	w := fl.tailReserveW
	fl.tailReserveID, fl.tailReserveW = NoWidget, 0
	return w
}

// DrewLastFrame reports whether a Fields.TextField with this id was painted on the last frame that drew. It reads
// drawnFieldSeq, not fieldSeq: fieldSeq is the list this pass is building and is already emptied by Frame.BeginDraw when
// pre-screen callers run. drawnFieldSeq survives skipped frames, which the Tab cycle needs too.
func (fl *Fields) DrewLastFrame(id WidgetID) bool {
	for _, f := range fl.focus.drawnFieldSeq {
		if f == id {
			return true
		}
	}
	return false
}

// Fields.SetHoldClear stamps the hold-to-clear config for the frame; accumulation runs in Frame.Begin and the focused field
// clears.
func (fl *Fields) SetHoldClear(on bool, key sdl.Keycode, threshold time.Duration) {
	fl.holdOn, fl.holdKey, fl.holdThreshold = on, key, threshold
}

// Fields.SetWordDelete stamps the Ctrl+Backspace word-delete pref for the frame; textField gates the captured chord on it at
// consumption.
func (fl *Fields) SetWordDelete(on bool) {
	fl.wordDeleteOn = on
}
