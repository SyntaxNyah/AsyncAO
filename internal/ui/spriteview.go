package ui

import (
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/media"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/scene"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// spriteSource is one sprite page to present: its asset base, fallback spellings, asset type for a fetch and the
// optional character whose char.ini scaling filter applies.
type spriteSource struct {
	base string
	alts []string
	kind assets.AssetType
	char string
}

// spriteEnv is what a presenter hands the shared sprite base, so the base has no App pointer and no UI controls.
type spriteEnv struct {
	store         *render.TextureStore
	media         *media.Manager
	prefs         *config.AssetPreferences
	urls          courtroom.URLBuilder
	now           time.Time
	ren           *sdl.Renderer
	charMeta      func(courtroom.URLBuilder, string) charMeta
	noteAnimating func()
}

// spriteStyle is one sprite blit's style: optional source sub-rect, alpha, horizontal flip and whether the page loops.
type spriteStyle struct {
	src      *sdl.Rect
	alpha    uint8
	flip     bool
	animated bool
}

// spriteLayout maps a source sprite into a stage rect: height-bound aspect fit, then a percent offset from centre.
type spriteLayout struct {
	offXPct int
	offYPct int
}

// previewScaling is the char.ini filter of the character behind one preview base; settled once its char.ini answered.
type previewScaling struct {
	base, char string
	mode       scene.ScalingMode
	settled    bool
}

// spriteView is the shared sprite presentation base: page lookup/fetch, the per-source animation clock, the char.ini
// scaling filter and the texture blit. Presenters own their own stage geometry, controls and activation.
type spriteView struct {
	source  spriteSource
	page    *render.TexturePage
	pageFor string
	pageGen uint64
	warmFor string
	animFor string
	animAt  time.Time
	scaling previewScaling
}

// show records a source, requests one fetch per source base when asked, and resets the animation and scaling state
// when the source's base or character changes.
func (v *spriteView) show(env spriteEnv, src spriteSource, fetch bool) {
	if src.kind == 0 {
		src.kind = assets.AssetTypeCharSprite
	}
	if v.source.base != src.base {
		v.animFor, v.animAt = "", time.Time{}
	}
	if v.source.base != src.base || v.source.char != src.char {
		v.scaling = previewScaling{}
	}
	v.source = src
	if fetch && src.base != "" && src.base != v.warmFor {
		v.warmFor = src.base
		if env.media != nil {
			env.media.Get(assets.ChainKey(src.base, src.kind), media.Now, 0, src.alts...)
		}
	}
}

// restartAnimation makes the next draw start the source's loop from frame 0.
func (v *spriteView) restartAnimation() {
	v.animFor, v.animAt = "", time.Time{}
}

// pageForSource returns the current source's texture page through a generation-guarded one-entry cache.
func (v *spriteView) pageForSource(env spriteEnv) (*render.TexturePage, bool) {
	if env.store == nil || v.source.base == "" {
		return nil, false
	}
	gen := env.store.Generation()
	if v.page != nil && v.pageFor == v.source.base && v.pageGen == gen {
		return v.page, true
	}
	page, ok := env.store.Get(v.source.base)
	v.pageFor, v.pageGen = v.source.base, gen
	if !ok {
		v.page = nil
		return nil, false
	}
	v.page = page
	return page, true
}

// draw paints page into dst with alpha/flip and the char.ini scaling filter. animated loops page frames on the
// per-source clock; false draws frame 0 (a static backdrop).
func (v *spriteView) draw(c *uikit.Ctx, env spriteEnv, page *render.TexturePage, dst sdl.Rect, style spriteStyle) bool {
	if c == nil || page == nil || len(page.Frames) == 0 {
		return false
	}
	animated := style.animated && len(page.Frames) > 1
	if animated && env.noteAnimating != nil {
		env.noteAnimating()
	}
	idx := 0
	if style.animated {
		if v.animFor != v.source.base || v.animAt.IsZero() {
			v.animFor, v.animAt = v.source.base, env.now
		}
		idx = pageFrameLoop(page, env.now.Sub(v.animAt))
	}
	nativeH := page.H
	if style.src != nil {
		nativeH = style.src.H
	}
	v.applyScaleMode(env, page, nativeH, dst.H)
	tex := page.Frames[idx]
	alpha := style.alpha
	if alpha == 0 {
		alpha = 255
	}
	if alpha != 255 {
		_ = tex.SetAlphaMod(alpha)
	}
	switch {
	case style.flip:
		c.Draw.TextureMirrored(tex, style.src, dst)
	case style.src != nil:
		c.Draw.TexturePart(tex, *style.src, dst)
	default:
		c.Draw.Texture(tex, dst)
	}
	if alpha != 255 {
		_ = tex.SetAlphaMod(255)
	}
	return true
}

// applyScaleMode gives a character sprite the courtroom's filter before it reaches the stage.
func (v *spriteView) applyScaleMode(env spriteEnv, page *render.TexturePage, nativeH, targetH int32) {
	if v.source.char == "" || env.ren == nil || env.charMeta == nil || env.prefs == nil {
		return
	}
	ps := &v.scaling
	if ps.base != v.source.base || ps.char != v.source.char {
		*ps = previewScaling{base: v.source.base, char: v.source.char}
	}
	if !ps.settled {
		m := env.charMeta(env.urls, ps.char)
		ps.mode, ps.settled = m.scaling, m.done
	}
	user := scene.ScalingMode(env.prefs.SpriteScalingMode())
	page.ApplyScaleMode(env.ren, render.SpriteScaleMode(user, ps.mode, nativeH, targetH))
}

// spriteFitSize fits srcW×srcH to height preserving aspect, optionally capping/flooring the width. minWidensOnly keeps
// the fitted height when flooring the width (the preview box's minimum width rule).
func spriteFitSize(srcW, srcH, height, maxW, minW int32, minWidensOnly bool) (w, h int32) {
	if srcH <= 0 {
		return 0, 0
	}
	w, h = srcW*height/srcH, height
	if maxW > 0 && w > maxW {
		w = maxW
		h = srcH * w / srcW
	}
	if minW > 0 && w < minW {
		w = minW
		if !minWidensOnly {
			h = srcH * w / srcW
		}
	}
	return w, h
}

// spriteStageRect fits a sprite to the stage height, centres it and applies percent offsets.
func spriteStageRect(stage sdl.Rect, srcW, srcH int32, layout spriteLayout) sdl.Rect {
	if srcH <= 0 {
		return sdl.Rect{X: stage.X, Y: stage.Y}
	}
	w, h := spriteFitSize(srcW, srcH, stage.H, 0, 0, false)
	return sdl.Rect{
		X: stage.X + (stage.W-w)/2 + int32(layout.offXPct)*stage.W/100,
		Y: stage.Y + int32(layout.offYPct)*stage.H/100,
		W: w,
		H: h,
	}
}
