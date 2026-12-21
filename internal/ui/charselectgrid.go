package ui

// The character grid uses AO2's arithmetic (charselect.cpp:160-162, button_width = 60 from courtroom.h:561):
// s_button_size = button_width * themeScalingFactor()
// char_columns  = ((ui_char_buttons->width()  - s_button_size) / (spacing.x + s_button_size)) + 1
// char_rows     = ((ui_char_buttons->height() - s_button_size) / (spacing.y + s_button_size)) + 1
// Each cell maps its design coordinate through the canvas rect once (scaleToCanvas), never by stepping a rounded pitch:
// the backdrop stretches at area.W/designW, and an accumulated integer pitch drifts off the art at fractional scales.
// Counts use design pixels too, since a truncated scaled divide can claim a column the art doesn't paint.
// AO2 pages; we scroll, snapping to whole rows of the design lattice so a scrolled grid stays on the art.

import (
	"github.com/SyntaxNyah/AsyncAO/internal/helper/value"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
)

const (
	// charSelectHeading is kept apart from the server name so the cached heading has a constant to rebuild from.
	charSelectHeading = "Choose a character"

	// charSelectHeaderH is the height of AsyncAO's own header block; the themed grid must start clear of these widgets
	// too.
	charSelectHeaderH int32 = 76

	// charGridMinPitchPx floors the divisor in AO2's column/row formula. AO2 does not guard it (compare
	// evidence.cpp:211), so char_button_spacing = -60 divides by zero there; in Go a theme file must not panic the
	// client.
	charGridMinPitchPx int32 = 1

	// charCellMinPx is the smallest themed cell worth drawing; below it the Wardrobe takes over. 20 px matches
	// the smallest character icons we draw (msgBubbleIconPx), the size at which a face is still recognisable.
	charCellMinPx int32 = 20

	// charCellChromeMinPx is the smallest cell that keeps the fixed-size ★: it doesn't scale, so on a small cell it would
	// cover the art and its click area would eat the cell's own click. 48 keeps it down to 0.8x (button_width 60).
	charCellChromeMinPx int32 = 48

	// charCellStarPx / charCellStarInsetPx are the cell's ★ box and its inset from the top-right corner.
	charCellStarPx      int32 = 18
	charCellStarInsetPx int32 = 2
	// charCellStarIconPx is the star drawn inside that box.
	charCellStarIconPx int32 = 12
	// charCellStarRad rounds the ★ box.
	charCellStarRad int32 = 4

	// charSelectorHaloDesignPx is the hover selector's overhang per side in design pixels: AO2 sizes ui_selector 62x62
	// against a 60x60 button (aocharbutton.cpp:10, :68-69).
	charSelectorHaloDesignPx = 1
)

// cellFitsCornerChrome reports whether a cell is big enough for the ★ (charCellChromeMinPx), on both axes.
func cellFitsCornerChrome(cell sdl.Rect) bool {
	return cell.W >= charCellChromeMinPx && cell.H >= charCellChromeMinPx
}

// themeStemCharTaken / themeStemCharSelector are AOCharButton's optional overlay images (aocharbutton.cpp:17 and :23).
// A theme shipping neither keeps AsyncAO's own treatment. Stems name T1 theme:// textures, spelled as the file on disk.
const (
	themeStemCharTaken    = "char_taken"
	themeStemCharSelector = "char_selector"
)

// charGridPlan is the char-select grid's cell metrics.
// A plain value: it is passed per cell and must never reach the heap.
type charGridPlan struct {
	// view is the scrolling viewport in window pixels, the clip for the cell loop: char_buttons intersected with the
	// canvas clip, advanced to the first whole lattice row below the client header.
	view sdl.Rect
	// originX/originY is cell (0,0) before scroll. It is never clamped or shifted: the stock char_buttons
	// overhangs its canvas by 30 px by design, and shifting it would walk every column off the art.
	originX, originY int32
	// cell is the button edge, button_width x cellScale.
	cell int32
	// pitchX/pitchY are AO2's (size + spacing), used only for the wheel and page step: a rounded pitch times a column
	// index walks off the art.
	pitchX, pitchY int32
	// cols is AO2's char_columns, evaluated in design pixels so it cannot change with window size.
	cols int32
	// trackX is the scrollbar lane's left edge.
	trackX int32
	// themed says the theme has a usable grid; the other fields are empty without one.
	themed bool
	// haloPx is the hover selector's per-side overhang at this scale.
	haloPx int32

	// The design lattice: each cell is `canvas.<origin> + scaleToCanvas(design coordinate)`.
	// canvas is lay.Area, the rectangle SDL blits the backdrop into.
	canvas sdl.Rect
	// designW/designH are the canvas in design pixels (char_select's w/h).
	designW, designH int32
	// designX/designY are char_buttons' origin in design pixels; designY is advanced past rows skipped under the
	// header.
	designX, designY int32
	// designPitchX/designPitchY are AO2's (button_width + char_button_spacing), floored at charGridMinPitchPx.
	designPitchX, designPitchY int32
}

