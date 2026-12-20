package theme

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
)

const (
	testThemeDirMode  = 0o755
	testThemeFileMode = 0o644
)

func TestLoadPackageRefusesEscapingPaths(t *testing.T) {
	for _, ref := range []string{"../outside.png", "/absolute.png", `..\outside.png`, "C:/outside.png"} {
		t.Run(ref, func(t *testing.T) {
			dir := t.TempDir()
			writeThemeFile(t, dir, LayoutFileName, []byte(packageLayout("", `<img src="`+ref+`">`)))
			pkg, err := LoadPackage(dir)
			if err == nil {
				t.Fatal("escaping path loaded without an error")
			}
			if pkg == nil || !hasProblemContaining(pkg.Problems, "URL") {
				t.Fatalf("escaping path problem = %+v, err = %v", pkg, err)
			}
		})
	}
}

func TestLoadPackageCaps(t *testing.T) {
	t.Run("files", func(t *testing.T) {
		dir := t.TempDir()
		writeThemeFile(t, dir, LayoutFileName, []byte(packageLayout("", "")))
		for i := 0; i < maxThemeFiles; i++ {
			writeThemeFile(t, dir, "images/"+strconv.Itoa(i)+".png", []byte("x"))
		}
		requirePackageProblem(t, dir, "maxThemeFiles")
	})
	t.Run("one markup or CSS file", func(t *testing.T) {
		dir := t.TempDir()
		head := `<link rel="stylesheet" href="base.css">`
		writeThemeFile(t, dir, LayoutFileName, []byte(packageLayout(head, "")))
		writeThemeFile(t, dir, "base.css", bytes.Repeat([]byte(" "), maxThemeFileBytes+1))
		requirePackageProblem(t, dir, "maxThemeFileBytes")
	})
	t.Run("all images and fonts", func(t *testing.T) {
		dir := t.TempDir()
		writeThemeFile(t, dir, LayoutFileName, []byte(packageLayout("", "")))
		file := "images/huge.png"
		writeThemeFile(t, dir, file, nil)
		if err := os.Truncate(filepath.Join(dir, filepath.FromSlash(file)), int64(maxThemeBytes)+1); err != nil {
			t.Fatal(err)
		}
		requirePackageProblem(t, dir, "maxThemeBytes")
	})
}

func TestEmbeddedDefaultLoadsClean(t *testing.T) {
	pkg, err := LoadDefaultPackage()
	if err != nil {
		t.Fatalf("embedded default: %v (%+v)", err, pkg)
	}
	if len(pkg.Problems) != 0 {
		t.Fatalf("embedded default problems: %+v", pkg.Problems)
	}
	if pkg.Name != DefaultThemeName || pkg.Info.Format != themeFormatMajor || pkg.Layout == nil {
		t.Fatalf("embedded default identity = %+v", pkg)
	}
	const defaultSheetCount = 3
	if len(pkg.Sheets) != defaultSheetCount {
		t.Fatalf("embedded default has %d sheets, want %d", len(pkg.Sheets), defaultSheetCount)
	}
	gotOrder := make([]string, len(pkg.Sheets))
	for i, sheet := range pkg.Sheets {
		if len(sheet.Rules) > 0 {
			gotOrder[i] = sheet.Rules[0].Pos.File
		}
	}
	wantOrder := []string{"tokens.css", "base.css", "style.css"}
	if !slices.Equal(gotOrder, wantOrder) {
		t.Errorf("sheet order = %v, want %v", gotOrder, wantOrder)
	}
	if pkg.Modules["modules/about.html"] == nil {
		t.Error("embedded default has no parsed About module")
	}
	if len(pkg.Files["images/mayo.png"]) == 0 {
		t.Error("embedded default has no Mayo image bytes")
	}
}

func TestLoadPackageRefusesOldThemes(t *testing.T) {
	t.Run("old AsyncAO", func(t *testing.T) {
		dir := t.TempDir()
		writeThemeFile(t, dir, SidecarFileName, []byte("[theme]\n"))
		if _, err := LoadPackage(dir); !errors.Is(err, ErrNotV2Theme) {
			t.Fatalf("old AsyncAO error = %v", err)
		}
	})
	t.Run("AO2", func(t *testing.T) {
		dir := t.TempDir()
		writeThemeFile(t, dir, DesignFileName, []byte("[design]\n"))
		if _, err := LoadPackage(dir); !errors.Is(err, ErrNotAsyncAOTheme) {
			t.Fatalf("AO2 error = %v", err)
		}
	})
}

func requirePackageProblem(t *testing.T, dir, text string) {
	t.Helper()
	pkg, err := LoadPackage(dir)
	if err == nil {
		t.Fatalf("LoadPackage succeeded, want problem containing %q", text)
	}
	if pkg == nil || !hasProblemContaining(pkg.Problems, text) {
		t.Fatalf("LoadPackage problems = %+v, err = %v; want %q", pkg, err, text)
	}
}

func packageLayout(head, body string) string {
	return `<!doctype html>
<html>
<head>
<title>Case</title>
<meta name="format" content="2">` + head + `
</head>
<body><screen name="about">` + body + `</screen></body>
</html>`
}

func writeThemeFile(t *testing.T, dir, file string, data []byte) {
	t.Helper()
	full := filepath.Join(dir, filepath.FromSlash(file))
	if err := os.MkdirAll(filepath.Dir(full), testThemeDirMode); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, data, testThemeFileMode); err != nil {
		t.Fatal(err)
	}
}
