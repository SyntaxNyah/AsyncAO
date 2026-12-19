package ui

// Emoji-aware labels for the IC/OOC log lines and shownames. Those draw through the single-font label path, which
// renders colour emoji as the chat font's tofu. LabelEmoji keeps that exact fast path for plain text behind one byte
// scan (no font work, no allocation), and only a label with emoji the chat font can't draw builds a multi-font
// render.MessageRaster (RasterizeFallback routes each emoji rune to the colour-emoji face). Rasters are cached, so a
// steady-state frame just blits.

import (
	"unicode/utf8"

	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
)

const (
	// emojiRasterMax bounds the emoji-label raster cache. Each entry owns its own SDL textures, so it is deliberately
	// small; emoji labels are rare.
	emojiRasterMax = 256
	// emojiNoWrap is the wrap width for a single-line label: a large sentinel so the content never wraps. The cache key
	// carries no width, so a wrapped raster would desync from the column; the draw clips to maxW instead.
	emojiNoWrap = 1 << 20
	// emojiCacheInit is the raster cache's first allocation.
	emojiCacheInit = 16
)

// emojiKey keys the raster cache like textKey: the same text, colour and font pointers always give the same raster. An
// emoji-font swap (SetEmojiFont) or a primary-font rebuild (PurgeTextCache) purges the whole cache.
type emojiKey struct {
	text  string
	color sdl.Color
	font  *ttf.Font // the primary (text) face
	emoji *ttf.Font // the colour-emoji face — DISTINCT per size, so the same emoji at two
	// sizes (picker, IC-bar button) can't share a raster and render at the wrong size.
	// bold is the raster's weight: bold and plain draws of one showname must not share a raster.
	bold bool
}

// emojiFaceFor is the colour-emoji face at primary's own resolved scale: the emoji baseline must match the text face in
// the same row. Falls back to the chrome scale when primary belongs to no scaled set (chrome-only, headless).
func (c *Ctx) emojiFaceFor(primary *ttf.Font) *ttf.Font {
	return c.EmojiFont(c.emojiPctFor(primary))
}

// emojiPctFor is emojiFaceFor's scale alone; the device-sibling resolution needs the percent, not the face.
func (c *Ctx) emojiPctFor(primary *ttf.Font) int {
	if log, _, idx := c.setIndexOf(primary); log != nil && idx >= 0 {
		return log.pct
	}
	return DefaultScalePct
}

// labelCoveringCentered draws chrome text that may need a face the fixed chrome font lacks (another script, or colour
// emoji), vertically centred in a rowH-tall row and clipped to maxW. It is LabelEmoji's logic for the widget kit, which
// has no App: widgets showing server-supplied text (showname picker rows, lobby server labels) draw through Ctx alone.
// ChromeFaceFor fixes the script half; only a per-glyph raster fixes a string that needs the emoji face too.
//
// The plain-text branch is the textTexture/blitLabel path the widgets already used, behind the same cheap gate, so
// ASCII chrome keeps its speed.
func (c *Ctx) labelCoveringCentered(x, rowY, rowH, maxW int32, text string, col sdl.Color) {
	face := c.ChromeFaceFor(text)
	needEmoji := render.NeedsEmojiFallback(text)
	if face == nil || (!needEmoji && c.CoversFace(face, text)) {
		c.blitCenteredLabel(face, x, rowY, rowH, maxW, text, col)
		return
	}
	if needEmoji && c.emojiLoad != nil {
		c.emojiLoad() // first emoji on screen may well be a roster/dropdown row
	}
	m := c.emojiRaster(text, col, face, c.EmojiFont(DefaultScalePct), false)
	if m == nil { // build failed → the single-face (tofu) path, as before
		c.blitCenteredLabel(face, x, rowY, rowH, maxW, text, col)
		return
	}
	h := m.Height()
	y := rowY + (rowH-h)/2
	cp := c.PushClip(sdl.Rect{X: x, Y: y, W: maxW, H: h})
	// DrawScaled, as in LabelEmoji: this raster's spans are device-sibling faces too (emojiRaster shares
	// emojiRaster).
	m.DrawScaled(c.Ren, m.TotalRunes(), x, y, c.RenderScalePct(), &c.clipRect)
	c.PopClip(cp)
}

// blitCenteredLabel is the single-face row label: cached texture, clipped to maxW, centred on the row's logical height.
func (c *Ctx) blitCenteredLabel(face *ttf.Font, x, rowY, rowH, maxW int32, text string, col sdl.Color) {
	t, ok := c.textTexture(text, col, face)
	if !ok {
		return
	}
	w := t.logicalW() // #77-LOGICAL px
	if w > maxW && maxW > 0 {
		w = maxW
	}
	c.blitLabel(t, x, rowY+(rowH-uiLogicalFromDevice(t.h, t.devPct))/2, w)
}

