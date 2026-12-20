package theme

import (
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"
)

func validEffectFiles() fstest.MapFS {
	return fstest.MapFS{
		"effect.json": {Data: []byte(`{"title":"Hearts","icon":"icon.png","sound":"love.opus","loop":true}`)},
		"effect.html": {Data: []byte(`<img class="h" src="heart.webp" style="--x: 18%; --d: 0ms">`)},
		"effect.css":  {Data: []byte(`.h { position: absolute; left: var(--x); animation: rise 1400ms ease-out both; } @keyframes rise { to { opacity: 0; } }`)},
		"icon.png":    {Data: []byte("icon")},
		"love.opus":   {Data: []byte("sound")},
		"heart.webp":  {Data: []byte("heart")},
	}
}

func TestReadEffectReadsAllThreeFiles(t *testing.T) {
	effect, problems := ReadEffect(validEffectFiles())
	if len(problems) != 0 {
		t.Fatalf("ReadEffect problems: %v", problems)
	}
	if effect.Title != "Hearts" || effect.Icon != "icon.png" || effect.Sound != "love.opus" || !effect.Loop {
		t.Errorf("effect metadata = %+v", effect)
	}
	if effect.Root == nil || len(effect.Root.Kids) != 1 || len(effect.Sheets) != 1 {
		t.Fatalf("effect document = %+v", effect)
	}
	for _, name := range []string{"icon.png", "love.opus", "heart.webp"} {
		if len(effect.Files[name]) == 0 {
			t.Errorf("media %q was not read", name)
		}
	}
}

func TestEffectNeedsAllThreeFiles(t *testing.T) {
	for _, missing := range []string{"effect.json", "effect.html", "effect.css"} {
		t.Run(missing, func(t *testing.T) {
			files := validEffectFiles()
			delete(files, missing)
			effect, problems := ReadEffect(files)
			if effect != nil || !hasProblemContaining(problems, missing) {
				t.Fatalf("effect = %+v, problems = %v", effect, problems)
			}
		})
	}
}

func TestEffectJSONTyped(t *testing.T) {
	for _, test := range []struct {
		name string
		json string
		want string
	}{
		{"unknown key", `{"title":"Hearts","speed":2}`, "speed"},
		{"wrong type", `{"title":"Hearts","loop":"true"}`, "loop"},
		{"multiple values", `{"title":"Hearts"} {"title":"Rain"}`, "multiple"},
	} {
		t.Run(test.name, func(t *testing.T) {
			files := validEffectFiles()
			files["effect.json"] = &fstest.MapFile{Data: []byte(test.json)}
			effect, problems := ReadEffect(files)
			if effect != nil || !hasProblemContaining(problems, test.want) {
				t.Fatalf("effect = %+v, problems = %v, want %q", effect, problems, test.want)
			}
		})
	}
}

func TestEffectWithoutTitleLeftOut(t *testing.T) {
	files := validEffectFiles()
	files["effect.json"] = &fstest.MapFile{Data: []byte(`{"icon":"icon.png"}`)}
	effect, problems := ReadEffect(files)
	if effect != nil || !hasProblemContaining(problems, "title") {
		t.Fatalf("effect = %+v, problems = %v", effect, problems)
	}
}

func TestEffectVocabularyAndURLs(t *testing.T) {
	for _, test := range []struct {
		name string
		html string
		want string
	}{
		{"element", `<span></span>`, "not allowed"},
		{"attribute", `<img src="heart.webp" id="h">`, "id"},
		{"binding", `<img src="{heart}">`, "bindings"},
		{"parent URL", `<img src="../heart.webp">`, "URL leaves its folder"},
		{"text", `hello`, "text"},
	} {
		t.Run(test.name, func(t *testing.T) {
			files := validEffectFiles()
			files["effect.html"] = &fstest.MapFile{Data: []byte(test.html)}
			effect, problems := ReadEffect(files)
			if effect != nil || !hasProblemContaining(problems, test.want) {
				t.Fatalf("effect = %+v, problems = %v, want %q", effect, problems, test.want)
			}
		})
	}
}

func TestReadEffectConfigOrderAndNames(t *testing.T) {
	config, problems := ReadEffectConfig(fstest.MapFS{
		"effects.json": {Data: []byte(`{"title":"Court","effects":["Hearts","rain","AURA"]}`)},
	})
	if len(problems) != 0 {
		t.Fatalf("ReadEffectConfig problems: %v", problems)
	}
	want := []string{"hearts", "rain", "aura"}
	if strings.Join(config.Effects, ",") != strings.Join(want, ",") || config.Title != "Court" {
		t.Fatalf("config = %+v", config)
	}
}

func TestReadEffectConfigTypedAndCapped(t *testing.T) {
	_, problems := ReadEffectConfig(fstest.MapFS{
		"effects.json": {Data: []byte(`{"effects":"hearts"}`)},
	})
	if !hasProblemContaining(problems, "effects") {
		t.Fatalf("wrong-type problems = %v", problems)
	}
	entries := make([]string, maxConfigEntries+1)
	for index := range entries {
		entries[index] = "hearts"
	}
	data, err := json.Marshal(effectConfigJSON{Effects: entries})
	if err != nil {
		t.Fatal(err)
	}
	_, problems = ReadEffectConfig(fstest.MapFS{"effects.json": {Data: data}})
	if !hasProblemContaining(problems, "maxConfigEntries") {
		t.Fatalf("cap problems = %v", problems)
	}
}
