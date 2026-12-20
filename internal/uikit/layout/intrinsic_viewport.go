package layout

import "github.com/SyntaxNyah/AsyncAO/internal/uikit/style"

func lengthUsesViewport(length style.Length) bool {
	if length.Calc != nil {
		return lengthUsesViewport(length.Calc.Left) || lengthUsesViewport(length.Calc.Right) || lengthUsesViewport(length.Calc.Third)
	}
	switch length.Unit {
	case style.Vw, style.Vh, style.Cqw, style.Cqh:
		return true
	default:
		return false
	}
}

func trackUsesViewport(track style.Track) bool {
	return lengthUsesViewport(track.Min) || lengthUsesViewport(track.Max)
}

func computedUsesViewport(s *style.Computed) bool {
	if s == nil {
		return false
	}
	lengths := [...]style.Length{
		s.Width, s.Height, s.MinW, s.MinH, s.MaxW, s.MaxH, s.LineHeight,
		s.Flex.Basis, s.Flex.Gap[0], s.Flex.Gap[1],
		s.Grid.AutoRows, s.Grid.AutoColumns, s.Grid.Gap[0], s.Grid.Gap[1],
	}
	for _, length := range lengths {
		if lengthUsesViewport(length) {
			return true
		}
	}
	for _, sides := range [][boxSides]style.Length{s.Margin, s.Padding, s.Border, s.Inset} {
		for _, length := range sides {
			if lengthUsesViewport(length) {
				return true
			}
		}
	}
	for _, track := range s.Grid.Columns {
		if trackUsesViewport(track) {
			return true
		}
	}
	for _, track := range s.Grid.Rows {
		if trackUsesViewport(track) {
			return true
		}
	}
	return false
}

func (c *context) viewportDependentIntrinsic(index int32) bool {
	b := &c.tree.Boxes[index]
	scratch := &b.scratch
	revision := sizeRevision(b)
	if revision != 0 && scratch.intrinsicDependentValid && scratch.intrinsicDependentRevision == revision {
		return scratch.intrinsicDependent
	}
	if revision == 0 && scratch.intrinsicDependentValid && scratch.intrinsicDependentGeneration == c.generation {
		return scratch.intrinsicDependent
	}
	dependent := computedUsesViewport(b.Style)
	for _, kid := range b.Kids {
		if kid >= 0 && int(kid) < len(c.tree.Boxes) && c.viewportDependentIntrinsic(kid) {
			dependent = true
		}
	}
	scratch.intrinsicDependent = dependent
	scratch.intrinsicDependentValid = true
	if revision != 0 {
		scratch.intrinsicDependentRevision = revision
	} else {
		scratch.intrinsicDependentGeneration = c.generation
	}
	return dependent
}
