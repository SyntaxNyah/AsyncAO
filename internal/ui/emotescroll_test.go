package ui

// Gates for the emote grid's scroll position and page-derived readouts.

import "testing"

// gridApp is a grid of `total` cells laid out cols × rowsPerPage.
func gridApp(t testing.TB, cols, rowsPerPage, total int) *App {
	a := newTestApp(t, bareTestApp, nil)
	a.setEmoteGridMetrics(cols, rowsPerPage, total)
	return a
}

// TestScrollStopsWithAFullGrid pins the bottom of the range: scrolling past
// lastEmoteRow would show blank rows under a short tail, which the page model
// never did and this must not start doing.
func TestScrollStopsWithAFullGrid(t *testing.T) {
	a := gridApp(t, 5, 3, 100) // 20 rows, 3 visible → last first-row is 17
	a.scrollEmoteRows(999)
	if a.activeScreen().emoteRow != 17 {
		t.Errorf("scrolled to row %d, want the clamp at 17", a.activeScreen().emoteRow)
	}
	a.scrollEmoteRows(-999)
	if a.activeScreen().emoteRow != 0 {
		t.Errorf("scrolled up to row %d, want 0", a.activeScreen().emoteRow)
	}
	// A list that fits has nowhere to go, and neither arrow is offered.
	b := gridApp(t, 5, 3, 10) // 2 rows in a 3-row grid
	b.scrollEmoteRows(5)
	if b.activeScreen().emoteRow != 0 || b.emoteCanScrollDown() || b.emoteCanScrollUp() || b.emoteGridScrolls() {
		t.Errorf("a grid that fits scrolled (row %d) or offered an arrow", b.activeScreen().emoteRow)
	}
}

// TestReflowClampsTheStoredRow pins why the metrics are stamped by the DRAW: a
// window resize, a theme swap or the icon-spacing slider reflows the grid, and a
// row index left over from the old shape would put the number keys and the page
// label on cells that are not there.
func TestReflowClampsTheStoredRow(t *testing.T) {
	a := gridApp(t, 5, 3, 100)
	a.activeScreen().emoteRow = 17
	a.setEmoteGridMetrics(10, 3, 100) // twice as wide: 10 rows, last first-row is 7
	if a.activeScreen().emoteRow != 7 {
		t.Errorf("after a reflow the row is %d, want the new clamp 7", a.activeScreen().emoteRow)
	}
	if a.activeScreen().emotePerPage != 30 {
		t.Errorf("emotePerPage = %d, want cols*rowsPerPage = 30", a.activeScreen().emotePerPage)
	}
	// Degenerate metrics (a panel too small to lay out) must not divide by zero.
	b := gridApp(t, 0, 0, 7)
	if b.activeScreen().emoteCols != 1 || b.activeScreen().emoteRowsPerPage != 1 {
		t.Errorf("degenerate metrics were not floored: cols=%d rows=%d", b.activeScreen().emoteCols, b.activeScreen().emoteRowsPerPage)
	}
}

// TestNumberRowFollowsTheVisibleGrid pins the Alt+1..9 mapping: the digits pick
// the cells actually ON SCREEN, so a half-scrolled grid does not send you to the
// cells of the page you would have been on under the old model.
func TestNumberRowFollowsTheVisibleGrid(t *testing.T) {
	a := gridApp(t, 5, 3, 100)
	if got := a.emoteFirstSlot(); got != 0 {
		t.Errorf("the top-left slot is %d, want 0", got)
	}
	a.scrollEmoteRows(4) // a position no page boundary lands on
	if got := a.emoteFirstSlot(); got != 20 {
		t.Errorf("after 4 rows the top-left slot is %d, want 20", got)
	}
}

// TestPageReadoutStaysPageShaped pins the page-shaped counter: "row 37 of 112"
// is not what a person wants to read off a grid of pictures, so the counter names
// the page the TOP row belongs to.
func TestPageReadoutStaysPageShaped(t *testing.T) {
	a := gridApp(t, 5, 3, 100) // 20 rows → 7 pages
	if got := a.emotePagesShown(); got != 7 {
		t.Errorf("pages = %d, want 7", got)
	}
	for _, tc := range []struct{ row, page int }{{0, 1}, {2, 1}, {3, 2}, {4, 2}, {17, 6}} {
		a.activeScreen().emoteRow = tc.row
		if got := a.emotePageShown(); got != tc.page {
			t.Errorf("row %d reads as page %d, want %d", tc.row, got, tc.page)
		}
	}
	// A grid that fits still reads "1 of 1", never "0".
	b := gridApp(t, 5, 3, 4)
	if b.emotePagesShown() != 1 || b.emotePageShown() != 1 {
		t.Errorf("a single-page grid reads %d of %d, want 1 of 1", b.emotePageShown(), b.emotePagesShown())
	}
}

// TestRevealScrollsTheMinimumDistance pins the replacement for the old
// `page = slot / perPage` snap, which yanked the grid to a page boundary even when
// the target was already visible — a random pick, or a Ctrl+emote-cycle step one
// cell down, repainted the whole grid.
func TestRevealScrollsTheMinimumDistance(t *testing.T) {
	a := gridApp(t, 5, 3, 100)
	a.activeScreen().emoteRow = 6 // showing rows 6,7,8
	a.revealEmoteSlot(35)
	if a.activeScreen().emoteRow != 6 {
		t.Errorf("revealing an already-visible slot moved the grid to row %d — it must not move at all", a.activeScreen().emoteRow)
	}
	a.revealEmoteSlot(20) // row 4, above the view
	if a.activeScreen().emoteRow != 4 {
		t.Errorf("revealing above the view landed on row %d, want 4 (scroll up to it)", a.activeScreen().emoteRow)
	}
	a.revealEmoteSlot(60) // row 12, below the view
	if a.activeScreen().emoteRow != 10 {
		t.Errorf("revealing below the view landed on row %d, want 10 (the target as the LAST visible row)", a.activeScreen().emoteRow)
	}
	a.revealEmoteSlot(-1) // a nothing-selected index must be inert
	if a.activeScreen().emoteRow != 10 {
		t.Errorf("a negative slot moved the grid to row %d", a.activeScreen().emoteRow)
	}
}
