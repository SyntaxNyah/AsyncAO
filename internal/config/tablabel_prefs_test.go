package config

import "testing"

// TestTabLabelSegmentsDefaultOnAndPersist pins that every tab-label segment starts on, that an older prefs file
// without the keys keeps them on, and that each switch saves independently.
func TestTabLabelSegmentsDefaultOnAndPersist(t *testing.T) {
	p := defaultPrefs("")
	if s := p.Load(); !s.TabLabelServer || !s.TabLabelCharacter || !s.TabLabelArea {
		t.Fatalf("fresh defaults: server=%v character=%v area=%v, want all on",
			s.TabLabelServer, s.TabLabelCharacter, s.TabLabelArea)
	}
	if s := p.Load(); s.TabLabelOrder != DefaultTabLabelOrder || s.TabLabelDelimiter != DefaultTabLabelDelimiter {
		t.Fatalf("fresh defaults: order=%q delimiter=%q, want %q and %q",
			s.TabLabelOrder, s.TabLabelDelimiter, DefaultTabLabelOrder, DefaultTabLabelDelimiter)
	}

	loaded, err := snapshotLoad([]byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if s := loaded.Load(); !s.TabLabelServer || !s.TabLabelCharacter || !s.TabLabelArea {
		t.Errorf("absent keys: server=%v character=%v area=%v, want all on",
			s.TabLabelServer, s.TabLabelCharacter, s.TabLabelArea)
	}

	partial, err := snapshotLoad([]byte(`{"tabLabelCharacter":false}`))
	if err != nil {
		t.Fatal(err)
	}
	if s := partial.Load(); !s.TabLabelServer || s.TabLabelCharacter || !s.TabLabelArea {
		t.Errorf("saved off switch: server=%v character=%v area=%v, want only character off",
			s.TabLabelServer, s.TabLabelCharacter, s.TabLabelArea)
	}

	p.Update(func(sn *Settings) { sn.TabLabelCharacter = false })
	if s := p.Load(); s.TabLabelCharacter || !s.TabLabelServer || !s.TabLabelArea {
		t.Errorf("after Update: server=%v character=%v area=%v, want only character off",
			s.TabLabelServer, s.TabLabelCharacter, s.TabLabelArea)
	}
	p.Update(func(sn *Settings) { sn.TabLabelArea = false })
	if s := p.Load(); s.TabLabelCharacter || s.TabLabelArea || !s.TabLabelServer {
		t.Errorf("after second Update: server=%v character=%v area=%v, want server on only",
			s.TabLabelServer, s.TabLabelCharacter, s.TabLabelArea)
	}
}

// TestTabLabelOrderAndDelimiterNormalize pins the saved order as a full permutation of the segment keys and the
// delimiter's rune cap, while empty delimiters and custom orders survive.
func TestTabLabelOrderAndDelimiterNormalize(t *testing.T) {
	partial, err := snapshotLoad([]byte(`{"tabLabelOrder":"area,character,server","tabLabelDelimiter":" | "}`))
	if err != nil {
		t.Fatal(err)
	}
	if s := partial.Load(); s.TabLabelOrder != "area,character,server" || s.TabLabelDelimiter != " | " {
		t.Errorf("saved order=%q delimiter=%q, want the saved values", s.TabLabelOrder, s.TabLabelDelimiter)
	}

	empty, err := snapshotLoad([]byte(`{"tabLabelDelimiter":""}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := empty.Load().TabLabelDelimiter; got != "" {
		t.Errorf("blank delimiter = %q, want an explicit empty delimiter kept", got)
	}

	bad, err := snapshotLoad([]byte(`{"tabLabelOrder":" area , area , bogus ","tabLabelDelimiter":"12345678901234567"}`))
	if err != nil {
		t.Fatal(err)
	}
	s := bad.Load()
	if s.TabLabelOrder != "area,server,character" {
		t.Errorf("normalized order = %q, want area,server,character", s.TabLabelOrder)
	}
	if want := "123456789012"; s.TabLabelDelimiter != want {
		t.Errorf("truncated delimiter = %q, want %q", s.TabLabelDelimiter, want)
	}

	p := defaultPrefs("")
	p.Update(func(sn *Settings) {
		sn.TabLabelOrder = "character,server,area"
		sn.TabLabelDelimiter = " / "
	})
	if got := p.Load(); got.TabLabelOrder != "character,server,area" || got.TabLabelDelimiter != " / " {
		t.Errorf("after Update: order=%q delimiter=%q, want the saved values", got.TabLabelOrder, got.TabLabelDelimiter)
	}
	p.Update(func(sn *Settings) { sn.TabLabelDelimiter = " - " })
	if got := p.Load(); got.TabLabelOrder != "character,server,area" || got.TabLabelDelimiter != " - " {
		t.Errorf("after delimiter Update: order=%q delimiter=%q, want order kept and delimiter changed",
			got.TabLabelOrder, got.TabLabelDelimiter)
	}
}
