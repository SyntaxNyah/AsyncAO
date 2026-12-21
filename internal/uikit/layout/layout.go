// Package layout turns computed styles into box rectangles. It is SDL-free.
package layout

import "github.com/SyntaxNyah/AsyncAO/internal/uikit/style"

const (
	boxSides                 = 4
	defaultRootFontSize      = 16
	unwrappedWidth           = -1
	maxGridTracks            = 256
	autoPaintLength          = -1
	layoutCacheWays          = 4
	maxScrollbarLayoutPasses = 3
)

// ScrollbarWidthPx and ScrollbarThinWidthPx are the classic scrollbar lane widths in logical pixels.
const (
	ScrollbarWidthPx     = 12
	ScrollbarThinWidthPx = 6
)

const (
	topSide = iota
	rightSide
	bottomSide
	leftSide
)

// Rect is a border box in logical units.
type Rect struct{ X, Y, W, H float32 }

// Point is a pair of logical distances.
type Point struct{ X, Y float32 }

// Offset is a resolved length, or a fraction of the space left after image fitting.
type Offset struct {
	Value    float32
	Fraction bool
}

// Scroll holds each box's scroll offset, indexed by its index in Tree.Boxes.
type Scroll []Point

// TextMeasurer is the font pipeline layout is handed. A negative wrapW measures
// one unwrapped line.
type TextMeasurer interface {
	Measure(font style.FontKey, text string, wrapW float32) (w, h float32)
	MinContent(font style.FontKey, text string) float32
	LineHeight(font style.FontKey) float32
}

// GlyphMeasurer measures a glyph's actual bounds for font-relative CSS units.
type GlyphMeasurer interface {
	GlyphSize(font style.FontKey, text string) (w, h float32, ok bool)
}

// TextSpan assigns a style to a byte range of a paragraph or one of its lines.
// Paragraph spans are sorted, non-overlapping ranges in Box.Text.
type TextSpan struct {
	Start, End int32
	Style      *style.Computed
}

// Line is one wrapped paragraph line. Text excludes a trailing ellipsis.
type Line struct {
	Text     string
	Spans    []TextSpan
	Runs     []TextRun
	Out      Rect
	Width    float32
	Height   float32
	Ellipsis bool
	start    int32
}

// TextRun is one same-style part of a line, positioned by layout.
type TextRun struct {
	Text  string
	Style *style.Computed
	Out   Rect
}

// ResolvedShadow is one box shadow in logical units.
type ResolvedShadow struct {
	OffsetX, OffsetY float32
	Blur, Spread     float32
	Color            style.Color
	Inset            bool
}

// ResolvedBackground is one background layer in logical units.
type ResolvedBackground struct {
	Image    string
	Gradient *style.Gradient
	Repeat   style.BackgroundRepeat
	Size     Point
	Position [2]Offset
}

// Box is one laid-out element. Text is paragraph content; paragraph children
// are represented by Spans rather than laid out as separate boxes.
type Box struct {
	Style    *style.Computed
	Revision uint64
	// IntrinsicRevision changes only when the box's size contribution may change.
	IntrinsicRevision   uint64
	Text                string
	Spans               []TextSpan
	Kids                []int32
	Out                 Rect
	Lines               []Line
	ScrollSize          Point
	Scrollbar           Rect
	HorizontalScrollbar Rect
	// Content and Clip are the content and padding boxes; Border holds logical edge widths.
	Content Rect
	Clip    Rect
	Border  style.Insets
	// Paint lengths are resolved here so painting never resolves style again.
	Translate         Point
	Transform         style.Matrix
	TransformOrigin   Point
	Measure           func(avail Rect) (w, h float32)
	ObjectPosition    [2]Offset
	BorderImageWidth  style.Insets
	BorderImageOutset style.Insets
	OutlineWidth      float32
	OutlineOffset     float32
	Shadows           []ResolvedShadow
	Backgrounds       []ResolvedBackground
	normal            Rect
	applied           Point
	normalValid       bool
	scratch           boxScratch
}

