package uikit

import (
	"math"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	borderDashDevicePx   = 4
	borderGapDevicePx    = 3
	borderDotDevicePx    = 1
	doubleBorderParts    = 2
	geometryQuadVertices = 4
	geometryOtherCorners = 3
	geometryQuadIndices  = 6
	quadTopRight         = 1
	quadBottomRight      = 2
	quadBottomLeft       = 3
	paintCullMargin      = 1
	textCullMargin       = 2
	shadowCullBlurMargin = 2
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
	ctx     *Ctx
	images  ImageSource
	fonts   FontSource
	scale   float32
	Effects EffectStats
	Missing int

	transform      paintTransform
	transformStack [maxPaintDepth]paintTransform
	transformDepth int
	clipStack      [maxPaintDepth]ClipToken
	clipDepth      int
	opacityStack   [maxPaintDepth]float32
	opacityDepth   int
	opacity        float32
	rasterFrame    bool
	cull           bool
	syncMissing    bool
	syncBytes      int64
	prepareVisible int
	window         layout.Rect
	scroll         *layout.Scroll
	scrollIDs      []WidgetID
	vertices       [geometryQuadVertices]sdl.Vertex
	indices        [geometryQuadIndices]int32
	shadowVertices [shadowSliceVertexCount]sdl.Vertex
	shadowIndices  [shadowSliceIndexCount]int32
}

// NewPainter builds a markup painter with its image and font pipelines injected.
func NewPainter(c *Ctx, images ImageSource, fonts FontSource) *Painter {
	return &Painter{ctx: c, images: images, fonts: fonts, transform: identityPaintTransform(), opacity: 1, cull: true, shadowIndices: newShadowIndices()}
}

type paintTransform struct {
	matrix style.Matrix
}

func identityPaintTransform() paintTransform { return paintTransform{matrix: style.IdentityMatrix()} }

func (t paintTransform) point(x, y float32) (float32, float32) { return t.matrix.Apply(x, y) }

func (t paintTransform) affine() bool { return t.matrix.B != 0 || t.matrix.C != 0 }

func pushPaintTransform(parent paintTransform, op DrawOp) paintTransform {
	matrix := op.Transform
	if matrix == (style.Matrix{}) {
		matrix = style.IdentityMatrix()
	}
	local := style.Translation(op.Origin.X, op.Origin.Y).
		Multiply(style.Translation(op.Translate.X, op.Translate.Y)).
		Multiply(style.Scaling(op.Scale[0], op.Scale[1])).
		Multiply(matrix).
		Multiply(style.Translation(-op.Origin.X, -op.Origin.Y))
	return paintTransform{matrix: parent.matrix.Multiply(local)}
}

func (p *Painter) setPaintWindow(list *DrawList) {
	p.scale = float32(p.ctx.Scale.RenderPct()) / percent * p.ctx.Scale.Device()
	if p.scale <= 0 {
		p.scale = 1
	}
	p.window = list.window
	if width, height, err := p.ctx.Ren.GetOutputSize(); err == nil {
		output := layout.Rect{W: float32(width) / p.scale, H: float32(height) / p.scale}
		if p.window.W > 0 && p.window.H > 0 {
			p.window = intersectPaintRects(p.window, output)
		} else {
			p.window = output
		}
	}
}

func (p *Painter) beginRasterFrame() {
	p.ctx.Text.beginRasterFrame()
	p.ctx.Draw.effects.beginFrame()
	p.ctx.Text.steps = &p.ctx.FrameSteps
	p.ctx.Draw.effects.steps = &p.ctx.FrameSteps
	p.rasterFrame = true
}

// Paint draws list at device size, rounding transformed edges rather than sizes. The ambient renderer state is restored.
func (p *Painter) Paint(list *DrawList) {
	if p == nil || p.ctx == nil || p.ctx.Ren == nil || list == nil {
		return
	}
	c := p.ctx
	p.Missing = 0
	dr := c.Draw
	if !p.rasterFrame {
		p.beginRasterFrame()
	}
	p.rasterFrame = false
	c.Text.pollTextResults()
	effectsBefore := c.Draw.effects.counters
	c.Draw.effects.pollUploads()
	p.setPaintWindow(list)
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
	started := time.Now()
	p.ops(list)
	c.FrameSteps.Paint += time.Since(started)
	_ = c.Ren.SetScale(p.scale, p.scale)
	dr.device, dr.opacity = previousDevice, previousOpacity
	dr.clipRect, dr.clipOn = previousClip, previousClipOn
	if previousClipOn {
		dr.cgoRect = previousClip
		_ = c.Ren.SetClipRect(&dr.cgoRect)
	} else {
		_ = c.Ren.SetClipRect(nil)
	}
	p.Effects = c.Draw.effects.counters.delta(effectsBefore)
}

