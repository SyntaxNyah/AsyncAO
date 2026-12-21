package layout_test

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
)

const (
	canvasDesignW     = 400
	canvasDesignH     = 200
	canvasMinPx       = 6
	canvasWindowW     = 800
	canvasWindowH     = 600
	canvasBand        = 20
	canvasHiddenX     = 11037
	canvasBoxX        = 10
	canvasBoxY        = 30
	canvasBoxW        = 100
	canvasBoxH        = 50
	canvasPanPercent  = 10
	canvasZoomPercent = 50
	canvasTinyW       = 2
	canvasAllocRuns   = 100
)

func canvasSpec() layout.CanvasSpec {
	return layout.CanvasSpec{
		DesignW: canvasDesignW, DesignH: canvasDesignH, KeepInside: true, MinPx: canvasMinPx,
		Boxes: []layout.CanvasBox{
			{Key: "box", Rect: layout.PixelRect{X: canvasBoxX, Y: canvasBoxY, W: canvasBoxW, H: canvasBoxH}},
			{Key: "hidden", Rect: layout.PixelRect{X: canvasHiddenX, Y: 0, W: canvasBoxW, H: canvasBoxH}},
			{Key: "tiny", Rect: layout.PixelRect{X: 0, Y: 0, W: canvasTinyW, H: canvasBoxH}},
			{Key: "child", Rect: layout.PixelRect{X: canvasBoxX, Y: canvasBoxY, W: canvasBoxW, H: canvasBoxH}, Relative: true},
		},
	}
}

func TestCanvasScalesDesignBoxesIntoTheWindow(t *testing.T) {
	var cv layout.Canvas
	cv.Build(canvasSpec(), layout.Frame{W: canvasWindowW, H: canvasWindowH, Fit: layout.FitLetterbox})
	if cv.ScaleX != 2 || cv.ScaleY != 2 {
		t.Fatalf("scale = %v,%v, want 2,2", cv.ScaleX, cv.ScaleY)
	}
	if cv.Area != (layout.PixelRect{X: 0, Y: 100, W: 800, H: 400}) {
		t.Errorf("area = %+v", cv.Area)
	}
	if got, ok := cv.Rect("box"); !ok || got != (layout.PixelRect{X: 20, Y: 160, W: 200, H: 100}) {
		t.Errorf("box = %+v (%v), want the scaled box offset by the canvas", got, ok)
	}
	if got, ok := cv.Rect("child"); !ok || got != (layout.PixelRect{X: 20, Y: 60, W: 200, H: 100}) {
		t.Errorf("relative child = %+v (%v), want scaled only", got, ok)
	}
	for _, key := range []string{"hidden", "tiny"} {
		if _, ok := cv.Rect(key); ok {
			t.Errorf("%s survived: off-design and sub-minimum boxes are hidden", key)
		}
	}
}

func TestCanvasNativeNeverScalesUp(t *testing.T) {
	var cv layout.Canvas
	cv.Build(canvasSpec(), layout.Frame{W: canvasWindowW, H: canvasWindowH, Fit: layout.FitNative})
	if cv.ScaleX != 1 || cv.ScaleY != 1 {
		t.Errorf("native scale = %v,%v, want 1,1", cv.ScaleX, cv.ScaleY)
	}
	cv.Build(canvasSpec(), layout.Frame{W: canvasDesignW / 2, H: canvasWindowH, Fit: layout.FitNative})
	if cv.ScaleX != 0.5 {
		t.Errorf("native scale in a half-width window = %v, want 0.5", cv.ScaleX)
	}
}

func TestCanvasKeepsBoxesBelowTheBand(t *testing.T) {
	var cv layout.Canvas
	cv.Build(canvasSpec(), layout.Frame{W: canvasWindowW, H: canvasWindowH, Top: canvasBand, Fit: layout.FitCrop})
	for key, r := range cv.Boxes() {
		if key != "child" && r.Y < canvasBand {
			t.Errorf("%s at y=%d runs into the %d px band", key, r.Y, canvasBand)
		}
	}
	if cv.Clip.Y < canvasBand {
		t.Errorf("clip y = %d, above the band", cv.Clip.Y)
	}
}

func TestCanvasFollowsItsFrame(t *testing.T) {
	var cv layout.Canvas
	frame := layout.Frame{W: canvasWindowW, H: canvasWindowH, Fit: layout.FitCustom, Zoom: canvasZoomPercent}
	if cv.Current(frame) {
		t.Fatal("an unbuilt canvas claims to be current")
	}
	cv.Build(canvasSpec(), frame)
	if !cv.Current(frame) {
		t.Fatal("a built canvas is not current for its own frame")
	}
	panned := frame
	panned.PanX = canvasPanPercent
	if cv.Current(panned) {
		t.Error("a pan left the canvas current")
	}
	cv.Invalidate()
	if cv.Current(frame) {
		t.Error("an invalidated canvas is still current")
	}
}

func TestCanvasWindowBoxesNestInTheirParent(t *testing.T) {
	var cv layout.Canvas
	cv.Build(canvasSpec(), layout.Frame{W: canvasWindowW, H: canvasWindowH, Fit: layout.FitLetterbox})
	cv.LayoutWindow([]layout.WindowBox{
		{Key: "frame", Internal: true, Rect: layout.PixelRect{X: 100, Y: 200, W: 300, H: 150}},
		{Key: "host", Parent: "frame", Clamp: layout.ClampFit, Rect: layout.PixelRect{X: 10, Y: 20, W: 500, H: 40}},
	})
	if _, ok := cv.Rect("frame"); ok {
		t.Error("an internal box was published")
	}
	if got, ok := cv.Rect("host"); !ok || got != (layout.PixelRect{X: 100, Y: 220, W: 300, H: 40}) {
		t.Errorf("host = %+v (%v), want it shrunk to the frame and shifted inside it", got, ok)
	}
}

func TestCanvasRefreshAsksMeasuredBoxesAgain(t *testing.T) {
	var cv layout.Canvas
	cv.Build(canvasSpec(), layout.Frame{W: canvasWindowW, H: canvasWindowH, Fit: layout.FitLetterbox})
	width := int32(canvasBoxW)
	cv.LayoutWindow([]layout.WindowBox{{
		Key:     "strip",
		Measure: func() (int32, int32) { return width, canvasBoxH },
		Origin: func(w, _ int32) (int32, int32, bool) {
			return canvasWindowW - w + canvasBoxW, 0, true
		},
	}})
	if got, _ := cv.Rect("strip"); got != (layout.PixelRect{X: canvasWindowW - canvasBoxW, W: canvasBoxW, H: canvasBoxH}) {
		t.Fatalf("strip = %+v, want it shifted inside the window", got)
	}
	if cv.Refresh() {
		t.Error("Refresh reported a change with nothing changed")
	}
	width = canvasBoxW * 2
	if !cv.Refresh() {
		t.Error("Refresh missed a wider strip")
	}
	if got, _ := cv.Rect("strip"); got.W != canvasBoxW*2 || got.X != canvasWindowW-canvasBoxW*2 {
		t.Errorf("strip = %+v after growing", got)
	}
	width = 0
	cv.Refresh()
	if _, ok := cv.Rect("strip"); ok {
		t.Error("a strip measured at zero is still placed")
	}
	if n := testing.AllocsPerRun(canvasAllocRuns, func() { cv.Refresh() }); n != 0 {
		t.Errorf("Refresh allocates %v per call, want 0", n)
	}
}