// Tree is a flat box tree. Box zero is the screen or viewport root.
type Tree struct {
	Boxes       []Box
	text        sharedTextCache
	hasSticky   bool
	hasAbsolute bool
	scroll      Scroll
	scrollbars  []scrollbarReservation
	viewport    Rect
	rootFont    float32
	dirty       []int32
	postDirty   bool
	managed     bool
}

// InvalidateText drops measurements cached under the previous faces or device scale.
func (t *Tree) InvalidateText() {
	t.text = sharedTextCache{}
	for index := range t.Boxes {
		t.Boxes[index].scratch.text.valid = false
	}
}

// HasSticky reports whether scrolling needs sticky positioning rather than only a draw-offset.
func (t *Tree) HasSticky() bool { return t != nil && t.hasSticky }

type layoutCacheEntry struct {
	revision uint64
	frame    frame
	scroll   Point
	valid    bool
}

type boxScratch struct {
	layoutGeneration             uint64
	layoutCache                  [layoutCacheWays]layoutCacheEntry
	layoutCacheNext              int
	items                        []flexItem
	lines                        []flexLine
	gridItems                    []gridItem
	columns                      []gridTrack
	rows                         []gridTrack
	areas                        []gridArea
	blockers                     []int32
	text                         textCache
	insets                       boxInsets
	insetCache                   boxInsets
	insetCacheBase               float32
	insetCacheGeneration         uint64
	intrinsicGeneration          uint64
	intrinsicRevision            uint64
	intrinsicViewport            Rect
	intrinsicRootFont            float32
	intrinsicDependent           bool
	intrinsicDependentRevision   uint64
	intrinsicDependentGeneration uint64
	intrinsicDependentValid      bool
	intrinsicValues              [2][2]float32
	intrinsicValid               [2][2]bool
	measureFreeGeneration        uint64
	measureFreeRevision          uint64
	measureFree                  bool
	paintKey                     paintCacheKey
	paintGeneration              uint64
	paintOrigin                  Point
	paintContaining              Rect
	staticPos                    Point
	widthDefinite                bool
	heightDefinite               bool
	lastFrame                    frame
	lastFrameValid               bool
	layoutDirty                  bool
	positionRevision             uint64
	positionValid                bool
	subtreeSticky                bool
	subtreeAbsolute              bool
}

type context struct {
	tree       *Tree
	measurer   TextMeasurer
	viewport   Rect
	rootFont   float32
	scroll     Scroll
	generation uint64
}

type frame struct {
	x, y            float32
	containing      Rect
	definiteH       bool
	forcedW         float32
	forcedH         float32
	hasForcedW      bool
	hasForcedH      bool
	forcedHDefinite bool
}

type boxInsets struct {
	padding [boxSides]float32
	border  [boxSides]float32
	margin  [boxSides]float32
}

type paintCacheKey struct {
	outW, outH               float32
	contentW, contentH       float32
	containingW, containingH float32
	definiteH                bool
}

type stackResult struct {
	width  float32
	height float32
}

func sameScroll(a, b Scroll) bool {
	if len(a) != len(b) {
		return false
	}
	for index := range a {
		if a[index] != b[index] {
			return false
		}
	}
	return true
}

func (t *Tree) cleanLayout(viewport Rect, sc Scroll) bool {
	if t.viewport != viewport || !sameScroll(t.scroll, sc) {
		return false
	}
	b := &t.Boxes[0]
	if b.Revision == 0 {
		return false
	}
	root := rootFrame(viewport)
	scroll := Point{}
	if len(sc) > 0 {
		scroll = sc[0]
	}
	rootClean := false
	for _, entry := range b.scratch.layoutCache {
		if entry.valid && entry.revision == b.Revision && entry.frame == root && entry.scroll == scroll {
			rootClean = true
			break
		}
	}
	if !rootClean {
		return false
	}
	if t.managed {
		return true
	}
	for index := 1; index < len(t.Boxes); index++ {
		b := &t.Boxes[index]
		if !b.scratch.lastFrameValid {
			continue
		}
		if b.Revision == 0 {
			t.InvalidateLayoutCaches()
			return false
		}
		found := false
		for _, entry := range b.scratch.layoutCache {
			if entry.valid && entry.revision == b.Revision {
				found = true
				break
			}
		}
		if !found {
			t.InvalidateLayoutCaches()
			return false
		}
	}
	return true
}

