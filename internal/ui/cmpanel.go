package ui

import (
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// The CM (area control) tools live in their own panel, separate from the mod dashboard, shown only while you hold CM.
// Classic layout launches both from "Mod" / "CM" buttons in the button row; under a theme they are Extras menu rows,
// greyed until the server grants the role, because chips there painted over the theme's canvas.

// toggleCMPanel opens / closes the CM panel (its row button + the mod dashboard's pointer).
func (a *App) toggleCMPanel() { a.activeScreen().showCMPanel = !a.activeScreen().showCMPanel }

// cmPanelRect is the CM panel's floating-window rect (floatwin.go).
func (a *App) cmPanelRect(w, h int32) sdl.Rect {
	if r, ok := a.seedPanelFromSlot(&a.cmWin, slotPanelCM, cmPanelDefW, cmPanelDefH, cmPanelMinW, cmPanelMinH, w, h); ok {
		return r
	}
	return a.cmWin.rect(cmPanelDefW, cmPanelDefH, cmPanelMinW, cmPanelMinH, w, h)
}

const (
	cmPanelDefW = 460 // default size
	cmPanelDefH = 404
	cmPanelMinW = 380 // floating-box floors
	cmPanelMinH = 320
)

// drawCMPanel is the CM panel: lock/unlock the area, release CM, per-player area kick. A movable, non-blocking floating
// box that self-closes the moment amICMNow drops.
func (a *App) drawCMPanel(w, h int32, pressed *bool) {
	c := a.ctx
	if !a.activeState().amICMNow {
		a.activeScreen().showCMPanel = false
		return
	}
	sw := a.detectedSoftware()
	wasActive := a.cmWin.dragging || a.cmWin.resizing // detect the drag/resize-end frame for slot persistence
	panel := a.cmPanelRect(w, h)                      // floating box: movable / resizable, non-blocking
	pw, ph := panel.W, panel.H
	c.Draw.Fill(panel, uikit.ColPanel)
	c.Draw.Border(panel, chipCMColor)                                                           // gold = CM
	c.Draw.Fill(sdl.Rect{X: panel.X, Y: panel.Y, W: panel.W, H: floatTitleH}, uikit.ColPanelHi) // title bar / drag handle
	a.floatWinDrag(&a.cmWin, sdl.Rect{X: panel.X, Y: panel.Y, W: panel.W - 84 - modDashIn, H: floatTitleH}, pressed)
	cgrip := sdl.Rect{X: panel.X + panel.W - floatGripSz, Y: panel.Y + panel.H - floatGripSz, W: floatGripSz, H: floatGripSz}
	a.floatWinResize(&a.cmWin, cgrip, panel, cmPanelMinW, cmPanelMinH, pressed)
	a.ctx.Widgets.ResizeGrip(cgrip)
	if wasActive && !a.cmWin.dragging && !a.cmWin.resizing { // drag/resize just ended → remember where
		a.persistPanelSlot(slotPanelCM, panel, w, h)
	}
	x := panel.X + modDashIn

	c.Text.Heading(x, panel.Y+12, "CM — Area Control", uikit.ColText)
	if c.Widgets.Button(uikit.ID("App.drawCMPanel/Close"), sdl.Rect{X: panel.X + pw - modDashIn - 74, Y: panel.Y + 12, W: 74, H: btnH}, "Close") {
		a.activeScreen().showCMPanel = false
		return
	}
	c.Text.LabelClipped(x, panel.Y+46, pw-2*modDashIn, "Area: "+a.myAreaName(), uikit.ColTextDim)

	// Global area controls (no target needed). Flow + wrap.
	y := panel.Y + 72
	bx := x
	mk := func(label, cmd string) {
		if cmd == "" {
			return
		}
		bw := c.Text.Width(label) + 18
		if bx+bw > panel.X+pw-modDashIn {
			bx = x
			y += btnH + 6
		}
		if c.Widgets.Button(uikit.ID("App.drawCMPanel").With(label), sdl.Rect{X: bx, Y: y, W: bw, H: btnH}, label) {
			a.sendModCommand(cmd)
		}
		bx += bw + 6
	}
	mk("Lock area", courtroom.LockArea(sw))
	mk("Unlock area", courtroom.UnlockArea(sw))
	mk("Release CM", courtroom.CMRelease(sw))
	y += btnH + 14

	// Room roster with a per-row area-kick.
	c.Text.Label(x, y, "Players in this area:", uikit.ColTextDim)
	y += 22
	footerH := int32(36)
	a.drawCMRoster(sdl.Rect{X: x, Y: y, W: pw - 2*modDashIn, H: panel.Y + ph - footerH - 12 - y}, sw)

	fy := panel.Y + ph - footerH
	c.Text.LabelClipped(x, fy, pw-2*modDashIn, "Claim / leave CM with /cm · /uncm. Lock seals the area to newcomers.", uikit.ColTextDim)
}

// drawCMRoster lists the area's players with a per-row "Kick" for the detected server software.
func (a *App) drawCMRoster(r sdl.Rect, sw courtroom.ServerSoftware) {
	c := a.ctx
	c.Draw.Border(r, uikit.ColPanelHi)
	roster := a.rosterView()
	if len(roster) == 0 {
		c.Text.LabelClipped(r.X+6, r.Y+6, r.W-12, "No players in the live list yet.", uikit.ColTextDim)
		return
	}
	if !c.Input.Ctrl() {
		a.activeScreen().cmRosterScroll -= c.Input.WheelIn(r) * uikit.ScrollStepPx
	}
	contentH := int32(len(roster)) * modRosterRowH
	track := sdl.Rect{X: r.X + r.W - uikit.ScrollBarW, Y: r.Y, W: uikit.ScrollBarW, H: r.H}
	a.activeScreen().cmRosterScroll = c.Widgets.VScrollbar(uikit.ID("cmroster"), track, a.activeScreen().cmRosterScroll, contentH, r.H)
	clipPrev := c.Draw.PushClip(r)
	defer c.Draw.PopClip(clipPrev)
	rowY := r.Y - a.activeScreen().cmRosterScroll
	rowW := r.W - uikit.ScrollBarW - 4
	for i := range roster {
		p := roster[i]
		if rowY > r.Y+r.H {
			break
		}
		if rowY >= r.Y-modRosterRowH {
			rrow := sdl.Rect{X: r.X, Y: rowY, W: rowW, H: modRosterRowH - 2}
			if c.Input.Hovering(rrow) {
				c.Draw.Fill(rrow, uikit.ColPanelHi)
			}
			textW := rowW - 12
			// Per-row area-kick when the software supports it and the row has a UID.
			if cmd := courtroom.AreaKick(sw, p.uid); cmd != "" {
				kw := c.Text.Width("Kick") + 14
				kr := sdl.Rect{X: rrow.X + rowW - kw - 2, Y: rowY + (modRosterRowH-btnH)/2, W: kw, H: btnH}
				if c.Widgets.Button(uikit.ID("App.drawCMRoster/Kick").At(i), kr, "Kick") {
					a.sendModCommand(cmd)
				}
				textW = rowW - kw - 16
			}
			a.drawModRosterIdentity(p, rrow.X+6, rowY, textW, uikit.ColText)
		}
		rowY += modRosterRowH
	}
}
