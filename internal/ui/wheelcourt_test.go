package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// TestWheelDoesNotFallThroughViewportToOffset pins one tick to the first control that asks for it.
func TestWheelDoesNotFallThroughViewportToOffset(t *testing.T) {
	const (
		viewportW   = int32(400)
		viewportH   = int32(300)
		initialZoom = 1.0
		wheelSteps  = int32(1)
	)
	a := testOffsetApp(t)
	a.activeScreen().vpZoom = initialZoom
	a.ctx.Frame.Begin(frameHarnessDt)
	a.ctx.Frame.BeginDraw()
	pointAt(a.ctx, offsetFieldX+offsetFieldW/2, offsetMidY)
	holdMods(a.ctx, sdl.KMOD_CTRL)
	wheelBy(a.ctx, wheelSteps)
	a.handleViewportZoom(sdl.Rect{W: viewportW, H: viewportH}, false)
	if a.activeScreen().vpZoom == initialZoom {
		t.Fatal("fixture: the viewport did not take the wheel")
	}

	var buf string
	var locked bool
	if got := a.offsetControl(uikit.ID("wheelcourt/offset"), offsetRowX, offsetRowY, "Offset X %", 0, &buf, &locked); got != 0 {
		t.Errorf("the wheel fell through to the offset row: value = %d, want 0", got)
	}
}