// Layout lays out dirty boxes in viewport, reusing box and text scratch space.
func Layout(t *Tree, viewport Rect, m TextMeasurer, sc Scroll) {
	if t == nil || len(t.Boxes) == 0 {
		return
	}
	layoutPass(t, viewport, m, sc, false)
	for range maxScrollbarLayoutPasses {
		if !t.updateScrollbarReservations() {
			return
		}
		t.InvalidateLayoutCaches()
		layoutPass(t, viewport, m, sc, true)
	}
}

func layoutPass(t *Tree, viewport Rect, m TextMeasurer, sc Scroll, force bool) {
	if t == nil || len(t.Boxes) == 0 {
		return
	}
	if t.dirty == nil {
		t.dirty = make([]int32, 0, len(t.Boxes))
	}
	hasDirty := len(t.dirty) != 0
	sameViewport := t.viewport == viewport
	sameScroll := sameScroll(t.scroll, sc)
	if !force && !hasDirty && !t.postDirty && sameViewport && sameScroll && t.cleanLayout(viewport, sc) {
		return
	}
	rootFont := float32(defaultRootFontSize)
	if root := t.Boxes[0].Style; root != nil && root.Font.Size > 0 {
		rootFont = root.Font.Size
	}
	t.viewport, t.rootFont = viewport, rootFont
	t.scroll = append(t.scroll[:0], sc...)
	postNeeded := force || !hasDirty || !sameViewport || !sameScroll || t.dirtyNeedsPost()
	hadSticky := t.hasSticky
	if hadSticky && postNeeded {
		restoreNormal(t)
	}
	t.Boxes[0].scratch.layoutGeneration++
	generation := t.Boxes[0].scratch.layoutGeneration
	c := context{tree: t, measurer: m, viewport: viewport, rootFont: rootFont, scroll: sc, generation: generation}
	root := rootFrame(viewport)
	absoluteRoot := t.Boxes[0].Style != nil && t.Boxes[0].Style.Position == style.PositionAbsolute
	incremental := !force && !absoluteRoot && hasDirty && sameViewport && sameScroll && c.cachedLayout(0, root)
	if incremental {
		incremental = c.layoutDirtyBoxes()
	}
	if !incremental {
		if absoluteRoot {
			c.layoutAbsolute(0, absoluteContext{rect: viewport, content: viewport, definite: true, valid: true, index: -1})
		} else {
			c.layoutBox(0, root)
		}
		postNeeded = true
	}
	if t.dirtyNeedsPost() {
		postNeeded = true
	}
	if postNeeded {
		if !absoluteRoot {
			c.placeAbsolutes(0, absoluteContext{})
		}
		if hadSticky {
			t.hasSticky = false
			c.snapshotNormal(0)
		} else if t.hasSticky {
			c.snapshotNormal(0)
		}
		if t.hasSticky {
			c.placeSticky(0, Point{}, stickyContext{})
		} else if hadSticky {
			clearNormal(t)
		}
	}
	t.ClearLayoutDirty()
}

func (c *context) notePosition(b *Box) {
	if b.Style == nil {
		return
	}
	if b.Revision != 0 && b.scratch.positionValid && b.scratch.positionRevision == b.Revision {
		return
	}
	if b.Style.Position == style.PositionSticky {
		c.tree.hasSticky = true
		b.scratch.subtreeSticky = true
	}
	if b.Style.Position == style.PositionAbsolute {
		c.tree.hasAbsolute = true
		b.scratch.subtreeAbsolute = true
	}
}

