package uikit

import (
	"strconv"
	"strings"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	defaultScreenFontSize = 16
	trueClassValue        = "true"
	falseClassValue       = "false"
)

// ScreenInstance is the game-thread state of one compiled screen.
type ScreenInstance struct {
	template     *ScreenTemplate
	bindings     *Bindings
	navigate     func(string)
	measurer     layout.TextMeasurer
	root         *instanceNode
	nodes        []*instanceNode
	bindingNodes [][]*instanceNode
	values       []Value
	nextValues   []Value
	validValues  []bool
	listVersions []uint64
	tree         layout.Tree
	paintNodes   []PaintNode
	draw         DrawList
	scroll       layout.Scroll
	boxIDs       []WidgetID
	boxNodes     []*instanceNode
	hitSkip      []int32
	hovered      []*instanceNode
	hoverScratch []*instanceNode
	pressedID    WidgetID
	viewport     layout.Rect
	initialized  bool
	layoutNeeded bool
}

type instanceNode struct {
	template     *screenNode
	parent       *instanceNode
	children     []*instanceNode
	info         style.NodeInfo
	computed     style.Computed
	vars         style.Vars
	candidates   []style.RuleID
	box          int32
	row          *rowContext
	capture      WidgetID
	state        style.State
	dirty        bool
	text         string
	image        string
	imageType    assets.AssetType
	element      GoElement
	attrs        ElementAttrs
	actionArgs   [][]Value
	textScratch  []byte
	imageScratch []byte
	attrScratch  [][]byte
}

type rowContext struct {
	parent *rowContext
	alias  uint32
	source RowSource
	row    int
}

// NewScreenInstance creates game-thread state from an immutable compiled screen. The TextMeasurer is required;
// ImageSource and FontSource remain Painter inputs.
func NewScreenInstance(template *ScreenTemplate, bindings *Bindings, navigate func(string), measurer layout.TextMeasurer) *ScreenInstance {
	if measurer == nil {
		panic("uikit: NewScreenInstance requires a TextMeasurer")
	}
	if bindings == nil && template != nil {
		bindings = template.bindings
	}
	if bindings == nil {
		bindings = &Bindings{byName: map[string]int{}}
	}
	instance := &ScreenInstance{template: template, bindings: bindings, navigate: navigate, measurer: measurer}
	if template == nil {
		return instance
	}
	count := len(bindings.list)
	instance.values = make([]Value, count)
	instance.nextValues = make([]Value, count)
	instance.validValues = make([]bool, count)
	instance.listVersions = make([]uint64, count)
	instance.bindingNodes = make([][]*instanceNode, count)
	return instance
}

// BeginFrame reads bound values, restyles and re-lays out changed nodes, and rebuilds the DrawList when needed.
func (s *ScreenInstance) BeginFrame(c *Ctx, viewport layout.Rect, now time.Time) {
	if s == nil || s.template == nil || s.template.root == nil || s.template.sheet == nil {
		return
	}
	_ = now
	if !s.initialized {
		s.viewport = viewport
		s.buildInstanceTree()
		s.readBindings(false)
		s.rememberListVersions()
		s.initialized = true
		s.markDirty(s.root)
	} else {
		if s.listsChanged() {
			s.buildInstanceTree()
			s.rememberListVersions()
		}
		s.readBindings(true)
		if s.viewport != viewport {
			s.viewport = viewport
			s.setWindowSize(viewport)
			s.markDirty(s.root)
		}
	}
	if s.layoutNeeded {
		s.resolveTree(c)
		s.rebuildBoxes()
		layout.Layout(&s.tree, viewport, s.measurer, s.scroll)
		s.clampScroll()
		s.layoutNeeded = false
		if !s.draw.Build(&s.tree, s.paintNodes) {
			s.draw.Ops = s.draw.Ops[:0]
		}
	}
}

// Paint draws the current DrawList through p.
func (s *ScreenInstance) Paint(p *Painter) {
	if s == nil || p == nil {
		return
	}
	p.Paint(&s.draw)
	s.armTooltip(p.ctx)
}

