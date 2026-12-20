package theme

import (
	"testing"
	"testing/fstest"
)

func FuzzReadSkin(f *testing.F) {
	for _, seed := range []string{
		`<chatbox><showname></showname><message></message></chatbox>`,
		`<chatbox><img src="../x.png"></chatbox>`,
		`<style>chatbox { inset: 0; }</style><chatbox></chatbox>`,
		`<chatbox>`,
		``,
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, markup string) {
		_, problems := ReadSkin(fstest.MapFS{"chatbox.html": {Data: []byte(markup)}})
		if len(problems) > maxProblems {
			t.Fatalf("got %d problems, cap is %d", len(problems), maxProblems)
		}
	})
}

func FuzzReadLegacySkin(f *testing.F) {
	for _, seed := range []string{
		"ao2_chatbox = 0, 114, 256, 78\nshowname = 1, 0, 46, 15\n",
		"ao2_chatbox = nope\nmessage = 1, 2\n",
		"chatbox_always_show = true\nshowname_align = center\n",
		``,
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, design string) {
		_, problems := ReadLegacySkin(fstest.MapFS{"courtroom_design.ini": {Data: []byte(design)}})
		if len(problems) > maxProblems {
			t.Fatalf("got %d problems, cap is %d", len(problems), maxProblems)
		}
	})
}

func FuzzReadEffect(f *testing.F) {
	for _, seed := range []string{
		`{"title":"Hearts","loop":true}`,
		`{"title":"Hearts","unknown":1}`,
		`{"title":2}`,
		``,
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, metadata string) {
		_, problems := ReadEffect(fstest.MapFS{
			"effect.json": {Data: []byte(metadata)},
			"effect.html": {Data: []byte(`<img src="heart.webp">`)},
			"effect.css":  {Data: []byte(`.effect { opacity: 1; }`)},
			"heart.webp":  {Data: []byte("heart")},
		})
		if len(problems) > maxProblems {
			t.Fatalf("got %d problems, cap is %d", len(problems), maxProblems)
		}
	})
}

func FuzzReadEffectConfig(f *testing.F) {
	for _, seed := range []string{`{"effects":["hearts","rain"]}`, `{"effects":"hearts"}`, ``} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, config string) {
		_, problems := ReadEffectConfig(fstest.MapFS{"effects.json": {Data: []byte(config)}})
		if len(problems) > maxProblems {
			t.Fatalf("got %d problems, cap is %d", len(problems), maxProblems)
		}
	})
}

func FuzzReadLegacyEffects(f *testing.F) {
	for _, seed := range []string{
		"[version]\nmajor=2\n[0]\nname=realization\nloop=true\n",
		"realization=sound\nrealization_stretch=true\n",
		"[0]\nname=\n",
		``,
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, ini string) {
		_, _, problems := ReadLegacyEffects(fstest.MapFS{"effects.ini": {Data: []byte(ini)}})
		if len(problems) > maxProblems {
			t.Fatalf("got %d problems, cap is %d", len(problems), maxProblems)
		}
	})
}
