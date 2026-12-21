package ui

// Character select's own design geometry and canvas. AO2's char select is a second fixed-size canvas
// (charselect.cpp:83 setFixedSize(f_charselect.width, f_charselect.height); fallback 714x668 at :79).
// AO2 falls back per key to the default theme (text_file_functions.cpp:245).
//
// Not in a.themeRects, for two reasons. Every key there becomes an editable box in the courtroom layout editor, and
// themeLayoutIn discards keys outside the courtroom design space (spectator Y=640 > 579) and clamps char_select's
// height.
//
// Both canvases are layout.Canvas values built with the same frame, so they honour one ThemeFit. The art stretches at the exact ratio while
// scaled rects truncate, and that drift grows with the coordinate. Widget rects tolerate it and keep the canvas scale;
// the grid maps every cell through the canvas rect (charselectgrid.go, scaleToCanvas) to stay on the art.

import (
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
)

// The courtroom_design.ini keys AO2's char select reads: rects (charselect.cpp:89-93, plus construct_char_select) and
// charSelectSpacingKey, an "x, y" tuple (charselect.cpp:156).
const (
	// charSelectCanvasKey sizes the whole screen. AO2 uses only width and height, so x/y are ignored:
	// corpus themes declare `char_select = 0, 121, ...` and would otherwise shift by 121 px.
	charSelectCanvasKey = "char_select"
	// charSelectButtonsKey is the grid area; buttons are placed relative to it (charselect.cpp:246-276).
	charSelectButtonsKey = "char_buttons"
	// charSelectSpacingKey is the "x, y" gutter between buttons.
	charSelectSpacingKey = "char_button_spacing"
	// charSelectListKey is the left-hand name list (a QTreeWidget in AO2).
	charSelectListKey = "char_list"
	// charSelectSearchKey is the name filter field.
	charSelectSearchKey = "char_search"
	// AO2's two filter checkboxes, both default checked (charselect.cpp:99-100).
	charSelectPasswordedKey = "char_passworded"
	charSelectTakenKey      = "char_taken"
	// charSelectBackKey leaves for the server list.
	charSelectBackKey = "back_to_lobby"
	// charSelectPasswordKey is the per-character password field.
	charSelectPasswordKey = "char_password"
	// Page arrows: AO2's char select is paged, not scrolled (charselect.cpp:116-117).
	charSelectLeftKey  = "char_select_left"
	charSelectRightKey = "char_select_right"
	// charSelectSpectatorKey joins without a character.
	charSelectSpectatorKey = "spectator"
)

// charSelectDefaultRects is the stock AO2 default theme's table, from bin/base/themes/default/courtroom_design.ini.
// AO2 falls back per key, not per file, so partial themes need the rest; a streaming client has no base/themes/ tree.
// Matches the stock art to the pixel: 7 columns from x=226 and 9 rows from y=36, 60 px cells at pitch 67.
var charSelectDefaultRects = map[string]theme.Rect{
	charSelectCanvasKey:     {X: 0, Y: 0, W: 714, H: 668},    // courtroom_design.ini:150
	charSelectListKey:       {X: 25, Y: 36, W: 190, H: 596},  // :151
	charSelectBackKey:       {X: 5, Y: 5, W: 91, H: 23},      // :152
	charSelectPasswordKey:   {X: 297, Y: 7, W: 120, H: 22},   // :153
	charSelectButtonsKey:    {X: 226, Y: 36, W: 518, H: 596}, // :154
	charSelectLeftKey:       {X: 100, Y: 5, W: 43, H: 24},    // :156
	charSelectRightKey:      {X: 146, Y: 5, W: 43, H: 24},    // :157
	charSelectSpectatorKey:  {X: 317, Y: 640, W: 80, H: 23},  // :158
	charSelectSearchKey:     {X: 420, Y: 7, W: 120, H: 22},   // :188
	charSelectPasswordedKey: {X: 545, Y: 7, W: 100, H: 22},   // :193
	charSelectTakenKey:      {X: 635, Y: 7, W: 80, H: 22},    // :196
}

const (
	// courtroom_design.ini:155's `char_button_spacing = 7, 7`, the same per-key fallback.
	charSelectDefaultSpacingX = 7
	charSelectDefaultSpacingY = 7
	// charSelectButtonPx is AO2's button edge in design pixels (courtroom.h:561), the cell size in the grid
	// formula at charselect.cpp:160-162.
	charSelectButtonPx = 60
)

// charSelectDesign is one theme's geometry in design pixels with every key resolved, so a partial theme and a
// complete one draw identically.
type charSelectDesign struct {
	r       map[string]theme.Rect
	spacing [2]int
}

