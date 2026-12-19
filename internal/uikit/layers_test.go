package uikit

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

const (
	layerTestX         = int32(40)
	layerTestY         = int32(50)
	layerTestW         = int32(120)
	layerTestH         = int32(80)
	layerTestOutsideX  = int32(1000)
	layerTestOutsideY  = int32(1000)
	layerTestOvershoot = 3
	layerTestAllocRuns = 100
)

func layerTestRect() sdl.Rect {
	return sdl.Rect{X: layerTestX, Y: layerTestY, W: layerTestW, H: layerTestH}
}

func layerTestMotion(x, y int32) sdl.Event {
	return &sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: x, Y: y}
}

func layerTestDown(x, y int32) sdl.Event {
	return &sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONDOWN, Button: sdl.BUTTON_LEFT, X: x, Y: y}
}

func layerTestUp(x, y int32) sdl.Event {
	return &sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONUP, Button: sdl.BUTTON_LEFT, X: x, Y: y}
}

func layerTestFrame(c *Ctx, draw func(), events ...sdl.Event) {
	c.BeginFrame(0)
	for _, ev := range events {
		c.HandleEvent(ev)
	}
	c.BeginDraw()
	draw()
}

func layerTestClick(x, y int32) []sdl.Event {
	return []sdl.Event{layerTestDown(x, y), layerTestUp(x, y)}
}

func TestLayerBlocksWidgetBeneath(t *testing.T) {
	c := &Ctx{}
	r := layerTestRect()
	baseID, floatID := ID("layer-base"), ID("layer-float")
	baseClicked, floatClicked := false, false
	draw := func() {
		baseClicked = c.Pressable(baseID, r, PressOpts{}).Clicked
		c.PushLayer(LayerFloating, floatID, r)
		floatClicked = c.Pressable(floatID, r, PressOpts{}).Clicked
		c.PopLayer()
	}
	layerTestFrame(c, draw)
	layerTestFrame(c, draw, layerTestClick(r.X+1, r.Y+1)...)
	if baseClicked {
		t.Error("the widget beneath the floating layer received the click")
	}
	if !floatClicked {
		t.Error("the widget inside the floating layer did not receive the click")
	}
}

func TestLayerLaterFloatWinsOverlap(t *testing.T) {
	c := &Ctx{}
	r := layerTestRect()
	firstID, secondID := ID("layer-first"), ID("layer-second")
	firstClicked, secondClicked := false, false
	draw := func() {
		c.PushLayer(LayerFloating, firstID, r)
		firstClicked = c.Pressable(firstID, r, PressOpts{}).Clicked
		c.PopLayer()
		c.PushLayer(LayerFloating, secondID, r)
		secondClicked = c.Pressable(secondID, r, PressOpts{}).Clicked
		c.PopLayer()
	}
	layerTestFrame(c, draw)
	layerTestFrame(c, draw, layerTestClick(r.X+1, r.Y+1)...)
	if firstClicked {
		t.Error("the earlier-pushed float received the overlap click")
	}
	if !secondClicked {
		t.Error("the later-pushed float did not receive the overlap click")
	}
}

func TestLayerPopoverAboveFloating(t *testing.T) {
	c := &Ctx{}
	r := layerTestRect()
	floatID, popoverID := ID("layer-under-popover"), ID("layer-popover")
	floatClicked, popoverClicked := false, false
	draw := func() {
		c.PushLayer(LayerFloating, floatID, r)
		floatClicked = c.Pressable(floatID, r, PressOpts{}).Clicked
		c.PopLayer()
		c.PushLayer(LayerPopover, popoverID, r)
		popoverClicked = c.Pressable(popoverID, r, PressOpts{}).Clicked
		c.PopLayer()
	}
	layerTestFrame(c, draw)
	layerTestFrame(c, draw, layerTestClick(r.X+1, r.Y+1)...)
	if floatClicked {
		t.Error("the floating layer received a click covered by a popover")
	}
	if !popoverClicked {
		t.Error("the popover did not receive the click above the floating layer")
	}
}

func TestLayerOpenedThisFrameResponds(t *testing.T) {
	c := &Ctx{}
	r := layerTestRect()
	id := ID("layer-new")
	clicked := false
	draw := func() {
		c.PushLayer(LayerFloating, id, r)
		clicked = c.Pressable(id, r, PressOpts{}).Clicked
		c.PopLayer()
	}
	layerTestFrame(c, draw, layerTestClick(r.X+1, r.Y+1)...)
	if !clicked {
		t.Error("a layer opened this frame did not respond inside its rect")
	}
}

