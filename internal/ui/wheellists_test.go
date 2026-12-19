package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	wheelListsTestBoxSize     = int32(200)
	wheelListsTestInitialZoom = 2
	wheelListsTestTicks       = int32(1)
)

func TestPreviewWheelDoesNotZoomAfterEarlierWidget(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.previewBase = "characters/Phoenix/(a)normal"
	a.previewFrameRect = sdl.Rect{W: wheelListsTestBoxSize, H: wheelListsTestBoxSize}
	a.previewZoom = wheelListsTestInitialZoom
	pointAt(a.ctx, a.previewFrameRect.W/2, a.previewFrameRect.H/2)
	wheelBy(a.ctx, wheelListsTestTicks)

	if got := a.ctx.Input.WheelIn(a.previewFrameRect); got != wheelListsTestTicks {
		t.Fatalf("earlier widget wheel = %d, want %d", got, wheelListsTestTicks)
	}
	a.handlePreviewInput(uikit.ID("TestPreviewWheelDoesNotZoomAfterEarlierWidget"))
	if a.previewZoom != wheelListsTestInitialZoom {
		t.Fatalf("preview zoom = %d after an earlier widget consumed the wheel, want %d", a.previewZoom, wheelListsTestInitialZoom)
	}
}
