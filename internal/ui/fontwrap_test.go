package ui

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// TestWrapSplitsOnRuneBoundaries is the mojibake regression. Japanese, Chinese and
// Thai put no spaces between words, so strings.Fields hands a whole sentence over
// as ONE word and the hard-split path always runs on them. Splitting on byte
// indices landed off a rune boundary most of the time, and the invalid UTF-8 that
// produced was then measured and drawn.
func TestWrapSplitsOnRuneBoundaries(t *testing.T) {
	// A width function with no SDL behind it: every rune is 10 units wide.
	measure := func(s string) int32 { return int32(utf8.RuneCountInString(s)) * 10 }
	for _, text := range []string{
		"これは日本語のとてもながいぶんしょうです",                         // Japanese, no spaces
		"这是一个很长的中文句子没有空格分隔",                            // Chinese, no spaces
		"นี่คือประโยคภาษาไทยที่ยาวมากและไม่มีช่องว่าง", // Thai, no spaces
		"АаБбВвГгДдЕеЁёЖжЗзИиЙйКкЛлМмНнОоПпРр",         // Cyrillic
		"🙂🙂🙂🙂🙂🙂🙂🙂🙂🙂🙂🙂",                                 // astral runes
	} {
		lines := wrapToWidthMeasured(measure, text, 45, 40)
		if len(lines) == 0 {
			t.Errorf("%q wrapped to nothing", text)
			continue
		}
		var joined strings.Builder
		for i, l := range lines {
			if !utf8.ValidString(l) {
				t.Errorf("wrap produced INVALID UTF-8 on line %d of %q: %q", i, text, l)
			}
			if strings.ContainsRune(l, utf8.RuneError) {
				t.Errorf("wrap produced a replacement char on line %d of %q: %q", i, text, l)
			}
			joined.WriteString(l)
		}
		// Nothing may be lost or duplicated by the split.
		if got := joined.String(); got != text {
			t.Errorf("wrap of %q rejoined to %q — the split lost or duplicated text", text, got)
		}
	}
}
