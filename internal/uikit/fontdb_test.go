package uikit_test

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	fontDatabaseTestFileMode = 0o644
	fontDatabaseTestDirMode  = 0o755
	fontDatabaseTestRuns     = 100
	fontDatabaseTestTimeout  = 5 * time.Second
)

func fontDatabaseFixture(t *testing.T, dir, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "ui", "fonts", "OpenDyslexic-Regular.otf"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, fontDatabaseTestFileMode); err != nil {
		t.Fatal(err)
	}
	return path
}

func fontDatabaseBoldFixture(t *testing.T, dir, name string) string {
	t.Helper()
	path := fontDatabaseFixture(t, dir, name)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	const regular = "Regular"
	const bold = "Bold   " // Padding preserves the name records' byte widths.
	data = bytes.ReplaceAll(data, []byte(regular), []byte(bold))
	utf16 := func(s string) []byte {
		const bytesPerCodeUnit = 2
		runes := []rune(s)
		out := make([]byte, bytesPerCodeUnit*len(runes))
		for i, r := range runes {
			binary.BigEndian.PutUint16(out[i*bytesPerCodeUnit:], uint16(r))
		}
		return out
	}
	data = bytes.ReplaceAll(data, utf16(regular), utf16(bold))
	if err := os.WriteFile(path, data, fontDatabaseTestFileMode); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestFontDatabaseFindsFamilyAndStyle(t *testing.T) {
	dir := t.TempDir()
	fontDatabaseFixture(t, dir, "face.otf")
	db := uikit.NewFontDatabase()
	defer db.Close()
	db.AddFolder(dir)
	face, ok := db.Find("OpenDyslexic", "Regular")
	if !ok {
		t.Fatal("indexed family and Regular style were not found")
	}
	if face.Family != "OpenDyslexic" || face.Style != "Regular" {
		t.Fatalf("Find returned %+v, want OpenDyslexic Regular", face)
	}
	if data, err := db.Load(face); err != nil || len(data) == 0 {
		t.Fatalf("Load returned %d bytes, %v", len(data), err)
	}
	if _, ok := db.Find("OpenDyslexic", "Bold"); ok {
		t.Fatal("a Regular face answered a Bold style query")
	}
	covered, ok := db.FindCovering('A')
	if !ok || covered.Path != face.Path {
		t.Fatalf("FindCovering('A') = %+v, %v, want the indexed face", covered, ok)
	}
}

func TestFontDatabaseMemoizesCoverageAnswers(t *testing.T) {
	dir := t.TempDir()
	fontDatabaseFixture(t, dir, "face.otf")
	db := uikit.NewFontDatabase()
	defer db.Close()
	db.AddFolder(dir)
	const uncovered = rune(0xF0000)
	if _, ok := db.FindCovering('A'); !ok {
		t.Fatal("the fixture did not cover A")
	}
	if _, ok := db.FindCovering(uncovered); ok {
		t.Fatal("the fixture unexpectedly covered the private-use rune")
	}
	for _, tc := range []struct {
		name string
		r    rune
		want bool
	}{
		{name: "found", r: 'A', want: true},
		{name: "not found", r: uncovered, want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var ok bool
			allocs := testing.AllocsPerRun(fontDatabaseTestRuns, func() {
				_, ok = db.FindCovering(tc.r)
			})
			if allocs != 0 {
				t.Errorf("a memoized coverage answer allocated %v times per lookup", allocs)
			}
			if ok != tc.want {
				t.Errorf("repeated FindCovering ok = %t, want %t", ok, tc.want)
			}
		})
	}
}

func TestFontDatabasePrefersRegularCut(t *testing.T) {
	dir := t.TempDir()
	bold := fontDatabaseBoldFixture(t, dir, "a-bold.otf")
	regular := fontDatabaseFixture(t, dir, "z-regular.otf")
	db := uikit.NewFontDatabase()
	defer db.Close()
	db.AddFolder(dir)
	if face, ok := db.Find("OpenDyslexic", "Bold"); !ok || face.Path != bold {
		t.Fatalf("Bold query = %+v, %v, want the styled fixture", face, ok)
	}
	if face, ok := db.Find("OpenDyslexic", ""); !ok || face.Path != regular {
		t.Errorf("default style query = %+v, %v, want Regular over the earlier Bold face", face, ok)
	}
	if face, ok := db.FindCovering('A'); !ok || face.Path != regular {
		t.Errorf("coverage query = %+v, %v, want Regular over Bold", face, ok)
	}
}

func TestFontDatabaseFamiliesAreSortedAndDeduplicated(t *testing.T) {
	dir := t.TempDir()
	fontDatabaseFixture(t, dir, "one.otf")
	fontDatabaseFixture(t, dir, "two.otf")
	db := uikit.NewFontDatabase()
	defer db.Close()
	db.AddFolder(dir)
	if got, want := db.Families(), []string{"OpenDyslexic"}; !slices.Equal(got, want) {
		t.Fatalf("Families = %v, want %v", got, want)
	}
}

func TestFontDatabaseFindsNestedFolderFont(t *testing.T) {
	root := t.TempDir()
	nested := filepath.Join(root, "fonts", "aa")
	if err := os.MkdirAll(nested, fontDatabaseTestDirMode); err != nil {
		t.Fatal(err)
	}
	want := fontDatabaseFixture(t, nested, "face.otf")
	db := uikit.NewFontDatabase()
	defer db.Close()
	db.AddFolder(root)
	if face, ok := db.Find("OpenDyslexic", "Regular"); !ok || face.Path != want {
		t.Errorf("nested Find = %+v, %v, want %q", face, ok, want)
	}
}

func TestFontFaceFromThemeFolderOnly(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	insidePath := fontDatabaseFixture(t, root, "inside.otf")
	outsidePath := fontDatabaseFixture(t, outside, "outside.otf")
	db := uikit.NewFontDatabase()
	defer db.Close()
	db.AddFolder(root)
	if db.AddFont("Outside", outsidePath) {
		t.Fatal("a font outside every registered folder was accepted")
	}
	if !db.AddFont("Inside", insidePath) {
		t.Fatal("a font inside the registered theme folder was refused")
	}
	if _, ok := db.Find("Outside", "Regular"); ok {
		t.Fatal("the outside font became visible through @font-face")
	}
	if _, ok := db.Find("Inside", "Regular"); !ok {
		t.Fatal("the theme font was not registered under its @font-face family")
	}
}

func TestFontDatabaseIndexesOffThread(t *testing.T) {
	dir := t.TempDir()
	fontDatabaseFixture(t, dir, "face.otf")
	db := uikit.NewFontDatabase()
	defer db.Close()
	returned := make(chan struct{})
	go func() {
		db.AddFolder(dir)
		close(returned)
	}()
	select {
	case <-returned:
	case <-time.After(fontDatabaseTestTimeout):
		t.Fatal("AddFolder waited for the font index")
	}
	if _, ok := db.Find("OpenDyslexic", "Regular"); !ok {
		t.Fatal("the queued folder was not indexed")
	}
}