// RectForID returns the current logical rectangle of the element with id.
func (s *ScreenInstance) RectForID(id string) (sdl.Rect, bool) {
	if s == nil {
		return sdl.Rect{}, false
	}
	for _, node := range s.nodes {
		if node.template.id == id {
			return s.nodeRect(node), true
		}
	}
	return sdl.Rect{}, false
}

func (s *ScreenInstance) armTooltip(c *Ctx) {
	if c == nil || c.Input == nil || c.Tips == nil {
		return
	}
	for node := s.hitNode(s.pointer(c)); node != nil; node = node.parent {
		for _, attr := range node.info.Attrs {
			if attr.Name == "title" && attr.Value != "" {
				c.Tips.Tooltip(s.nodeRect(node), attr.Value)
				return
			}
		}
	}
}

func (s *ScreenInstance) buildInstanceTree() {
	oldScroll := make(map[WidgetID]layout.Point)
	for _, node := range s.nodes {
		if node.box >= 0 && int(node.box) < len(s.scroll) {
			oldScroll[node.capture] = s.scroll[node.box]
		}
	}
	s.nodes = s.nodes[:0]
	for index := range s.bindingNodes {
		s.bindingNodes[index] = s.bindingNodes[index][:0]
	}
	s.root = nil
	if s.template != nil && s.template.root != nil {
		roots := s.buildNode(s.template.root, nil, nil)
		if len(roots) > 0 {
			s.root = roots[0]
		}
	}
	s.registerBindingNodes()
	s.rebuildBoxes()
	s.scroll = s.scroll[:0]
	for range s.tree.Boxes {
		s.scroll = append(s.scroll, layout.Point{})
	}
	for index, id := range s.boxIDs {
		s.scroll[index] = oldScroll[id]
	}
	s.layoutNeeded = true
	s.markDirty(s.root)
}

func (s *ScreenInstance) buildNode(template *screenNode, parent *instanceNode, row *rowContext) []*instanceNode {
	if template == nil {
		return nil
	}
	if template.tag == fragmentTag {
		var nodes []*instanceNode
		for _, child := range template.children {
			nodes = append(nodes, s.buildNode(child, parent, row)...)
		}
		return nodes
	}
	if template.repeat != nil {
		if template.repeat.list < 0 || template.repeat.list >= len(s.bindings.list) {
			return nil
		}
		binding := &s.bindings.list[template.repeat.list]
		if binding.rows == nil {
			return nil
		}
		count := binding.rows.Len()
		if count > maxRepeatRowsLaidOut {
			count = maxRepeatRowsLaidOut
		}
		var nodes []*instanceNode
		for rowIndex := 0; rowIndex < count; rowIndex++ {
			rowScope := &rowContext{parent: row, alias: template.repeat.row, source: binding.rows, row: rowIndex}
			for _, child := range template.children {
				nodes = append(nodes, s.buildNode(child, parent, rowScope)...)
			}
		}
		return nodes
	}
	node := &instanceNode{template: template, parent: parent, row: row, box: noExpressionNode, capture: captureID(template.index, row)}
	node.info = style.NodeInfo{
		Tag: template.tag, ID: template.id, Classes: template.classes,
		Scope: template.scope, InlineScope: template.inlineScope, Root: parent == nil,
		WindowWidth: s.viewport.W, WindowHeight: s.viewport.H, RootFontSize: defaultScreenFontSize,
	}
	node.info.Attrs = append(node.info.Attrs, template.attrs...)
	if template.element != nil {
		node.element = template.element.spec.New()
		node.attrs.Values = make([]Value, len(template.element.spec.Attrs))
		node.attrs.Props = make([]style.Value, len(template.element.spec.Props))
	}
	node.actionArgs = make([][]Value, len(template.actions))
	node.attrScratch = make([][]byte, len(template.attrs))
	for index, action := range template.actions {
		node.actionArgs[index] = make([]Value, len(action.action.args))
	}
	s.nodes = append(s.nodes, node)
	if parent != nil {
		parent.children = append(parent.children, node)
	}
	for _, child := range template.children {
		s.buildNode(child, node, row)
	}
	linkSiblingInfo(node)
	return []*instanceNode{node}
}

