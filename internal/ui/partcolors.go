package ui

// Per-part layout colours: each big panel can carry its own background tint, stored in prefs as hex (blank = chrome
// default) and parsed once into an App cache, so draw sites never parse or take a pref lock.

import (
	"fmt"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/helper/parse"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// Part indices into the pref array (config.LayoutPartColorCount pins the len).
const (
	partLog     = 0 // the log / right column panel
	partOOC     = 1 // the OOC box
	partEmotes  = 2 // the emote grid (default has NO backing — a tint adds one)
	partChatbox = 3 // the in-stage chatbox (base colour under opacity + speaker tint)
)

// partColorLabels are the Settings row names, indexed like the pref array.
var partColorLabels = [config.LayoutPartColorCount]string{"IC log / right column", "OOC box", "Emote grid", "Chatbox"}

// refreshPartColors re-parses the pref hexes; called at launch and after Settings edits, never per frame.
func (a *App) refreshPartColors() {
	hex := a.d.Prefs.Load().LayoutPartHex
	for i := range hex {
		c, ok := parse.HexColor(hex[i])
		col := sdl.Color(c)
		a.partColorOn[i] = ok
		if ok {
			a.partColors[i] = col
		}
	}
}

// partPanel reports part i's tint override (cache read, allocation-free).
func (a *App) partPanel(i int) (sdl.Color, bool) {
	return a.partColors[i], a.partColorOn[i]
}

// partPanelOr is partPanel with a fallback — the common fill-site shape.
func (a *App) partPanelOr(i int, def sdl.Color) sdl.Color {
	if col, ok := a.partPanel(i); ok {
		return col
	}
	return def
}

// drawPartColorSettings is the Settings section with one row per part; returns the next y.
func (a *App) drawPartColorSettings(y int32) int32 {
	c := a.ctx
	pad := a.formX
	c.Text.Label(pad, y, "Layout part colours — tint each courtroom panel separately (blank = the chrome colour).", uikit.ColTextDim)
	y += 24

	for i := range partColorLabels {
		sw := sdl.Rect{X: pad, Y: y, W: 26, H: 22}
		cur, on := a.partPanel(i)
		if !on {
			cur = uikit.ColPanel // preview the chrome default the part would use
		}
		c.Draw.Fill(sw, cur)
		ring := uikit.ColTextDim
		if i == a.partEditSlot {
			ring = uikit.ColAccent
		}
		c.Draw.Border(sw, ring)
		c.Text.Label(pad+34, y+3, partColorLabels[i], uikit.ColText)
		editR := sdl.Rect{X: pad + 220, Y: y, W: 54, H: 22}
		if c.Widgets.Button(uikit.ID("App.drawPartColorSettings/Edit").At(i), editR, "Edit") {
			a.partEditSlot = i
		}
		if on {
			resetR := sdl.Rect{X: editR.X + editR.W + 6, Y: y, W: 60, H: 22}
			if c.Widgets.Button(uikit.ID("App.drawPartColorSettings/Reset").At(i), resetR, "Reset") {
				a.d.Prefs.SetLayoutPartColor(i, "")
				a.refreshPartColors()
			}
		}
		y += 28
	}

	// The shared wheel edits the selected part.
	sel := a.partEditSlot
	if sel < 0 || sel >= len(partColorLabels) {
		sel = 0
		a.partEditSlot = 0
	}
	c.Text.Label(pad, y, "Editing: "+partColorLabels[sel], uikit.ColAccent)
	y += 22
	cur, on := a.partPanel(sel)
	if !on {
		cur = uikit.ColPanel
	}
	y = a.wheelHexEditor(y, uikit.ID("parthex"), &a.partHexBuf, cur, func(col sdl.Color) {
		a.d.Prefs.SetLayoutPartColor(sel, fmt.Sprintf("%02x%02x%02x", col.R, col.G, col.B))
		a.refreshPartColors()
	})
	return y + 8
}
