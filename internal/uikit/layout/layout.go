// Package layout turns computed styles into box rectangles. It is SDL-free.
package layout

import "github.com/SyntaxNyah/AsyncAO/internal/uikit/style"

const (
	boxSides            = 4
	defaultRootFontSize = 16
	unwrappedWidth      = -1
	maxGridTracks       = 256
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

// Scroll holds each box's scroll offset, indexed by its index in Tree.Boxes.
type Scroll []Point

// TextMeasurer is the font pipeline layout is handed. A negative wrapW measures
// one unwrapped line.
type TextMeasurer interface {
	Measure(font style.FontKey, text string, wrapW float32) (w, h float32)
	MinContent(font style.FontKey, text string) float32
	LineHeight(font style.FontKey) float32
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
	Width    float32
	Height   float32
	Ellipsis bool
	start    int32
}

// Box is one laid-out element. Text is paragraph content; paragraph children
// are represented by Spans rather than laid out as separate boxes.
type Box struct {
	Style      *style.Computed
	Text       string
	Spans      []TextSpan
	Kids       []int32
	Out        Rect
	Lines      []Line
	ScrollSize Point
	scratch    boxScratch
}

// Tree is a flat box tree. Box zero is the screen or viewport root.
type Tree struct {
	Boxes []Box
}

type boxScratch struct {
	items          []flexItem
	lines          []flexLine
	gridItems      []gridItem
	columns        []gridTrack
	rows           []gridTrack
	areas          []gridArea
	blockers       []int32
	text           textCache
	insets         boxInsets
	staticPos      Point
	heightDefinite bool
}

type context struct {
	tree     *Tree
	measurer TextMeasurer
	viewport Rect
	rootFont float32
	scroll   Scroll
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

type stackResult struct {
	width  float32
	height float32
}

// Layout lays the whole tree out in viewport. It reuses all box and text
// scratch space, so an unchanged warm relayout does not allocate.
func Layout(t *Tree, viewport Rect, m TextMeasurer, sc Scroll) {
	if t == nil || len(t.Boxes) == 0 {
		return
	}
	rootFont := float32(defaultRootFontSize)
	if root := t.Boxes[0].Style; root != nil && root.Font.Size > 0 {
		rootFont = root.Font.Size
	}
	c := context{tree: t, measurer: m, viewport: viewport, rootFont: rootFont, scroll: sc}
	root := frame{
		x: viewport.X, y: viewport.Y,
		containing: Rect{X: viewport.X, Y: viewport.Y, W: viewport.W, H: viewport.H},
		definiteH:  true, forcedW: viewport.W, forcedH: viewport.H,
		hasForcedW: true, hasForcedH: true, forcedHDefinite: true,
	}
	c.layoutBox(0, root)
	c.placeAbsolutes(0, absoluteContext{})
}

func (c *context) layoutBox(index int32, f frame) {
	b := &c.tree.Boxes[index]
	if b.Style == nil || b.Style.Display == style.DisplayNone {
		c.hideBox(index)
		return
	}
	insets := c.resolveInsets(b.Style, f.containing)
	b.scratch.insets = insets
	width, widthDefinite := c.dimension(b.Style, b.Style.Width, f, horizontal)
	height, heightDefinite := c.dimension(b.Style, b.Style.Height, f, vertical)
	if f.hasForcedW {
		width, widthDefinite = f.forcedW, true
	}
	if f.hasForcedH {
		height, heightDefinite = f.forcedH, f.forcedHDefinite
	}
	if b.Style.AspectRatio > 0 {
		if widthDefinite && !f.hasForcedH && !heightDefinite {
			height, heightDefinite = width/b.Style.AspectRatio, true
		} else if heightDefinite && !f.hasForcedW && !widthDefinite {
			width, widthDefinite = height*b.Style.AspectRatio, true
		}
	}
	if !widthDefinite {
		width = c.intrinsic(index, horizontal, false)
	}
	width = c.clampDimension(b.Style, horizontal, width, f.containing, f.definiteH)
	height = c.clampDimension(b.Style, vertical, height, f.containing, f.definiteH)
	if width < 0 {
		width = 0
	}
	if height < 0 {
		height = 0
	}
	autoHeight := !f.hasForcedH && !heightDefinite
	b.Out = Rect{X: f.x, Y: f.y, W: width, H: height}
	b.scratch.heightDefinite = heightDefinite
	content := contentRect(b.Out, insets)
	if b.Text != "" {
		c.layoutParagraph(index, content, autoHeight, insets)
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
	if autoHeight {
		b.Out.H = result.height + insets.border[topSide] + insets.border[bottomSide] +
			insets.padding[topSide] + insets.padding[bottomSide]
		content = contentRect(b.Out, insets)
	}
	b.ScrollSize = Point{
		X: max(content.W, result.width),
		Y: max(content.H, result.height),
	}
}

func (c *context) dimension(s *style.Computed, length style.Length, f frame, axis axis) (float32, bool) {
	base := f.containing.W
	definite := true
	if axis == vertical {
		base = f.containing.H
		definite = f.definiteH
	}
	value, ok := c.resolveLength(length, base, f.containing, definite, s.Font.Size)
	if !ok {
		return 0, false
	}
	minimum, maximum := s.MinW, s.MaxW
	if axis == vertical {
		minimum, maximum = s.MinH, s.MaxH
	}
	value = c.clampDimensionValue(minimum, maximum, axis, value, f.containing, f.definiteH, s.Font.Size)
	return value, true
}

func (c *context) clampDimension(s *style.Computed, axis axis, value float32, containing Rect, definiteH bool) float32 {
	minimum, maximum := s.MinW, s.MaxW
	if axis == vertical {
		minimum, maximum = s.MinH, s.MaxH
	}
	return c.clampDimensionValue(minimum, maximum, axis, value, containing, definiteH, s.Font.Size)
}

func (c *context) clampDimensionValue(minimum, maximum style.Length, axis axis, value float32, containing Rect, definiteH bool, fontSize float32) float32 {
	base := containing.W
	definite := true
	if axis == vertical {
		base = containing.H
		definite = definiteH
	}
	if minValue, ok := c.resolveLength(minimum, base, containing, definite, fontSize); ok {
		value = max(value, minValue)
	}
	if maxValue, ok := c.resolveLength(maximum, base, containing, definite, fontSize); ok {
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

func (c *context) hideBox(index int32) {
	b := &c.tree.Boxes[index]
	b.Out = Rect{}
	b.Lines = b.Lines[:0]
	b.ScrollSize = Point{}
	b.scratch.heightDefinite = false
	b.scratch.staticPos = Point{}
	for _, kid := range b.Kids {
		if kid >= 0 && int(kid) < len(c.tree.Boxes) {
			c.hideBox(kid)
		}
	}
}

func (c *context) offsetBox(index int32, dx, dy float32) {
	b := &c.tree.Boxes[index]
	b.Out.X += dx
	b.Out.Y += dy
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
