package uikit

import (
	"cmp"
	"slices"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	maxNodes       = 20000
	maxPaintDepth  = 128
	maxDrawOps     = 65536
	maxDrawImages  = maxDrawOps
	maxDrawTexts   = maxDrawOps
	maxPaintTiles  = 4096
	boldFontWeight = 700
	paintBoxSides  = 4
)

const (
	paintTopSide = iota
	paintRightSide
	paintBottomSide
	paintLeftSide
)

// DrawKind is one paint step in a DrawList.
type DrawKind uint8

const (
	DrawFill DrawKind = iota
	DrawRoundFill
	DrawBorder
	DrawImage
	DrawNineSlice
	DrawTiled
	DrawText
	DrawWidget
	DrawPushClip
	DrawPopClip
	DrawPushOpacity
	DrawPopOpacity
	DrawPushTransform
	DrawPopTransform
	DrawShadow
	DrawGradient
	DrawScrollbar
)

// DrawOp is one paint step. Rect is in logical units; Image and Text index the list's tables.
type DrawOp struct {
	Kind               DrawKind
	Node               int32
	Rect               layout.Rect
	Color              style.Color
	Font               style.FontKey
	Radius             float32
	Image              int32
	Slice              style.Insets
	Text               int32
	Opacity            float32
	Translate          layout.Point
	Scale              [2]float32
	Transform          style.Matrix
	Origin             layout.Point
	Border             style.Insets
	BorderStyle        style.BorderStyle
	Gradient           *style.Gradient
	ShadowOffset       layout.Point
	BackgroundSize     layout.Point
	BackgroundPosition [2]layout.Offset
	Repeat             style.BackgroundRepeat
	Blur, Spread       float32
	Inset              bool
	ScrollOffset       layout.Point
	ScrollContent      layout.Point
	ScrollVisible      layout.Point
	ScrollAlways       bool
	ScrollVertical     bool
	ScrollbarColor     style.ScrollbarColors
}

// ElementDraw paints a Go-drawn element inside its device-pixel box.
type ElementDraw func(c *Ctx, r sdl.Rect)

// PaintNode is the screen instance's non-CSS content for one laid-out box.
type PaintNode struct {
	Image      string
	ImageType  assets.AssetType
	ImageBound bool
	ImageExact bool
	Element    ElementDraw
	GoElement  GoElement
	Attrs      ElementAttrs
}

// PaintImage is one image-table entry. Key is a TextureStore key; bound keys also name a media asset.
type PaintImage struct {
	Key         string
	Type        assets.AssetType
	Bound       bool
	Exact       bool
	Fit         style.ObjectFit
	Position    [2]layout.Offset
	Background  bool
	Repeat      style.BackgroundRepeat
	Size        layout.Point
	Slice       style.Insets
	Width       style.Insets
	Fill        bool
	SliceRepeat style.NineSliceRepeat
	Rendering   style.ImageRendering
}

// PaintText is one text-table entry. The font is resolved by the painter's FontSource.
type PaintText struct {
	Text string
	Font style.FontKey
}

// PaintValueField marks which animated values replace the static draw-op values.
type PaintValueField uint8

const (
	PaintValueOpacity PaintValueField = 1 << iota
	PaintValueBackground
	PaintValueBorder
	PaintValueText
	PaintValueTranslate
	PaintValueScale
)

// PaintValues is one node's animated paint values, indexed by DrawOp.Node.
type PaintValues struct {
	Fields     PaintValueField
	Opacity    float32
	Background style.Color
	Border     style.Color
	Text       style.Color
	Translate  layout.Point
	Scale      [2]float32
}

// DrawList is a reusable flat paint list for one laid-out tree.
type DrawList struct {
	Ops             []DrawOp
	Images          []PaintImage
	Texts           []PaintText
	Elements        []ElementDraw
	GoElements      []GoElement
	ElementAttrs    []ElementAttrs
	values          []PaintValues
	animated        int
	orders          [][]int32
	leafOps         []drawLeafOps
	subtreeOps      []drawLeafOps
	childOps        []drawChildOps
	boxStates       []drawBoxState
	boxRevisions    []uint64
	updateBoxes     []int32
	updateMarks     []uint64
	updatePaintOnly []bool
	updateClock     uint64
	updateHitChange bool
	hitContexts     []hitContext
	hitClips        []hitClipNode
	hitBuckets      []hitBucket
	hitFree         []int
	hitGrid         map[hitCell]int
	hitRefs         int
	hitValid        bool
	hitAttempted    bool
	nodeBounds      []layout.Rect
	nodeValid       []bool
	boundsReady     bool
	window          layout.Rect
	offsetNodes     []int32
	blockMarks      []uint64
	blockClock      uint64
}

type drawLeafOps struct {
	opStart, opEnd       int
	imageStart, imageEnd int
	textStart, textEnd   int
	valid                bool
}

type drawChildOps struct {
	opStart, opEnd int
	valid          bool
}

type drawBoxState struct {
	Out                 layout.Rect
	Content             layout.Rect
	Clip                layout.Rect
	ScrollSize          layout.Point
	Scrollbar           layout.Rect
	HorizontalScrollbar layout.Rect
	Border              style.Insets
	Translate           layout.Point
	Transform           style.Matrix
	TransformOrigin     layout.Point
	ObjectPosition      [2]layout.Offset
	BorderImageWidth    style.Insets
	BorderImageOutset   style.Insets
	Lines               int
	valid               bool
}