// scaleToCanvas maps a design coordinate onto the canvas rect the backdrop is blitted into. Integer int64 arithmetic:
// the canvas is a truncation of design*scale, so a float scale would drift with the coordinate.
func scaleToCanvas(design, canvasExtent, designExtent int32) int32 {
	if designExtent < 1 {
		return design
	}
	return int32(int64(design) * int64(canvasExtent) / int64(designExtent))
}

// cellAt is put_button_in_place (charselect.cpp:246-276): the n-th matching cell at the given scroll.
// n counts only cells passing the search filter, as AO2 indexes ui_char_button_list_filtered.
func (g charGridPlan) cellAt(n, scroll int32) sdl.Rect {
	col, row := n%g.cols, n/g.cols
	return sdl.Rect{
		X: g.canvas.X + scaleToCanvas(g.designX+col*g.designPitchX, g.canvas.W, g.designW),
		Y: g.canvas.Y + scaleToCanvas(g.designY+row*g.designPitchY, g.canvas.H, g.designH) - scroll,
		W: g.cell,
		H: g.cell,
	}
}

// rowOffset is how far `row` sits below row 0 on this plan's lattice.
// Rows alternate between floor and ceil of the fractional pitch, so a multiple of a rounded pitch would drift.
func (g charGridPlan) rowOffset(row int32) int32 {
	return scaleToCanvas(g.designY+row*g.designPitchY, g.canvas.H, g.designH) -
		scaleToCanvas(g.designY, g.canvas.H, g.designH)
}

// contentHeight is the scrollable height of n cells, which the scrollbar measures its thumb against.
func (g charGridPlan) contentHeight(n int32) int32 {
	return g.rowOffset(g.rows(n))
}

// toDesignY converts a device-pixel distance to design pixels, where the row lattice is uniform.
func (g charGridPlan) toDesignY(px int32) int32 {
	if g.canvas.H < 1 {
		return px
	}
	return int32(int64(px) * int64(g.designH) / int64(g.canvas.H))
}

// visible culls cells outside the viewport; rows not touching it are neither drawn nor hovered, so a cell under the
// header is not clickable.
func (g charGridPlan) visible(cell sdl.Rect) bool {
	return cell.Y+cell.H > g.view.Y && cell.Y < g.view.Y+g.view.H
}

// rows is how many grid rows n cells occupy.
func (g charGridPlan) rows(n int32) int32 {
	if g.cols < 1 {
		return n
	}
	return (n + g.cols - 1) / g.cols
}

