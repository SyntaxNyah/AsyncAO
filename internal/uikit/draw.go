package uikit

import (
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// Draw owns drawing state and renderer scratch.
type Draw struct {
	// copies draws images through copies already scaled, mirrored, tinted and faded on SDL's software renderer.
	copies *render.CopyCache
	// muted renders Checkbox rows greyed and inert because a master toggle overrules them. They still draw and register
	// with onRow, so settings search finds them.
	muted bool
	// clipOn/clipRect mirror the renderer clip so Input.Hovering() can refuse hits outside it without a cgo query per hit
	// test.
	clipOn   bool
	clipRect sdl.Rect
	// cgoRect is the scratch rect for SDL calls taking *sdl.Rect: a pointer escapes through cgo, so &local allocates on
	// every call. Safe to share: SDL copies the rect during the call, and Ctx is render-thread-only.
	cgoRect sdl.Rect
	// discTex, ringTex and iconTex are draw_shapes.go's masks, built on first use.
	discTex  *sdl.Texture
	ringTex  [roundRingCacheSize]*sdl.Texture
	ringKeys [roundRingCacheSize]roundRingKey
	ringNext int
	iconTex  [IconCount]*sdl.Texture
	// cgoSrc is the second scratch rect, for Renderer.Copy with a non-nil source; reusing cgoRect would have the
	// destination overwrite the source before SDL read it.
	cgoSrc sdl.Rect
	// shape is the chrome shape panels and buttons draw in, set once a frame; without masks they draw sharp.
	shape ShapeMasks
	// bareBox leaves the frame of a closed dropdown or a text area to the caller.
	bareBox         bool
	shapeSrcScratch sdl.Rect // 9-slice source-rect scratch (never &local)
	shapeDstScratch sdl.Rect // 9-slice dest-rect scratch (never &local)
	textureState    sdl.TextureState
	effects         *effectCache
	device          bool
	opacity         float32
	ren             *sdl.Renderer
}

func (dr *Draw) cgoScratch() *sdl.Rect { return &dr.cgoRect }

func newDraw(ren *sdl.Renderer) *Draw {
	return &Draw{ren: ren, copies: render.NewCopyCache(ren), effects: newEffectCache(ren), opacity: 1}
}

func (dr *Draw) fade(col sdl.Color) sdl.Color {
	if dr.opacity == 1 {
		return col
	}
	col.A = uint8(float32(col.A)*dr.opacity + pixelCentre)
	return col
}

// clipNowhereAt puts ClipNowhere far outside any window.
const clipNowhereAt = -1 << 14

// Fill draws a solid rect.
func (dr *Draw) Fill(r sdl.Rect, col sdl.Color) {
	const opaque = 255
	col = dr.fade(col)
	_ = dr.ren.SetDrawColor(col.R, col.G, col.B, col.A)
	dr.cgoRect = r // &local would escape through cgo and heap-allocate per call
	if col.A != opaque {
		_ = dr.ren.FillRect(&dr.cgoRect)
		return
	}
	// SDL's software renderer blends every pixel even at full alpha, about 14 times the cost of a plain fill.
	_ = dr.ren.SetDrawBlendMode(sdl.BLENDMODE_NONE)
	_ = dr.ren.FillRect(&dr.cgoRect)
	_ = dr.ren.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
}

// gradientSteps bounds the strips a vertical gradient draws.
const gradientSteps = int32(48)

// Draw.FillGradient paints r as a vertical gradient from top to bottom.
func (dr *Draw) FillGradient(r sdl.Rect, top, bottom sdl.Color) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	n := gradientSteps
	if r.H < n {
		n = r.H // never more strips than pixels
	}
	lerp := func(a, b uint8, t int32) uint8 { return uint8(int32(a) + (int32(b)-int32(a))*t/(n-1)) }
	if n == 1 {
		dr.Fill(r, top)
		return
	}
	for i := int32(0); i < n; i++ {
		y0, y1 := r.Y+i*r.H/n, r.Y+(i+1)*r.H/n
		dr.Fill(sdl.Rect{X: r.X, Y: y0, W: r.W, H: y1 - y0},
			sdl.Color{R: lerp(top.R, bottom.R, i), G: lerp(top.G, bottom.G, i), B: lerp(top.B, bottom.B, i), A: alphaOpaque})
	}
}

// Border outlines a rect.
func (dr *Draw) Border(r sdl.Rect, col sdl.Color) {
	col = dr.fade(col)
	_ = dr.ren.SetDrawColor(col.R, col.G, col.B, col.A)
	dr.cgoRect = r // &local would escape through cgo and heap-allocate per call
	_ = dr.ren.DrawRect(&dr.cgoRect)
}

// ClipNowhere is a far off-screen 1x1 rect standing in for an empty clip: SDL treats a w<=0 || h<=0 rect as "disable
// clipping" (SDL_render.c), the opposite of what the caller wants.
var ClipNowhere = sdl.Rect{X: clipNowhereAt, Y: clipNowhereAt, W: 1, H: 1}

// clipIntersect is Draw.PushClip's arithmetic: an inner clip can only narrow; a disjoint result becomes ClipNowhere.
func clipIntersect(r, prev sdl.Rect, had bool) sdl.Rect {
	if had {
		sect, hit := r.Intersect(&prev)
		if !hit || sect.W <= 0 || sect.H <= 0 {
			return ClipNowhere
		}
		return sect
	}
	if r.W <= 0 || r.H <= 0 {
		return ClipNowhere
	}
	return r
}

