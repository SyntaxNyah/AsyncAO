package uikit

import "github.com/SyntaxNyah/AsyncAO/internal/sdl"

// A click is a press and a release on the same widget. The first widget this pass asks about a new press, and that
// covers the press point, takes the pointer until the button goes up: no other widget hovers or clicks meanwhile.

// WidgetID names a widget across frames, so the press it took can be matched with its release.
type WidgetID uint64

const (
	// NoWidget is no widget: nothing holds the pointer or the keyboard.
	NoWidget WidgetID = 0
	// pressOnNothing holds the pointer for a press no widget took, so none hovers or clicks until the release.
	pressOnNothing = ^NoWidget
)

// FNV-1a, 64-bit.
const (
	idOffsetBasis WidgetID = 14695981039346656037
	idPrime       WidgetID = 1099511628211
	idIntBytes             = 8
	byteBits               = 8
	byteMask      WidgetID = 0xff
)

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

// Pressable is a widget that can be clicked, with rect r this frame.
func (c *Ctx) Pressable(id WidgetID, r sdl.Rect, opts PressOpts) PressResult {
	took := c.takePress(id, r)
	own := c.capture == id
	hover := c.Hovering(r) && (own || c.capture == NoWidget)
	res := PressResult{Hover: hover, Pressed: own && c.mouseDown}
	switch {
	case opts.OnPress:
		res.Clicked = took
	case own && c.clicked:
		// The owner consumes its release even outside its rect. No widget underneath a drag may see that release.
		res.Clicked = hover
		c.clicked = false
	}
	if res.Clicked {
		// A press that clicked is used up: what the click opens this frame must not close on it.
		c.pressFresh = false
	}
	return res
}

// takePress gives a new press to id when it is the first widget asked that covers the press point.
func (c *Ctx) takePress(id WidgetID, r sdl.Rect) bool {
	if id == NoWidget || !c.pressFresh || c.capture != NoWidget || !c.hitAt(c.downX, c.downY, r) {
		return false
	}
	c.capture = id
	return true
}

// Capture gives the pointer to id until the button goes up, whichever widget took the press.
func (c *Ctx) Capture(id WidgetID) { c.capture = id }

// HasCapture reports that id holds the pointer.
func (c *Ctx) HasCapture(id WidgetID) bool { return c.capture == id }

// TakePressOutside reports a new press outside r, so a menu closes on it. A press no widget holds is taken, so its
// release clicks nothing; a widget that already took it keeps it.
func (c *Ctx) TakePressOutside(r sdl.Rect) bool {
	if !c.pressFresh || PointIn(c.downX, c.downY, r) {
		return false
	}
	if c.capture == NoWidget {
		c.capture = pressOnNothing
	}
	return true
}

// hitAt is Hovering for any point: it honors modal, clip, overlay and layer blocks.
func (c *Ctx) hitAt(x, y int32, r sdl.Rect) bool {
	// While a modal is up every other widget reads as not hovered, even one directly under an open list, so a click
	// can't fall through. The modal owner uses raw PointIn().
	if c.modalOn {
		return false
	}
	// A clipped widget only exists inside its clip; without this a half-culled list row hit-tests below its panel.
	if c.clipOn && !PointIn(x, y, c.clipRect) {
		return false
	}
	// A later-drawn overlay owns its pixels, and so the input there. Raw PointIn() sites still see through unless they
	// call c.UnderOverlay. The occluder hit-tests from inside PushOverlayOwner.
	if c.UnderOverlay(x, y) {
		return false
	}
	if !c.layerHit(x, y) {
		return false
	}
	return PointIn(x, y, r)
}

// notePress starts a new press: no widget holds the pointer until a draw pass gives it one.
func (c *Ctx) notePress() {
	c.pressFresh = true
	c.capture = NoWidget
}

// settlePress runs at the start of a frame. A press a finished pass gave to no widget goes to nobody, and the pointer
// is free again once the button is up.
func (c *Ctx) settlePress() {
	if c.drewSinceFrame {
		if c.pressFresh && c.capture == NoWidget {
			c.capture = pressOnNothing
		}
		c.pressFresh = false
	}
	c.drewSinceFrame = false
	if !c.mouseDown && !c.pressFresh {
		c.capture = NoWidget
	}
}