func (c *context) layoutBox(index int32, f frame) {
	b := &c.tree.Boxes[index]
	if b.Style == nil || b.Style.Display == style.DisplayNone {
		c.hideBox(index)
		return
	}
	c.notePosition(b)
	if c.cachedLayout(index, f) {
		return
	}
	insets := c.resolveInsets(index, b.Style, f.containing)
	b.scratch.insets = insets
	width, widthDefinite := c.dimension(b.Style, b.Style.Width, f, horizontal)
	height, heightDefinite := c.dimension(b.Style, b.Style.Height, f, vertical)
	widthClamped, heightClamped := widthDefinite, heightDefinite
	if f.hasForcedW {
		width, widthDefinite, widthClamped = f.forcedW, true, false
	}
	if f.hasForcedH {
		height, heightDefinite, heightClamped = f.forcedH, f.forcedHDefinite, false
	}
	if b.Style.AspectRatio > 0 {
		if widthDefinite && !f.hasForcedH && !heightDefinite {
			height, heightDefinite, heightClamped = width/b.Style.AspectRatio, true, false
		} else if heightDefinite && !f.hasForcedW && !widthDefinite {
			width, widthDefinite, widthClamped = height*b.Style.AspectRatio, true, false
		}
	}
	if !widthDefinite {
		width = c.intrinsic(index, horizontal, false)
	}
	intrinsicHeight := float32(0)
	if !heightDefinite && b.Measure != nil && b.Style.Contain&style.ContainSize == 0 {
		_, intrinsicHeight = b.Measure(Rect{W: width, H: height})
	}
	if !widthClamped {
		width = c.clampDimension(b.Style, horizontal, width, f.containing, f.definiteH)
	}
	if !heightClamped {
		height = c.clampDimension(b.Style, vertical, height, f.containing, f.definiteH)
	}
	if width < 0 {
		width = 0
	}
	if height < 0 {
		height = 0
	}
	autoHeight := !f.hasForcedH && !heightDefinite
	b.Out = Rect{X: f.x, Y: f.y, W: width, H: height}
	b.scratch.widthDefinite = widthDefinite || f.hasForcedW
	b.scratch.heightDefinite = heightDefinite || f.hasForcedH
	content := c.contentRect(index, b.Out, insets)
	if b.Text != "" {
		c.layoutParagraph(index, content, autoHeight, insets)
		if autoHeight {
			if b.Style.Contain&style.ContainSize != 0 {
				b.Out.H = insets.vertical()
			} else {
				b.Out.H = c.clampDimension(b.Style, vertical, b.Out.H, f.containing, f.definiteH)
			}
		}
		c.setPaintGeometry(index, c.contentRect(index, b.Out, insets), f.containing, insets)
		c.rememberLayout(index, f)
		return
	}
	b.Lines = b.Lines[:0]
	var result stackResult
	switch b.Style.Display {
	case style.DisplayFlex:
		result = c.layoutStack(index, content, heightDefinite, false)
	case style.DisplayGrid:
		result = c.layoutGrid(index, content, heightDefinite)
	default:
		result = c.layoutStack(index, content, heightDefinite, true)
	}
	scrollResult := result
	if autoHeight {
		if b.Style.Contain&style.ContainSize != 0 {
			result.height = 0
			intrinsicHeight = 0
		}
		b.Out.H = max(result.height, intrinsicHeight) + insets.border[topSide] + insets.border[bottomSide] +
			insets.padding[topSide] + insets.padding[bottomSide]
		b.Out.H = c.clampDimension(b.Style, vertical, b.Out.H, f.containing, f.definiteH)
		content = c.contentRect(index, b.Out, insets)
	}
	b.ScrollSize = Point{
		X: max(content.W, scrollResult.width),
		Y: max(content.H, scrollResult.height),
	}
	c.setPaintGeometry(index, content, f.containing, insets)
	c.rememberLayout(index, f)
}

func (c *context) rememberLayout(index int32, f frame) {
	b := &c.tree.Boxes[index]
	b.scratch.lastFrame = f
	b.scratch.lastFrameValid = true
	if b.Revision == 0 || !b.scratch.positionValid || b.scratch.positionRevision != b.Revision {
		for _, kid := range b.Kids {
			if kid < 0 || int(kid) >= len(c.tree.Boxes) {
				continue
			}
			child := &c.tree.Boxes[kid]
			b.scratch.subtreeSticky = b.scratch.subtreeSticky || child.scratch.subtreeSticky
			b.scratch.subtreeAbsolute = b.scratch.subtreeAbsolute || child.scratch.subtreeAbsolute
		}
		b.scratch.positionRevision = b.Revision
		b.scratch.positionValid = true
	}
	if b.Revision == 0 {
		return
	}
	scroll := c.offset(index)
	for way := range b.scratch.layoutCache {
		entry := &b.scratch.layoutCache[way]
		if entry.valid && entry.frame == f && entry.scroll == scroll {
			*entry = layoutCacheEntry{revision: b.Revision, frame: f, scroll: scroll, valid: true}
			return
		}
	}
	for way := range b.scratch.layoutCache {
		entry := &b.scratch.layoutCache[way]
		if !entry.valid {
			*entry = layoutCacheEntry{revision: b.Revision, frame: f, scroll: scroll, valid: true}
			return
		}
	}
	way := b.scratch.layoutCacheNext
	b.scratch.layoutCache[way] = layoutCacheEntry{revision: b.Revision, frame: f, scroll: scroll, valid: true}
	b.scratch.layoutCacheNext = (way + 1) % len(b.scratch.layoutCache)
}

