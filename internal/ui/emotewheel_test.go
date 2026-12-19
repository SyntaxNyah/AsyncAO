package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
)

const (
	wheelTestCols         = 2
	wheelTestRows         = 2
	wheelTestEmoteCount   = 12
	wheelTestPageSize     = wheelTestCols * wheelTestRows
	wheelTestLastRow      = wheelTestEmoteCount/wheelTestCols - wheelTestRows
	wheelTestSingleRow    = 1
	wheelTestDown         = int32(-1)
	wheelTestUp           = int32(1)
	wheelTestFirstEmote   = 0
	wheelTestSecondEmote  = 1
	wheelTestLastEmote    = wheelTestEmoteCount - 1
	wheelTestPageLastSlot = wheelTestPageSize - 1
	wheelTestNextPageSlot = wheelTestPageSize
	wheelTestFavA         = 1
	wheelTestFavB         = 4
	wheelTestFavC         = 7
	wheelTestFavD         = 10
)

func newEmoteWheelTestApp(t *testing.T) *App {
	t.Helper()
	a := newTestApp(t, fullTestApp, nil)
	mount := t.TempDir()
	addAssets(t, a, assets.NewLocalFetcher([]string{mount}), mount)
	a.installAssetOrigin(assets.LocalOriginFor([]string{mount}))
	a.draftRef().Iniswap = "TestChar"
	a.draftRef().EmoteIdx = wheelTestFirstEmote
	a.activeScreen().emotes = make([]courtroom.Emote, wheelTestEmoteCount)
	for i := range a.activeScreen().emotes {
		a.activeScreen().emotes[i].Anim = "normal"
	}
	a.refreshEmoteView()
	a.setEmoteGridMetrics(wheelTestCols, wheelTestRows, wheelTestEmoteCount)
	return a
}

func filterEmoteWheelTestApp(a *App) {
	for _, idx := range [...]int{wheelTestFavA, wheelTestFavB, wheelTestFavC, wheelTestFavD} {
		a.toggleEmoteFav(idx)
	}
	a.d.Prefs.Update(func(sn *config.Settings) { sn.EmoteFavOnly = true })
	a.refreshEmoteView()
	a.setEmoteGridMetrics(wheelTestCols, wheelTestSingleRow, len(a.activeScreen().emoteVisible))
}

func TestWheelEmoteSelectsNextAndPrevious(t *testing.T) {
	a := newEmoteWheelTestApp(t)
	a.wheelEmote(wheelTestDown)
	if got := a.draftRef().EmoteIdx; got != wheelTestSecondEmote {
		t.Fatalf("wheel down selected %d, want %d", got, wheelTestSecondEmote)
	}
	a.wheelEmote(wheelTestUp)
	if got := a.draftRef().EmoteIdx; got != wheelTestFirstEmote {
		t.Fatalf("wheel up selected %d, want %d", got, wheelTestFirstEmote)
	}
}

func TestWheelEmoteClampsAtBothEnds(t *testing.T) {
	a := newEmoteWheelTestApp(t)
	a.wheelEmote(wheelTestUp)
	if got := a.draftRef().EmoteIdx; got != wheelTestFirstEmote {
		t.Errorf("wheel up past the first emote selected %d, want %d", got, wheelTestFirstEmote)
	}
	if got := a.activeScreen().emoteRow; got != 0 {
		t.Errorf("wheel up at the first emote moved to row %d, want 0", got)
	}

	a.draftRef().EmoteIdx = wheelTestLastEmote
	a.activeScreen().emoteRow = wheelTestLastRow
	a.wheelEmote(wheelTestDown)
	if got := a.draftRef().EmoteIdx; got != wheelTestLastEmote {
		t.Errorf("wheel down past the last emote selected %d, want %d", got, wheelTestLastEmote)
	}
	if got := a.activeScreen().emoteRow; got != wheelTestLastRow {
		t.Errorf("wheel down at the last emote moved to row %d, want %d", got, wheelTestLastRow)
	}
}

func TestWheelEmoteTurnsOnePageAtPageEdges(t *testing.T) {
	a := newEmoteWheelTestApp(t)
	a.draftRef().EmoteIdx = wheelTestPageLastSlot
	a.wheelEmote(wheelTestDown)
	if got := a.draftRef().EmoteIdx; got != wheelTestNextPageSlot {
		t.Fatalf("wheel down past the page selected %d, want %d", got, wheelTestNextPageSlot)
	}
	if got := a.activeScreen().emoteRow; got != wheelTestRows {
		t.Errorf("wheel down past the page moved to row %d, want one page at row %d", got, wheelTestRows)
	}

	a.wheelEmote(wheelTestUp)
	if got := a.draftRef().EmoteIdx; got != wheelTestPageLastSlot {
		t.Errorf("wheel up across the page boundary selected %d, want %d", got, wheelTestPageLastSlot)
	}
	if got := a.activeScreen().emoteRow; got != 0 {
		t.Errorf("wheel up across the page boundary moved to row %d, want 0", got)
	}
}