func captureID(index int32, row *rowContext) WidgetID {
	var key strings.Builder
	key.WriteString(strconv.FormatInt(int64(index), decimalBase))
	for current := row; current != nil; current = current.parent {
		key.WriteByte('/')
		key.WriteString(strconv.Itoa(current.row))
	}
	return ID(key.String())
}

func linkSiblingInfo(parent *instanceNode) {
	var previous *instanceNode
	for _, child := range parent.children {
		if child.template.tag == "" {
			continue
		}
		child.info.Parent = &parent.info
		child.info.Prev = nil
		if previous != nil {
			previous.info.Next = &child.info
			child.info.Prev = &previous.info
		}
		previous = child
	}
}

func (s *ScreenInstance) registerBindingNodes() {
	for _, node := range s.nodes {
		template := node.template
		registerExpressionRefs(s.bindingNodes, template.text, node)
		registerExpressionRefs(s.bindingNodes, template.image, node)
		for _, attr := range template.boundAttrs {
			registerExpressionRefs(s.bindingNodes, attr.expression, node)
		}
		for _, variable := range template.inlineVars {
			registerExpressionRefs(s.bindingNodes, variable.expression, node)
		}
		for _, class := range template.dynamicClass {
			registerConditionRefs(s.bindingNodes, class.condition, node)
		}
		registerConditionRefs(s.bindingNodes, template.condition, node)
		registerConditionRefs(s.bindingNodes, template.disabled, node)
		for _, action := range template.actions {
			for _, arg := range action.action.args {
				if arg.binding {
					appendBindingNode(s.bindingNodes, arg.ref, node)
				}
			}
		}
		if template.element != nil {
			for _, expression := range template.element.attrs {
				registerExpressionRefs(s.bindingNodes, expression, node)
			}
		}
	}
}

func registerExpressionRefs(nodes [][]*instanceNode, expression valueExpression, node *instanceNode) {
	for _, part := range expression.parts {
		if part.binding {
			appendBindingNode(nodes, part.ref, node)
		}
	}
}

func registerConditionRefs(nodes [][]*instanceNode, condition compiledCondition, node *instanceNode) {
	for _, op := range condition.ops {
		if op.kind == conditionRef {
			appendBindingNode(nodes, op.ref, node)
		}
	}
}

func appendBindingNode(nodes [][]*instanceNode, ref valueRef, node *instanceNode) {
	if ref.row != 0 || ref.binding < 0 || ref.binding >= len(nodes) {
		return
	}
	nodes[ref.binding] = append(nodes[ref.binding], node)
}

func (s *ScreenInstance) readBindings(mark bool) {
	for index := range s.bindings.list {
		value := s.bindings.value(index)
		s.nextValues[index] = value
		if s.validValues[index] && value == s.values[index] {
			continue
		}
		s.validValues[index] = true
		if mark {
			for _, node := range s.bindingNodes[index] {
				s.markDirty(node)
			}
		}
	}
	s.values, s.nextValues = s.nextValues, s.values
}

func (s *ScreenInstance) listsChanged() bool {
	changed := false
	for _, index := range s.template.usedLists {
		version := s.bindings.list[index].rows.Version()
		if version != s.listVersions[index] {
			changed = true
		}
	}
	return changed
}

func (s *ScreenInstance) rememberListVersions() {
	for _, index := range s.template.usedLists {
		s.listVersions[index] = s.bindings.list[index].rows.Version()
	}
}

func (s *ScreenInstance) setWindowSize(viewport layout.Rect) {
	for _, node := range s.nodes {
		node.info.WindowWidth = viewport.W
		node.info.WindowHeight = viewport.H
	}
}

func (s *ScreenInstance) markDirty(root *instanceNode) {
	if root == nil || root.dirty {
		return
	}
	root.dirty = true
	s.layoutNeeded = true
	for _, child := range root.children {
		s.markDirty(child)
	}
}

func (s *ScreenInstance) resolveTree(c *Ctx) {
	if s.root != nil {
		s.resolveNode(s.root, nil, c)
	}
}