func (p *Painter) ops(list *DrawList) {
	dr := p.ctx.Draw
	cullRect := p.window
	var cullStack [maxPaintDepth]layout.Rect
	staticBounds := list.hitValid && !list.hasAnimatedValues()
	for index := range list.Ops {
		op := list.Ops[index]
		applyPaintValues(list, &op)
		visible := true
		if p.cull && p.window.W > 0 && p.window.H > 0 && paintDrawable(op.Kind) {
			bounds := transformedHitRect(op.Rect, p.transform)
			if staticBounds && index < len(list.hitContexts) && list.hitContexts[index].valid {
				bounds = list.hitContexts[index].bounds
			}
			visible = paintOpVisible(list, op, bounds, cullRect)
			if !visible && op.Kind != DrawText {
				continue
			}
		}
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
			clip := dr.PushClip(p.projectRect(op.Rect, p.transform))
			if p.cull && p.window.W > 0 && p.window.H > 0 {
				cullStack[p.clipDepth] = cullRect
				cullRect = intersectPaintRects(cullRect, transformedHitRect(op.Rect, p.transform))
			}
			p.clipStack[p.clipDepth] = clip
			p.clipDepth++
		case DrawPopClip:
			p.clipDepth--
			dr.PopClip(p.clipStack[p.clipDepth])
			if p.cull && p.window.W > 0 && p.window.H > 0 {
				cullRect = cullStack[p.clipDepth]
			}
		case DrawFill:
			if p.transform.affine() {
				p.geometryQuad(nil, sdl.Rect{}, op.Rect, 0, 0, paintSDLColor(op.Color), p.opacity)
			} else {
				dr.Fill(p.projectRect(op.Rect, p.transform), paintSDLColor(op.Color))
			}
		case DrawRoundFill:
			if p.transform.affine() {
				p.geometryQuad(nil, sdl.Rect{}, op.Rect, 0, 0, paintSDLColor(op.Color), p.opacity)
			} else {
				dr.FillRound(p.projectRect(op.Rect, p.transform), p.radius(op.Radius), paintSDLColor(op.Color))
			}
		case DrawBorder:
			p.border(op)
		case DrawImage:
			started := time.Now()
			p.image(list, op)
			p.ctx.FrameSteps.ImagePaint += time.Since(started)
		case DrawNineSlice:
			p.nineSlice(list, op)
		case DrawTiled:
			p.tiled(list, op)
		case DrawShadow:
			p.shadow(op)
		case DrawGradient:
			p.gradient(op)
		case DrawScrollbar:
			p.scrollbar(op)
		case DrawText:
			p.text(list, op, visible)
		case DrawWidget:
			if int(op.Node) < len(list.GoElements) && list.GoElements[op.Node] != nil {
				attrs := list.ElementAttrs[op.Node]
				attrs.Color = op.Color
				attrs.Font = op.Font
				attrs.Opacity = p.opacity
				list.GoElements[op.Node].Draw(p.ctx, p.projectFRect(op.Rect, p.transform), attrs)
			} else if int(op.Node) < len(list.Elements) && list.Elements[op.Node] != nil {
				list.Elements[op.Node](p.ctx, p.projectRect(op.Rect, p.transform))
			}
		}
	}
}

func paintDrawable(kind DrawKind) bool {
	switch kind {
	case DrawFill, DrawRoundFill, DrawBorder, DrawImage, DrawNineSlice, DrawTiled, DrawText, DrawWidget, DrawShadow, DrawGradient, DrawScrollbar:
		return true
	default:
		return false
	}
}

func paintOpVisible(list *DrawList, op DrawOp, bounds, clip layout.Rect) bool {
	if clip.W <= 0 || clip.H <= 0 || bounds.W <= 0 || bounds.H <= 0 || op.Rect.W <= 0 || op.Rect.H <= 0 {
		return false
	}
	margin := float32(paintCullMargin)
	if op.Kind == DrawText && op.Text >= 0 && int(op.Text) < len(list.Texts) {
		margin = max(margin, list.Texts[op.Text].Font.Size*textCullMargin)
	}
	if op.Kind == DrawShadow {
		margin += shadowCullBlurMargin*op.Blur + op.Spread
	}
	bounds.X -= margin
	bounds.Y -= margin
	bounds.W += margin * 2
	bounds.H += margin * 2
	return bounds.X < clip.X+clip.W && bounds.X+bounds.W > clip.X && bounds.Y < clip.Y+clip.H && bounds.Y+bounds.H > clip.Y
}

