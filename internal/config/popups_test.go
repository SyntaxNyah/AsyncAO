package config

import (
	"path/filepath"
	"testing"
)

func TestPopupsOpenWhereTheUserWants(t *testing.T) {
	const style, pair = "style", "pair"
	path := filepath.Join(t.TempDir(), "prefs.json")
	p := loadPrefs(t, path)
	check := func(when string, wantStyle, wantPair bool) {
		t.Helper()
		s := p.Load()
		if s.PopupInWindow(style) != wantStyle || s.PopupInWindow(pair) != wantPair {
			t.Errorf("%s: style %v, pair %v", when, s.PopupInWindow(style), s.PopupInWindow(pair))
		}
	}
	check("at first", false, false)
	place := PopupPref{Switched: true, HasPlace: true, X: -300, Y: 50, W: 420}
	p.Update(func(s *Settings) { s.ChangePopup(style, func(popup *PopupPref) { *popup = place }) })
	check("one switched", true, false)
	if err := p.SaveNow(); err != nil {
		t.Fatal(err)
	}
	p = loadPrefs(t, path)
	check("after a restart", true, false)
	if got := p.Load().Popups[style]; got != place {
		t.Errorf("remembered %+v, want %+v", got, place)
	}
	p.Update(func(s *Settings) { s.SetPopupsInWindows(true) })
	check("all in windows", true, true)
	if got := p.Load().Popups[style]; got.X != place.X || !got.HasPlace {
		t.Errorf("the choice for all lost the place: %+v", got)
	}
	p.Update(func(s *Settings) { s.ChangePopup(pair, func(popup *PopupPref) { popup.Switched = true }) })
	check("one switched back", true, false)
}
