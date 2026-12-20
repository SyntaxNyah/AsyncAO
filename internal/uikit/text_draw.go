package uikit

import (
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"unsafe"
)

// textCacheMax bounds the label texture cache, purged wholesale past it. Above the worst case visible at once
// (a 4K char-select grid draws about 1200 labels), so a purge stays rare.
const textCacheMax = 2048

// textKey keys the label cache by font pointer, so scaled fonts coexist with the chrome fonts in one cache.
type textKey struct {
	text  string
	color sdl.Color
	font  *ttf.Font
	// bold selects SDL_ttf's STYLE_BOLD; in the key because a bold and a plain string are different pixels.
	bold bool
	// tint marks a white label whose colour is applied when it is drawn.
	tint bool
}

type cachedText struct {
	tex  *sdl.Texture
	src  sdl.Rect // sub-rect inside tex (the atlas page or a dedicated texture)
	w, h int32    // DEVICE px of the rasterized texture
	// owned marks a dedicated non-atlas texture the purge must destroy individually.
	owned bool
	// devPct is the device font scale the texture was rasterized at (100 = 1:1); blitLabel divides w/h back to logical
	// by it.
	devPct int32
	// inkTop and inkBottom are the first and last device rows with a visible pixel; Text.IconLabel centres a symbol by them.
	inkTop, inkBottom int32
}

// logicalW is the device texture width divided by its raster scale.
func (t cachedText) logicalW() int32 { return uiLogicalFromDevice(t.w, t.devPct) }

// Label atlas: labels share pages, so a text-heavy frame costs a few texture binds instead of one per label.
// textAtlasPageEdge / textAtlasMaxPages bound the atlas; beyond that, labels fall back to dedicated textures.
const textAtlasPageEdge = 1024

const textAtlasMaxPages = 4

// textAtlasPad keeps one transparent pixel between labels so linear filtering never bleeds neighbors.
const textAtlasPad = 1

// shelfPacker allocates left-to-right shelves top-down inside one square page.
type shelfPacker struct {
	edge   int32
	penX   int32
	shelfY int32
	shelfH int32
}

// take reserves a w×h area, opening a new shelf when the row is full; ok=false when the page cannot fit it.
func (p *shelfPacker) take(w, h int32) (sdl.Rect, bool) {
	if w > p.edge || h > p.edge {
		return sdl.Rect{}, false
	}
	w += textAtlasPad
	h += textAtlasPad
	if p.penX+w > p.edge || h > p.shelfH {
		newY := p.shelfY + p.shelfH
		if newY+h > p.edge {
			return sdl.Rect{}, false
		}
		p.shelfY, p.shelfH, p.penX = newY, h, 0
	}
	r := sdl.Rect{X: p.penX, Y: p.shelfY, W: w - textAtlasPad, H: h - textAtlasPad}
	p.penX += w
	return r, true
}

// atlasPage is one shared label texture plus its packer state.
type atlasPage struct {
	shelfPacker
	tex *sdl.Texture
}

// textTexture returns and caches a label; labels pack into atlas pages, oversized ones get a dedicated texture.
func (tx *Text) textTexture(text string, col sdl.Color, font *ttf.Font) (cachedText, bool) {
	if text == "" || font == nil {
		return cachedText{}, false
	}
	return tx.textTextureBold(text, col, font, false)
}

// textTextureBold rasterizes through STYLE_BOLD rather than drawing twice a pixel apart: at a fractional scale the two
// passes land on separate sub-pixel phases and smear. The style is set on the device face for the one render and
// restored by defer, so the shared cached face never leaks a weight.
func (tx *Text) textTextureBold(text string, col sdl.Color, font *ttf.Font, bold bool) (cachedText, bool) {
	if text == "" || font == nil {
		return cachedText{}, false
	}
	return tx.textTextureCached(text, tx.draw.fade(col), font, bold, false, textRasterSync)
}

type textRasterMode uint8

const (
	textRasterSync textRasterMode = iota
	textRasterAsync
	textRasterPrepare
)

// paintTextTexture keeps animated paint values out of the raster cache. tint draws a white label through a colour mod.
func (tx *Text) paintTextTexture(text string, col sdl.Color, font *ttf.Font, bold, tint bool) (cachedText, bool) {
	if tint {
		col = sdl.Color{R: alphaOpaque, G: alphaOpaque, B: alphaOpaque, A: alphaOpaque}
	}
	return tx.textTextureCached(text, col, font, bold, tint, textRasterAsync)
}