// readCharSelectDesign resolves the keys for a loaded theme on the theme-apply goroutine (hard rules 1 and 2). A short
// tuple is rejected by theme.ElementRect, matching AO2 (text_file_functions.cpp:220-232), and falls to the defaults.
func readCharSelectDesign(t *theme.Theme) charSelectDesign {
	d := charSelectDesign{
		r:       make(map[string]theme.Rect, len(charSelectDefaultRects)),
		spacing: [2]int{charSelectDefaultSpacingX, charSelectDefaultSpacingY},
	}
	for key, def := range charSelectDefaultRects {
		d.r[key] = def
		if t == nil {
			continue
		}
		if r, ok := t.ElementRect(key); ok {
			d.r[key] = r
		}
	}
	if t != nil {
		// designPair, not a private parser: it honours a legitimate 0 (themes declare `emote_button_spacing = 0, 0`).
		// A missing key falls back to the stock 7, 7.
		d.spacing = designPair(t, charSelectSpacingKey, charSelectDefaultSpacingX, charSelectDefaultSpacingY)
	}
	return d
}

// canvasSize is char_select's width and height. A degenerate size falls back to stock 714x668, as AO2 does
// (charselect.cpp:77-80).
func (d charSelectDesign) canvasSize() (int32, int32) {
	if r, ok := d.r[charSelectCanvasKey]; ok && r.W > 0 && r.H > 0 {
		return int32(r.W), int32(r.H)
	}
	def := charSelectDefaultRects[charSelectCanvasKey]
	return int32(def.W), int32(def.H)
}

// canvasCellScale is the one factor the cell and gutter scale by. AO2 uses a single factor (charselect.cpp:158,
// text_file_functions.cpp:212-213). min, because the looser axis would overflow char_buttons and drop a column.
func canvasCellScale(c *layout.Canvas) float64 { return min(c.ScaleX, c.ScaleY) }

// charSelectThemed reports whether char select draws on the theme's canvas, by the courtroom's own condition: "use the
// theme's layout" is one preference. Tested directly, since themeLayout() would build the courtroom's cache from this
// screen.
func (a *App) charSelectThemed() bool {
	if len(a.charSelDesign.r) == 0 || !a.d.Prefs.Load().ThemeLayoutOn {
		return false
	}
	if r, ok := a.themeRects["courtroom"]; !ok || r.W <= 0 || r.H <= 0 {
		return false
	}
	_, ok := a.themeRects["viewport"]
	return ok
}

// charSelectLayout is the char-select canvas fitted into the window below the chrome band; called once per frame.
func (a *App) charSelectLayout(w, h int32) *layout.Canvas {
	return a.charSelectLayoutIn(w, h, a.topChromeH())
}

// charSelectLayoutIn builds the canvas for a (w, h) box with `top` px reserved at its top edge. It stays unbuilt when
// the theme has no char-select canvas: the Wardrobe is the character select then.
func (a *App) charSelectLayoutIn(w, h, top int32) *layout.Canvas {
	cv := &a.charSelLay
	frame := a.canvasFrame(w, h, top)
	// charSelectThemed is part of the test because the preference can flip with nothing else changing, which would
	// leave the screen letterboxed. It is alloc-free.
	themed := a.charSelectThemed()
	if themed && cv.Current(frame) {
		return cv
	}
	*cv = layout.Canvas{Frame: frame}
	if themed {
		cv.Build(a.charSelectCanvasSpec(), frame)
	}
	return cv
}

// These rects are not kept inside the canvas. The stock char_buttons overhangs its canvas by 30 px by design: Qt
// clips the paint and keeps the origin, and shifting left would move every column off the art. The draw clips to
// lay.Clip. Counts are AO2's, in design pixels (charselect.cpp:160-162). AO2 divides with no guard, unlike
// evidence.cpp:211, so negative spacing crashes it; here the divisor is floored at charGridMinPitchPx.

// drawCharSelectBackdrop paints the background. On the theme canvas the art goes into lay.Area with flat colour around
// it, as AO2 resizes the background to the char_select rect (charselect.cpp:85) and stretches into it
// (aoimage.cpp:29-31).
func (a *App) drawCharSelectBackdrop(w, h int32, lay *layout.Canvas) {
	c := a.ctx
	if !lay.Valid {
		// No theme canvas: stretch to the window.
		a.drawScreenBackdrop(w, h, themeStemCharSelectBG)
		return
	}
	c.Draw.Fill(sdl.Rect{X: 0, Y: 0, W: w, H: h}, uikit.ColBackground) // the bars around the canvas
	page, ok := a.themePage(themeStemCharSelectBG)
	if !ok {
		return // theme ships no charselect art; the canvas is just empty room
	}
	c.Draw.Texture(a.themeFrame(page), lay.Area)
}
