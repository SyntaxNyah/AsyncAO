package platform_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/platform"
)

const fakeHome = "/home/me"

func noEnv(string) string { return "" }

func TestFontsEveryDesktopHasFamiliesAndScanFolders(t *testing.T) {
	for _, osKind := range []platform.OS{platform.Windows, platform.MacOS, platform.Linux, platform.OtherOS} {
		fonts := platform.FontsFor(osKind, func(string) string { return "dir" }, fakeHome)
		if len(fonts.FallbackFamilies) == 0 || len(fonts.ScanDirs) == 0 {
			t.Errorf("%s: families %v, scan %v", osKind, fonts.FallbackFamilies, fonts.ScanDirs)
		}
	}
}

func TestFontsWindowsSuppliesCJKAndEmojiPreferences(t *testing.T) {
	windows := platform.FontsFor(platform.Windows, func(string) string { return "dir" }, "")
	if len(windows.CJKHanFamilies) == 0 || len(windows.CJKHangulFamilies) == 0 || len(windows.EmojiFamilies) == 0 || len(windows.ThemeDirs) == 0 {
		t.Errorf("windows lacks a preference: %+v", windows)
	}
	for _, osKind := range []platform.OS{platform.MacOS, platform.Linux} {
		fonts := platform.FontsFor(osKind, noEnv, fakeHome)
		if fonts.CJKHanFamilies != nil || len(fonts.EmojiFamilies) != 0 || fonts.ThemeDirs != nil {
			t.Errorf("%s lists Windows-only preferences: %+v", osKind, fonts)
		}
	}
}

func TestFontsIncludePerUserFolders(t *testing.T) {
	cases := []struct {
		name  string
		fonts platform.Fonts
		want  string
	}{
		{"windows", platform.FontsFor(platform.Windows, func(key string) string {
			if key == "LOCALAPPDATA" {
				return "local"
			}
			return ""
		}, ""), filepath.Join("local", "Microsoft", "Windows", "Fonts")},
		{"macos", platform.FontsFor(platform.MacOS, noEnv, fakeHome), filepath.Join(fakeHome, "Library", "Fonts")},
		{"linux", platform.FontsFor(platform.Linux, noEnv, fakeHome), filepath.Join(fakeHome, ".fonts")},
	}
	for _, tc := range cases {
		if !slices.Contains(tc.fonts.ScanDirs, tc.want) {
			t.Errorf("%s: %v lacks %s", tc.name, tc.fonts.ScanDirs, tc.want)
		}
	}
}

func TestFontsMobileHasNoneYet(t *testing.T) {
	fonts := platform.FontsFor(platform.Android, noEnv, fakeHome)
	if fonts.FallbackFamilies != nil || fonts.ScanDirs != nil {
		t.Errorf("android: %+v", fonts)
	}
}
