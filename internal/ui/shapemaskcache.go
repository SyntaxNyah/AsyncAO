package ui

import (
	"image"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
)

// buildShapeMasks rasters the active shape's masks across every tier and uploads them to the pinned tier. Render thread
// only. Idempotent: UploadPinned destroys any page it replaces.
func (a *App) buildShapeMasks() {
	shape := a.d.Prefs.ChromeShape()
	a.shapeMaskShape = shape
	a.shapeMaskAt = a.now()
	if a.d.Store != nil {
		// A preset switch abandons the old shape's masks, so sweep them rather than leave dead eviction-exempt bytes.
		// Callers re-resolve the Ctx mask pointers immediately after, so nothing dangles on the queued destroys.
		for _, kind := range shapeMaskKinds {
			if kind == shape {
				continue
			}
			for tier := 0; tier < shapeRadiusTiers; tier++ {
				a.d.Store.Remove(shapeTexKey(kind, shapeRoleFill, tier))
				a.d.Store.Remove(shapeTexKey(kind, shapeRoleStroke, tier))
			}
		}
	}
	if shape == shapeSharp || a.d.Store == nil {
		// Nothing to build; mark built so we don't spin. A Settings change to a real shape rebuilds explicitly.
		a.shapeMasksBuilt = true
		a.shapeMasksGen = a.shapeStoreGen()
		return
	}
	ok := true
	for tier := 0; tier < shapeRadiusTiers; tier++ {
		radius := shapeTierRadii[tier]
		fill := &assets.Decoded{
			Frames: []*image.RGBA{rasterFillMask(radius)},
			Delays: []time.Duration{0},
			Width:  int(2*radius + shapeMaskCenter), Height: int(2*radius + shapeMaskCenter),
		}
		stroke := &assets.Decoded{
			Frames: []*image.RGBA{rasterStrokeMask(radius)},
			Delays: []time.Duration{0},
			Width:  int(2*radius + shapeMaskCenter), Height: int(2*radius + shapeMaskCenter),
		}
		if err := a.d.Store.UploadPinned(shapeTexKey(shape, shapeRoleFill, tier), fill); err != nil {
			ok = false
		}
		if err := a.d.Store.UploadPinned(shapeTexKey(shape, shapeRoleStroke, tier), stroke); err != nil {
			ok = false
		}
	}
	a.shapeMasksBuilt = ok
	a.shapeMasksGen = a.shapeStoreGen()
}

// shapeStoreGen reads the texture store generation, 0 when the store is absent.
func (a *App) shapeStoreGen() uint64 {
	if a.d.Store == nil {
		return 0
	}
	return a.d.Store.Generation()
}

// refreshShapeMasks is the frame-start hook: it resolves the active shape's masks into Ctx and lazily rebuilds them
// when absent. Zero alloc in the steady state.
func (a *App) refreshShapeMasks() {
	c := a.ctx
	shape := a.d.Prefs.ChromeShape()
	tier := a.d.Prefs.ChromeShapeTier()
	c.activeShape = shape
	// The default, and it must stay a cheap early exit.
	if shape == shapeSharp {
		c.shapeMaskReady = false
		c.shapeFillTex, c.shapeStrokeTex = nil, nil
		a.shapeResolvedShape = "" // drop the memo; a later non-sharp pick re-resolves
		return
	}
	// Rebuild if the shape changed or the generation moved (an eviction may have dropped the pages), paced so streaming
	// bumps can't rebuild every frame.
	if a.d.Store != nil {
		gen := a.shapeStoreGen()
		stale := a.shapeMaskShape != shape || !a.shapeMasksBuilt
		if stale || gen != a.shapeMasksGen {
			// If the fill mask is gone, heal (paced); a shape change rebuilds now.
			if stale || !a.shapeMaskResident(shape) {
				if stale || a.now().Sub(a.shapeMaskAt) > shapeHealPeriod {
					a.buildShapeMasks()
				}
			} else {
				// Masks still resident; adopt the new generation.
				a.shapeMasksGen = gen
			}
		}
	}
	// Pill always uses the largest tier (highest-resolution corner) and the min(w,h)/2 draw rule.
	c.shapePill = shape == shapePillKey
	if c.shapePill {
		tier = shapeRadiusTiers - 1
	}
	if tier < 0 || tier >= shapeRadiusTiers {
		tier = 0
	}
	// Same shape and tier at the same generation: the pointers are still valid, because every store mutation that could
	// free them bumps it. Skipping the key concat keeps this hook zero-alloc. Read after any rebuild above, so a fresh
	// build re-resolves.
	gen := a.shapeStoreGen()
	if c.shapeMaskReady && shape == a.shapeResolvedShape && tier == a.shapeResolvedTier && gen == a.shapeResolvedGen {
		return
	}
	radius := shapeTierRadii[tier]
	fillPage, fok := a.shapePage(shape, shapeRoleFill, tier)
	strokePage, sok := a.shapePage(shape, shapeRoleStroke, tier)
	if !fok || !sok || len(fillPage.Frames) == 0 || len(strokePage.Frames) == 0 {
		// Not resident yet: fall through to sharp this frame; the next frame retries.
		c.shapeMaskReady = false
		c.shapeFillTex, c.shapeStrokeTex = nil, nil
		a.shapeResolvedShape = "" // no memo — retry the resolve next frame
		return
	}
	c.shapeFillTex = fillPage.Frames[0]
	c.shapeStrokeTex = strokePage.Frames[0]
	c.shapeMaskDim = 2*radius + shapeMaskCenter
	c.shapeMaskR = radius
	c.shapeMaskReady = true
	a.shapeResolvedShape, a.shapeResolvedTier, a.shapeResolvedGen = shape, tier, gen
}

// invalidateShapeMasks forces the rest of this frame to sharp and rebuilds at the next refreshShapeMasks. Must be
// called after any mid-frame store invalidation: Purge destroys pinned pages synchronously (textures.go), so a later
// shaped draw would Copy a freed texture.
func (a *App) invalidateShapeMasks() {
	a.shapeMasksBuilt = false
	a.shapeResolvedShape = "" // drop the resolve memo with the pointers
	c := a.ctx
	c.shapeMaskReady = false
	c.shapeFillTex, c.shapeStrokeTex = nil, nil
}

// shapeMaskResident reports whether the shape's tier-0 fill mask is still in the store.
func (a *App) shapeMaskResident(shape string) bool {
	if a.d.Store == nil {
		return false
	}
	page, ok := a.d.Store.Get(shapeTexKey(shape, shapeRoleFill, 0))
	return ok && page != nil && len(page.Frames) > 0
}

// shapePage fetches a resident mask from the pinned tier. No cache needed: refreshShapeMasks resolves pointers once per
// frame, so this runs a handful of times at most.
func (a *App) shapePage(kind, role string, tier int) (*render.TexturePage, bool) {
	if a.d.Store == nil {
		return nil, false
	}
	return a.d.Store.Get(shapeTexKey(kind, role, tier))
}
