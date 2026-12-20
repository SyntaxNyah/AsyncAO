package uikit

import (
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

type hitClip struct {
	rect      layout.Rect
	transform paintTransform
}

// HitTest returns the last painted node under point, with the list's clips and transforms applied.
// The caller routes the result inside the phase U5 layer containing this screen.
func (l *DrawList) HitTest(point layout.Point) (int32, bool) {
	return l.hitTest(point, nil)
}

// hitTest is HitTest with nodes excluded by the screen's input router. Go-drawn elements with no declared
// events are paint-only, so the router can find the markup underneath them without a second draw list.
func (l *DrawList) hitTest(point layout.Point, skip []int32) (int32, bool) {
	if l == nil {
		return 0, false
	}
	transform := identityPaintTransform()
	var transforms [maxPaintDepth]paintTransform
	transformDepth := 0
	var clips [maxPaintDepth]hitClip
	clipDepth := 0
	var opacities [maxPaintDepth]float32
	opacityDepth := 0
	opacity := float32(1)
	hit := int32(-1)
	animatedValues := l.hasAnimatedValues()
	for index := range l.Ops {
		var animated DrawOp
		op := &l.Ops[index]
		if animatedValues {
			op = l.opAt(index, &animated)
		}
		switch op.Kind {
		case DrawPushTransform:
			if transformDepth >= maxPaintDepth {
				return 0, false
			}
			transforms[transformDepth] = transform
			transformDepth++
			transform = pushPaintTransform(transform, *op)
		case DrawPopTransform:
			if transformDepth == 0 {
				return 0, false
			}
			transformDepth--
			transform = transforms[transformDepth]
		case DrawPushClip:
			if clipDepth >= maxPaintDepth {
				return 0, false
			}
			clips[clipDepth] = hitClip{rect: op.Rect, transform: transform}
			clipDepth++
		case DrawPopClip:
			if clipDepth == 0 {
				return 0, false
			}
			clipDepth--
		case DrawPushOpacity:
			if opacityDepth >= maxPaintDepth {
				return 0, false
			}
			opacities[opacityDepth] = opacity
			opacityDepth++
			opacity *= op.Opacity
		case DrawPopOpacity:
			if opacityDepth == 0 {
				return 0, false
			}
			opacityDepth--
			opacity = opacities[opacityDepth]
		case DrawFill, DrawRoundFill, DrawBorder, DrawImage, DrawNineSlice, DrawTiled, DrawText, DrawWidget:
			if opacity <= 0 || hitNodeSkipped(op.Node, skip) || !pointInTransformedRect(point, op.Rect, transform) || !pointInClips(point, clips[:clipDepth]) {
				continue
			}
			hit = op.Node
		}
	}
	return hit, hit >= 0
}

func hitNodeSkipped(node int32, skip []int32) bool {
	for _, excluded := range skip {
		if node == excluded {
			return true
		}
	}
	return false
}

func pointInClips(point layout.Point, clips []hitClip) bool {
	for _, clip := range clips {
		if !pointInTransformedRect(point, clip.rect, clip.transform) {
			return false
		}
	}
	return true
}

func pointInTransformedRect(point layout.Point, rect layout.Rect, transform paintTransform) bool {
	if transform.matrix == style.IdentityMatrix() {
		return pointInHitRect(point, rect)
	}
	inverse, ok := transform.matrix.Invert()
	if !ok {
		return false
	}
	x, y := inverse.Apply(point.X, point.Y)
	return pointInHitRect(layout.Point{X: x, Y: y}, rect)
}

func pointInHitRect(point layout.Point, r layout.Rect) bool {
	return r.W > 0 && r.H > 0 && point.X >= r.X && point.X < r.X+r.W && point.Y >= r.Y && point.Y < r.Y+r.H
}

// NodeRect returns the transformed bounding box of one node's painted ops.
func (l *DrawList) NodeRect(node int32) (layout.Rect, bool) {
	if l == nil {
		return layout.Rect{}, false
	}
	transform := identityPaintTransform()
	var stack [maxPaintDepth]paintTransform
	depth := 0
	var bounds layout.Rect
	found := false
	animatedValues := l.hasAnimatedValues()
	for index := range l.Ops {
		var animated DrawOp
		op := &l.Ops[index]
		if animatedValues {
			op = l.opAt(index, &animated)
		}
		switch op.Kind {
		case DrawPushTransform:
			if depth >= maxPaintDepth {
				return layout.Rect{}, false
			}
			stack[depth] = transform
			depth++
			transform = pushPaintTransform(transform, *op)
		case DrawPopTransform:
			if depth == 0 {
				return layout.Rect{}, false
			}
			depth--
			transform = stack[depth]
		case DrawFill, DrawRoundFill, DrawBorder, DrawImage, DrawNineSlice, DrawTiled, DrawText, DrawWidget:
			if op.Node != node || op.Rect.W <= 0 || op.Rect.H <= 0 {
				continue
			}
			rect := transformedHitRect(op.Rect, transform)
			if !found {
				bounds, found = rect, true
			} else {
				left, top := min(bounds.X, rect.X), min(bounds.Y, rect.Y)
				right := max(bounds.X+bounds.W, rect.X+rect.W)
				bottom := max(bounds.Y+bounds.H, rect.Y+rect.H)
				bounds = layout.Rect{X: left, Y: top, W: right - left, H: bottom - top}
			}
		}
	}
	return bounds, found
}

func transformedHitRect(rect layout.Rect, transform paintTransform) layout.Rect {
	points := [geometryQuadVertices]layout.Point{
		{X: rect.X, Y: rect.Y}, {X: rect.X + rect.W, Y: rect.Y},
		{X: rect.X + rect.W, Y: rect.Y + rect.H}, {X: rect.X, Y: rect.Y + rect.H},
	}
	left, top := transform.point(points[0].X, points[0].Y)
	right, bottom := left, top
	for _, point := range points[1:] {
		x, y := transform.point(point.X, point.Y)
		left, right = min(left, x), max(right, x)
		top, bottom = min(top, y), max(bottom, y)
	}
	return layout.Rect{X: left, Y: top, W: right - left, H: bottom - top}
}