type drawBuilder struct {
	list         *DrawList
	tree         *layout.Tree
	nodes        []PaintNode
	ok           bool
	record       bool
	skipChildren bool
}

// Build rebuilds the list in paint order, reusing its slices. False reports an invalid tree or a named cap reached.
func (l *DrawList) Build(tree *layout.Tree, nodes []PaintNode) bool {
	l.Ops = l.Ops[:0]
	l.Images = l.Images[:0]
	l.Texts = l.Texts[:0]
	l.Elements = l.Elements[:0]
	l.GoElements = l.GoElements[:0]
	l.ElementAttrs = l.ElementAttrs[:0]
	l.values = l.values[:0]
	l.leafOps = l.leafOps[:0]
	l.subtreeOps = l.subtreeOps[:0]
	l.childOps = l.childOps[:0]
	l.boxStates = l.boxStates[:0]
	l.boxRevisions = l.boxRevisions[:0]
	l.updateBoxes = l.updateBoxes[:0]
	l.updateMarks = l.updateMarks[:0]
	l.updatePaintOnly = l.updatePaintOnly[:0]
	l.blockMarks = l.blockMarks[:0]
	l.hitValid = false
	l.hitAttempted = false
	l.boundsReady = false
	l.animated = 0
	b := drawBuilder{list: l, tree: tree, nodes: nodes, ok: true, record: true}
	if tree == nil || len(tree.Boxes) == 0 {
		return true
	}
	if len(tree.Boxes) > maxNodes {
		return false
	}
	for index := range tree.Boxes {
		var node PaintNode
		if index < len(nodes) {
			node = nodes[index]
		}
		l.Elements = append(l.Elements, node.Element)
		l.GoElements = append(l.GoElements, node.GoElement)
		l.ElementAttrs = append(l.ElementAttrs, node.Attrs)
		l.values = append(l.values, PaintValues{})
		l.leafOps = append(l.leafOps, drawLeafOps{})
		l.subtreeOps = append(l.subtreeOps, drawLeafOps{})
		l.childOps = append(l.childOps, drawChildOps{})
		l.boxStates = append(l.boxStates, drawBoxState{})
		l.boxRevisions = append(l.boxRevisions, tree.Boxes[index].Revision)
		l.updateMarks = append(l.updateMarks, 0)
		l.updatePaintOnly = append(l.updatePaintOnly, false)
		l.blockMarks = append(l.blockMarks, 0)
	}
	b.box(0, 0)
	if !b.ok {
		return false
	}
	l.window = tree.Boxes[0].Out
	l.rebuildHitIndex()
	return true
}

func (b *drawBuilder) box(index int32, depth int) {
	if !b.ok || depth >= maxPaintDepth || index < 0 || int(index) >= len(b.tree.Boxes) {
		b.ok = false
		return
	}
	box := &b.tree.Boxes[index]
	s := box.Style
	if s == nil || s.Display == style.DisplayNone || s.Opacity <= 0 {
		return
	}
	opStart := len(b.list.Ops)
	imageStart := len(b.list.Images)
	textStart := len(b.list.Texts)
	node := b.paintNode(index)
	transform := box.Transform
	origin := box.TransformOrigin
	if transform == (style.Matrix{}) {
		transform = style.IdentityMatrix()
		origin = layout.Point{X: box.Out.X + box.Out.W/2, Y: box.Out.Y + box.Out.H/2}
	}
	transformed := box.Translate != (layout.Point{}) || s.Scale != [2]float32{1, 1} || !transform.IsIdentity()
	if transformed {
		b.emit(DrawOp{Kind: DrawPushTransform, Node: index, Rect: box.Out, Translate: box.Translate, Scale: s.Scale,
			Transform: transform, Origin: origin})
	}
	if s.Opacity < 1 {
		b.emit(DrawOp{Kind: DrawPushOpacity, Node: index, Opacity: s.Opacity})
	}
	b.shadows(index, box, false)
	clipped := s.Overflow != style.OverflowVisible
	if clipped {
		b.emit(DrawOp{Kind: DrawPushClip, Node: index, Rect: box.Clip})
	}
	b.background(index, box, node)
	b.shadows(index, box, true)
	b.border(index, box, node)
	b.content(index, box, node)
	childStart := len(b.list.Ops)
	if !b.skipChildren {
		for _, kid := range b.childOrder(index, depth) {
			b.box(kid, depth+1)
		}
	}
	if b.record {
		b.list.childOps[index] = drawChildOps{opStart: childStart, opEnd: len(b.list.Ops), valid: true}
	}
	if clipped {
		b.emit(DrawOp{Kind: DrawPopClip, Node: index})
	}
	b.scrollbars(index, box)
	b.outline(index, box)
	if s.Opacity < 1 {
		b.emit(DrawOp{Kind: DrawPopOpacity, Node: index})
	}
	if transformed {
		b.emit(DrawOp{Kind: DrawPopTransform, Node: index})
	}
	if b.record {
		block := drawLeafOps{
			opStart: opStart, opEnd: len(b.list.Ops),
			imageStart: imageStart, imageEnd: len(b.list.Images),
			textStart: textStart, textEnd: len(b.list.Texts), valid: true,
		}
		b.list.subtreeOps[index] = block
		if len(box.Kids) == 0 {
			b.list.leafOps[index] = block
		}
		b.list.boxStates[index] = makeDrawBoxState(box)
	}
}

