package ui

import (
	"path/filepath"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// TestClampEmoteSel pins the per-tab emote-selection survival (the "emote
// resets to the first one on tab switch" fix): a still-valid index is preserved
// across a reactivation reload, while an out-of-range index (a shorter list)
// snaps back to the first emote on page 0, carrying the page with it.
func stageEmotePressApp(t *testing.T) (*App, func(), sdl.Rect, sdl.Rect) {
	t.Helper()
	a, cleanup := stageSettledCourtroom(t)
	t.Cleanup(cleanup)
	local := wireEmptyPackManager(t, a)
	a.installAssetOrigin(local.BaseURL())
	a.draftRef().Iniswap = "Apollo"
	a.draftRef().EmoteIdx = 0
	a.activeScreen().emotes = []courtroom.Emote{{Anim: "normal", Comment: "Normal"}, {Anim: "sad", Comment: "Sad"}}
	a.d.Prefs.Update(func(sn *config.Settings) { sn.EmoteButtonImages = false })
	a.refreshEmoteView()
	grid := sdl.Rect{W: 400, H: 200}
	gap := int32(a.d.Prefs.EmoteGridGap())
	first := sdl.Rect{X: grid.X, Y: grid.Y, W: emoteTextCellW, H: btnH}
	second := sdl.Rect{X: grid.X + emoteTextCellW + gap, Y: grid.Y, W: emoteTextCellW, H: btnH}
	draw := func() {
		a.ctx.Frame.BeginDraw()
		a.drawEmoteRow(grid, grid)
	}
	a.ctx.Frame.Begin(0)
	draw()
	return a, draw, first, second
}

func TestEmoteButtonActsOnPressNotSlowRelease(t *testing.T) {
	a, draw, first, second := stageEmotePressApp(t)
	a.ctx.Frame.Begin(0)
	pressAt(a.ctx, second.X+second.W/2, second.Y+second.H/2)
	draw()
	if got := a.draftRef().EmoteIdx; got != 1 {
		t.Fatalf("press selected emote %d, want 1", got)
	}

	// Moving onto the first emote before a slow release must not change the press-time pick.
	a.ctx.Frame.Begin(0)
	releaseAt(a.ctx, first.X+first.W/2, first.Y+first.H/2)
	draw()
	if got := a.draftRef().EmoteIdx; got != 1 {
		t.Fatalf("slow release changed the pick to emote %d", got)
	}
}

func TestEmoteFavStarWinsCellPress(t *testing.T) {
	a, draw, _, second := stageEmotePressApp(t)
	a.d.Prefs.Update(func(sn *config.Settings) { sn.EmoteFavStars = true })
	a.refreshEmoteView()
	star, ok := a.emoteFavStarRect(second)
	if !ok {
		t.Fatal("the fixture did not enable the favourite star")
	}
	x, y := star.X+star.W/2, star.Y+star.H/2
	a.ctx.Frame.Begin(0)
	pressAt(a.ctx, x, y)
	draw()
	if got := a.draftRef().EmoteIdx; got != 0 {
		t.Fatalf("pressing the star selected emote %d", got)
	}
	a.ctx.Frame.Begin(0)
	releaseAt(a.ctx, x, y)
	draw()
	if got := a.draftRef().EmoteIdx; got != 0 {
		t.Fatalf("releasing the star selected emote %d", got)
	}
	if favs := a.d.Prefs.Load().EmoteFavsFor("Apollo"); len(favs) != 1 || favs[0] != 1 {
		t.Fatalf("star release saved favourites %v, want [1]", favs)
	}
}

func TestClampEmoteSel(t *testing.T) {
	// Same-length reload: a valid selection is kept (the tab-switch case).
	if idx, page := clampEmoteSel(5, 2, 6); idx != 5 || page != 2 {
		t.Errorf("clampEmoteSel(5,2,6) = (%d,%d), want (5,2)", idx, page)
	}
	// Shorter list: an out-of-range index resets index AND page together.
	if idx, page := clampEmoteSel(5, 2, 3); idx != 0 || page != 0 {
		t.Errorf("clampEmoteSel(5,2,3) = (%d,%d), want (0,0)", idx, page)
	}
	// Boundary: index == len is out of range (0-based); a negative index
	// (defensive) also snaps to the first emote.
	if idx, _ := clampEmoteSel(3, 0, 3); idx != 0 {
		t.Errorf("clampEmoteSel(3,0,3) idx = %d, want 0 (len is out of range)", idx)
	}
	if idx, _ := clampEmoteSel(-1, 0, 5); idx != 0 {
		t.Errorf("clampEmoteSel(-1,0,5) idx = %d, want 0", idx)
	}
}

// TestRefreshEmoteView pins the favourites view (#77): every emote is visible by
// default, favs-only filters to the starred subset (in order), the fav set gives
// O(1) membership, and a steady-state rebuild allocates nothing (the per-frame
// guard that keeps the emote grid off the alloc budget).
func TestRefreshEmoteView(t *testing.T) {
	prefs, err := config.New(filepath.Join(t.TempDir(), config.PrefsFileName))
	if err != nil {
		t.Fatalf("config.New: %v", err)
	}
	t.Cleanup(func() { _ = prefs.Close() })

	a := newTestApp(t, bareTestApp, &App{d: Deps{Prefs: prefs}})
	a.draftRef().Iniswap = "Apollo" // activeCharName() returns this with no session
	a.activeScreen().emotes = make([]courtroom.Emote, 5)

	// Default (favs-only OFF): every emote visible, in list order.
	a.refreshEmoteView()
	if len(a.activeScreen().emoteVisible) != 5 {
		t.Fatalf("default visible = %d, want 5", len(a.activeScreen().emoteVisible))
	}
	for i, v := range a.activeScreen().emoteVisible {
		if v != i {
			t.Fatalf("visible[%d] = %d, want %d", i, v, i)
		}
	}

	// Favourite emotes 1 and 3 and switch on favs-only: only those two show.
	prefs.ToggleEmoteFav("Apollo", 1)
	prefs.ToggleEmoteFav("Apollo", 3)
	prefs.Update(func(
		sn *config.
			Settings) {

		sn.
			EmoteFavOnly =

			true

	})

	a.activeScreen().emoteFavRev++ // mirror the UI's invalidation when a favourite/filter changes
	a.refreshEmoteView()
	if got := a.activeScreen().emoteVisible; len(got) != 2 || got[0] != 1 || got[1] != 3 {
		t.Fatalf("favs-only visible = %v, want [1 3]", got)
	}
	if got := a.activeScreen().favBoxList; len(got) != 2 || got[0] != 1 || got[1] != 3 {
		t.Fatalf("favBoxList = %v, want [1 3]", got)
	}
	if _, ok := a.activeScreen().emoteFavSet[1]; !ok {
		t.Error("emoteFavSet should contain emote 1")
	}
	if _, ok := a.activeScreen().emoteFavSet[0]; ok {
		t.Error("emoteFavSet should not contain emote 0")
	}

	// Steady state: nothing changed, so the guard short-circuits with no work.
	if n := testing.AllocsPerRun(100, func() { a.refreshEmoteView() }); n != 0 {
		t.Errorf("steady-state refreshEmoteView allocs/op = %v, want 0", n)
	}

	// favBoxList holds the favourites regardless of the grid filter: with
	// favs-only OFF the grid shows everything but the box still shows just [1 3].
	prefs.Update(func(
		sn *config.
			Settings) {

		sn.
			EmoteFavOnly =

			false

	})

	a.activeScreen().emoteFavRev++
	a.refreshEmoteView()
	if len(a.activeScreen().emoteVisible) != 5 {
		t.Fatalf("favs-only off visible = %d, want 5 (all)", len(a.activeScreen().emoteVisible))
	}
	if got := a.activeScreen().favBoxList; len(got) != 2 || got[0] != 1 || got[1] != 3 {
		t.Fatalf("favBoxList with filter off = %v, want [1 3]", got)
	}
}
