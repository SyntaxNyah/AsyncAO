package uikit

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// TestFontRequestsWakeAnIdleScreen: a label asks for the fallback faces while it draws, after this frame's font polls
// have run, so the request must wake the loop for the next frame to start the load.
func TestFontRequestsWakeAnIdleScreen(t *testing.T) {
	t.Setenv("SDL_VIDEODRIVER", "dummy")
	if err := sdl.Init(sdl.INIT_VIDEO | sdl.INIT_EVENTS); err != nil {
		t.Skipf("SDL unavailable: %v", err)
	}
	defer sdl.Quit()
	EnsureWakeEvent()
	drainWake := func() bool {
		woke := false
		for ev := sdl.PollEvent(); ev != nil; ev = sdl.PollEvent() {
			if IsWakeEvent(ev) {
				woke = true
			}
		}
		return woke
	}
	drainWake()

	c := NewBareCtx(nil, nil)
	c.Fonts.NoteScript("★ Saved")
	if !drainWake() {
		t.Error("a label asking for the fallback faces did not wake the loop")
	}
	c.Fonts.NoteScript("「Edgeworth」") // the broad request is already raised; this one is the CJK tier
	if !drainWake() {
		t.Error("a label asking for the CJK faces did not wake the loop")
	}
	c.Fonts.noteUncovered('ⵜ')
	if !drainWake() {
		t.Error("a rune queued for the font database did not wake the loop")
	}
}
