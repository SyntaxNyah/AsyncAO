package uikit

import (
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// WidgetID names a widget across frames, so the press it took can be matched with its release.
type WidgetID uint64

// NoWidget is no widget: nothing holds the pointer or the keyboard.
const NoWidget WidgetID = 0

// pressOnNothing holds the pointer for a press no widget took, so none hovers or clicks until the release.
const pressOnNothing = ^NoWidget

// FNV-1a, 64-bit.
const idOffsetBasis WidgetID = 14695981039346656037

const idPrime WidgetID = 1099511628211

const idIntBytes = 8

const byteBits = 8

const byteMask WidgetID = 0xff

// ID is the WidgetID for a name.
func ID(name string) WidgetID { return idOffsetBasis.With(name) }

// With is the id of a part named name inside id's widget.
func (id WidgetID) With(name string) WidgetID {
	for i := 0; i < len(name); i++ {
		id ^= WidgetID(name[i])
		id *= idPrime
	}
	return id
}

// At is the id of the n-th of a repeated widget.
func (id WidgetID) At(n int) WidgetID {
	v := uint64(n)
	for range idIntBytes {
		id ^= WidgetID(v & uint64(byteMask))
		id *= idPrime
		v >>= byteBits
	}
	return id
}

// PressOpts says how a pressable widget acts.
type PressOpts struct {
	// OnPress makes the press itself the click, so a slow release cannot land on the wrong widget.
	OnPress bool
}

// PressResult is a pressable widget's state this frame.
type PressResult struct {
	// Hover: the pointer is over the widget, and no other widget holds it.
	Hover bool
	// Pressed: the widget holds the pointer and the button is still down.
	Pressed bool
	// Clicked: the button went down on the widget and came up over it (with OnPress, went down on it).
	Clicked bool
}

// Input.Pressable is a widget that can be clicked, with rect r this frame.
func (in *Input) Pressable(id WidgetID, r sdl.Rect, opts PressOpts) PressResult {
	took := in.takePress(id, r)
	own := in.capture == id
	hover := in.Hovering(r) && (own || in.capture == NoWidget)
	res := PressResult{Hover: hover, Pressed: own && in.MouseDown()}
	switch {
	case opts.OnPress:
		res.Clicked = took
	case own && in.clickPending():
		// The owner consumes its release even outside its rect. No widget underneath a drag may see that release.
		res.Clicked = hover
		in.clicked = false
	}
	if res.Clicked {
		// A press that clicked is used up: what the click opens this frame must not close on it.
		in.pressFresh = false
	}
	return res
}

// clickPending reports an unconsumed left click visible to the current layer.
func (in *Input) clickPending() bool { return in.clicked && !in.layers.pointerBelowModal() }

// takePress gives a new press to id when it is the first widget asked that covers the press point.
func (in *Input) takePress(id WidgetID, r sdl.Rect) bool {
	if id == NoWidget || !in.Pressed() || in.capture != NoWidget || !in.hitAt(in.downX, in.downY, r) {
		return false
	}
	in.capture = id
	return true
}

// Capture gives the pointer to id until the button goes up, whichever widget took the press.
func (in *Input) Capture(id WidgetID) { in.capture = id }

// Input.HasCapture reports that id holds the pointer.
func (in *Input) HasCapture(id WidgetID) bool { return in.capture == id }

// Input.TakePressOutside reports a new press outside r, so a menu closes on it. A press no widget holds is taken, so its
// release clicks nothing; a widget that already took it keeps it.
func (in *Input) TakePressOutside(r sdl.Rect) bool {
	if !in.Pressed() || PointIn(in.downX, in.downY, r) {
		return false
	}
	if in.capture == NoWidget {
		in.capture = pressOnNothing
	}
	return true
}

// hitAt is Input.Hovering for any point: it honors clip and layer blocks.
func (in *Input) hitAt(x, y int32, r sdl.Rect) bool {
	// A clipped widget only exists inside its clip; without this a half-culled list row hit-tests below its panel.
	if in.draw.clipOn && !PointIn(x, y, in.draw.clipRect) {
		return false
	}
	if !in.layers.layerHit(x, y) {
		return false
	}
	return PointIn(x, y, r)
}

// notePress starts a new press: no widget holds the pointer until a draw pass gives it one.
func (in *Input) notePress() {
	in.pressFresh = true
	in.capture = NoWidget
}

// settlePress runs at the start of a frame. A press a finished pass gave to no widget goes to nobody, and the pointer
// is free again once the button is up.
func (in *Input) settlePress() {
	if in.drewSinceFrame {
		if in.pressFresh && in.capture == NoWidget {
			in.capture = pressOnNothing
		}
		in.pressFresh = false
	}
	in.drewSinceFrame = false
	if !in.mouseDown && !in.pressFresh {
		in.capture = NoWidget
	}
}
