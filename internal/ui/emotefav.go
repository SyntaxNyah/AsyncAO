package ui

import (
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// Emote favourites: star the emotes you use and optionally filter the grid to them. Keyed per character by the emote's
// index in its list, since labels and talking sprites duplicate within a character (Apollo has three "normal" emotes
// sharing one anim) and a name key would merge distinct emotes. See config.ToggleEmoteFav.
//
// A click rebuilds emoteFavSet (O(1) membership) and emoteVisible once; every steady-state frame is a single guard-key
// compare, reusing the backing arrays.

const emoteFavStarPx = 15 // star badge size in an emote cell's top-right corner

// refreshEmoteView rebuilds the favourite set and visible-index list for the active character only when the guard key
// changed (character, favs-only toggle, emote count, favourite edit). It is idempotent, so every consumer (both grids,
// number keys, random) can call it without depending on call order.
func (a *App) refreshEmoteView() {
	char := a.activeCharName()
	favOnly := a.d.Prefs.Load().EmoteFavOnly
	if a.activeScreen().emoteVisible != nil && a.activeScreen().emoteViewChar == char && a.activeScreen().emoteViewFavOnly == favOnly &&
		a.activeScreen().emoteViewLen == len(a.activeScreen().emotes) && a.activeScreen().emoteViewRev == a.activeScreen().emoteFavRev {
		return // nothing that affects the view changed
	}
	a.activeScreen().emoteViewChar, a.activeScreen().emoteViewFavOnly = char, favOnly
	a.activeScreen().emoteViewLen, a.activeScreen().emoteViewRev = len(a.activeScreen().emotes), a.activeScreen().emoteFavRev

	if a.activeScreen().emoteFavSet == nil {
		a.activeScreen().emoteFavSet = make(map[int]struct{}, 16)
	} else {
		clear(a.activeScreen().emoteFavSet)
	}
	for _, idx := range a.d.Prefs.Load().EmoteFavsFor(char) {
		a.activeScreen().emoteFavSet[idx] = struct{}{}
	}

	// favBoxList is always the favourites in emote order (the floating box reads it regardless of the grid filter);
	// built here so it and the box stay allocation-free.
	a.activeScreen().favBoxList = a.activeScreen().favBoxList[:0]
	for i := range a.activeScreen().emotes {
		if _, ok := a.activeScreen().emoteFavSet[i]; ok {
			a.activeScreen().favBoxList = append(a.activeScreen().favBoxList, i)
		}
	}

	a.activeScreen().emoteVisible = a.activeScreen().emoteVisible[:0]
	if favOnly {
		a.activeScreen().emoteVisible = append(a.activeScreen().emoteVisible, a.activeScreen().favBoxList...) // favs-only == the fav list
	} else {
		for i := range a.activeScreen().emotes {
			a.activeScreen().emoteVisible = append(a.activeScreen().emoteVisible, i)
		}
	}
}

// toggleEmoteFav flips emote index realIdx's favourite for the active character
// and invalidates the cached view so the next refresh rebuilds it.
func (a *App) toggleEmoteFav(realIdx int) {
	a.d.Prefs.ToggleEmoteFav(a.activeCharName(), realIdx)
	a.activeScreen().emoteFavRev++
}

// emoteFavStarRect returns the badge's rect when favourites are enabled. Callers use it to give the badge first refusal
// of a press before the cell's act-on-press button asks for the same pointer.
func (a *App) emoteFavStarRect(cell sdl.Rect) (sdl.Rect, bool) {
	if !a.d.Prefs.Load().EmoteFavStars {
		return sdl.Rect{}, false
	}
	return sdl.Rect{X: cell.X + cell.W - emoteFavStarPx, Y: cell.Y, W: emoteFavStarPx, H: emoteFavStarPx}, true
}

// drawEmoteFavStar draws the favourite badge after the cell and reports whether its release toggled the favourite.
func (a *App) drawEmoteFavStar(id uikit.WidgetID, cell, sr sdl.Rect, realIdx int) bool {
	c := a.ctx
	_, fav := a.activeScreen().emoteFavSet[realIdx]
	col := uikit.ColTextDim
	if fav {
		col = uikit.ColStar
	}
	if fav || c.Input.Hovering(cell) {
		c.Draw.Fill(sr, uikit.ColPanelHi) // backing for contrast only when it matters
	}
	c.Text.IconLabel(sr, "★", col)
	if c.Input.Pressable(id.With("sr"), sr, uikit.PressOpts{}).Clicked {
		a.toggleEmoteFav(realIdx)
		return true
	}
	return false
}

// drawEmoteFavToggle draws the favourites-only filter button at btn and flips the persisted pref, invalidating the
// view. Shared by both emote grids; highlighted while on.
func (a *App) drawEmoteFavToggle(btn sdl.Rect) {
	if !a.d.Prefs.Load().EmoteFavStars {
		return // feature off: no "★ Favs" filter button either
	}
	c := a.ctx
	on := a.d.Prefs.Load().EmoteFavOnly
	if on { // accent ring so it's clearly engaged
		c.Draw.Fill(sdl.Rect{X: btn.X - 2, Y: btn.Y - 2, W: btn.W + 4, H: btn.H + 4}, uikit.ColStar)
	}
	if c.Widgets.Button(uikit.ID("App.drawEmoteFavToggle/★ Favs"), btn, "★ Favs") {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				EmoteFavOnly =

				!on

		})

		a.activeScreen().emoteFavRev++ // force the visible list to rebuild for the new filter state
	}
	c.Tips.Tooltip(btn, "Show only your favourite emotes — click the ★ on an emote to add it")
}
