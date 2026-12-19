package uikit

import (
	"time"
)

// Focus owns keyboard focus and Tab order.
type Focus struct {
	focusID  WidgetID
	caretOn  bool
	caretAcc time.Duration
	// Tab focus cycling: Fields.TextField records draw order here, and the next Frame.Begin moves focus along it.
	// At Tab time orderTabChain re-seats the fields tabRank ranks into one block in rank order.
	fieldSeq []WidgetID
	tabRank  func(id WidgetID) int
	// drawnFieldSeq is fieldSeq from the last finished frame, swapped in Frame.BeginDraw. fieldSeq is empty for the
	// pre-screen half of App.Frame, so claimTypingForIC needs this. Swapped, not copied, so it costs no allocation.
	drawnFieldSeq []WidgetID
	// focusNext is a queued Focus.Request request, applied at the next Frame.Begin so it survives this frame's click-away
	// unfocus.
	focusNext WidgetID
	fields    *Fields
}

func newFocus() *Focus { return &Focus{} }

func (fc *Focus) beginFrame(tabPressed, back bool) {
	// Tab cycling runs on the previous frame's field order.
	if tabPressed && len(fc.fieldSeq) > 0 {
		// The chat fields cycle in AO2's chain (courtroom.cpp:187-210 construction order), not the draw order.
		orderTabChain(fc.fieldSeq, fc.tabRank)
		fc.focusID = cycleField(fc.fieldSeq, fc.focusID, back)
		fc.caretOn = true // land visible: the caret shows where focus went
		fc.caretAcc = 0
	}
	// fieldSeq is not cleared here: Frame.Begin also runs on frames the loop skips, which would leave Tab cycling an
	// empty list. It rolls over in Frame.BeginDraw.
	if fc.focusNext != NoWidget {
		fc.focusID = fc.focusNext
		fc.focusNext = NoWidget
		fc.caretOn = true
		fc.caretAcc = 0
	}
}

func (fc *Focus) advance(dt time.Duration) {
	fc.caretAcc += dt
	if fc.caretAcc >= caretBlink {
		fc.caretAcc = 0
		fc.caretOn = !fc.caretOn
	}
}

func (fc *Focus) beginDraw() {
	fc.drawnFieldSeq, fc.fieldSeq = fc.fieldSeq, fc.drawnFieldSeq[:0]
}

func (fc *Focus) setFocusID(id WidgetID) { fc.focusID = id }
func (fc *Focus) appendField(id WidgetID) {
	fc.fieldSeq = append(fc.fieldSeq, id)
}
func (fc *Focus) truncateFields(n int) {
	if len(fc.fieldSeq) > n {
		fc.fieldSeq = fc.fieldSeq[:n]
	}
}

const caretBlink = 500 * time.Millisecond

// Focus.NextCaretFlip reports the time until the focused caret toggles (ok=false with no focus), so the loop can wake then.
func (fc *Focus) NextCaretFlip() (time.Duration, bool) {
	if fc.focusID == NoWidget {
		return 0, false
	}
	d := caretBlink - fc.caretAcc
	if d < 0 {
		d = 0
	}
	return d, true
}

// Focus.CaretVisible reports the blink state; the loop's skip check compares it with the state last drawn.
func (fc *Focus) CaretVisible() (on, focused bool) {
	return fc.caretOn, fc.focusID != NoWidget
}

// Request queues keyboard focus onto a Fields.TextField id (AO2-Client focus_ic_input).
func (fc *Focus) Request(id WidgetID) { fc.focusNext = id }

// ID is the id of the field that has the keyboard, "" for none.
func (fc *Focus) ID() WidgetID { return fc.focusID }

// Set gives field id the keyboard now, with its caret shown.
func (fc *Focus) Set(id WidgetID) {
	fc.focusID = id
	fc.caretOn, fc.caretAcc = true, 0
}

// Blur takes the keyboard from every field and drops the selection.
func (fc *Focus) Blur() {
	fc.focusID = NoWidget
	fc.fields.clearSelection()
}

// PassRequest moves a Focus.Request request made on c to another Ctx, for a window whose fields live in another.
func (fc *Focus) PassRequest(to *Ctx) {
	if fc.focusNext != NoWidget {
		to.Focus.Request(fc.focusNext)
		fc.focusNext = NoWidget
	}
}

// Focus.CaretShown reports the blinking caret in its visible phase.
func (fc *Focus) CaretShown() bool { return fc.caretOn }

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
