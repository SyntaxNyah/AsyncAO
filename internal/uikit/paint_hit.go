package uikit

import "github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"

type hitClip struct {
	rect layout.Rect
	on   bool
}

// HitTest returns the last painted node under point, with the list's clips and transforms applied.
// The caller routes the result inside the phase U5 layer containing this screen.
func (l *DrawList) HitTest(point layout.Point) (int32, bool) {
	if l == nil {
		return 0, false
	}
	transform := identityPaintTransform()
	var transforms [maxPaintDepth]paintTransform
	transformDepth := 0
	var clips [maxPaintDepth]hitClip
	clipDepth := 0
	clip := hitClip{}
	var opacities [maxPaintDepth]float32
	opacityDepth := 0
	opacity := float32(1)
	hit := int32(-1)
	for index := range l.Ops {
		op := l.Ops[index]
		applyPaintValues(l, &op)
		switch op.Kind {
		case DrawPushTransform:
			if transformDepth >= maxPaintDepth {
				return 0, false
			}
			transforms[transformDepth] = transform
			transformDepth++
			transform = pushPaintTransform(transform, op)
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
			clips[clipDepth] = clip
			clipDepth++
			next := hitClip{rect: hitRect(op.Rect, transform), on: true}
			if clip.on {
				next.rect = intersectHitRects(clip.rect, next.rect)
			}
			clip = next
		case DrawPopClip:
			if clipDepth == 0 {
				return 0, false
			}
			clipDepth--
			clip = clips[clipDepth]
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
			if opacity <= 0 || !pointInHitRect(point, hitRect(op.Rect, transform)) {
				continue
			}
			if clip.on && !pointInHitRect(point, clip.rect) {
				continue
			}
			hit = op.Node
		}
	}
	return hit, hit >= 0
}

func hitRect(r layout.Rect, transform paintTransform) layout.Rect {
	x0, y0 := transform.point(r.X, r.Y)
	x1, y1 := transform.point(r.X+r.W, r.Y+r.H)
	return layout.Rect{X: min(x0, x1), Y: min(y0, y1), W: absFloat(x1 - x0), H: absFloat(y1 - y0)}
}

func intersectHitRects(a, b layout.Rect) layout.Rect {
	left, top := max(a.X, b.X), max(a.Y, b.Y)
	right := min(a.X+a.W, b.X+b.W)
	bottom := min(a.Y+a.H, b.Y+b.H)
	if right <= left || bottom <= top {
		return layout.Rect{}
	}
	return layout.Rect{X: left, Y: top, W: right - left, H: bottom - top}
}

func pointInHitRect(point layout.Point, r layout.Rect) bool {
	return r.W > 0 && r.H > 0 && point.X >= r.X && point.X < r.X+r.W && point.Y >= r.Y && point.Y < r.Y+r.H
}
