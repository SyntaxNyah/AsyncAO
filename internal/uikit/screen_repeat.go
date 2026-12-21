package uikit

import (
	"math"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	visibleRowMargin      = 2
	maxRepeatLayoutPasses = 3
	captureDigitCap       = 20
)

type repeatState struct {
	template *screenNode
	parent   *instanceNode
	scroll   *instanceNode
	source   RowSource
	rows     []repeatRow
	top      *instanceNode
	bottom   *instanceNode
	virtual  bool
	rebuild  bool
	grid     bool
	columns  int
	pitch    float32
	gap      float32
	viewH    float32
	scrollY  float32
	start    int
	end      int
	capacity int
}

type repeatRow struct {
	scope       *rowContext
	roots       []*instanceNode
	nodes       []*instanceNode
	values      []Value
	valuesValid bool
}

type repeatSpacer struct {
	repeat *repeatState
	top    bool
	rows   int
}

type repeatHint struct {
	virtual  bool
	grid     bool
	columns  int
	pitch    float32
	gap      float32
	viewH    float32
	scrollY  float32
	scrollID WidgetID
	capacity int
}

type repeatWindow struct {
	start, end          int
	topRows, bottomRows int
	capacity            int
}

func (r *repeatState) hint() repeatHint {
	h := repeatHint{
		virtual: r.virtual, grid: r.grid, columns: r.columns, pitch: r.pitch, gap: r.gap,
		viewH: r.viewH, scrollY: r.scrollY, capacity: r.capacity,
	}
	if r.scroll != nil {
		h.scrollID = r.scroll.capture
	}
	return h
}

func (s *ScreenInstance) buildRepeat(template *screenNode, parent *instanceNode, outer *rowContext) []*instanceNode {
	if template.repeat.list < 0 || template.repeat.list >= len(s.bindings.list) {
		return nil
	}
	binding := &s.bindings.list[template.repeat.list]
	if binding.rows == nil {
		return nil
	}
	r := &repeatState{template: template, parent: parent, source: binding.rows}
	s.repeats = append(s.repeats, r)
	h, virtual := s.repeatHints[template.index]
	r.virtual = virtual && h.virtual
	r.grid, r.columns, r.pitch, r.gap = h.grid, h.columns, h.pitch, h.gap
	r.viewH, r.scrollY, r.capacity = h.viewH, h.scrollY, h.capacity
	if r.virtual {
		r.scroll = repeatScrollByID(parent, h.scrollID)
		r.virtual = r.scroll != nil && r.columns > 0 && r.pitch > 0
	}
	count := binding.rows.Len()
	if !r.virtual {
		count = min(count, maxRepeatRowsLaidOut)
		for rowIndex := 0; rowIndex < count; rowIndex++ {
			row := s.buildRepeatRow(template, parent, outer, binding.rows, rowIndex)
			r.rows = append(r.rows, row)
		}
		r.start, r.end = 0, count
		return repeatRoots(r.rows)
	}
	window := makeRepeatWindow(h, count)
	r.start, r.end, r.capacity = window.start, window.end, max(h.capacity, window.capacity)
	r.top = s.buildRepeatSpacer(template, parent, outer, r, true, window.topRows)
	capacity := min(r.capacity, count)
	for index := 0; index < capacity; index++ {
		rowIndex := r.start + index
		if rowIndex >= r.end {
			rowIndex = -1
		}
		row := s.buildRepeatRow(template, parent, outer, binding.rows, rowIndex)
		r.rows = append(r.rows, row)
	}
	r.bottom = s.buildRepeatSpacer(template, parent, outer, r, false, window.bottomRows)
	return repeatRoots(r.rows)
}

func repeatRoots(rows []repeatRow) []*instanceNode {
	var roots []*instanceNode
	for _, row := range rows {
		roots = append(roots, row.roots...)
	}
	return roots
}

func (s *ScreenInstance) buildRepeatRow(template *screenNode, parent *instanceNode, outer *rowContext, source RowSource, rowIndex int) repeatRow {
	scope := &rowContext{parent: outer, alias: template.repeat.row, source: source, row: rowIndex}
	firstNode := len(s.nodes)
	var roots []*instanceNode
	for _, child := range template.children {
		roots = append(roots, s.buildNode(child, parent, scope)...)
	}
	row := repeatRow{
		scope: scope, roots: roots, nodes: s.nodes[firstNode:],
		values: make([]Value, len(s.bindings.fields[template.repeat.list])),
	}
	if rowIndex < 0 {
		for _, root := range roots {
			root.repeatHidden = true
		}
	}
	return row
}

