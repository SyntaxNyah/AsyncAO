package layout

import "github.com/SyntaxNyah/AsyncAO/internal/uikit/style"

func sizeRevision(b *Box) uint64 {
	if b.IntrinsicRevision != 0 {
		return b.IntrinsicRevision
	}
	return b.Revision
}

func (c *context) intrinsic(index int32, along axis, minimum bool) float32 {
	revision := sizeRevision(&c.tree.Boxes[index])
	if revision == 0 && !c.cacheableIntrinsic(index) {
		return c.computeIntrinsic(index, along, minimum)
	}
	minimumIndex := 0
	if minimum {
		minimumIndex = 1
	}
	scratch := &c.tree.Boxes[index].scratch
	dependent := revision != 0 && c.viewportDependentIntrinsic(index)
	if revision != 0 && scratch.intrinsicRevision == revision && (!dependent || scratch.intrinsicViewport == c.viewport) &&
		scratch.intrinsicRootFont == c.rootFont && scratch.intrinsicValid[along][minimumIndex] {
		return scratch.intrinsicValues[along][minimumIndex]
	}
	if revision == 0 && scratch.intrinsicGeneration == c.generation && scratch.intrinsicValid[along][minimumIndex] {
		return scratch.intrinsicValues[along][minimumIndex]
	}
	value := c.computeIntrinsic(index, along, minimum)
	if revision != 0 && (scratch.intrinsicRevision != revision || dependent && scratch.intrinsicViewport != c.viewport || scratch.intrinsicRootFont != c.rootFont) {
		scratch.intrinsicRevision = revision
		scratch.intrinsicValid = [2][2]bool{}
	}
	if revision == 0 && scratch.intrinsicGeneration != c.generation {
		scratch.intrinsicGeneration = c.generation
		scratch.intrinsicValid = [2][2]bool{}
	}
	scratch.intrinsicViewport = c.viewport
	scratch.intrinsicRootFont = c.rootFont
	scratch.intrinsicValues[along][minimumIndex] = value
	scratch.intrinsicValid[along][minimumIndex] = true
	return value
}

func (c *context) cacheableIntrinsic(index int32) bool {
	b := &c.tree.Boxes[index]
	scratch := &b.scratch
	revision := sizeRevision(b)
	if revision != 0 && scratch.measureFreeRevision == revision {
		return scratch.measureFree
	}
	if revision == 0 && scratch.measureFreeGeneration == c.generation {
		return scratch.measureFree
	}
	free := b.Style != nil && b.Style.Display != style.DisplayNone && b.Style.Position != style.PositionAbsolute && b.Measure == nil
	for _, kid := range b.Kids {
		if kid >= 0 && int(kid) < len(c.tree.Boxes) {
			free = c.cacheableIntrinsic(kid) && free
		}
	}
	scratch.measureFree = free
	if revision != 0 {
		scratch.measureFreeRevision = revision
	} else {
		scratch.measureFreeGeneration = c.generation
	}
	return free
}

func (c *context) computeIntrinsic(index int32, along axis, minimum bool) float32 {
	b := &c.tree.Boxes[index]
	if b.Style == nil || b.Style.Display == style.DisplayNone || b.Style.Position == style.PositionAbsolute {
		return 0
	}
	insets := c.resolveInsets(index, b.Style, Rect{})
	if b.Style.Contain&style.ContainSize != 0 || along == horizontal && b.Style.Contain&style.ContainInlineSize != 0 {
		return insets.main(along)
	}
	if b.Text != "" {
		return c.paragraphIntrinsic(b, along, minimum) + insets.main(along)
	}
	if b.Measure != nil {
		w, h := b.Measure(Rect{W: b.Out.W, H: b.Out.H})
		if along == horizontal {
			return w + insets.main(along)
		}
		return h + insets.main(along)
	}
	mainAxis := vertical
	gap := float32(0)
	if b.Style.Display == style.DisplayFlex {
		mainAxis, _ = flexAxis(b.Style.Flex.Direction)
		gap = c.flexGap(b.Style, mainAxis, Rect{}, false)
	}
	mainSize := float32(0)
	crossSize := float32(0)
	count := 0
	for _, kid := range b.Kids {
		if !c.inFlow(kid) {
			continue
		}
		child := c.intrinsicChild(kid, along, minimum)
		if along == mainAxis {
			if count > 0 {
				mainSize += gap
			}
			mainSize += child
		} else {
			crossSize = max(crossSize, child)
		}
		count++
	}
	if along == mainAxis {
		return mainSize + insets.main(along)
	}
	return crossSize + insets.main(along)
}

func (c *context) intrinsicChild(index int32, along axis, minimum bool) float32 {
	b := &c.tree.Boxes[index]
	size := c.intrinsic(index, along, minimum)
	if b.Style == nil {
		return size
	}
	length := b.Style.Width
	minimumLength, maximumLength := b.Style.MinW, b.Style.MaxW
	if along == vertical {
		length = b.Style.Height
		minimumLength, maximumLength = b.Style.MinH, b.Style.MaxH
	}
	if value, ok := c.resolveLength(length, 0, Rect{}, false, b.Style.Font); ok {
		size = c.clampDimensionValue(minimumLength, maximumLength, along, value, Rect{}, false, b.Style.Font)
	} else {
		size = c.clampDimensionValue(minimumLength, maximumLength, along, size, Rect{}, false, b.Style.Font)
	}
	insets := c.resolveInsets(index, b.Style, Rect{})
	return size + insets.margins(along)
}

func (c *context) inFlow(index int32) bool {
	if index < 0 || int(index) >= len(c.tree.Boxes) {
		return false
	}
	b := &c.tree.Boxes[index]
	return b.Style != nil && b.Style.Display != style.DisplayNone && b.Style.Position != style.PositionAbsolute
}

func flexAxis(direction style.FlexDirection) (axis, bool) {
	switch direction {
	case style.FlexRow:
		return horizontal, false
	case style.FlexRowReverse:
		return horizontal, true
	case style.FlexColumnReverse:
		return vertical, true
	default:
		return vertical, false
	}
}
