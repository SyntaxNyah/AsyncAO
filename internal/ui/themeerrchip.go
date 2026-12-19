package ui

// Theme-sidecar refusal chip in the menu-bar band. A refused sidecar (a cap exceeded, or not INI) is swallowed on
// load, so this chip is the only sign the theme applied without its AsyncAO tier.
// Geometry and input/paint split follow iniswapchip.go; the chip drops rather than overlaps.
// Not time-limited: a refusal is a state, so the chip clears on click (opens the log) and re-arms on the next refusal.

import (
	"fmt"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	// themeErrChipLabel names the consequence (the theme looks wrong), not the fault.
	themeErrChipLabel = "! theme extras skipped"
	// themeErrChipPadX / themeErrChipInsetY repeat iniswapchip.go's values under this file's names.
	themeErrChipPadX   = int32(8)
	themeErrChipInsetY = int32(2)
	// themeErrChipMarginX insets the chip from the window's right edge (mirrors menuBarPadX).
	themeErrChipMarginX = int32(4)
	// themeErrChipMinGapX is the clearance from the menu titles; below it the chip is dropped for the frame.
	themeErrChipMinGapX = int32(12)
)

// themeErrChipActive reports whether the chip should draw and take input.
// Not gated on a screen: a theme is picked in Settings but judged in the courtroom.
func (a *App) themeErrChipActive() bool {
	return a.themeSidecarErr != "" && !a.themeSidecarErrAck
}

// themeErrChipRect is the chip's rect in the menu-bar band, right-aligned; ok=false means draw nothing this frame.
// It keeps clear of the menu titles or drops.
func (a *App) themeErrChipRect(w int32) (sdl.Rect, bool) {
	if !a.themeErrChipActive() || !a.menuBarPaints() {
		return sdl.Rect{}, false
	}
	cw := a.ctx.Text.Width(themeErrChipLabel) + 2*themeErrChipPadX
	r := sdl.Rect{
		X: w - cw - themeErrChipMarginX,
		Y: themeErrChipInsetY,
		W: cw,
		H: menuBarH - menuBarHairlineH - 2*themeErrChipInsetY,
	}
	if r.X < a.menuBarTitlesRight()+themeErrChipMinGapX {
		return sdl.Rect{}, false
	}
	return r, true
}

// menuBarTitlesRight is the right edge of the menu titles alone, which themeErrChipRect keeps clear of.
func (a *App) menuBarTitlesRight() int32 {
	if len(menuBarMenus) == 0 {
		return 0
	}
	last := a.menuBarTitleRect(len(menuBarMenus) - 1)
	return last.X + last.W
}

// handleThemeErrChipInput claims a click pre-screen, before the screens see it.
func (a *App) handleThemeErrChipInput(w int32) {
	r, ok := a.themeErrChipRect(w)
	if !ok {
		return
	}
	c := a.ctx
	press := c.Input.Pressable(uikit.ID("App.handleThemeErrChipInput/chip"), r, uikit.PressOpts{})
	if press.Hover {
		c.Tips.Tooltip(r, a.themeSidecarTip)
	}
	if !press.Clicked {
		return
	}
	a.activeScreen().showDebugPanel = true
	a.activeScreen().debugSection = debugLogTab()
	// Acknowledged: the log holds the detail, and the next apply that still refuses re-arms the chip (pollThemeApply).
	a.themeSidecarErrAck = true
}

// drawThemeErrChip paints the chip from drawMenuBar, over the band.
func (a *App) drawThemeErrChip(w int32) {
	r, ok := a.themeErrChipRect(w)
	if !ok {
		return
	}
	c := a.ctx
	// Filled plate with a danger border.
	c.Draw.Fill(r, uikit.ColPanelHi)
	c.Draw.Border(r, uikit.ColDanger)
	c.Text.Label(r.X+themeErrChipPadX, r.Y+a.menuBarTextY(r.H), themeErrChipLabel, uikit.ColDanger)
}

// themeAO2OnlyRefusalLine explains why an AO2-only theme folder was not applied.
func themeAO2OnlyRefusalLine(name string) string {
	return fmt.Sprintf("theme %q is an AO2 theme (no %s) — only AsyncAO themes can be used; it was not applied.",
		name, theme.SidecarFileName)
}

// themeAO2OnlyRefusalTip is the chip's tooltip for an AO2-only theme folder.
func themeAO2OnlyRefusalTip(name string) string {
	return fmt.Sprintf("Theme %q has no %s, so it is an AO2 theme. AsyncAO uses only AsyncAO themes — "+
		"this folder was not applied.\nClick for the full line (Debug ▸ Log).", name, theme.SidecarFileName)
}

// themeSidecarRefusalLine renders one refused sidecar as the line for the debug log and the Settings status.
// It runs on the theme-apply goroutine; dir is "" when the loader could not say.
func themeSidecarRefusalLine(name, dir string, err error) string {
	if err == nil {
		return ""
	}
	line := fmt.Sprintf("theme %q: %s was NOT loaded — %v. The AO2 half of the theme applied; every "+
		"AsyncAO element, override, palette colour and pane in that file was skipped.",
		name, theme.SidecarFileName, err)
	if dir != "" {
		line += " (" + dir + ")"
	}
	return line
}

// themeSidecarRefusalTip is the chip's tooltip, built once per apply because the chip draws every frame.
func themeSidecarRefusalTip(name string, err error) string {
	if err == nil {
		return ""
	}
	return fmt.Sprintf("%s in theme %q could not be read:\n%v\n\n"+
		"The theme's AO2 files applied normally. Everything in the AsyncAO file — elements, "+
		"[overrides], [palette], [pane.*] — was skipped.\nClick for the full line (Debug ▸ Log).",
		theme.SidecarFileName, name, err)
}

// debugLogTab finds the Log tab by name, so reordering debugSections can't send the chip to the wrong tab.
func debugLogTab() int {
	for i, name := range debugSections {
		if name == "Log" {
			return i
		}
	}
	return 0
}
