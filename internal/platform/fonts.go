package platform

import (
	"os"
	"path/filepath"
	"runtime"
)

// Fonts says where an OS keeps its fonts and which families it prefers. The font database resolves the family names;
// these are not file paths and are never opened directly.
type Fonts struct {
	// ScanDirs are walked for family, style and coverage. ThemeDirs are the folders a theme may use for its own faces.
	ScanDirs  []string
	ThemeDirs []string
	// FallbackFamilies is the broad-text preference order, broadest first.
	FallbackFamilies []string
	// EmojiFamilies is the OS colour-emoji preference order. Empty means the bundled emoji face is preferred.
	EmojiFamilies []string
	// CJKHanFamilies, CJKChineseBackstopFamilies and CJKHangulFamilies are preference orders, not file lists.
	CJKHanFamilies             []string
	CJKChineseBackstopFamilies []string
	CJKHangulFamilies          []string
}

// SystemFonts returns the fonts of the OS this process runs on.
func SystemFonts() Fonts {
	home, _ := os.UserHomeDir()
	return FontsFor(detectOS(runtime.GOOS), os.Getenv, home)
}

// FontsFor returns where osKind keeps fonts; home may be empty. Mobile has none listed until its milestone.
func FontsFor(osKind OS, getenv func(string) string, home string) Fonts {
	switch osKind {
	case Windows:
		return windowsFonts(getenv)
	case MacOS:
		return macFonts(home)
	case Linux, OtherOS:
		return unixFonts(home)
	}
	return Fonts{}
}

func windowsFonts(getenv func(string) string) Fonts {
	fonts := Fonts{
		FallbackFamilies: []string{"Segoe UI", "Segoe UI Symbol", "Ebrima", "Nirmala UI"},
		EmojiFamilies:    []string{"Segoe UI Emoji"},
		// Japanese first: AO2's fandom is Japanese-origin and the picker takes the first face covering a rune, so a
		// Chinese face first renders Japanese in heavier Simplified-shaped glyphs.
		CJKHanFamilies: []string{
			"Yu Gothic Medium", "Yu Gothic", "Meiryo", "Noto Sans JP", "Noto Sans CJK JP",
			"Microsoft YaHei", "Microsoft JhengHei", "SimSun", "PMingLiU", "MS Gothic",
		},
		// Loaded after the Japanese pick: Yu Gothic's cmap lacks Simplified-only Han such as 讲/说/边.
		CJKChineseBackstopFamilies: []string{"Microsoft YaHei", "Microsoft JhengHei", "SimSun", "PMingLiU"},
		CJKHangulFamilies:          []string{"Malgun Gothic", "Gulim", "Batang"},
	}
	if win := getenv("WINDIR"); win != "" {
		dir := filepath.Join(win, "Fonts")
		fonts.ScanDirs = append(fonts.ScanDirs, dir)
		fonts.ThemeDirs = append(fonts.ThemeDirs, dir)
	}
	// Per-user installs never appear in %WINDIR%\Fonts.
	if local := getenv("LOCALAPPDATA"); local != "" {
		fonts.ScanDirs = append(fonts.ScanDirs, filepath.Join(local, "Microsoft", "Windows", "Fonts"))
	}
	return fonts
}

func macFonts(home string) Fonts {
	fonts := Fonts{
		ScanDirs: []string{"/System/Library/Fonts", "/System/Library/Fonts/Supplemental", "/Library/Fonts"},
		FallbackFamilies: []string{
			"Arial Unicode", "SF NS", "Helvetica", "Apple Symbols",
		},
	}
	if home != "" {
		fonts.ScanDirs = append(fonts.ScanDirs, filepath.Join(home, "Library", "Fonts"))
	}
	return fonts
}

func unixFonts(home string) Fonts {
	fonts := Fonts{
		ScanDirs: []string{
			"/usr/share/fonts",
			"/usr/local/share/fonts",
			"/run/host/fonts", // flatpak's view of the host's fonts
		},
		FallbackFamilies: []string{"DejaVu Sans", "Noto Sans", "Liberation Sans"},
	}
	if home != "" {
		fonts.ScanDirs = append(fonts.ScanDirs, filepath.Join(home, ".local", "share", "fonts"), filepath.Join(home, ".fonts"))
	}
	return fonts
}
