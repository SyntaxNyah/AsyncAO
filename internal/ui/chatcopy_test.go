package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/scene"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

func TestChatSelectionCopiesThroughTheSharedClipboardPath(t *testing.T) {
	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		t.Skipf("SDL unavailable: %v", err)
	}
	t.Cleanup(sdl.Quit)
	a := newTestApp(t, fullTestApp, nil)
	sc := &scene.Scene{MessageText: "the whole message", MessageStyles: []scene.StyleRun{{Len: len("the whole message"), Color: courtroom.ColorDefault}}}
	a.chatSelActive = true
	keyDown(a.ctx, sdl.K_c, sdl.KMOD_CTRL)
	a.handleChatSelect(sdl.Rect{W: 100, H: 100}, 0, sc)
	if got, _ := sdl.GetClipboardText(); got != sc.MessageText {
		t.Errorf("clipboard = %q, want the selected message", got)
	}
}