func makeDrawBoxState(box *layout.Box) drawBoxState {
	return drawBoxState{
		Out: box.Out, Content: box.Content, Clip: box.Clip, ScrollSize: box.ScrollSize,
		Scrollbar: box.Scrollbar, HorizontalScrollbar: box.HorizontalScrollbar, Border: box.Border,
		Translate: box.Translate, Transform: box.Transform, TransformOrigin: box.TransformOrigin,
		ObjectPosition: box.ObjectPosition, BorderImageWidth: box.BorderImageWidth,
		BorderImageOutset: box.BorderImageOutset, Lines: len(box.Lines), valid: true,
	}
}

// UpdateBlocks replaces changed boxes or one changed subtree and reports whether a full rebuild is needed.
func (l *DrawList) UpdateBlocks(tree *layout.Tree, nodes []PaintNode, changed []int32, scratch *DrawList) bool {
	if l == nil || tree == nil || scratch == nil || len(l.leafOps) != len(tree.Boxes) || len(l.subtreeOps) != len(tree.Boxes) ||
		len(l.childOps) != len(tree.Boxes) || len(l.boxStates) != len(tree.Boxes) || len(l.boxRevisions) != len(tree.Boxes) || len(l.values) != len(tree.Boxes) ||
		len(l.updateMarks) != len(tree.Boxes) || len(l.updatePaintOnly) != len(tree.Boxes) || len(l.blockMarks) != len(tree.Boxes) {
		return false
	}
	l.updateClock++
	if l.updateClock == 0 {
		clear(l.updateMarks)
		l.updateClock = 1
	}
	l.updateBoxes = l.updateBoxes[:0]
	clear(l.updatePaintOnly)
	l.updateHitChange = false
	for _, index := range changed {
		l.addUpdateBox(index)
	}
	for index := range tree.Boxes {
		box := &tree.Boxes[index]
		state := l.boxStates[index]
		oldRevision := l.boxRevisions[index]
		l.boxRevisions[index] = box.Revision
		l.setValues(int32(index), PaintValues{})
		if !state.valid {
			if box.Style == nil || box.Style.Display == style.DisplayNone || box.Style.Opacity <= 0 {
				l.boxStates[index] = drawBoxState{}
				continue
			}
			return false
		}
		l.updatePaintOnly[index] = oldRevision == box.Revision && state.Out == box.Out
		if oldRevision == box.Revision && state.Out == box.Out {
			l.boxStates[index] = makeDrawBoxState(box)
			continue
		}
		next := makeDrawBoxState(box)
		if state != next {
			l.addUpdateBox(int32(index))
		}
		l.boxStates[index] = next
	}
	if len(l.updateBoxes) == 1 {
		index := l.updateBoxes[0]
		if len(tree.Boxes[index].Kids) > 0 && !l.updatePaintOnly[index] {
			return l.updateSubtree(tree, nodes, index, scratch)
		}
	}
	for _, index := range l.updateBoxes {
		if !l.updatePaintBox(tree, nodes, index, scratch) {
			return false
		}
	}
	if l.updateHitChange {
		l.hitValid = false
		l.hitAttempted = false
		l.boundsReady = false
	}
	return true
}

// UpdatePaintBlocks patches only the supplied boxes when the caller has not
// run layout. Unlike UpdateBlocks, it does not walk or clear every box.
func (l *DrawList) UpdatePaintBlocks(tree *layout.Tree, nodes []PaintNode, changed []int32, scratch *DrawList) bool {
	if l == nil || tree == nil || scratch == nil || len(l.leafOps) != len(tree.Boxes) || len(l.subtreeOps) != len(tree.Boxes) ||
		len(l.childOps) != len(tree.Boxes) || len(l.boxStates) != len(tree.Boxes) || len(l.boxRevisions) != len(tree.Boxes) || len(l.values) != len(tree.Boxes) ||
		len(l.updateMarks) != len(tree.Boxes) || len(l.updatePaintOnly) != len(tree.Boxes) || len(l.blockMarks) != len(tree.Boxes) || l.animated != 0 {
		return l.UpdateBlocks(tree, nodes, changed, scratch)
	}
	l.updateClock++
	if l.updateClock == 0 {
		clear(l.updateMarks)
		l.updateClock = 1
	}
	l.updateBoxes = l.updateBoxes[:0]
	l.updateHitChange = false
	for _, index := range changed {
		l.addUpdateBox(index)
	}
	for _, index := range l.updateBoxes {
		if index < 0 || int(index) >= len(tree.Boxes) {
			return false
		}
		box := &tree.Boxes[index]
		state := l.boxStates[index]
		oldRevision := l.boxRevisions[index]
		l.boxRevisions[index] = box.Revision
		l.setValues(index, PaintValues{})
		if !state.valid {
			return false
		}
		l.updatePaintOnly[index] = oldRevision == box.Revision && state.Out == box.Out
		l.boxStates[index] = makeDrawBoxState(box)
	}
	if len(l.updateBoxes) == 1 {
		index := l.updateBoxes[0]
		if len(tree.Boxes[index].Kids) > 0 && !l.updatePaintOnly[index] {
			return l.updateSubtree(tree, nodes, index, scratch)
		}
	}
	for _, index := range l.updateBoxes {
		if !l.updatePaintBox(tree, nodes, index, scratch) {
			return false
		}
	}
	if l.updateHitChange {
		l.hitValid = false
		l.hitAttempted = false
		l.boundsReady = false
	}
	return true
}

