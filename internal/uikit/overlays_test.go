package uikit

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

func TestLayerRectScopeAndOwnerInput(t *testing.T) {
	const (
		underX = int32(100)
		underY = int32(100)
		underW = int32(120)
		underH = int32(30)
		overX  = int32(140)
		overY  = int32(90)
		overW  = int32(200)
		overH  = int32(60)
		inset  = int32(5)
	)
	c := NewBareCtx(nil, nil)
	under := sdl.Rect{X: underX, Y: underY, W: underW, H: underH}
	over := sdl.Rect{X: overX, Y: overY, W: overW, H: overH}
	underID, overID := ID("layer-under"), ID("layer-over")
	underClicked, overClicked := false, false
	c.Layers.Open(overID, LayerFloating, CloseOpts{})
	draw := func() {
		underClicked = c.Input.Pressable(underID, under, PressOpts{}).Clicked
		if c.Layers.Begin(overID, over) {
			overClicked = c.Input.Pressable(overID, over, PressOpts{}).Clicked
			c.Layers.End()
		}
	}
	layerTestFrame(c, draw)
	layerTestFrame(c, draw, layerTestClick(overX+inset, underY+inset)...)
	if underClicked || !overClicked {
		t.Fatalf("overlap click reached under=%v over=%v, want only the layer owner", underClicked, overClicked)
	}
	layerTestFrame(c, draw, layerTestClick(underX+inset, underY+inset)...)
	if !underClicked || overClicked {
		t.Fatalf("exposed click reached under=%v over=%v, want only the uncovered widget", underClicked, overClicked)
	}
}
