package ui

// Case notebook UI: the Notes tab; pins come from the IC log, the evidence panel or the input here, stored per server.

import (
	"strings"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// pinNote adds one line to the current server's notebook; a no-op before the off-thread load lands.
func (a *App) pinNote(line string) {
	if a.activeState().notebook == nil {
		return
	}
	a.activeState().notebook.Add(line)
	a.pushDebug("notebook: pinned " + clampLine(line))
	a.warnLine = "Pinned to notebook (Notes tab)"
	a.warnAt = time.Now()
}

// pollNotebook lands a load on the session or parked tab whose key matches, so a tab switch cannot cross notebooks.
func (a *App) pollNotebook() {
	select {
	case res := <-a.notebookRes:
		if res.key == a.activeState().serverKey {
			a.activeState().notebook = res.nb
			return
		}
		for i, t := range a.tabs {
			if i != a.activeTab && t.state.serverKey == res.key {
				t.state.notebook = res.nb
				return
			}
		}
		// The owning tab was closed: drop.
	default:
	}
}

// drawNotesTab renders the wrapped notebook list, per-row delete, the free-form input and a copy-all button.
func (a *App) drawNotesTab(id uikit.WidgetID, r sdl.Rect) {
	// The whole panel follows the user's font pick, or nothing does.
	defer a.ctx.Fonts.PopPanel(a.ctx.Fonts.PushPanel(a.elemChromeFont(uikit.ElemNotes, a.logPct)))
	c := a.ctx
	if a.activeState().notebook == nil {
		c.Text.Label(r.X+4, r.Y+4, "Notebook loading...", uikit.ColTextDim)
		return
	}

	const inputH = 26
	list := sdl.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H - inputH - 6}
	// Lines() copies, so take a snapshot only when the notebook changed.
	if rev := a.activeState().notebook.Rev(); a.activeScreen().noteCache == nil || rev != a.activeScreen().noteCacheRev {
		a.activeScreen().noteCache, a.activeScreen().noteCacheRev = a.activeState().notebook.Lines(), rev
	}
	lines := a.activeScreen().noteCache
	// Resolved through the per-element table so the user's Settings override reaches it.
	font := a.elemFont(uikit.ElemNotes, a.logPct)
	lineH := int32(font.Height()) + 4
	wrapW := list.W - uikit.ScrollBarW - scrollBarGap - 18 // room for the ✕ hit zone
	contentH := int32(len(lines)) * lineH
	track := sdl.Rect{X: list.X + list.W - uikit.ScrollBarW, Y: list.Y, W: uikit.ScrollBarW, H: list.H}
	if !c.Input.Ctrl() {
		a.activeScreen().noteScroll -= c.Input.WheelIn(list) * uikit.ScrollStepPx
	}
	if maxScroll := contentH - list.H; maxScroll > 0 && a.activeScreen().noteScroll >= maxScroll-lineH {
		a.activeScreen().noteScroll = maxScroll
	}
	a.activeScreen().noteScroll = c.Widgets.VScrollbar(uikit.ID("notescroll"), track, a.activeScreen().noteScroll, contentH, list.H)

	if len(lines) == 0 {
		c.Text.Label(list.X+4, list.Y+4, "No pins yet — right-click an IC log line,", uikit.ColTextDim)
		c.Text.Label(list.X+4, list.Y+4+lineH, "Pin evidence, or type a note below.", uikit.ColTextDim)
	}
	clipPrev := c.Draw.PushClip(list) // scrollback only; restored before the input row
	y := list.Y - a.activeScreen().noteScroll
	removeIdx := -1
	for i, line := range lines {
		if y >= list.Y+list.H {
			break
		}
		if y >= list.Y-lineH {
			row := sdl.Rect{X: list.X, Y: y, W: list.W - uikit.ScrollBarW, H: lineH}
			if c.Input.Hovering(row) {
				c.Draw.Fill(row, uikit.ColPanelHi)
				// ✕ on the hovered row only — zero chrome at rest.
				x := sdl.Rect{X: row.X + row.W - 16, Y: y + 1, W: 14, H: lineH - 2}
				c.Text.Label(x.X+3, y+2, "✕", uikit.ColDanger)
				if c.Input.Pressable(id.With("x").At(i), x, uikit.PressOpts{}).Clicked {
					removeIdx = i
				}
			}
			c.Text.LabelClippedFont(a.elemFontFor(uikit.ElemNotes, a.logPct, line), list.X+2, y+2, wrapW, line, uikit.ColText, false)
		}
		y += lineH
	}
	c.Draw.PopClip(clipPrev)
	if removeIdx >= 0 {
		a.activeState().notebook.Remove(removeIdx)
	}

	iy := r.Y + r.H - inputH
	const copyW = 52
	var add bool
	a.activeScreen().noteInput, add = c.Fields.TextField(uikit.ID("noteadd"), sdl.Rect{X: r.X, Y: iy, W: r.W - copyW - 6, H: inputH}, a.activeScreen().noteInput, "Add a note... (Enter)")
	if add && strings.TrimSpace(a.activeScreen().noteInput) != "" {
		a.activeState().notebook.Add(a.activeScreen().noteInput)
		a.activeScreen().noteInput = ""
	}
	if c.Widgets.Button(id.With("Copy"), sdl.Rect{X: r.X + r.W - copyW, Y: iy, W: copyW, H: inputH}, "Copy") {
		_ = sdl.SetClipboardText(strings.Join(lines, "\r\n"))
	}
}
