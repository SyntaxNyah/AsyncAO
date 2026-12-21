package uikit

import (
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"unicode/utf8"
)

// emojiRasterMax bounds the emoji-label raster cache. Each entry owns its own SDL textures, so it is deliberately
// small; emoji labels are rare.
const emojiRasterMax = 256

// emojiNoWrap is the wrap width for a single-line label: a large sentinel so the content never wraps. The cache key
// carries no width, so a wrapped raster would desync from the column; the draw clips to maxW instead.
const emojiNoWrap = 1 << 20

// emojiCacheInit is the raster cache's first allocation.
const emojiCacheInit = 16

// emojiKey keys the raster cache like textKey: the same text, colour and font pointers always give the same raster. An
// emoji-font swap (Fonts.SetEmoji) or a primary-font rebuild (Text.PurgeCache) purges the whole cache.
type emojiKey struct {
	text  string
	color sdl.Color
	font  *ttf.Font // the primary (text) face
	emoji *ttf.Font // the colour-emoji face — DISTINCT per size, so the same emoji at two
	// sizes (picker, IC-bar button) can't share a raster and render at the wrong size.
	// bold is the raster's weight: bold and plain draws of one showname must not share a raster.
	bold bool
}

// labelCoveringCentered draws chrome text that may need a face the fixed chrome font lacks (another script, or colour
// emoji), vertically centred in a rowH-tall row and clipped to maxW. It is Text.LabelEmoji's logic for the widget kit, which
// has no App: widgets showing server-supplied text (showname picker rows, lobby server labels) draw through Ctx alone.
// Fonts.ChromeFaceFor fixes the script half; only a per-glyph raster fixes a string that needs the emoji face too.
//
// The plain-text branch is the textTexture/blitLabel path the widgets already used, behind the same cheap gate, so
// ASCII chrome keeps its speed.
func (tx *Text) labelCoveringCentered(x, rowY, rowH, maxW int32, text string, col sdl.Color) {
	face := tx.fonts.ChromeFaceFor(text)
	needEmoji := render.NeedsEmojiFallback(text)
	if face == nil || (!needEmoji && tx.fonts.CoversFace(face, text)) {
		tx.blitCenteredLabel(face, x, rowY, rowH, maxW, text, col)
		return
	}
	if needEmoji && tx.fonts.emojiLoad != nil {
		tx.fonts.emojiLoad() // first emoji on screen may well be a roster/dropdown row
	}
	m := tx.emojiRaster(text, col, face, tx.fonts.Emoji(DefaultScalePct), false)
	if m == nil { // build failed → the single-face (tofu) path, as before
		tx.blitCenteredLabel(face, x, rowY, rowH, maxW, text, col)
		return
	}
	h := m.Height()
	y := rowY + (rowH-h)/2
	cp := tx.draw.PushClip(sdl.Rect{X: x, Y: y, W: maxW, H: h})
	// DrawScaled, as in Text.LabelEmoji: this raster's spans are device-sibling faces too (emojiRaster shares
	// emojiRaster).
	m.DrawScaled(tx.ren, m.TotalRunes(), x, y, tx.scale.RenderPct(), &tx.draw.clipRect)
	tx.draw.PopClip(cp)
}

// blitCenteredLabel is the single-face row label: cached texture, clipped to maxW, centred on the row's logical height.
func (tx *Text) blitCenteredLabel(face *ttf.Font, x, rowY, rowH, maxW int32, text string, col sdl.Color) {
	t, ok := tx.textTexture(text, col, face)
	if !ok {
		return
	}
	w := t.logicalW() // #77-LOGICAL px
	if w > maxW && maxW > 0 {
		w = maxW
	}
	tx.blitLabel(t, x, rowY+(rowH-uiLogicalFromDevice(t.h, t.devPct))/2, w)
}