// charSelectGridPlan resolves AO2's grid inside a usable theme canvas, or a plan that isn't themed when there is none.
// Any header widgets draw first, so the viewport advances to the first whole lattice row at or below gridTop.
func (a *App) charSelectGridPlan(w, gridTop int32, lay *layout.Canvas) charGridPlan {
	if !lay.Valid {
		return charGridPlan{}
	}
	// The scaled rect is only the check: rect() enforces the 11037 hide convention and the size floor.
	if _, ok := lay.Rect(charSelectButtonsKey); !ok {
		return charGridPlan{}
	}
	// One uniform factor, as AO2 uses one themeScalingFactor(): a per-axis cell stops being square and loses a column.
	cs := canvasCellScale(lay)
	cell := int32(float64(charSelectButtonPx) * cs)
	if cell < charCellMinPx {
		return charGridPlan{}
	}
	spacingDesignX, spacingDesignY := int32(a.charSelDesign.spacing[0]), int32(a.charSelDesign.spacing[1])
	pitchX := cell + int32(float64(spacingDesignX)*cs)
	pitchY := cell + int32(float64(spacingDesignY)*cs)
	if pitchX < charGridMinPitchPx {
		pitchX = charGridMinPitchPx
	}
	if pitchY < charGridMinPitchPx {
		pitchY = charGridMinPitchPx
	}
	// AO2's design pitch, unscaled: cells and counts use it; the device pitch above is only the wheel/page step.
	dPitchX, dPitchY := int32(charSelectButtonPx)+spacingDesignX, int32(charSelectButtonPx)+spacingDesignY
	if dPitchX < charGridMinPitchPx {
		dPitchX = charGridMinPitchPx
	}
	if dPitchY < charGridMinPitchPx {
		dPitchY = charGridMinPitchPx
	}
	bd, _ := lay.Design(charSelectButtonsKey)
	// charselect.cpp:160, verbatim, in design pixels. A cell wider than char_buttons makes the numerator negative; Go
	// truncates to zero, giving 1 as in C++.
	cols := ((bd.W - charSelectButtonPx) / dPitchX) + 1
	if cols < 1 {
		cols = 1
	}
	// Paint/hit region: Qt clips buttons to ui_char_buttons and the canvas to the window edge (the stock 30 px
	// overhang). Derived from the design rect, so the viewport's edges are on the cells' lattice and don't clip the
	// first column.
	grid := sdl.Rect{
		X: lay.Area.X + scaleToCanvas(bd.X, lay.Area.W, lay.DesignW),
		Y: lay.Area.Y + scaleToCanvas(bd.Y, lay.Area.H, lay.DesignH),
		W: scaleToCanvas(bd.X+bd.W, lay.Area.W, lay.DesignW) - scaleToCanvas(bd.X, lay.Area.W, lay.DesignW),
		H: scaleToCanvas(bd.Y+bd.H, lay.Area.H, lay.DesignH) - scaleToCanvas(bd.Y, lay.Area.H, lay.DesignH),
	}
	view := intersectRect(grid, lay.Clip)
	// Down to the first whole row clear of the header, in design pixels, rounding the shortfall up so the row is at or
	// below firstUsableY. firstUsableY is never above the grid's top, so the advance is never negative and the height
	// only shrinks.
	firstUsableY := view.Y
	if gridTop > firstUsableY {
		firstUsableY = gridTop
	}
	designY := bd.Y
	if firstUsableY > grid.Y && lay.Area.H > 0 {
		need := ceilDivInt32(int64(firstUsableY-lay.Area.Y)*int64(lay.DesignH), int64(lay.Area.H))
		if extra := need - bd.Y; extra > 0 {
			designY = bd.Y + ((extra+dPitchY-1)/dPitchY)*dPitchY
		}
	}
	originY := lay.Area.Y + scaleToCanvas(designY, lay.Area.H, lay.DesignH)
	view.H -= originY - view.Y
	view.Y = originY
	if view.W < cell || view.H < cell {
		return charGridPlan{} // no room for a single cell
	}
	// Scrollbar lane: in the letterbox bar right of the canvas if there is one, else the right gutter, never left of
	// the grid's edge.
	trackX := lay.Area.X + lay.Area.W + scrollBarGap
	if maxX := w - pad - uikit.ScrollBarW; trackX > maxX {
		trackX = maxX
	}
	if minX := view.X + view.W - uikit.ScrollBarW; trackX < minX {
		trackX = minX
	}
	halo := int32(charSelectorHaloDesignPx * cs)
	if halo < 1 {
		halo = 1 // a halo rounded away is no halo; AO2's is always at least one pixel
	}
	return charGridPlan{
		view: view,
		// Mapped through the canvas like every cell, so `origin` and `cellAt(0,0)` agree.
		originX:      grid.X,
		originY:      originY,
		cell:         cell,
		pitchX:       pitchX,
		pitchY:       pitchY,
		cols:         cols,
		trackX:       trackX,
		themed:       true,
		haloPx:       halo,
		canvas:       lay.Area,
		designW:      lay.DesignW,
		designH:      lay.DesignH,
		designX:      bd.X,
		designY:      designY,
		designPitchX: dPitchX,
		designPitchY: dPitchY,
	}
}

// ceilDivInt32 is ceil(a/b) for non-negative a and positive b, narrowed to int32.
// Rounding down when converting to design pixels could pick a row still under the header.
func ceilDivInt32(a, b int64) int32 {
	if b < 1 {
		return int32(a)
	}
	if a < 0 {
		return int32(a / b)
	}
	return int32((a + b - 1) / b)
}

