package uikit

import (
	"math"

	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	borderDashDevicePx = 4
	borderGapDevicePx  = 3
	borderDotDevicePx  = 1
	doubleBorderParts  = 2
)

// ImageSource returns a resident image, or nil while it is loading. Implementations never block.
type ImageSource interface {
	Page(image PaintImage) *render.TexturePage
}

// FontSource resolves a computed font for one string.
type FontSource interface {
	Face(font style.FontKey, text string) *ttf.Font
}

// Painter walks a DrawList on the kit's renderer. It is render-thread-only.
type Painter struct {
	ctx    *Ctx
	images ImageSource
	fonts  FontSource
	scale  float32

	transform      paintTransform
	transformStack [maxPaintDepth]paintTransform
	transformDepth int
	clipStack      [maxPaintDepth]ClipToken
	clipDepth      int
	opacityStack   [maxPaintDepth]float32
	opacityDepth   int
	opacity        float32
}

// NewPainter builds a markup painter with its image and font pipelines injected.
func NewPainter(c *Ctx, images ImageSource, fonts FontSource) *Painter {
	return &Painter{ctx: c, images: images, fonts: fonts, transform: identityPaintTransform(), opacity: 1}
}

type paintTransform struct {
	x, y   float32
	sx, sy float32
}

func identityPaintTransform() paintTransform { return paintTransform{sx: 1, sy: 1} }

func (t paintTransform) point(x, y float32) (float32, float32) {
	return x*t.sx + t.x, y*t.sy + t.y
}

func pushPaintTransform(parent paintTransform, op DrawOp) paintTransform {
	cx := op.Rect.X + op.Rect.W/2
	cy := op.Rect.Y + op.Rect.H/2
	localX := cx*(1-op.Scale[0]) + op.Translate.X
	localY := cy*(1-op.Scale[1]) + op.Translate.Y
	return paintTransform{
		x: parent.x + parent.sx*localX, y: parent.y + parent.sy*localY,
		sx: parent.sx * op.Scale[0], sy: parent.sy * op.Scale[1],
	}
}

// Paint draws list at device size, rounding transformed edges rather than sizes. The ambient renderer state is restored.
func (p *Painter) Paint(list *DrawList) {
	if p == nil || p.ctx == nil || p.ctx.Ren == nil || list == nil {
		return
	}
	c := p.ctx
	dr := c.Draw
	p.scale = float32(c.Scale.RenderPct()) / percent * c.Scale.Device()
	if p.scale <= 0 {
		p.scale = 1
	}
	previousDevice, previousOpacity := dr.device, dr.opacity
	previousClip, previousClipOn := dr.clipRect, dr.clipOn
	_ = c.Ren.SetScale(1, 1)
	dr.device, dr.opacity = true, 1
	if previousClipOn {
		dr.clipRect = p.projectRect(layout.Rect{
			X: float32(previousClip.X), Y: float32(previousClip.Y), W: float32(previousClip.W), H: float32(previousClip.H),
		}, identityPaintTransform())
		dr.cgoRect = dr.clipRect
		_ = c.Ren.SetClipRect(&dr.cgoRect)
	} else {
		_ = c.Ren.SetClipRect(nil)
	}
	p.transform = identityPaintTransform()
	p.transformDepth, p.clipDepth, p.opacityDepth = 0, 0, 0
	p.opacity = 1
	p.ops(list)
	_ = c.Ren.SetScale(p.scale, p.scale)
	dr.device, dr.opacity = previousDevice, previousOpacity
	dr.clipRect, dr.clipOn = previousClip, previousClipOn
	if previousClipOn {
		dr.cgoRect = previousClip
		_ = c.Ren.SetClipRect(&dr.cgoRect)
	} else {
		_ = c.Ren.SetClipRect(nil)
	}
}

func (p *Painter) ops(list *DrawList) {
	dr := p.ctx.Draw
	for index := range list.Ops {
		op := list.Ops[index]
		applyPaintValues(list, &op)
		switch op.Kind {
		case DrawPushTransform:
			p.transformStack[p.transformDepth] = p.transform
			p.transformDepth++
			p.transform = pushPaintTransform(p.transform, op)
		case DrawPopTransform:
			p.transformDepth--
			p.transform = p.transformStack[p.transformDepth]
		case DrawPushOpacity:
			p.opacityStack[p.opacityDepth] = p.opacity
			p.opacityDepth++
			p.opacity *= op.Opacity
			dr.opacity = p.opacity
		case DrawPopOpacity:
			p.opacityDepth--
			p.opacity = p.opacityStack[p.opacityDepth]
			dr.opacity = p.opacity
		case DrawPushClip:
			p.clipStack[p.clipDepth] = dr.PushClip(p.projectRect(op.Rect, p.transform))
			p.clipDepth++
		case DrawPopClip:
			p.clipDepth--
			dr.PopClip(p.clipStack[p.clipDepth])
		case DrawFill:
			dr.Fill(p.projectRect(op.Rect, p.transform), paintSDLColor(op.Color))
		case DrawRoundFill:
			dr.FillRound(p.projectRect(op.Rect, p.transform), p.radius(op.Radius), paintSDLColor(op.Color))
		case DrawBorder:
			p.border(op)
		case DrawImage:
			p.image(list, op)
		case DrawNineSlice:
			p.nineSlice(list, op)
		case DrawTiled:
			p.tiled(list, op)
		case DrawText:
			p.text(list, op)
		case DrawWidget:
			if int(op.Node) < len(list.Elements) && list.Elements[op.Node] != nil {
				list.Elements[op.Node](p.ctx, p.projectRect(op.Rect, p.transform))
			}
		}
	}
}

