package uikit

import (
	"strconv"
	"strings"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	defaultScreenFontSize = 16
	trueClassValue        = "true"
	falseClassValue       = "false"
	maxPreparedStates     = 8
)

// ImageMeasurer returns an image's intrinsic size, or zero while it is unavailable.
type ImageMeasurer interface {
	MeasureImage(key string) (width, height float32)
}

// ScreenInstance is the game-thread state of one compiled screen.
type ScreenInstance struct {
	template          *ScreenTemplate
	bindings          *Bindings
	navigate          func(string)
	measurer          layout.TextMeasurer
	imageMeasurer     ImageMeasurer
	root              *instanceNode
	nodes             []*instanceNode
	motionNodes       []*instanceNode
	bindingNodes      [][]*instanceNode
	values            []Value
	nextValues        []Value
	validValues       []bool
	listVersions      []uint64
	tree              layout.Tree
	paintNodes        []PaintNode
	draw              DrawList
	leafDraw          DrawList
	scroll            layout.Scroll
	scrollAnimations  []scrollMotion
	scrollFrameNow    time.Time
	scrollDrag        scrollDragState
	boxIDs            []WidgetID
	boxNodes          []*instanceNode
	hitSkip           []int32
	paragraphText     []byte
	paragraphPrevious []string
	changedNodes      []*instanceNode
	changedParagraphs []*instanceNode
	changedBoxes      []int32
	hovered           []*instanceNode
	hoverScratch      []*instanceNode
	infoNodes         map[*style.NodeInfo]*instanceNode
	stateLayout       bool
	stateYield        func(*style.NodeInfo)
	pressedID         WidgetID
	viewport          layout.Rect
	initialized       bool
	layoutNeeded      bool
	paintNeeded       bool
	prepareNeeded     bool
	prepareWait       bool
	asyncPrepared     bool
	statePrepare      bool
	prepareText       []int32
	prepareTextIndex  int
	boxesNeeded       bool
	scrollMoved       bool
	revision          uint64
	motionGeneration  uint64
	motionSlots       int
	motionCapNotified bool
	fontGeneration    int
	textScale         int32
	pendingAttrs      []theme.Attr
	pendingClasses    []string
	pendingVariables  []DocumentVariable
	repeats           []*repeatState
	repeatHints       map[int32]repeatHint
}

