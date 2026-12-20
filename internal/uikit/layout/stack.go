package layout

import "github.com/SyntaxNyah/AsyncAO/internal/uikit/style"

func (c *context) layoutStack(index int32, content Rect, definiteH bool, block bool) stackResult {
	b := &c.tree.Boxes[index]
	mainAxis := vertical
	reverse := false
	wrap := false
	growing, shrinking := false, false
	justify := style.JustifyStart
	containerAlign := style.AlignStretch
	if !block {
		mainAxis, reverse = flexAxis(b.Style.Flex.Direction)
		wrap = b.Style.Flex.Wrap != style.FlexNoWrap
		growing, shrinking = true, true
		justify = b.Style.Flex.Justify
		containerAlign = b.Style.Flex.Align
	}
	crossAxis := mainAxis.other()
	mainDefinite := mainAxis == horizontal || definiteH
	crossDefinite := crossAxis == horizontal || definiteH
	innerMain := mainAxis.size(content)
	innerCross := crossAxis.size(content)
	mainGap := float32(0)
	crossGap := float32(0)
	if !block {
		mainGap = c.flexGap(b.Style, mainAxis, content, definiteH)
		crossGap = c.flexGap(b.Style, crossAxis, content, definiteH)
	}
	origin := content
	if b.Style.Overflow != style.OverflowVisible {
		offset := c.offset(index)
		origin.X -= offset.X
		origin.Y -= offset.Y
	}
	childContaining := content
	childContaining.X = origin.X
	childContaining.Y = origin.Y
	scratch := &b.scratch
	scratch.items = scratch.items[:0]
	scratch.lines = scratch.lines[:0]
	for _, kid := range b.Kids {
		kidBox := &c.tree.Boxes[kid]
		c.notePosition(kidBox)
		kidBox.scratch.staticPos = Point{X: origin.X, Y: origin.Y}
		if !c.inFlow(kid) {
			continue
		}
		kidInsets := c.resolveInsets(kid, kidBox.Style, content)
		base, automatic := c.flexBase(kid, mainAxis, content, definiteH, block)
		minimum, maximum := c.flexLimits(kid, mainAxis, content, definiteH)
		align := effectiveAlign(kidBox.Style, containerAlign)
		if block {
			align = style.AlignStretch
		}
		item := flexItem{
			box: kid, base: base, size: base, minimum: minimum, maximum: maximum,
			margins: kidInsets.margin, mainMargins: kidInsets.margins(mainAxis),
			align: align, mainAuto: automatic,
			crossAuto: c.dimensionAuto(kidBox.Style, crossAxis, content, definiteH),
		}
		scratch.items = append(scratch.items, item)
	}
	lineStart := 0
	lineSize := float32(0)
	for index := range scratch.items {
		item := &scratch.items[index]
		outer := item.base + item.mainMargins
		if wrap && mainDefinite && index > lineStart && lineSize+mainGap+outer > innerMain {
			scratch.lines = append(scratch.lines, flexLine{first: lineStart, count: index - lineStart})
			lineStart = index
			lineSize = 0
		}
		if index > lineStart {
			lineSize += mainGap
		}
		lineSize += outer
	}
	if len(scratch.items) > 0 {
		scratch.lines = append(scratch.lines, flexLine{first: lineStart, count: len(scratch.items) - lineStart})
	}
	for lineIndex := range scratch.lines {
		line := &scratch.lines[lineIndex]
		items := scratch.items[line.first : line.first+line.count]
		c.resolveFlexLine(items, innerMain, mainGap, mainDefinite, growing, shrinking)
		singleLineCross := len(scratch.lines) == 1 && crossDefinite
		line.cross = 0
		if singleLineCross {
			line.cross = innerCross
		}
		for itemIndex := range items {
			item := &items[itemIndex]
			item.stretch = item.align == style.AlignStretch && item.crossAuto
			var crossSize *float32
			if singleLineCross && item.stretch {
				size := max(0, line.cross-crossMargins(item, crossAxis))
				crossSize = &size
			}
			f := frame{x: origin.X, y: origin.Y, containing: childContaining, definiteH: definiteH}
			c.layoutFlexItem(item, &f, mainAxis, crossAxis, mainDefinite, crossDefinite, crossSize)
			item.naturalCross = crossAxis.size(itemBox(c, item).Out)
			if !singleLineCross {
				line.cross = max(line.cross, item.naturalCross+crossMargins(item, crossAxis))
			}
		}
		for itemIndex := range items {
			item := &items[itemIndex]
			crossSize := item.naturalCross
			if item.stretch {
				crossSize = max(0, line.cross-crossMargins(item, crossAxis))
			}
			if item.crossAuto && (!singleLineCross || !item.stretch) {
				f := frame{x: origin.X, y: origin.Y, containing: childContaining, definiteH: definiteH}
				c.layoutFlexItem(item, &f, mainAxis, crossAxis, mainDefinite, crossDefinite, &crossSize)
			}
			out := itemBox(c, item).Out
			item.size = mainAxis.size(out)
			item.crossSize = crossAxis.size(out)
		}
		if !singleLineCross {
			line.cross = 0
			for itemIndex := range items {
				item := &items[itemIndex]
				line.cross = max(line.cross, item.crossSize+crossMargins(item, crossAxis))
			}
		}
	}
	return c.positionStack(b, scratch, origin, mainAxis, crossAxis, reverse, wrap, innerMain, innerCross,
		mainDefinite, crossDefinite, mainGap, crossGap, justify)
}

