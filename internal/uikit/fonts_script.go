package uikit

import (
	"golang.org/x/image/font/sfnt"
)

// cjkLeadByte is the UTF-8 lead byte of U+3000, where the CJK blocks begin.
const cjkLeadByte = 0xE3

// scanScriptBytes does one byte pass over s: nonASCII is set by any byte >= 0x80; cjkMaybe by any byte >= 0xE3 (the
// UTF-8 lead bytes of U+3000 and up, where CJK lives; Cyrillic, Greek, Arabic and Indic have lower leads). No rune
// decode and no allocation, so a pure-ASCII line returns both false. It is coarse on purpose: over-triggering only
// loads faces once off-thread, and the sfnt pick still chooses the right face.
func scanScriptBytes(s string) (nonASCII, cjkMaybe bool) {
	for i := 0; i < len(s); i++ {
		if b := s[i]; b >= asciiLimit {
			nonASCII = true
			if b >= cjkLeadByte {
				return true, true
			}
		}
	}
	return nonASCII, false
}

// isCJKRune reports a rune only the CJK faces draw: Han, Kana and Hangul, plus the CJK punctuation and full-width
// forms with them. 「」【】～・、。 and full-width Latin are in none of the broad fallback faces.
func isCJKRune(r rune) bool {
	switch {
	case r >= 0x3000 && r <= 0x303F: // CJK Symbols and Punctuation
		return true
	case r >= 0xFF00 && r <= 0xFFEF: // Halfwidth and Fullwidth Forms
		return true
	case r >= 0xFE30 && r <= 0xFE4F: // CJK Compatibility Forms
		return true
	case r >= 0x3040 && r <= 0x30FF: // Hiragana + Katakana
		return true
	case r >= 0x3400 && r <= 0x9FFF: // CJK Ext-A + Unified Ideographs (Han)
		return true
	case r >= 0xAC00 && r <= 0xD7A3: // Hangul syllables
		return true
	case r >= 0xF900 && r <= 0xFAFF: // CJK Compatibility Ideographs
		return true
	case r >= 0x20000 && r <= 0x2FA1F: // CJK Ext-B and beyond (supplementary plane)
		return true
	}
	return false
}

// hasCJKRune confirms a CJK-only rune after scanScriptBytes' byte check said "maybe", so the rune decode runs only
// on the rare >= 0xE3 line.
func hasCJKRune(s string) bool {
	for _, r := range s {
		if isCJKRune(r) {
			return true
		}
	}
	return false
}

// parseCover parses font bytes for the cmap-based coverage check used by the pick. SDL_ttf's GlyphMetrics returns
// .notdef metrics without error for missing glyphs in this build, so it can't tell coverage; sfnt's cmap lookup
// (GlyphIndex != 0) can. Handles single fonts (.ttf) and collections (.ttc, e.g. Nirmala) via the first face. nil
// on parse failure means that face is never chosen by coverage.
func parseCover(data []byte) *sfnt.Font {
	if f, err := sfnt.Parse(data); err == nil {
		return f
	}
	if c, err := sfnt.ParseCollection(data); err == nil && c.NumFonts() > 0 {
		if f, err := c.Font(0); err == nil {
			return f
		}
	}
	return nil
}

// Caps on the faces the kit holds (hard rule 4).
// DiscoveredFaceCap bounds faces added to the live chain per session; buildSet opens each in every per-size font set.
const DiscoveredFaceCap = 6

// DiscoveredQueueCap bounds runes awaiting an answer in a fixed array; past it recording stops until the queue drains.
const DiscoveredQueueCap = 32

// ThemeFaceCap bounds the distinct theme-declared face files held at once. Real themes reuse one or two families, so 4
// (matching FontChainCap) is enough; past it an element keeps the client font (hard rule 4).
const ThemeFaceCap = 4

// ThemeFontElem indexes the per-element font table. The order must match theme.FontElements: buildThemeFontTable fills
// slot i from FontElements[i].
type ThemeFontElem int

const (
	ElemShowname ThemeFontElem = iota
	ElemMessage
	ElemICChatlog
	ElemServerChatlog
	ElemMusicList
	ElemMusicName
	ElemAreaList
	// ElemDebugLog dresses the themed debug panel at the ms_chatlog rect; AO2 gives that widget its own identifier
	// (courtroom.cpp:1198). Appended, never inserted: the index is the position in theme.FontElements.
	ElemDebugLog
	// AsyncAO's own panels, which AO2 has no identifier for; appended for the same reason.
	ElemPlayerList
	ElemNotes
	ElemWardrobe
	ThemeFontElemCount // array size — keep last
)