// labelWidthFont is the drawn width of a single-font label: the texture the next Text.LabelClippedFont blits, measured
// rather than re-rendered.
func (tx *Text) labelWidthFont(font *ttf.Font, text string, col sdl.Color) int32 {
	t, ok := tx.textTexture(text, col, font)
	if !ok {
		return 0
	}
	return t.logicalW()
}

// emojiRaster returns (and caches) the multi-font raster for one emoji label, or nil when there is no emoji face yet or
// the build failed (the caller then uses the single-font path). One ColorSpan covers the label; the build is paid once
// per (text, colour, font). bold draws the face's bold cut; pictographs are promoted.
func (tx *Text) emojiRaster(text string, col sdl.Color, primary, emoji *ttf.Font, bold bool) *render.MessageRaster {
	if primary == nil {
		return nil
	}
	key := emojiKey{text: text, color: col, font: primary, emoji: emoji, bold: bold}
	if m, ok := tx.emojiCache[key]; ok {
		return m
	}
	// A failed or empty build is cached as nil too: it fails the same way with these exact faces, and any face change
	// purges the entry.
	return tx.cacheEmojiRaster(key, tx.buildEmojiRaster(text, col, primary, emoji, bold))
}

// buildEmojiRaster rasterizes a label face by face, uncached; nil when no emoji face and one font covers every rune,
// or when the build fails.
func (tx *Text) buildEmojiRaster(text string, col sdl.Color, primary, emoji *ttf.Font, bold bool) *render.MessageRaster {
	runes := []rune(text)
	// Cache by the logical primary/emoji (what callers pass) but rasterize with the device siblings so the label is
	// crisp at UI scale. Draw divides the device dst back to logical via the raster's devScale, so Draw.PushClip (logical)
	// still blocks it. A textDevPct change purges this cache (Scale.SetTextDev).
	dev := tx.scale.textDevPct
	textFonts := tx.fonts.CoverRunes(primary, runes) // per-rune covering face (mixed-script) — logical set
	// The runes no text face covers that the colour face can draw (♥ ✨ ⭐): Fonts.CoverRunes left those on primary (a .notdef
	// box); the mask says which to hand the emoji face. nil on ordinary labels, so no allocation.
	picto := tx.fonts.uncoveredPictographMask(primary, runes)
	// No emoji face AND every rune covered by primary → nothing this raster can add;
	// No emoji face and every rune covered by primary: there is nothing to add, so degrade to the single-font path. A
	// mixed-script run still builds. The nil is cached: uncached, every visible emoji label re-ran []rune and
	// Fonts.CoverRunes per frame while the face was unloaded. Self-invalidating: the key embeds the emoji-face pointer, and
	// Fonts.SetEmoji/Fonts.SetFallbacks/Fonts.SetCJK/Text.PurgeCache purge the cache when faces change.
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
			devFonts[i] = tx.fonts.deviceFontForAnyPct(f)
		}
		if emoji != nil {
			devEmoji = tx.fonts.emojiDeviceFont(tx.fonts.emojiPctFor(primary))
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
	m, err := render.RasterizeFallback(tx.ren, devFonts, devEmoji, tx.fonts.LineSpacing, text, spans, emojiNoWrap, dev)
	if err != nil {
		return nil
	}
	return m
}

// cacheEmojiRaster records a build outcome for key, including nil (no emoji face yet or the build failed), so a
// degraded label costs a map hit per frame, not a rebuild. purgeEmojiCache nil-guards.
func (tx *Text) cacheEmojiRaster(key emojiKey, m *render.MessageRaster) *render.MessageRaster {
	if tx.emojiCache == nil {
		tx.emojiCache = make(map[emojiKey]*render.MessageRaster, emojiCacheInit)
	} else if len(tx.emojiCache) >= emojiRasterMax {
		tx.purgeEmojiCache() // wholesale reset (like Text.PurgeCache); hot labels repopulate
	}
	tx.emojiCache[key] = m
	return m
}

