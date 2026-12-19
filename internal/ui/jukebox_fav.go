package ui

// Jukebox favorites: a view spanning every playlist, memoized on the library revision so the draw never re-scans.

import (
	"fmt"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// favRef points at a starred song by (playlist, entry) index into jukeCache.
type favRef struct {
	pl int
	e  int
}

// refreshJukeFavs rebuilds the favorites list and count label from jukeCache when the library revision changed.
func (a *App) refreshJukeFavs() {
	if a.jukeFavRev == a.jukeCacheRev && a.jukeFavs != nil {
		return
	}
	a.jukeFavRev = a.jukeCacheRev
	a.jukeFavs = a.jukeFavs[:0]
	for pl := range a.jukeCache {
		for e := range a.jukeCache[pl].Entries {
			if a.jukeCache[pl].Entries[e].Fav {
				a.jukeFavs = append(a.jukeFavs, favRef{pl: pl, e: e})
			}
		}
	}
	a.jukeFavLbl = fmt.Sprintf("★ Favorites (%d)", len(a.jukeFavs))
}

// drawJukeFavorites is the top-level Favorites view: a back button and a scrollable list of every starred song.
func (a *App) drawJukeFavorites(x, y, wide, bottom int32) {
	c := a.ctx
	if c.Widgets.Button(uikit.ID("App.drawJukeFavorites/‹ Playlists"), sdl.Rect{X: x, Y: y, W: 140, H: btnH}, "‹ Playlists") {
		a.jukeShowFav = false
		a.jukeFavScroll = 0
		return
	}
	c.Text.Label(x+150, y+5, "Your starred songs from every playlist — ★ a song to add it here.", uikit.ColTextDim)
	y += btnH + 10

	lineH := int32(28)
	listTop := y
	listH := bottom - listTop
	if ticks := c.Input.WheelIn(sdl.Rect{X: x, Y: listTop, W: wide, H: listH}); ticks != 0 {
		a.jukeFavScroll -= ticks * uikit.ScrollStepPx
	}
	track := sdl.Rect{X: x + wide - uikit.ScrollBarW, Y: listTop, W: uikit.ScrollBarW, H: listH}
	a.jukeFavScroll = c.Widgets.VScrollbar(uikit.ID("jukefavscroll"), track, a.jukeFavScroll, int32(len(a.jukeFavs))*lineH, listH)
	rowY := listTop - a.jukeFavScroll
	rowW := wide - uikit.ScrollBarW - 6
	for _, ref := range a.jukeFavs {
		if rowY > listTop+listH-lineH {
			break
		}
		if rowY >= listTop-lineH {
			a.drawFavSongRow(uikit.ID("App.drawJukeFavorites/drawFavSongRow"), ref, sdl.Rect{X: x, Y: rowY, W: rowW, H: lineH - 3})
		}
		rowY += lineH
	}
	if len(a.jukeFavs) == 0 {
		c.Text.Label(x, listTop+6, "No favorites yet — open a playlist and click a song's ★.", uikit.ColTextDim)
	}
}

// drawFavSongRow draws one starred song using its own (pl, e), so unstarring hits the right entry.
func (a *App) drawFavSongRow(id uikit.WidgetID, ref favRef, r sdl.Rect) {
	c := a.ctx
	if ref.pl < 0 || ref.pl >= len(a.jukeCache) {
		return
	}
	es := a.jukeCache[ref.pl].Entries
	if ref.e < 0 || ref.e >= len(es) {
		return
	}
	e := es[ref.e]
	c.Draw.Fill(r, uikit.ColPanel)
	isURL := strings.Contains(e.URL, "://")

	bx := r.X + r.W - 60
	if c.Widgets.Button(id.With("Play"), sdl.Rect{X: bx, Y: r.Y, W: 56, H: r.H}, "Play") {
		a.jukePlay(e.URL)
	}
	if isURL {
		bx -= 66
		if c.Widgets.Button(id.With("Share"), sdl.Rect{X: bx, Y: r.Y, W: 62, H: r.H}, "Share") {
			a.jukeShare(e.URL)
		}
		bx -= 56
		if c.Widgets.Button(id.With("Open"), sdl.Rect{X: bx, Y: r.Y, W: 52, H: r.H}, "Open") {
			a.openBrowser(schemeForOpen(e.URL)) // a bare "www." link saved from a log opens with https://
		}
	}
	bx -= 28
	sr := sdl.Rect{X: bx, Y: r.Y, W: 26, H: r.H}
	c.Draw.Fill(sr, uikit.ColPanelHi)
	c.Text.IconLabel(sr, "★", uikit.ColStar)
	c.Tips.Tooltip(sr, "Remove from favorites")
	if c.Input.Pressable(id.With("sr"), sr, uikit.PressOpts{}).Clicked {
		a.juke.SetEntryFav(ref.pl, ref.e, false)
	}

	label := e.Title
	if label == "" {
		label = e.URL
	}
	label += "   ·   " + a.jukeCache[ref.pl].Name // which playlist it lives in
	titleHit := sdl.Rect{X: r.X, Y: r.Y, W: bx - r.X - 6, H: r.H}
	if c.Input.Hovering(titleHit) {
		c.Draw.Border(titleHit, uikit.ColPanelHi)
		c.Tips.Tooltip(titleHit, "Click to /play this song (autoplays for everyone)")
	}
	c.Text.LabelClipped(r.X+8, r.Y+5, titleHit.W-12, label, uikit.ColText)
	if c.Input.Pressable(id.With("titleHit"), titleHit, uikit.PressOpts{}).Clicked {
		a.jukePlay(e.URL)
	}
}
