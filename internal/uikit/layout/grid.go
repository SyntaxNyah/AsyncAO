package layout

import "github.com/SyntaxNyah/AsyncAO/internal/uikit/style"

const (
	gridLineTokens          = 3
	gridAreaRowEndTokens    = 5
	gridAreaColumnEndTokens = 7
)

type gridTrack struct {
	source     style.Track
	base       float32
	size       float32
	offset     float32
	fr         float32
	fixed      bool
	maxContent bool
	autoFit    bool
	frozen     bool
}

type gridItem struct {
	box              int32
	row, col         int32
	rowSpan, colSpan int32
	rowAuto, colAuto bool
	margins          [boxSides]float32
}

type gridArea struct {
	name             string
	row, col         int32
	rowSpan, colSpan int32
}

type gridPosition struct {
	row, col int32
}

func (c *context) layoutGrid(index int32, content Rect, definiteH bool) stackResult {
	b := &c.tree.Boxes[index]
	origin := content
	if hasScrollOffset(b.Style) {
		offset := c.offset(index)
		origin.X -= offset.X
		origin.Y -= offset.Y
	}
	childContaining := content
	childContaining.X = origin.X
	childContaining.Y = origin.Y
	columnGap := c.flexGap(b.Style, horizontal, content, definiteH)
	rowGap := c.flexGap(b.Style, vertical, content, definiteH)
	scratch := &b.scratch
	scratch.columns = c.expandTracks(scratch.columns[:0], b.Style.Grid.Columns, horizontal, content, definiteH, columnGap, b.Style.Font)
	scratch.rows = c.expandTracks(scratch.rows[:0], b.Style.Grid.Rows, vertical, content, definiteH, rowGap, b.Style.Font)
	parseAreas(b.Style.Grid.Areas, scratch)
	scratch.gridItems = scratch.gridItems[:0]
	scratch.blockers = scratch.blockers[:0]
	for _, kid := range b.Kids {
		kidBox := &c.tree.Boxes[kid]
		c.notePosition(kidBox)
		kidBox.scratch.staticPos = Point{X: origin.X, Y: origin.Y}
		if !c.inFlow(kid) {
			continue
		}
		item := gridItem{box: kid, rowSpan: 1, colSpan: 1, rowAuto: true, colAuto: true}
		item.margins = c.resolveInsets(kid, kidBox.Style, content).margin
		placeGridItem(kidBox.Style, &item, scratch.areas)
		scratch.gridItems = append(scratch.gridItems, item)
	}
	columnCount := int32(len(scratch.columns))
	for _, area := range scratch.areas {
		columnCount = max(columnCount, area.col+area.colSpan)
	}
	if columnCount == 0 {
		columnCount = 1
	}
	for int32(len(scratch.columns)) < columnCount {
		scratch.columns = append(scratch.columns, implicitTrack(b.Style.Grid.AutoColumns))
	}
	autoPlaceGridItems(scratch, columnCount)
	rowCount := int32(len(scratch.rows))
	for _, item := range scratch.gridItems {
		rowCount = max(rowCount, item.row+item.rowSpan)
	}
	if rowCount == 0 && len(scratch.gridItems) > 0 {
		rowCount = 1
	}
	for int32(len(scratch.rows)) < rowCount {
		scratch.rows = append(scratch.rows, implicitTrack(b.Style.Grid.AutoRows))
	}
	c.sizeGridTracks(scratch.columns, scratch.gridItems, horizontal, content, definiteH, columnGap, b.Style.Font)
	c.measureGridRows(scratch, origin, childContaining, definiteH, columnGap)
	c.sizeGridTracks(scratch.rows, scratch.gridItems, vertical, content, definiteH, rowGap, b.Style.Font)
	return c.positionGridItems(scratch, origin, childContaining, definiteH, columnGap, rowGap, b.Style.Flex.Align)
}

func (c *context) expandTracks(dst []gridTrack, tracks []style.Track, along axis, containing Rect, definiteH bool, gap float32, font style.FontKey) []gridTrack {
	inner := along.size(containing)
	for _, track := range tracks {
		count := int32(1)
		switch track.Repeat {
		case style.RepeatCount:
			count = track.Count
		case style.RepeatAutoFill, style.RepeatAutoFit:
			minimum, ok := c.resolveLength(track.Min, inner, containing, along == horizontal || definiteH, font)
			count = 1
			if ok && minimum > 0 {
				count = int32((inner + gap) / (minimum + gap))
				count = max(1, count)
			}
		}
		for repeat := int32(0); repeat < count && len(dst) < maxGridTracks; repeat++ {
			dst = append(dst, gridTrack{source: track, autoFit: track.Repeat == style.RepeatAutoFit})
		}
	}
	return dst
}

