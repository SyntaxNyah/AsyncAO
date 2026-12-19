package ui

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// TestFontCensusMemoizesBothWays pins that a repeated lookup — including one that
// found NOTHING — never re-walks the indexed faces. Without the negative memo, a
// line of unresolvable text would re-probe every installed font on every frame it
// was asked about.
func TestFontCensusMemoizesBothWays(t *testing.T) {
	fc := &fontCensus{}
	defer fc.close()
	fc.index()

	// U+0F0000 is in a private-use plane: no real font claims it, so this exercises
	// the negative path.
	const unassigned rune = 0xF0000
	first := fc.find(unassigned)
	if _, ok := fc.answered[unassigned]; !ok {
		t.Error("a miss must be memoized, or unresolvable text re-walks every font forever")
	}
	if got := fc.find(unassigned); got != first {
		t.Errorf("repeat lookup returned %q, want the memoized %q", got, first)
	}
}

// TestFontCensusPrefersRegularCuts pins the ranking. Bold and italic cuts are
// usually SMALLER files than their regular sibling, so ranking on size alone
// picked "Leelawadee UI Bold" for Thai — right glyphs, wrong weight, sitting next
// to text drawn in a regular face.
func TestFontCensusPrefersRegularCuts(t *testing.T) {
	styled := []string{
		`C:\Windows\Fonts\segoeuib.ttf`, `C:\Windows\Fonts\segoeuii.ttf`,
		`C:\Windows\Fonts\segoeuiz.ttf`, `C:\Windows\Fonts\LeelaUIb.ttf`,
		`C:\Windows\Fonts\LeelUIsl.ttf`, `C:\Windows\Fonts\mmrtextb.ttf`,
		`/usr/share/fonts/NotoSans-Bold.ttf`, `/usr/share/fonts/NotoSans-Italic.ttf`,
		`/usr/share/fonts/NotoSans-Light.ttf`,
	}
	for _, p := range styled {
		if !isStyledCut(p) {
			t.Errorf("isStyledCut(%q) = false, want true (a styled cut must not outrank its regular sibling)", p)
		}
	}
	regular := []string{
		`C:\Windows\Fonts\segoeui.ttf`, `C:\Windows\Fonts\LeelaUI.ttf`,
		`C:\Windows\Fonts\mmrtext.ttf`, `C:\Windows\Fonts\gadugi.ttf`,
		`C:\Windows\Fonts\seguihis.ttf`, `C:\Windows\Fonts\javatext.ttf`,
		`/usr/share/fonts/DejaVuSans.ttf`, `/usr/share/fonts/NotoSans-Regular.ttf`,
	}
	for _, p := range regular {
		if isStyledCut(p) {
			t.Errorf("isStyledCut(%q) = true, want false (a regular face was demoted below its bold cut)", p)
		}
	}
}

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