func (l *DrawList) updatePaintBox(tree *layout.Tree, nodes []PaintNode, index int32, scratch *DrawList) bool {
	if l.updatePaintOnly[index] && l.updateSingle(tree, nodes, index, scratch) {
		return true
	}
	if !l.updatePaintOnly[index] && l.updateLeaf(tree, nodes, index, scratch) {
		return true
	}
	return l.updateSubtree(tree, nodes, index, scratch)
}

func (l *DrawList) addUpdateBox(index int32) {
	if index < 0 || int(index) >= len(l.boxStates) || l.updateMarks[index] == l.updateClock {
		return
	}
	l.updateMarks[index] = l.updateClock
	l.updateBoxes = append(l.updateBoxes, index)
}

func (l *DrawList) updateLeaf(tree *layout.Tree, nodes []PaintNode, index int32, scratch *DrawList) bool {
	leaf := l.leafOps[index]
	if !leaf.valid {
		return false
	}
	scratch.Ops = scratch.Ops[:0]
	scratch.Images = scratch.Images[:0]
	scratch.Texts = scratch.Texts[:0]
	builder := drawBuilder{list: scratch, tree: tree, nodes: nodes, ok: true}
	builder.box(index, 0)
	if !builder.ok || len(scratch.Ops) != leaf.opEnd-leaf.opStart ||
		len(scratch.Images) != leaf.imageEnd-leaf.imageStart || len(scratch.Texts) != leaf.textEnd-leaf.textStart {
		return false
	}
	for offset, op := range scratch.Ops {
		current := l.Ops[leaf.opStart+offset]
		if current.Kind != op.Kind || current.Node != op.Node {
			return false
		}
	}
	for offset, op := range scratch.Ops {
		if hitOpChanged(l.Ops[leaf.opStart+offset], op) {
			l.updateHitChange = true
		}
		switch op.Kind {
		case DrawImage, DrawNineSlice, DrawTiled:
			op.Image += int32(leaf.imageStart)
		case DrawText:
			op.Text += int32(leaf.textStart)
		}
		l.Ops[leaf.opStart+offset] = op
	}
	copy(l.Images[leaf.imageStart:leaf.imageEnd], scratch.Images)
	copy(l.Texts[leaf.textStart:leaf.textEnd], scratch.Texts)
	var node PaintNode
	if int(index) < len(nodes) {
		node = nodes[index]
	}
	l.Elements[index] = node.Element
	l.GoElements[index] = node.GoElement
	l.ElementAttrs[index] = node.Attrs
	return true
}

// updateSingle replaces only the changed box's ops when a paint-only revision leaves its children untouched.
func (l *DrawList) updateSingle(tree *layout.Tree, nodes []PaintNode, index int32, scratch *DrawList) bool {
	old := l.subtreeOps[index]
	if !old.valid || old.opStart < 0 || old.opEnd < old.opStart || old.opEnd > len(l.Ops) {
		return false
	}
	scratch.Ops = scratch.Ops[:0]
	scratch.Images = scratch.Images[:0]
	scratch.Texts = scratch.Texts[:0]
	builder := drawBuilder{list: scratch, tree: tree, nodes: nodes, ok: true, skipChildren: true}
	builder.box(index, 0)
	if !builder.ok {
		return false
	}
	oldPos := old.opStart
	for opIndex := range scratch.Ops {
		op := scratch.Ops[opIndex]
		for oldPos < old.opEnd && l.Ops[oldPos].Node != index {
			oldPos++
		}
		if oldPos >= old.opEnd {
			return false
		}
		current := l.Ops[oldPos]
		if current.Kind != op.Kind || current.Node != op.Node {
			return false
		}
		switch op.Kind {
		case DrawImage, DrawNineSlice, DrawTiled:
			if op.Image < 0 || int(op.Image) >= len(scratch.Images) || current.Image < 0 || int(current.Image) >= len(l.Images) {
				return false
			}
		case DrawText:
			if op.Text < 0 || int(op.Text) >= len(scratch.Texts) || current.Text < 0 || int(current.Text) >= len(l.Texts) {
				return false
			}
		}
		oldPos++
	}
	for ; oldPos < old.opEnd; oldPos++ {
		if l.Ops[oldPos].Node == index {
			return false
		}
	}
	oldPos = old.opStart
	for opIndex := range scratch.Ops {
		for oldPos < old.opEnd && l.Ops[oldPos].Node != index {
			oldPos++
		}
		current := l.Ops[oldPos]
		op := scratch.Ops[opIndex]
		switch op.Kind {
		case DrawImage, DrawNineSlice, DrawTiled:
			l.Images[current.Image] = scratch.Images[op.Image]
			op.Image = current.Image
		case DrawText:
			l.Texts[current.Text] = scratch.Texts[op.Text]
			op.Text = current.Text
		}
		if hitOpChanged(current, op) {
			l.updateHitChange = true
		}
		if current != op {
			l.Ops[oldPos] = op
		}
		oldPos++
	}
	var node PaintNode
	if int(index) < len(nodes) {
		node = nodes[index]
	}
	l.Elements[index] = node.Element
	l.GoElements[index] = node.GoElement
	l.ElementAttrs[index] = node.Attrs
	l.boxStates[index] = makeDrawBoxState(&tree.Boxes[index])
	return true
}