func implicitTrack(length style.Length) gridTrack {
	track := style.Track{Min: length, Max: length, Count: 1}
	if length.Unit == style.Fr {
		track.Min = style.Length{Unit: style.Auto}
	}
	return gridTrack{source: track}
}

func parseAreas(values []style.Value, scratch *boxScratch) {
	scratch.areas = scratch.areas[:0]
	for row, value := range values {
		if value.Kind != style.ValueString {
			continue
		}
		text := value.Text
		col := int32(0)
		for pos := 0; pos < len(text); {
			for pos < len(text) && isTextSpace(text[pos]) {
				pos++
			}
			start := pos
			for pos < len(text) && !isTextSpace(text[pos]) {
				pos++
			}
			if start == pos {
				continue
			}
			name := text[start:pos]
			if name == "." {
				col++
				continue
			}
			found := -1
			for index := range scratch.areas {
				if scratch.areas[index].name == name {
					found = index
					break
				}
			}
			if found < 0 {
				scratch.areas = append(scratch.areas, gridArea{name: name, row: int32(row), col: col, rowSpan: 1, colSpan: 1})
			} else {
				area := &scratch.areas[found]
				area.rowSpan = max(area.rowSpan, int32(row)-area.row+1)
				area.colSpan = max(area.colSpan, col-area.col+1)
			}
			col++
		}
	}
}

func placeGridItem(s *style.Computed, item *gridItem, areas []gridArea) {
	if len(s.Grid.Area) == 1 && s.Grid.Area[0].Kind == style.ValueKeyword {
		name := s.Grid.Area[0].Text
		for _, area := range areas {
			if area.name == name {
				item.row, item.col = area.row, area.col
				item.rowSpan, item.colSpan = area.rowSpan, area.colSpan
				item.rowAuto, item.colAuto = false, false
				return
			}
		}
	}
	if len(s.Grid.Area) > 0 {
		item.row, item.rowSpan, item.rowAuto = gridLineValues(s.Grid.Area[0:1])
	}
	if len(s.Grid.Area) >= gridLineTokens {
		item.col, item.colSpan, item.colAuto = gridLineValues(s.Grid.Area[2:3])
	}
	if len(s.Grid.Area) >= gridAreaRowEndTokens {
		item.row, item.rowSpan, item.rowAuto = gridLine(s.Grid.Area[0:1], s.Grid.Area[4:5])
	}
	if len(s.Grid.Area) >= gridAreaColumnEndTokens {
		item.col, item.colSpan, item.colAuto = gridLine(s.Grid.Area[2:3], s.Grid.Area[6:7])
	}
	if len(s.Grid.Row) > 0 {
		item.row, item.rowSpan, item.rowAuto = gridLineValues(s.Grid.Row)
	}
	if len(s.Grid.Column) > 0 {
		item.col, item.colSpan, item.colAuto = gridLineValues(s.Grid.Column)
	}
	if s.Grid.ColumnSpanAll {
		item.col = 0
		item.colSpan = maxGridTracks
		item.colAuto = false
		item.rowAuto = true
	}
}

func gridLineValues(values []style.Value) (int32, int32, bool) {
	if len(values) == 0 {
		return 0, 1, true
	}
	var end []style.Value
	if len(values) >= gridLineTokens {
		end = values[2:3]
	}
	return gridLine(values[0:1], end)
}

func gridLine(startValues, endValues []style.Value) (int32, int32, bool) {
	start, ok := gridNumber(startValues[0])
	if !ok {
		return 0, 1, true
	}
	span := int32(1)
	if len(endValues) > 0 {
		if end, ok := gridNumber(endValues[0]); ok {
			span = max(1, end-start)
		}
	}
	return start - 1, span, false
}

func gridNumber(value style.Value) (int32, bool) {
	if value.Kind != style.ValueNumber {
		return 0, false
	}
	return int32(value.Number), true
}