func intersectPaintRects(a, b layout.Rect) layout.Rect {
	left, top := max(a.X, b.X), max(a.Y, b.Y)
	right, bottom := min(a.X+a.W, b.X+b.W), min(a.Y+a.H, b.Y+b.H)
	return layout.Rect{X: left, Y: top, W: max(0, right-left), H: max(0, bottom-top)}
}

func (p *Painter) text(list *DrawList, op DrawOp, visible bool) {
	if p.fonts == nil || int(op.Text) >= len(list.Texts) {
		return
	}
	text := &list.Texts[op.Text]
	face := p.fonts.Face(text.Font, text.Text)
	if !visible {
		return
	}
	tint := op.Node >= 0 && int(op.Node) < len(list.values) && list.values[op.Node].Fields&PaintValueText != 0
	col := paintSDLColor(op.Color)
	bold := text.Font.Weight >= boldFontWeight
	cached, ok := p.ctx.Text.paintTextTexture(text.Text, col, face, bold, tint)
	if !ok && p.allowSync(p.textSyncBytes(op, *text)) {
		cached, ok = p.ctx.Text.textTextureCached(text.Text, col, face, bold, tint, textRasterSync)
	}
	if !ok {
		p.Missing++
		return
	}
	if p.transform.affine() {
		var state sdl.TextureState
		cached.tex.State(&state)
		w, h := float32(cached.w)/p.scale, float32(cached.h)/p.scale
		cx, cy := op.Rect.X+op.Rect.W/2, op.Rect.Y+op.Rect.H/2
		if !tint {
			col = sdl.Color{R: alphaOpaque, G: alphaOpaque, B: alphaOpaque, A: alphaOpaque}
		}
		p.geometryQuad(cached.tex, cached.src, layout.Rect{X: cx - w/2, Y: cy - h/2, W: w, H: h}, state.W, state.H, col, p.opacity)
		return
	}
	if tint {
		dr := p.ctx.Draw
		cached.tex.State(&dr.textureState)
		previous := dr.textureState
		_ = cached.tex.SetColorMod(col.R, col.G, col.B)
		_ = cached.tex.SetAlphaMod(col.A)
		x, y := p.textPoint(op.Rect, p.transform)
		p.ctx.Text.blitDevice(cached, x, y)
		_ = cached.tex.SetColorMod(previous.R, previous.G, previous.B)
		_ = cached.tex.SetAlphaMod(previous.A)
		return
	}
	x, y := p.textPoint(op.Rect, p.transform)
	p.ctx.Text.blitDevice(cached, x, y)
}