func (l *DrawList) updateSubtree(tree *layout.Tree, nodes []PaintNode, index int32, scratch *DrawList) bool {
	old := l.subtreeOps[index]
	if !old.valid || old.opStart < 0 || old.opEnd < old.opStart || old.opEnd > len(l.Ops) {
		return false
	}
	scratch.Ops = scratch.Ops[:0]
	scratch.Images = scratch.Images[:0]
	scratch.Texts = scratch.Texts[:0]
	scratch.leafOps = resizeDrawSlice(scratch.leafOps, len(tree.Boxes))
	scratch.subtreeOps = resizeDrawSlice(scratch.subtreeOps, len(tree.Boxes))
	scratch.childOps = resizeDrawSlice(scratch.childOps, len(tree.Boxes))
	scratch.boxStates = resizeDrawSlice(scratch.boxStates, len(tree.Boxes))
	clear(scratch.leafOps)
	clear(scratch.subtreeOps)
	clear(scratch.childOps)
	clear(scratch.boxStates)
	builder := drawBuilder{list: scratch, tree: tree, nodes: nodes, ok: true, record: true}
	builder.box(index, 0)
	if !builder.ok || !scratch.subtreeOps[index].valid {
		return false
	}
	for opIndex := range scratch.Ops {
		op := &scratch.Ops[opIndex]
		switch op.Kind {
		case DrawImage, DrawNineSlice, DrawTiled:
			op.Image += int32(old.imageStart)
		case DrawText:
			op.Text += int32(old.textStart)
		}
	}
	opDelta := len(scratch.Ops) - (old.opEnd - old.opStart)
	imageDelta := len(scratch.Images) - (old.imageEnd - old.imageStart)
	textDelta := len(scratch.Texts) - (old.textEnd - old.textStart)
	for opIndex := old.opEnd; opIndex < len(l.Ops); opIndex++ {
		op := &l.Ops[opIndex]
		switch op.Kind {
		case DrawImage, DrawNineSlice, DrawTiled:
			op.Image += int32(imageDelta)
		case DrawText:
			op.Text += int32(textDelta)
		}
	}
	l.Ops = slices.Replace(l.Ops, old.opStart, old.opEnd, scratch.Ops...)
	l.Images = slices.Replace(l.Images, old.imageStart, old.imageEnd, scratch.Images...)
	l.Texts = slices.Replace(l.Texts, old.textStart, old.textEnd, scratch.Texts...)

	l.blockClock++
	if l.blockClock == 0 {
		clear(l.blockMarks)
		l.blockClock = 1
	}
	l.offsetNodes = l.offsetNodes[:0]
	l.offsetNodes = append(l.offsetNodes, index)
	for len(l.offsetNodes) > 0 {
		last := len(l.offsetNodes) - 1
		node := l.offsetNodes[last]
		l.offsetNodes = l.offsetNodes[:last]
		if node < 0 || int(node) >= len(tree.Boxes) {
			return false
		}
		l.blockMarks[node] = l.blockClock
		l.offsetNodes = append(l.offsetNodes, tree.Boxes[node].Kids...)
	}
	for node := range tree.Boxes {
		if l.blockMarks[node] == l.blockClock {
			l.copySubtreeNode(tree, nodes, int32(node), scratch, old.opStart, old.imageStart, old.textStart)
			continue
		}
		l.subtreeOps[node] = shiftOutsideBlock(l.subtreeOps[node], old, opDelta, imageDelta, textDelta)
		l.leafOps[node] = shiftOutsideBlock(l.leafOps[node], old, opDelta, imageDelta, textDelta)
		l.childOps[node] = shiftOutsideChildren(l.childOps[node], old, opDelta)
	}
	l.hitValid = false
	l.hitAttempted = false
	l.boundsReady = false
	return true
}

func (l *DrawList) copySubtreeNode(tree *layout.Tree, nodes []PaintNode, node int32, scratch *DrawList, opBase, imageBase, textBase int) {
	l.subtreeOps[node] = offsetDrawBlock(scratch.subtreeOps[node], opBase, imageBase, textBase)
	l.leafOps[node] = offsetDrawBlock(scratch.leafOps[node], opBase, imageBase, textBase)
	child := scratch.childOps[node]
	if child.valid {
		child.opStart += opBase
		child.opEnd += opBase
	}
	l.childOps[node] = child
	l.boxStates[node] = scratch.boxStates[node]
	l.boxRevisions[node] = tree.Boxes[node].Revision
	var paint PaintNode
	if int(node) < len(nodes) {
		paint = nodes[node]
	}
	l.Elements[node] = paint.Element
	l.GoElements[node] = paint.GoElement
	l.ElementAttrs[node] = paint.Attrs
}

