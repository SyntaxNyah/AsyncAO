package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// TestSettingsWheelDoesNotFallThrough pins that a settings row honors a wheel tick an earlier widget consumed.
func TestSettingsWheelDoesNotFallThrough(t *testing.T) {
	c := drawnCtx(t, nil)
	a := newTestApp(t, fullTestApp, &App{ctx: c})
	const (
		formX         = int32(20)
		rowY          = int32(100)
		rowW          = int32(300)
		rowH          = int32(26)
		initialVolume = 50
		wheelTicks    = int32(-1)
	)
	a.formX = formX
	row := sdl.Rect{X: formX, Y: rowY, W: rowW, H: rowH}

	c.Frame.Begin(frameHarnessDt)
	c.Frame.BeginDraw()
	pointAt(c, row.X+row.W/2, row.Y+row.H/2)
	wheelBy(c, wheelTicks)
	if got := c.Input.WheelIn(row); got != wheelTicks {
		t.Fatalf("earlier widget got wheel %d, want %d", got, wheelTicks)
	}
	if got := a.volumeRow(rowY, uikit.ID("wheel settings volume"), "Master volume", initialVolume); got != initialVolume {
		t.Fatalf("volume row moved to %d after an earlier widget consumed the wheel, want %d", got, initialVolume)
	}
}