// purgeEmojiCache destroys every cached raster's textures and empties the cache. Render thread only. Called from
// Text.PurgeCache (a primary-font rebuild leaves the keys' pointers dead) and Fonts.SetEmoji (an emoji-face swap leaves
// the glyphs stale).
func (tx *Text) purgeEmojiCache() {
	for k, m := range tx.emojiCache {
		if m != nil {
			m.Destroy()
		}
		delete(tx.emojiCache, k)
	}
}

// Text.LabelEmoji draws text that may contain colour emoji, clipped to maxW. Plain text takes the Text.LabelClippedFont fast path
// after one scan; an emoji label blits a cached multi-font raster and kicks the one-shot emoji-face load (a showname or
// log emoji must trigger it too). While the face loads the label shows tofu, then repaints in colour. bold draws the
// face's real bold cut; a 1 px-offset second pass smeared into a double at a fractional UI scale.
func (tx *Text) LabelEmoji(primary, emoji *ttf.Font, x, y, maxW int32, text string, col sdl.Color, bold bool) {
	needEmoji := render.NeedsEmojiFallback(text)
	// Per-glyph raster only when the label has emoji or mixes scripts no single face covers (covers() reads the
	// caller's *FontFor pick); plain single-script text stays on the fast path.
	if primary == nil || (!needEmoji && tx.fonts.CoversFace(primary, text)) {
		tx.LabelClippedFont(primary, x, y, maxW, text, col, bold)
		return
	}
	// We are on the raster branch because the whole-line pick failed; for a bare BMP pictograph (♥ ✨ ⭐ ⌛) that means no
	// text face has the glyph. NeedsEmojiFallback only sees supplementary-plane runes and VS16, so the colour face was
	// never requested and the character drew as a box. Ask for the colour face now.
	if !needEmoji && tx.fonts.uncoveredPictograph(primary, text) {
		needEmoji = true
		if emoji == nil {
			// The caller gated its own emoji face on NeedsEmojiFallback too and handed us nil. Resolve one at the
			// primary's own scale so the emoji matches the row's text size.
			emoji = tx.fonts.emojiFaceFor(primary)
		}
	}
	if needEmoji {
		tx.fonts.requestEmoji() // colour-emoji face; a mixed-script label alone needs none
	}
	m := tx.emojiRaster(text, col, primary, emoji, bold)
	if m == nil { // build failed → single-font (tofu) path
		tx.LabelClippedFont(primary, x, y, maxW, text, col, bold)
		return
	}
	cp := tx.draw.PushClip(sdl.Rect{X: x, Y: y, W: maxW, H: m.Height()})
	// DrawScaled, not Draw: the spans are rasterized at the device sibling faces (emojiRaster folds
	// c.Scale.TextDevPct()), so the plain scaled path would divide that device-precise geometry back to logical and let
	// ren.SetScale multiply it up (the resample MessageRaster.deviceExact documents). c.Draw.clipRect is the rect Draw.PushClip
	// just asserted, in logical px; DrawScaled needs it to re-assert the clip in device pixels (see its doc).
	m.DrawScaled(tx.ren, m.TotalRunes(), x, y, tx.scale.RenderPct(), tx.draw.ClipRect())
	tx.draw.PopClip(cp)
}

// Text.LabelEmojiWidth is the logical width Text.LabelEmoji would draw text at, measured through the same two paths and caches as
// the draw, so a caller aligning a label in a box can't measure on one face and paint with another.
//
// Not c.Text.Width: that measures the fixed chrome face, while a showname draws in the theme's family and size.
// Allocation-free once warm: each branch probes the cache the draw will hit again (textCache on the plain path,
// emojiCache on the fallback, whose nil result is cached too).
func (tx *Text) LabelEmojiWidth(primary, emoji *ttf.Font, text string, col sdl.Color) int32 {
	if primary == nil || text == "" {
		return 0
	}
	// Same gate and order as Text.LabelEmoji.
	if !render.NeedsEmojiFallback(text) && tx.fonts.CoversFace(primary, text) {
		return tx.labelWidthFont(primary, text, col)
	}
	m := tx.emojiRaster(text, col, primary, emoji, false)
	if m == nil { // build failed / nothing to add → Text.LabelEmoji falls back too
		return tx.labelWidthFont(primary, text, col)
	}
	return m.PrefixWidth(m.TotalRunes())
}

