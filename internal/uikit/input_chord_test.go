package uikit

import (
	"strings"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

const chordAllocRuns = 100

func sendChordKey(c *Ctx, key sdl.Keycode, mod uint16) {
	c.Input.HandleEvent(&sdl.KeyboardEvent{Type: sdl.KEYDOWN, State: 1, Keysym: sdl.Keysym{Sym: key, Mod: mod}})
}

func TestInputChordIsReportedOnce(t *testing.T) {
	c := NewBareCtx(nil, nil)
	c.Frame.Begin(0)
	sendChordKey(c, sdl.K_z, sdl.KMOD_CTRL|sdl.KMOD_SHIFT)
	chord, ok := c.Input.Chord()
	if !ok || !strings.EqualFold(chord.Key, "z") || !chord.Ctrl || !chord.Shift || chord.Alt {
		t.Fatalf("Chord = %+v, %v; want Ctrl+Shift+Z", chord, ok)
	}
	if _, ok := c.Input.TakeChord(); !ok {
		t.Fatal("TakeChord did not return the pending chord")
	}
	if _, ok := c.Input.TakeChord(); ok {
		t.Fatal("TakeChord returned the same chord twice")
	}
}

func TestInputChordKeepsEventModifiersAndAlt(t *testing.T) {
	c := NewBareCtx(nil, nil)
	c.Frame.Begin(0)
	sendChordKey(c, sdl.K_m, sdl.KMOD_ALT)
	chord, ok := c.Input.TakeChord()
	if !ok || !strings.EqualFold(chord.Key, "m") || !chord.Alt || chord.Ctrl || chord.Shift {
		t.Fatalf("Alt chord = %+v, %v; want Alt+M", chord, ok)
	}
	if c.Input.Key() != 0 {
		t.Fatal("TakeChord left the legacy plain key pending")
	}

	c.Frame.Begin(0)
	sendChordKey(c, sdl.K_m, sdl.KMOD_CTRL|sdl.KMOD_ALT)
	if chord, ok := c.Input.Chord(); ok {
		t.Fatalf("AltGr produced a dispatchable chord: %+v", chord)
	}
}

func TestInputChordFrameBeginClearsSnapshot(t *testing.T) {
	c := NewBareCtx(nil, nil)
	c.Frame.Begin(0)
	sendChordKey(c, sdl.K_F2, sdl.KMOD_CTRL)
	c.Frame.Begin(0)
	if chord, ok := c.Input.Chord(); ok {
		t.Fatalf("chord survived Frame.Begin: %+v", chord)
	}
}

func TestInputChordFramePathDoesNotAllocate(t *testing.T) {
	c := NewBareCtx(nil, nil)
	event := &sdl.KeyboardEvent{Type: sdl.KEYDOWN, State: 1, Keysym: sdl.Keysym{Sym: sdl.K_a, Mod: sdl.KMOD_CTRL}}
	c.Input.HandleEvent(event)
	_, _ = c.Input.TakeChord() // warm the key-name cache before measuring
	if n := testing.AllocsPerRun(chordAllocRuns, func() {
		c.Input.HandleEvent(event)
		_, _ = c.Input.TakeChord()
	}); n != 0 {
		t.Fatalf("chord frame path allocated %v times per run, want 0", n)
	}
}
