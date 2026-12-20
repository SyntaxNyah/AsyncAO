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
)

// DrawOp is one paint step. Rect is in logical units; Image and Text index the list's tables.
type DrawOp struct {
	Kind        DrawKind
	Node        int32
	Rect        layout.Rect
	Color       style.Color
	Radius      float32
	Image       int32
	Slice       style.Insets
	Text        int32
	Opacity     float32
	Translate   layout.Point
	Scale       [2]float32
	Transform   style.Matrix
	Origin      layout.Point
	Border      style.Insets
	BorderStyle style.BorderStyle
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
	Ops          []DrawOp
	Images       []PaintImage
	Texts        []PaintText
	Elements     []ElementDraw
	GoElements   []GoElement
	ElementAttrs []ElementAttrs
	Values       []PaintValues
	orders       [][]int32
}

type drawBuilder struct {
	list  *DrawList
	tree  *layout.Tree
	nodes []PaintNode
	ok    bool
}

// Build rebuilds the list in paint order, reusing its slices. False reports an invalid tree or a named cap reached.
func (l *DrawList) Build(tree *layout.Tree, nodes []PaintNode) bool {
	l.Ops = l.Ops[:0]
	l.Images = l.Images[:0]
	l.Texts = l.Texts[:0]
	l.Elements = l.Elements[:0]
	l.GoElements = l.GoElements[:0]
	l.ElementAttrs = l.ElementAttrs[:0]
	l.Values = l.Values[:0]
	l.orders = l.orders[:0]
	b := drawBuilder{list: l, tree: tree, nodes: nodes, ok: true}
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
		l.Values = append(l.Values, PaintValues{})
	}
	b.box(0, 0)
	return b.ok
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
	clipped := s.Overflow != style.OverflowVisible
	if clipped {
		b.emit(DrawOp{Kind: DrawPushClip, Node: index, Rect: box.Clip})
	}
	b.background(index, box, node)
	b.border(index, box, node)
	b.content(index, box, node)
	for _, kid := range b.childOrder(index, depth) {
		b.box(kid, depth+1)
	}
	if clipped {
		b.emit(DrawOp{Kind: DrawPopClip, Node: index})
	}
	if s.Opacity < 1 {
		b.emit(DrawOp{Kind: DrawPopOpacity, Node: index})
	}
	if transformed {
		b.emit(DrawOp{Kind: DrawPopTransform, Node: index})
	}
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
	if s.Background.Image == "" {
		return
	}
	image := PaintImage{
		Key: s.Background.Image, Type: node.ImageType, Bound: node.ImageBound, Exact: node.ImageExact,
		Fit: style.ObjectFitFill, Position: box.BackgroundPosition, Background: true, Repeat: s.Background.Repeat,
		Size: box.BackgroundSize, Rendering: s.ImageRendering,
	}
	kind := DrawImage
	if s.Background.Repeat != style.BackgroundRepeatNone {
		kind = DrawTiled
	}
	b.emitImage(DrawOp{Kind: kind, Node: index, Rect: box.Out}, image)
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
	if node.Element != nil || node.GoElement != nil {
		b.emit(DrawOp{Kind: DrawWidget, Node: index, Rect: box.Content})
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
	slices.SortStableFunc(order, func(a, c int32) int {
		as, cs := b.tree.Boxes[a].Style, b.tree.Boxes[c].Style
		if as == nil || cs == nil {
			return 0
		}
		return cmp.Compare(as.ZIndex, cs.ZIndex)
	})
	b.list.orders[depth] = order
	return order
}

func applyPaintValues(list *DrawList, op *DrawOp) {
	if op.Node < 0 || int(op.Node) >= len(list.Values) {
		return
	}
	values := list.Values[op.Node]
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
	case DrawText:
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
