package uikit

import "testing"

func TestChordParsesAndWritesSavedNames(t *testing.T) {
	tests := []struct {
		name     string
		saved    string
		defaults Chord
		want     Chord
		text     string
	}{
		{name: "legacy hotkey", saved: "f2", defaults: Chord{Ctrl: true}, want: Chord{Key: "f2", Ctrl: true}, text: "ctrl+f2"},
		{name: "legacy user key", saved: "m", defaults: Chord{Alt: true}, want: Chord{Key: "m", Alt: true}, text: "alt+m"},
		{name: "explicit modifiers", saved: "Ctrl+Shift+F2", want: Chord{Key: "f2", Ctrl: true, Shift: true}, text: "ctrl+shift+f2"},
		{name: "explicit replaces default", saved: "Alt+m", defaults: Chord{Ctrl: true}, want: Chord{Key: "m", Alt: true}, text: "alt+m"},
		{name: "plus key", saved: "Ctrl++", defaults: Chord{Alt: true}, want: Chord{Key: "+", Ctrl: true}, text: "ctrl++"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := ParseChord(test.saved, test.defaults)
			if got != test.want {
				t.Fatalf("ParseChord(%q) = %+v, want %+v", test.saved, got, test.want)
			}
			if text := got.String(); text != test.text {
				t.Fatalf("Chord.String() = %q, want %q", text, test.text)
			}
			if roundTrip := ParseChord(got.String(), test.defaults); roundTrip != got {
				t.Fatalf("round trip = %+v, want %+v", roundTrip, got)
			}
		})
	}
}

func TestChordRejectsAltGrAndEmptyNames(t *testing.T) {
	if chord := ParseChord("Ctrl+Alt+m"); chord.Valid() {
		t.Fatalf("AltGr chord is valid: %+v", chord)
	}
	if chord := ParseChord("", Chord{Ctrl: true}); chord.Valid() {
		t.Fatalf("empty saved name is valid: %+v", chord)
	}
}
