package uikit

import (
	"strconv"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
)

func kitScrollFixture(t *testing.T, now *time.Time) *Ctx {
	t.Helper()
	c := newFontCtx(t)
	c.Scrolls.clock = func() time.Time { return *now }
	return c
}

func TestKitScrollbarEasesAndClampsLikeMarkupScroller(t *testing.T) {
	h := newScrollTestHarness(t, "auto", "", scrollTestTallH, strconv.Itoa(scrollTestContentW)+"px")
	start := time.Unix(10, 0)
	scrollTestAdvance(h, start)
	track := scrollTestBars(h)[0].Rect
	scrollTestWheel(h, &sdl.MouseWheelEvent{Type: sdl.MOUSEWHEEL, Y: -1})
	scrollTestAdvance(h, start.Add(scrollTestSmoothHalf))
	markupMid := -scrollTestContentRect(h).Y
	scrollTestAdvance(h, start.Add(SmoothScrollDuration))
	markupEnd := -scrollTestContentRect(h).Y

	now := start
	c := kitScrollFixture(t, &now)
	id := ID("kit")
	scroll := int32(0)
	frame := func(want int32) {
		widgetFrame(c, outsideX, widgetMidY, false)
		scroll = c.Widgets.VScrollbar(id, kitTrack(track), want, scrollTestTallH, scrollTestBoxH)
	}
	frame(0)
	frame(ScrollStepPx)
	now = start.Add(scrollTestSmoothHalf)
	frame(scroll)
	if scroll != markupMid {
		t.Errorf("mid-scroll offset = %d, markup scroller has %d", scroll, markupMid)
	}
	now = start.Add(SmoothScrollDuration)
	frame(scroll)
	if scroll != markupEnd || scroll != ScrollStepPx {
		t.Errorf("settled offset = %d, markup scroller has %d, want %d", scroll, markupEnd, ScrollStepPx)
	}
	frame(scrollTestTallH + scrollTestTallH)
	now = now.Add(SmoothScrollDuration)
	frame(scroll)
	if want := int32(scrollTestTallH - scrollTestBoxH); scroll != want {
		t.Errorf("scrolling past the end settled at %d, want %d", scroll, want)
	}
	frame(-scrollTestTallH)
	now = now.Add(SmoothScrollDuration)
	frame(scroll)
	if scroll != 0 {
		t.Errorf("scrolling past the start settled at %d, want 0", scroll)
	}
}

func TestKitScrollbarDragMatchesMarkupScroller(t *testing.T) {
	h := newScrollTestHarness(t, "auto", "", scrollTestTallH, strconv.Itoa(scrollTestContentW)+"px")
	track := scrollTestBars(h)[0].Rect
	x := int32(track.X + track.W/2)
	y := int32(track.Y + scrollTestTrackInset)
	scrollTestPointer(h, x, y)
	h.instance.HandleEvent(h.ctx, &sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONDOWN, Button: sdl.BUTTON_LEFT, X: x, Y: y})
	scrollTestPointer(h, x, y+scrollTestDragY)
	markup := -scrollTestContentRect(h).Y

	now := time.Unix(10, 0)
	c := kitScrollFixture(t, &now)
	scroll := int32(0)
	frame := func(py int32, down bool) {
		widgetFrame(c, x, py, down)
		scroll = c.Widgets.VScrollbar(ID("kit"), kitTrack(track), scroll, scrollTestTallH, scrollTestBoxH)
	}
	frame(y, true)
	frame(y+scrollTestDragY, true)
	if d := scroll - markup; d < -1 || d > 1 {
		t.Errorf("dragged offset = %d, markup scroller has %d", scroll, markup)
	}
}

func TestReducedMotionScrollsAtOnce(t *testing.T) {
	now := time.Unix(10, 0)
	c := kitScrollFixture(t, &now)
	c.ReducedMotion = true
	track := sdl.Rect{X: 100, Y: 100, W: 10, H: 100}
	widgetFrame(c, outsideX, widgetMidY, false)
	c.Widgets.VScrollbar(ID("r"), track, 0, scrollTestTallH, scrollTestBoxH)
	widgetFrame(c, outsideX, widgetMidY, false)
	if got := c.Widgets.VScrollbar(ID("r"), track, ScrollStepPx, scrollTestTallH, scrollTestBoxH); got != ScrollStepPx {
		t.Errorf("reduced motion eased to %d, want %d at once", got, ScrollStepPx)
	}
	if c.Scrolls.Animating() {
		t.Error("reduced motion left an ease running")
	}
}

func TestTextAreasKeepTheirOwnOffsets(t *testing.T) {
	now := time.Unix(10, 0)
	c := kitScrollFixture(t, &now)
	const lines = 30
	const textAreaWheelFrames = 3
	text := ""
	for range lines {
		text += "line\n"
	}
	first, second := sdl.Rect{X: 10, Y: 10, W: 200, H: 60}, sdl.Rect{X: 10, Y: 100, W: 200, H: 60}
	draw := func(wheelOver *sdl.Rect) {
		if wheelOver == nil {
			widgetFrame(c, outsideX, widgetMidY, false)
		} else {
			widgetFrame(c, wheelOver.X+1, wheelOver.Y+1, false)
			c.Input.wheelY = -1
		}
		c.Fields.TextArea(ID("one"), first, text, "")
		c.Fields.TextArea(ID("two"), second, text, "")
	}
	draw(nil)
	for range textAreaWheelFrames {
		draw(&first)
		now = now.Add(SmoothScrollDuration)
	}
	draw(nil)
	now = now.Add(SmoothScrollDuration)
	draw(nil)
	one := c.Scrolls.entry(ID("one").With(textAreaBarID)).returned
	two := c.Scrolls.entry(ID("two").With(textAreaBarID)).returned
	if one == 0 {
		t.Fatal("scrolling over the first area did not move it")
	}
	if two != 0 {
		t.Errorf("the second area moved to %d though only the first was scrolled", two)
	}
	draw(&second)
	now = now.Add(SmoothScrollDuration)
	draw(nil)
	if got := c.Scrolls.entry(ID("one").With(textAreaBarID)).returned; got != one {
		t.Errorf("scrolling the second area moved the first from %d to %d", one, got)
	}
}

func kitTrack(r layout.Rect) sdl.Rect {
	return sdl.Rect{X: int32(r.X), Y: int32(r.Y), W: int32(r.W), H: int32(r.H)}
}
