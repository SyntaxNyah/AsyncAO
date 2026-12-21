package text

import (
	"math"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// GlyphPaint is how one rune is painted: its offset in run pixels, its colour and its opacity. A colour glyph keeps its
// own colours; the opacity it takes is Alpha dimmed by how much darker Color is than Base.
type GlyphPaint struct {
	DX, DY int32
	Color  sdl.Color
	// Base is the colour before any effect changed it.
	Base  sdl.Color
	Alpha float32
}

// Paint is everything Draw needs besides the run and its position.
type Paint struct {
	Color sdl.Color
	// Alpha multiplies every glyph's opacity; zero means 1.
	Alpha float32
	// Scale multiplies the run's pixel sizes; zero means 1.
	Scale float32
	// Limit draws only the first Limit runes; zero means all.
	Limit int
	// PerRune, when set, paints each rune by its index in the run instead of with Color.
	PerRune func(rune int) GlyphPaint
}

const channelMax = math.MaxUint8

// colourScale turns a colour channel into a vertex channel.
const colourScale = 1.0 / channelMax

// Draw paints the run with its top left at x, y through the atlas of ren: one geometry call per atlas page. Render
// thread only. A glyph that is not in the atlas yet is rasterised first, on the calling thread.
func (s *System) Draw(ren *sdl.Renderer, run *Run, x, y int32, paint Paint) {
	if s == nil || run == nil || len(run.glyphs) == 0 {
		return
	}
	a := s.atlasFor(ren)
	if !a.ensure(run) {
		return
	}
	a.draw(run, x, y, &paint)
}

func (a *atlas) draw(run *Run, x, y int32, paint *Paint) {
	scale := paint.Scale
	if scale == 0 {
		scale = 1
	}
	alpha := paint.Alpha
	if alpha == 0 {
		alpha = 1
	}
	limit := paint.Limit
	if limit == 0 {
		limit = math.MaxInt
	}
	for _, page := range a.pages {
		if run.pages&(1<<page.index) == 0 {
			continue
		}
		a.vertices = a.vertices[:0]
		for i := range run.glyphs {
			g, e := &run.glyphs[i], run.entries[i]
			if e.page != page || int(g.rune) >= limit {
				continue
			}
			gp := GlyphPaint{Color: paint.Color, Base: paint.Color, Alpha: 1}
			if paint.PerRune != nil {
				gp = paint.PerRune(int(g.rune))
			}
			a.vertices = appendQuad(a.vertices, e, float32(x)+float32(g.x+gp.DX)*scale, float32(y)+float32(g.y+gp.DY)*scale, scale, glyphColour(e, gp, alpha))
		}
		if len(a.vertices) == 0 {
			continue
		}
		a.growIndices(len(a.vertices) / quadVertices)
		_ = a.ren.Geometry(page.tex, a.vertices, a.indices[:len(a.vertices)/quadVertices*quadIndices])
	}
}

// glyphColour is the vertex colour of a glyph: white for a colour glyph, dimmed when its effect darkened the base.
func glyphColour(e *atlasEntry, gp GlyphPaint, alpha float32) sdl.FColor {
	opacity := alpha * gp.Alpha * float32(gp.Color.A) * colourScale
	if e.colour {
		return sdl.FColor{R: 1, G: 1, B: 1, A: opacity * float32(brightnessRatio(gp.Base, gp.Color)) * colourScale}
	}
	return sdl.FColor{R: float32(gp.Color.R) * colourScale, G: float32(gp.Color.G) * colourScale, B: float32(gp.Color.B) * colourScale, A: opacity}
}

// brightnessRatio is how much of base's brightest channel eff keeps, 255 when eff is as bright or brighter. A colour
// glyph cannot be recoloured, so an effect that darkens the text fades it instead.
func brightnessRatio(base, eff sdl.Color) uint8 {
	ref := max(base.R, base.G, base.B)
	if ref == 0 {
		return channelMax // a black base has no brightness to scale
	}
	e := max(eff.R, eff.G, eff.B)
	if e >= ref {
		return channelMax
	}
	return uint8(uint32(e) * channelMax / uint32(ref))
}

func appendQuad(vertices []sdl.Vertex, e *atlasEntry, x, y, scale float32, col sdl.FColor) []sdl.Vertex {
	w, h := float32(e.w)*scale, float32(e.h)*scale
	return append(vertices,
		sdl.Vertex{Position: sdl.FPoint{X: x, Y: y}, Color: col, TexCoord: sdl.FPoint{X: e.u0, Y: e.v0}},
		sdl.Vertex{Position: sdl.FPoint{X: x + w, Y: y}, Color: col, TexCoord: sdl.FPoint{X: e.u1, Y: e.v0}},
		sdl.Vertex{Position: sdl.FPoint{X: x, Y: y + h}, Color: col, TexCoord: sdl.FPoint{X: e.u0, Y: e.v1}},
		sdl.Vertex{Position: sdl.FPoint{X: x + w, Y: y + h}, Color: col, TexCoord: sdl.FPoint{X: e.u1, Y: e.v1}},
	)
}

// growIndices makes the shared index list cover n quads: two triangles over each four vertices.
func (a *atlas) growIndices(n int) {
	for have := len(a.indices) / quadIndices; have < n; have++ {
		base := int32(have * quadVertices)
		a.indices = append(a.indices, base+quadTopLeft, base+quadTopRight, base+quadBottomLeft, base+quadBottomLeft, base+quadTopRight, base+quadBottomRight)
	}
}
