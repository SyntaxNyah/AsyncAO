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
}

func newFrame(dd *Dropdowns, fl *Fields, fc *Focus, fo *Fonts, in *Input, ly *Layers, tp *Tips, wn *Window) *Frame {
	return &Frame{dropdowns: dd, fields: fl, focus: fc, fonts: fo, input: in, layers: ly, tips: tp, window: wn}
}

// Begin clears the input snapshot, so it must run before this frame's events reach Input.HandleEvent. The GetMouseState
// seed predates the event pump; mouse events override it.
func (fr *Frame) Begin(dt time.Duration) {
	fr.layers.beginFrame()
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

// BeginDraw opens a real draw pass, separate from Begin so skipped passes keep the last drawn order for Tab.
// fieldSeq is swapped into drawnFieldSeq, so pre-screen readers of "did this field draw?" have an answer without
// allocating.
func (fr *Frame) BeginDraw() {
	fr.layers.openPass()
	fr.focus.beginDraw()
	fr.layers.beginLayerPass()
	fr.window.beginDraw()
	fr.input.beginDraw()
	fr.dropdowns.beginDraw()
}

// Finish paints deferred overlays and closes the draw pass.
func (fr *Frame) Finish() {
	fr.window.applyCursor()
	fr.dropdowns.finish()
	fr.layers.handleOutsidePress()
	fr.layers.finish()
}