// labelWidthFont is the drawn width of a single-font label: the texture the next LabelClippedFont blits, measured
// rather than re-rendered.
func (c *Ctx) labelWidthFont(font *ttf.Font, text string, col sdl.Color) int32 {
	t, ok := c.textTexture(text, col, font)
	if !ok {
		return 0
	}
	return t.logicalW()
}

// emojiRaster returns (and caches) the multi-font raster for one emoji label, or nil when there is no emoji face yet or
// the build failed (the caller then uses the single-font path). One ColorSpan covers the label; the build is paid once
// per (text, colour, font). bold draws the face's bold cut; pictographs are promoted.
func (c *Ctx) emojiRaster(text string, col sdl.Color, primary, emoji *ttf.Font, bold bool) *render.MessageRaster {
	if primary == nil {
		return nil
	}
	key := emojiKey{text: text, color: col, font: primary, emoji: emoji, bold: bold}
	if m, ok := c.emojiCache[key]; ok {
		return m
	}
	// A failed or empty build is cached as nil too: it fails the same way with these exact faces, and any face change
	// purges the entry.
	return c.cacheEmojiRaster(key, c.buildEmojiRaster(text, col, primary, emoji, bold))
}

// buildEmojiRaster rasterizes a label face by face, uncached; nil when no emoji face and one font covers every rune,
// or when the build fails.
func (c *Ctx) buildEmojiRaster(text string, col sdl.Color, primary, emoji *ttf.Font, bold bool) *render.MessageRaster {
	runes := []rune(text)
	// Cache by the logical primary/emoji (what callers pass) but rasterize with the device siblings so the label is
	// crisp at UI scale. Draw divides the device dst back to logical via the raster's devScale, so PushClip (logical)
	// still fences it. A textDevPct change purges this cache (SetTextDevScale).
	dev := c.textDevPct
	textFonts := c.CoverRunes(primary, runes) // per-rune covering face (mixed-script) — logical set
	// The runes no text face covers that the colour face can draw (♥ ✨ ⭐): CoverRunes left those on primary (a .notdef
	// box); the mask says which to hand the emoji face. nil on ordinary labels, so no allocation.
	picto := c.uncoveredPictographMask(primary, runes)
	// No emoji face AND every rune covered by primary → nothing this raster can add;
	// No emoji face and every rune covered by primary: there is nothing to add, so degrade to the single-font path. A
	// mixed-script run still builds. The nil is cached: uncached, every visible emoji label re-ran []rune and
	// CoverRunes per frame while the face was unloaded. Self-invalidating: the key embeds the emoji-face pointer, and
	// SetEmojiFont/SetFallbackFonts/SetCJKFonts/PurgeTextCache purge the cache when faces change.
	// The pictograph mask is not an escape from this bail: with no colour face there is nothing to promote to, so the
	// label keeps its box and rebuilds when pollEmojiFont lands one (the key carries the face pointer).
	if emoji == nil && allSameFont(textFonts, primary) {
		return nil
	}
	// Swap the per-rune faces and the emoji face to their device siblings; the emoji size follows the primary's
	// per-element pct.
	devFonts := textFonts
	devEmoji := emoji
	if dev != DefaultScalePct && dev != 0 {
		devFonts = make([]*ttf.Font, len(textFonts))
		for i, f := range textFonts {
			devFonts[i] = c.deviceFontForAnyPct(f)
		}
		if emoji != nil {
			devEmoji = c.emojiDeviceFont(c.emojiPctFor(primary))
		}
	}
	// Hand the uncovered pictographs to the colour face, on the face slice RasterizeFallback rasterizes from so the
	// promotion picks up the device sibling at a fractional UI scale. Skipped while the colour face isn't loaded (the
	// label keeps its box and repaints when pollEmojiFont lands it).
	if picto != nil && devEmoji != nil {
		for i, p := range picto {
			if p {
				devFonts[i] = devEmoji
			}
		}
	}
	spans := []render.ColorSpan{{Len: len(runes), Color: col, Bold: bold}}
	m, err := render.RasterizeFallback(c.Ren, devFonts, devEmoji, text, spans, emojiNoWrap, dev)
	if err != nil {
		return nil
	}
	return m
}

// cacheEmojiRaster records a build outcome for key, including nil (no emoji face yet or the build failed), so a
// degraded label costs a map hit per frame, not a rebuild. purgeEmojiCache nil-guards.
func (c *Ctx) cacheEmojiRaster(key emojiKey, m *render.MessageRaster) *render.MessageRaster {
	if c.emojiCache == nil {
		c.emojiCache = make(map[emojiKey]*render.MessageRaster, emojiCacheInit)
	} else if len(c.emojiCache) >= emojiRasterMax {
		c.purgeEmojiCache() // wholesale reset (like PurgeTextCache); hot labels repopulate
	}
	c.emojiCache[key] = m
	return m
}

