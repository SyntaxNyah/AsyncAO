package ui

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// Torn-off tabs open in table order, and a click brings one to the front.
func TestBringTornToFront(t *testing.T) {
	prefs, err := config.New(filepath.Join(t.TempDir(), config.PrefsFileName))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = prefs.Close() })

	a := newTestApp(t, bareTestApp, &App{d: Deps{Prefs: prefs}, ctx: uikit.NewBareCtx(nil, nil)})
	a.activeState().sess, a.activeState().room = &courtroom.Session{}, &courtroom.Courtroom{} // torn tabs need a live courtroom
	a.classicOv = map[string][4]float64{}
	a.tearOffTab(logTabMusic, 1000, 800)
	a.tearOffTab(logTabPlayers, 1000, 800)
	a.classicOv["tab:music"] = [4]float64{0.1, 0.1, 0.2, 0.2}
	a.classicOv["tab:players"] = [4]float64{0.2, 0.1, 0.2, 0.2}
	const music, players = 0, 2 // tornTabTable indices
	a.findMouseOwner(1000, 800)
	if want := []floatID{{floatTornTab, music}, {floatTornTab, players}}; !slices.Equal(floatingIDs(a), want) {
		t.Fatalf("order = %v, want %v", floatingIDs(a), want)
	}

	click(a.ctx)
	pointAt(a.ctx, 120, 120) // inside Music, left of Players
	a.findMouseOwner(1000, 800)
	order := floatingIDs(a)
	if got := order[len(order)-1]; got.item != music {
		t.Errorf("after clicking Music the front tab is %d, want %d", got.item, music)
	}
}

func floatingIDs(a *App) []floatID {
	var ids []floatID
	floating := a.ctx.Layers.Floating()
	for {
		widget, _, ok := floating.Next()
		if !ok {
			return ids
		}
		if id, known := a.floatIDForWidget(widget); known {
			ids = append(ids, id)
		}
	}
}
