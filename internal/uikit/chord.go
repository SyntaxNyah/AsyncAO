package uikit

import "strings"

// Chord is a key name and the Ctrl, Shift, and Alt modifiers held with it.
// Key names are case-insensitive; Ctrl+Alt is reserved for AltGr and is not a bindable chord.
type Chord struct {
	Key   string
	Ctrl  bool
	Shift bool
	Alt   bool
}

// Valid reports whether the chord has a key and is not the AltGr modifier combination.
func (c Chord) Valid() bool { return c.Key != "" && !(c.Ctrl && c.Alt) }

// ParseChord parses a saved key name, using the optional chord's modifiers for a bare name.
// Explicit Ctrl, Shift, and Alt prefixes replace those defaults; names are saved case-insensitively.
func ParseChord(saved string, defaults ...Chord) Chord {
	var d Chord
	if len(defaults) != 0 {
		d = defaults[0]
	}
	rest := strings.TrimSpace(saved)
	c := Chord{Ctrl: d.Ctrl, Shift: d.Shift, Alt: d.Alt}
	explicit := false
	for {
		before, after, found := strings.Cut(rest, "+")
		modifier := strings.ToLower(strings.TrimSpace(before))
		if !found || !isChordModifier(modifier) {
			break
		}
		if !explicit {
			c.Ctrl, c.Shift, c.Alt = false, false, false
			explicit = true
		}
		switch modifier {
		case "ctrl", "control":
			c.Ctrl = true
		case "shift":
			c.Shift = true
		case "alt":
			c.Alt = true
		}
		rest = after
	}
	c.Key = strings.ToLower(strings.TrimSpace(rest))
	if c.Key == "" {
		return Chord{}
	}
	return c
}

// String returns the canonical lowercase saved name, with explicit modifiers.
func (c Chord) String() string {
	if c.Key == "" {
		return ""
	}
	name := ""
	if c.Ctrl {
		name += "ctrl+"
	}
	if c.Shift {
		name += "shift+"
	}
	if c.Alt {
		name += "alt+"
	}
	return name + strings.ToLower(c.Key)
}

func isChordModifier(name string) bool {
	switch name {
	case "ctrl", "control", "shift", "alt":
		return true
	default:
		return false
	}
}

func sameChord(a, b Chord) bool {
	return a.Ctrl == b.Ctrl && a.Shift == b.Shift && a.Alt == b.Alt && strings.EqualFold(a.Key, b.Key)
}
