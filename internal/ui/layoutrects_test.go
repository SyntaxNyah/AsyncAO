package ui

import (
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
)

// layoutOf is a themed layout whose window boxes are exactly rects: a canvas at scale 1 whose boxes are only scaled.
func layoutOf(rects map[string]sdl.Rect) *themeLayoutCache {
	spec := layout.CanvasSpec{DesignW: 1, DesignH: 1}
	for key, r := range rects {
		spec.DesignW = max(spec.DesignW, r.X+r.W+1)
		spec.DesignH = max(spec.DesignH, r.Y+r.H+1)
		spec.Boxes = append(spec.Boxes, layout.CanvasBox{Key: key, Rect: layout.PixelRect{X: r.X, Y: r.Y, W: r.W, H: r.H}, Relative: true})
	}
	lay := &themeLayoutCache{}
	lay.Build(spec, layout.Frame{W: spec.DesignW, H: spec.DesignH, Fit: layout.FitNative})
	return lay
}

func charButtonsDesign(lay *layout.Canvas) sdl.Rect {
	r, _ := lay.Design(charSelectButtonsKey)
	return r
}
