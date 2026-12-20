package ui

import (
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// How a user-assigned key bind is spelled on screen. The namespaces fire on Alt chords (bareBindChord, qol.go), so a
// chip printing the bare letter would advertise a press that just types into the chat box.

// bareBindChordPrefix is the canonical modifier every user key bind namespace defaults to.
const bareBindChordPrefix = "alt+"

// bareBindUnboundLabel is what the cheat sheet reads for a row with no key; chips pass their own wording.
const bareBindUnboundLabel = "(no key)"

// bareBindLabel renders a user-assigned key bind as the canonical Chord.String label that fires.
// Single characters come from a table: bind lists paint one per bound row every frame and concat allocates.
func bareBindLabel(key string) string {
	if key == "" {
		return bareBindUnboundLabel
	}
	chord := uikit.Chord{Key: strings.ToLower(strings.TrimSpace(key)), Alt: true}
	if len(chord.Key) == 1 && chord.Key[0] < bareBindLabelTableSize && chord.Alt && !chord.Ctrl && !chord.Shift {
		if s := bareBindLabelTable[chord.Key[0]]; s != "" {
			return s
		}
	}
	return chord.String()
}

// bareBindLabelTableSize covers 7-bit ASCII, every key SDL_GetKeyName spells as a single character.
const bareBindLabelTableSize = 128

// bareBindLabelTable is read-only after package init, so it needs no lock.
var bareBindLabelTable = func() [bareBindLabelTableSize]string {
	var t [bareBindLabelTableSize]string
	for i := range t {
		if b := byte(i); b > ' ' && b < 0x7f {
			t[i] = (uikit.Chord{Key: string(rune(b)), Alt: true}).String()
		}
	}
	return t
}()

// bindChipLabel renders the text of a key-bind chip, so no surface prints the bare letter.
// armed (this chip's capture is in flight) wins outright; unbound is the surface's own wording and varies by design.
func bindChipLabel(bound string, armed bool, arming, unbound string) string {
	switch {
	case armed:
		return arming
	case bound == "":
		return unbound
	default:
		return bareBindLabel(bound)
	}
}
