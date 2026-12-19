package uikit

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// widgetFrame seeds one frame: the cursor at x, y with the button held or not, and a release when it just came up.
func widgetFrame(c *Ctx, x, y int32, down bool) {
	was := c.Input.mouseDown
	c.Frame.Begin(frameHarnessDt)
	c.Frame.BeginDraw()
	c.Input.mouseX, c.Input.mouseY = x, y
	if down && !was {
		c.Input.downX, c.Input.downY = x, y
		c.Input.notePress()
	}
	c.Input.mouseDown, c.Input.clicked = down, was && !down
}

var (
	widgetRect = sdl.Rect{X: 100, Y: 100, W: 110, H: 20}
	widgetMidY = widgetRect.Y + widgetRect.H/2
)

const outsideX = int32(20) // left of widgetRect, beyond every grab margin

func TestButtonsNeedThePressToStartOnThem(t *testing.T) {
	c := newFontCtx(t)
	const inside = int32(105)
	for name, draw := range map[string]func() bool{
		"button":             func() bool { return c.Widgets.Button(ID("button"), widgetRect, "Send") },
		"checkbox":           func() bool { return c.Widgets.Checkbox(ID("checkbox"), widgetRect.X, widgetRect.Y, "Flip", false) },
		"checkbox in a rect": func() bool { return c.Widgets.CheckboxIn(ID("checkbox-in"), widgetRect, "Flip", false) },
		"dropdown": func() bool {
			id := ID("dd")
			c.Dropdowns.Show(id, widgetRect, []string{"a", "b"}, 0)
			open := c.Dropdowns.ddOpen != NoWidget
			c.Dropdowns.ddOpen = NoWidget
			return open
		},
	} {
		for _, tc := range []struct {
			name        string
			press, lift int32
			want        bool
		}{
			{"press and release on it", inside, inside, true},
			{"release drifts onto it", outsideX, inside, false},
			{"press slides off it", inside, outsideX, false},
		} {
			t.Run(name+"/"+tc.name, func(t *testing.T) {
				widgetFrame(c, tc.press, widgetMidY, true)
				if draw() {
					t.Error("fired before the release")
				}
				widgetFrame(c, tc.lift, widgetMidY, false)
				if got := draw(); got != tc.want {
					t.Errorf("fired = %v, want %v", got, tc.want)
				}
			})
		}
	}
}

func TestControlsShowHoverAndPress(t *testing.T) {
	c := newFontCtx(t)
	face := func() sdl.Color {
		p := c.Input.Pressable(ID("face"), widgetRect, PressOpts{})
		return faceColor(p, ColPanel, ColPanelHi)
	}
	widgetFrame(c, outsideX, widgetMidY, false)
	idle := face()
	widgetFrame(c, widgetRect.X, widgetMidY, false)
	hover := face()
	widgetFrame(c, widgetRect.X, widgetMidY, true)
	pressed := face()
	if idle == hover || hover == pressed || idle == pressed {
		t.Errorf("idle %v, hover %v and pressed %v must all differ", idle, hover, pressed)
	}
	widgetFrame(c, outsideX, widgetMidY, true)
	if face() != idle {
		t.Error("a press that slid off must look idle, since releasing there does nothing")
	}
}

func TestSliderDrag(t *testing.T) {
	const maxVal, start = int32(100), int32(50)
	const thumbMid = int32(155) // widgetRect spans 100 steps of one pixel with a 10 px thumb
	c := newFontCtx(t)
	value := start
	frame := func(x int32, down bool) {
		widgetFrame(c, x, widgetMidY, down)
		value = c.Widgets.Slider(ID("s"), widgetRect, value, maxVal)
	}

	frame(outsideX, true)
	frame(thumbMid+30, true)
	if value != start {
		t.Errorf("a drag that began elsewhere moved the slider to %d", value)
	}
	frame(thumbMid+30, false)

	for _, x := range []int32{thumbMid - 4, thumbMid + 4} { // both ends of the thumb
		frame(x, true)
		if value != start {
			t.Errorf("pressing the thumb at %d moved it to %d", x, value)
		}
		frame(x+10, true)
		if value != start+10 {
			t.Errorf("dragging 10 px from %d gave %d, want %d", x, value, start+10)
		}
		frame(x, true)
		frame(x, false)
	}

	frame(widgetRect.X+widgetRect.W-1, true)
	if value != maxVal {
		t.Errorf("a press at the end of the track gave %d, want %d", value, maxVal)
	}
	frame(outsideX, true)
	if value != 0 {
		t.Errorf("dragging past the start gave %d, want 0", value)
	}
}

func TestScrollbarThumbStaysUnderTheCursor(t *testing.T) {
	const content, visible = int32(1000), int32(100)
	track := sdl.Rect{X: 100, Y: 100, W: 10, H: 100}
	c := newFontCtx(t)
	const x, thumbTop = int32(105), int32(101)
	scroll := int32(0)
	frame := func(y int32, down bool) {
		widgetFrame(c, x, y, down)
		scroll = c.Widgets.VScrollbar(ID("v"), track, scroll, content, visible)
	}
	frame(thumbTop, true)
	if scroll != 0 {
		t.Errorf("pressing the thumb scrolled to %d", scroll)
	}
	frame(track.Y+track.H, true)
	if scroll != content-visible {
		t.Errorf("dragging to the end scrolled to %d, want %d", scroll, content-visible)
	}
	frame(thumbTop, true)
	if scroll != 0 {
		t.Errorf("dragging back scrolled to %d, want 0", scroll)
	}
}

func TestCursorShapeFollowsTheWidgets(t *testing.T) {
	c := newFontCtx(t)
	frame := func(x int32, down bool) sdl.SystemCursor {
		widgetFrame(c, x, widgetMidY, down)
		c.Fields.TextField(ID("f"), widgetRect, "", "")
		c.Frame.Finish()
		return c.Window.cursorShown
	}
	if got := frame(outsideX, false); got != sdl.CursorArrow {
		t.Errorf("beside the field: cursor %d, want the arrow", got)
	}
	if got := frame(widgetRect.X+1, false); got != sdl.CursorText {
		t.Errorf("over the field: cursor %d, want the text cursor", got)
	}
	frame(widgetRect.X+1, true)
	if got := frame(outsideX, true); got != sdl.CursorText {
		t.Errorf("selecting past the field's edge: cursor %d, want the text cursor", got)
	}
	if got := frame(outsideX, false); got != sdl.CursorArrow {
		t.Errorf("after the release: cursor %d, want the arrow", got)
	}
}

func TestResizeGripShowsTheCornerCursor(t *testing.T) {
	c := newFontCtx(t)
	grip := sdl.Rect{X: widgetRect.X, Y: widgetRect.Y, W: widgetRect.H, H: widgetRect.H}
	frame := func(x int32) sdl.SystemCursor {
		widgetFrame(c, x, widgetMidY, false)
		c.Widgets.ResizeGrip(grip)
		c.Frame.Finish()
		return c.Window.cursorShown
	}
	if got := frame(grip.X + 1); got != sdl.CursorResizeCorner {
		t.Errorf("over the grip: cursor %d, want the corner resize cursor", got)
	}
	if got := frame(outsideX); got != sdl.CursorArrow {
		t.Errorf("beside the grip: cursor %d, want the arrow", got)
	}
}
