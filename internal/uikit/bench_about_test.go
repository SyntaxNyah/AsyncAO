package uikit

import (
	"path/filepath"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/theme"
)

const benchAboutThemeDir = "about"

func loadBenchAboutPackage(t testing.TB) *theme.Package {
	t.Helper()
	pkg, err := theme.LoadPackage(filepath.Join("testdata", "bench", benchAboutThemeDir))
	if err != nil {
		t.Fatalf("load frozen About benchmark theme: %v", err)
	}
	return pkg
}
