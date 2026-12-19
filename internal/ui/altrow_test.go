package ui

import (
	"path/filepath"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// TestDisableAltEmoteRowGatesNumberRow pins the kill-switch: with the pref on, a
// valid Alt+1 press over a laid-out grid must NOT select an emote. The selection
// path refocuses the IC input (selectEmote → Focus.Request), so a still-empty
// A queued focus request proves handleEmoteKeys returned before doing anything.
func TestDisableAltEmoteRowGatesNumberRow(t *testing.T) {
	prefs, err := config.New(filepath.Join(t.TempDir(), config.PrefsFileName))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = prefs.Close() })

	a := newTestApp(t, bareTestApp, &App{d: Deps{Prefs: prefs}, ctx: uikit.NewBareCtx(nil, nil)})
	a.activeScreen().emotePerPage = 9
	a.activeScreen().emotes = []courtroom.Emote{{Comment: "normal"}}
	a.activeScreen().emoteVisible = []int{0}
	keyDown(a.ctx, sdl.K_1, sdl.KMOD_ALT)

	prefs.Update(func(
		sn *config.
			Settings) {

		sn.
			DisableAltEmoteRow =

			true

	})
	a.handleEmoteKeys()

	if next := pendingFocus(a.ctx); next != uikit.NoWidget {
		t.Errorf("a disabled number row still picked an emote: focus queued for %d", next)
	}
	if a.draftRef().EmoteIdx != 0 {
		t.Errorf("a disabled number row changed the selection to %d", a.draftRef().EmoteIdx)
	}
}