func (s *ScreenInstance) buildRepeatSpacer(template *screenNode, parent *instanceNode, outer *rowContext, r *repeatState, top bool, rows int) *instanceNode {
	spacerTemplate := &screenNode{index: template.index, tag: "div"}
	nodes := s.buildNode(spacerTemplate, parent, outer)
	if len(nodes) == 0 {
		return nil
	}
	node := nodes[0]
	node.repeatSpacer = &repeatSpacer{repeat: r, top: top, rows: rows}
	node.repeatHidden = rows == 0
	if top {
		node.capture = node.capture.With("repeat-top")
	} else {
		node.capture = node.capture.With("repeat-bottom")
	}
	return node
}

func repeatScrollByID(node *instanceNode, id WidgetID) *instanceNode {
	for current := node; current != nil; current = current.parent {
		if current.capture == id {
			return current
		}
	}
	return nil
}

func repeatScroll(node *instanceNode) *instanceNode {
	for current := node; current != nil; current = current.parent {
		if current.computed.Overflow == style.OverflowScroll || current.computed.Overflow == style.OverflowAuto {
			return current
		}
	}
	return nil
}

func makeRepeatWindow(h repeatHint, count int) repeatWindow {
	if count <= 0 || h.columns <= 0 || h.pitch <= 0 {
		return repeatWindow{}
	}
	totalRows := int(math.Ceil(float64(count) / float64(h.columns)))
	firstRow := int(math.Floor(float64(h.scrollY)/float64(h.pitch))) - visibleRowMargin
	lastRow := int(math.Ceil((float64(h.scrollY)+float64(h.viewH))/float64(h.pitch))) + visibleRowMargin
	firstRow = min(max(firstRow, 0), totalRows)
	lastRow = min(max(lastRow, firstRow), totalRows)
	visibleRows := int(math.Ceil(float64(h.viewH) / float64(h.pitch)))
	capacity := (visibleRows + 2*visibleRowMargin + 1) * h.columns
	return repeatWindow{
		start: firstRow * h.columns, end: min(count, lastRow*h.columns),
		topRows: firstRow, bottomRows: totalRows - lastRow, capacity: capacity,
	}
}

func (s *ScreenInstance) virtualRepeatScrolls(node *instanceNode) bool {
	for _, r := range s.repeats {
		if r.virtual && r.scroll == node {
			return true
		}
	}
	return false
}

func (s *ScreenInstance) updateRepeatScrolls() {
	for _, r := range s.repeats {
		if !r.virtual || r.scroll == nil || r.scroll.box < 0 || int(r.scroll.box) >= len(s.scroll) {
			continue
		}
		box := &s.tree.Boxes[r.scroll.box]
		scrollY := s.scroll[r.scroll.box].Y
		if scrollY == r.scrollY && box.Content.H == r.viewH {
			continue
		}
		h := r.hint()
		h.scrollY, h.viewH = scrollY, box.Content.H
		window := makeRepeatWindow(h, r.source.Len())
		r.scrollY, r.viewH = scrollY, box.Content.H
		if window.end-window.start > len(r.rows) {
			r.capacity = window.capacity
			r.rebuild = true
			continue
		}
		s.applyRepeatWindow(r, window)
	}
}

func (s *ScreenInstance) refreshRepeatRows() {
	for _, repeat := range s.repeats {
		for index := range repeat.rows {
			row := &repeat.rows[index]
			if row.scope.row < 0 {
				row.valuesValid = false
				continue
			}
			wasValid := row.valuesValid
			changed := false
			for field := range row.values {
				value := row.scope.source.Value(row.scope.row, Field(field))
				if wasValid && value != row.values[field] {
					changed = true
				}
				row.values[field] = value
			}
			row.valuesValid = true
			if !wasValid || !changed {
				continue
			}
			for _, node := range row.nodes {
				s.markNodeDirty(node, false)
			}
		}
	}
}

func (s *ScreenInstance) applyRepeatWindow(r *repeatState, window repeatWindow) {
	if window.start == r.start && window.end == r.end {
		return
	}
	needed := window.end - window.start
	if needed > len(r.rows) {
		r.capacity = window.capacity
		r.rebuild = true
		return
	}
	for index := range r.rows {
		row := &r.rows[index]
		rowIndex := window.start + index
		hidden := index >= needed
		if hidden {
			rowIndex = -1
		}
		row.scope.row = rowIndex
		row.valuesValid = false
		for _, node := range row.nodes {
			node.capture = appendRepeatCapture(node.baseCapture, node.row)
			s.markNodeDirty(node, true)
		}
		for _, root := range row.roots {
			root.repeatHidden = hidden
		}
	}
	r.start, r.end = window.start, window.end
	s.setRepeatSpacer(r.top, window.topRows)
	s.setRepeatSpacer(r.bottom, window.bottomRows)
}

