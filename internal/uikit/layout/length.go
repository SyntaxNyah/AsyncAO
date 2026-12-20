package layout

import "github.com/SyntaxNyah/AsyncAO/internal/uikit/style"

const percentBase = 100

type axis uint8

const (
	horizontal axis = iota
	vertical
)

func (a axis) size(r Rect) float32 {
	if a == horizontal {
		return r.W
	}
	return r.H
}

func (a axis) position(r Rect) float32 {
	if a == horizontal {
		return r.X
	}
	return r.Y
}

func (a axis) other() axis {
	if a == horizontal {
		return vertical
	}
	return horizontal
}

func sideFor(axis axis, before bool) int {
	if axis == horizontal {
		if before {
			return leftSide
		}
		return rightSide
	}
	if before {
		return topSide
	}
	return bottomSide
}

func (c *context) resolveLength(length style.Length, base float32, containing Rect, definite bool, fontSize float32) (float32, bool) {
	if length.Calc != nil {
		return c.resolveCalc(length.Calc, base, containing, definite, fontSize)
	}
	if length.Unit == style.Percent && !definite {
		return 0, false
	}
	value := length.Value
	switch length.Unit {
	case style.Px:
		return value, true
	case style.Percent:
		return value * base / percentBase, true
	case style.Em:
		return value * fontSize, true
	case style.Rem:
		return value * c.rootFont, true
	case style.Vw, style.Cqw:
		return value * c.viewport.W / percentBase, true
	case style.Vh, style.Cqh:
		return value * c.viewport.H / percentBase, true
	default:
		return 0, false
	}
}

func (c *context) resolveCalc(calc *style.Calc, base float32, containing Rect, definite bool, fontSize float32) (float32, bool) {
	left, ok := c.resolveLength(calc.Left, base, containing, definite, fontSize)
	if !ok {
		return 0, false
	}
	right, ok := c.resolveLength(calc.Right, base, containing, definite, fontSize)
	if !ok {
		return 0, false
	}
	switch calc.Op {
	case style.CalcAdd:
		return left + right, true
	case style.CalcSubtract:
		return left - right, true
	case style.CalcMin:
		return min(left, right), true
	case style.CalcMax:
		return max(left, right), true
	case style.CalcClamp:
		third, ok := c.resolveLength(calc.Third, base, containing, definite, fontSize)
		if !ok {
			return 0, false
		}
		return max(left, min(right, third)), true
	case style.CalcInterpolate:
		return left + (right-left)*calc.Progress, true
	default:
		return 0, false
	}
}

func (c *context) resolveInsets(index int32, s *style.Computed, containing Rect) boxInsets {
	scratch := &c.tree.Boxes[index].scratch
	if scratch.insetCacheGeneration == c.generation && scratch.insetCacheBase == containing.W {
		return scratch.insetCache
	}
	var insets boxInsets
	if s.Margin == ([boxSides]style.Length{}) && s.Padding == ([boxSides]style.Length{}) && s.Border == ([boxSides]style.Length{}) {
		scratch.insetCache = insets
		scratch.insetCacheBase = containing.W
		scratch.insetCacheGeneration = c.generation
		return insets
	}
	for side := 0; side < boxSides; side++ {
		insets.padding[side] = c.resolveSide(s.Padding[side], containing, s.Font.Size)
		insets.border[side] = c.resolveSide(s.Border[side], containing, s.Font.Size)
		insets.margin[side] = c.resolveSide(s.Margin[side], containing, s.Font.Size)
	}
	scratch.insetCache = insets
	scratch.insetCacheBase = containing.W
	scratch.insetCacheGeneration = c.generation
	return insets
}

func (c *context) resolveSide(length style.Length, containing Rect, fontSize float32) float32 {
	if length.Calc == nil {
		if length.Unit == style.Px {
			return length.Value
		}
		if length.Unit == style.Auto {
			return 0
		}
	}
	value, ok := c.resolveLength(length, containing.W, containing, true, fontSize)
	if !ok {
		return 0
	}
	return value
}

func (i boxInsets) horizontal() float32 {
	return i.border[leftSide] + i.border[rightSide] + i.padding[leftSide] + i.padding[rightSide]
}

func (i boxInsets) vertical() float32 {
	return i.border[topSide] + i.border[bottomSide] + i.padding[topSide] + i.padding[bottomSide]
}

func (i boxInsets) main(axis axis) float32 {
	if axis == horizontal {
		return i.horizontal()
	}
	return i.vertical()
}

func (i boxInsets) margins(axis axis) float32 {
	before := sideFor(axis, true)
	after := sideFor(axis, false)
	return i.margin[before] + i.margin[after]
}