func (p *Painter) border(op DrawOp) {
	if p.transform.affine() {
		p.affineBorder(op)
		return
	}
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

func (p *Painter) affineBorder(op DrawOp) {
	col := paintSDLColor(op.Color)
	if op.Radius > 0 {
		for _, edge := range borderEdgeRects(op.Rect, op.Border) {
			if edge.W > 0 && edge.H > 0 {
				p.geometryQuad(nil, sdl.Rect{}, edge, 0, 0, col, p.opacity)
			}
		}
		return
	}
	switch op.BorderStyle {
	case style.BorderDashed:
		p.affineDashes(op.Rect, col, borderDashDevicePx)
	case style.BorderDotted:
		p.affineDashes(op.Rect, col, borderDotDevicePx)
	case style.BorderDouble:
		p.affineDoubleBorder(op.Rect, col)
	default:
		p.geometryQuad(nil, sdl.Rect{}, op.Rect, 0, 0, col, p.opacity)
	}
}

func (p *Painter) affineDashes(r layout.Rect, col sdl.Color, deviceDash int32) {
	dash := float32(deviceDash) / p.scale
	gap := float32(borderGapDevicePx) / p.scale
	horizontal := r.W >= r.H
	length := r.H
	if horizontal {
		length = r.W
	}
	for at := float32(0); at < length; at += dash + gap {
		part := r
		if horizontal {
			part.X += at
			part.W = min(dash, length-at)
		} else {
			part.Y += at
			part.H = min(dash, length-at)
		}
		p.geometryQuad(nil, sdl.Rect{}, part, 0, 0, col, p.opacity)
	}
}

func (p *Painter) affineDoubleBorder(r layout.Rect, col sdl.Color) {
	horizontal := r.W >= r.H
	thickness := r.W
	if horizontal {
		thickness = r.H
	}
	part := thickness / doubleBorderParts
	for index := 0; index < doubleBorderParts; index++ {
		edge := r
		offset := float32(index) * (thickness - part)
		if horizontal {
			edge.Y += offset
			edge.H = part
		} else {
			edge.X += offset
			edge.W = part
		}
		p.geometryQuad(nil, sdl.Rect{}, edge, 0, 0, col, p.opacity)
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
	m := p.transform.matrix
	return min(float32(math.Hypot(float64(m.A), float64(m.B))), float32(math.Hypot(float64(m.C), float64(m.D))))
}

func (p *Painter) projectPoint(x, y float32, transform paintTransform) sdl.FPoint {
	x, y = transform.point(x, y)
	return sdl.FPoint{X: x * p.scale, Y: y * p.scale}
}

func (p *Painter) projectFRect(r layout.Rect, transform paintTransform) sdl.FRect {
	left, top := transform.point(r.X, r.Y)
	right, bottom := left, top
	for _, point := range [geometryOtherCorners]layout.Point{
		{X: r.X + r.W, Y: r.Y}, {X: r.X + r.W, Y: r.Y + r.H}, {X: r.X, Y: r.Y + r.H},
	} {
		x, y := transform.point(point.X, point.Y)
		left, right = min(left, x), max(right, x)
		top, bottom = min(top, y), max(bottom, y)
	}
	return sdl.FRect{X: left * p.scale, Y: top * p.scale, W: (right - left) * p.scale, H: (bottom - top) * p.scale}
}

func (p *Painter) projectRect(r layout.Rect, transform paintTransform) sdl.Rect {
	projected := p.projectFRect(r, transform)
	x0Device := int32(math.Round(float64(projected.X)))
	y0Device := int32(math.Round(float64(projected.Y)))
	x1Device := int32(math.Round(float64(projected.X + projected.W)))
	y1Device := int32(math.Round(float64(projected.Y + projected.H)))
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
	if p.transform.matrix.A < 0 {
		flip |= sdl.FLIP_HORIZONTAL
	}
	if p.transform.matrix.D < 0 {
		flip |= sdl.FLIP_VERTICAL
	}
	return flip
}

func (p *Painter) geometryQuad(tex *sdl.Texture, src sdl.Rect, dst layout.Rect, texW, texH int32, col sdl.Color, opacity float32) {
	if dst.W <= 0 || dst.H <= 0 {
		return
	}
	points := [geometryQuadVertices]layout.Point{
		{X: dst.X, Y: dst.Y},
		{X: dst.X + dst.W, Y: dst.Y},
		{X: dst.X + dst.W, Y: dst.Y + dst.H},
		{X: dst.X, Y: dst.Y + dst.H},
	}
	color := geometryColor(col, opacity)
	var u0, v0, u1, v1 float32
	if tex != nil && texW > 0 && texH > 0 {
		u0, v0 = float32(src.X)/float32(texW), float32(src.Y)/float32(texH)
		u1, v1 = float32(src.X+src.W)/float32(texW), float32(src.Y+src.H)/float32(texH)
	}
	coords := [geometryQuadVertices]sdl.FPoint{{X: u0, Y: v0}, {X: u1, Y: v0}, {X: u1, Y: v1}, {X: u0, Y: v1}}
	for index, point := range points {
		p.vertices[index] = sdl.Vertex{Position: p.projectPoint(point.X, point.Y, p.transform), Color: color, TexCoord: coords[index]}
	}
	p.indices = [geometryQuadIndices]int32{0, quadTopRight, quadBottomRight, 0, quadBottomRight, quadBottomLeft}
	_ = p.ctx.Ren.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
	_ = p.ctx.Ren.Geometry(tex, p.vertices[:], p.indices[:])
}

func (p *Painter) gradientGeometry(dst layout.Rect, colors [geometryQuadVertices]style.Color) {
	if dst.W <= 0 || dst.H <= 0 {
		return
	}
	points := [geometryQuadVertices]layout.Point{
		{X: dst.X, Y: dst.Y},
		{X: dst.X + dst.W, Y: dst.Y},
		{X: dst.X + dst.W, Y: dst.Y + dst.H},
		{X: dst.X, Y: dst.Y + dst.H},
	}
	for index, point := range points {
		p.vertices[index] = sdl.Vertex{Position: p.projectPoint(point.X, point.Y, p.transform), Color: geometryColor(paintSDLColor(colors[index]), p.opacity)}
	}
	p.indices = [geometryQuadIndices]int32{0, quadTopRight, quadBottomRight, 0, quadBottomRight, quadBottomLeft}
	_ = p.ctx.Ren.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
	_ = p.ctx.Ren.Geometry(nil, p.vertices[:], p.indices[:])
}

func geometryColor(col sdl.Color, opacity float32) sdl.FColor {
	return sdl.FColor{
		R: float32(col.R) / alphaOpaque,
		G: float32(col.G) / alphaOpaque,
		B: float32(col.B) / alphaOpaque,
		A: float32(col.A) / alphaOpaque * opacity,
	}
}

func paintSDLColor(col style.Color) sdl.Color {
	return sdl.Color{R: col.R, G: col.G, B: col.B, A: col.A}
}