func (tx *Text) preparePaintText(text string, col sdl.Color, font *ttf.Font, bold, tint bool) {
	if tint {
		col = sdl.Color{R: alphaOpaque, G: alphaOpaque, B: alphaOpaque, A: alphaOpaque}
	}
	_, _ = tx.textTextureCached(text, col, font, bold, tint, textRasterPrepare)
}

func (tx *Text) textTextureCached(text string, col sdl.Color, font *ttf.Font, bold, tint bool, mode textRasterMode) (cachedText, bool) {
	if text == "" || font == nil {
		return cachedText{}, false
	}
	// Cached by the logical font, rasterized with its device sibling; cachedText.devPct records the scale.
	// A textDevPct change purges the whole cache.
	key := textKey{text: text, color: col, font: font, bold: bold, tint: tint}
	if mode == textRasterSync {
		// A synchronous fallback supersedes its queued copy; the worker's late result is released by pollTextResults.
		delete(tx.pending, key)
	}
	if cached, ok := tx.textCache[key]; ok {
		return cached, true
	}
	if mode != textRasterSync && tx.worker != nil {
		if tx.pending[key] {
			tx.pollTextResults()
			cached, ok := tx.textCache[key]
			return cached, ok
		}
		if len(tx.pending) >= maxPendingTextRasters || tx.requests >= maxTextRequestsPerFrame {
			return cachedText{}, false
		}
		tx.requests++
		if request, ok := tx.newTextRequest(key, bold); ok {
			if tx.pending == nil {
				tx.pending = make(map[textKey]bool, maxPendingTextRasters)
			}
			tx.pending[key] = true
			if tx.worker.QueueText(request) {
				tx.pollTextResults()
				cached, ready := tx.textCache[key]
				return cached, ready
			}
			delete(tx.pending, key)
			return cachedText{}, false
		}
		return cachedText{}, false
	}
	if mode == textRasterPrepare {
		return cachedText{}, false
	}
	dev := tx.fonts.deviceTextFont(font) // chrome/set logical face → device-scaled face
	surf, err := tx.renderLabel(font, dev, text, col, bold)
	if err != nil {
		return cachedText{}, false
	}
	defer surf.Free()
	inkTop, inkBottom, _ := inkRows(surf)
	return tx.cacheTextSurface(key, surf, tx.scale.textDevPct, inkTop, inkBottom)
}

func (tx *Text) cacheTextSurface(key textKey, surf *sdl.Surface, devPct, inkTop, inkBottom int32) (cachedText, bool) {
	if len(tx.textCache) >= textCacheMax {
		tx.PurgeCache()
	}
	if tex, slot, ok := tx.atlasPlace(surf); ok {
		entry := cachedText{tex: tex, src: slot, w: surf.W, h: surf.H, devPct: devPct, inkTop: inkTop, inkBottom: inkBottom}
		tx.textCache[key] = entry
		return entry, true
	}

	// Atlas full or label oversized: dedicated texture.
	tex, err := tx.ren.CreateTextureFromSurface(surf)
	if err != nil {
		return cachedText{}, false
	}
	entry := cachedText{tex: tex, src: sdl.Rect{W: surf.W, H: surf.H}, w: surf.W, h: surf.H, owned: true, devPct: devPct, inkTop: inkTop, inkBottom: inkBottom}
	tx.textCache[key] = entry
	return entry, true
}

// renderLabel rasterizes text in dev, the device face of font: one render if dev has every glyph, else run by run on
// dev's baseline. SDL_ttf 3.2.2 places a fallback glyph by its own font's ascent, not the line's (fixed on main,
// unreleased). The label grows above dev's top only when a run's ink reaches past it.
func (tx *Text) renderLabel(font, dev *ttf.Font, text string, col sdl.Color, bold bool) (*sdl.Surface, error) {
	surf, _, err := tx.renderLabelBox(font, dev, text, col, bold)
	return surf, err
}

// renderLabelBox is renderLabel that also reports above, the rows over dev's ascent line; dev's glyph box (ascent to
// descent) starts there and is dev.Height() tall.
func (tx *Text) renderLabelBox(font, dev *ttf.Font, text string, col sdl.Color, bold bool) (*sdl.Surface, int32, error) {
	runs := tx.labelRuns(font, text, true)
	if runs == nil {
		surf, err := renderStyled(dev, text, col, bold)
		return surf, 0, err
	}
	return renderLabelRuns(dev, runs, col, bold)
}

