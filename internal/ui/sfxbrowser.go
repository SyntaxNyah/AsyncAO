package ui

import (
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// SFX Browser: opt-in modal that expands the IC-bar SFX dropdown. A streaming client can't list sounds/general/, so the
// set is starred favourites, this character's char.ini sounds, and a free-text name. Picking writes the same
// sfxChoiceIdx override as the dropdown.

var sfxBrowserInputID = uikit.ID("App.drawSfxBrowser")

const (
	sfxBrowserRowH = int32(28)
	sfxBrowserW    = int32(480)
	sfxBrowserH    = int32(460)
)

// toggleSfxBrowser opens or closes the browser; opening clears the stale query.
func (a *App) toggleSfxBrowser() {
	a.activeScreen().showSfxBrowser = !a.activeScreen().showSfxBrowser
	if a.activeScreen().showSfxBrowser {
		a.activeScreen().sfxBrowserQuery = ""
		a.activeScreen().sfxBrowserScroll = 0
	}
}

// selectSFXOverride points the IC-bar override at a sound name via sfxChoiceIdx: select it if listed, else append it.
// ensureSFXChoices drops the appended entry on a character switch, which suits a transient pick.
func (a *App) selectSFXOverride(name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	for i := 1; i < len(a.activeScreen().sfxChoices); i++ { // idx 0 is "SFX: auto" — never the override
		if strings.EqualFold(a.activeScreen().sfxChoices[i], name) {
			a.draftRef().SFXChoice = i
			return
		}
	}
	a.activeScreen().sfxChoices = append(a.activeScreen().sfxChoices, name)
	a.draftRef().SFXChoice = len(a.activeScreen().sfxChoices) - 1
}

// previewSFX plays a sound through the normal SFX channel; needs a connected origin (the lobby has no host).
func (a *App) previewSFX(name string) {
	name = strings.TrimSpace(name)
	if name == "" || a.activeState().urls.Origin() == "" {
		return
	}
	a.d.Audio.PlaySFX(a.activeState().urls.SFX(name), 0)
}

// sfxRowRightClickPreview auditions the dropdown row under the pointer without selecting it. It consumes the click so
// it doesn't reach the widget under the open list; row 0 ("SFX: auto", no name to play) is refused after that consume,
// because the consume belongs to every in-range row.
func (a *App) sfxRowRightClickPreview() {
	row, ok := a.ctx.Dropdowns.RowRightClicked(uikit.ID("sfxdd"))
	if !ok || row <= 0 || row >= len(a.activeScreen().sfxChoices) {
		return
	}
	a.previewSFX(a.activeScreen().sfxChoices[row]) // same origin guard: silent in the lobby
}

// sfxBrowserRow is one displayed sound: its name and whether it's currently starred.
type sfxBrowserRow struct {
	name string
	fav  bool
}

// sfxBrowserRows builds the list: starred favourites first, then this character's other emote sounds, filtered by the
// case-insensitive query. Allocates; runs only while the modal is open.
func (a *App) sfxBrowserRows() []sfxBrowserRow {
	q := strings.ToLower(strings.TrimSpace(a.activeScreen().sfxBrowserQuery))
	match := func(name string) bool { return q == "" || strings.Contains(strings.ToLower(name), q) }

	favs := a.d.Prefs.Load().SfxFavoritesList() // lowercased bare names
	seen := make(map[string]bool, len(favs)+len(a.activeScreen().sfxChoices))
	rows := make([]sfxBrowserRow, 0, len(favs)+len(a.activeScreen().sfxChoices))
	for _, f := range favs {
		seen[f] = true
		if match(f) {
			rows = append(rows, sfxBrowserRow{name: f, fav: true})
		}
	}
	a.ensureSFXChoices()                                    // make sure this character's sounds are populated
	for i := 1; i < len(a.activeScreen().sfxChoices); i++ { // skip idx 0 ("SFX: auto")
		name := a.activeScreen().sfxChoices[i]
		if seen[strings.ToLower(name)] { // already shown as a favourite
			continue
		}
		if match(name) {
			rows = append(rows, sfxBrowserRow{name: name, fav: false})
		}
	}
	return rows
}

func sfxBrowserRect(w, h int32) sdl.Rect {
	return sdl.Rect{X: (w - sfxBrowserW) / 2, Y: (h - sfxBrowserH) / 2, W: sfxBrowserW, H: sfxBrowserH}
}

// sfxBrowserFrame publishes the browser before the screen and keeps an outside press from clicking through.
func (a *App) sfxBrowserFrame(w, h int32) {
	if !a.activeScreen().showSfxBrowser {
		return
	}
	c := a.ctx
	if c.Layers.ModalOpen() {
		a.activeScreen().showSfxBrowser = false
		return
	}
	panel := sfxBrowserRect(w, h)
	c.Layers.Push(uikit.LayerPopover, sfxBrowserInputID, panel)
	c.Layers.Pop()
	if c.Input.TakePressOutside(panel) {
		a.activeScreen().showSfxBrowser = false
		c.Input.TakeClick()
	}
}

// drawSfxBrowser paints the modal: a search / free-text field, a "use the typed name" row, and a scrollable list.
func (a *App) drawSfxBrowser(w, h int32) {
	c := a.ctx
	c.Draw.Fill(sdl.Rect{X: 0, Y: 0, W: w, H: h}, sdl.Color{R: 0, G: 0, B: 0, A: 200}) // backdrop dim
	bw, bh := sfxBrowserW, sfxBrowserH
	panel := sfxBrowserRect(w, h)
	c.Layers.Push(uikit.LayerPopover, sfxBrowserInputID, panel)
	defer c.Layers.Pop()
	if c.Layers.EscFor(sfxBrowserInputID) {
		a.activeScreen().showSfxBrowser = false
		return
	}
	// A press on the dimmed backdrop closes; a press inside is handled by the widgets below.
	if c.Input.TakePressOutside(panel) {
		a.activeScreen().showSfxBrowser = false
		c.Input.TakeClick()
		return
	}
	c.Draw.Fill(panel, uikit.ColPanel)
	c.Draw.Border(panel, uikit.ColAccent)
	x := panel.X + 16
	innerW := bw - 32

	c.Text.Heading(x, panel.Y+12, "SFX Browser", uikit.ColText)
	if c.Widgets.Button(uikit.ID("App.drawSfxBrowser/Close"), sdl.Rect{X: panel.X + bw - 16 - 64, Y: panel.Y + 12, W: 64, H: btnH}, "Close") {
		a.activeScreen().showSfxBrowser = false
		return
	}

	y := panel.Y + 46
	a.activeScreen().sfxBrowserQuery, _ = c.Fields.TextField(uikit.ID("sfxquery"), sdl.Rect{X: x, Y: y, W: innerW, H: fieldH}, a.activeScreen().sfxBrowserQuery, "search sounds — or type any sound name…")
	y += fieldH + 6

	// Free-text row: Use / preview / star the exact typed name; hidden when the query is already an exact list entry.
	typed := strings.TrimSpace(a.activeScreen().sfxBrowserQuery)
	if typed != "" && !a.sfxBrowserHasExact(typed) {
		rowR := sdl.Rect{X: x, Y: y, W: innerW, H: sfxBrowserRowH}
		a.drawSfxRow(uikit.ID("App.drawSfxBrowser/drawSfxRow").With(typed), rowR, typed, a.d.Prefs.Load().IsSfxFavorite(typed), "Use “"+typed+"”")
		y += sfxBrowserRowH + 4
	}

	c.Text.Label(x, y, "Favourites ★ and this character's sounds:", uikit.ColTextDim)
	y += 20

	listR := sdl.Rect{X: x, Y: y, W: innerW, H: panel.Y + bh - 16 - y}
	rows := a.sfxBrowserRows()
	if len(rows) == 0 {
		c.Text.LabelClipped(listR.X+4, listR.Y+6, listR.W-8, "No matches. Type a sound name above to use it directly.", uikit.ColTextDim)
		c.Input.Pressable(sfxBrowserInputID.With("panel"), panel, uikit.PressOpts{})
		return
	}
	c.Draw.Border(listR, uikit.ColPanelHi)
	if !c.Input.Ctrl() {
		a.activeScreen().sfxBrowserScroll -= c.Input.WheelIn(listR) * uikit.ScrollStepPx
	}
	contentH := int32(len(rows)) * sfxBrowserRowH
	track := sdl.Rect{X: listR.X + listR.W - uikit.ScrollBarW, Y: listR.Y, W: uikit.ScrollBarW, H: listR.H}
	a.activeScreen().sfxBrowserScroll = c.Widgets.VScrollbar(uikit.ID("sfxbrowserlist"), track, a.activeScreen().sfxBrowserScroll, contentH, listR.H)
	clipPrev := c.Draw.PushClip(listR)
	rowW := listR.W - uikit.ScrollBarW - 4
	rowY := listR.Y - a.activeScreen().sfxBrowserScroll
	for i := range rows {
		if rowY > listR.Y+listR.H {
			break
		}
		if rowY >= listR.Y-sfxBrowserRowH {
			a.drawSfxRow(uikit.ID("App.drawSfxBrowser/drawSfxRow/").With(rows[i].name), sdl.Rect{X: listR.X, Y: rowY, W: rowW, H: sfxBrowserRowH}, rows[i].name, rows[i].fav, "")
		}
		rowY += sfxBrowserRowH
	}
	c.Draw.PopClip(clipPrev)
	c.Input.Pressable(sfxBrowserInputID.With("panel"), panel, uikit.PressOpts{})
}

// sfxBrowserHasExact reports whether a name is already an exact (case-insensitive) list entry, so the free-text row
// doesn't duplicate it.
func (a *App) sfxBrowserHasExact(name string) bool {
	for _, r := range a.sfxBrowserRows() {
		if strings.EqualFold(r.name, name) {
			return true
		}
	}
	return false
}

// drawSfxRow paints one row: a star toggle, a preview button, and the name, whose click Uses the sound and closes the
// browser. The buttons consume their click so the body Use doesn't also fire. useLabel replaces the name.
func (a *App) drawSfxRow(id uikit.WidgetID, r sdl.Rect, name string, fav bool, useLabel string) {
	c := a.ctx
	if c.Input.Hovering(r) {
		c.Draw.Fill(r, uikit.ColPanelHi)
	}
	consumed := false

	star := sdl.Rect{X: r.X + 4, Y: r.Y + (r.H-20)/2, W: 26, H: 20}
	starTxt := "☆" // the glyph alone conveys starred (★) vs not (☆)
	if fav {
		starTxt = "★"
	}
	if c.Widgets.Button(id.With("star"), star, starTxt) {
		a.d.Prefs.ToggleSfxFavorite(name)
		consumed = true
	}

	play := sdl.Rect{X: star.X + star.W + 4, Y: r.Y + (r.H-20)/2, W: 30, H: 20}
	if c.Widgets.Button(id.With("play"), play, "▶") {
		a.previewSFX(name)
		consumed = true
	}

	labelX := play.X + play.W + 8
	label := name
	if useLabel != "" {
		label = useLabel
	}
	c.Text.LabelClipped(labelX, r.Y+(r.H-14)/2, r.X+r.W-labelX-4, label, uikit.ColText)
	body := c.Input.Pressable(id.With("r"), r, uikit.PressOpts{})
	// Right-click auditions without using, via previewSFX; consumed so it can't reach the backdrop's close-on-click.
	if c.Input.Hovering(r) && c.Input.RightClicked() {
		c.Input.TakeRightClick()
		a.previewSFX(name)
		return
	}
	if !consumed && body.Clicked {
		a.selectSFXOverride(name)
		a.warnLine = clampLine("SFX for your next message: " + name)
		a.warnAt = a.now()
		a.activeScreen().showSfxBrowser = false
	}
}
