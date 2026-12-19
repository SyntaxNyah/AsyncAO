package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// TestOpenDropdownLayerStaysAboveFloatingPanel pins row input above a float without a screen-wide modal hold.
func TestOpenDropdownLayerStaysAboveFloatingPanel(t *testing.T) {
	a := floatLayerProbeApp(t)
	a.openFloatPanel(floatExtras)
	const w, h = int32(320), int32(240)
	r := a.extrasBoxRect(w, h)
	const volumeRowCount = int32(4)
	volY := r.Y + extrasTitleH + 4 + volumeRowCount*extrasVolRowH
	g := extrasGridLayout(r, volY, int32(len(a.extrasWidgets())))
	cell := g.cellRect(0, a.extrasScroll)
	const rowH = int32(30)
	control := sdl.Rect{X: cell.X, Y: cell.Y - rowH, W: cell.W, H: rowH}
	options := []string{"white", "green", "red"}
	id := uikit.ID("iccolor")
	c := a.ctx
	c.Frame.Begin(0)
	c.Frame.BeginDraw()
	clickAt(c, control.X+control.W/2, control.Y+control.H/2)
	c.Dropdowns.Show(id, control, options, 1)
	c.Frame.Finish()
	c.Frame.Begin(0)
	c.Frame.BeginDraw()
	c.Dropdowns.Show(id, control, options, 1)
	c.Frame.Finish()

	cur := 1
	floatClicked := false
	a.extrasWidgets()[0].run = func() { floatClicked = true }
	baseClicked := false
	probe := sdl.Rect{X: cell.X + cell.W/2, Y: cell.Y + cell.H/2, W: floatProbeW, H: floatProbeH}
	draw := func() {
		a.findMouseOwner(w, h)
		baseClicked = c.Input.Pressable(uikit.ID("dropdown-float-probe"), probe, uikit.PressOpts{}).Clicked
		next, changed := c.Dropdowns.Show(id, control, options, cur)
		if changed {
			cur = next
		}
		a.drawFloatingPanels(w, h)
		c.Frame.Finish()
	}
	c.Frame.Begin(0)
	c.Frame.BeginDraw()
	draw()
	clickOverFrames(c, probe.X+1, probe.Y+1, draw)
	if cur != 0 {
		t.Errorf("the open list over the floating panel selected row %d, want 0", cur)
	}
	if floatClicked {
		t.Error("the list click also ran the Extras button beneath it")
	}
	if baseClicked {
		t.Error("the list click also reached the widget beneath the floating panel")
	}
	if floatProbeClick(a, w, h, floatProbeRect(r, true)) {
		t.Error("the floating panel stopped blocking input away from the closed list")
	}
	a.closeFloatPanel(floatExtras)
	if !floatProbeClick(a, w, h, probe) {
		t.Error("the closed list or panel left a stale input layer behind")
	}
}

func TestOpenDropdownOutsidePressDoesNotReachFloat(t *testing.T) {
	a := floatLayerProbeApp(t)
	a.openFloatPanel(floatExtras)
	const w, h = int32(320), int32(240)
	r := a.extrasBoxRect(w, h)
	const volumeRowCount = int32(4)
	volY := r.Y + extrasTitleH + 4 + volumeRowCount*extrasVolRowH
	g := extrasGridLayout(r, volY, int32(len(a.extrasWidgets())))
	cell := g.cellRect(0, a.extrasScroll)
	control := sdl.Rect{X: 20, Y: 20, W: 100, H: 24}
	options := []string{"one", "two"}
	id := uikit.ID("outside-float-dropdown")
	c := a.ctx
	c.Frame.Begin(0)
	c.Frame.BeginDraw()
	clickAt(c, control.X+control.W/2, control.Y+control.H/2)
	c.Dropdowns.Show(id, control, options, 0)
	c.Frame.Finish()
	c.Frame.Begin(0)
	c.Frame.BeginDraw()
	c.Dropdowns.Show(id, control, options, 0)
	c.Frame.Finish()

	floatClicked := false
	a.extrasWidgets()[0].run = func() { floatClicked = true }
	baseClicked := false
	probe := sdl.Rect{X: cell.X + cell.W/2, Y: cell.Y + cell.H/2, W: floatProbeW, H: floatProbeH}
	draw := func() {
		a.findMouseOwner(w, h)
		baseClicked = c.Input.Pressable(uikit.ID("dropdown-outside-float-probe"), probe, uikit.PressOpts{}).Clicked
		c.Dropdowns.Show(id, control, options, 0)
		a.drawFloatingPanels(w, h)
		c.Frame.Finish()
	}
	c.Frame.Begin(0)
	c.Frame.BeginDraw()
	draw()
	clickOverFrames(c, probe.X+1, probe.Y+1, draw)
	if c.Dropdowns.Open() != uikit.NoWidget {
		t.Error("the outside press did not close the list")
	}
	if floatClicked || baseClicked {
		t.Error("the outside press reached a widget beneath the open list")
	}
	c.Frame.Begin(0)
	c.Frame.BeginDraw()
	draw()
	clickOverFrames(c, probe.X+1, probe.Y+1, draw)
	if !floatClicked {
		t.Error("the Extras button stayed blocked after the list closed")
	}
}
