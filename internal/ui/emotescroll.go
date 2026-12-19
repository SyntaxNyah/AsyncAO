package ui

import (
	"slices"

	hvalue "github.com/SyntaxNyah/AsyncAO/internal/helper/value"
)

// The emote grid's scroll position: a first-visible row, shared by the classic and themed grids.
// Page arrows, counter and number keys are functions of it and stay paged.

// setEmoteGridMetrics stamps the layout the current grid draw resolved and clamps the stored row into range.
// totalCells is the length of the visible emote list, favs-only already applied.
func (a *App) setEmoteGridMetrics(cols, rowsPerPage, totalCells int) {
	if cols < 1 {
		cols = 1
	}
	if rowsPerPage < 1 {
		rowsPerPage = 1
	}
	a.activeScreen().emoteCols, a.activeScreen().emoteRowsPerPage = cols, rowsPerPage
	a.activeScreen().emotePerPage = cols * rowsPerPage // the number-key row still reads this
	a.activeScreen().emoteTotalRows = (totalCells + cols - 1) / cols
	a.clampEmoteRow()
}

// clampEmoteRow keeps the first visible row inside [0, lastEmoteRow].
func (a *App) clampEmoteRow() {
	if max := a.lastEmoteRow(); a.activeScreen().emoteRow > max {
		a.activeScreen().emoteRow = max
	}
	if a.activeScreen().emoteRow < 0 {
		a.activeScreen().emoteRow = 0
	}
}

// lastEmoteRow is the largest first-visible row that still fills the grid; past it blank rows would show.
func (a *App) lastEmoteRow() int {
	if max := a.activeScreen().emoteTotalRows - a.activeScreen().emoteRowsPerPage; max > 0 {
		return max
	}
	return 0
}

// emoteFirstSlot is the visible-list index of the top-left cell; the draw loop and Alt+1..9 count from here.
func (a *App) emoteFirstSlot() int { return a.activeScreen().emoteRow * a.activeScreen().emoteCols }

// scrollEmoteRows moves the grid by n rows (positive is further down the list) and clamps.
func (a *App) scrollEmoteRows(n int) {
	a.activeScreen().emoteRow += n
	a.clampEmoteRow()
}

// scrollEmotePages moves the grid by whole pages for "<", ">" and the theme's emote_left and emote_right.
func (a *App) scrollEmotePages(n int) { a.scrollEmoteRows(n * a.activeScreen().emoteRowsPerPage) }

// wheelEmote moves the selection by SDL wheel ticks (negative is down) and reveals it by whole pages.
func (a *App) wheelEmote(ticks int32) {
	if ticks == 0 {
		return
	}
	scr := a.activeScreen()
	vis := scr.emoteVisible
	if len(vis) == 0 || scr.emoteCols < 1 || scr.emoteRowsPerPage < 1 || scr.emotePerPage < 1 {
		return
	}
	current, step := slices.Index(vis, a.draftRef().EmoteIdx), -int(ticks)
	target := current + step
	if current < 0 && step > 0 {
		target = step - 1 // nothing visible selected: down starts at the first emote
	} else if current < 0 {
		target = len(vis) + step // and up at the last
	}
	slot := hvalue.Clamp(target, 0, len(vis)-1)
	if slot != current {
		a.selectEmote(vis[slot])
	}
	for {
		first := a.emoteFirstSlot()
		if slot >= first && slot < first+scr.emotePerPage {
			return
		}
		row := scr.emoteRow
		if slot < first {
			a.scrollEmotePages(-1)
		} else {
			a.scrollEmotePages(1)
		}
		if scr.emoteRow == row {
			return
		}
	}
}

// emoteCanScrollUp and emoteCanScrollDown control the page arrows, so a grid at an end offers no dead button.
func (a *App) emoteCanScrollUp() bool   { return a.activeScreen().emoteRow > 0 }
func (a *App) emoteCanScrollDown() bool { return a.activeScreen().emoteRow < a.lastEmoteRow() }

// emotePagesShown and emotePageShown are the page x of y readout; a part-scrolled grid shows the top row's page.
func (a *App) emotePagesShown() int {
	if a.activeScreen().emoteRowsPerPage < 1 {
		return 1
	}
	if p := (a.activeScreen().emoteTotalRows + a.activeScreen().emoteRowsPerPage - 1) / a.activeScreen().emoteRowsPerPage; p > 1 {
		return p
	}
	return 1
}

func (a *App) emotePageShown() int {
	if a.activeScreen().emoteRowsPerPage < 1 {
		return 1
	}
	return a.activeScreen().emoteRow/a.activeScreen().emoteRowsPerPage + 1
}

// emoteGridScrolls reports whether the visible list overflows one page.
func (a *App) emoteGridScrolls() bool {
	return a.activeScreen().emoteTotalRows > a.activeScreen().emoteRowsPerPage
}

// revealEmoteSlot scrolls the minimum distance that brings a slot on screen; a visible target stays put.
func (a *App) revealEmoteSlot(slot int) {
	if slot < 0 || a.activeScreen().emoteCols < 1 || a.activeScreen().emoteRowsPerPage < 1 {
		return
	}
	row := slot / a.activeScreen().emoteCols
	switch {
	case row < a.activeScreen().emoteRow:
		a.activeScreen().emoteRow = row
	case row >= a.activeScreen().emoteRow+a.activeScreen().emoteRowsPerPage:
		a.activeScreen().emoteRow = row - a.activeScreen().emoteRowsPerPage + 1
	}
	a.clampEmoteRow()
}