func renderLabelRuns(dev *ttf.Font, runs []textRun, col sdl.Color, bold bool) (*sdl.Surface, int32, error) {
	surfs := make([]*sdl.Surface, 0, len(runs))
	defer func() {
		for _, s := range surfs {
			s.Free()
		}
	}()
	ascent := int32(dev.Ascent())
	var above, width int32 // rows a run's ink needs above dev's top; total width
	for _, r := range runs {
		s, err := renderStyled(r.face, r.text, col, bold)
		if err != nil {
			return nil, 0, err
		}
		surfs = append(surfs, s)
		if inkTop, _, inked := inkRows(s); inked { // a run with no ink (a space) needs no room
			above = max(above, int32(r.face.Ascent())-ascent-inkTop)
		}
		width += s.W
	}
	height := above + int32(dev.Height())
	for i, r := range runs {
		height = max(height, above+ascent-int32(r.face.Ascent())+surfs[i].H)
	}
	out, err := sdl.CreateRGBSurfaceWithFormat(0, width, height, 0, uint32(sdl.PIXELFORMAT_ARGB8888))
	if err != nil {
		return nil, 0, err
	}
	x := int32(0)
	for i, r := range runs {
		if err := surfs[i].CopyTo(out, x, above+ascent-int32(r.face.Ascent())); err != nil {
			out.Free()
			return nil, 0, err
		}
		x += surfs[i].W
	}
	return out, above, nil
}

// measureLabel is the width renderLabel draws at: one measure or the sum of runs. Measuring through the fallback chain
// rounds advances differently at run boundaries and would be off by a pixel.
func (tx *Text) measureLabel(f *ttf.Font, text string, bold bool) (int32, error) {
	runs := tx.labelRuns(f, text, false)
	if runs == nil {
		return sizeStyled(f, text, bold)
	}
	var width int32
	for _, r := range runs {
		w, err := sizeStyled(r.face, r.text, bold)
		if err != nil {
			return 0, err
		}
		width += w
	}
	return width, nil
}

// textRun is a maximal piece of a label drawn in one face.
type textRun struct {
	face *ttf.Font
	text string
}

// labelRuns splits text into maximal one-face runs, keeping whole emoji sequences in the colour face (joiners,
// variation selectors, skin tones), or a family or flag would split apart. device picks device faces for drawing; nil
// when font draws everything itself.
func (tx *Text) labelRuns(font *ttf.Font, text string, device bool) []textRun {
	s := tx.fonts.setOf(font)
	if !hasNonASCII(text) || s == nil || len(s.fonts) <= 1 {
		return nil // no fallback faces to take glyphs from
	}
	runes := []rune(text)
	faces, self, emoji := tx.fonts.CoverRunes(font, runes), font, s.emoji
	if device {
		faces, self, emoji = tx.fonts.deviceCoverRunes(font, runes), tx.fonts.deviceTextFont(font), tx.fonts.deviceEmojiFace(font)
	}
	if emoji != nil && render.NeedsEmojiFallback(text) {
		for i, isEmoji := range render.AssignEmoji(runes) {
			if isEmoji {
				faces[i] = emoji
			}
		}
	}
	if allSameFont(faces, self) {
		return nil
	}
	var runs []textRun
	for i := 0; i < len(runes); {
		j := i + 1
		for j < len(runes) && faces[j] == faces[i] {
			j++
		}
		runs = append(runs, textRun{face: faces[i], text: string(runes[i:j])})
		i = j
	}
	return runs
}

// renderStyled renders at a weight, restoring f's style so the shared face never leaks it.
func renderStyled(f *ttf.Font, text string, col sdl.Color, bold bool) (*sdl.Surface, error) {
	if bold {
		previous := f.GetStyle()
		f.SetStyle(previous | ttf.STYLE_BOLD)
		defer f.SetStyle(previous)
	}
	return f.RenderUTF8Blended(text, col)
}

// sizeStyled is renderStyled's measuring counterpart.
func sizeStyled(f *ttf.Font, text string, bold bool) (int32, error) {
	if bold {
		previous := f.GetStyle()
		f.SetStyle(previous | ttf.STYLE_BOLD)
		defer f.SetStyle(previous)
	}
	w, _, err := f.SizeUTF8(text)
	return int32(w), err
}