func (s *ScreenInstance) resolveNode(node *instanceNode, parent *instanceNode, c *Ctx) {
	if node == nil {
		return
	}
	if !node.dirty {
		for _, child := range node.children {
			s.resolveNode(child, node, c)
		}
		return
	}
	template := node.template
	node.info.Parent = nil
	if parent != nil {
		node.info.Parent = &parent.info
	}
	node.info.State = node.state
	if c != nil && c.Focus != nil && c.Focus.ID() == node.capture {
		node.info.State |= style.StateFocus
	}
	if template.hasDisabled && s.evalCondition(template.disabled, template.disabled.root, node) {
		node.info.State |= style.StateDisabled
	}
	for _, class := range template.dynamicClass {
		value := falseClassValue
		if s.evalCondition(class.condition, class.condition.root, node) {
			value = trueClassValue
		}
		node.info.Attrs[class.attr].Value = value
	}
	s.updateNodeValues(node)
	for _, variable := range template.inlineVars {
		value := s.evalExpressionValue(variable.expression, node)
		converted := styleValue(value)
		values := [...]style.Value{converted}
		node.vars.SetResolved(variable.name, values[:])
	}
	node.candidates = s.template.sheet.Candidates(node.info, node.candidates[:0])
	var parentComputed *style.Computed
	if parent != nil {
		parentComputed = &parent.computed
	}
	node.vars.Parent = nil
	if parent != nil {
		node.vars.Parent = &parent.vars
	}
	s.template.sheet.Resolve(node.candidates, node.info, node.info.State, parentComputed, &node.vars, &node.computed)
	if template.hasCondition && !s.evalCondition(template.condition, template.condition.root, node) {
		node.computed.Display = style.DisplayNone
	}
	if template.element != nil {
		s.resolveElementAttrs(node)
	}
	node.dirty = false
	for _, child := range node.children {
		s.resolveNode(child, node, c)
	}
}

func styleValue(value Value) style.Value {
	switch value.Kind {
	case ValueInt:
		return style.Value{Kind: style.ValueNumber, Number: float32(value.Int)}
	case ValueBool:
		if value.Bool {
			return style.Value{Kind: style.ValueKeyword, Text: trueClassValue}
		}
		return style.Value{Kind: style.ValueKeyword, Text: falseClassValue}
	case ValueText, ValueAsset:
		parsed, _ := style.ParseValue(value.Text)
		return parsed
	default:
		return style.Value{Kind: style.ValueInvalid}
	}
}

func (s *ScreenInstance) updateNodeValues(node *instanceNode) {
	template := node.template
	node.text = s.evalExpressionCached(template.text, node, &node.textScratch, node.text)
	node.image = s.evalExpressionCached(template.image, node, &node.imageScratch, node.image)
	node.imageType = assets.AssetTypeMisc
	for _, part := range template.image.parts {
		if part.binding {
			value := s.evalRef(part.ref, node)
			if value.Kind == ValueAsset {
				node.imageType = assets.AssetType(value.Int)
			}
		}
	}
	for _, attr := range template.boundAttrs {
		value := &node.info.Attrs[attr.index].Value
		*value = s.evalExpressionCached(attr.expression, node, &node.attrScratch[attr.index], *value)
	}
}

func (s *ScreenInstance) resolveElementAttrs(node *instanceNode) {
	template := node.template.element
	for index, expression := range template.attrs {
		value := s.evalExpressionValue(expression, node)
		spec := template.spec.Attrs[index]
		if spec.Kind == ValueAsset && value.Kind == ValueText {
			value = Asset(value.Text)
		}
		if spec.Kind != ValueInvalid && value.Kind != spec.Kind {
			value = Value{}
		}
		node.attrs.Values[index] = value
	}
	for index, prop := range template.spec.Props {
		values, ok := node.vars.Lookup(prop.Name)
		if ok && len(values) > 0 && (prop.Kind == style.ValueInvalid || values[0].Kind == prop.Kind) {
			node.attrs.Props[index] = values[0]
		} else {
			node.attrs.Props[index] = prop.Default
		}
	}
}

func (s *ScreenInstance) evalExpressionCached(expression valueExpression, node *instanceNode, scratch *[]byte, current string) string {
	if len(expression.parts) == 0 {
		return ""
	}
	if len(expression.parts) == 1 && !expression.parts[0].binding {
		return expression.parts[0].literal
	}
	buffer := s.appendExpression((*scratch)[:0], expression, node)
	*scratch = buffer
	if string(buffer) == current {
		return current
	}
	return string(buffer)
}