func TestWheelEmoteKeepsPageInsidePage(t *testing.T) {
	a := newEmoteWheelTestApp(t)
	a.draftRef().EmoteIdx = wheelTestSecondEmote
	row := a.activeScreen().emoteRow
	a.wheelEmote(wheelTestDown)
	if got := a.draftRef().EmoteIdx; got != wheelTestPageLastSlot-1 {
		t.Errorf("wheel down inside the page selected %d, want %d", got, wheelTestPageLastSlot-1)
	}
	if got := a.activeScreen().emoteRow; got != row {
		t.Errorf("wheel down inside the page moved to row %d, want %d", got, row)
	}
}

func TestWheelEmoteUsesFilteredVisibleList(t *testing.T) {
	a := newEmoteWheelTestApp(t)
	filterEmoteWheelTestApp(a)
	a.draftRef().EmoteIdx = wheelTestFavA
	a.wheelEmote(wheelTestDown)
	if got := a.draftRef().EmoteIdx; got != wheelTestFavB {
		t.Fatalf("filtered wheel down selected %d, want next visible emote %d", got, wheelTestFavB)
	}
	a.wheelEmote(wheelTestDown)
	if got := a.draftRef().EmoteIdx; got != wheelTestFavC {
		t.Errorf("second filtered wheel down selected %d, want %d", got, wheelTestFavC)
	}
	if got := a.activeScreen().emoteRow; got != wheelTestSingleRow {
		t.Errorf("filtered page turn moved to row %d, want %d", got, wheelTestSingleRow)
	}
	a.wheelEmote(wheelTestDown)
	if got := a.draftRef().EmoteIdx; got != wheelTestFavD {
		t.Errorf("third filtered wheel down selected %d, want %d", got, wheelTestFavD)
	}
	a.wheelEmote(wheelTestDown)
	if got := a.draftRef().EmoteIdx; got != wheelTestFavD {
		t.Errorf("filtered wheel down past the end selected %d, want %d", got, wheelTestFavD)
	}
	a.wheelEmote(wheelTestUp)
	if got := a.draftRef().EmoteIdx; got != wheelTestFavC {
		t.Errorf("filtered wheel up selected %d, want previous visible emote %d", got, wheelTestFavC)
	}
}

func TestWheelEmoteStartsAtFilteredEndpoints(t *testing.T) {
	a := newEmoteWheelTestApp(t)
	filterEmoteWheelTestApp(a)
	a.draftRef().EmoteIdx = wheelTestFirstEmote // not a favourite, so absent from the visible list
	a.wheelEmote(wheelTestDown)
	if got := a.draftRef().EmoteIdx; got != wheelTestFavA {
		t.Errorf("first filtered wheel down selected %d, want first visible emote %d", got, wheelTestFavA)
	}

	a.draftRef().EmoteIdx = wheelTestFirstEmote
	a.activeScreen().emoteRow = 0
	a.wheelEmote(wheelTestUp)
	if got := a.draftRef().EmoteIdx; got != wheelTestFavD {
		t.Errorf("first filtered wheel up selected %d, want last visible emote %d", got, wheelTestFavD)
	}
	if got := a.activeScreen().emoteRow; got != wheelTestSingleRow {
		t.Errorf("filtered endpoint reveal moved to row %d, want %d", got, wheelTestSingleRow)
	}
}

func TestWheelEventOverEmoteGridSelectsWithoutOverflow(t *testing.T) {
	a, draw, first, _ := stageEmotePressApp(t)
	if a.emoteGridScrolls() {
		t.Fatal("fixture must fit on one page so the wheel cannot rely on overflow scrolling")
	}
	a.ctx.Frame.Begin(frameHarnessDt)
	pointAt(a.ctx, first.X+first.W/2, first.Y+first.H/2)
	wheelBy(a.ctx, wheelTestDown)
	draw()
	if got := a.draftRef().EmoteIdx; got != wheelTestSecondEmote {
		t.Fatalf("real wheel down over the grid selected %d, want %d", got, wheelTestSecondEmote)
	}

	a.ctx.Frame.Begin(frameHarnessDt)
	pointAt(a.ctx, first.X+first.W/2, first.Y+first.H/2)
	wheelBy(a.ctx, wheelTestUp)
	draw()
	if got := a.draftRef().EmoteIdx; got != wheelTestFirstEmote {
		t.Errorf("real wheel up over the grid selected %d, want %d", got, wheelTestFirstEmote)
	}
}