// purgeEmojiCache destroys every cached raster's textures and empties the cache. Render thread only. Called from
// PurgeTextCache (a primary-font rebuild leaves the keys' pointers dead) and SetEmojiFont (an emoji-face swap leaves
// the glyphs stale).
func (c *Ctx) purgeEmojiCache() {
	for k, m := range c.emojiCache {
		if m != nil {
			m.Destroy()
		}
		delete(c.emojiCache, k)
	}
}

// LabelEmoji draws text that may contain colour emoji, clipped to maxW. Plain text takes the LabelClippedFont fast path
// after one scan; an emoji label blits a cached multi-font raster and kicks the one-shot emoji-face load (a showname or
// log emoji must trigger it too). While the face loads the label shows tofu, then repaints in colour. bold draws the
// face's real bold cut; a 1 px-offset second pass smeared into a double at a fractional UI scale.
func (c *Ctx) LabelEmoji(primary, emoji *ttf.Font, x, y, maxW int32, text string, col sdl.Color, bold bool) {
	needEmoji := render.NeedsEmojiFallback(text)
	// Per-glyph raster only when the label has emoji or mixes scripts no single face covers (covers() reads the
	// caller's *FontFor pick); plain single-script text stays on the fast path.
	if primary == nil || (!needEmoji && c.CoversFace(primary, text)) {
		c.LabelClippedFont(primary, x, y, maxW, text, col, bold)
		return
	}
	// We are on the raster branch because the whole-line pick failed; for a bare BMP pictograph (♥ ✨ ⭐ ⌛) that means no
	// text face has the glyph. NeedsEmojiFallback only sees supplementary-plane runes and VS16, so the colour face was
	// never requested and the character drew as a box. Ask for the colour face now.
	if !needEmoji && c.uncoveredPictograph(primary, text) {
		needEmoji = true
		if emoji == nil {
			// The caller gated its own emoji face on NeedsEmojiFallback too and handed us nil. Resolve one at the
			// primary's own scale so the emoji matches the row's text size.
			emoji = c.emojiFaceFor(primary)
		}
	}
	if needEmoji {
		c.requestEmoji() // colour-emoji face; a mixed-script label alone needs none
	}
	m := c.emojiRaster(text, col, primary, emoji, bold)
	if m == nil { // build failed → single-font (tofu) path
		c.LabelClippedFont(primary, x, y, maxW, text, col, bold)
		return
	}
	cp := c.PushClip(sdl.Rect{X: x, Y: y, W: maxW, H: m.Height()})
	// DrawScaled, not Draw: the spans are rasterized at the device sibling faces (emojiRaster folds
	// c.TextDevPct()), so the plain scaled path would divide that device-precise geometry back to logical and let
	// ren.SetScale multiply it up (the resample MessageRaster.deviceExact documents). c.clipRect is the rect PushClip
	// just asserted, in logical px; DrawScaled needs it to re-assert the clip in device pixels (see its doc).
	m.DrawScaled(c.Ren, m.TotalRunes(), x, y, c.RenderScalePct(), c.ClipRect())
	c.PopClip(cp)
}

// LabelEmojiWidth is the logical width LabelEmoji would draw text at, measured through the same two paths and caches as
// the draw, so a caller aligning a label in a box can't measure on one face and paint with another.
//
// Not c.TextWidth: that measures the fixed chrome face, while a showname draws in the theme's family and size.
// Allocation-free once warm: each branch probes the cache the draw will hit again (textCache on the plain path,
// emojiCache on the fallback, whose nil result is cached too).
func (c *Ctx) LabelEmojiWidth(primary, emoji *ttf.Font, text string, col sdl.Color) int32 {
	if primary == nil || text == "" {
		return 0
	}
	// Same gate and order as LabelEmoji.
	if !render.NeedsEmojiFallback(text) && c.CoversFace(primary, text) {
		return c.labelWidthFont(primary, text, col)
	}
	m := c.emojiRaster(text, col, primary, emoji, false)
	if m == nil { // build failed / nothing to add → LabelEmoji falls back too
		return c.labelWidthFont(primary, text, col)
	}
	return m.PrefixWidth(m.TotalRunes())
}

// LabelName draws a user-authored name (or short user text) at the chrome scale with full CJK / non-Latin / emoji
// fallback, clipped to maxW; it replaces c.LabelClipped on name surfaces that would tofu Japanese. Plain ASCII stays on
// the exact LabelClippedFont path (LogFontFor returns the single-font set and LabelEmoji's gate agrees). For non-ASCII,
// LogFontFor latches the broad/CJK load via NoteScript, so the name repaints with real glyphs once the face streams in.
func (c *Ctx) LabelName(x, y, maxW int32, text string, col sdl.Color) {
	primary := c.LogFontFor(DefaultScalePct, text) // covering face (+ latches the font load)
	var emoji *ttf.Font
	if render.NeedsEmojiFallback(text) {
		c.requestEmoji()
		emoji = c.EmojiFont(DefaultScalePct)
	}
	c.LabelEmoji(primary, emoji, x, y, maxW, text, col, false)
}

