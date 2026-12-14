package render

import "github.com/SyntaxNyah/AsyncAO/internal/sdl"

// FitRect fits src in box on both axes, centred, keeping its aspect; a source with no size fills the box.
func FitRect(box sdl.Rect, srcW, srcH int32) sdl.Rect {
	if box.W <= 0 || box.H <= 0 || srcW <= 0 || srcH <= 0 {
		return box
	}
	// Cross-multiply to compare the ratios using only integer math.
	var w, h int32
	if int64(box.W)*int64(srcH) <= int64(box.H)*int64(srcW) {
		w = box.W
		h = int32((int64(srcH)*int64(box.W) + int64(srcW)/2) / int64(srcW)) // rounded, not truncated
	} else {
		h = box.H
		w = int32((int64(srcW)*int64(box.H) + int64(srcH)/2) / int64(srcH))
	}
	return sdl.Rect{X: box.X + (box.W-w)/2, Y: box.Y + (box.H-h)/2, W: w, H: h}
}
