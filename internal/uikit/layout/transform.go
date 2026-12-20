package layout

import "github.com/SyntaxNyah/AsyncAO/internal/uikit/style"

const (
	identityScale = 1
	matrixC       = 2
	matrixD       = 3
	matrixE       = 4
	matrixF       = 5
)

func (c *context) setTransform(b *Box, containing Rect) {
	s := b.Style
	matrix := style.IdentityMatrix()
	for _, function := range s.Transform {
		matrix = matrix.Multiply(c.transformFunction(function, b.Out, containing, s.Font.Size))
	}
	b.Transform = matrix
	b.TransformOrigin = Point{
		X: b.Out.X + c.paintLength(s.TransformOrigin[0], b.Out.W, containing, true, s.Font.Size),
		Y: b.Out.Y + c.paintLength(s.TransformOrigin[1], b.Out.H, containing, true, s.Font.Size),
	}
}

func (c *context) transformFunction(function style.TransformFunction, out Rect, containing Rect, fontSize float32) style.Matrix {
	length := func(index int, base float32) float32 {
		return c.paintLength(function.Lengths[index], base, containing, true, fontSize)
	}
	number := func(index int) float32 { return function.Numbers[index] }
	switch function.Kind {
	case style.TransformTranslate:
		return style.Translation(length(0, out.W), length(1, out.H))
	case style.TransformTranslateX:
		return style.Translation(length(0, out.W), 0)
	case style.TransformTranslateY:
		return style.Translation(0, length(0, out.H))
	case style.TransformScale:
		return style.Scaling(number(0), number(1))
	case style.TransformScaleX:
		return style.Scaling(number(0), identityScale)
	case style.TransformScaleY:
		return style.Scaling(identityScale, number(0))
	case style.TransformRotate:
		return style.Rotation(number(0))
	case style.TransformSkew:
		return style.Skewing(number(0), number(1))
	case style.TransformSkewX:
		return style.Skewing(number(0), 0)
	case style.TransformSkewY:
		return style.Skewing(0, number(0))
	case style.TransformMatrix:
		return style.Matrix{A: number(0), B: number(1), C: number(matrixC), D: number(matrixD), E: number(matrixE), F: number(matrixF)}
	case style.TransformMatrixMix:
		if function.Mix == nil {
			return style.IdentityMatrix()
		}
		from, fromOK := c.transformMixMatrix(function.Mix.From, function.Mix.SingleFrom, out, containing, fontSize)
		to, toOK := c.transformMixMatrix(function.Mix.To, function.Mix.SingleTo, out, containing, fontSize)
		if !fromOK || !toOK {
			return style.IdentityMatrix()
		}
		return style.InterpolateMatrices(from, to, function.Progress)
	default:
		return style.IdentityMatrix()
	}
}

func (c *context) transformMixMatrix(values []style.Value, single *style.TransformFunction, out Rect, containing Rect, fontSize float32) (style.Matrix, bool) {
	if single != nil {
		return c.transformFunction(*single, out, containing, fontSize), true
	}
	matrix := style.IdentityMatrix()
	for _, value := range values {
		if value.Kind != style.ValueTransform || value.Transform == nil {
			return style.Matrix{}, false
		}
		matrix = matrix.Multiply(c.transformFunction(*value.Transform, out, containing, fontSize))
	}
	return matrix, true
}

// OffsetChildren moves a box's children without running layout again.
func OffsetChildren(t *Tree, index int32, delta Point) {
	if t == nil || index < 0 || int(index) >= len(t.Boxes) {
		return
	}
	c := context{tree: t, scroll: t.scroll, viewport: t.viewport, rootFont: t.rootFont}
	if !t.hasSticky {
		for _, kid := range t.Boxes[index].Kids {
			c.offsetBox(kid, delta.X, delta.Y)
		}
		return
	}
	for _, kid := range t.Boxes[index].Kids {
		if kid >= 0 && int(kid) < len(t.Boxes) {
			offsetNormal(t, kid, delta)
		}
	}
	c.placeSticky(0, Point{}, stickyContext{})
}
