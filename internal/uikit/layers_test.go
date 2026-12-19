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
	c.Layers.HandleInput()
	c.Frame.BeginDraw()
	draw()
}

func layerTestClick(x, y int32) []sdl.Event {
	return []sdl.Event{layerTestDown(x, y), layerTestUp(x, y)}
}

func layerTestEscape() sdl.Event {
	return &sdl.KeyboardEvent{Type: sdl.KEYDOWN, Keysym: sdl.Keysym{Sym: sdl.K_ESCAPE}}
}

func openLayerTestFrame(c *Ctx, id WidgetID, kind Layer, r sdl.Rect, opts CloseOpts, draw func()) {
	c.Layers.Open(id, kind, opts)
	if c.Layers.Begin(id, r) {
		draw()
		c.Layers.End()
	}
}

func TestLayerBlocksWidgetBeneath(t *testing.T) {
	c := NewBareCtx(nil, nil)
	r := layerTestRect()
	baseID, floatID := ID("layer-base"), ID("layer-float")
	c.Layers.Open(floatID, LayerFloating, CloseOpts{})
	baseClicked, floatClicked := false, false
	draw := func() {
		baseClicked = c.Input.Pressable(baseID, r, PressOpts{}).Clicked
		if c.Layers.Begin(floatID, r) {
			floatClicked = c.Input.Pressable(floatID, r, PressOpts{}).Clicked
			c.Layers.End()
		}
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
	c.Layers.Open(firstID, LayerFloating, CloseOpts{})
	c.Layers.Open(secondID, LayerFloating, CloseOpts{})
	firstClicked, secondClicked := false, false
	draw := func() {
		openLayerTestFrame(c, firstID, LayerFloating, r, CloseOpts{}, func() {
			firstClicked = c.Input.Pressable(firstID, r, PressOpts{}).Clicked
		})
		openLayerTestFrame(c, secondID, LayerFloating, r, CloseOpts{}, func() {
			secondClicked = c.Input.Pressable(secondID, r, PressOpts{}).Clicked
		})
	}
	layerTestFrame(c, draw)
	layerTestFrame(c, draw, layerTestClick(r.X+1, r.Y+1)...)
	if firstClicked {
		t.Error("the earlier-opened float received the overlap click")
	}
	if !secondClicked {
		t.Error("the later-opened float did not receive the overlap click")
	}
	c.Layers.Raise(firstID)
	layerTestFrame(c, draw, layerTestClick(r.X+1, r.Y+1)...)
	if !firstClicked || secondClicked {
		t.Error("Raise did not move the first float above the second")
	}
}

func TestLayerPopoverAboveFloating(t *testing.T) {
	c := NewBareCtx(nil, nil)
	r := layerTestRect()
	floatID, popoverID := ID("layer-under-popover"), ID("layer-popover")
	c.Layers.Open(floatID, LayerFloating, CloseOpts{})
	c.Layers.Open(popoverID, LayerPopover, CloseOpts{})
	floatClicked, popoverClicked := false, false
	draw := func() {
		openLayerTestFrame(c, floatID, LayerFloating, r, CloseOpts{}, func() {
			floatClicked = c.Input.Pressable(floatID, r, PressOpts{}).Clicked
		})
		openLayerTestFrame(c, popoverID, LayerPopover, r, CloseOpts{}, func() {
			popoverClicked = c.Input.Pressable(popoverID, r, PressOpts{}).Clicked
		})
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
		c.Layers.Open(id, LayerFloating, CloseOpts{})
		if c.Layers.Begin(id, r) {
			clicked = c.Input.Pressable(id, r, PressOpts{}).Clicked
			c.Layers.End()
		}
	}
	layerTestFrame(c, draw, layerTestClick(r.X+1, r.Y+1)...)
	if !clicked {
		t.Error("a layer opened this frame did not respond inside its rect")
	}
}

// Old test -> new test: TestLayerListRebuiltEachPass expected an undrawn layer to disappear; retained layers now stay open until Close.
func TestLayerStaysOpenUntilClosed(t *testing.T) {
	c := NewBareCtx(nil, nil)
	r := layerTestRect()
	floatID, baseID := ID("layer-removed"), ID("layer-revealed")
	c.Layers.Open(floatID, LayerFloating, CloseOpts{})
	layerTestFrame(c, func() {
		if c.Layers.Begin(floatID, r) {
			c.Layers.End()
		}
	})
	clicked := false
	layerTestFrame(c, func() {
		clicked = c.Input.Pressable(baseID, r, PressOpts{}).Clicked
	}, layerTestClick(r.X+1, r.Y+1)...)
	if clicked {
		t.Error("an open layer absent from this pass stopped blocking the base widget")
	}
	c.Layers.Close(floatID)
	layerTestFrame(c, func() {
		clicked = c.Input.Pressable(baseID, r, PressOpts{}).Clicked
	}, layerTestClick(r.X+1, r.Y+1)...)
	if !clicked {
		t.Error("a closed layer still blocked the base widget")
	}
}

func TestLayerPastCapKeepsInputWorking(t *testing.T) {
	c := NewBareCtx(nil, nil)
	r := layerTestRect()
	id := ID("layer-cap")
	for i := 0; i < layerCap+layerTestOvershoot; i++ {
		c.Layers.Open(id.At(i), LayerFloating, CloseOpts{})
	}
	clicked := false
	layerTestFrame(c, func() {
		clicked = c.Input.Pressable(id, r, PressOpts{}).Clicked
	}, layerTestClick(r.X+1, r.Y+1)...)
	if !clicked {
		t.Error("layers past the cap broke the base layer's input")
	}
}

func TestLayerZeroAllocsPerFrame(t *testing.T) {
	c := NewBareCtx(nil, nil)
	r := layerTestRect()
	id := ID("layer-alloc")
	c.Layers.Open(id, LayerFloating, CloseOpts{})
	motion := layerTestMotion(r.X+1, r.Y+1)
	frame := func() {
		c.Frame.Begin(0)
		c.Input.HandleEvent(motion)
		c.Frame.BeginDraw()
		if c.Layers.Begin(id, r) {
			_ = c.Input.Hovering(r)
			_, _ = c.Input.Mouse()
			_ = c.Layers.ModalOpen()
			_ = c.Layers.ModalOrPopoverUnderPointer()
			c.Layers.End()
		}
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

func TestSiblingLayersPastCapDoNotAllocate(t *testing.T) {
	c := NewBareCtx(nil, nil)
	r := layerTestRect()
	id := ID("layer-siblings")
	frame := func() {
		c.Frame.Begin(0)
		c.Frame.BeginDraw()
		for i := 0; i < layerCap+layerTestOvershoot; i++ {
			layerID := id.At(i)
			c.Layers.Open(layerID, LayerFloating, CloseOpts{})
			if c.Layers.Begin(layerID, r) {
				c.Layers.End()
			}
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
	c.Layers.Open(modalID, LayerModal, CloseOpts{})
	var baseClicked, modalClicked, baseRaw, modalRaw, baseOffscreen, modalPosition bool
	var baseWheel, modalWheel int32
	var baseRight, modalRight bool
	draw := func() {
		if c.Layers.Begin(modalID, full) {
			c.Layers.End()
		}
		baseClicked = c.Input.Pressable(baseID, r, PressOpts{}).Clicked
		x, y := c.Input.Mouse()
		baseRaw = PointIn(x, y, r)
		baseOffscreen = x == -1 && y == -1
		baseRight = c.Input.RightClicked()
		baseWheel = c.Input.WheelIn(r)
		if c.Layers.Begin(modalID, full) {
			modalClicked = c.Input.Pressable(modalID, r, PressOpts{}).Clicked
			x, y = c.Input.Mouse()
			modalRaw = PointIn(x, y, r)
			modalPosition = x == r.X+1 && y == r.Y+1
			modalRight = c.Input.RightClicked()
			modalWheel = c.Input.WheelIn(r)
			c.Layers.End()
		}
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

func TestModalOpenedBetweenFramesBlocksFirstFrame(t *testing.T) {
	const windowW, windowH = int32(1000), int32(800)
	c := NewBareCtx(nil, nil)
	full := sdl.Rect{W: windowW, H: windowH}
	firstID, secondID := ID("modal-first-frame"), ID("modal-between-frames")
	baseID := ID("modal-between-base")
	c.Layers.Open(firstID, LayerModal, CloseOpts{})
	layerTestFrame(c, func() {
		if c.Layers.Begin(firstID, full) {
			c.Layers.End()
		}
	})
	c.Layers.Close(firstID)
	c.Layers.Open(secondID, LayerModal, CloseOpts{})
	clicked := false
	layerTestFrame(c, func() {
		clicked = c.Input.Pressable(baseID, layerTestRect(), PressOpts{}).Clicked
	}, layerTestClick(layerTestX+1, layerTestY+1)...)
	if clicked {
		t.Fatal("a modal opened between frames did not block the base on its first frame")
	}
}

func TestMouseRealBetweenPasses(t *testing.T) {
	c := NewBareCtx(nil, nil)
	r := layerTestRect()
	id := ID("modal-between-passes")
	c.Layers.Open(id, LayerModal, CloseOpts{})
	layerTestFrame(c, func() {
		if c.Layers.Begin(id, r) {
			c.Layers.End()
		}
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
	const secondModalW, secondModalH = int32(1000), int32(800)
	c := NewBareCtx(nil, nil)
	r := layerTestRect()
	full := sdl.Rect{W: secondModalW, H: secondModalH}
	firstID, secondID := ID("modal-first"), ID("modal-second")
	c.Layers.Open(firstID, LayerModal, CloseOpts{})
	c.Layers.Open(secondID, LayerModal, CloseOpts{})
	firstClicked, secondClicked, firstRaw, secondRaw := false, false, false, false
	draw := func() {
		openLayerTestFrame(c, firstID, LayerModal, full, CloseOpts{}, func() {
			firstClicked = c.Input.Pressable(firstID, r, PressOpts{}).Clicked
			x, y := c.Input.Mouse()
			firstRaw = PointIn(x, y, r)
		})
		openLayerTestFrame(c, secondID, LayerModal, full, CloseOpts{}, func() {
			secondClicked = c.Input.Pressable(secondID, r, PressOpts{}).Clicked
			x, y := c.Input.Mouse()
			secondRaw = PointIn(x, y, r)
		})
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
	c.Layers.Open(floatID, LayerFloating, CloseOpts{})
	c.Layers.Open(modalID, LayerModal, CloseOpts{})
	c.Layers.Open(popoverID, LayerPopover, CloseOpts{})
	var clicked [LayerPopover + 1]bool
	draw := func() {
		clicked[layerBase] = c.Input.Pressable(baseID, r, PressOpts{}).Clicked
		for _, e := range []struct {
			kind Layer
			id   WidgetID
		}{{LayerFloating, floatID}, {LayerModal, modalID}, {LayerPopover, popoverID}} {
			openLayerTestFrame(c, e.id, e.kind, r, CloseOpts{}, func() {
				clicked[e.kind] = c.Input.Pressable(e.id, r, PressOpts{}).Clicked
			})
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
	opts := CloseOpts{Escape: true}
	c.Layers.Open(firstID, LayerFloating, opts)
	c.Layers.Open(secondID, LayerFloating, opts)
	c.Layers.Open(plainID, LayerPopover, CloseOpts{})
	draw := func() {
		for _, id := range []WidgetID{firstID, secondID, plainID} {
			if c.Layers.Begin(id, r) {
				c.Layers.End()
			}
		}
	}
	layerTestFrame(c, draw)
	layerTestFrame(c, draw, layerTestEscape())
	if !c.Layers.IsOpen(firstID) || c.Layers.IsOpen(secondID) || !c.Layers.IsOpen(plainID) {
		t.Fatal("first Escape did not close only the second layer")
	}
	if reason, ok := c.Layers.TakeClosed(secondID); !ok || reason != CloseEscape {
		t.Fatalf("TakeClosed = (%v,%v), want escape once", reason, ok)
	}
	if _, ok := c.Layers.TakeClosed(secondID); ok {
		t.Fatal("TakeClosed reported the same close twice")
	}
	layerTestFrame(c, draw, layerTestEscape())
	if c.Layers.IsOpen(firstID) || !c.Layers.IsOpen(plainID) {
		t.Fatal("second Escape did not close only the first layer")
	}
	c.Layers.Close(plainID)
	layerTestFrame(c, draw, layerTestEscape())
	if !c.Input.Esc() {
		t.Fatal("Escape was taken when no open layer had the Escape option")
	}
}

func TestLayerClosesOnEscapeByOption(t *testing.T) {
	c := NewBareCtx(nil, nil)
	id := ID("escape-option")
	c.Layers.Open(id, LayerFloating, CloseOpts{Escape: true})
	layerTestFrame(c, func() {}, layerTestEscape())
	if c.Layers.IsOpen(id) {
		t.Fatal("Escape left a layer with the Escape option open")
	}
	if c.Input.Esc() {
		t.Fatal("the layer did not take Escape")
	}
}

func TestOutsidePressClosesWithoutClickThrough(t *testing.T) {
	c := NewBareCtx(nil, nil)
	r := layerTestRect()
	id, baseID := ID("outside-layer"), ID("outside-base")
	c.Layers.Open(id, LayerPopover, CloseOpts{OutsidePress: true})
	layerTestFrame(c, func() {
		if c.Layers.Begin(id, r) {
			c.Layers.End()
		}
	})
	clicked := false
	base := sdl.Rect{X: layerTestOutsideX, Y: layerTestOutsideY, W: layerTestW, H: layerTestH}
	layerTestFrame(c, func() {
		clicked = c.Input.Pressable(baseID, base, PressOpts{}).Clicked
	}, layerTestClick(base.X+1, base.Y+1)...)
	if c.Layers.IsOpen(id) {
		t.Fatal("the outside press did not close the layer")
	}
	if clicked {
		t.Fatal("the outside press clicked through to the base")
	}
	if reason, ok := c.Layers.TakeClosed(id); !ok || reason != CloseOutsidePress {
		t.Fatalf("TakeClosed = (%v,%v), want outside press", reason, ok)
	}
}

func TestClosedFloatingRectBlocksOnReopen(t *testing.T) {
	c := NewBareCtx(nil, nil)
	r := layerTestRect()
	id, baseID := ID("reopen-float"), ID("reopen-base")
	c.Layers.Open(id, LayerFloating, CloseOpts{})
	layerTestFrame(c, func() {
		if c.Layers.Begin(id, r) {
			c.Layers.End()
		}
	})
	c.Layers.Close(id)
	c.Layers.Open(id, LayerFloating, CloseOpts{})
	clicked := false
	layerTestFrame(c, func() {
		clicked = c.Input.Pressable(baseID, r, PressOpts{}).Clicked
	}, layerTestClick(r.X+1, r.Y+1)...)
	if clicked {
		t.Fatal("a reopened floating window did not block at its saved rect")
	}
}

func TestBeginClosedLayerScopesNothing(t *testing.T) {
	c := NewBareCtx(nil, nil)
	id := ID("closed-begin")
	if c.Layers.Begin(id, layerTestRect()) {
		t.Fatal("Begin opened a closed layer")
	}
	if c.Layers.currentLayerID() != NoWidget {
		t.Fatal("Begin on a closed layer changed the current scope")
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
	c.Layers.Open(modalID, LayerModal, CloseOpts{})
	options := []string{"one", "two"}
	cur := 0
	draw := func() {
		if c.Layers.Begin(modalID, full) {
			next, changed := c.Dropdowns.Show(dropdownID, control, options, cur)
			if changed {
				cur = next
			}
			c.Layers.End()
		}
		c.Frame.Finish()
	}
	layerTestFrame(c, draw)
	layerTestFrame(c, draw, layerTestClick(control.X+1, control.Y+1)...)
	if c.Dropdowns.Open() != dropdownID {
		t.Fatal("the dropdown inside the modal did not open")
	}
	layerTestFrame(c, draw) // publish the list rect before pressing a row
	listY := control.Y + control.H
	layerTestFrame(c, draw, layerTestClick(control.X+1, listY+control.H+control.H/2)...)
	if cur != dropdownPickedIndex || c.Dropdowns.Open() != NoWidget {
		t.Fatalf("the dropdown row inside the modal did not pick: cur=%d open=%v", cur, c.Dropdowns.Open() != NoWidget)
	}
}

func TestLayerScopeStaysOpenButNotLive(t *testing.T) {
	c := NewBareCtx(nil, nil)
	first, second := NewScope(), NewScope()
	if first == second {
		t.Fatal("NewScope returned the same scope twice")
	}
	id, r := ID("shared-layer"), layerTestRect()
	c.Layers.OpenIn(first, id, LayerFloating, CloseOpts{})
	c.Layers.OpenIn(second, id, LayerFloating, CloseOpts{})
	c.Layers.SetLive([LayerLiveScopeCap]Scope{first, GlobalScope})
	if !c.Layers.BeginIn(first, id, r) {
		t.Fatal("the live scope did not begin")
	}
	c.Layers.End()
	if c.Layers.BeginIn(second, id, r) {
		t.Fatal("a background scope began while it was not live")
	}
	if !c.Layers.IsOpenIn(second, id) {
		t.Fatal("a background scope did not stay open")
	}
	c.Layers.CloseIn(first, id)
	if !c.Layers.IsOpenIn(second, id) {
		t.Fatal("closing one scope closed the same id in another scope")
	}
	clicked := false
	layerTestFrame(c, func() {
		clicked = c.Input.Pressable(ID("scope-base"), r, PressOpts{}).Clicked
	}, layerTestClick(r.X+1, r.Y+1)...)
	if !clicked {
		t.Fatal("a background scope blocked the base layer")
	}
	c.Layers.SetLive([LayerLiveScopeCap]Scope{second, GlobalScope})
	if !c.Layers.BeginIn(second, id, r) {
		t.Fatal("the scope did not begin when it became live")
	}
	c.Layers.End()
	clicked = false
	layerTestFrame(c, func() {
		clicked = c.Input.Pressable(ID("scope-base"), r, PressOpts{}).Clicked
	}, layerTestClick(r.X+1, r.Y+1)...)
	if clicked {
		t.Fatal("the newly live scope did not block the base layer")
	}
	c.Layers.CloseScope(second)
	if c.Layers.IsOpenIn(second, id) {
		t.Fatal("CloseScope left the scope's layer open")
	}
}
