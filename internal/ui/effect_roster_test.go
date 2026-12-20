package ui

import (
	"context"
	"strings"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/media"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
)

func TestEffectConfigOrder(t *testing.T) {
	urls := courtroom.NewURLBuilder("https://server/")
	characterURL := urls.CharacterEffectConfig("Mira")
	libraryURL := urls.EffectConfigDocument("court")
	legacyURL := urls.LegacyEffectDocument("court", "", "effects.ini")
	tests := []struct {
		name  string
		char  string
		files map[string]assets.Found
		want  string
	}{
		{
			name: "character own config wins", char: "Mira",
			files: map[string]assets.Found{
				characterURL: {URL: characterURL, Data: []byte(`{"effects":["character"]}`)},
				libraryURL:   {URL: libraryURL, Data: []byte(`{"effects":["library"]}`)},
				legacyURL:    {URL: legacyURL, Data: []byte("[version]\nmajor=2\n[0]\nname=legacy\n")},
			},
			want: "character",
		},
		{
			name: "library config wins when character has none", char: "Mira",
			files: map[string]assets.Found{libraryURL: {URL: libraryURL, Data: []byte(`{"effects":["library"]}`)}},
			want:  "library",
		},
		{
			name: "legacy config wins when JSON configs are missing", char: "Mira",
			files: map[string]assets.Found{legacyURL: {URL: legacyURL, Data: []byte("[version]\nmajor=2\n[0]\nname=legacy\n")}},
			want:  "legacy",
		},
		{name: "stock config is last", files: map[string]assets.Found{}, want: "realization"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fake := &fakeRawFiles{files: test.files}
			load, err := readEffectRoster(context.Background(), new(media.Manager), urls, test.char, "court", fake.read)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Join(load.roster.Names(), ","); got != test.want {
				t.Errorf("config order = %q, want %q", got, test.want)
			}
		})
	}
}

func TestMissingConfigEntryReported(t *testing.T) {
	app := &App{}
	manager := app.effects()
	urls := courtroom.NewURLBuilder("https://server/")
	roster := &overlayRoster{config: &theme.EffectConfig{Effects: []string{"present", "missing"}}}
	manager.noteMissing(urls, "missing", "")
	if got := strings.Join(manager.rosterNames(roster, urls, ""), ","); got != "present" {
		t.Errorf("filtered config = %q, want present only", got)
	}
	if manager.isMissing(urls, "missing", "") != true {
		t.Error("missing entry was not remembered")
	}
}