// ClipToken is the clip Draw.PushClip replaced, for Draw.PopClip to put back.
type ClipToken struct {
	rect sdl.Rect
	on   bool
}

// Draw.PushClip scissors to r intersected with the clip in force and returns the clip it replaced for Draw.PopClip.
// Intersecting matters: an inner push reaching outside the panel (Text.LabelEmoji's raster band on a part-scrolled row) would
// otherwise let that row paint over the border. A value token, no closure, so per-frame list draws stay
// allocation-free.
func (dr *Draw) PushClip(r sdl.Rect) ClipToken {
	// From the mirror fields: GetClipRect's named-return pointer allocates through cgo. The mirror is authoritative
	// because all nested clipping flows through Draw.PushClip/Draw.PopClip; raw Ren.SetClipRect sites are leaf draw-only regions.
	prev := ClipToken{rect: dr.clipRect, on: dr.clipOn}
	r = clipIntersect(r, prev.rect, prev.on)
	dr.cgoRect = r // &local would escape through cgo and heap-allocate per call
	_ = dr.ren.SetClipRect(&dr.cgoRect)
	// Mirrored so Input.Hovering() can honour it without a cgo query per hit test.
	dr.clipOn, dr.clipRect = true, r
	return prev
}

// Draw.PushMuted greys out and disarms every Checkbox until Draw.PopMuted; returns the previous value so the brackets nest.
func (dr *Draw) PushMuted(on bool) (prev bool) {
	prev, dr.muted = dr.muted, dr.muted || on
	return prev
}

// Draw.SetBareBox leaves the frame of a closed dropdown, a text area or a scrollbar to the caller until it is set back.
func (dr *Draw) SetBareBox(on bool) { dr.bareBox = on }

// Draw.PopMuted restores the mute state captured by Draw.PushMuted.
func (dr *Draw) PopMuted(prev bool) { dr.muted = prev }

// Draw.PopClip puts back the clip Draw.PushClip replaced.
func (dr *Draw) PopClip(prev ClipToken) {
	dr.clipOn, dr.clipRect = prev.on, prev.rect
	if prev.on {
		dr.cgoRect = prev.rect // &prev would escape through cgo and heap-allocate per call
		_ = dr.ren.SetClipRect(&dr.cgoRect)
	} else {
		_ = dr.ren.SetClipRect(nil)
	}
}

// copy draws src of tex into dst as Ren.Copy does, through the copy cache.
func (dr *Draw) copy(tex *sdl.Texture, src, dst *sdl.Rect) {
	if dr.device {
		dr.copyDevice(tex, src, dst, sdl.FLIP_NONE)
		return
	}
	_ = dr.copies.Copy(dr.ren, tex, src, dst)
}

func (dr *Draw) copyDevice(tex *sdl.Texture, src, dst *sdl.Rect, flip sdl.RendererFlip) {
	if tex == nil {
		return
	}
	previous := uint8(alphaOpaque)
	faded := dr.opacity != 1
	if faded {
		tex.State(&dr.textureState)
		previous = dr.textureState.A
		_ = tex.SetAlphaMod(uint8(float32(previous)*dr.opacity + pixelCentre))
	}
	if flip == sdl.FLIP_NONE {
		_ = dr.ren.Copy(tex, src, dst)
	} else {
		_ = dr.ren.CopyEx(tex, src, dst, 0, nil, flip)
	}
	if faded {
		_ = tex.SetAlphaMod(previous)
	}
}

// Texture draws tex stretched over dst. Taking dst by value keeps it off the heap: only c's own rect crosses cgo.
func (dr *Draw) Texture(tex *sdl.Texture, dst sdl.Rect) {
	dr.cgoRect = dst
	dr.copy(tex, nil, &dr.cgoRect)
}

// TexturePart draws the src part of tex stretched over dst.
func (dr *Draw) TexturePart(tex *sdl.Texture, src, dst sdl.Rect) {
	dr.cgoSrc, dr.cgoRect = src, dst
	dr.copy(tex, &dr.cgoSrc, &dr.cgoRect)
}

// TextureRotated draws tex over dst turned deg degrees clockwise about dst's centre. SDL rotates
// nearest-neighbour, so angles off the quarter turns show jagged edges.
func (dr *Draw) TextureRotated(tex *sdl.Texture, dst sdl.Rect, deg float64) {
	if deg == 0 {
		dr.Texture(tex, dst)
		return
	}
	dr.cgoRect = dst
	_ = dr.ren.CopyEx(tex, nil, &dr.cgoRect, deg, nil, sdl.FLIP_NONE)
}

// TextureMirrored draws the src part of tex, or all of it when src is nil, flipped left to right over dst.
func (dr *Draw) TextureMirrored(tex *sdl.Texture, src *sdl.Rect, dst sdl.Rect) {
	dr.cgoRect = dst
	dr.copyFlip(tex, src, &dr.cgoRect, sdl.FLIP_HORIZONTAL)
}

// Draw.ClipRect is the clip Draw.PushClip put in force; c owns it and callers only read it.
func (dr *Draw) ClipRect() *sdl.Rect { return &dr.clipRect }

// copyFlip is copy mirrored by flip.
func (dr *Draw) copyFlip(tex *sdl.Texture, src, dst *sdl.Rect, flip sdl.RendererFlip) {
	if dr.device {
		dr.copyDevice(tex, src, dst, flip)
		return
	}
	_ = dr.copies.CopyFlip(dr.ren, tex, src, dst, flip)
}