func (s *ScreenInstance) setRepeatSpacer(node *instanceNode, rows int) {
	if node == nil || node.repeatSpacer == nil {
		return
	}
	node.repeatSpacer.rows = rows
	node.repeatHidden = rows == 0
	s.markNodeDirty(node, true)
}

func appendRepeatCapture(id WidgetID, row *rowContext) WidgetID {
	for current := row; current != nil; current = current.parent {
		id = appendCaptureRow(id, current.row)
	}
	return id
}

func appendCaptureRow(id WidgetID, row int) WidgetID {
	id ^= WidgetID('/')
	id *= idPrime
	if row == 0 {
		id ^= WidgetID('0')
		return id * idPrime
	}
	var digits [captureDigitCap]byte
	count := 0
	for value := row; value > 0 && count < len(digits); value /= decimalBase {
		digits[count] = byte(value%decimalBase) + '0'
		count++
	}
	for index := count - 1; index >= 0; index-- {
		id ^= WidgetID(digits[index])
		id *= idPrime
	}
	return id
}

func (s *ScreenInstance) updateRepeatsAfterLayout() bool {
	changed := false
	rebuild := false
	for _, r := range s.repeats {
		if s.measureRepeat(r) {
			changed = true
		}
		rebuild = rebuild || r.rebuild
	}
	if rebuild {
		s.buildInstanceTree()
		s.boxesNeeded = true
		return true
	}
	return changed
}

func (s *ScreenInstance) measureRepeat(r *repeatState) bool {
	if len(r.rows) == 0 || len(r.rows[0].roots) == 0 {
		return false
	}
	scroll := repeatScroll(r.parent)
	body := r.rows[0].roots[0]
	if scroll == nil || body.box < 0 || r.parent == nil || r.parent.box < 0 || !s.fixedRepeatBody(body) {
		return false
	}
	columns, pitch, gap, grid, ok := layout.RepeatRowMetrics(&s.tree, r.parent.box, body.box)
	if !ok || scroll.box < 0 || int(scroll.box) >= len(s.scroll) {
		return false
	}
	h := r.hint()
	h.grid, h.columns, h.pitch, h.gap = grid, columns, pitch, gap
	h.scrollID = scroll.capture
	h.scrollY = s.scroll[scroll.box].Y
	h.viewH = s.tree.Boxes[scroll.box].Content.H
	window := makeRepeatWindow(h, r.source.Len())
	if !r.virtual {
		if window.end-window.start >= len(r.rows) && r.source.Len() <= len(r.rows) {
			return false
		}
		r.virtual, r.rebuild = true, true
		r.scroll, r.grid, r.columns, r.pitch, r.gap = scroll, grid, columns, pitch, gap
		r.viewH, r.scrollY, r.capacity = h.viewH, h.scrollY, window.capacity
		return true
	}
	metricsChanged := r.scroll != scroll || r.grid != grid || r.columns != columns || r.pitch != pitch || r.gap != gap || r.viewH != h.viewH
	r.scroll, r.grid, r.columns, r.pitch, r.gap = scroll, grid, columns, pitch, gap
	r.scrollY, r.viewH = h.scrollY, h.viewH
	if metricsChanged || window.end-window.start > len(r.rows) {
		r.capacity = max(r.capacity, window.capacity)
		r.rebuild = true
		return true
	}
	before := r.start != window.start || r.end != window.end
	s.applyRepeatWindow(r, window)
	return before
}

func (s *ScreenInstance) fixedRepeatBody(node *instanceNode) bool {
	if node.computed.Display == style.DisplayNone || node.box < 0 || int(node.box) >= len(s.tree.Boxes) {
		return false
	}
	return s.tree.Boxes[node.box].Out.H > 0 && (node.computed.Height.Unit == style.Px || node.computed.AspectRatio > 0)
}

func (s *ScreenInstance) resolveRepeatStyle(node *instanceNode) {
	if node.repeatHidden {
		node.computed.Display = style.DisplayNone
	}
	spacer := node.repeatSpacer
	if spacer == nil || spacer.rows == 0 {
		return
	}
	r := spacer.repeat
	height := float32(spacer.rows)*r.pitch - r.gap
	node.computed.Height = style.Length{Value: max(0, height), Unit: style.Px}
	node.computed.Flex.Grow = 0
	node.computed.Flex.Shrink = 0
	node.computed.MinH = style.Length{Unit: style.Auto}
	node.computed.MaxH = style.Length{Unit: style.Auto}
	if r.grid {
		node.computed.Grid.ColumnSpanAll = true
	}
}