// atlasPlace uploads a label surface into a shared page, up to the cap; ok=false means use a dedicated texture.
func (tx *Text) atlasPlace(surf *sdl.Surface) (*sdl.Texture, sdl.Rect, bool) {
	// Texture.Update needs the page's pixel format (TTF blended output is ARGB8888, usually a no-op).
	up := surf
	if surf.Format.Format != uint32(sdl.PIXELFORMAT_ARGB8888) {
		conv, err := surf.ConvertFormat(uint32(sdl.PIXELFORMAT_ARGB8888), 0)
		if err != nil {
			return nil, sdl.Rect{}, false
		}
		defer conv.Free()
		up = conv
	}
	if up.W > textAtlasPageEdge || up.H > textAtlasPageEdge {
		return nil, sdl.Rect{}, false
	}
	for {
		// Newest page first; older ones are mostly full.
		if n := len(tx.atlas); n > 0 {
			page := tx.atlas[n-1]
			if slot, ok := page.take(up.W, up.H); ok {
				if err := page.tex.Update(&slot, unsafe.Pointer(&up.Pixels()[0]), int(up.Pitch)); err != nil {
					return nil, sdl.Rect{}, false
				}
				return page.tex, slot, true
			}
		}
		if len(tx.atlas) >= textAtlasMaxPages {
			return nil, sdl.Rect{}, false
		}
		tex, err := tx.ren.CreateTexture(uint32(sdl.PIXELFORMAT_ARGB8888),
			sdl.TEXTUREACCESS_STATIC, textAtlasPageEdge, textAtlasPageEdge)
		if err != nil {
			return nil, sdl.Rect{}, false
		}
		_ = tex.SetBlendMode(sdl.BLENDMODE_BLEND)
		tx.atlas = append(tx.atlas, &atlasPage{
			shelfPacker: shelfPacker{edge: textAtlasPageEdge},
			tex:         tex,
		})
	}
}

func (tx *Text) PurgeCache() {
	tx.rasterGeneration++
	clear(tx.pending)
	clear(tx.rasterStyles)
	if tx.hasDeferred {
		tx.deferred.Release()
		tx.deferred = TextResult{}
		tx.hasDeferred = false
	}
	tx.uploads = 0
	tx.uploadBytes = 0
	tx.requests = 0
	for k, v := range tx.textCache {
		if v.owned && v.tex != nil {
			_ = v.tex.Destroy()
		}
		delete(tx.textCache, k)
	}
	for _, page := range tx.atlas {
		if page.tex != nil {
			_ = page.tex.Destroy()
		}
	}
	tx.atlas = tx.atlas[:0]
	tx.purgeEmojiCache()    // emoji rasters carry the same now-dead primary-font pointers
	tx.purgeMarkdownCache() // and so do markdown blocks
	// Keyed by font pointer, so cleared here, where every face-invalidating path passes. Fonts.SetThemeFaces Closes
	// per-element faces but does not clear widthCache, so clearing elsewhere could leave dangling pointers.
	clear(tx.panelWidth)
	// Same lifecycle as panelWidth; a stale entry would serve the previous scale's metrics.
	clear(tx.logDevWidth)
}

// uiLogicalFromDevice must use the same round-half-up rule as render.logicalFromDevice, so a kit label and a message
// raster of one string agree to the pixel.
func uiLogicalFromDevice(device, devPct int32) int32 {
	if devPct <= 0 || devPct == DefaultScalePct {
		return device
	}
	return (device*DefaultScalePct + devPct/2) / devPct
}

// uiDeviceFromLogical is the exact inverse of uiLogicalFromDevice, used by the focused field to draw its moving parts
// under SetScale(1,1), so a fractional scale can't phase-shift or stretch them. The identity at 100%.
func uiDeviceFromLogical(logical, devPct int32) int32 {
	if devPct <= 0 || devPct == DefaultScalePct {
		return logical
	}
	return (logical*devPct + DefaultScalePct/2) / DefaultScalePct
}

// deviceExactText reports whether the focused field draws on the device-exact path: only at a fractional scale. The gif
// export moves textDevPct away from the UI scale, but it never draws a live textField, so they can't diverge here.
func deviceExactText(devPct int32) bool {
	return devPct != DefaultScalePct && devPct != 0
}

// uiDeviceExactAt mirrors render.deviceExactAt: it compares the renderer's current scale with the texture's own build
// scale, since a label blitted during another scale (export, pinned tab) must not take the 1:1 path, or its size is
// wrong.
func uiDeviceExactAt(renderPct, devPct int32) bool {
	return renderPct > 0 && renderPct != DefaultScalePct && renderPct == devPct
}

