package uikit

import (
	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/helper/value"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"image"
	"image/color"
	"math"
	"strconv"
	"time"
)

// Chrome shape presets: chrome.go recolours the kit, this reshapes it. Hit-testing stays the same rectangle everywhere.
// White-RGB, straight-alpha masks (fill and stroke, per shape and tier) are uploaded once into the eviction-exempt
// pinned tier under shape:// keys, then drawn 9-slice and tinted per draw, so colour and translucency survive at zero
// per-frame allocation.
// Sharp is the default: with it, or before masks are resident, every shaped draw falls through to plain Fill and
// Border. It has no mask.
const ShapeSharp = "sharp" // flat rect — the byte-identical default (no mask)

const ShapeRounded = "rounded" // rounded-rectangle corners (radius by tier)

const ShapePillKey = "pill" // full-radius pill: corner = min(w,h)/2 at draw time

// ShapeRadiusTiers is the number of "rounded" corner-radius classes, a named cap on the mask cache (hard rule 4). It
// must match config.ShapeRadiusTiers.
const ShapeRadiusTiers = 4

// shapeTierRadii maps each tier to its corner radius in device px; even the largest fits a stock button without the
// corners meeting. Pill ignores it.
var shapeTierRadii = [ShapeRadiusTiers]int32{4, 8, 12, 16}

// shapeMaskCenter is the solid center span (px) the 9-slice stretches; tiny, to keep each pinned mask small (side =
// 2*radius + center).
const shapeMaskCenter = int32(4)

// shapeStrokePx is the border mask's ring thickness, a hair over the flat Border's 1px so it reads on a curve. Device
// px: the Copies stretch with the edges.
const shapeStrokePx = int32(2)

// shapeMaskAA is the band (px) at the rounded edge over which alpha falls from 255 to 0.
const shapeMaskAA = float64(1.2)

// shapeLabelInset is the extra padding (px, each side) a shaped button's label gets so a glyph never tucks under a
// corner.
const shapeLabelInset = int32(3)

// shapeHealPeriod paces re-rastering the masks after a T1 eviction dropped the pinned pages.
const shapeHealPeriod = 2 * time.Second

// shapeTexKey builds the pinned-tier key shape://<kind>/<role>/<tier>; the scheme can't collide with asset URLs or
// theme:// keys. Called only on build, heal and the per-frame refresh, never per widget.
func shapeTexKey(kind, role string, tier int) string {
	return "shape://" + kind + "/" + role + "/" + strconv.Itoa(tier)
}

// shapeMaskKinds is the shapes that have masks. It bounds the cache at 16 pinned masks; only the active shape's are
// built.
var shapeMaskKinds = []string{ShapeRounded, ShapePillKey}

// rasterFillMask rasters a square rounded-rect silhouette, anti-aliased at the corner arc. RGB stays 255 and only alpha
// carries the shape, so SetColorMod tints it under BLENDMODE_BLEND.
func rasterFillMask(radius int32) *image.RGBA {
	dim := 2*radius + shapeMaskCenter
	img := image.NewRGBA(image.Rect(0, 0, int(dim), int(dim)))
	for y := int32(0); y < dim; y++ {
		for x := int32(0); x < dim; x++ {
			cov := roundedRectCoverage(x, y, dim, radius)
			img.SetRGBA(int(x), int(y), color.RGBA{R: alphaOpaque, G: alphaOpaque, B: alphaOpaque, A: uint8(cov * alphaOpaque)})
		}
	}
	return img
}