func (s *ScreenInstance) evalExpression(expression valueExpression, node *instanceNode) string {
	if len(expression.parts) == 0 {
		return ""
	}
	if len(expression.parts) == 1 && !expression.parts[0].binding {
		return expression.parts[0].literal
	}
	return string(s.appendExpression(nil, expression, node))
}

func (s *ScreenInstance) appendExpression(dst []byte, expression valueExpression, node *instanceNode) []byte {
	for _, part := range expression.parts {
		if part.binding {
			dst = appendValueString(dst, s.evalRef(part.ref, node))
		} else {
			dst = append(dst, part.literal...)
		}
	}
	return dst
}

func (s *ScreenInstance) evalExpressionValue(expression valueExpression, node *instanceNode) Value {
	if len(expression.parts) == 1 && expression.parts[0].binding {
		return s.evalRef(expression.parts[0].ref, node)
	}
	return String(s.evalExpression(expression, node))
}

func valueString(value Value) string {
	return string(appendValueString(nil, value))
}

func appendValueString(dst []byte, value Value) []byte {
	switch value.Kind {
	case ValueText, ValueAsset:
		return append(dst, value.Text...)
	case ValueInt:
		return strconv.AppendInt(dst, value.Int, decimalBase)
	case ValueBool:
		if value.Bool {
			return append(dst, trueClassValue...)
		}
		return append(dst, falseClassValue...)
	default:
		return dst
	}
}

func (s *ScreenInstance) evalRef(ref valueRef, node *instanceNode) Value {
	if ref.binding < 0 || ref.binding >= len(s.bindings.list) {
		return Value{}
	}
	if ref.row == 0 {
		if ref.binding >= len(s.values) {
			return Value{}
		}
		return s.values[ref.binding]
	}
	for row := node.row; row != nil; row = row.parent {
		if row.alias != ref.row {
			continue
		}
		if ref.field == noField || row.row < 0 || row.row >= row.source.Len() {
			return Value{}
		}
		return row.source.Value(row.row, ref.field)
	}
	return Value{}
}

func (s *ScreenInstance) evalCondition(condition compiledCondition, index int32, node *instanceNode) bool {
	if index == noExpressionNode || int(index) >= len(condition.ops) {
		return false
	}
	op := &condition.ops[index]
	switch op.kind {
	case conditionLiteral:
		return valueBool(op.literal)
	case conditionRef:
		return valueBool(s.evalRef(op.ref, node))
	case conditionNot:
		return !s.evalCondition(condition, op.left, node)
	case conditionAnd:
		return s.evalCondition(condition, op.left, node) && s.evalCondition(condition, op.right, node)
	case conditionOr:
		return s.evalCondition(condition, op.left, node) || s.evalCondition(condition, op.right, node)
	case conditionEqual:
		return valueEqual(s.evalConditionValue(condition, op.left, node), s.evalConditionValue(condition, op.right, node))
	case conditionNotEqual:
		return !valueEqual(s.evalConditionValue(condition, op.left, node), s.evalConditionValue(condition, op.right, node))
	default:
		return false
	}
}

func (s *ScreenInstance) evalConditionValue(condition compiledCondition, index int32, node *instanceNode) Value {
	if index == noExpressionNode || int(index) >= len(condition.ops) {
		return Value{}
	}
	op := &condition.ops[index]
	if op.kind == conditionLiteral {
		return op.literal
	}
	if op.kind == conditionRef {
		return s.evalRef(op.ref, node)
	}
	return Bool(s.evalCondition(condition, index, node))
}

func valueEqual(a, b Value) bool {
	if a.Kind != b.Kind {
		return false
	}
	switch a.Kind {
	case ValueText:
		return a.Text == b.Text
	case ValueAsset:
		return a.Text == b.Text && a.Int == b.Int
	case ValueInt:
		return a.Int == b.Int
	case ValueBool:
		return a.Bool == b.Bool
	default:
		return true
	}
}