func (p *Painter) text(list *DrawList, op DrawOp) {
	if p.fonts == nil || int(op.Text) >= len(list.Texts) {
		return
	}
	text := &list.Texts[op.Text]
	face := p.fonts.Face(text.Font, text.Text)
	cached, ok := p.ctx.Text.textTextureBold(text.Text, paintSDLColor(op.Color), face, text.Font.Weight >= boldFontWeight)
	if !ok {
		return
	}
	x, y := p.textPoint(op.Rect, p.transform)
	p.ctx.Text.blitDevice(cached, x, y)
}

func (p *Painter) border(op DrawOp) {
	r := p.projectRect(op.Rect, p.transform)
	col := paintSDLColor(op.Color)
	if op.Radius > 0 {
		thickness := int32(math.Round(float64(op.Border.Top * p.scale * p.transformScale())))
		p.ctx.Draw.RoundRect(r, p.radius(op.Radius), thickness, sdl.Color{}, col)
		return
	}
	switch op.BorderStyle {
	case style.BorderDashed:
		p.dashedBorder(r, col, borderDashDevicePx)
	case style.BorderDotted:
		p.dashedBorder(r, col, borderDotDevicePx)
	case style.BorderDouble:
		p.doubleBorder(r, col)
	default:
		p.ctx.Draw.Fill(r, col)
	}
}

func (p *Painter) dashedBorder(r sdl.Rect, col sdl.Color, dash int32) {
	horizontal := r.W >= r.H
	length := r.H
	if horizontal {
		length = r.W
	}
	for at := int32(0); at < length; at += dash + borderGapDevicePx {
		part := r
		if horizontal {
			part.X += at
			part.W = min(dash, length-at)
		} else {
			part.Y += at
			part.H = min(dash, length-at)
		}
		p.ctx.Draw.Fill(part, col)
	}
}

func (p *Painter) doubleBorder(r sdl.Rect, col sdl.Color) {
	horizontal := r.W >= r.H
	var thickness int32
	if horizontal {
		thickness = r.H
	} else {
		thickness = r.W
	}
	part := thickness / doubleBorderParts
	for index := int32(0); index < doubleBorderParts; index++ {
		edge := r
		if horizontal {
			edge.Y += index * (thickness - part)
			edge.H = part
		} else {
			edge.X += index * (thickness - part)
			edge.W = part
		}
		p.ctx.Draw.Fill(edge, col)
	}
}

func (p *Painter) radius(radius float32) int32 {
	return int32(math.Round(float64(radius * p.scale * p.transformScale())))
}

func (p *Painter) transformScale() float32 {
	return min(absFloat(p.transform.sx), absFloat(p.transform.sy))
}

func absFloat(value float32) float32 {
	if value < 0 {
		return -value
	}
	return value
}

func (p *Painter) projectRect(r layout.Rect, transform paintTransform) sdl.Rect {
	x0, y0 := transform.point(r.X, r.Y)
	x1, y1 := transform.point(r.X+r.W, r.Y+r.H)
	left, right := min(x0, x1), max(x0, x1)
	top, bottom := min(y0, y1), max(y0, y1)
	x0Device := p.project(left)
	y0Device := p.project(top)
	x1Device := p.project(right)
	y1Device := p.project(bottom)
	return sdl.Rect{X: x0Device, Y: y0Device, W: x1Device - x0Device, H: y1Device - y0Device}
}

func (p *Painter) textPoint(r layout.Rect, transform paintTransform) (int32, int32) {
	cx, cy := transform.point(r.X+r.W/2, r.Y+r.H/2)
	return p.project(cx - r.W/2), p.project(cy - r.H/2)
}

func (p *Painter) project(value float32) int32 {
	return int32(math.Round(float64(value * p.scale)))
}

func (p *Painter) flip() sdl.RendererFlip {
	var flip sdl.RendererFlip
	if p.transform.sx < 0 {
		flip |= sdl.FLIP_HORIZONTAL
	}
	if p.transform.sy < 0 {
		flip |= sdl.FLIP_VERTICAL
	}
	return flip
}

func paintSDLColor(col style.Color) sdl.Color {
	return sdl.Color{R: col.R, G: col.G, B: col.B, A: col.A}
}
