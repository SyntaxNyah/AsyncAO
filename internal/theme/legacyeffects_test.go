package theme

import (
	"strings"
	"testing"
	"testing/fstest"
)

const legacyEffectsFixture = `[version]
major = 2
[0]
name = Realization
sound = realize
layer = behind
loop = true
cull = true
stretch = true
respect_flip = true
respect_offset = true
scaling = pixel
sticky = true
max_duration = 50
[1]
name = Upper
loop = TRUE
respect_offset = trueish
layer = over
`

const legacyFixtureEffectCount = 3

func legacyEffectFixture() fstest.MapFS {
	return fstest.MapFS{
		"effects.ini":           {Data: []byte(legacyEffectsFixture)},
		"Realization.webp":      {Data: []byte("realization")},
		"Upper.png":             {Data: []byte("upper")},
		"icons/Realization.png": {Data: []byte("icon")},
		"unlisted.webp":         {Data: []byte("unlisted")},
	}
}

func TestLegacyEffectsConvert(t *testing.T) {
	effects, config, problems := ReadLegacyEffects(legacyEffectFixture())
	if len(problems) != 0 {
		t.Fatalf("ReadLegacyEffects problems: %v", problems)
	}
	if strings.Join(config.Effects, ",") != "realization,upper" {
		t.Fatalf("config order = %v", config.Effects)
	}
	if len(effects) != legacyFixtureEffectCount {
		t.Fatalf("got %d effects, want two listed and one unlisted", len(effects))
	}
	first := effects[0]
	if first.Name != "realization" || first.Title != "Realization" || first.Format != EffectFormatLegacy {
		t.Errorf("legacy identity = %+v", first)
	}
	if first.WireSound != "realize" || !first.Loop || !first.Cull || first.Icon != "icons/Realization.png" {
		t.Errorf("legacy properties = %+v", first)
	}
	css := string(first.Files["effect.css"])
	for _, want := range []string{"var(--behind)", "var(--speaker-x)", "var(--speaker-flip)", "object-fit: fill", "image-rendering: pixelated"} {
		if !strings.Contains(css, want) {
			t.Errorf("legacy CSS %q does not contain %q", css, want)
		}
	}
	for _, name := range []string{"effect.json", "effect.html", "effect.css", "Realization.webp", "icons/Realization.png"} {
		if len(first.Files[name]) == 0 {
			t.Errorf("in-memory file %q is missing", name)
		}
	}
	second := effects[1]
	if second.Loop || second.Cull {
		t.Errorf("AO2's case-sensitive TRUE changed meaning: %+v", second)
	}
	if strings.Contains(string(second.Files["effect.css"]), "var(--speaker-x)") {
		t.Error("respect_offset uses AO2's exact equality, not a prefix")
	}
	unlisted := effects[2]
	if unlisted.Name != "unlisted" || unlisted.Loop || unlisted.Cull || !strings.Contains(string(unlisted.Files["effect.css"]), "var(--chat)") {
		t.Errorf("empty-key defaults = %+v", unlisted)
	}
}

func TestLegacyTitleIsIniName(t *testing.T) {
	effects, _, problems := ReadLegacyEffects(legacyEffectFixture())
	if len(problems) != 0 || len(effects) == 0 {
		t.Fatalf("effects = %+v, problems = %v", effects, problems)
	}
	if effects[0].Title != "Realization" {
		t.Fatalf("title = %q, want authored ini name", effects[0].Title)
	}
}

func TestLegacyEffectReaderNeverWrites(t *testing.T) {
	files := legacyEffectFixture()
	before := len(files)
	_, _, problems := ReadLegacyEffects(files)
	if len(problems) != 0 {
		t.Fatalf("ReadLegacyEffects problems: %v", problems)
	}
	if len(files) != before {
		t.Fatalf("legacy reader changed the source folder: %v", files)
	}
	for _, name := range []string{"effect.json", "effect.html", "effect.css", "effects.json"} {
		if _, exists := files[name]; exists {
			t.Errorf("legacy reader wrote %s", name)
		}
	}
}