func (c *context) dimension(s *style.Computed, length style.Length, f frame, axis axis) (float32, bool) {
	base := f.containing.W
	definite := true
	if axis == vertical {
		base = f.containing.H
		definite = f.definiteH
	}
	value, ok := c.resolveLength(length, base, f.containing, definite, s.Font)
	if !ok {
		return 0, false
	}
	minimum, maximum := s.MinW, s.MaxW
	if axis == vertical {
		minimum, maximum = s.MinH, s.MaxH
	}
	value = c.clampDimensionValue(minimum, maximum, axis, value, f.containing, f.definiteH, s.Font)
	return value, true
}

func (c *context) clampDimension(s *style.Computed, axis axis, value float32, containing Rect, definiteH bool) float32 {
	minimum, maximum := s.MinW, s.MaxW
	if axis == vertical {
		minimum, maximum = s.MinH, s.MaxH
	}
	return c.clampDimensionValue(minimum, maximum, axis, value, containing, definiteH, s.Font)
}

func (c *context) clampDimensionValue(minimum, maximum style.Length, axis axis, value float32, containing Rect, definiteH bool, font style.FontKey) float32 {
	base := containing.W
	definite := true
	if axis == vertical {
		base = containing.H
		definite = definiteH
	}
	if minValue, ok := c.resolveLength(minimum, base, containing, definite, font); ok {
		value = max(value, minValue)
	}
	if maxValue, ok := c.resolveLength(maximum, base, containing, definite, font); ok {
		value = min(value, maxValue)
	}
	return value
}

func contentRect(out Rect, insets boxInsets) Rect {
	x := out.X + insets.border[leftSide] + insets.padding[leftSide]
	y := out.Y + insets.border[topSide] + insets.padding[topSide]
	w := max(0, out.W-insets.border[leftSide]-insets.border[rightSide]-insets.padding[leftSide]-insets.padding[rightSide])
	h := max(0, out.H-insets.border[topSide]-insets.border[bottomSide]-insets.padding[topSide]-insets.padding[bottomSide])
	return Rect{X: x, Y: y, W: w, H: h}
}

// RefreshPaint recomputes one box's paint geometry without laying out the tree.
func RefreshPaint(t *Tree, index int32) {
	if t == nil || index < 0 || int(index) >= len(t.Boxes) || len(t.Boxes) == 0 {
		return
	}
	b := &t.Boxes[index]
	if b.Style == nil || b.Style.Display == style.DisplayNone {
		return
	}
	t.Boxes[0].scratch.layoutGeneration++
	c := context{tree: t, viewport: t.viewport, rootFont: t.rootFont, scroll: t.scroll, generation: t.Boxes[0].scratch.layoutGeneration}
	c.setPaintGeometry(index, b.Content, b.scratch.paintContaining, b.scratch.insets)
}

