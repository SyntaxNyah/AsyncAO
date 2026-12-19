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
	c.Frame.Begin(0)
	for _, ev := range events {
		c.Input.HandleEvent(ev)
	}
	c.Frame.BeginDraw()
	draw()
}

func layerTestClick(x, y int32) []sdl.Event {
	return []sdl.Event{layerTestDown(x, y), layerTestUp(x, y)}
}

func layerTestEscape() sdl.Event {
	return &sdl.KeyboardEvent{Type: sdl.KEYDOWN, Keysym: sdl.Keysym{Sym: sdl.K_ESCAPE}}
}

func TestLayerBlocksWidgetBeneath(t *testing.T) {
	c := NewBareCtx(nil, nil)
	r := layerTestRect()
	baseID, floatID := ID("layer-base"), ID("layer-float")
	baseClicked, floatClicked := false, false
	draw := func() {
		baseClicked = c.Input.Pressable(baseID, r, PressOpts{}).Clicked
		c.Layers.Push(LayerFloating, floatID, r)
		floatClicked = c.Input.Pressable(floatID, r, PressOpts{}).Clicked
		c.Layers.Pop()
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
	c := NewBareCtx(nil, nil)
	r := layerTestRect()
	firstID, secondID := ID("layer-first"), ID("layer-second")
	firstClicked, secondClicked := false, false
	draw := func() {
		c.Layers.Push(LayerFloating, firstID, r)
		firstClicked = c.Input.Pressable(firstID, r, PressOpts{}).Clicked
		c.Layers.Pop()
		c.Layers.Push(LayerFloating, secondID, r)
		secondClicked = c.Input.Pressable(secondID, r, PressOpts{}).Clicked
		c.Layers.Pop()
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
	c := NewBareCtx(nil, nil)
	r := layerTestRect()
	floatID, popoverID := ID("layer-under-popover"), ID("layer-popover")
	floatClicked, popoverClicked := false, false
	draw := func() {
		c.Layers.Push(LayerFloating, floatID, r)
		floatClicked = c.Input.Pressable(floatID, r, PressOpts{}).Clicked
		c.Layers.Pop()
		c.Layers.Push(LayerPopover, popoverID, r)
		popoverClicked = c.Input.Pressable(popoverID, r, PressOpts{}).Clicked
		c.Layers.Pop()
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
	c := NewBareCtx(nil, nil)
	r := layerTestRect()
	id := ID("layer-new")
	clicked := false
	draw := func() {
		c.Layers.Push(LayerFloating, id, r)
		clicked = c.Input.Pressable(id, r, PressOpts{}).Clicked
		c.Layers.Pop()
	}
	layerTestFrame(c, draw, layerTestClick(r.X+1, r.Y+1)...)
	if !clicked {
		t.Error("a layer opened this frame did not respond inside its rect")
	}
}

func TestLayerListRebuiltEachPass(t *testing.T) {
	c := NewBareCtx(nil, nil)
	r := layerTestRect()
	floatID, baseID := ID("layer-removed"), ID("layer-revealed")
	layerTestFrame(c, func() {
		c.Layers.Push(LayerFloating, floatID, r)
		c.Layers.Pop()
	})
	layerTestFrame(c, func() {})
	clicked := false
	layerTestFrame(c, func() {
		clicked = c.Input.Pressable(baseID, r, PressOpts{}).Clicked
	}, layerTestClick(r.X+1, r.Y+1)...)
	if !clicked {
		t.Error("a layer absent from last pass still blocked the base widget")
	}
}

func TestLayerPastCapKeepsInputWorking(t *testing.T) {
	c := NewBareCtx(nil, nil)
	r := layerTestRect()
	outside := sdl.Rect{X: layerTestOutsideX, Y: layerTestOutsideY, W: layerTestW, H: layerTestH}
	id := ID("layer-cap")
	clicked := false
	draw := func() {
		for i := 0; i < layerCap+layerTestOvershoot; i++ {
			c.Layers.Push(LayerFloating, id.At(i), outside)
		}
		for i := 0; i < layerCap+layerTestOvershoot; i++ {
			c.Layers.Pop()
		}
		clicked = c.Input.Pressable(id, r, PressOpts{}).Clicked
	}
	layerTestFrame(c, draw)
	layerTestFrame(c, draw, layerTestClick(r.X+1, r.Y+1)...)
	if !clicked {
		t.Error("balanced pushes past the cap broke the base layer's input")
	}
}

func TestLayerZeroAllocsPerFrame(t *testing.T) {
	c := NewBareCtx(nil, nil)
	r := layerTestRect()
	id := ID("layer-alloc")
	motion := layerTestMotion(r.X+1, r.Y+1)
	frame := func() {
		c.Frame.Begin(0)
		c.Input.HandleEvent(motion)
		c.Frame.BeginDraw()
		c.Layers.Push(LayerFloating, id, r)
		_ = c.Input.Hovering(r)
		_, _ = c.Input.Mouse()
		_ = c.Layers.ModalOpen()
		_ = c.Layers.ModalOrPopoverUnderPointer()
		c.Layers.Pop()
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
		clicked = c.Widgets.Button(ID("outside-close-button"), outside, "outside")
		next, changed := c.Dropdowns.Show(id, control, options, cur)
		if changed {
			cur = next
		}
		c.Frame.Finish()
	}
	layerTestFrame(c, draw)
	layerTestFrame(c, draw, layerTestClick(outside.X+1, outside.Y+1)...)
	if c.Dropdowns.Open() != NoWidget {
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
	c := NewBareCtx(nil, nil)
	r := layerTestRect()
	id := ID("layer-siblings")
	frame := func() {
		c.Frame.Begin(0)
		c.Frame.BeginDraw()
		for i := 0; i < layerCap+layerTestOvershoot; i++ {
			c.Layers.Push(LayerFloating, id.At(i), r)
			c.Layers.Pop()
		}
	}
	frame()
	if n := testing.AllocsPerRun(layerTestAllocRuns, frame); n != 0 {
		t.Fatalf("sibling layers past the cap allocated %v times per frame", n)
	}
}

func TestPointerBlockedBelowModal(t *testing.T) {
	const (
		modalTestW     = int32(1000)
		modalTestH     = int32(800)
		modalTestWheel = int32(2)
	)
	c := NewBareCtx(nil, nil)
	r := layerTestRect()
	full := sdl.Rect{W: modalTestW, H: modalTestH}
	baseID, modalID := ID("modal-base"), ID("modal-owner")
	var baseClicked, modalClicked, baseRaw, modalRaw, baseOffscreen, modalPosition bool
	var baseWheel, modalWheel int32
	var baseRight, modalRight bool
	draw := func() {
		c.Layers.Push(LayerModal, modalID, full)
		c.Layers.Pop()
		baseClicked = c.Input.Pressable(baseID, r, PressOpts{}).Clicked
		x, y := c.Input.Mouse()
		baseRaw = PointIn(x, y, r)
		baseOffscreen = x == -1 && y == -1
		baseRight = c.Input.RightClicked()
		baseWheel = c.Input.WheelIn(r)
		c.Layers.Push(LayerModal, modalID, full)
		modalClicked = c.Input.Pressable(modalID, r, PressOpts{}).Clicked
		x, y = c.Input.Mouse()
		modalRaw = PointIn(x, y, r)
		modalPosition = x == r.X+1 && y == r.Y+1
		modalRight = c.Input.RightClicked()
		modalWheel = c.Input.WheelIn(r)
		c.Layers.Pop()
	}
	events := append(layerTestClick(r.X+1, r.Y+1),
		&sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONUP, Button: sdl.BUTTON_RIGHT, X: r.X + 1, Y: r.Y + 1},
		&sdl.MouseWheelEvent{Type: sdl.MOUSEWHEEL, Y: modalTestWheel})
	layerTestFrame(c, draw, events...)
	if baseClicked || baseRaw || !baseOffscreen || baseRight || baseWheel != 0 {
		t.Fatal("the base layer saw pointer input beneath a modal on its first frame")
	}
	if !modalClicked || !modalRaw || !modalPosition || !modalRight || modalWheel != modalTestWheel {
		t.Fatal("the top modal did not see its own pointer input")
	}
}

func TestMouseRealBetweenPasses(t *testing.T) {
	c := NewBareCtx(nil, nil)
	r := layerTestRect()
	id := ID("modal-between-passes")
	layerTestFrame(c, func() {
		c.Layers.Push(LayerModal, id, r)
		c.Layers.Pop()
	}, layerTestMotion(r.X+1, r.Y+1))
	c.Frame.BeginDraw()
	if x, y := c.Input.Mouse(); x != -1 || y != -1 {
		t.Fatal("fixture: the open pass did not hide the pointer beneath its modal")
	}
	c.Frame.Finish()
	if x, y := c.Input.Mouse(); x != r.X+1 || y != r.Y+1 {
		t.Fatalf("between passes Mouse = (%d,%d), want the real (%d,%d)", x, y, r.X+1, r.Y+1)
	}
}

func TestSecondModalWins(t *testing.T) {
	const (
		secondModalW = int32(1000)
		secondModalH = int32(800)
	)
	c := NewBareCtx(nil, nil)
	r := layerTestRect()
	full := sdl.Rect{W: secondModalW, H: secondModalH}
	firstID, secondID := ID("modal-first"), ID("modal-second")
	firstClicked, secondClicked, firstRaw, secondRaw := false, false, false, false
	draw := func() {
		c.Layers.Push(LayerModal, firstID, full)
		firstClicked = c.Input.Pressable(firstID, r, PressOpts{}).Clicked
		x, y := c.Input.Mouse()
		firstRaw = PointIn(x, y, r)
		c.Layers.Pop()
		c.Layers.Push(LayerModal, secondID, full)
		secondClicked = c.Input.Pressable(secondID, r, PressOpts{}).Clicked
		x, y = c.Input.Mouse()
		secondRaw = PointIn(x, y, r)
		c.Layers.Pop()
	}
	layerTestFrame(c, draw)
	layerTestFrame(c, draw, layerTestClick(r.X+1, r.Y+1)...)
	if firstClicked || firstRaw {
		t.Fatal("the earlier modal saw input beneath the later modal")
	}
	if !secondClicked || !secondRaw {
		t.Fatal("the later modal did not win its overlap")
	}
}

func TestLayerOrderPopoverModalFloatingBase(t *testing.T) {
	c := NewBareCtx(nil, nil)
	r := layerTestRect()
	baseID := ID("order-base")
	floatID := ID("order-float")
	modalID := ID("order-modal")
	popoverID := ID("order-popover")
	var clicked [LayerPopover + 1]bool
	draw := func() {
		clicked[layerBase] = c.Input.Pressable(baseID, r, PressOpts{}).Clicked
		for _, e := range []struct {
			kind Layer
			id   WidgetID
		}{{LayerFloating, floatID}, {LayerModal, modalID}, {LayerPopover, popoverID}} {
			c.Layers.Push(e.kind, e.id, r)
			clicked[e.kind] = c.Input.Pressable(e.id, r, PressOpts{}).Clicked
			c.Layers.Pop()
		}
	}
	layerTestFrame(c, draw)
	layerTestFrame(c, draw, layerTestClick(r.X+1, r.Y+1)...)
	if clicked[layerBase] || clicked[LayerFloating] || clicked[LayerModal] || !clicked[LayerPopover] {
		t.Fatalf("layer order is popover > modal > floating > base: %v", clicked)
	}
}

func TestEscapeClosesTopLayerOnly(t *testing.T) {
	c := NewBareCtx(nil, nil)
	r := layerTestRect()
	firstID, secondID, plainID := ID("esc-first"), ID("esc-second"), ID("esc-plain")
	firstOpen, secondOpen, plainOpen := true, true, true
	draw := func() {
		if firstOpen {
			c.Layers.Push(LayerFloating, firstID, r)
			if c.Layers.EscFor(firstID) {
				firstOpen = false
			}
			c.Layers.Pop()
		}
		if secondOpen {
			c.Layers.Push(LayerFloating, secondID, r)
			if c.Layers.EscFor(secondID) {
				secondOpen = false
			}
			c.Layers.Pop()
		}
		if plainOpen {
			c.Layers.Push(LayerPopover, plainID, r)
			c.Layers.Pop()
		}
	}
	layerTestFrame(c, draw)
	if c.Layers.EscGoesToLayer() {
		t.Fatal("Escape goes to a layer before any Escape was pressed")
	}
	layerTestFrame(c, draw, layerTestEscape())
	if !firstOpen || secondOpen || !plainOpen {
		t.Fatalf("first Escape closed first=%v second=%v plain=%v, want only second", firstOpen, secondOpen, plainOpen)
	}
	layerTestFrame(c, draw, layerTestEscape())
	if firstOpen || secondOpen || !plainOpen {
		t.Fatalf("second Escape closed first=%v second=%v plain=%v, want only first", firstOpen, secondOpen, plainOpen)
	}
	plainOpen = false
	layerTestFrame(c, draw)
	layerTestFrame(c, draw, layerTestEscape())
	if c.Layers.EscGoesToLayer() {
		t.Fatal("Escape goes to a layer when none called EscFor in the last pass")
	}
}

func TestDropdownInsideModalIsClickable(t *testing.T) {
	const (
		dropdownControlX    = int32(20)
		dropdownControlY    = int32(20)
		dropdownControlW    = int32(100)
		dropdownControlH    = int32(24)
		dropdownPickedIndex = 1
	)
	c := drawnCtx(t)
	control := sdl.Rect{X: dropdownControlX, Y: dropdownControlY, W: dropdownControlW, H: dropdownControlH}
	full := sdl.Rect{W: harnessW, H: harnessH}
	modalID, dropdownID := ID("dropdown-modal"), ID("dropdown-inside-modal")
	options := []string{"one", "two"}
	cur := 0
	draw := func() {
		c.Layers.Push(LayerModal, modalID, full)
		next, changed := c.Dropdowns.Show(dropdownID, control, options, cur)
		if changed {
			cur = next
		}
		c.Layers.Pop()
		c.Frame.Finish()
	}
	layerTestFrame(c, draw)
	layerTestFrame(c, draw, layerTestClick(control.X+1, control.Y+1)...)
	if c.Dropdowns.Open() != dropdownID {
		t.Fatal("the dropdown inside the modal did not open")
	}
	listY := control.Y + control.H
	layerTestFrame(c, draw, layerTestClick(control.X+1, listY+control.H+control.H/2)...)
	if cur != dropdownPickedIndex || c.Dropdowns.Open() != NoWidget {
		t.Fatalf("the dropdown row inside the modal did not pick: cur=%d open=%v", cur, c.Dropdowns.Open() != NoWidget)
	}
}