// blitLabel copies a cached label through the scratch rects; wLog is the logical destination width. On the scaled path,
// source and destination round independently and can differ, which bilinear filtering (HINT_RENDER_SCALE_QUALITY=1)
// turns into edge blur; when uiDeviceExactAt holds, blitLabelExact avoids any resample.
func (tx *Text) blitLabel(t cachedText, x, y, wLog int32) {
	if uiDeviceExactAt(tx.scale.RenderPct(), t.devPct) {
		tx.blitLabelExact(t, x, y, wLog)
		return
	}
	tx.blitLabelScaled(t, x, y, wLog)
}

// Text.LabelRotated draws text in bold, centred on (cx, cy) and turned clockwise by angle degrees.
func (tx *Text) LabelRotated(cx, cy int32, text string, col sdl.Color, angle float64) {
	t, ok := tx.textTextureBold(text, col, tx.fonts.ChromeFaceFor(text), true)
	if !ok {
		return
	}
	w, h := t.logicalW(), uiLogicalFromDevice(t.h, t.devPct)
	tx.drawSrc = sdl.Rect{X: t.src.X, Y: t.src.Y, W: t.w, H: t.h}
	tx.drawDst = sdl.Rect{X: cx - w/2, Y: cy - h/2, W: w, H: h}
	_ = tx.ren.CopyEx(t.tex, &tx.drawSrc, &tx.drawDst, angle, nil, sdl.FLIP_NONE)
}

// blitLabelScaled keeps src in device px and dst in logical px, for SetScale to map back; exact only when that
// round-trips. A separate function so a test can drive it for pixel comparison.
func (tx *Text) blitLabelScaled(t cachedText, x, y, wLog int32) {
	srcW := wLog
	if t.devPct > 0 && t.devPct != DefaultScalePct {
		srcW = wLog * t.devPct / DefaultScalePct // logical width → device sample width
	}
	if srcW > t.w {
		srcW = t.w
	}
	tx.drawSrc = sdl.Rect{X: t.src.X, Y: t.src.Y, W: srcW, H: t.h}
	tx.drawDst = sdl.Rect{X: x, Y: y, W: wLog, H: uiLogicalFromDevice(t.h, t.devPct)}
	tx.draw.copy(t.tex, &tx.drawSrc, &tx.drawDst)
}

// blitLabelExact draws at SetScale(1,1) with src.W == dst.W, so SDL never resamples. Only when uiDeviceExactAt holds.
// Metal evaluates a clip against the scale in force when used, not when set, so a logical clip would shrink to 1/scale;
// it is re-projected to device px and re-asserted inside the bracket, in the order text.go and badge.go use.
// The scale is restored by recomputing from c.Scale.RenderPct(), as Ren.GetScale() allocates per call through cgo.
func (tx *Text) blitLabelExact(t cachedText, x, y, wLog int32) {
	dev := t.devPct

	// One device width feeds src and dst, clamped to the texture's own.
	devW := uiDeviceFromLogical(wLog, dev)
	if devW > t.w {
		devW = t.w
	}

	hadClip, prevClip := tx.draw.clipOn, tx.draw.clipRect
	_ = tx.ren.SetScale(1, 1)
	if hadClip {
		*tx.draw.cgoScratch() = sdl.Rect{
			X: uiDeviceFromLogical(prevClip.X, dev), Y: uiDeviceFromLogical(prevClip.Y, dev),
			W: uiDeviceFromLogical(prevClip.W, dev), H: uiDeviceFromLogical(prevClip.H, dev),
		}
		_ = tx.ren.SetClipRect(tx.draw.cgoScratch())
	}

	tx.drawSrc = sdl.Rect{X: t.src.X, Y: t.src.Y, W: devW, H: t.h}
	tx.drawDst = sdl.Rect{X: uiDeviceFromLogical(x, dev), Y: uiDeviceFromLogical(y, dev), W: devW, H: t.h}
	_ = tx.ren.Copy(t.tex, &tx.drawSrc, &tx.drawDst)

	s := float32(tx.scale.RenderPct()) / float32(DefaultScalePct)
	_ = tx.ren.SetScale(s, s)
	if hadClip {
		*tx.draw.cgoScratch() = prevClip
		_ = tx.ren.SetClipRect(tx.draw.cgoScratch())
	} else {
		_ = tx.ren.SetClipRect(nil)
	}
}