// intersectRect is a ∩ b in plain integers: sdl.Rect.Intersect takes pointers, which would heap-allocate a local.
func intersectRect(a, b sdl.Rect) sdl.Rect {
	x0, y0 := a.X, a.Y
	if b.X > x0 {
		x0 = b.X
	}
	if b.Y > y0 {
		y0 = b.Y
	}
	x1, y1 := a.X+a.W, a.Y+a.H
	if bx := b.X + b.W; bx < x1 {
		x1 = bx
	}
	if by := b.Y + b.H; by < y1 {
		y1 = by
	}
	if x1 < x0 {
		x1 = x0
	}
	if y1 < y0 {
		y1 = y0
	}
	return sdl.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

// charGridScroll runs the grid's scroll: wheel, scrollbar, and snapping to whole rows.
// AO2 pages, so buttons always sit on frames; a pixel-scrolled grid would drift off them.
// maxRow rounds up so the last row can always come fully into view.
func (a *App) charGridScroll(id uikit.WidgetID, g charGridPlan, scroll, matches int32) int32 {
	c := a.ctx
	contentH := g.contentHeight(matches)
	// Only the grid's own viewport takes the wheel: the char_list name column shares its Y range, Input.WheelIn is
	// single-consumer, and the grid draws first, so a full-width band would swallow every notch aimed at the column.
	// The step is one row: ScrollStepPx (32 px) is under half the stock 67 px pitch, so a notch would snap back.
	scroll -= c.Input.WheelIn(g.view) * g.pitchY
	scroll = c.Widgets.VScrollbar(id, sdl.Rect{X: g.trackX, Y: g.view.Y, W: uikit.ScrollBarW, H: g.view.H}, scroll, contentH, g.view.H)
	return g.snapScroll(scroll, contentH)
}

// snapScroll quantises a scroll offset onto the row lattice.
// It snaps in design pixels and maps the row back to the art; a degenerate lattice uses the uniform arithmetic.
func (g charGridPlan) snapScroll(scroll, contentH int32) int32 {
	if g.designPitchY < 1 || g.canvas.H < 1 || g.designH < 1 {
		return snapScrollToRows(scroll, contentH, g.view.H, g.pitchY)
	}
	maxRow := int32(0)
	if over := contentH - g.view.H; over > 0 {
		// Round up twice so the last row is reachable in full, as snapScrollToRows does.
		d := ceilDivInt32(int64(over)*int64(g.designH), int64(g.canvas.H))
		maxRow = (d + g.designPitchY - 1) / g.designPitchY
	}
	row := (g.toDesignY(scroll) + g.designPitchY/2) / g.designPitchY
	row = value.Clamp(row, 0, maxRow)
	return g.rowOffset(row)
}

// snapScrollToRows rounds a scroll offset to the nearest whole row and clamps it to keep content on screen.
func snapScrollToRows(scroll, contentH, viewH, pitchY int32) int32 {
	if pitchY < 1 {
		return scroll
	}
	maxRow := int32(0)
	if over := contentH - viewH; over > 0 {
		maxRow = (over + pitchY - 1) / pitchY
	}
	row := (scroll + pitchY/2) / pitchY
	row = value.Clamp(row, 0, maxRow)
	return row * pitchY
}

// drawCharOverlayArt blits a char-select overlay stem into dst and reports whether the theme ships it.
func (a *App) drawCharOverlayArt(stem string, dst sdl.Rect) bool {
	page, ok := a.themePage(stem)
	if !ok {
		return false
	}
	c := a.ctx
	c.Draw.Texture(a.themeFrame(page), dst)
	return true
}

// drawCharSelectorHalo paints the theme's char_selector around the hovered cell. AO2 raise()s it above every button
// (aocharbutton.cpp:20, :68-71); immediate mode has no z-order, so it must be called after the cell loop.
func (a *App) drawCharSelectorHalo(cell sdl.Rect, halo int32) {
	a.drawCharOverlayArt(themeStemCharSelector, charSelectorRect(cell, halo))
}

// charSelectorRect grows the cell by halo: at design scale, AO2's 62x62 selector at (x - 1, y - 1)
// (aocharbutton.cpp:10).
func charSelectorRect(cell sdl.Rect, halo int32) sdl.Rect {
	return sdl.Rect{
		X: cell.X - halo,
		Y: cell.Y - halo,
		W: cell.W + 2*halo,
		H: cell.H + 2*halo,
	}
}