func TestLayerListRebuiltEachPass(t *testing.T) {
	c := &Ctx{}
	r := layerTestRect()
	floatID, baseID := ID("layer-removed"), ID("layer-revealed")
	layerTestFrame(c, func() {
		c.PushLayer(LayerFloating, floatID, r)
		c.PopLayer()
	})
	layerTestFrame(c, func() {})
	clicked := false
	layerTestFrame(c, func() {
		clicked = c.Pressable(baseID, r, PressOpts{}).Clicked
	}, layerTestClick(r.X+1, r.Y+1)...)
	if !clicked {
		t.Error("a layer absent from last pass still blocked the base widget")
	}
}

func TestLayerPastCapKeepsInputWorking(t *testing.T) {
	c := &Ctx{}
	r := layerTestRect()
	outside := sdl.Rect{X: layerTestOutsideX, Y: layerTestOutsideY, W: layerTestW, H: layerTestH}
	id := ID("layer-cap")
	clicked := false
	draw := func() {
		for i := 0; i < layerCap+layerTestOvershoot; i++ {
			c.PushLayer(LayerFloating, id.At(i), outside)
		}
		for i := 0; i < layerCap+layerTestOvershoot; i++ {
			c.PopLayer()
		}
		clicked = c.Pressable(id, r, PressOpts{}).Clicked
	}
	layerTestFrame(c, draw)
	layerTestFrame(c, draw, layerTestClick(r.X+1, r.Y+1)...)
	if !clicked {
		t.Error("balanced pushes past the cap broke the base layer's input")
	}
}

func TestLayerZeroAllocsPerFrame(t *testing.T) {
	c := &Ctx{}
	r := layerTestRect()
	id := ID("layer-alloc")
	motion := layerTestMotion(r.X+1, r.Y+1)
	frame := func() {
		c.BeginFrame(0)
		c.HandleEvent(motion)
		c.BeginDraw()
		c.PushLayer(LayerFloating, id, r)
		_ = c.Hovering(r)
		c.PopLayer()
	}
	frame()
	if n := testing.AllocsPerRun(layerTestAllocRuns, frame); n != 0 {
		t.Fatalf("layer frame allocated %.1f times, want 0", n)
	}
}

func TestDropdownOutsidePressClosesWithoutClickThrough(t *testing.T) {
	c := drawnCtx(t)
	const (
		controlX = int32(20)
		controlY = int32(20)
		controlW = int32(100)
		controlH = int32(24)
		outsideX = int32(200)
		outsideY = int32(200)
		outsideW = int32(80)
		outsideH = int32(24)
	)
	control := sdl.Rect{X: controlX, Y: controlY, W: controlW, H: controlH}
	outside := sdl.Rect{X: outsideX, Y: outsideY, W: outsideW, H: outsideH}
	options := []string{"one", "two"}
	id := ID("outside-close-dropdown")
	wheelTestOpenDropdown(c, id, control, options)
	cur := 0
	clicked := false
	draw := func() {
		clicked = c.Button(ID("outside-close-button"), outside, "outside")
		next, changed := c.Dropdown(id, control, options, cur)
		if changed {
			cur = next
		}
		c.FinishFrame()
	}
	layerTestFrame(c, draw)
	layerTestFrame(c, draw, layerTestClick(outside.X+1, outside.Y+1)...)
	if c.OpenDropdown() != NoWidget {
		t.Error("the outside press did not close the dropdown")
	}
	if clicked {
		t.Error("the outside press clicked the button beneath the open dropdown")
	}
	layerTestFrame(c, draw)
	layerTestFrame(c, draw, layerTestClick(outside.X+1, outside.Y+1)...)
	if !clicked {
		t.Error("the button stayed blocked after the dropdown closed")
	}
}

// TestSiblingLayersPastCapDoNotAllocate: more windows than the cap in one pass must not grow the list.
func TestSiblingLayersPastCapDoNotAllocate(t *testing.T) {
	c := &Ctx{}
	r := layerTestRect()
	id := ID("layer-siblings")
	frame := func() {
		c.BeginFrame(0)
		c.BeginDraw()
		for i := 0; i < layerCap+layerTestOvershoot; i++ {
			c.PushLayer(LayerFloating, id.At(i), r)
			c.PopLayer()
		}
	}
	frame()
	if n := testing.AllocsPerRun(layerTestAllocRuns, frame); n != 0 {
		t.Fatalf("sibling layers past the cap allocated %v times per frame", n)
	}
}