func offsetDrawBlock(block drawLeafOps, opBase, imageBase, textBase int) drawLeafOps {
	if !block.valid {
		return drawLeafOps{}
	}
	block.opStart += opBase
	block.opEnd += opBase
	block.imageStart += imageBase
	block.imageEnd += imageBase
	block.textStart += textBase
	block.textEnd += textBase
	return block
}

func shiftOutsideBlock(block, old drawLeafOps, opDelta, imageDelta, textDelta int) drawLeafOps {
	if !block.valid {
		return block
	}
	switch {
	case block.opStart >= old.opEnd:
		block.opStart += opDelta
		block.opEnd += opDelta
		block.imageStart += imageDelta
		block.imageEnd += imageDelta
		block.textStart += textDelta
		block.textEnd += textDelta
	case block.opEnd > old.opStart:
		block.opEnd += opDelta
		block.imageEnd += imageDelta
		block.textEnd += textDelta
	}
	return block
}

func shiftOutsideChildren(block drawChildOps, old drawLeafOps, delta int) drawChildOps {
	if !block.valid {
		return block
	}
	if block.opStart >= old.opEnd {
		block.opStart += delta
		block.opEnd += delta
	} else if block.opEnd > old.opStart {
		block.opEnd += delta
	}
	return block
}

func hitOpChanged(before, after DrawOp) bool {
	return before.Rect != after.Rect || before.Opacity != after.Opacity || before.Translate != after.Translate ||
		before.Scale != after.Scale || before.Transform != after.Transform || before.Origin != after.Origin
}

// OffsetChildren moves an already-built subtree without rebuilding its draw ops.
func (l *DrawList) OffsetChildren(tree *layout.Tree, index int32, delta layout.Point) bool {
	if l == nil || tree == nil || delta == (layout.Point{}) || index < 0 || int(index) >= len(tree.Boxes) || len(l.boxStates) != len(tree.Boxes) {
		return false
	}
	sticky := tree.HasSticky()
	opStart, opEnd := 0, len(l.Ops)
	if !sticky {
		if int(index) >= len(l.childOps) {
			return false
		}
		block := l.childOps[index]
		if !block.valid || block.opStart < 0 || block.opEnd < block.opStart || block.opEnd > len(l.Ops) {
			return false
		}
		opStart, opEnd = block.opStart, block.opEnd
	}
	layout.OffsetChildren(tree, index, delta)
	for opIndex := opStart; opIndex < opEnd; opIndex++ {
		op := &l.Ops[opIndex]
		move := delta
		if sticky {
			if op.Node < 0 || int(op.Node) >= len(l.boxStates) {
				continue
			}
			before := l.boxStates[op.Node]
			if !before.valid {
				continue
			}
			box := &tree.Boxes[op.Node]
			move = layout.Point{X: box.Out.X - before.Out.X, Y: box.Out.Y - before.Out.Y}
		}
		if move == (layout.Point{}) {
			continue
		}
		switch op.Kind {
		case DrawPopTransform, DrawPopClip, DrawPopOpacity, DrawPushOpacity:
			continue
		}
		op.Rect.X += move.X
		op.Rect.Y += move.Y
		if op.Kind == DrawPushTransform {
			op.Origin.X += move.X
			op.Origin.Y += move.Y
		}
	}
	for index := range tree.Boxes {
		l.boxStates[index] = makeDrawBoxState(&tree.Boxes[index])
	}
	l.hitValid = false
	l.hitAttempted = false
	l.boundsReady = false
	return true
}

func (b *drawBuilder) paintNode(index int32) PaintNode {
	if int(index) >= len(b.nodes) {
		return PaintNode{}
	}
	return b.nodes[index]
}

func (b *drawBuilder) background(index int32, box *layout.Box, node PaintNode) {
	s := box.Style
	if s.Background.Color.A != 0 && box.Out.W > 0 && box.Out.H > 0 {
		kind := DrawFill
		if s.Radius > 0 {
			kind = DrawRoundFill
		}
		b.emit(DrawOp{Kind: kind, Node: index, Rect: box.Out, Color: s.Background.Color, Radius: s.Radius})
	}
	if len(box.Backgrounds) == 0 {
		return
	}
	for layerIndex := len(box.Backgrounds) - 1; layerIndex >= 0; layerIndex-- {
		layer := &box.Backgrounds[layerIndex]
		if layer.Gradient != nil {
			b.emit(DrawOp{Kind: DrawGradient, Node: index, Rect: box.Out, Radius: s.Radius,
				Gradient: layer.Gradient, BackgroundSize: layer.Size, BackgroundPosition: layer.Position, Repeat: layer.Repeat})
			continue
		}
		b.backgroundImage(index, box, node, layer.Image, layer.Repeat, layer.Size, layer.Position)
	}
}

