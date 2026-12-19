package ui

import (
	"math/rand/v2"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// charSelectPlanned is how character select is laid out this frame.
type charSelectPlanned struct {
	lay *charSelectLayoutCache
	// grid is the theme's grid; when it isn't themed, the Wardrobe is the character select.
	grid charGridPlan
	// controls says the theme also places the controls, so AsyncAO's header row is left out.
	controls bool
}

// charSelectPlan lays character select out for a (w, h) window. It decides the controls with the grid at its full
// height, then starts the grid below AsyncAO's header when the theme can't place them.
func (a *App) charSelectPlan(w, h int32) charSelectPlanned {
	top := a.topChromeH()
	p := charSelectPlanned{lay: a.charSelectLayout(w, h)}
	p.grid = a.charSelectGridPlan(w, top, p.lay)
	p.controls = a.charSelectWidgetsThemed(p.lay, p.grid)
	if !p.controls {
		p.grid = a.charSelectGridPlan(w, top+pad+charSelectHeaderH, p.lay)
	}
	return p
}

func (a *App) drawCharSelect(w, h int32) {
	c := a.ctx
	// Under a theme the backdrop is blitted into AO2's fixed canvas so art and layout share one transform.
	plan := a.charSelectPlan(w, h)
	csLay, g, themedUI := plan.lay, plan.grid, plan.controls
	a.drawCharSelectBackdrop(w, h, csLay)
	// Drain preview parses here, or the goroutine blocks on its result channel and the portrait stays empty.
	a.pollPreviewEmotes()
	if !g.themed {
		a.ward.show = false // the Wardrobe is the screen itself here, not a window over it
	}
	if a.ward.show || !g.themed {
		a.drawWardrobePanel(w, h)
		return
	}
	// Content starts below the app-chrome band.
	hdrY := a.topChromeH() + pad

	// Status sits under AsyncAO's header row, or at the top-left of the grid without one.
	statusX, statusY := pad, hdrY+40
	if themedUI {
		statusX, statusY = g.view.X, g.view.Y
	}

	if themedUI {
		// Drawn above the session checks: a client stuck handshaking must still be able to leave.
		if a.drawCharSelectControls(csLay, g) {
			return
		}
	} else {
		c.Heading(pad, hdrY, a.charSelectTitle(), uikit.ColText)

		// Back takes the consistent top-right spot; Disconnect stays out of it and is danger-tinted.
		// Buttons lay out right to left.
		rightX := w - pad
		if a.activeState().room != nil {
			backW := int32(90)
			rightX -= backW
			if c.Button(uikit.ID("App.drawCharSelect/Back"), sdl.Rect{X: rightX, Y: hdrY, W: backW, H: btnH}, "Back") {
				a.screen = ScreenCourtroom
				return
			}
			rightX -= 8
		}
		dcW := int32(120)
		rightX -= dcW
		if c.ButtonCol(uikit.ID("App.drawCharSelect/Disconnect"), sdl.Rect{X: rightX, Y: hdrY, W: dcW, H: btnH}, "Disconnect", uikit.ColPanel, uikit.ColPanelHi, uikit.ColDanger, uikit.ColDanger) {
			a.requestDisconnect() // confirm first unless instant-disconnect is set
			return
		}
		rightX -= 8
		// Opens Help's Privacy tab.
		privW := int32(120)
		rightX -= privW
		if c.Button(uikit.ID("App.drawCharSelect/Privacy"), sdl.Rect{X: rightX, Y: hdrY, W: privW, H: btnH}, "Privacy") {
			a.prevScreen = ScreenCharSelect
			a.openHelp(1)
		}
		if a.charSelectReady() {
			rightX -= charSelectGap + charSelectWardrobeW
			a.charSelectWardrobeButton(uikit.ID("App.drawCharSelect/charSelectWardrobeButton"), sdl.Rect{X: rightX, Y: hdrY, W: charSelectWardrobeW, H: btnH})
		}
	}
	if a.activeState().sess == nil {
		c.Label(statusX, statusY, "Loading...", uikit.ColTextDim)
		return
	}
	if a.activeState().sess.Phase() != courtroom.PhaseReady {
		c.Label(statusX, statusY, "Handshaking with server...", uikit.ColTextDim)
		return
	}

	scr := a.activeScreen()
	if !themedUI {
		scr.charSearch, _ = c.TextField(uikit.ID("charsearch"), sdl.Rect{X: pad, Y: hdrY + 36, W: 230, H: fieldH}, scr.charSearch, "Search...")

		specX := pad + 240
		if c.Button(uikit.ID("App.drawCharSelect/Spectate"), sdl.Rect{X: specX, Y: hdrY + 36, W: 90, H: btnH}, "Spectate") {
			a.spectate()
			return
		}
		if a.warnActive() {
			c.LabelClipped(specX+200, hdrY+42, w-specX-200-pad, a.warnLine, uikit.ColDanger)
		}
	} else if a.warnActive() {
		// No header row to hang it from, so along the canvas bottom, off clip rather than area: Crop can run the canvas
		// off-window.
		c.LabelClipped(csLay.clip.X+pad, csLay.clip.Y+csLay.clip.H-charListRowH(a.fontLineH())-pad,
			csLay.clip.W-2*pad, a.warnLine, uikit.ColDanger)
	}

	query := a.activeScreen().charQ.get(scr.charSearch)
	showTaken := a.charSelectShowTaken(themedUI, csLay)

	a.ensureCharLower()
	rows := charListRows{chars: a.activeState().sess.Chars, lower: a.activeScreen().charLower}
	// The name column draws first so the selection is settled before the cells paint with it.
	if themedUI {
		a.drawCharNameList(csLay, rows, query, showTaken, g)
	}
	// Pre-count matches so the scrollbar knows the content height.
	matches := rows.matches(query, showTaken)
	scr.charScroll = a.charGridScroll(uikit.ID("charscroll"), g, scr.charScroll, matches)

	n := int32(0)
	// AO2 raises char_selector above every button (aocharbutton.cpp); paint it after the loop or the next cell covers
	// it.
	hoverCell := sdl.Rect{}
	// PushClip, not raw SetClipRect, so scrolled cells slide under the top bar and cannot be clicked or hovered there.
	prev := c.PushClip(g.view)
	for i := range a.activeState().sess.Chars {
		slot := &a.activeState().sess.Chars[i]
		if rows.hidden(i, query, showTaken) {
			continue
		}
		cell := g.cellAt(n, scr.charScroll)
		n++
		if g.visible(cell) { // only rows touching the viewport (no draw/hover through the bar)
			if c.Hovering(cell) {
				hoverCell = cell
			}
			a.drawCharCell(slot, cell, i)
			if i == scr.charListSel {
				// The name column's selection, shown on the grid too (charselectwidgets.go).
				c.Border(cell, uikit.ColStar)
			}
			if c.HoverPreview(uikit.ID(a.charHoverID(i)), cell) {
				// Parse the char.ini behind the portrait once per character: "normal" is only a convention, and packs
				// differ.
				// AssetType: CharSprite (preview)
				a.ensurePreviewEmotes(slot.Name)
				a.beginHoverPreview()
				a.setCharPortraitPreview(slot.Name)
			}
		}
	}
	if hoverCell.W > 0 {
		a.drawCharSelectorHalo(hoverCell, g.haloPx)
	}
	c.PopClip(prev)
	if a.previewBase != "" {
		a.drawSpritePreview(w, h, "") // character preview: no emote-name caption
		a.closeSpritePreviewOnLeave()
	}
}

func (a *App) drawCharCell(slot *courtroom.CharacterSlot, cell sdl.Rect, idx int) {
	c := a.ctx
	c.Fill(cell, uikit.ColPanel)
	base := a.activeState().urls.CharIcon(slot.Name)
	pn := a.drawingPane()
	if page, ok := a.cachedPage(&pn.iconPages, &pn.iconPagesGen, len(a.activeState().sess.Chars), idx, base); ok && len(page.Frames) > 0 {
		c.DrawTexture(page.Frames[0], cell)
	} else {
		// Not resident: demand it (visible, not speculation) and draw the initials placeholder.
		a.demandAsset(&pn.iconAsk, len(a.activeState().sess.Chars), idx, base, assets.AssetTypeCharIcon) // AssetType: CharIcon
		// AO2 also sets the character's name on the button with no char_icon (aocharbutton.cpp:55-58).
		// Centred off the cell.
		initial := slot.Name
		if len(initial) > 2 {
			initial = initial[:2]
		}
		c.Label(cell.X+cell.W/2-8, cell.Y+cell.H/2-8, initial, uikit.ColTextDim)
	}
	if slot.Taken {
		// AO2's char_taken is a full-cover child of the button (aocharbutton.cpp:14-17, :31-32); no art gets a scrim.
		if !a.drawCharOverlayArt(themeStemCharTaken, cell) {
			c.Fill(sdl.Rect{X: cell.X, Y: cell.Y, W: cell.W, H: cell.H}, sdl.Color{R: 0, G: 0, B: 0, A: 160})
			c.Label(cell.X+6, cell.Y+cell.H/2-8, "taken", uikit.ColDanger)
		}
	}
	// No caption on a theme's grid: it would print across the next row. AO2 uses a tooltip (charselect.cpp:304).
	c.Tooltip(cell, slot.Name)
	if a.ward.store != nil && cellFitsCornerChrome(cell) { // left off cells too small to carry it
		starR := sdl.Rect{X: cell.X + cell.W - charCellStarPx - charCellStarInsetPx, Y: cell.Y + charCellStarInsetPx, W: charCellStarPx, H: charCellStarPx}
		if a.drawSaveStar(uikit.ID("App.drawCharCell/drawSaveStar").At(idx), slot.Name, idx < len(a.activeScreen().charLower) && a.wardrobeHas(a.activeScreen().charLower[idx]), starR) {
			return
		}
	}
	press := c.Pressable(uikit.ID("App.drawCharCell/cell").At(idx), cell, uikit.PressOpts{})
	if press.Hover {
		a.warmCharINI(slot.Name) // pick = memory hit, not an RTT
	}
	if press.Clicked && !slot.Taken {
		a.pickCharacter(idx)
	}
}

// drawSaveStar draws the ★ that saves a character to the Wardrobe or removes it, and reports a click on it, which is
// consumed so it can't also pick the character. It works on taken characters too.
func (a *App) drawSaveStar(id uikit.WidgetID, name string, saved bool, starR sdl.Rect) bool {
	c := a.ctx
	c.FillRound(starR, charCellStarRad, sdl.Color{R: 0, G: 0, B: 0, A: charCellStarAlpha})
	col := uikit.ColTextDim
	if saved {
		col = uikit.ColStar
	}
	icon := sdl.Rect{X: starR.X + (starR.W-charCellStarIconPx)/2, Y: starR.Y + (starR.H-charCellStarIconPx)/2, W: charCellStarIconPx, H: charCellStarIconPx}
	c.Icon(uikit.IconStar, icon, col)
	press := c.Pressable(id.With(name).With("starR"), starR, uikit.PressOpts{})
	if press.Hover {
		if saved {
			c.Tooltip(starR, "★ Saved in your Wardrobe. Click to remove it")
		} else {
			c.Tooltip(starR, "★ Save to your Wardrobe")
		}
	}
	if !press.Clicked {
		return false
	}
	if saved {
		a.ward.store.Remove(name)
	} else {
		a.ward.store.Add([]string{name}, "")
	}
	c.TakeClick()
	return true
}

// charCellStarAlpha darkens the art under the ★.
const charCellStarAlpha uint8 = 130

// spectate joins the courtroom without a character.
func (a *App) spectate() {
	a.activeState().sess.PickCharacter(protocol.UnpairedCharID)
	a.enterCourtroom()
}

// randomChar swaps to a uniformly random untaken character other than the current one; reservoir sampling never
// allocates.
func (a *App) randomChar() {
	if a.activeState().sess == nil || len(a.activeState().sess.Chars) == 0 {
		return
	}
	cur := a.activeState().sess.MyCharID
	chosen, seen := -1, 0
	for i := range a.activeState().sess.Chars {
		if i == cur || a.activeState().sess.Chars[i].Taken {
			continue
		}
		seen++
		if rand.IntN(seen) == 0 { // reservoir: keep the i-th candidate w.p. 1/seen
			chosen = i
		}
	}
	if chosen < 0 {
		a.warnLine = clampLine("No free character to switch to.")
		a.warnAt = time.Now()
		return
	}
	a.pickCharacter(chosen)
	a.warnLine = clampLine("Random character: " + a.activeState().sess.Chars[chosen].Name)
	a.warnAt = time.Now()
}

// previewGripRect is the resize grip's hit rect, shared by the draw and the input handler.
func previewGripRect(frame sdl.Rect) sdl.Rect {
	return sdl.Rect{X: frame.X + frame.W - 16, Y: frame.Y + frame.H - previewCaptionH - 16, W: 16, H: 16}
}

// The preview box's top-right buttons: pop-out, pin and close, with rects shared by the draw and the input handler.
const (
	previewChromeBtn   = int32(18) // square px per chrome button
	previewChromeGap   = int32(2)  // inset from the frame edge, and between buttons
	previewChromeSlots = int32(3)  // pop-out + pin + close
	// previewChromeW is the width the name strip must keep clear of them.
	previewChromeW = previewChromeSlots * (previewChromeBtn + previewChromeGap)
)

// previewCloseRect is the right-most chrome button.
func previewCloseRect(frame sdl.Rect) sdl.Rect {
	return sdl.Rect{X: frame.X + frame.W - previewChromeBtn - previewChromeGap, Y: frame.Y + previewChromeGap, W: previewChromeBtn, H: previewChromeBtn}
}

// previewPinRect is immediately left of the close button.
func previewPinRect(frame sdl.Rect) sdl.Rect {
	r := previewCloseRect(frame)
	r.X -= previewChromeBtn + previewChromeGap
	return r
}

// previewDetachRect is left of the pin button, for the pop-out button.
func previewDetachRect(frame sdl.Rect) sdl.Rect {
	r := previewPinRect(frame)
	r.X -= previewChromeBtn + previewChromeGap
	return r
}

// noteScreenTransition runs once per Frame before handlePreviewInput and, on a screen switch, drops old hover-preview
// state.
// A surviving preview would be an invisible box whose stale rect eats input.
// It also owns lobby-entry auto-refresh below.
func (a *App) noteScreenTransition() {
	if a.screen == a.drawnScreen {
		return // settled frame: one int compare, nothing below runs (the lobby draw is 0-alloc-gated)
	}
	a.drawnScreen = a.screen
	a.applyProxyFields() // leaving Settings ends an edit of the manual proxy
	if a.previewInOwnWindow() {
		a.ctx.DisarmHoverPreview() // its window stays, whatever the main one shows
	} else {
		a.closeSpritePreview() // also clears the trigger id — no cross-screen dwell carry-over
	}
	a.previewFrameRect = sdl.Rect{}
	a.previewTriggerRect = sdl.Rect{}
	// Entry edge for auto-refresh, catching every path to the lobby here rather than at each a.screen = ScreenLobby.
	// Boot is not an edge (drawnScreen's zero value is ScreenLobby); the constructor's RefreshServers covers launch.
	if a.screen == ScreenLobby {
		// Drain a parked fetch first: otherwise RefreshServers' in-flight check would silently no-op and show the stale
		// list.
		a.pollLobbyFetch()
		if lobbyAutoRefreshDue(a.lastLobbyRefreshAt, a.now()) {
			a.RefreshServers()
		}
	}
}

// previewDragBottomReserve keeps the zoom buttons out of the drag-start region.
const previewDragBottomReserve = 22

// previewFenceLatch is the preview box's per-frame overlay block: the registry depth before publishing its footprint.
// Stored because it is published at the top of the courtroom pass, while the box paints near the bottom.
type previewFenceLatch struct {
	mark int  // registry depth before our publication (0 when nothing was published)
	on   bool // we published — so the draw must suspend it for its own widgets
}
