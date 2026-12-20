package theme

import (
	"os"
	"path/filepath"
	"testing"
)

// TestFontFileIsOnlyForThemesThatNameNothing pins FontFile's scope: a theme naming families dresses elements one by
// one, while a theme shipping one face and declaring no family may restyle the whole client.
func TestFontFileIsOnlyForThemesThatNameNothing(t *testing.T) {
	root := t.TempDir()
	writeTheme(t, root, "Named", aoDefaultDesign, "message = 12\nmessage_font = Igiari\n")
	if err := os.WriteFile(filepath.Join(root, ThemesDirName, "Named", "Igiari.ttf"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	th, err := Load("Named", "", []string{root})
	if err != nil {
		t.Fatal(err)
	}
	if !th.NamesAnyFontFamily() {
		t.Error("a theme declaring message_font must report naming a family")
	}
	if got := th.FontFile(); got != "" {
		t.Errorf("FontFile = %q, want none for a naming theme", got)
	}

	root = t.TempDir()
	writeTheme(t, root, "Bundled", aoDefaultDesign, "message = 12\n")
	if err := os.WriteFile(filepath.Join(root, ThemesDirName, "Bundled", "OneFace.ttf"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	th, err = Load("Bundled", "", []string{root})
	if err != nil {
		t.Fatal(err)
	}
	if th.NamesAnyFontFamily() {
		t.Error("a theme declaring only sizes must not report naming a family")
	}
	if got := th.FontFile(); filepath.Base(got) != "OneFace.ttf" {
		t.Errorf("FontFile = %q, want the bundled OneFace.ttf", got)
	}
}

func TestFontFileBaseFontsNeedsDeclaredFamily(t *testing.T) {
	root := t.TempDir()
	writeTheme(t, root, "Plain", aoDefaultDesign, "message = 12\n")
	fontsDir := filepath.Join(root, "fonts")
	if err := os.MkdirAll(fontsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(fontsDir, "some_font.ttf"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	th, err := Load("Plain", "", []string{root})
	if err != nil {
		t.Fatal(err)
	}
	if got := th.FontFile(); got != "" {
		t.Errorf("FontFile = %q, want empty: base fonts require a declared family", got)
	}
}

func TestFontDirsIncludeBaseFonts(t *testing.T) {
	root := t.TempDir()
	writeTheme(t, root, "Based", aoDefaultDesign, "message = 12\nmessage_font = OpenDyslexic\n")
	th, err := Load("Based", "", []string{root})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, "fonts")
	for _, dir := range th.FontDirs() {
		if dir == want {
			return
		}
	}
	t.Errorf("FontDirs = %v, want the content root's base fonts folder %q", th.FontDirs(), want)
}

func TestFontFileNoneWhenThemeShipsNoFont(t *testing.T) {
	root := t.TempDir()
	writeTheme(t, root, DefaultThemeName, aoDefaultDesign, aoDefaultFonts)
	th, err := Load(DefaultThemeName, "", []string{root})
	if err != nil {
		t.Fatal(err)
	}
	if got := th.FontFile(); got != "" {
		t.Errorf("FontFile = %q, want empty", got)
	}
}

func TestFontSpecFullParse(t *testing.T) {
	root := t.TempDir()
	writeTheme(t, root, "Full", aoDefaultDesign, `showname = 14
showname_bold = 1
showname_sharp = 1
showname_font = Igiari
showname_color = 1, 2, 3
music_name_color = 4, 5, 6
`)
	th, err := Load("Full", "", []string{root})
	if err != nil {
		t.Fatal(err)
	}
	sn := th.Font("showname")
	if sn.Size != 14 || !sn.SizeSet || !sn.Bold || !sn.Sharp || sn.Font != "Igiari" ||
		!sn.ColorSet || sn.Color != (RGB{1, 2, 3}) {
		t.Errorf("showname spec = %+v", sn)
	}
	mn := th.Font("music_name")
	if mn.SizeSet || !mn.ColorSet || mn.Color != (RGB{4, 5, 6}) {
		t.Errorf("music_name spec = %+v", mn)
	}
	ml := th.Font("music_list")
	if ml.SizeSet || ml.ColorSet || ml.Bold || ml.Sharp || ml.Font != "" {
		t.Errorf("music_list spec = %+v, want all-unset", ml)
	}
}

func TestFontElementsIsAppendOnly(t *testing.T) {
	frozen := []string{"showname", "message", "ic_chatlog", "server_chatlog", "music_list", "music_name", "area_list"}
	added := []string{"debug_log", "player_list", "notes", "wardrobe"}
	want := append(append([]string{}, frozen...), added...)
	if len(FontElements) != len(want) {
		t.Fatalf("FontElements has %d entries %v, want %d %v", len(FontElements), FontElements, len(want), want)
	}
	for i, id := range want {
		if FontElements[i] != id {
			t.Errorf("FontElements[%d] = %q, want %q", i, FontElements[i], id)
		}
	}
}

func TestSharpAcceptsOnlyLiteralOne(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want bool
	}{
		{"1", true},
		{"0", false},
		{"true", false},
		{"yes", false},
		{"", false},
		{"11", false},
		{"1.0", false},
	} {
		root := t.TempDir()
		fonts := "showname = 14\n"
		if tc.raw != "" {
			fonts += "showname_sharp = " + tc.raw + "\n"
		}
		writeTheme(t, root, "Polarity", aoDefaultDesign, fonts)
		th, err := Load("Polarity", "", []string{root})
		if err != nil {
			t.Fatalf("load %q: %v", tc.raw, err)
		}
		if got := th.Font("showname").Sharp; got != tc.want {
			t.Errorf("showname_sharp = %q parsed as Sharp=%v, want %v", tc.raw, got, tc.want)
		}
	}
}