func (b *drawBuilder) backgroundImage(index int32, box *layout.Box, node PaintNode, key string, repeat style.BackgroundRepeat, size layout.Point, position [2]layout.Offset) {
	if key == "" {
		return
	}
	image := PaintImage{
		Key: key, Type: node.ImageType, Bound: node.ImageBound, Exact: node.ImageExact,
		Fit: style.ObjectFitFill, Position: position, Background: true, Repeat: repeat,
		Size: size, Rendering: box.Style.ImageRendering,
	}
	kind := DrawImage
	if repeat != style.BackgroundRepeatNone {
		kind = DrawTiled
	}
	b.emitImage(DrawOp{Kind: kind, Node: index, Rect: box.Out}, image)
}

func (b *drawBuilder) shadows(index int32, box *layout.Box, inset bool) {
	for shadowIndex := len(box.Shadows) - 1; shadowIndex >= 0; shadowIndex-- {
		shadow := &box.Shadows[shadowIndex]
		if shadow.Inset != inset || shadow.Color.A == 0 {
			continue
		}
		if inset {
			radius := max(0, box.Style.Radius-max(box.Border.Top, box.Border.Right, box.Border.Bottom, box.Border.Left))
			b.emit(DrawOp{Kind: DrawShadow, Node: index, Rect: box.Clip, Color: shadow.Color, Radius: radius,
				ShadowOffset: layout.Point{X: shadow.OffsetX, Y: shadow.OffsetY}, Blur: shadow.Blur, Spread: shadow.Spread, Inset: true})
			continue
		}
		r := box.Out
		r.X += shadow.OffsetX - shadow.Spread
		r.Y += shadow.OffsetY - shadow.Spread
		r.W += 2 * shadow.Spread
		r.H += 2 * shadow.Spread
		b.emit(DrawOp{Kind: DrawShadow, Node: index, Rect: r, Color: shadow.Color,
			Radius: max(0, box.Style.Radius+shadow.Spread), Blur: shadow.Blur})
	}
}

func (b *drawBuilder) border(index int32, box *layout.Box, node PaintNode) {
	s := box.Style
	if s.BorderImage.Source != "" {
		image := PaintImage{
			Key: s.BorderImage.Source, Type: node.ImageType, Bound: node.ImageBound, Exact: node.ImageExact,
			Slice: s.BorderImage.Slice, Width: box.BorderImageWidth, Fill: s.BorderImage.Fill,
			SliceRepeat: s.BorderImage.Repeat, Rendering: s.ImageRendering,
		}
		r := box.Out
		r.X -= box.BorderImageOutset.Left
		r.Y -= box.BorderImageOutset.Top
		r.W += box.BorderImageOutset.Left + box.BorderImageOutset.Right
		r.H += box.BorderImageOutset.Top + box.BorderImageOutset.Bottom
		b.emitImage(DrawOp{Kind: DrawNineSlice, Node: index, Rect: r, Slice: s.BorderImage.Slice, Border: box.BorderImageWidth}, image)
		return
	}
	widths := [paintBoxSides]float32{box.Border.Top, box.Border.Right, box.Border.Bottom, box.Border.Left}
	colors := [paintBoxSides]style.Color{
		s.BorderColors[paintTopSide], s.BorderColors[paintRightSide],
		s.BorderColors[paintBottomSide], s.BorderColors[paintLeftSide],
	}
	styles := [paintBoxSides]style.BorderStyle{
		s.BorderStyles[paintTopSide], s.BorderStyles[paintRightSide],
		s.BorderStyles[paintBottomSide], s.BorderStyles[paintLeftSide],
	}
	if s.Radius > 0 && uniformBorder(widths, colors, styles) {
		b.emit(DrawOp{Kind: DrawBorder, Node: index, Rect: box.Out, Color: colors[paintTopSide], Radius: s.Radius,
			Border: box.Border, BorderStyle: styles[paintTopSide]})
		return
	}
	rects := borderEdgeRects(box.Out, box.Border)
	for side := 0; side < len(rects); side++ {
		if widths[side] <= 0 || colors[side].A == 0 || styles[side] == style.BorderNone {
			continue
		}
		b.emit(DrawOp{Kind: DrawBorder, Node: index, Rect: rects[side], Color: colors[side], BorderStyle: styles[side]})
	}
}

func uniformBorder(widths [paintBoxSides]float32, colors [paintBoxSides]style.Color, styles [paintBoxSides]style.BorderStyle) bool {
	for side := 1; side < len(widths); side++ {
		if widths[side] != widths[paintTopSide] || colors[side] != colors[paintTopSide] || styles[side] != styles[paintTopSide] {
			return false
		}
	}
	return widths[paintTopSide] > 0 && colors[paintTopSide].A != 0 && styles[paintTopSide] != style.BorderNone
}

func borderEdgeRects(out layout.Rect, in style.Insets) [paintBoxSides]layout.Rect {
	return [paintBoxSides]layout.Rect{
		{X: out.X, Y: out.Y, W: out.W, H: in.Top},
		{X: out.X + out.W - in.Right, Y: out.Y + in.Top, W: in.Right, H: max(0, out.H-in.Top-in.Bottom)},
		{X: out.X, Y: out.Y + out.H - in.Bottom, W: out.W, H: in.Bottom},
		{X: out.X, Y: out.Y + in.Top, W: in.Left, H: max(0, out.H-in.Top-in.Bottom)},
	}
}