func (c *context) layoutFlexItem(item *flexItem, f *frame, mainAxis, crossAxis axis, mainDefinite, crossDefinite bool, crossSize *float32) {
	if !item.mainAuto || item.flexed {
		forceDimension(f, mainAxis, item.size, mainDefinite)
	}
	if crossSize != nil {
		definite := crossDefinite && (!item.crossAuto || item.stretch)
		forceDimension(f, crossAxis, *crossSize, definite)
	}
	c.layoutBox(item.box, *f)
}

func forceDimension(f *frame, along axis, value float32, definite bool) {
	if along == horizontal {
		f.forcedW = value
		f.hasForcedW = true
		return
	}
	f.forcedH = value
	f.hasForcedH = true
	f.forcedHDefinite = definite
}

func itemBox(c *context, item *flexItem) *Box { return &c.tree.Boxes[item.box] }

func crossMargins(item *flexItem, crossAxis axis) float32 {
	return item.margins[sideFor(crossAxis, true)] + item.margins[sideFor(crossAxis, false)]
}

func (c *context) dimensionAuto(s *style.Computed, along axis, containing Rect, definiteH bool) bool {
	length := s.Width
	base := containing.W
	definite := true
	if along == vertical {
		length = s.Height
		base = containing.H
		definite = definiteH
	}
	_, ok := c.resolveLength(length, base, containing, definite, s.Font)
	return !ok
}

func (c *context) flexGap(s *style.Computed, along axis, containing Rect, definiteH bool) float32 {
	length := s.Flex.Gap[0]
	base := containing.H
	definite := definiteH
	if along == horizontal {
		length = s.Flex.Gap[1]
		base = containing.W
		definite = true
	}
	gap, ok := c.resolveLength(length, base, containing, definite, s.Font)
	if !ok {
		return 0
	}
	return gap
}

func (c *context) positionStack(b *Box, scratch *boxScratch, origin Rect, mainAxis, crossAxis axis,
	reverse, wrapReverse bool, innerMain, innerCross float32, mainDefinite, crossDefinite bool,
	mainGap, crossGap float32, justify style.JustifyContent) stackResult {
	totalCross := float32(0)
	maxMain := float32(0)
	for lineIndex := range scratch.lines {
		line := &scratch.lines[lineIndex]
		if lineIndex > 0 {
			totalCross += crossGap
		}
		totalCross += line.cross
		lineMain := lineSize(scratch.items[line.first:line.first+line.count], mainGap)
		maxMain = max(maxMain, lineMain)
	}
	logicalCross := float32(0)
	crossRange := innerCross
	if !crossDefinite {
		crossRange = totalCross
	}
	for lineIndex := range scratch.lines {
		line := &scratch.lines[lineIndex]
		items := scratch.items[line.first : line.first+line.count]
		lineMain := lineSize(items, mainGap)
		free := float32(0)
		if mainDefinite {
			free = innerMain - lineMain
		}
		initial, extra := justifySpace(justify, free, len(items))
		logicalMain := initial
		actualLineCross := logicalCross
		if wrapReverse && b.Style.Flex.Wrap == style.FlexWrapReverse {
			actualLineCross = crossRange - logicalCross - line.cross
		}
		for itemIndex := range items {
			item := &items[itemIndex]
			before := sideFor(mainAxis, true)
			after := sideFor(mainAxis, false)
			if reverse {
				before, after = after, before
			}
			logicalBorder := logicalMain + item.margins[before]
			actualMain := logicalBorder
			if reverse {
				mainRange := innerMain
				if !mainDefinite {
					mainRange = lineMain
				}
				actualMain = mainRange - logicalBorder - item.size
			}
			outerCross := item.crossSize + crossMargins(item, crossAxis)
			crossOffset := alignOffset(item.align, line.cross, outerCross)
			crossBefore := sideFor(crossAxis, true)
			logicalItemCross := actualLineCross + crossOffset + item.margins[crossBefore]
			desiredMain := mainAxis.position(origin) + actualMain
			desiredCross := crossAxis.position(origin) + logicalItemCross
			out := itemBox(c, item).Out
			dx, dy := float32(0), float32(0)
			if mainAxis == horizontal {
				dx = desiredMain - out.X
				dy = desiredCross - out.Y
			} else {
				dx = desiredCross - out.X
				dy = desiredMain - out.Y
			}
			c.offsetBox(item.box, dx, dy)
			logicalMain += item.margins[before] + item.size + item.margins[after] + mainGap + extra
		}
		logicalCross += line.cross + crossGap
	}
	result := stackResult{}
	if mainAxis == horizontal {
		result.width = maxMain
		result.height = totalCross
	} else {
		result.width = totalCross
		result.height = maxMain
	}
	return result
}

func lineSize(items []flexItem, gap float32) float32 {
	size := gap * float32(max(0, len(items)-1))
	for index := range items {
		size += items[index].size + items[index].mainMargins
	}
	return size
}

func justifySpace(justify style.JustifyContent, free float32, count int) (float32, float32) {
	if count == 0 {
		return 0, 0
	}
	switch justify {
	case style.JustifyCenter:
		return free / 2, 0
	case style.JustifyEnd:
		return free, 0
	case style.JustifySpaceBetween:
		if count > 1 {
			return 0, free / float32(count-1)
		}
	case style.JustifySpaceAround:
		extra := free / float32(count)
		return extra / 2, extra
	case style.JustifySpaceEvenly:
		extra := free / float32(count+1)
		return extra, extra
	default:
	}
	return 0, 0
}

func alignOffset(align style.AlignItems, lineCross, outerCross float32) float32 {
	switch align {
	case style.AlignCenter:
		return (lineCross - outerCross) / 2
	case style.AlignEnd:
		return lineCross - outerCross
	default:
		return 0
	}
}