// blitDevice copies a label at its raster size into a device-pixel paint pass.
func (tx *Text) blitDevice(t cachedText, x, y int32) {
	tx.drawSrc = sdl.Rect{X: t.src.X, Y: t.src.Y, W: t.w, H: t.h}
	tx.drawDst = sdl.Rect{X: x, Y: y, W: t.w, H: t.h}
	tx.draw.copyDevice(t.tex, &tx.drawSrc, &tx.drawDst, sdl.FLIP_NONE)
}

// Label draws text at (x, y) and returns its logical width. Under a row-label limit it ellipsises at the container's
// right edge instead of a hard cut at the clip; with none, fitRowLabel is the identity.
func (tx *Text) Label(x, y int32, text string, col sdl.Color) int32 {
	if shown, fit := tx.fitRowLabel(x, text); !fit {
		text = shown
	}
	t, ok := tx.textTexture(text, col, tx.fonts.ChromeFaceFor(text))
	if !ok {
		return 0
	}
	lw := t.logicalW()
	tx.blitLabel(t, x, y, lw)
	return lw
}

// Text.IconLabel centres a symbol in r by its visible ink rather than the line box: fonts place symbols variously against
// the baseline, and SDL_ttf places fallback glyphs by their own ascent, so a symbol drawn like text reads low.
func (tx *Text) IconLabel(r sdl.Rect, glyph string, col sdl.Color) {
	t, ok := tx.textTexture(glyph, col, tx.fonts.ChromeFaceFor(glyph))
	if !ok {
		return
	}
	w := t.logicalW()
	inkTop := uiLogicalFromDevice(t.inkTop, t.devPct)
	inkH := uiLogicalFromDevice(t.inkBottom+1, t.devPct) - inkTop
	tx.blitLabel(t, r.X+(r.W-w)/2, r.Y+(r.H-inkH)/2-inkTop, w)
}

// inkRows returns the first and last rows of surf with a visible pixel. Other formats than ARGB8888 report full height
// as inked; a surface with no visible pixel reports full height and inked false.
func inkRows(surf *sdl.Surface) (top, bottom int32, inked bool) {
	if surf.Format.Format != uint32(sdl.PIXELFORMAT_ARGB8888) {
		return 0, surf.H - 1, true
	}
	return inkRowsPixels(surf.Pixels(), surf.W, surf.H, surf.Pitch)
}

func inkRowsPixels(px []byte, w, h, pitch int32) (top, bottom int32, inked bool) {
	const (
		bytesPerPixel = 4
		alphaByte     = 3 // ARGB8888 is B, G, R, A in memory on little-endian hosts
	)
	top, bottom = 0, h-1
	rowInked := func(y int32) bool {
		row := px[int(y)*int(pitch):]
		for x := int32(0); x < w; x++ {
			if row[int(x)*bytesPerPixel+alphaByte] != 0 {
				return true
			}
		}
		return false
	}
	for top <= bottom && !rowInked(top) {
		top++
	}
	for bottom >= top && !rowInked(bottom) {
		bottom--
	}
	if top > bottom {
		return 0, h - 1, false
	}
	return top, bottom, true
}

// Text.Heading draws large text.
func (tx *Text) Heading(x, y int32, text string, col sdl.Color) {
	t, ok := tx.textTexture(text, col, tx.fonts.fontBig)
	if !ok {
		return
	}
	tx.blitLabel(t, x, y, t.logicalW())
}

// Text.LabelClipped draws text clipped to maxW; a row-label limit also narrows it to the container's edge and ellipsises.
func (tx *Text) LabelClipped(x, y, maxW int32, text string, col sdl.Color) {
	if shown, fit := tx.fitRowLabel(x, text); !fit {
		text = shown
		if avail := tx.rowLabelRight - x; avail > 0 && avail < maxW {
			maxW = avail
		}
	}
	tx.LabelClippedFont(tx.fonts.ChromeFaceFor(text), x, y, maxW, text, col, false)
}

// Text.LabelClippedFont is Text.LabelClipped with an explicit font and weight; maxW is logical px.
func (tx *Text) LabelClippedFont(font *ttf.Font, x, y, maxW int32, text string, col sdl.Color, bold bool) {
	t, ok := tx.textTextureBold(text, col, font, bold)
	if !ok {
		return
	}
	w := t.logicalW()
	if w > maxW {
		w = maxW
	}
	tx.blitLabel(t, x, y, w)
}