// rasterStrokeMask rasters a ring on the same outline as the fill: alpha peaks on the outline and falls to 0 either
// side.
func rasterStrokeMask(radius int32) *image.RGBA {
	dim := 2*radius + shapeMaskCenter
	img := image.NewRGBA(image.Rect(0, 0, int(dim), int(dim)))
	half := float64(shapeStrokePx) / 2
	for y := int32(0); y < dim; y++ {
		for x := int32(0); x < dim; x++ {
			// 0 is on the outline, positive outside; a ring is |sd| within half the stroke width.
			sd := roundedRectSignedDist(x, y, dim, radius)
			cov := 1 - value.Clamp((math.Abs(sd)-half)/shapeMaskAA, 0, 1)
			img.SetRGBA(int(x), int(y), color.RGBA{R: alphaOpaque, G: alphaOpaque, B: alphaOpaque, A: uint8(cov * alphaOpaque)})
		}
	}
	return img
}

// roundedRectSignedDist is the signed distance from pixel (x,y)'s centre to the rounded-rect outline in the dim×dim
// square; <0 inside, >0 outside.
func roundedRectSignedDist(x, y, dim, radius int32) float64 {
	cx := float64(x) + pixelCentre - float64(dim)/2
	cy := float64(y) + pixelCentre - float64(dim)/2
	half := float64(dim) / 2
	r := float64(radius)
	// A point's offset beyond the square shrunk by r on each side, minus r for the corner rounding.
	qx := math.Abs(cx) - (half - r)
	qy := math.Abs(cy) - (half - r)
	ox := math.Max(qx, 0)
	oy := math.Max(qy, 0)
	outside := math.Hypot(ox, oy)
	inside := math.Min(math.Max(qx, qy), 0)
	return outside + inside - r
}

// roundedRectCoverage returns the fill coverage [0,1] of pixel (x,y), anti-aliased across the corner arc.
func roundedRectCoverage(x, y, dim, radius int32) float64 {
	sd := roundedRectSignedDist(x, y, dim, radius)
	return value.Clamp(pixelCentre-sd/shapeMaskAA, 0, 1)
}

const shapeRoleFill = "fill"

const shapeRoleStroke = "stroke"

// ShapeMasks is a chrome shape as 9-slice alpha masks, white and tinted per draw; the zero value is sharp corners.
type ShapeMasks struct {
	Fill   *sdl.Texture // the filled silhouette; nil draws sharp
	Stroke *sdl.Texture // the one-pixel outline ring
	Dim    int32        // the masks' side length in pixels
	Radius int32        // the corner's side in the mask, in pixels
	Pill   bool         // corners are half the drawn rect's shorter side
}

// Draw.SetShapeMasks sets the chrome shape for the frames that follow.
func (dr *Draw) SetShapeMasks(m ShapeMasks) { dr.shape = m }

// shaped reports whether panels and buttons draw in a shape rather than sharp.
func (dr *Draw) shaped() bool { return dr.shape.Fill != nil && dr.shape.Stroke != nil }

// Draw.FillShaped fills r with col in the active chrome shape, or exactly c.Draw.Fill on sharp or before masks are resident.
// Panel bodies under a flat title bar stay on Fill: the sharp bar would poke square nubs past rounded corners.
func (dr *Draw) FillShaped(r sdl.Rect, col sdl.Color) {
	if !dr.shaped() {
		dr.Fill(r, col)
		return
	}
	dr.draw9Slice(dr.shape.Fill, r, col)
}

// Draw.BorderShaped outlines r in col in the active chrome shape, or exactly c.Draw.Border on sharp or before masks are resident.
func (dr *Draw) BorderShaped(r sdl.Rect, col sdl.Color) {
	if !dr.shaped() {
		dr.Border(r, col)
		return
	}
	dr.draw9Slice(dr.shape.Stroke, r, col)
}

