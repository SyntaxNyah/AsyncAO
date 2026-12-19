package uikit

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// TestCenteredWindowPosTargetsTheGivenDisplay pins the SDL magic value the
// recentring fix depends on. SDL_SetWindowPosition reads the target display out
// of the LOW 16 BITS of the position (SDL 2.32.10 src/video/SDL_video.c:
// `int displayIndex = (x & 0xFFFF);`), and SDL_video.h defines the bare
// SDL_WINDOWPOS_CENTERED as SDL_WINDOWPOS_CENTERED_DISPLAY(0). So "centered"
// literally means "on the primary monitor" unless the index is encoded — which
// is the bug: Window.DisplayUsable clamps the size against the display the window
// is ON, and the old recenter then dropped it on display 0 anyway.
func TestCenteredWindowPosTargetsTheGivenDisplay(t *testing.T) {
	if got := CenteredWindowPos(0); got != int32(sdl.WINDOWPOS_CENTERED) {
		t.Errorf("CenteredWindowPos(0) = %#x, want the bare sdl.WINDOWPOS_CENTERED %#x", got, int32(sdl.WINDOWPOS_CENTERED))
	}
	for _, di := range []int{1, 2, 7} {
		got := CenteredWindowPos(di)
		if uint32(got)&0xFFFF0000 != uint32(sdl.WINDOWPOS_CENTERED_MASK) {
			t.Errorf("CenteredWindowPos(%d) = %#x, lost the CENTERED mask", di, got)
		}
		if uint32(got)&0xFFFF != uint32(di) {
			t.Errorf("CenteredWindowPos(%d) = %#x, encodes display %d", di, got, uint32(got)&0xFFFF)
		}
		if got == int32(sdl.WINDOWPOS_CENTERED) {
			t.Errorf("CenteredWindowPos(%d) collapsed onto display 0 — the bug this fixes", di)
		}
	}
	// A negative index can only come from a failed SDL query; it must degrade to
	// the primary display, never produce a corrupt position word.
	if got := CenteredWindowPos(-1); got != int32(sdl.WINDOWPOS_CENTERED) {
		t.Errorf("CenteredWindowPos(-1) = %#x, want the primary-display value %#x", got, int32(sdl.WINDOWPOS_CENTERED))
	}
	// The guard has to be two-sided. SDL_WINDOWPOS_CENTERED_DISPLAY(X) ORs X in
	// WITHOUT masking it, and SDL reads the display back out of the low 16 bits
	// only, so an index that overflows that field corrupts the 0x2FFF0000 mask
	// itself: the value stops reading as "centered" and SDL places the window at a
	// garbage absolute position off every monitor. This function is EXPORTED and
	// called from cmd/asyncao, so its input is not confined to SDL's own bounded
	// GetDisplayIndex.
	for _, di := range []int{sdlWindowPosDisplayMax + 1, 0x20000, 1 << 30} {
		got := CenteredWindowPos(di)
		if uint32(got)&0xFFFF0000 != uint32(sdl.WINDOWPOS_CENTERED_MASK) {
			t.Errorf("CenteredWindowPos(%#x) = %#x, corrupted the CENTERED mask", di, got)
		}
		if got != int32(sdl.WINDOWPOS_CENTERED) {
			t.Errorf("CenteredWindowPos(%#x) = %#x, want the primary-display fallback %#x", di, got, int32(sdl.WINDOWPOS_CENTERED))
		}
	}
	// The last encodable index must still encode: the clamp is at the field's
	// edge, not one short of it.
	if got := CenteredWindowPos(sdlWindowPosDisplayMax); uint32(got)&0xFFFF != uint32(sdlWindowPosDisplayMax) {
		t.Errorf("CenteredWindowPos(%#x) = %#x, dropped the largest encodable index", sdlWindowPosDisplayMax, got)
	}
}
