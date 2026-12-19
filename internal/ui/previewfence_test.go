package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

func previewTestBox() sdl.Rect {
	return sdl.Rect{X: 900, Y: 300, W: 260, H: 300}
}

func previewTestRow() sdl.Rect {
	return sdl.Rect{X: 700, Y: 320, W: 400, H: 24}
}

func previewLayerApp(t *testing.T) *App {
	t.Helper()
	a := newTestApp(t, fullTestApp, nil)
	a.activeState().sess = courtroom.NewOfflineSession()
	a.activeState().room = &courtroom.Courtroom{}
	a.previewBase = "characters/Phoenix/(a)normal"
	a.previewFrameRect = previewTestBox()
	a.openSpritePreview()
	return a
}

func previewProbeDraw(a *App, row sdl.Rect, clicked *bool) func() {
	return func() {
		a.handlePreviewInput(uikit.ID("preview-layer-input"))
		*clicked = a.ctx.Input.Pressable(uikit.ID("preview-under-row"), row, uikit.PressOpts{}).Clicked
	}
}

func previewProbeClick(a *App, draw func(), x, y int32) {
	a.ctx.Frame.Begin(0)
	a.ctx.Frame.BeginDraw()
	draw()
	clickOverFrames(a.ctx, x, y, draw)
}

func TestPreviewLayerBlocksRowBeneath(t *testing.T) {
	a := previewLayerApp(t)
	a.pinPreview()
	box, row := previewTestBox(), previewTestRow()
	clicked := false
	draw := previewProbeDraw(a, row, &clicked)
	previewProbeClick(a, draw, box.X+20, row.Y+5)
	if clicked {
		t.Error("the row beneath the preview received its click")
	}
	previewProbeClick(a, draw, row.X+5, row.Y+5)
	if !clicked {
		t.Error("the preview blocked the exposed part of the row")
	}
}

func TestPreviewLayerKeepsOwnControlsClickable(t *testing.T) {
	a := previewLayerApp(t)
	a.pinPreview()
	a.previewZoom = 1
	_, plus, _ := previewZoomRects(previewTestBox())
	draw := func() { a.handlePreviewInput(uikit.ID("preview-layer-input")) }
	previewProbeClick(a, draw, plus.X+plus.W/2, plus.Y+plus.H/2)
	if a.previewZoom != 2 {
		t.Errorf("the preview's zoom button left the zoom at %d, want 2", a.previewZoom)
	}
}

func TestPreviewLayerPublishesNothingWhenNoBox(t *testing.T) {
	for _, tc := range []struct {
		name  string
		apply func(*App)
	}{
		{"no preview up", func(a *App) { a.previewBase = "" }},
		{"nothing drawn last frame", func(a *App) { a.previewFrameRect = sdl.Rect{} }},
		{"zero-height rect", func(a *App) { a.previewFrameRect = sdl.Rect{X: 900, Y: 300, W: 260} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := previewLayerApp(t)
			tc.apply(a)
			box, row := previewTestBox(), previewTestRow()
			clicked := false
			draw := previewProbeDraw(a, row, &clicked)
			previewProbeClick(a, draw, box.X+20, row.Y+5)
			if !clicked {
				t.Error("an empty preview blocked the row beneath it")
			}
		})
	}
}

func TestPreviewWithoutBoxKeepsEarlierLayerBlocking(t *testing.T) {
	a := previewLayerApp(t)
	a.previewBase = ""
	menu := sdl.Rect{X: 0, Y: 0, W: 1280, H: 22}
	probe := sdl.Rect{X: 100, Y: 10, W: floatProbeW, H: floatProbeH}
	clicked := false
	draw := func() {
		menuLayer := uikit.ID("preview-menu-layer")
		a.ctx.Layers.Open(menuLayer, uikit.LayerFloating, uikit.CloseOpts{})
		if a.ctx.Layers.Begin(menuLayer, menu) {
			a.ctx.Layers.End()
		}
		a.handlePreviewInput(uikit.ID("preview-layer-input"))
		clicked = a.ctx.Input.Pressable(uikit.ID("preview-menu-under"), probe, uikit.PressOpts{}).Clicked
	}
	previewProbeClick(a, draw, probe.X+1, probe.Y+1)
	if clicked {
		t.Error("an empty preview suspended an earlier layer")
	}
}

func TestPreviewClickIsConsumed(t *testing.T) {
	for _, pinned := range []bool{false, true} {
		t.Run(map[bool]string{false: "temporary", true: "pinned"}[pinned], func(t *testing.T) {
			a := previewLayerApp(t)
			if pinned {
				a.pinPreview()
			}
			box := previewTestBox()
			row := sdl.Rect{X: box.X, Y: box.Y, W: box.W, H: box.H}
			clicked := false
			draw := previewProbeDraw(a, row, &clicked)
			previewProbeClick(a, draw, box.X+20, box.Y+60)
			if clicked {
				t.Error("the preview body click reached the widget beneath")
			}
			if pinned && a.previewBase == "" {
				t.Error("a pinned preview closed on a body click")
			}
			if !pinned && a.previewBase != "" {
				t.Error("a temporary preview did not close on a body click")
			}
			if a.previewDrag {
				t.Error("the preview drag stayed active after release")
			}
		})
	}
}

func TestPreviewDragAndResizeKeepPressCapture(t *testing.T) {
	for _, resize := range []bool{false, true} {
		t.Run(map[bool]string{false: "drag", true: "resize"}[resize], func(t *testing.T) {
			a := previewLayerApp(t)
			a.pinPreview()
			box, row := previewTestBox(), previewTestRow()
			startX, startY := box.X+20, box.Y+60
			if resize {
				grip := previewGripRect(box)
				startX, startY = grip.X+grip.W/2, grip.Y+grip.H/2
			}
			clicked := false
			draw := previewProbeDraw(a, row, &clicked)
			widgetFrame(a.ctx, startX, startY, false)
			draw()
			widgetFrame(a.ctx, startX, startY, true)
			draw()
			if resize && !a.previewResize || !resize && !a.previewDrag {
				t.Fatal("test setup: the preview gesture did not start")
			}
			widgetFrame(a.ctx, row.X+5, row.Y+5, true)
			draw()
			widgetFrame(a.ctx, row.X+5, row.Y+5, false)
			draw()
			if clicked {
				t.Error("the release outside the preview gesture clicked the row beneath")
			}
			if a.previewDrag || a.previewResize {
				t.Error("the preview gesture stayed active after release")
			}
		})
	}
}

func TestPreviewSurvivesItsOwnDrag(t *testing.T) {
	a := previewLayerApp(t)
	a.previewEntered = true
	a.previewDrag = true
	pointAt(a.ctx, -1, -1)
	a.ctx.Tips.DisarmHoverPreview()
	a.closeSpritePreviewOnLeave()
	if a.previewBase == "" {
		t.Fatal("a box being dragged closed under its own pointer capture")
	}
}
