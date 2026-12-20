package themepack

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/theme"
)

const (
	v2TestFormat = 2
	v2TestLayout = `<!doctype html>
<html><head><title>Night Court</title><meta name="format" content="2"><meta name="author" content="A. Author"><meta name="license" content="CC-BY-4.0"></head>
<body><screen name="about"><div>About</div></screen></body></html>`
)

func TestAOThemeV2RoundTrip(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "paper")
	mustWrite(t, filepath.Join(dir, theme.LayoutFileName), v2TestLayout)
	output := filepath.Join(t.TempDir(), "paper"+PackExt)
	packed, err := Pack(dir, output)
	if err != nil {
		t.Fatalf("Pack: %v", err)
	}
	if packed.Name != "Night Court" || packed.Author != "A. Author" || packed.Format != v2TestFormat {
		t.Fatalf("packed metadata = %+v", packed)
	}
	inspected, err := Inspect(output)
	if err != nil {
		t.Fatalf("Inspect: %v", err)
	}
	if inspected.Name != packed.Name || inspected.Author != packed.Author || inspected.Format != packed.Format || inspected.Files != packed.Files {
		t.Fatalf("inspected metadata = %+v, packed = %+v", inspected, packed)
	}
	extracted, err := Extract(output, emptyRoot(t))
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	pkg, err := theme.LoadPackage(extracted.Dir)
	if err != nil {
		t.Fatalf("extracted theme does not load: %v", err)
	}
	if pkg.Info.Title != packed.Name || pkg.Info.Author != packed.Author || pkg.Info.Format != packed.Format {
		t.Fatalf("round-trip metadata = %+v, want %+v", pkg.Info, packed)
	}
	if _, err := Pack(dir, output); !errors.Is(err, os.ErrExist) {
		t.Fatalf("second Pack error = %v, want os.ErrExist", err)
	}
}

func TestAOThemeV1Refused(t *testing.T) {
	t.Run("folder", func(t *testing.T) {
		dir := t.TempDir()
		mustWrite(t, filepath.Join(dir, theme.SidecarFileName), "[theme]\nformat = 1\n")
		_, err := Pack(dir, filepath.Join(t.TempDir(), "old"+PackExt))
		if !errors.Is(err, theme.ErrNotV2Theme) {
			t.Fatalf("Pack error = %v, want ErrNotV2Theme", err)
		}
	})
	t.Run("bundle", func(t *testing.T) {
		path := newPack(t, "old.aotheme").
			add("paper/layout.html", strings.Replace(v2TestLayout, `content="2"`, `content="1"`, 1)).
			add("paper/asyncao_theme.ini", "[theme]\nformat = 1\n").done()
		_, err := Inspect(path)
		if !errors.Is(err, theme.ErrThemeLoad) || !strings.Contains(err.Error(), "unsupported theme format 1") {
			t.Fatalf("Inspect error = %v, want the folder's format refusal", err)
		}
	})
}

func TestAOThemeV2KeepsTransportRefusals(t *testing.T) {
	t.Run("traversal", func(t *testing.T) {
		path := newPack(t, "slip.aotheme").
			add("paper/layout.html", v2TestLayout).
			add("paper/../../evil.dll", "pwned").done()
		root := emptyRoot(t)
		if _, err := Extract(path, root); !errors.Is(err, ErrPackUnsafe) {
			t.Fatalf("Extract error = %v, want ErrPackUnsafe", err)
		}
		assertNothingWritten(t, root)
	})
	t.Run("case collision", func(t *testing.T) {
		path := newPack(t, "collision.aotheme").
			add("paper/layout.html", v2TestLayout).
			add("paper/images/a.png", "first").
			add("paper/images/A.png", "second").done()
		if _, err := Inspect(path); !errors.Is(err, ErrPackNotABundle) {
			t.Fatalf("Inspect error = %v, want ErrPackNotABundle", err)
		}
	})
	t.Run("layout case", func(t *testing.T) {
		path := newPack(t, "case.aotheme").
			add("paper/Layout.html", v2TestLayout).done()
		extracted, err := Extract(path, emptyRoot(t))
		if err != nil {
			t.Fatalf("Extract: %v", err)
		}
		if _, err := theme.LoadPackage(extracted.Dir); err != nil {
			t.Fatalf("canonical layout name does not load: %v", err)
		}
	})
	t.Run("layout cap", func(t *testing.T) {
		path := newPack(t, "cap.aotheme").
			addDeclared("paper/layout.html", theme.MaxThemeFileBytes+1, "not a deflate stream").done()
		if _, err := Inspect(path); !errors.Is(err, ErrPackCap) {
			t.Fatalf("Inspect error = %v, want ErrPackCap", err)
		}
	})
}

func TestPackV2CapLeavesNoFile(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, theme.LayoutFileName), v2TestLayout)
	for index := 0; index < PackEntryCap; index++ {
		mustWrite(t, filepath.Join(dir, "images", strconv.Itoa(index)+".png"), "x")
	}
	output := filepath.Join(t.TempDir(), "cap"+PackExt)
	if _, err := Pack(dir, output); !errors.Is(err, ErrPackCap) {
		t.Fatalf("Pack error = %v, want ErrPackCap", err)
	}
	if _, err := os.Stat(output); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("partial pack remains: %v", err)
	}
}