func (c *context) setPaintGeometry(index int32, content Rect, containing Rect, insets boxInsets) {
	b := &c.tree.Boxes[index]
	b.Content = content
	b.Border = style.Insets{
		Top: insets.border[topSide], Right: insets.border[rightSide],
		Bottom: insets.border[bottomSide], Left: insets.border[leftSide],
	}
	reservation := c.scrollbarReservation(index)
	b.Clip = Rect{
		X: b.Out.X + insets.border[leftSide], Y: b.Out.Y + insets.border[topSide],
		W: max(0, b.Out.W-insets.border[leftSide]-insets.border[rightSide]-reservation.vertical),
		H: max(0, b.Out.H-insets.border[topSide]-insets.border[bottomSide]-reservation.horizontal),
	}
	c.setScrollbarGeometry(index, b, insets)
	b.OutlineWidth = c.paintLength(b.Style.OutlineWidth, b.Out.W, containing, true, b.Style.Font)
	b.OutlineOffset = c.paintLength(b.Style.OutlineOffset, b.Out.W, containing, true, b.Style.Font)
	scratch := &b.scratch
	scratch.paintContaining = containing
	key := paintCacheKey{
		outW: b.Out.W, outH: b.Out.H, contentW: content.W, contentH: content.H,
		containingW: containing.W, containingH: containing.H, definiteH: scratch.heightDefinite,
	}
	if scratch.paintGeneration == c.generation && scratch.paintKey == key {
		b.TransformOrigin = Point{X: b.Out.X + scratch.paintOrigin.X, Y: b.Out.Y + scratch.paintOrigin.Y}
		return
	}
	s := b.Style
	if s.Translate == ([2]style.Length{}) {
		b.Translate = Point{}
	} else {
		b.Translate = Point{
			X: c.paintLength(s.Translate[0], b.Out.W, containing, true, s.Font),
			Y: c.paintLength(s.Translate[1], b.Out.H, containing, true, s.Font),
		}
	}
	if len(s.Transform) == 0 && b.Translate == (Point{}) && s.Scale == [2]float32{1, 1} {
		b.Transform = style.IdentityMatrix()
		b.TransformOrigin = Point{}
	} else {
		c.setTransform(b, containing)
	}
	b.ObjectPosition = [2]Offset{
		c.paintOffset(s.ObjectPosition[0], content.W, containing, true, s.Font),
		c.paintOffset(s.ObjectPosition[1], content.H, containing, b.scratch.heightDefinite, s.Font),
	}
	b.Shadows = b.Shadows[:0]
	for _, shadow := range s.Shadows {
		b.Shadows = append(b.Shadows, ResolvedShadow{
			OffsetX: c.paintLength(shadow.OffsetX, b.Out.W, containing, true, s.Font),
			OffsetY: c.paintLength(shadow.OffsetY, b.Out.H, containing, b.scratch.heightDefinite, s.Font),
			Blur:    max(0, c.paintLength(shadow.Blur, b.Out.W, containing, true, s.Font)),
			Spread:  c.paintLength(shadow.Spread, b.Out.W, containing, true, s.Font),
			Color:   shadow.Color, Inset: shadow.Inset,
		})
	}
	b.Backgrounds = b.Backgrounds[:0]
	layerCount := s.Background.LayerCount
	if layerCount <= 0 {
		layerCount = len(s.Background.Layers)
	}
	for layerIndex := 0; layerIndex < layerCount && layerIndex < len(s.Background.Layers); layerIndex++ {
		layer := &s.Background.Layers[layerIndex]
		b.Backgrounds = append(b.Backgrounds, ResolvedBackground{
			Image: layer.Image, Gradient: layer.Gradient, Repeat: layer.Repeat,
			Size: Point{
				X: c.paintSize(layer.Size[0], b.Out.W, containing, true, s.Font),
				Y: c.paintSize(layer.Size[1], b.Out.H, containing, b.scratch.heightDefinite, s.Font),
			},
			Position: [2]Offset{
				c.paintOffset(layer.Position[0], b.Out.W, containing, true, s.Font),
				c.paintOffset(layer.Position[1], b.Out.H, containing, b.scratch.heightDefinite, s.Font),
			},
		})
	}
	b.BorderImageWidth = style.Insets{}
	b.BorderImageOutset = style.Insets{}
	if s.BorderImage.Source != "" {
		var widths, outsets [boxSides]float32
		for side := 0; side < boxSides; side++ {
			base := b.Out.W
			if side == topSide || side == bottomSide {
				base = b.Out.H
			}
			widths[side] = c.paintSize(s.BorderImage.Width[side], base, containing, true, s.Font)
			outsets[side] = c.paintLength(s.BorderImage.Outset[side], base, containing, true, s.Font)
		}
		b.BorderImageWidth = style.Insets{Top: widths[topSide], Right: widths[rightSide], Bottom: widths[bottomSide], Left: widths[leftSide]}
		b.BorderImageOutset = style.Insets{Top: outsets[topSide], Right: outsets[rightSide], Bottom: outsets[bottomSide], Left: outsets[leftSide]}
	}
	scratch.paintOrigin = Point{X: b.TransformOrigin.X - b.Out.X, Y: b.TransformOrigin.Y - b.Out.Y}
	scratch.paintKey = key
	scratch.paintGeneration = c.generation
}

