package uikit

import (
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/text"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
)

// emojiFaceFor is the colour-emoji face at primary's own resolved scale: the emoji baseline must match the text face in
// the same row. Falls back to the chrome scale when primary belongs to no scaled set (chrome-only, headless).
func (fo *Fonts) emojiFaceFor(primary *ttf.Font) *ttf.Font {
	return fo.Emoji(fo.emojiPctFor(primary))
}

// emojiPctFor is emojiFaceFor's scale alone; the device-sibling resolution needs the percent, not the face.
func (fo *Fonts) emojiPctFor(primary *ttf.Font) int {
	if log, _, idx := fo.setIndexOf(primary); log != nil && idx >= 0 {
		return log.pct
	}
	return DefaultScalePct
}

// ICFields returns the fallback faces for an IC / OOC input box, or (nil, nil) for plain ASCII so a normal message
// keeps the field's single-font fast path. For non-ASCII it kicks the colour-emoji load and returns a log-set covering
// face (Fonts.LogFor also starts the broad / CJK load via Fonts.NoteScript) so typed emoji and non-Latin render real glyphs.
//
// Always the chrome size (DefaultScalePct), the size the field's single-font path draws, so typing one non-Latin rune
// doesn't resize the field.
func (fo *Fonts) ICFields(text string) (primary, emoji *ttf.Font) {
	if isASCII(text) {
		return nil, nil
	}
	if render.NeedsEmojiFallback(text) {
		fo.requestEmoji()
	}
	return fo.LogFor(DefaultScalePct, text), fo.Emoji(DefaultScalePct)
}

// Resolver builds one animated message's per-rune resolver: emoji face, then covering face, else base. It returns nil
// when base covers the text and there is no emoji. Call once per message, at layout; emoji kick the off-thread load.
func (fo *Fonts) Resolver(base *ttf.Font, pct int, str string) render.FontResolver {
	needEmoji := render.NeedsEmojiFallback(str)
	runes := []rune(str)
	// Plain single-script text: Fonts.CoverRunes would return base for every rune.
	if !needEmoji && fo.CoversFace(base, str) {
		return nil
	}
	if needEmoji {
		fo.requestEmoji()
	}
	// Logical faces: the animated path draws 1:1 and the renderer's SetScale scales it. SDL_ttf draws a missing rune as
	// tofu without an error, so every rune is resolved here.
	textFonts := fo.CoverRunes(base, runes)
	mask := render.AssignEmoji(runes)
	emojiFont := fo.Emoji(pct)
	return func(gi int, _ rune) (text.Style, bool) {
		if gi < 0 || gi >= len(runes) {
			return fo.StyleOf(base), false // out of range (shouldn't happen: gi indexes []rune(text)) — safe base
		}
		if mask[gi] && emojiFont != nil {
			return fo.StyleOf(emojiFont), true // colour emoji keep their own colours
		}
		return fo.StyleOf(textFonts[gi]), textFonts[gi] != base // covering text face (base when nothing else covers it)
	}
}
