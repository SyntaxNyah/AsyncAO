package ui

import (
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
)

// canvasFrame is the window box a theme canvas is fitted into, under the player's fit preference.
func (a *App) canvasFrame(w, h, top int32) layout.Frame {
	s := a.d.Prefs.Load()
	f := layout.Frame{W: w, H: h, Top: top, Zoom: s.ThemeZoom()}
	f.PanX, f.PanY = s.ThemePan()
	switch s.ThemeFit {
	case config.ThemeFitNative:
		f.Fit = layout.FitNative
	case config.ThemeFitStretch:
		f.Fit = layout.FitStretch
	case config.ThemeFitCrop:
		f.Fit = layout.FitCrop
	case config.ThemeFitCustom:
		f.Fit = layout.FitCustom
	default:
		f.Fit = layout.FitLetterbox
	}
	return f
}

func designRect(r theme.Rect) layout.PixelRect {
	return layout.PixelRect{X: int32(r.X), Y: int32(r.Y), W: int32(r.W), H: int32(r.H)}
}

// courtroomCanvasSpec is courtroom_design.ini as layout input; false when the theme has no courtroom canvas.
func (a *App) courtroomCanvasSpec() (layout.CanvasSpec, bool) {
	court, okCourt := a.themeRects["courtroom"]
	_, okVP := a.themeRects["viewport"]
	if !okCourt || !okVP || court.W <= 0 || court.H <= 0 {
		return layout.CanvasSpec{}, false
	}
	spec := layout.CanvasSpec{
		DesignW: int32(court.W), DesignH: int32(court.H),
		Boxes:      make([]layout.CanvasBox, 0, len(a.themeRects)),
		KeepInside: true, MinPx: minThemedElementPx,
	}
	for key, r := range a.themeRects {
		spec.Boxes = append(spec.Boxes, layout.CanvasBox{Key: key, Rect: designRect(r), Relative: themeSlotRel(key) != relCourtroom})
	}
	return spec, true
}

// charSelectCanvasSpec is the character select design as layout input.
func (a *App) charSelectCanvasSpec() layout.CanvasSpec {
	w, h := a.charSelDesign.canvasSize()
	spec := layout.CanvasSpec{
		DesignW: w, DesignH: h,
		Boxes: make([]layout.CanvasBox, 0, len(a.charSelDesign.r)),
		MinPx: minThemedElementPx,
	}
	for key, r := range a.charSelDesign.r {
		if key == charSelectCanvasKey {
			continue // the canvas itself is Area, never a widget
		}
		spec.Boxes = append(spec.Boxes, layout.CanvasBox{Key: key, Rect: designRect(r)})
	}
	return spec
}