func (c *context) paintLength(length style.Length, base float32, containing Rect, definite bool, font style.FontKey) float32 {
	if length.Calc == nil {
		if length.Unit == style.Px {
			return length.Value
		}
		if length.Unit == style.Auto {
			return 0
		}
	}
	value, ok := c.resolveLength(length, base, containing, definite, font)
	if !ok {
		return 0
	}
	return value
}

func (c *context) paintSize(length style.Length, base float32, containing Rect, definite bool, font style.FontKey) float32 {
	if length.Calc == nil && length.Unit == style.Auto {
		return autoPaintLength
	}
	return c.paintLength(length, base, containing, definite, font)
}

func (c *context) paintOffset(length style.Length, base float32, containing Rect, definite bool, font style.FontKey) Offset {
	if length.Calc == nil && length.Unit == style.Percent {
		return Offset{Value: length.Value / percentBase, Fraction: true}
	}
	return Offset{Value: c.paintLength(length, base, containing, definite, font)}
}

func (c *context) hideBox(index int32) {
	b := &c.tree.Boxes[index]
	b.Out = Rect{}
	b.Content = Rect{}
	b.Clip = Rect{}
	b.Border = style.Insets{}
	b.Lines = b.Lines[:0]
	b.ScrollSize = Point{}
	b.Scrollbar = Rect{}
	b.HorizontalScrollbar = Rect{}
	b.Transform = style.IdentityMatrix()
	b.TransformOrigin = Point{}
	b.scratch.layoutCache = [layoutCacheWays]layoutCacheEntry{}
	b.scratch.widthDefinite = false
	b.scratch.heightDefinite = false
	b.scratch.lastFrameValid = false
	b.scratch.positionValid = false
	b.scratch.staticPos = Point{}
	for _, kid := range b.Kids {
		if kid >= 0 && int(kid) < len(c.tree.Boxes) {
			c.hideBox(kid)
		}
	}
}

func (c *context) offsetBox(index int32, dx, dy float32) {
	if dx == 0 && dy == 0 {
		return
	}
	b := &c.tree.Boxes[index]
	// Positioning after rememberLayout makes the old frame stale. Keep the shifted geometry, but do not let a
	// later dirty pass accept that old frame as clean.
	b.scratch.layoutCache = [layoutCacheWays]layoutCacheEntry{}
	b.scratch.lastFrameValid = false
	b.Out.X += dx
	b.Out.Y += dy
	b.Content.X += dx
	b.Content.Y += dy
	b.Clip.X += dx
	b.Clip.Y += dy
	b.Scrollbar.X += dx
	b.Scrollbar.Y += dy
	b.HorizontalScrollbar.X += dx
	b.HorizontalScrollbar.Y += dy
	b.TransformOrigin.X += dx
	b.TransformOrigin.Y += dy
	for lineIndex := range b.Lines {
		line := &b.Lines[lineIndex]
		line.Out.X += dx
		line.Out.Y += dy
		for runIndex := range line.Runs {
			line.Runs[runIndex].Out.X += dx
			line.Runs[runIndex].Out.Y += dy
		}
	}
	b.scratch.staticPos.X += dx
	b.scratch.staticPos.Y += dy
	for _, kid := range b.Kids {
		if kid >= 0 && int(kid) < len(c.tree.Boxes) {
			c.offsetBox(kid, dx, dy)
		}
	}
}

func (c *context) offset(index int32) Point {
	if int(index) < len(c.scroll) {
		return c.scroll[index]
	}
	return Point{}
}