type instanceNode struct {
	template          *screenNode
	parent            *instanceNode
	paragraph         *instanceNode
	children          []*instanceNode
	info              style.NodeInfo
	computed          style.Computed
	motion            *motionState
	motionDirty       bool
	motionQueued      bool
	vars              style.Vars
	candidates        []style.RuleID
	candidatesValid   bool
	motionCandidates  bool
	box               int32
	row               *rowContext
	capture           WidgetID
	state             style.State
	preparedStates    []style.State
	dirty             bool
	childDirty        bool
	layoutDirty       bool
	contentDirty      bool
	paragraphDirty    bool
	layoutRevision    uint64
	intrinsicRevision uint64
	textStable        bool
	text              string
	image             string
	imageKey          string
	imageWidth        float32
	imageHeight       float32
	imageType         assets.AssetType
	element           GoElement
	attrs             ElementAttrs
	actionArgs        [][]Value
	baseCapture       WidgetID
	repeatHidden      bool
	repeatSpacer      *repeatSpacer
	textScratch       []byte
	textPrevious      string
	imageScratch      []byte
	imagePrevious     string
	attrScratch       [][]byte
	attrPrevious      []string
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
	instance.stateYield = func(info *style.NodeInfo) {
		if node := instance.infoNodes[info]; node != nil {
			instance.markStateDirty(node, instance.stateLayout)
		}
	}
	instance.hovered = make([]*instanceNode, 0, maxPaintDepth)
	instance.hoverScratch = make([]*instanceNode, 0, maxPaintDepth)
	instance.imageMeasurer, _ = measurer.(ImageMeasurer)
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
func (s *ScreenInstance) BeginFrame(c *Ctx, viewport layout.Rect, presented render.PresentedTime) {
	now := presented.Time()
	if s == nil || s.template == nil || s.template.root == nil || s.template.sheet == nil {
		return
	}
	s.scrollFrameNow = now
	first := !s.initialized
	s.revision++
	s.refreshFontMetrics(c)
	if !s.initialized {
		s.viewport = viewport
		s.buildInstanceTreeTimed(c)
		s.readBindings(false)
		s.rememberListVersions()
		s.initialized = true
		s.markDirty(s.root)
	} else {
		if s.listsChanged() {
			s.buildInstanceTreeTimed(c)
			s.rememberListVersions()
		}
		s.readBindings(true)
		if s.viewport != viewport {
			s.viewport = viewport
			s.setWindowSize(viewport)
			s.markDirty(s.root)
		}
	}
	s.syncScrollAnimations()
	s.updateRepeatScrolls()
	s.refreshRepeatRows()
	if s.template.sheet.HasReducedMotionQueries() {
		s.syncReducedMotion(c)
	}
	s.imagesChanged()
	s.tickMotion(now)
	scrolled := s.scrollMoved
	if scrolled && c != nil && c.Input != nil {
		s.scrollMoved = false
		s.updateHover(c)
	}
	prepare := first || s.layoutNeeded || s.statePrepare || scrolled
	if s.layoutNeeded || s.paintNeeded {
		started := time.Now()
		s.resolveTree(c, now)
		if c != nil {
			c.FrameSteps.Restyle += time.Since(started)
		}
		started = time.Now()
		fullBoxes := s.boxesNeeded
		if fullBoxes {
			s.rebuildBoxes()
		} else {
			s.updateChangedBoxes()
		}
		layoutPass := s.layoutNeeded
		prepare = prepare || layoutPass
		if layoutPass {
			layout.Layout(&s.tree, viewport, s.measurer, s.scroll)
			s.clampScroll()
		}
		for pass := 0; pass < maxRepeatLayoutPasses && s.layoutNeeded; pass++ {
			if !s.updateRepeatsAfterLayout() {
				break
			}
			s.clearChangedBoxes()
			s.resolveTree(c, now)
			if s.boxesNeeded {
				fullBoxes = true
				s.rebuildBoxes()
			} else {
				s.updateChangedBoxes()
			}
			layout.Layout(&s.tree, viewport, s.measurer, s.scroll)
			s.clampScroll()
		}
		s.refreshRepeatRows()
		if c != nil {
			c.FrameSteps.Layout += time.Since(started)
		}
		s.layoutNeeded = false
		s.paintNeeded = false
		started = time.Now()
		changed := s.changedBoxIndices()
		updated := false
		if !fullBoxes {
			if layoutPass {
				updated = s.draw.UpdateBlocks(&s.tree, s.paintNodes, changed, &s.leafDraw)
			} else {
				updated = s.draw.UpdatePaintBlocks(&s.tree, s.paintNodes, changed, &s.leafDraw)
			}
		}
		if !updated {
			prepare = true
			if !s.draw.Build(&s.tree, s.paintNodes) {
				s.draw.Ops = s.draw.Ops[:0]
			}
		}
		if c != nil {
			c.FrameSteps.DrawList += time.Since(started)
		}
		s.clearChangedBoxes()
	}
	s.advanceScroll(now)
	prepare = prepare || s.scrollMoved
	if s.scrollMoved && c != nil && c.Input != nil {
		s.scrollMoved = false
		s.updateHover(c)
	}
	if prepare {
		s.prepareNeeded = true
		s.prepareWait = s.prepareWait || first
	}
}

func (s *ScreenInstance) refreshFontMetrics(c *Ctx) {
	generation := 0
	scale := int32(DefaultScalePct)
	if c != nil {
		if c.Fonts != nil {
			generation = c.Fonts.Generation()
		}
		if c.Scale != nil {
			scale = c.Scale.TextDevPct()
		}
	}
	changed := s.initialized && (generation != s.fontGeneration || scale != s.textScale)
	s.fontGeneration, s.textScale = generation, scale
	if changed {
		s.motionGeneration++
		s.tree.InvalidateText()
		s.markDirty(s.root)
	}
}

// Paint draws the current DrawList through p.
func (s *ScreenInstance) Paint(p *Painter) {
	if s == nil || p == nil || p.ctx == nil {
		return
	}
	initial := s.preparePaint(p, true)
	p.syncMissing = initial && !s.asyncPrepared
	p.syncBytes = 0
	p.Paint(&s.draw)
	p.syncMissing = false
	s.armTooltip(p.ctx)
}

// Prepare advances layout and raster work without drawing, and reports whether no work remains.
func (s *ScreenInstance) Prepare(c *Ctx, p *Painter, viewport layout.Rect, now render.PresentedTime) bool {
	if s == nil {
		return true
	}
	if c == nil || p == nil || p.ctx != c {
		return false
	}
	s.BeginFrame(c, viewport, now)
	imagesReady := p.prepareImages(&s.draw)
	s.asyncPrepared = true
	s.preparePaint(p, false)
	p.syncMissing = false
	c.Text.pollTextResults()
	c.Draw.effects.pollUploads()
	return imagesReady && !s.Preparing(c)
}

// CancelPrepareWait lets a timed-out open show asynchronous results without a synchronous raster burst.
func (s *ScreenInstance) CancelPrepareWait() {
	if s != nil {
		s.prepareWait = false
	}
}

func (s *ScreenInstance) preparePaint(p *Painter, present bool) bool {
	p.beginRasterFrame()
	p.scroll = &s.scroll
	p.scrollIDs = s.boxIDs
	prepareStarted := time.Now()
	if s.prepareNeeded {
		if s.statePrepare {
			s.prepareText = p.prepareCurrent(&s.draw, s.prepareText)
			s.statePrepare = false
		} else {
			s.prepareText = p.prepare(&s.draw, s.prepareText)
			s.rememberPreparedStates()
		}
		s.prepareTextIndex = 0
		s.prepareNeeded = false
	}
	initial := s.prepareWait
	if present {
		s.prepareWait = false
		if initial {
			s.prepareTextIndex = p.waitForPrepare(&s.draw, s.prepareText, s.prepareTextIndex)
		}
	}
	s.prepareTextIndex = p.prepareText(&s.draw, s.prepareText, s.prepareTextIndex)
	p.ctx.FrameSteps.Prepare += time.Since(prepareStarted)
	return initial
}

// Preparing reports whether this screen still has text or effect work queued or waiting for upload.
func (s *ScreenInstance) Preparing(c *Ctx) bool {
	if s == nil {
		return false
	}
	if s.scrollAnimating() {
		return true
	}
	if s.prepareNeeded || s.prepareTextIndex < len(s.prepareText) {
		return true
	}
	if c == nil {
		return false
	}
	return c.Text != nil && len(c.Text.pending) != 0 || c.Draw != nil && c.Draw.effects != nil && len(c.Draw.effects.pending) != 0
}

// RectForID returns the current logical rectangle of the element with id.
func (s *ScreenInstance) RectForID(id string) (sdl.Rect, bool) {
	if s == nil {
		return sdl.Rect{}, false
	}
	for _, node := range s.nodes {
		if node.template.pseudo == "" && node.template.id == id {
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

func (s *ScreenInstance) buildInstanceTreeTimed(c *Ctx) {
	started := time.Now()
	s.buildInstanceTree()
	if c != nil {
		c.FrameSteps.ScreenBuild += time.Since(started)
	}
}

func (s *ScreenInstance) buildInstanceTree() {
	s.clearChangedBoxes()
	s.repeatHints = make(map[int32]repeatHint, len(s.repeats))
	for _, repeat := range s.repeats {
		s.repeatHints[repeat.template.index] = repeat.hint()
	}
	s.repeats = s.repeats[:0]
	oldScroll := make(map[WidgetID]layout.Point)
	for _, node := range s.nodes {
		if node.box >= 0 && int(node.box) < len(s.scroll) {
			oldScroll[node.capture] = s.scroll[node.box]
		}
	}
	s.nodes = s.nodes[:0]
	s.motionNodes = s.motionNodes[:0]
	s.motionSlots = 0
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
	s.refreshPseudoInfo()
	s.infoNodes = make(map[*style.NodeInfo]*instanceNode, len(s.nodes))
	for _, node := range s.nodes {
		s.infoNodes[&node.info] = node
	}
	s.registerBindingNodes()
	s.rebuildBoxes()
	s.scroll = s.scroll[:0]
	s.scrollAnimations = s.scrollAnimations[:0]
	for range s.tree.Boxes {
		s.scroll = append(s.scroll, layout.Point{})
	}
	for index, id := range s.boxIDs {
		s.scroll[index] = oldScroll[id]
	}
	s.layoutNeeded = true
	s.boxesNeeded = true
	s.markDirty(s.root)
	s.applyPendingDocument()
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
		return s.buildRepeat(template, parent, row)
	}
	node := &instanceNode{template: template, parent: parent, row: row, box: noExpressionNode, capture: captureID(template.index, row), baseCapture: captureID(template.index, nil)}
	if parent != nil {
		node.paragraph = parent.paragraph
	}
	if template.paragraph && template.tag != "" {
		node.paragraph = node
	}
	node.info = style.NodeInfo{
		Tag: template.tag, Pseudo: template.pseudo, ID: template.id, Classes: template.classes,
		Scope: template.scope, InlineScope: template.inlineScope, Root: parent == nil,
		WindowWidth: s.viewport.W, WindowHeight: s.viewport.H, RootFontSize: defaultScreenFontSize,
	}
	node.info.Attrs = append(node.info.Attrs, template.attrs...)
	if template.pseudo != "" && parent != nil {
		node.info.Attrs = parent.info.Attrs
		node.info.Prev = parent.info.Prev
		node.info.Next = parent.info.Next
		node.info.Root = parent.info.Root
	}
	if template.element != nil {
		node.element = template.element.spec.New()
		node.attrs.Values = make([]Value, len(template.element.spec.Attrs))
		node.attrs.Props = make([]style.Value, len(template.element.spec.Props))
	}
	node.actionArgs = make([][]Value, len(template.actions))
	node.attrScratch = make([][]byte, len(template.attrs))
	node.attrPrevious = make([]string, len(template.attrs))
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

func (s *ScreenInstance) refreshPseudoInfo() {
	for _, node := range s.nodes {
		if node.template.pseudo == "" || node.parent == nil {
			continue
		}
		node.info.Attrs = node.parent.info.Attrs
		node.info.Prev = node.parent.info.Prev
		node.info.Next = node.parent.info.Next
		node.info.Root = node.parent.info.Root
	}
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
	parent.info.FirstChild = nil
	for _, child := range parent.children {
		if child.template.tag == "" {
			continue
		}
		child.info.Parent = &parent.info
		if child.template.pseudo != "" {
			continue
		}
		child.info.Prev = nil
		if parent.info.FirstChild == nil {
			parent.info.FirstChild = &child.info
		}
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
			s.statePrepare = true
			for _, node := range s.bindingNodes[index] {
				s.markNodeDirty(node, false)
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

func (s *ScreenInstance) imagesChanged() {
	if s.imageMeasurer == nil {
		return
	}
	for _, node := range s.nodes {
		if node.imageKey == "" || node.template.imageBound && node.computed.Width.Unit == style.Percent && node.computed.Height.Unit == style.Percent {
			continue
		}
		width, height := s.imageMeasurer.MeasureImage(node.imageKey)
		if width == node.imageWidth && height == node.imageHeight {
			continue
		}
		node.imageWidth, node.imageHeight = width, height
		s.markNodeDirty(node, true)
	}
}

func (s *ScreenInstance) setWindowSize(viewport layout.Rect) {
	for _, node := range s.nodes {
		node.info.WindowWidth = viewport.W
		node.info.WindowHeight = viewport.H
		node.candidatesValid = false
	}
}

func (s *ScreenInstance) markDirty(root *instanceNode) {
	if root == nil || root.dirty {
		return
	}
	root.dirty = true
	root.layoutDirty = true
	s.layoutNeeded = true
	for _, child := range root.children {
		s.markDirty(child)
	}
}

func (s *ScreenInstance) markStateDirty(node *instanceNode, layout bool) {
	if node == nil {
		return
	}
	s.markStateDirtyState(node, layout, node.state)
}

func (s *ScreenInstance) invalidateState(node *instanceNode, state style.State) {
	if node == nil || state == 0 {
		return
	}
	s.stateLayout = s.template.sheet.StateChangesLayoutFor(state)
	s.markStateDirty(node, s.stateLayout)
	s.template.sheet.InvalidateStateRelatives(&node.info, state, s.stateYield)
}

func (s *ScreenInstance) markStateDirtyState(node *instanceNode, layout bool, state style.State) {
	if node == nil {
		return
	}
	s.markNodeDirty(node, layout)
	if state == 0 {
		return
	}
	if rememberPreparedState(node, state) {
		s.statePrepare = true
	}
}

// rememberPreparedState records a state variant and reports whether it needs preparation.
func rememberPreparedState(node *instanceNode, state style.State) bool {
	if state == 0 {
		return false
	}
	for _, prepared := range node.preparedStates {
		if prepared == state {
			return false
		}
	}
	if len(node.preparedStates) < maxPreparedStates {
		node.preparedStates = append(node.preparedStates, state)
	}
	return true
}

func (s *ScreenInstance) rememberPreparedStates() {
	for _, node := range s.nodes {
		rememberPreparedState(node, node.info.State)
	}
}

func (s *ScreenInstance) markNodeDirty(node *instanceNode, layout bool) {
	if node == nil || node.dirty && (!layout || node.layoutDirty) {
		return
	}
	s.paintNeeded = true
	if layout {
		s.layoutNeeded = true
		node.layoutDirty = true
	}
	node.dirty = true
	for parent := node.parent; parent != nil; parent = parent.parent {
		parent.childDirty = true
		if s.template.sheet.HasAncestorStateSelectors() {
			parent.dirty = true
		}
	}
}

func (s *ScreenInstance) markStructureAncestorsDirty(node *instanceNode) {
	if !s.template.sheet.HasRelativeSelectors() && !s.template.sheet.HasTextSelectors() {
		return
	}
	s.paintNeeded = true
	for parent := node.parent; parent != nil; parent = parent.parent {
		parent.dirty = true
		parent.childDirty = true
		parent.candidatesValid = false
	}
}

func (s *ScreenInstance) invalidateLayout(node *instanceNode) {
	s.layoutNeeded = true
	start := node
	if start.box < 0 && start.paragraph != nil {
		start = start.paragraph
	}
	stable := node.textStable
	s.tree.MarkLayoutDirty(start.box)
	for current := start; current != nil; current = current.parent {
		if current.layoutRevision != s.revision {
			current.layoutRevision = s.revision
			if current.box >= 0 && int(current.box) < len(s.tree.Boxes) {
				s.tree.Boxes[current.box].Revision = s.revision
			}
		}
		if current == start || !stable {
			if current.intrinsicRevision != s.revision {
				current.intrinsicRevision = s.revision
				if current.box >= 0 && int(current.box) < len(s.tree.Boxes) {
					s.tree.Boxes[current.box].IntrinsicRevision = s.revision
				}
			}
		}
		if current == start && stable {
			s.tree.MarkLayoutDirty(current.box)
			for ancestor := current.parent; ancestor != nil; ancestor = ancestor.parent {
				if ancestor.computed.Position != style.PositionStatic {
					s.tree.MarkPostLayoutDirty()
					break
				}
			}
			break
		}
		if current != start && s.tree.LayoutBoundary(current.box) {
			s.tree.MarkLayoutDirty(current.box)
			s.tree.MarkPostLayoutDirty()
			break
		}
	}
}

func (s *ScreenInstance) resolveTree(c *Ctx, now time.Time) {
	s.revision++
	if s.template.sheet.HasRelativeSelectors() || s.template.sheet.HasTextSelectors() {
		s.prepareRelativeSelectors(c)
	}
	if s.root != nil {
		s.resolveNode(s.root, nil, c, now)
	}
}

func (s *ScreenInstance) resolveNode(node *instanceNode, parent *instanceNode, c *Ctx, now time.Time) {
	s.resolveNodeBranch(node, parent, c, now, false)
}

func (s *ScreenInstance) resolveNodeBranch(node *instanceNode, parent *instanceNode, c *Ctx, now time.Time, branch bool) {
	if node == nil {
		return
	}
	if branch {
		node.dirty = true
	}
	if !node.dirty {
		if !node.childDirty {
			return
		}
		for _, child := range node.children {
			if child.dirty || child.childDirty {
				s.resolveNodeBranch(child, node, c, now, false)
			}
		}
		node.childDirty = false
		return
	}
	node.textStable = false
	layoutRequested := node.layoutDirty || node.contentDirty
	previousState := node.info.State
	candidatesWereValid := node.candidatesValid
	structureChanged := !candidatesWereValid
	oldStyle := node.computed
	s.markParagraphDirty(node)
	template := node.template
	node.info.Parent = nil
	if parent != nil {
		node.info.Parent = &parent.info
	}
	node.info.State = node.state
	if template.pseudo != "" && parent != nil {
		node.info.State = parent.info.State
	}
	if c != nil && c.Focus != nil && c.Focus.ID() == node.capture {
		node.info.State |= style.StateFocus
	}
	if template.hasDisabled && s.evalCondition(template.disabled, template.disabled.root, node) {
		node.info.State |= style.StateDisabled
	}
	stateChanged := node.info.State != previousState
	if stateChanged {
		s.motionGeneration++
	}
	// A class on an ancestor can change a descendant's selector match.
	dynamicClassChanged := false
	for _, class := range template.dynamicClass {
		value := falseClassValue
		if s.evalCondition(class.condition, class.condition.root, node) {
			value = trueClassValue
		}
		if node.info.Attrs[class.attr].Value != value {
			node.info.Attrs[class.attr].Value = value
			node.candidatesValid = false
			dynamicClassChanged = true
			s.markStructureAncestorsDirty(node)
		}
	}
	s.updateNodeValues(node)
	layoutRequested = layoutRequested || node.contentDirty
	node.info.HasText = s.nodeHasText(node)
	variablesChanged := false
	for _, variable := range template.inlineVars {
		value := s.evalExpressionValue(variable.expression, node)
		converted := styleValue(value)
		values := [...]style.Value{converted}
		if node.vars.SetResolved(variable.name, values[:]) {
			variablesChanged = true
			s.motionGeneration++
		}
	}
	structureChanged = structureChanged || !node.candidatesValid
	if !node.candidatesValid {
		s.motionGeneration++
		node.candidates = s.template.sheet.Candidates(node.info, node.candidates[:0])
		node.motionCandidates = s.template.sheet.CandidatesHaveMotion(node.candidates)
		node.candidatesValid = true
	}
	plain := node.motion == nil && !node.motionCandidates
	if plain {
		s.changedNodes = append(s.changedNodes, node)
	} else {
		node.motionQueued = false
		s.queueChangedNode(node)
	}
	var parentComputed *style.Computed
	if parent != nil {
		parentComputed = &parent.computed
	}
	node.vars.Parent = nil
	if parent != nil {
		node.vars.Parent = &parent.vars
	}
	oldDisplay := node.computed.Display
	oldPosition := node.computed.Position
	if plain {
		s.template.sheet.Resolve(node.candidates, node.info, node.info.State, parentComputed, &node.vars, &node.computed, s.motionGeneration)
		if template.hasCondition && !s.evalCondition(template.condition, template.condition.root, node) {
			node.computed.Display = style.DisplayNone
		}
	} else {
		hadMotion := s.hasMotionConfiguration(node)
		target := &node.computed
		if hadMotion {
			target = &node.motion.base
		}
		s.template.sheet.Resolve(node.candidates, node.info, node.info.State, parentComputed, &node.vars, target, s.motionGeneration)
		if template.hasCondition && !s.evalCondition(template.condition, template.condition.root, node) {
			target.Display = style.DisplayNone
		}
		if hadMotion || node.motionCandidates {
			s.resolveMotion(node, now)
		} else {
			node.motionDirty = false
		}
		if node.motion != nil && !s.hasMotionConfiguration(node) {
			node.computed = node.motion.base
			s.clearNodeMotion(node)
			node.motion = nil
			node.motionDirty = false
		}
	}
	if !layoutRequested && layoutStyleChanged(&oldStyle, &node.computed) {
		layoutRequested = true
	}
	if node.textStable && (!candidatesWereValid || layoutStyleChanged(&oldStyle, &node.computed)) {
		node.textStable = false
	}
	s.resolveRepeatStyle(node)
	if node.computed.Display != oldDisplay || template.pseudo != "" && node.computed.Position != oldPosition {
		s.boxesNeeded = true
	}
	if template.pseudo != "" {
		s.updatePseudoContent(node)
	}
	if template.element != nil {
		s.resolveElementAttrs(node)
	}
	if layoutRequested {
		s.invalidateLayout(node)
	}
	node.dirty = false
	node.childDirty = false
	node.layoutDirty = false
	node.contentDirty = false
	ancestorState := stateChanged && s.template.sheet.HasAncestorStateSelectors()
	childrenNeedResolve := branch || ancestorState || dynamicClassChanged || layoutRequested || structureChanged || variablesChanged ||
		inheritedStyleChanged(&oldStyle, &node.computed) || s.template.sheet.HasRelativeSelectors() || s.template.sheet.HasTextSelectors()
	for _, child := range node.children {
		childBranch := branch || ancestorState || dynamicClassChanged
		if childrenNeedResolve {
			child.dirty = true
			child.layoutDirty = child.layoutDirty || layoutRequested
		}
		if child.dirty || child.childDirty || childBranch {
			s.resolveNodeBranch(child, node, c, now, childBranch)
		}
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

func (s *ScreenInstance) updatePseudoContent(node *instanceNode) {
	buffer := node.textScratch[:0]
	for _, item := range node.computed.Content {
		if !item.IsAttr {
			buffer = append(buffer, item.Text...)
			continue
		}
		for _, attr := range node.info.Attrs {
			if attr.Name == item.Attr {
				buffer = append(buffer, attr.Value...)
				break
			}
		}
	}
	node.textScratch = buffer
	if string(buffer) == node.text {
		return
	}
	if string(buffer) == node.textPrevious {
		node.text, node.textPrevious = node.textPrevious, node.text
	} else {
		node.textPrevious = node.text
		node.text = string(buffer)
	}
	s.layoutNeeded = true
	s.invalidateLayout(node)
}

func (s *ScreenInstance) updateNodeValues(node *instanceNode) {
	template := node.template
	previousText := node.text
	previousImage := node.image
	if template.pseudo == "" {
		node.text = s.evalExpressionCached(template.text, node, &node.textScratch, node.text, &node.textPrevious)
	}
	image := s.evalExpressionCached(template.image, node, &node.imageScratch, node.image, &node.imagePrevious)
	if image != node.image {
		node.image = image
		node.imageKey = ""
		node.contentDirty = true
	}
	if node.image != "" && node.imageKey == "" {
		node.imageKey = node.image
		if s.template.externalImages {
			node.imageKey = node.image
		} else if !template.imageBound {
			node.imageKey = ThemeImageKey(s.template.pkg.Name, node.image)
		}
	}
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
		next := s.evalExpressionCached(attr.expression, node, &node.attrScratch[attr.index], *value, &node.attrPrevious[attr.index])
		if *value != next {
			*value = next
			node.candidatesValid = false
			node.contentDirty = true
			s.markStructureAncestorsDirty(node)
		}
	}
	if previousText != node.text {
		node.candidatesValid = false
		node.contentDirty = true
		s.markStructureAncestorsDirty(node)
	}
	node.textStable = previousText != node.text && previousImage == node.image &&
		len(template.boundAttrs) == 0 && len(template.inlineVars) == 0 &&
		s.textSizeUnchanged(node, previousText, node.text)
}

func (s *ScreenInstance) textSizeUnchanged(node *instanceNode, before, after string) bool {
	if before == "" || after == "" || len(node.children) != 0 {
		return false
	}
	owner := node
	if node.box < 0 {
		owner = node.paragraph
		if owner == nil || owner.box < 0 || int(owner.box) >= len(s.tree.Boxes) || !s.flattenedParagraph(owner) {
			return false
		}
		box := &s.tree.Boxes[owner.box]
		before = box.Text
		s.flattenParagraph(owner, owner.box)
		after = box.Text
	}
	if owner.box < 0 || int(owner.box) >= len(s.tree.Boxes) {
		return false
	}
	return layout.TextSizeUnchanged(&s.tree, owner.box, before, after, s.measurer)
}

func inheritedStyleChanged(before, after *style.Computed) bool {
	return before.Color != after.Color || before.ScrollbarColor != after.ScrollbarColor ||
		before.Font != after.Font || before.TextAlign != after.TextAlign || before.WhiteSpace != after.WhiteSpace
}

func layoutStyleChanged(before, after *style.Computed) bool {
	return before.Display != after.Display || before.Position != after.Position ||
		before.Width != after.Width || before.Height != after.Height ||
		before.MinW != after.MinW || before.MinH != after.MinH || before.MaxW != after.MaxW || before.MaxH != after.MaxH ||
		before.Margin != after.Margin || before.Padding != after.Padding || before.Border != after.Border ||
		before.Flex != after.Flex || before.Grid.AutoRows != after.Grid.AutoRows ||
		before.Grid.AutoColumns != after.Grid.AutoColumns || before.Grid.Gap != after.Grid.Gap ||
		before.Inset != after.Inset || before.AspectRatio != after.AspectRatio ||
		before.LineHeight != after.LineHeight || before.TextAlign != after.TextAlign ||
		before.TextOverflow != after.TextOverflow || before.WhiteSpace != after.WhiteSpace ||
		before.Font != after.Font || before.Overflow != after.Overflow || before.Contain != after.Contain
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
	node.attrs.Color = node.computed.Color
	node.attrs.Font = node.computed.Font
	node.attrs.Opacity = node.computed.Opacity
	node.attrs.TextAlign = node.computed.TextAlign
	node.attrs.LineHeight = node.computed.LineHeight
	node.attrs.ViewportW = node.info.WindowWidth
	node.attrs.ViewportH = node.info.WindowHeight
}

func (s *ScreenInstance) evalExpressionCached(expression valueExpression, node *instanceNode, scratch *[]byte, current string, previous *string) string {
	if len(expression.parts) == 0 {
		return ""
	}
	if len(expression.parts) == 1 {
		part := expression.parts[0]
		if !part.binding {
			return part.literal
		}
		value := s.evalRef(part.ref, node)
		if value.Kind == ValueText || value.Kind == ValueAsset {
			return value.Text
		}
	}
	buffer := s.appendExpression((*scratch)[:0], expression, node)
	*scratch = buffer
	if string(buffer) == current {
		return current
	}
	if string(buffer) == *previous {
		value := *previous
		*previous = current
		return value
	}
	*previous = current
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
	s.tree.ManageLayout()
	s.tree.ClearLayoutDirty()
	oldBoxes := s.tree.Boxes
	oldBoxNodes := s.boxNodes
	s.tree.Boxes = s.tree.Boxes[:0]
	s.paintNodes = s.paintNodes[:0]
	s.boxIDs = s.boxIDs[:0]
	s.boxNodes = s.boxNodes[:0]
	for _, node := range s.nodes {
		node.box = noExpressionNode
	}
	if s.root != nil {
		s.appendBox(s.root, noExpressionNode, oldBoxes, oldBoxNodes)
	}
	// Rebuilding clears the old dirty indices, so cached geometry must not survive it.
	s.tree.InvalidateLayoutCaches()
	s.boxesNeeded = false
}

func (s *ScreenInstance) updateChangedBoxes() {
	for _, node := range s.changedNodes {
		if node.box < 0 || int(node.box) >= len(s.tree.Boxes) {
			continue
		}
		box := &s.tree.Boxes[node.box]
		box.Revision = node.layoutRevision
		box.IntrinsicRevision = node.intrinsicRevision
		if !s.flattenedParagraph(node) || node.template.tag == "" {
			box.Text = node.text
		}
		s.paintNodes[node.box] = s.paintNode(node)
	}
	for _, node := range s.changedParagraphs {
		if node.box >= 0 && int(node.box) < len(s.tree.Boxes) && s.flattenedParagraph(node) {
			s.flattenParagraph(node, node.box)
		}
	}
}

func (s *ScreenInstance) changedBoxIndices() []int32 {
	s.changedBoxes = s.changedBoxes[:0]
	for _, node := range s.changedNodes {
		if node.box >= 0 {
			s.changedBoxes = append(s.changedBoxes, node.box)
		}
	}
	for _, node := range s.changedParagraphs {
		if node.box >= 0 {
			s.changedBoxes = append(s.changedBoxes, node.box)
		}
	}
	return s.changedBoxes
}

func (s *ScreenInstance) clearChangedBoxes() {
	for _, node := range s.changedParagraphs {
		node.paragraphDirty = false
	}
	s.changedNodes = s.changedNodes[:0]
	s.changedParagraphs = s.changedParagraphs[:0]
	s.changedBoxes = s.changedBoxes[:0]
}

func (s *ScreenInstance) markParagraphDirty(node *instanceNode) {
	paragraph := node.paragraph
	if paragraph == nil || paragraph.paragraphDirty {
		return
	}
	paragraph.paragraphDirty = true
	s.changedParagraphs = append(s.changedParagraphs, paragraph)
}

func (s *ScreenInstance) paintNode(node *instanceNode) PaintNode {
	return PaintNode{Image: node.imageKey, ImageBound: node.template.imageBound || s.template.externalImages, ImageExact: s.template.externalImages, GoElement: node.element, Attrs: node.attrs, ImageType: node.imageType}
}

func (s *ScreenInstance) appendBox(node *instanceNode, parent int32, oldBoxes []layout.Box, oldBoxNodes []*instanceNode) int32 {
	index := int32(len(s.tree.Boxes))
	node.box = index
	var box layout.Box
	if int(index) < len(oldBoxes) && oldBoxNodes[index] == node {
		box = oldBoxes[index]
		box.Kids = box.Kids[:0]
		box.Spans = box.Spans[:0]
	}
	box.Style = &node.computed
	box.Revision = node.layoutRevision
	box.IntrinsicRevision = node.intrinsicRevision
	if !s.flattenedParagraph(node) || node.template.tag == "" {
		box.Text = node.text
	}
	paint := s.paintNode(node)
	if node.element != nil {
		if box.Measure == nil {
			box.Measure = func(avail layout.Rect) (float32, float32) { return node.element.Measure(node.attrs, avail) }
		}
	} else {
		box.Measure = nil
		if paint.Image != "" && s.imageMeasurer != nil {
			box.Measure = func(layout.Rect) (float32, float32) {
				if node.imageKey == "" {
					return 0, 0
				}
				return s.imageMeasurer.MeasureImage(node.imageKey)
			}
		}
	}
	s.tree.Boxes = append(s.tree.Boxes, box)
	s.paintNodes = append(s.paintNodes, paint)
	s.boxIDs = append(s.boxIDs, node.capture)
	s.boxNodes = append(s.boxNodes, node)
	if parent != noExpressionNode {
		s.tree.Boxes[parent].Kids = append(s.tree.Boxes[parent].Kids, index)
	}
	if s.flattenedParagraph(node) {
		s.flattenParagraph(node, index)
		return index
	}
	for _, child := range node.children {
		s.appendBox(child, index, oldBoxes, oldBoxNodes)
	}
	return index
}

func (s *ScreenInstance) flattenParagraph(root *instanceNode, boxIndex int32) {
	text := s.paragraphText[:0]
	spans := s.tree.Boxes[boxIndex].Spans[:0]
	for _, child := range root.children {
		appendParagraphText(child, &root.computed, root, &text, &spans)
	}
	s.paragraphText = text
	for len(s.paragraphPrevious) <= int(boxIndex) {
		s.paragraphPrevious = append(s.paragraphPrevious, "")
	}
	box := &s.tree.Boxes[boxIndex]
	previous := &s.paragraphPrevious[boxIndex]
	switch {
	case string(text) == box.Text:
	case string(text) == *previous:
		value := *previous
		*previous = box.Text
		box.Text = value
	default:
		*previous = box.Text
		box.Text = string(text)
	}
	box.Spans = spans
}

func generatedBox(node *instanceNode) bool {
	if node.template.pseudo == "" || node.computed.Display == style.DisplayNone {
		return false
	}
	return node.computed.Display != style.DisplayInline || node.computed.Position != style.PositionStatic
}

func (s *ScreenInstance) flattenedParagraph(node *instanceNode) bool {
	if !node.template.paragraph || node.template.tag == "" {
		return false
	}
	for _, child := range node.children {
		if generatedBox(child) {
			return false
		}
	}
	return true
}

func appendParagraphText(node *instanceNode, owner *style.Computed, root *instanceNode, text *[]byte, spans *[]layout.TextSpan) {
	if node.computed.Display == style.DisplayNone || generatedBox(node) {
		return
	}
	if node.template.pseudo != "" {
		owner = &node.computed
	}
	if node.template.tag == "" || node.template.pseudo != "" {
		if node.text == "" {
			return
		}
		start := int32(len(*text))
		*text = append(*text, node.text...)
		end := int32(len(*text))
		lines := *spans
		if len(lines) > 0 && lines[len(lines)-1].End == start && lines[len(lines)-1].Style == owner {
			lines[len(lines)-1].End = end
			return
		}
		*spans = append(lines, layout.TextSpan{Start: start, End: end, Style: owner})
		return
	}
	if node != root {
		owner = &node.computed
	}
	for _, child := range node.children {
		appendParagraphText(child, owner, root, text, spans)
	}
}

func (s *ScreenInstance) clampScroll() {
	for index := range s.tree.Boxes {
		box := &s.tree.Boxes[index]
		if box.Style == nil || box.Style.Overflow == style.OverflowVisible || int(index) >= len(s.scroll) {
			continue
		}
		if box.Style.Overflow == style.OverflowClip {
			s.scroll[index] = layout.Point{}
			continue
		}
		maxX := max(0, box.ScrollSize.X-box.Content.W)
		maxY := max(0, box.ScrollSize.Y-box.Content.H)
		s.scroll[index].X = min(max(s.scroll[index].X, 0), maxX)
		s.scroll[index].Y = min(max(s.scroll[index].Y, 0), maxY)
	}
}

// NextDue returns the earliest motion or Go-drawn element wake time.
func (s *ScreenInstance) NextDue(now time.Time) (time.Time, bool) {
	if s == nil {
		return time.Time{}, false
	}
	if s.scrollAnimating() {
		return now, true
	}
	var earliest time.Time
	found := false
	for _, node := range s.nodes {
		if node.motion != nil {
			if due, ok := s.motionNextDue(node, now); ok && (!found || due.Before(earliest)) {
				earliest, found = due, true
			}
		}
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
