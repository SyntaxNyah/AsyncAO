package uikit

import (
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// inputKeyNameCap bounds the per-Input key-name cache; SDL names are reused on the frame path.
const inputKeyNameCap = 64

type inputKeyName struct {
	code sdl.Keycode
	name string
}

type keySnapshot struct {
	chord Chord
	code  sdl.Keycode
	mod   uint16
	valid bool
}

// Chord returns this frame's dispatchable chord without consuming it.
func (in *Input) Chord() (Chord, bool) {
	if !in.chord.valid {
		return Chord{}, false
	}
	return in.chord.chord, true
}

// TakeChord returns and consumes this frame's dispatchable chord and its plain-key representation.
func (in *Input) TakeChord() (Chord, bool) {
	snapshot := in.chord
	if !snapshot.valid {
		return Chord{}, false
	}
	in.consumeSnapshot(snapshot)
	return snapshot.chord, true
}

func (in *Input) setChord() {
	in.chord = in.captureChord
}

func (in *Input) setKey(code sdl.Keycode) {
	in.keyPressed = code
	in.chord = in.captureChord
	// The field consumes navigation during its draw, after App dispatch. Keep the key for that draw, but do not
	// expose the same press as a hotkey chord. Up/down belong only to a multiline field.
	if in.focus.focusID != NoWidget && in.fieldOwnsNavigationKey(code) {
		in.chord = keySnapshot{}
	}
}

func (in *Input) fieldOwnsNavigationKey(code sdl.Keycode) bool {
	switch code {
	case sdl.K_LEFT, sdl.K_RIGHT, sdl.K_HOME, sdl.K_END, sdl.K_DELETE:
		return true
	case sdl.K_UP, sdl.K_DOWN:
		return in.focus.fields != nil && in.focus.fields.taCaretField == in.focus.focusID
	default:
		return false
	}
}

func (in *Input) makeKeySnapshot(code sdl.Keycode, mod uint16) keySnapshot {
	snapshot := keySnapshot{code: code, mod: mod}
	if code == sdl.K_UNKNOWN || mod&sdl.KMOD_CTRL != 0 && mod&sdl.KMOD_ALT != 0 {
		return snapshot
	}
	name := in.keyName(code)
	if name == "" || isModifierKeyName(name) {
		return snapshot
	}
	snapshot.chord = Chord{
		Key:   name,
		Ctrl:  mod&sdl.KMOD_CTRL != 0,
		Shift: mod&sdl.KMOD_SHIFT != 0,
		Alt:   mod&sdl.KMOD_ALT != 0,
	}
	snapshot.valid = snapshot.chord.Valid()
	return snapshot
}

func (in *Input) keyName(code sdl.Keycode) string {
	for i := 0; i < in.keyNameN; i++ {
		if in.keyNames[i].code == code {
			return in.keyNames[i].name
		}
	}
	name := sdl.GetKeyName(code)
	if in.keyNameN < inputKeyNameCap {
		in.keyNames[in.keyNameN] = inputKeyName{code: code, name: name}
		in.keyNameN++
	}
	return name
}

func isModifierKeyName(name string) bool {
	switch {
	case strings.EqualFold(name, "Left Ctrl"), strings.EqualFold(name, "Right Ctrl"),
		strings.EqualFold(name, "Left Shift"), strings.EqualFold(name, "Right Shift"),
		strings.EqualFold(name, "Left Alt"), strings.EqualFold(name, "Right Alt"),
		strings.EqualFold(name, "Ctrl"), strings.EqualFold(name, "Shift"), strings.EqualFold(name, "Alt"):
		return true
	default:
		return false
	}
}

func sameKeySnapshot(a, b keySnapshot) bool { return a.code == b.code && a.mod == b.mod }

func (in *Input) consumeSnapshot(snapshot keySnapshot) {
	if sameKeySnapshot(in.chord, snapshot) {
		in.chord = keySnapshot{}
	}
	if sameKeySnapshot(in.captureChord, snapshot) {
		in.captureChord = keySnapshot{}
	}
	if snapshot.valid {
		in.consumeKey(snapshot.code, snapshot.mod)
	}
}

func (in *Input) takeCode(code sdl.Keycode, ctrl bool) {
	if in.chord.code == code && (in.chord.mod&sdl.KMOD_CTRL != 0) == ctrl {
		in.consumeSnapshot(in.chord)
	}
	if in.captureChord.code == code && (in.captureChord.mod&sdl.KMOD_CTRL != 0) == ctrl {
		in.consumeSnapshot(in.captureChord)
	}
}

func (in *Input) consumeKey(code sdl.Keycode, mod uint16) {
	ctrl := mod&sdl.KMOD_CTRL != 0
	if !ctrl && in.keyPressed == code {
		in.keyPressed = 0
	}
	switch code {
	case sdl.K_BACKSPACE:
		if ctrl {
			in.wordBack = false
		} else {
			in.backspace = false
		}
	case sdl.K_DELETE:
		if ctrl {
			in.wordFwdDel = false
		}
	case sdl.K_LEFT:
		if ctrl {
			in.wordLeft = false
		}
	case sdl.K_RIGHT:
		if ctrl {
			in.wordRight = false
		}
	case sdl.K_RETURN, sdl.K_KP_ENTER:
		in.enter = false
	case sdl.K_TAB:
		in.tabPressed = false
	case sdl.K_ESCAPE:
		in.escPressed = false
	case sdl.K_F11:
		in.fullscreenReq = false
	case sdl.K_v:
		if ctrl {
			in.pasted, in.pastedRaw = "", ""
		}
	case sdl.K_c:
		if ctrl {
			in.copyReq = false
		}
	case sdl.K_x:
		if ctrl {
			in.cutReq = false
		}
	case sdl.K_a:
		if ctrl {
			in.selectAll = false
		}
	case sdl.K_z, sdl.K_y:
		if ctrl {
			in.undoReq, in.redoReq = false, false
		}
	}
}
