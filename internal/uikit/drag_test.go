package uikit

import "testing"

func TestDragContinuesUnderAnotherLayer(t *testing.T) {
	c := NewBareCtx(nil, nil)
	dragID, coverID := ID("drag-under-layer"), ID("drag-cover")
	r := layerTestRect()
	const moveX, moveY = int32(17), int32(11)
	startX, startY := r.X+1, r.Y+1

	c.Frame.Begin(0)
	c.Input.HandleEvent(layerTestMotion(startX, startY))
	c.Input.HandleEvent(layerTestDown(startX, startY))
	c.Frame.BeginDraw()
	c.Input.Pressable(dragID, r, PressOpts{})
	c.Frame.Finish()

	c.Frame.Begin(0)
	nextX, nextY := startX+moveX, startY+moveY
	c.Input.HandleEvent(layerTestMotion(nextX, nextY))
	c.Layers.Open(coverID, LayerModal, CloseOpts{})
	c.Frame.BeginDraw()
	if c.Layers.Begin(coverID, r) {
		c.Layers.End()
	}
	if x, y := c.Input.Mouse(); x != -1 || y != -1 {
		t.Fatal("fixture: the covering modal did not hide the raw pointer")
	}
	x, y, dx, dy, ok := c.Input.Drag(dragID)
	if !ok {
		t.Fatal("the drag lost capture beneath another layer")
	}
	if x != nextX || y != nextY || dx != moveX || dy != moveY {
		t.Fatalf("Drag = (%d,%d) movement (%d,%d), want (%d,%d) movement (%d,%d)", x, y, dx, dy, nextX, nextY, moveX, moveY)
	}
	c.Frame.Finish()
}