// draw9Slice paints a mask into dst as a 9-slice tinted to col, with corners at the mask radius (min(w,h)/2 for pill).
// The scratch rects keep &local from escaping through cgo.
// The mods are deliberately not restored to 255: these textures are shape-dedicated and every draw re-sets both. Don't
// copy this onto a texture anything else draws.
func (dr *Draw) draw9Slice(tex *sdl.Texture, dst sdl.Rect, col sdl.Color) {
	if dst.W <= 0 || dst.H <= 0 {
		return
	}
	_ = tex.SetColorMod(col.R, col.G, col.B)
	_ = tex.SetAlphaMod(col.A)

	src := dr.shape.Radius
	dim := dr.shape.Dim
	// Clamp to half the smaller dimension so the corners never overlap. Pill wants the full half for true semicircles.
	corner := src
	if dr.shape.Pill {
		corner = min(dst.W, dst.H) / 2
	}
	if maxC := min(dst.W, dst.H) / 2; corner > maxC {
		corner = maxC
	}
	if corner < 1 {
		// Degenerate (a 1px clip strip): a plain tinted stretch is cheaper than nine Copies.
		dr.copy9(tex, 0, 0, dim, dim, dst.X, dst.Y, dst.W, dst.H)
		return
	}
	srcCenter := dim - 2*src // source center/edge span
	if srcCenter < 1 {
		srcCenter = 1
	}
	dstMidW := dst.W - 2*corner
	dstMidH := dst.H - 2*corner
	lx, mx, rx := dst.X, dst.X+corner, dst.X+dst.W-corner
	ty, my, by := dst.Y, dst.Y+corner, dst.Y+dst.H-corner

	dr.copy9(tex, 0, 0, src, src, lx, ty, corner, corner)             // TL
	dr.copy9(tex, dim-src, 0, src, src, rx, ty, corner, corner)       // TR
	dr.copy9(tex, 0, dim-src, src, src, lx, by, corner, corner)       // BL
	dr.copy9(tex, dim-src, dim-src, src, src, rx, by, corner, corner) // BR
	if dstMidW > 0 {
		dr.copy9(tex, src, 0, srcCenter, src, mx, ty, dstMidW, corner)       // top
		dr.copy9(tex, src, dim-src, srcCenter, src, mx, by, dstMidW, corner) // bottom
	}
	if dstMidH > 0 {
		dr.copy9(tex, 0, src, src, srcCenter, lx, my, corner, dstMidH)       // left
		dr.copy9(tex, dim-src, src, src, srcCenter, rx, my, corner, dstMidH) // right
	}
	if dstMidW > 0 && dstMidH > 0 {
		dr.copy9(tex, src, src, srcCenter, srcCenter, mx, my, dstMidW, dstMidH)
	}
}

// copy9 blits one 9-slice cell through the scratch rects: a &sdl.Rect local would heap-allocate per Copy through cgo.
func (dr *Draw) copy9(tex *sdl.Texture, sx, sy, sw, sh, dx, dy, dw, dh int32) {
	if dw <= 0 || dh <= 0 || sw <= 0 || sh <= 0 {
		return
	}
	dr.shapeSrcScratch = sdl.Rect{X: sx, Y: sy, W: sw, H: sh}
	dr.shapeDstScratch = sdl.Rect{X: dx, Y: dy, W: dw, H: dh}
	dr.copy(tex, &dr.shapeSrcScratch, &dr.shapeDstScratch)
}

// ShapeCache keeps the chrome shape's masks resident in a texture store's pinned tier and resolves them once a frame.
// The zero value has built nothing. Render thread only.
type ShapeCache struct {
	built   bool
	gen     uint64    // the store generation the masks were seen at; a move means an eviction may have dropped them
	shape   string    // the preset the resident masks were built for
	builtAt time.Time // last build, to pace rebuilds after an eviction
	// resolved* remember the last resolve, so a settled frame skips the store lookups and allocates nothing. Every
	// store change that could free the textures bumps the generation.
	resolvedShape string
	resolvedTier  int
	resolvedGen   uint64
	resolved      ShapeMasks
}

