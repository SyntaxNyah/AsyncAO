package uikit

// Scale owns logical-to-device scale state.
type Scale struct {
	// textDevPct is the device font scale (device px = logical px × textDevPct/100). Normally uiPct; export and
	// offscreen paths set it to DefaultScalePct so the UI scale can't leak into export resolution.
	textDevPct int32
	// uiPct is the global render scale percent; mouse coordinates unproject through it so hit-tests stay exact.
	uiPct int32
	// devScale: drawable px per window point (2 on macOS Retina, 1 elsewhere); folds into text raster only.
	devScale float32
	// renderPctOverride, when non-zero, is the scale Ren is actually at during an offscreen pass with its own SetScale.
	// Only the device-exact message blit consults it.
	renderPctOverride int32
	fonts             *Fonts
	text              *Text
}

func newScale() *Scale { return &Scale{} }

// SetUI stores the render scale for mouse unprojection and drives the text device scale, so glyphs rasterize at
// final size rather than being stretched by SetScale.
func (sc *Scale) SetUI(pct int) {
	if pct <= 0 {
		pct = DefaultScalePct
	}
	sc.uiPct = int32(pct)
	sc.SetTextDev(int(float32(pct)*sc.devScale + roundHalf)) // device scale (crisp); mouse stays logical
}

// Device is drawable pixels per window point.
func (sc *Scale) Device() float32 { return sc.devScale }

// Scale.TextDevPct is the scale glyphs are rasterised at, in percent of logical pixels.
func (sc *Scale) TextDevPct() int32 { return sc.textDevPct }

// SetDeviceFactor records drawable px per window point. It folds into text raster only, never mouse unprojection:
// SDL reports the mouse in points on macOS, so the pointer stays on the logical scale.
func (sc *Scale) SetDeviceFactor(f float32) {
	if f < 1 {
		f = 1
	}
	if sc.devScale == f {
		return
	}
	sc.devScale = f
	sc.SetTextDev(int(float32(sc.uiPct)*f + roundHalf))
}

// RenderPct reports the scale Ren is drawing at. The device-exact blit needs this, not textDevPct: the export
// bracket moves textDevPct alone, the pinned-tab pass the renderer alone. It also avoids Ren.GetScale(), which
// allocates through cgo.
func (sc *Scale) RenderPct() int32 {
	if sc.renderPctOverride > 0 {
		return sc.renderPctOverride
	}
	return sc.uiPct
}

// BeginRenderOverride / Scale.EndRenderOverride bracket an offscreen pass that sets its own renderer scale.
func (sc *Scale) BeginRenderOverride(pct int32) { sc.renderPctOverride = pct }

func (sc *Scale) EndRenderOverride() { sc.renderPctOverride = 0 }

// SetTextDev sets the device font scale and rebuilds device chrome. A no-op when unchanged, so it is safe per
// frame. Render thread.
func (sc *Scale) SetTextDev(pct int) {
	if pct <= 0 {
		pct = DefaultScalePct
	}
	if int32(pct) == sc.textDevPct {
		return
	}
	sc.textDevPct = int32(pct)
	sc.fonts.rebuildDeviceChrome()
	// Label and emoji caches carry device-face pointers that just changed; a scale change is a user action.
	sc.text.PurgeCache()
	clear(sc.text.widthCache)
	clear(sc.text.devWidthCache) // device-face field memo carries the OLD device point size
}

func (sc *Scale) toLogical(v int32) int32 {
	if sc.uiPct == 0 || sc.uiPct == DefaultScalePct {
		return v
	}
	return v * DefaultScalePct / sc.uiPct
}
