package uikit

import "errors"

// KeymapCap bounds the ordered action bindings in one Keymap.
const KeymapCap = 256

// ErrKeymapFull reports that a Keymap has reached KeymapCap.
var ErrKeymapFull = errors.New("uikit: keymap is full")

// ErrKeymapAction reports an empty action id.
var ErrKeymapAction = errors.New("uikit: empty action id")

// KeyBinding associates an action id with its chord.
type KeyBinding struct {
	Action string
	Chord  Chord
}

// KeyConflict lists the actions sharing one chord, in priority order.
type KeyConflict struct {
	Chord   Chord
	Actions []string
}

// Keymap owns an ordered action-to-chord table; the first matching action wins.
type Keymap struct {
	entries [KeymapCap]KeyBinding
	count   int
}

// NewKeymap builds a keymap in the supplied priority order.
func NewKeymap(bindings []KeyBinding) (*Keymap, error) {
	m := &Keymap{}
	for _, binding := range bindings {
		if err := m.Set(binding.Action, binding.Chord); err != nil {
			return nil, err
		}
	}
	return m, nil
}

// Set adds or rebinds an action; an invalid or empty chord removes its binding.
func (m *Keymap) Set(action string, chord Chord) error {
	if action == "" {
		return ErrKeymapAction
	}
	for i := 0; i < m.count; i++ {
		if m.entries[i].Action != action {
			continue
		}
		if !chord.Valid() {
			copy(m.entries[i:m.count-1], m.entries[i+1:m.count])
			m.count--
			m.entries[m.count] = KeyBinding{}
			return nil
		}
		m.entries[i].Chord = chord
		return nil
	}
	if !chord.Valid() {
		return nil
	}
	if m.count >= KeymapCap {
		return ErrKeymapFull
	}
	m.entries[m.count] = KeyBinding{Action: action, Chord: chord}
	m.count++
	return nil
}

// Chord returns the chord bound to action, and whether the action has one.
func (m *Keymap) Chord(action string) (Chord, bool) {
	for i := 0; i < m.count; i++ {
		if m.entries[i].Action == action {
			return m.entries[i].Chord, true
		}
	}
	return Chord{}, false
}

// Resolve returns the first action in priority order bound to chord.
func (m *Keymap) Resolve(chord Chord) (string, bool) {
	if !chord.Valid() {
		return "", false
	}
	for i := 0; i < m.count; i++ {
		if sameChord(m.entries[i].Chord, chord) {
			return m.entries[i].Action, true
		}
	}
	return "", false
}

// Conflicts reports each chord bound to more than one action, in priority order.
func (m *Keymap) Conflicts() []KeyConflict {
	var conflicts []KeyConflict
	for i := 0; i < m.count; i++ {
		binding := m.entries[i]
		if !binding.Chord.Valid() || m.conflictBefore(i) {
			continue
		}
		var actions []string
		for j := i; j < m.count; j++ {
			if sameChord(binding.Chord, m.entries[j].Chord) {
				actions = append(actions, m.entries[j].Action)
			}
		}
		if len(actions) > 1 {
			conflicts = append(conflicts, KeyConflict{Chord: binding.Chord, Actions: actions})
		}
	}
	return conflicts
}

func (m *Keymap) conflictBefore(index int) bool {
	for i := 0; i < index; i++ {
		if sameChord(m.entries[i].Chord, m.entries[index].Chord) {
			return true
		}
	}
	return false
}