func (b *drawBuilder) content(index int32, box *layout.Box, node PaintNode) {
	if node.Image != "" {
		image := PaintImage{
			Key: node.Image, Type: node.ImageType, Bound: node.ImageBound, Exact: node.ImageExact,
			Fit: box.Style.ObjectFit, Position: box.ObjectPosition, Rendering: box.Style.ImageRendering,
		}
		b.emitImage(DrawOp{Kind: DrawImage, Node: index, Rect: box.Content}, image)
	}
	if node.Element == nil && node.GoElement == nil {
		for lineIndex := range box.Lines {
			line := &box.Lines[lineIndex]
			if len(line.Runs) == 0 {
				if line.Text != "" {
					b.emitText(DrawOp{Kind: DrawText, Node: index, Rect: line.Out, Color: box.Style.Color},
						PaintText{Text: line.Text, Font: box.Style.Font})
				}
				continue
			}
			for runIndex := range line.Runs {
				run := &line.Runs[runIndex]
				color := box.Style.Color
				font := box.Style.Font
				if run.Style != nil {
					color = run.Style.Color
					font = run.Style.Font
				}
				b.emitText(DrawOp{Kind: DrawText, Node: index, Rect: run.Out, Color: color}, PaintText{Text: run.Text, Font: font})
			}
		}
	}
	if node.Element != nil || node.GoElement != nil {
		b.emit(DrawOp{Kind: DrawWidget, Node: index, Rect: box.Content, Color: box.Style.Color, Font: box.Style.Font})
	}
}

func (b *drawBuilder) childOrder(index int32, depth int) []int32 {
	for len(b.list.orders) <= depth {
		b.list.orders = append(b.list.orders, nil)
	}
	order := b.list.orders[depth][:0]
	for _, kid := range b.tree.Boxes[index].Kids {
		if kid < 0 || int(kid) >= len(b.tree.Boxes) {
			b.ok = false
			return nil
		}
		order = append(order, kid)
	}
	ordered := true
	for index := 1; index < len(order); index++ {
		if compareZIndex(b.tree.Boxes[order[index-1]].Style, b.tree.Boxes[order[index]].Style) > 0 {
			ordered = false
			break
		}
	}
	if !ordered {
		slices.SortStableFunc(order, func(a, c int32) int {
			return compareZIndex(b.tree.Boxes[a].Style, b.tree.Boxes[c].Style)
		})
	}
	b.list.orders[depth] = order
	return order
}

func compareZIndex(a, b *style.Computed) int {
	if a == nil || b == nil {
		return 0
	}
	return cmp.Compare(a.ZIndex, b.ZIndex)
}

func (l *DrawList) hasAnimatedValues() bool { return l.animated != 0 }

func (l *DrawList) setValues(node int32, values PaintValues) {
	previous := l.values[node]
	if previous.Fields == 0 && values.Fields != 0 {
		l.animated++
	} else if previous.Fields != 0 && values.Fields == 0 {
		l.animated--
	}
	l.values[node] = values
}

func (l *DrawList) opAt(index int, animated *DrawOp) *DrawOp {
	op := &l.Ops[index]
	if op.Node < 0 || int(op.Node) >= len(l.values) || l.values[op.Node].Fields == 0 {
		return op
	}
	*animated = *op
	applyPaintValues(l, animated)
	return animated
}

func applyPaintValues(list *DrawList, op *DrawOp) {
	if op.Node < 0 || int(op.Node) >= len(list.values) {
		return
	}
	values := list.values[op.Node]
	if op.Kind == DrawPushOpacity && values.Fields&PaintValueOpacity != 0 {
		op.Opacity = values.Opacity
	}
	if op.Kind == DrawPushTransform {
		if values.Fields&PaintValueTranslate != 0 {
			op.Translate = values.Translate
		}
		if values.Fields&PaintValueScale != 0 {
			op.Scale = values.Scale
		}
	}
	switch op.Kind {
	case DrawFill, DrawRoundFill:
		if values.Fields&PaintValueBackground != 0 {
			op.Color = values.Background
		}
	case DrawBorder:
		if values.Fields&PaintValueBorder != 0 {
			op.Color = values.Border
		}
	case DrawText, DrawWidget:
		if values.Fields&PaintValueText != 0 {
			op.Color = values.Text
		}
	}
}

func (b *drawBuilder) emit(op DrawOp) {
	if !b.ok {
		return
	}
	if len(b.list.Ops) >= maxDrawOps {
		b.ok = false
		return
	}
	b.list.Ops = append(b.list.Ops, op)
}

func (b *drawBuilder) emitImage(op DrawOp, image PaintImage) {
	if !b.ok || len(b.list.Images) >= maxDrawImages {
		b.ok = false
		return
	}
	op.Image = int32(len(b.list.Images))
	b.list.Images = append(b.list.Images, image)
	b.emit(op)
}

func (b *drawBuilder) emitText(op DrawOp, text PaintText) {
	if !b.ok || len(b.list.Texts) >= maxDrawTexts {
		b.ok = false
		return
	}
	op.Text = int32(len(b.list.Texts))
	b.list.Texts = append(b.list.Texts, text)
	b.emit(op)
}
