package layout

import (
	"math"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

type flexItem struct {
	box          int32
	base         float32
	size         float32
	naturalCross float32
	crossSize    float32
	minimum      float32
	maximum      float32
	margins      [boxSides]float32
	mainMargins  float32
	align        style.AlignItems
	mainAuto     bool
	crossAuto    bool
	flexed       bool
	frozen       bool
	stretch      bool
}

type flexLine struct {
	first int
	count int
	cross float32
}

func (c *context) resolveFlexLine(items []flexItem, innerMain, gap float32, definite bool, growing bool, shrinking bool) {
	for index := range items {
		item := &items[index]
		item.size = item.base
		item.frozen = false
		item.flexed = false
	}
	if !definite {
		return
	}
	for round := 0; round < len(items); round++ {
		free := innerMain
		factors := float32(0)
		for index := range items {
			item := &items[index]
			free -= item.mainMargins
			if item.frozen {
				free -= item.size
			} else {
				free -= item.base
			}
		}
		free -= gap * float32(max(0, len(items)-1))
		if free == 0 {
			break
		}
		grow := free > 0 && growing
		shrink := free < 0 && shrinking
		if !grow && !shrink {
			break
		}
		for index := range items {
			item := &items[index]
			if item.frozen {
				continue
			}
			factor := c.flexFactor(item, grow)
			if factor > 0 {
				factors += factor
			}
		}
		if factors == 0 {
			break
		}
		clamped := false
		for index := range items {
			item := &items[index]
			if item.frozen {
				continue
			}
			factor := c.flexFactor(item, grow)
			if factor == 0 {
				item.frozen = true
				continue
			}
			target := item.base + free*factor/factors
			bounded := min(item.maximum, max(item.minimum, target))
			if bounded != target {
				item.size = bounded
				item.frozen = true
				item.flexed = bounded != item.base
				clamped = true
			}
		}
		if clamped {
			continue
		}
		for index := range items {
			item := &items[index]
			if item.frozen {
				continue
			}
			factor := c.flexFactor(item, grow)
			item.size = item.base + free*factor/factors
			item.flexed = item.size != item.base
			item.frozen = true
		}
		break
	}
	for index := range items {
		item := &items[index]
		if !item.frozen {
			item.size = item.base
			item.frozen = true
		}
	}
}

func (c *context) flexFactor(item *flexItem, grow bool) float32 {
	b := &c.tree.Boxes[item.box]
	if grow {
		return max(0, b.Style.Flex.Grow)
	}
	return max(0, b.Style.Flex.Shrink) * item.base
}

func (c *context) flexBase(index int32, mainAxis axis, containing Rect, definiteH bool, block bool) (base float32, automatic bool) {
	b := &c.tree.Boxes[index]
	s := b.Style
	length := s.Width
	minimum, maximum := s.MinW, s.MaxW
	if mainAxis == vertical {
		length = s.Height
		minimum, maximum = s.MinH, s.MaxH
	}
	basis := length
	if !block && s.Flex.Basis.Unit != style.Auto {
		basis = s.Flex.Basis
	}
	baseAxis := containing.W
	definite := true
	if mainAxis == vertical {
		baseAxis = containing.H
		definite = definiteH
	}
	if value, ok := c.resolveLength(basis, baseAxis, containing, definite, s.Font.Size); ok {
		base = value
	} else {
		base = c.intrinsic(index, mainAxis, false)
		automatic = true
	}
	base = c.clampDimensionValue(minimum, maximum, mainAxis, base, containing, definiteH, s.Font.Size)
	return base, automatic
}

func (c *context) flexLimits(index int32, mainAxis axis, containing Rect, definiteH bool) (float32, float32) {
	b := &c.tree.Boxes[index]
	minimumLength, maximumLength := b.Style.MinW, b.Style.MaxW
	base := containing.W
	definite := true
	if mainAxis == vertical {
		minimumLength, maximumLength = b.Style.MinH, b.Style.MaxH
		base = containing.H
		definite = definiteH
	}
	minimum := float32(0)
	if value, ok := c.resolveLength(minimumLength, base, containing, definite, b.Style.Font.Size); ok {
		minimum = value
	}
	maximum := float32(math.Inf(1))
	if value, ok := c.resolveLength(maximumLength, base, containing, definite, b.Style.Font.Size); ok {
		maximum = value
	}
	return minimum, maximum
}

func effectiveAlign(s *style.Computed, container style.AlignItems) style.AlignItems {
	if s.Flex.AlignSelf != style.AlignAuto {
		return s.Flex.AlignSelf
	}
	return container
}
