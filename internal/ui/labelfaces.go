package ui

import (
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
)

// labelEmoji draws text that may contain colour emoji, clipped to maxW. Plain text takes the LabelClippedFont fast path
// after one scan; an emoji label blits a cached multi-font raster and kicks the one-shot emoji-face load (a showname or
// log emoji must trigger it too). While the face loads the label shows tofu, then repaints in colour.
func (a *App) labelEmoji(primary, emoji *ttf.Font, x, y, maxW int32, text string, col sdl.Color) {
	a.labelEmojiWeight(primary, emoji, x, y, maxW, text, col, false)
}

// labelEmojiWeight is labelEmoji at a weight. bold draws the face's real bold cut (one texture on the plain path, a
// bold span on the raster path); a 1 px-offset second pass smeared into a double at a fractional UI scale (see
// Ctx.textTextureBold).
func (a *App) labelEmojiWeight(primary, emoji *ttf.Font, x, y, maxW int32, text string, col sdl.Color, bold bool) {
	c := a.ctx
	needEmoji := render.NeedsEmojiFallback(text)
	// Per-glyph raster only when the label has emoji or mixes scripts no single face covers (covers() reads the
	// caller's *FontFor pick); plain single-script text stays on the fast path.
	if primary == nil || (!needEmoji && c.coversFace(primary, text)) {
		c.LabelClippedFontWeight(primary, x, y, maxW, text, col, bold)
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
		a.ensureEmojiFontLoad() // colour-emoji face; a mixed-script label alone needs none
	}
	m := c.emojiRasterWeight(text, col, primary, emoji, bold)
	if m == nil { // build failed → single-font (tofu) path
		c.LabelClippedFontWeight(primary, x, y, maxW, text, col, bold)
		return
	}
	cp, ch := c.pushClip(sdl.Rect{X: x, Y: y, W: maxW, H: m.Height()})
	// DrawScaled, not Draw: the spans are rasterized at the device sibling faces (emojiRasterWeight folds
	// c.TextDevPct()), so the plain scaled path would divide that device-precise geometry back to logical and let
	// ren.SetScale multiply it up (the resample MessageRaster.deviceExact documents). c.clipRect is the rect pushClip
	// just asserted, in logical px; DrawScaled needs it to re-assert the clip in device pixels (see its doc).
	m.DrawScaled(c.Ren, m.TotalRunes(), x, y, c.RenderScalePct(), c.ClipRect())
	c.popClip(cp, ch)
}

// labelEmojiWidth is the logical width labelEmoji would draw text at, measured through the same two paths and caches as
// the draw, so a caller aligning a label in a box can't measure on one face and paint with another.
//
// Not c.TextWidth: that measures the fixed chrome face, while a showname draws in the theme's family and size.
// Allocation-free once warm: each branch probes the cache the draw will hit again (textCache on the plain path,
// emojiCache on the fallback, whose nil result is cached too).
func (a *App) labelEmojiWidth(primary, emoji *ttf.Font, text string, col sdl.Color) int32 {
	c := a.ctx
	if primary == nil || text == "" {
		return 0
	}
	// Same gate and order as labelEmoji.
	if !render.NeedsEmojiFallback(text) && c.coversFace(primary, text) {
		return c.labelWidthFont(primary, text, col)
	}
	m := c.emojiRaster(text, col, primary, emoji)
	if m == nil { // build failed / nothing to add → labelEmoji falls back too
		return c.labelWidthFont(primary, text, col)
	}
	return m.PrefixWidth(m.TotalRunes())
}

// labelName draws a user-authored name (or short user text) at the chrome scale with full CJK / non-Latin / emoji
// fallback, clipped to maxW; it replaces c.LabelClipped on name surfaces that would tofu Japanese. Plain ASCII stays on
// the exact LabelClippedFont path (LogFontFor returns the single-font set and labelEmoji's gate agrees). For non-ASCII,
// LogFontFor latches the broad/CJK load via noteScript, so the name repaints with real glyphs once the face streams in.
func (a *App) labelName(x, y, maxW int32, text string, col sdl.Color) {
	c := a.ctx
	primary := c.LogFontFor(DefaultScalePct, text) // covering face (+ latches the font load)
	var emoji *ttf.Font
	if render.NeedsEmojiFallback(text) {
		a.ensureEmojiFontLoad()
		emoji = c.EmojiFont(DefaultScalePct)
	}
	a.labelEmoji(primary, emoji, x, y, maxW, text, col)
}

// icFieldFonts returns the fallback faces for an IC / OOC input box, or (nil, nil) for plain ASCII so a normal message
// keeps the field's single-font fast path. For non-ASCII it kicks the colour-emoji load and returns a log-set covering
// face (LogFontFor also latches the broad / CJK load via noteScript) so typed emoji and non-Latin render real glyphs.
//
// Always the chrome size (DefaultScalePct), the size the field's single-font path draws, so typing one non-Latin rune
// doesn't resize the field.
func (a *App) icFieldFonts(text string) (primary, emoji *ttf.Font) {
	if isASCII(text) {
		return nil, nil
	}
	if render.NeedsEmojiFallback(text) {
		a.ensureEmojiFontLoad()
	}
	return a.ctx.LogFontFor(DefaultScalePct, text), a.ctx.EmojiFont(DefaultScalePct)
}

// labelRaster is labelEmojiWeight's text as a raster the caller owns, built by the same rules.
func (a *App) labelRaster(primary, emoji *ttf.Font, text string, col sdl.Color, bold bool) *render.MessageRaster {
	c := a.ctx
	needEmoji := render.NeedsEmojiFallback(text)
	if needEmoji || !c.coversFace(primary, text) {
		if !needEmoji && c.uncoveredPictograph(primary, text) {
			needEmoji = true
			if emoji == nil {
				emoji = c.emojiFaceFor(primary)
			}
		}
		if needEmoji {
			a.ensureEmojiFontLoad()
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
