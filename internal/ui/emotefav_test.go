package ui

import (
	"path/filepath"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
)

// TestClampEmoteSel pins the per-tab emote-selection survival (the "emote
// resets to the first one on tab switch" fix): a still-valid index is preserved
// across a reactivation reload, while an out-of-range index (a shorter list)
// snaps back to the first emote on page 0, carrying the page with it.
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