// Text.LabelName draws a user-authored name (or short user text) at the chrome scale with full CJK / non-Latin / emoji
// fallback, clipped to maxW; it replaces c.Text.LabelClipped on name surfaces that would tofu Japanese. Plain ASCII stays on
// the exact Text.LabelClippedFont path (Fonts.LogFor returns the single-font set and Text.LabelEmoji's gate agrees). For non-ASCII,
// Fonts.LogFor starts the broad/CJK load via Fonts.NoteScript, so the name repaints with real glyphs once the face streams in.
func (tx *Text) LabelName(x, y, maxW int32, text string, col sdl.Color) {
	primary := tx.fonts.LogFor(DefaultScalePct, text) // covering face (+ starts the font load)
	var emoji *ttf.Font
	if render.NeedsEmojiFallback(text) {
		tx.fonts.requestEmoji()
		emoji = tx.fonts.Emoji(DefaultScalePct)
	}
	tx.LabelEmoji(primary, emoji, x, y, maxW, text, col, false)
}

// Text.LabelRaster is Text.LabelEmoji's text as a raster the caller owns, built by the same rules.
func (tx *Text) LabelRaster(primary, emoji *ttf.Font, text string, col sdl.Color, bold bool) *render.MessageRaster {
	needEmoji := render.NeedsEmojiFallback(text)
	if needEmoji || !tx.fonts.CoversFace(primary, text) {
		if !needEmoji && tx.fonts.uncoveredPictograph(primary, text) {
			needEmoji = true
			if emoji == nil {
				emoji = tx.fonts.emojiFaceFor(primary)
			}
		}
		if needEmoji {
			tx.fonts.requestEmoji()
		}
		if m := tx.buildEmojiRaster(text, col, primary, emoji, bold); m != nil {
			return m
		}
	}
	dev := tx.fonts.deviceTextFont(primary)
	surf, above, err := tx.renderLabelBox(primary, dev, text, col, bold)
	if err != nil {
		return nil
	}
	defer surf.Free()
	m, err := render.LabelRaster(tx.ren, surf, text, tx.scale.TextDevPct(), above, int32(dev.Height()))
	if err != nil {
		return nil
	}
	return m
}

// Rasterize rasterizes text at wrapW logical px on font's device face, picked at pct: spans colour it, or col when
// spans is nil. Text with emoji, or runes font cannot draw, is built glyph by glyph over the font chain.
func (tx *Text) Rasterize(font *ttf.Font, pct int, text string, spans []render.ColorSpan, col sdl.Color, wrapW int32) (*render.MessageRaster, error) {
	needEmoji := render.NeedsEmojiFallback(text)
	if needEmoji || !tx.fonts.CoversFace(font, text) {
		if needEmoji {
			tx.fonts.requestEmoji()
		}
		if spans == nil {
			spans = []render.ColorSpan{{Len: utf8.RuneCountInString(text), Color: col}}
		}
		return render.RasterizeFallback(tx.ren, tx.fonts.deviceCoverRunes(font, []rune(text)), tx.fonts.emojiDeviceFont(pct), tx.fonts.LineSpacing, text, spans, wrapW, tx.scale.textDevPct)
	}
	if spans != nil {
		return render.RasterizeStyled(tx.ren, tx.fonts.deviceTextFont(font), tx.fonts.LineSpacing, text, spans, wrapW, tx.scale.textDevPct)
	}
	return render.Rasterize(tx.ren, tx.fonts.deviceTextFont(font), tx.fonts.LineSpacing, text, wrapW, col, tx.scale.textDevPct)
}
