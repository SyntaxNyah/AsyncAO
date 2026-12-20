package uikit

import "time"

// Frame coordinates the kit's per-frame lifecycle.
type Frame struct {
	dropdowns *Dropdowns
	fields    *Fields
	focus     *Focus
	fonts     *Fonts
	input     *Input
	layers    *Layers
	tips      *Tips
	window    *Window

	drawPass  uint64
	drawOpen  bool
	decisions [frameDecisionCap]WidgetID
	decisionN int
}

// frameDecisionCap bounds the decisions recorded between one Frame.Begin and the next.
const frameDecisionCap = 16

func newFrame(dd *Dropdowns, fl *Fields, fc *Focus, fo *Fonts, in *Input, ly *Layers, tp *Tips, wn *Window) *Frame {
	return &Frame{dropdowns: dd, fields: fl, focus: fc, fonts: fo, input: in, layers: ly, tips: tp, window: wn}
}

// Begin clears the input snapshot, so it must run before this frame's events reach Input.HandleEvent. The GetMouseState
// seed predates the event pump; mouse events override it.
func (fr *Frame) Begin(dt time.Duration) {
	fr.drawOpen = false
	fr.ClearDecisions()
	fr.fonts.beginFrame()
	fr.focus.beginFrame(fr.input.tabPressed, fr.input.tabShift)
	fr.dropdowns.beginFrame()
	fr.input.settlePress()
	fr.input.clearPress()
	fr.fields.beginFrame()
	fr.input.clearKeys()
	fr.tips.beginFrame()
	fr.input.sample()
	fr.focus.advance(dt)
	fr.dropdowns.advance(dt)
	fr.fields.advance(dt, fr.input.ctrlHeld)
}

// ClearDecisions starts an empty decision record without changing the input snapshot.
func (fr *Frame) ClearDecisions() { fr.decisionN = 0 }

// Decide records id for this frame and reports whether the caller should make the decision. Later callers read the
// owner’s recorded result with Decided; a full record leaves the decision unrecorded rather than returning a stale one.
func (fr *Frame) Decide(id WidgetID) bool {
	if id == NoWidget || fr.Decided(id) {
		return false
	}
	if fr.decisionN >= frameDecisionCap {
		return false
	}
	fr.decisions[fr.decisionN] = id
	fr.decisionN++
	return true
}

// Decided reports whether id has already been decided this frame.
func (fr *Frame) Decided(id WidgetID) bool {
	for i := 0; i < fr.decisionN; i++ {
		if fr.decisions[i] == id {
			return true
		}
	}
	return false
}

// DrawPassOpen reports whether the kit is between BeginDraw and Finish.
func (fr *Frame) DrawPassOpen() bool { return fr.drawOpen }

// BeginDraw opens a real draw pass, separate from Begin so skipped passes keep the last drawn order for Tab.
// fieldSeq is swapped into drawnFieldSeq, so pre-screen readers of "did this field draw?" have an answer without
// allocating.
func (fr *Frame) BeginDraw() {
	previousPass := fr.drawPass
	fr.drawPass++
	fr.drawOpen = true
	fr.focus.beginDraw()
	fr.layers.beginLayerPass()
	fr.window.beginDraw()
	fr.input.beginDraw(fr.drawPass)
	fr.dropdowns.beginDraw(previousPass)
}

// Finish paints deferred overlays and closes the draw pass.
func (fr *Frame) Finish() {
	fr.window.applyCursor()
	fr.dropdowns.finish()
	fr.layers.handleOutsidePress()
	fr.layers.finish()
	fr.drawOpen = false
}
