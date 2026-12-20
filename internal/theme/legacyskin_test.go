package theme

import (
	"strings"
	"testing"
	"testing/fstest"
)

const (
	legacyTextPartCount          = 2
	legacyDefaultFontDeclaration = `font-size: 8.333333cqh; font-family: "Arial"; font-weight: 400; color: rgb(0, 0, 0);`
)

func TestLegacySkinConvertsDesignRects(t *testing.T) {
	skin, problems := ReadLegacySkin(fstest.MapFS{
		"courtroom_design.ini": {Data: []byte("ao2_chatbox = 0, 114, 256, 78\n")},
		"chat.png":             {Data: []byte("chat")},
	})
	if len(problems) != 0 {
		t.Fatalf("ReadLegacySkin problems: %v", problems)
	}
	if skin == nil || skin.Root == nil || !skin.Legacy {
		t.Fatalf("legacy skin = %+v", skin)
	}
	if len(skin.Sheets) != 1 || len(skin.Sheets[0].Rules) == 0 {
		t.Fatalf("legacy document has no layout: %+v", skin.Sheets)
	}
	if len(skin.Files["chat.png"]) == 0 {
		t.Error("chat image was not collected")
	}
}

func TestLegacySkinEmptyFolderFollowsAO2Defaults(t *testing.T) {
	skin, problems := ReadLegacySkin(fstest.MapFS{})
	if len(problems) != 0 {
		t.Fatalf("ReadLegacySkin problems: %v", problems)
	}
	// AO2-Client/src/courtroom.cpp:3394-3398 hides the arrow when chat_arrow is missing.
	if skin.Root == nil || len(skin.Root.Kids) != legacyTextPartCount {
		t.Fatalf("stock document = %+v", skin.Root)
	}
	for index, tag := range []string{"showname", "message"} {
		if skin.Root.Kids[index].Tag != tag {
			t.Errorf("child %d = %q, want %q", index, skin.Root.Kids[index].Tag, tag)
		}
	}
	if len(skin.Colors) != legacyColorCount {
		t.Fatalf("stock colours = %d, want %d", len(skin.Colors), legacyColorCount)
	}
	for _, color := range skin.Colors {
		if color.Color != (RGB{R: 255, G: 255, B: 255}) || !color.Talking {
			t.Errorf("stock colour %d = %+v", color.Index, color)
		}
	}
}

func TestLegacySkinArrowAppearsWithDesignRect(t *testing.T) {
	skin, problems := ReadLegacySkin(fstest.MapFS{
		"courtroom_design.ini": {Data: []byte("ao2_chatbox = 0, 114, 256, 78\nchat_arrow = 236, 61, 16, 16\n")},
		"chat_arrow.png":       {Data: []byte("arrow")},
	})
	if len(problems) != 0 {
		t.Fatalf("ReadLegacySkin problems: %v", problems)
	}
	if skin.Root == nil || len(skin.Root.Kids) != defaultSkinPartCount {
		t.Fatalf("document with arrow = %+v", skin.Root)
	}
	arrow := skin.Root.Kids[len(skin.Root.Kids)-1]
	if arrow.Tag != "arrow" {
		t.Fatalf("last child = %q, want arrow", arrow.Tag)
	}
	if len(skin.Files["chat_arrow.png"]) == 0 {
		t.Error("authored arrow image was not collected")
	}
}

func TestLegacySkinFontDefaultsMatchAO2(t *testing.T) {
	skin, problems := ReadLegacySkin(fstest.MapFS{})
	if len(problems) != 0 {
		t.Fatalf("ReadLegacySkin problems: %v", problems)
	}
	// courtroom.cpp:1215-1282: empty family = Arial, missing colour = black,
	// and only _bold = 1 selects bold. Empty sizes map to AsyncAO's 16px body font.
	css := string(skin.Files[skinStyleFile])
	if count := strings.Count(css, legacyDefaultFontDeclaration); count != legacyTextPartCount {
		t.Errorf("default font declarations = %d, want %d\n%s", count, legacyTextPartCount, css)
	}
}

func TestLegacySkinAuthoredFontsOverrideDefaults(t *testing.T) {
	skin, problems := ReadLegacySkin(fstest.MapFS{
		"courtroom_fonts.ini": {Data: []byte("showname = 12\nshowname_font = Test Face\nshowname_color = 1, 2, 3\nshowname_bold = 1\n")},
	})
	if len(problems) != 0 {
		t.Fatalf("ReadLegacySkin problems: %v", problems)
	}
	css := string(skin.Files[skinStyleFile])
	authored := `font-size: 6.250000cqh; font-family: "Test Face"; font-weight: 700; color: rgb(1, 2, 3);`
	if !strings.Contains(css, authored) {
		t.Errorf("authored font declaration missing\n%s", css)
	}
	if !strings.Contains(css, legacyDefaultFontDeclaration) {
		t.Errorf("message did not retain the AO2 default font\n%s", css)
	}
}

func TestLegacySkinCollectsShoutsSpeedlinesAndColors(t *testing.T) {
	skin, problems := ReadLegacySkin(fstest.MapFS{
		"chat_config.ini":            {Data: []byte("c0 = 1, 2, 3\nc0_start = <red>\nc0_talking = 0\n")},
		"objection.webp":             {Data: []byte("shout")},
		"objection.opus":             {Data: []byte("sound")},
		"prosecution_speedlines.png": {Data: []byte("lines")},
	})
	if len(problems) != 0 {
		t.Fatalf("ReadLegacySkin problems: %v", problems)
	}
	if len(skin.Shouts) != 1 || skin.Shouts[0].Sound != "objection.opus" {
		t.Errorf("shouts = %+v", skin.Shouts)
	}
	if len(skin.Speedlines) != 1 || skin.Speedlines[0].Side != "pro" {
		t.Errorf("speedlines = %+v", skin.Speedlines)
	}
	first := skin.Colors[0]
	if first.Color != (RGB{R: 1, G: 2, B: 3}) || first.Start != "<red>" || first.Talking {
		t.Errorf("c0 = %+v", first)
	}
}

func TestLegacyReaderNeverWrites(t *testing.T) {
	files := fstest.MapFS{"courtroom_design.ini": {Data: []byte("ao2_chatbox = 0, 114, 256, 78\n")}}
	before := len(files)
	_, problems := ReadLegacySkin(files)
	if len(problems) != 0 {
		t.Fatalf("ReadLegacySkin problems: %v", problems)
	}
	if len(files) != before {
		t.Fatalf("legacy reader changed the source folder: %v", files)
	}
	if _, exists := files["chatbox.html"]; exists {
		t.Error("legacy reader wrote a new-format document")
	}
}
