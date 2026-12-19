package ui

import (
	"path/filepath"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// TestDisableAltEmoteRowGatesNumberRow pins the kill-switch: with the pref on, a
// valid Alt+1 press over a laid-out grid must NOT select an emote. The selection
// path refocuses the IC input (selectEmote → FocusField), so a still-empty
// focusNext proves handleEmoteKeys returned before doing anything.
func TestDisableAltEmoteRowGatesNumberRow(t *testing.T) {
	prefs, err := config.New(filepath.Join(t.TempDir(), config.PrefsFileName))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = prefs.Close() })

	a := newTestApp(t, bareTestApp, &App{d: Deps{Prefs: prefs}, ctx: &Ctx{}})
	a.activeScreen().emotePerPage = 9
	a.activeScreen().emotes = []courtroom.Emote{{Comment: "normal"}}
	a.activeScreen().emoteVisible = []int{0}
	a.ctx.keyPressed, a.ctx.altHeld = sdl.K_1, true

	prefs.Update(func(
		sn *config.
			Settings) {

		sn.
			DisableAltEmoteRow =

			true

	})
	a.handleEmoteKeys()

	if a.ctx.focusNext != "" {
		t.Errorf("a disabled number row still picked an emote: focusNext = %q", a.ctx.focusNext)
	}
	if a.draftRef().EmoteIdx != 0 {
		t.Errorf("a disabled number row changed the selection to %d", a.draftRef().EmoteIdx)
	}
}