func valueBool(value Value) bool {
	switch value.Kind {
	case ValueBool:
		return value.Bool
	case ValueInt:
		return value.Int != 0
	case ValueText, ValueAsset:
		return value.Text != ""
	default:
		return false
	}
}

func (s *ScreenInstance) rebuildBoxes() {
	s.tree.Boxes = s.tree.Boxes[:0]
	s.paintNodes = s.paintNodes[:0]
	s.boxIDs = s.boxIDs[:0]
	s.boxNodes = s.boxNodes[:0]
	for _, node := range s.nodes {
		node.box = noExpressionNode
	}
	if s.root != nil {
		s.appendBox(s.root, noExpressionNode)
	}
}

func (s *ScreenInstance) appendBox(node *instanceNode, parent int32) int32 {
	index := int32(len(s.tree.Boxes))
	node.box = index
	box := layout.Box{Style: &node.computed, Text: node.text}
	paint := PaintNode{GoElement: node.element, Attrs: node.attrs, ImageType: node.imageType}
	if node.image != "" {
		paint.Image = node.image
		paint.ImageBound = node.template.imageBound
		if !node.template.imageBound {
			paint.Image = ThemeImageKey(s.template.pkg.Name, node.image)
		}
	}
	if node.element != nil {
		box.Measure = func(avail layout.Rect) (float32, float32) { return node.element.Measure(node.attrs, avail) }
	}
	s.tree.Boxes = append(s.tree.Boxes, box)
	s.paintNodes = append(s.paintNodes, paint)
	s.boxIDs = append(s.boxIDs, node.capture)
	s.boxNodes = append(s.boxNodes, node)
	if parent != noExpressionNode {
		s.tree.Boxes[parent].Kids = append(s.tree.Boxes[parent].Kids, index)
	}
	if node.template.paragraph && node.template.tag != "" {
		s.flattenParagraph(node, index)
		return index
	}
	for _, child := range node.children {
		s.appendBox(child, index)
	}
	return index
}

func (s *ScreenInstance) flattenParagraph(root *instanceNode, boxIndex int32) {
	var text strings.Builder
	spans := s.tree.Boxes[boxIndex].Spans[:0]
	var walk func(*instanceNode, *style.Computed)
	appendText := func(value string, owner *style.Computed) {
		if value == "" {
			return
		}
		start := int32(text.Len())
		text.WriteString(value)
		end := int32(text.Len())
		if len(spans) > 0 && spans[len(spans)-1].End == start && spans[len(spans)-1].Style == owner {
			spans[len(spans)-1].End = end
			return
		}
		spans = append(spans, layout.TextSpan{Start: start, End: end, Style: owner})
	}
	walk = func(node *instanceNode, owner *style.Computed) {
		if node.template.tag == "" {
			appendText(node.text, owner)
			return
		}
		if node != root {
			owner = &node.computed
		}
		for _, child := range node.children {
			walk(child, owner)
		}
	}
	for _, child := range root.children {
		walk(child, &root.computed)
	}
	s.tree.Boxes[boxIndex].Text = text.String()
	s.tree.Boxes[boxIndex].Spans = spans
}

func (s *ScreenInstance) clampScroll() {
	for index := range s.tree.Boxes {
		box := &s.tree.Boxes[index]
		if box.Style == nil || box.Style.Overflow == style.OverflowVisible || int(index) >= len(s.scroll) {
			continue
		}
		maxX := max(0, box.ScrollSize.X-box.Content.W)
		maxY := max(0, box.ScrollSize.Y-box.Content.H)
		s.scroll[index].X = min(max(s.scroll[index].X, 0), maxX)
		s.scroll[index].Y = min(max(s.scroll[index].Y, 0), maxY)
	}
}

// NextDue returns the earliest Go-drawn element wake time.
func (s *ScreenInstance) NextDue(now time.Time) (time.Time, bool) {
	if s == nil {
		return time.Time{}, false
	}
	var earliest time.Time
	found := false
	for _, node := range s.nodes {
		if node.element == nil || node.box < 0 || node.computed.Display == style.DisplayNone {
			continue
		}
		due, ok := node.element.NextDue(now)
		if ok && (!found || due.Before(earliest)) {
			earliest, found = due, true
		}
	}
	return earliest, found
}