// ICFieldFonts returns the fallback faces for an IC / OOC input box, or (nil, nil) for plain ASCII so a normal message
// keeps the field's single-font fast path. For non-ASCII it kicks the colour-emoji load and returns a log-set covering
// face (LogFontFor also latches the broad / CJK load via NoteScript) so typed emoji and non-Latin render real glyphs.
//
// Always the chrome size (DefaultScalePct), the size the field's single-font path draws, so typing one non-Latin rune
// doesn't resize the field.
func (c *Ctx) ICFieldFonts(text string) (primary, emoji *ttf.Font) {
	if isASCII(text) {
		return nil, nil
	}
	if render.NeedsEmojiFallback(text) {
		c.requestEmoji()
	}
	return c.LogFontFor(DefaultScalePct, text), c.EmojiFont(DefaultScalePct)
}

// LabelRaster is LabelEmoji's text as a raster the caller owns, built by the same rules.
func (c *Ctx) LabelRaster(primary, emoji *ttf.Font, text string, col sdl.Color, bold bool) *render.MessageRaster {
	needEmoji := render.NeedsEmojiFallback(text)
	if needEmoji || !c.CoversFace(primary, text) {
		if !needEmoji && c.uncoveredPictograph(primary, text) {
			needEmoji = true
			if emoji == nil {
				emoji = c.emojiFaceFor(primary)
			}
		}
		if needEmoji {
			c.requestEmoji()
		}
		if m := c.buildEmojiRaster(text, col, primary, emoji, bold); m != nil {
			return m
		}
	}
	dev := c.deviceTextFont(primary)
	surf, above, err := c.renderLabelBox(primary, dev, text, col, bold)
	if err != nil {
		return nil
	}
	defer surf.Free()
	m, err := render.LabelRaster(c.Ren, surf, text, c.TextDevPct(), above, int32(dev.Height()))
	if err != nil {
		return nil
	}
	return m
}

// RasterizeText rasterizes text at wrapW logical px on font's device face, picked at pct: spans colour it, or col when
// spans is nil. Text with emoji, or runes font cannot draw, is built glyph by glyph over the font chain.
func (c *Ctx) RasterizeText(font *ttf.Font, pct int, text string, spans []render.ColorSpan, col sdl.Color, wrapW int32) (*render.MessageRaster, error) {
	needEmoji := render.NeedsEmojiFallback(text)
	if needEmoji || !c.CoversFace(font, text) {
		if needEmoji {
			c.requestEmoji()
		}
		if spans == nil {
			spans = []render.ColorSpan{{Len: utf8.RuneCountInString(text), Color: col}}
		}
		return render.RasterizeFallback(c.Ren, c.deviceCoverRunes(font, []rune(text)), c.emojiDeviceFont(pct), text, spans, wrapW, c.textDevPct)
	}
	if spans != nil {
		return render.RasterizeStyled(c.Ren, c.deviceTextFont(font), text, spans, wrapW, c.textDevPct)
	}
	return render.Rasterize(c.Ren, c.deviceTextFont(font), text, wrapW, col, c.textDevPct)
}

// FontResolver builds one animated message's per-rune resolver: emoji face, then covering face, else base. It returns nil
// when base covers the text and there is no emoji. Call once per message, at layout; emoji kick the off-thread load.
func (c *Ctx) FontResolver(base *ttf.Font, pct int, text string) render.FontResolver {
	needEmoji := render.NeedsEmojiFallback(text)
	runes := []rune(text)
	// Plain single-script text: CoverRunes would return base for every rune.
	if !needEmoji && c.CoversFace(base, text) {
		return nil
	}
	if needEmoji {
		c.requestEmoji()
	}
	// Logical faces: the animated path draws 1:1 and the renderer's SetScale scales it. SDL_ttf draws a missing rune as
	// tofu without an error, so every rune is resolved here.
	textFonts := c.CoverRunes(base, runes)
	mask := render.AssignEmoji(runes)
	emojiFont := c.EmojiFont(pct)
	return func(gi int, _ rune) (*ttf.Font, bool) {
		if gi < 0 || gi >= len(runes) {
			return base, false // out of range (shouldn't happen: gi indexes []rune(text)) — safe base
		}
		if mask[gi] && emojiFont != nil {
			return emojiFont, true // colour-emoji glyph: drawn tint-free (render.Draw skips the recolour)
		}
		return textFonts[gi], false // covering text face (base when nothing else covers it)
	}
}