// Masks returns shape's masks at tier from store, building them when absent; zero (sharp) for Sharp, a nil store, or
// masks not resident yet.
func (s *ShapeCache) Masks(store *render.TextureStore, shape string, tier int, now time.Time) ShapeMasks {
	if shape == ShapeSharp || store == nil {
		s.resolvedShape = "" // a later non-sharp pick resolves again
		return ShapeMasks{}
	}
	if gen := store.Generation(); s.shape != shape || !s.built || gen != s.gen {
		stale := s.shape != shape || !s.built
		switch {
		case stale:
			s.build(store, shape, now)
		case !shapeMaskResident(store, shape):
			if now.Sub(s.builtAt) > shapeHealPeriod {
				s.build(store, shape, now)
			}
		default:
			s.gen = gen // still resident; take the new generation
		}
	}
	// Pill always uses the largest tier, the highest-resolution corner, and the min(w,h)/2 draw rule.
	pill := shape == ShapePillKey
	if pill {
		tier = ShapeRadiusTiers - 1
	}
	if tier < 0 || tier >= ShapeRadiusTiers {
		tier = 0
	}
	gen := store.Generation()
	if shape == s.resolvedShape && tier == s.resolvedTier && gen == s.resolvedGen {
		return s.resolved
	}
	fill, fok := store.Get(shapeTexKey(shape, shapeRoleFill, tier))
	stroke, sok := store.Get(shapeTexKey(shape, shapeRoleStroke, tier))
	if !fok || !sok || len(fill.Frames) == 0 || len(stroke.Frames) == 0 {
		s.resolvedShape = "" // not resident yet: sharp this frame, resolve again next frame
		return ShapeMasks{}
	}
	radius := shapeTierRadii[tier]
	s.resolved = ShapeMasks{Fill: fill.Frames[0], Stroke: stroke.Frames[0], Dim: 2*radius + shapeMaskCenter,
		Radius: radius, Pill: pill}
	s.resolvedShape, s.resolvedTier, s.resolvedGen = shape, tier, gen
	return s.resolved
}

// Invalidate forgets the masks, so the next Masks builds them again. Call it after the store was purged mid-frame, and
// draw sharp until then: Purge destroys pinned pages at once.
func (s *ShapeCache) Invalidate() {
	s.built = false
	s.resolvedShape = ""
}

// build rasters shape's masks for every tier into store's pinned tier, removing the other shapes' masks. Uploading
// destroys any page it replaces, so building twice is harmless.
func (s *ShapeCache) build(store *render.TextureStore, shape string, now time.Time) {
	s.shape, s.builtAt = shape, now
	for _, kind := range shapeMaskKinds {
		if kind == shape {
			continue
		}
		for tier := 0; tier < ShapeRadiusTiers; tier++ {
			store.Remove(shapeTexKey(kind, shapeRoleFill, tier))
			store.Remove(shapeTexKey(kind, shapeRoleStroke, tier))
		}
	}
	ok := true
	for tier := 0; tier < ShapeRadiusTiers; tier++ {
		radius := shapeTierRadii[tier]
		side := int(2*radius + shapeMaskCenter)
		fill := &assets.Decoded{Frames: []*image.RGBA{rasterFillMask(radius)}, Delays: []time.Duration{0}, Width: side, Height: side}
		stroke := &assets.Decoded{Frames: []*image.RGBA{rasterStrokeMask(radius)}, Delays: []time.Duration{0}, Width: side, Height: side}
		if err := store.UploadPinned(shapeTexKey(shape, shapeRoleFill, tier), fill); err != nil {
			ok = false
		}
		if err := store.UploadPinned(shapeTexKey(shape, shapeRoleStroke, tier), stroke); err != nil {
			ok = false
		}
	}
	s.built = ok
	s.gen = store.Generation()
}

// shapeMaskResident reports whether shape's tier-0 fill mask is still in store.
func shapeMaskResident(store *render.TextureStore, shape string) bool {
	page, ok := store.Get(shapeTexKey(shape, shapeRoleFill, 0))
	return ok && page != nil && len(page.Frames) > 0
}