func autoPlaceGridItems(scratch *boxScratch, columnCount int32) {
	for itemIndex := range scratch.gridItems {
		item := &scratch.gridItems[itemIndex]
		if !item.rowAuto && !item.colAuto {
			scratch.blockers = append(scratch.blockers, int32(itemIndex))
		}
	}
	cursor := gridPosition{}
	for itemIndex := range scratch.gridItems {
		item := &scratch.gridItems[itemIndex]
		if !item.rowAuto && !item.colAuto {
			continue
		}
		item.colSpan = max(1, min(item.colSpan, columnCount))
		item.rowSpan = max(1, item.rowSpan)
		pos := cursor
		if !item.rowAuto {
			pos.row = item.row
			pos.col = 0
		}
		if !item.colAuto {
			pos.col = item.col
		}
		for {
			if pos.col+item.colSpan > columnCount {
				pos.row++
				pos.col = 0
				continue
			}
			if !gridOverlap(pos, item.rowSpan, item.colSpan, scratch) {
				break
			}
			pos.col++
		}
		item.row, item.col = pos.row, pos.col
		item.rowAuto, item.colAuto = false, false
		if item.rowSpan > 1 || item.colSpan > 1 {
			scratch.blockers = append(scratch.blockers, int32(itemIndex))
		}
		cursor = pos
		cursor.col += item.colSpan
		if cursor.col >= columnCount {
			cursor.row = pos.row + item.rowSpan
			cursor.col = 0
		}
	}
}

func gridOverlap(pos gridPosition, rowSpan, colSpan int32, scratch *boxScratch) bool {
	for _, blockerIndex := range scratch.blockers {
		blocker := scratch.gridItems[blockerIndex]
		if pos.row < blocker.row+blocker.rowSpan && pos.row+rowSpan > blocker.row &&
			pos.col < blocker.col+blocker.colSpan && pos.col+colSpan > blocker.col {
			return true
		}
	}
	return false
}

func (c *context) measureGridRows(scratch *boxScratch, origin, containing Rect, definiteH bool, columnGap float32) {
	for itemIndex := range scratch.gridItems {
		item := &scratch.gridItems[itemIndex]
		width := gridAreaSize(scratch.columns, item.col, item.colSpan, columnGap) - item.margins[leftSide] - item.margins[rightSide]
		f := frame{x: origin.X, y: origin.Y, containing: containing, definiteH: definiteH, forcedW: max(0, width), hasForcedW: true}
		c.layoutBox(item.box, f)
	}
}

func (c *context) positionGridItems(scratch *boxScratch, origin, containing Rect, definiteH bool, columnGap, rowGap float32, containerAlign style.AlignItems) stackResult {
	offsetTracks(scratch.columns, columnGap)
	offsetTracks(scratch.rows, rowGap)
	for itemIndex := range scratch.gridItems {
		item := &scratch.gridItems[itemIndex]
		child := &c.tree.Boxes[item.box]
		area := Rect{
			X: origin.X + trackOffset(scratch.columns, item.col),
			Y: origin.Y + trackOffset(scratch.rows, item.row),
			W: gridAreaSize(scratch.columns, item.col, item.colSpan, columnGap),
			H: gridAreaSize(scratch.rows, item.row, item.rowSpan, rowGap),
		}
		align := effectiveAlign(child.Style, containerAlign)
		f := frame{x: area.X + item.margins[leftSide], y: area.Y + item.margins[topSide], containing: area, definiteH: definiteH}
		if c.dimensionAuto(child.Style, horizontal, area, definiteH) {
			f.forcedW = max(0, area.W-item.margins[leftSide]-item.margins[rightSide])
			f.hasForcedW = true
		}
		stretchH := align == style.AlignStretch && c.dimensionAuto(child.Style, vertical, area, definiteH)
		if stretchH {
			f.forcedH = max(0, area.H-item.margins[topSide]-item.margins[bottomSide])
			f.hasForcedH = true
			f.forcedHDefinite = definiteH
		}
		c.layoutBox(item.box, f)
		if !stretchH {
			outerH := child.Out.H + item.margins[topSide] + item.margins[bottomSide]
			desiredY := f.y + alignOffset(align, area.H, outerH)
			c.offsetBox(item.box, 0, desiredY-child.Out.Y)
		}
	}
	return stackResult{width: trackOffset(scratch.columns, int32(len(scratch.columns))), height: trackOffset(scratch.rows, int32(len(scratch.rows)))}
}

func offsetTracks(tracks []gridTrack, gap float32) {
	offset := float32(0)
	for index := range tracks {
		tracks[index].offset = offset
		offset += tracks[index].size + gap
	}
}

func trackOffset(tracks []gridTrack, end int32) float32 {
	if end <= 0 || len(tracks) == 0 {
		return 0
	}
	if int(end) >= len(tracks) {
		last := tracks[len(tracks)-1]
		return last.offset + last.size
	}
	return tracks[end].offset
}

func gridAreaSize(tracks []gridTrack, start, span int32, gap float32) float32 {
	if span <= 0 || int(start) >= len(tracks) {
		return 0
	}
	end := min(int32(len(tracks)), start+span)
	size := gap * float32(end-start-1)
	for index := start; index < end; index++ {
		size += tracks[index].size
	}
	return size
}
