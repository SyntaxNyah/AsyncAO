package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/platform"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

var windowsCJK = platform.FontsFor(platform.Windows, func(string) string { return "" }, "")

func availableFontFaces(families ...string) map[string]uikit.FontFace {
	out := make(map[string]uikit.FontFace, len(families))
	for _, family := range families {
		out[family] = uikit.FontFace{Family: family}
	}
	return out
}

func TestCJKHanCandidateOrder(t *testing.T) {
	const (
		yuGothM  = "Yu Gothic Medium"
		yuGothR  = "Yu Gothic"
		meiryo   = "Meiryo"
		yahei    = "Microsoft YaHei"
		msgothic = "MS Gothic"
		simsun   = "SimSun"
	)
	cases := []struct {
		name    string
		present []string
		want    string
	}{
		{"Japanese faces beat Chinese faces", []string{yahei, yuGothR, yuGothM, msgothic, simsun}, yuGothM},
		{"Regular Yu Gothic is next", []string{yahei, yuGothR, msgothic}, yuGothR},
		{"Meiryo beats Chinese and legacy faces", []string{yahei, meiryo, msgothic}, meiryo},
		{"Chinese is the fallback when Japanese is absent", []string{yahei, simsun, msgothic}, yahei},
		{"MS Gothic remains the last resort", []string{msgothic}, msgothic},
		{"no family is available", nil, ""},
	}
	for _, tc := range cases {
		got := firstResolvedFontFamily(windowsCJK.CJKHanFamilies, availableFontFaces(tc.present...))
		if got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestCJKFontFamiliesChineseBackstop(t *testing.T) {
	const (
		yuGothM = "Yu Gothic Medium"
		yahei   = "Microsoft YaHei"
		simsun  = "SimSun"
	)
	got := cjkFontFamiliesFromFaces(windowsCJK, availableFontFaces(yuGothM, yahei))
	if len(got) != 2 || got[0] != yuGothM || got[1] != yahei {
		t.Fatalf("Japanese plus Chinese backstop = %v, want [%s %s]", got, yuGothM, yahei)
	}
	got = cjkFontFamiliesFromFaces(windowsCJK, availableFontFaces(yahei, simsun))
	count := 0
	for _, family := range got {
		if family == yahei {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("a Chinese Han pick must not be loaded twice, got %v", got)
	}
}

func TestCJKHangulCandidateOrder(t *testing.T) {
	const (
		malgun = "Malgun Gothic"
		gulim  = "Gulim"
	)
	if got := firstResolvedFontFamily(windowsCJK.CJKHangulFamilies, availableFontFaces(malgun, gulim)); got != malgun {
		t.Errorf("Malgun Gothic must win for Hangul, got %q", got)
	}
	if got := firstResolvedFontFamily(windowsCJK.CJKHangulFamilies, availableFontFaces(gulim)); got != gulim {
		t.Errorf("Gulim should be picked when Malgun Gothic is absent, got %q", got)
	}
	if got := firstResolvedFontFamily(windowsCJK.CJKHangulFamilies, nil); got != "" {
		t.Errorf("no Korean face present -> %q, want empty", got)
	}
}
