package ui

import (
	"math/rand/v2"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/helper/value"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/scene"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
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
		c.Heading(pad, hdrY, a.charSelectTitle(), ColText)

		// Back takes the consistent top-right spot; Disconnect stays out of it and is danger-tinted.
		// Buttons lay out right to left.
		rightX := w - pad
		if a.activeState().room != nil {
			backW := int32(90)
			rightX -= backW
			if c.Button(sdl.Rect{X: rightX, Y: hdrY, W: backW, H: btnH}, "Back") {
				a.screen = ScreenCourtroom
				return
			}
			rightX -= 8
		}
		dcW := int32(120)
		rightX -= dcW
		if c.ButtonCol(sdl.Rect{X: rightX, Y: hdrY, W: dcW, H: btnH}, "Disconnect", ColPanel, ColPanelHi, ColDanger, ColDanger) {
			a.requestDisconnect() // confirm first unless instant-disconnect is set
			return
		}
		rightX -= 8
		// Opens Help's Privacy tab.
		privW := int32(120)
		rightX -= privW
		if c.Button(sdl.Rect{X: rightX, Y: hdrY, W: privW, H: btnH}, "Privacy") {
			a.prevScreen = ScreenCharSelect
			a.openHelp(1)
		}
		if a.charSelectReady() {
			rightX -= charSelectGap + charSelectWardrobeW
			a.charSelectWardrobeButton(sdl.Rect{X: rightX, Y: hdrY, W: charSelectWardrobeW, H: btnH})
		}
	}
	if a.activeState().sess == nil {
		c.Label(statusX, statusY, "Loading...", ColTextDim)
		return
	}
	if a.activeState().sess.Phase() != courtroom.PhaseReady {
		c.Label(statusX, statusY, "Handshaking with server...", ColTextDim)
		return
	}

	scr := a.activeScreen()
	if !themedUI {
		scr.charSearch, _ = c.TextField("charsearch", sdl.Rect{X: pad, Y: hdrY + 36, W: 230, H: fieldH}, scr.charSearch, "Search...")

		specX := pad + 240
		if c.Button(sdl.Rect{X: specX, Y: hdrY + 36, W: 90, H: btnH}, "Spectate") {
			a.spectate()
			return
		}
		if a.warnActive() {
			c.LabelClipped(specX+200, hdrY+42, w-specX-200-pad, a.warnLine, ColDanger)
		}
	} else if a.warnActive() {
		// No header row to hang it from, so along the canvas bottom, off clip rather than area: Crop can run the canvas
		// off-window.
		c.LabelClipped(csLay.clip.X+pad, csLay.clip.Y+csLay.clip.H-charListRowH(a.fontLineH())-pad,
			csLay.clip.W-2*pad, a.warnLine, ColDanger)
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
	scr.charScroll = a.charGridScroll("charscroll", g, scr.charScroll, matches)

	n := int32(0)
	// AO2 raises char_selector above every button (aocharbutton.cpp); paint it after the loop or the next cell covers
	// it.
	hoverCell := sdl.Rect{}
	// pushClip, not raw SetClipRect, so scrolled cells slide under the top bar and cannot be clicked or hovered there.
	prev, had := c.pushClip(g.view)
	for i := range a.activeState().sess.Chars {
		slot := &a.activeState().sess.Chars[i]
		if rows.hidden(i, query, showTaken) {
			continue
		}
		cell := g.cellAt(n, scr.charScroll)
		n++
		if g.visible(cell) { // only rows touching the viewport (no draw/hover through the bar)
			if c.hovering(cell) {
				hoverCell = cell
			}
			a.drawCharCell(slot, cell, i)
			if i == scr.charListSel {
				// The name column's selection, shown on the grid too (charselectwidgets.go).
				c.Border(cell, ColStar)
			}
			if c.HoverPreview(a.charHoverID(i), cell) {
				// Parse the char.ini behind the portrait once per character: "normal" is only a convention, and packs
				// differ.
				// AssetType: CharSprite (preview)
				a.ensurePreviewEmotes(slot.Name)
				a.setCharPortraitPreview(slot.Name)
			}
		}
	}
	if hoverCell.W > 0 {
		a.drawCharSelectorHalo(hoverCell, g.haloPx)
	}
	c.popClip(prev, had)
	if a.previewBase != "" {
		a.drawSpritePreview(w, h, "") // character preview: no emote-name caption
		a.closeSpritePreviewOnLeave()
	}
}

func (a *App) drawCharCell(slot *courtroom.CharacterSlot, cell sdl.Rect, idx int) {
	c := a.ctx
	c.Fill(cell, ColPanel)
	base := a.activeState().urls.CharIcon(slot.Name)
	pn := a.drawingPane()
	if page, ok := a.cachedPage(&pn.iconPages, &pn.iconPagesGen, len(a.activeState().sess.Chars), idx, base); ok && len(page.Frames) > 0 {
		// Shared scratch, since &cell into cgo would heap-allocate per visible cell.
		// SDL copies the rect and never retains it.
		c.cgoRect = cell
		c.copy(page.Frames[0], nil, &c.cgoRect)
	} else {
		// Not resident: demand it (visible, not speculation) and draw the initials placeholder.
		a.demandAsset(&pn.iconAsk, len(a.activeState().sess.Chars), idx, base, assets.AssetTypeCharIcon) // AssetType: CharIcon
		// AO2 also sets the character's name on the button with no char_icon (aocharbutton.cpp:55-58).
		// Centred off the cell.
		initial := slot.Name
		if len(initial) > 2 {
			initial = initial[:2]
		}
		c.Label(cell.X+cell.W/2-8, cell.Y+cell.H/2-8, initial, ColTextDim)
	}
	if slot.Taken {
		// AO2's char_taken is a full-cover child of the button (aocharbutton.cpp:14-17, :31-32); no art gets a scrim.
		if !a.drawCharOverlayArt(themeStemCharTaken, cell) {
			c.Fill(sdl.Rect{X: cell.X, Y: cell.Y, W: cell.W, H: cell.H}, sdl.Color{R: 0, G: 0, B: 0, A: 160})
			c.Label(cell.X+6, cell.Y+cell.H/2-8, "taken", ColDanger)
		}
	}
	// No caption on a theme's grid: it would print across the next row. AO2 uses a tooltip (charselect.cpp:304).
	c.Tooltip(cell, slot.Name)
	if a.ward.store != nil && cellFitsCornerChrome(cell) { // left off cells too small to carry it
		starR := sdl.Rect{X: cell.X + cell.W - charCellStarPx - charCellStarInsetPx, Y: cell.Y + charCellStarInsetPx, W: charCellStarPx, H: charCellStarPx}
		if a.drawSaveStar(slot.Name, idx < len(a.activeScreen().charLower) && a.wardrobeHas(a.activeScreen().charLower[idx]), starR) {
			return
		}
	}
	if c.hovering(cell) {
		a.warmCharINI(slot.Name) // pick = memory hit, not an RTT
		if c.clicked && !slot.Taken {
			a.pickCharacter(idx)
		}
	}
}

// drawSaveStar draws the ★ that saves a character to the Wardrobe or removes it, and reports a click on it, which is
// consumed so it can't also pick the character. It works on taken characters too.
func (a *App) drawSaveStar(name string, saved bool, starR sdl.Rect) bool {
	c := a.ctx
	c.FillRound(starR, charCellStarRad, sdl.Color{R: 0, G: 0, B: 0, A: charCellStarAlpha})
	col := ColTextDim
	if saved {
		col = ColStar
	}
	icon := sdl.Rect{X: starR.X + (starR.W-charCellStarIconPx)/2, Y: starR.Y + (starR.H-charCellStarIconPx)/2, W: charCellStarIconPx, H: charCellStarIconPx}
	c.Icon(iconShapeStar, icon, col)
	if !c.hovering(starR) {
		return false
	}
	if saved {
		c.Tooltip(starR, "★ Saved in your Wardrobe. Click to remove it")
	} else {
		c.Tooltip(starR, "★ Save to your Wardrobe")
	}
	if !c.ClickedIn(starR) {
		return false
	}
	if saved {
		a.ward.store.Remove(name)
	} else {
		a.ward.store.Add([]string{name}, "")
	}
	c.clicked = false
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

// drawSpritePreview shows the previewed sprite, captioned with name when it is not empty.
func (a *App) drawSpritePreview(w, h int32, name string) {
	c := a.ctx
	if a.previewIsOut() && a.drawnPopup == nil { // its own window draws it (popupwindow.go)
		a.previewOutName, a.previewFrameRect = name, sdl.Rect{}
		return
	}
	// fenceSpritePreview would also block this box's own buttons, so suspend it for them.
	// Mark-scoped, so anything published after us, like the compact toolbox, still occludes us.
	prevOwner := c.pushOverlayOwner(a.previewOwnerMark())
	defer c.popOverlayOwner(prevOwner)
	page, ok := a.d.Store.Get(a.previewBase)
	ready := ok && len(page.Frames) > 0
	if !ready {
		a.previewFrameRect = sdl.Rect{} // no box this frame — no phantom wheel/drag target
		return
	}
	if ready && len(page.Frames) > 1 {
		// The box loops on the wall clock, so report animating only while drawn; an orphaned preview must not hold the
		// pace.
		a.NoteAnimating()
	}
	// Every character previews at the same height, the setting or this session's resized value; width follows the
	// aspect.
	boxH := a.previewUserH
	if boxH == 0 {
		boxH = int32(a.d.Prefs.Load().PreviewHeightPx())
	}
	pw, ph := boxH, boxH // placeholder box while the next sprite streams in
	if ready {
		// Restart the loop per pick so animated idles play instead of freezing on frame 0.
		if a.previewBase != a.previewFor {
			a.previewFor = a.previewBase
			a.previewAt = time.Now()
			a.previewZoom = 1 // a new sprite starts unzoomed
		}
		srcW, srcH := page.W, page.H
		if srcW < 1 {
			srcW = 1
		}
		if srcH < 1 {
			srcH = 1
		}
		ph = boxH
		pw = srcW * ph / srcH
		if pw > previewMaxW { // ultra-wide art: cap the width, let the height follow
			pw = previewMaxW
			ph = srcH * pw / srcW
		}
		if maxW := w - 4*pad; maxW > previewMinW && pw > maxW {
			pw = maxW // a big default (up to 720 tall now) must still fit a small window
			ph = srcH * pw / srcW
		}
		if pw < previewMinW {
			pw = previewMinW
		}
	}
	// Default centred right, shifted by drag and clamped to the window; bottom-right would cover the IC bar.
	capH := ph + previewCaptionH
	baseX, baseY := w-pw-pad*2, (h-capH)/2
	hiX, hiY := w-pw-pad, h-capH-pad
	if hiX < pad {
		hiX = pad
	}
	if hiY < pad {
		hiY = pad
	}
	dst := sdl.Rect{X: value.Clamp(baseX+a.previewOffX, pad, hiX), Y: value.Clamp(baseY+a.previewOffY, pad, hiY), W: pw, H: ph}
	frame := sdl.Rect{X: dst.X - 4, Y: dst.Y - 4, W: dst.W + 8, H: dst.H + 8 + previewCaptionH}
	a.previewFrameRect = frame // cached for handlePreviewInput (wheel zoom + drag + resize)
	c.Fill(frame, ColPanel)
	c.Border(frame, ColAccent)
	if ready {
		tex := page.Frames[pageFrameLoop(page, a.now().Sub(a.previewAt))]
		if a.previewZoom > 1 {
			// Magnifier: blit a window of the sprite centred on the cursor, so moving the mouse pans.
			zw, zh := page.W/int32(a.previewZoom), page.H/int32(a.previewZoom)
			if zw < 1 {
				zw = 1
			}
			if zh < 1 {
				zh = 1
			}
			a.applyPreviewScaleMode(page, zh, dst.H)
			relX := float64(c.mouseX-dst.X) / float64(dst.W)
			relY := float64(c.mouseY-dst.Y) / float64(dst.H)
			relX = value.Clamp(relX, 0, 1)
			relY = value.Clamp(relY, 0, 1)
			src := sdl.Rect{X: value.Clamp(int32(relX*float64(page.W))-zw/2, 0, page.W-zw), Y: value.Clamp(int32(relY*float64(page.H))-zh/2, 0, page.H-zh), W: zw, H: zh}
			c.copy(tex, &src, &dst)
		} else {
			a.applyPreviewScaleMode(page, page.H, dst.H)
			c.copy(tex, nil, &dst)
		}
		a.drawPreviewZoom(frame, page.W, page.H, dst.H)
		// Resize grip at the image's bottom-right, above the caption; handlePreviewInput does the drag.
		gr := previewGripRect(frame)
		for i := int32(0); i < 3; i++ {
			c.Fill(sdl.Rect{X: gr.X + 3 + i*3, Y: gr.Y + gr.H - 3 - i*3, W: 2, H: 2}, ColAccent)
			c.Fill(sdl.Rect{X: gr.X + gr.W - 3 - i*3, Y: gr.Y + 3 + i*3, W: 2, H: 2}, ColAccent)
		}
		c.Tooltip(gr, "Drag to resize the preview")
	} else {
		c.LabelClipped(dst.X+4, dst.Y+dst.H/2-8, dst.W-8, "loading…", ColTextDim)
	}
	// The chrome paints after the blit, or the sprite would cover buttons that remain clickable.
	// Emote-name strip: skipped with no name (character previews).
	if name != "" {
		strip := sdl.Rect{X: frame.X, Y: frame.Y, W: frame.W, H: previewNameStripH}
		c.Fill(strip, sdl.Color{R: 0, G: 0, B: 0, A: 205})
		// Always reserve the chrome width: the pin button is always there.
		c.LabelClipped(strip.X+4, strip.Y+3, frame.W-8-previewChromeW, name, ColAccent)
	}
	if a.d.OpenPopup != nil {
		a.drawPopupButton(popupPreview, previewDetachRect(frame))
	}
	// Pin toggle, lit accent while pinned.
	pinB := previewPinRect(frame)
	pinBg := ColPanelHi
	if a.previewIsPinned() {
		pinBg = ColAccent
	}
	c.Fill(pinB, pinBg)
	drawToolIcon(c, iconPin, pinB, ColText)
	c.Tooltip(pinB, "Pin the preview open. This also sets it to stay pinned by default — unpin to turn that off.")
	// Close always draws: unpinned it matches a body click, pinned it is the only exit.
	closeB := previewCloseRect(frame)
	c.Fill(closeB, ColPanelHi)
	c.Label(closeB.X+5, closeB.Y+1, "x", ColText)
	c.Tooltip(closeB, "Close the preview")
}

// previewScaling is the char.ini filter of the character behind one preview base; settled once its char.ini answered.
type previewScaling struct {
	base, char string
	mode       scene.ScalingMode
	settled    bool
}

// notePreviewChar records whose sprite the preview now shows; idempotent, as the portrait preview is set every frame.
func (a *App) notePreviewChar(char string) {
	if a.previewScaling.base == a.previewBase && a.previewScaling.char == char {
		return
	}
	a.previewScaling = previewScaling{base: a.previewBase, char: char}
}

// applyPreviewScaleMode gives a character preview the courtroom's filter, which the page otherwise only gets once the
// sprite is on stage (#88). Other previews keep the filter they have.
func (a *App) applyPreviewScaleMode(page *render.TexturePage, nativeH, targetH int32) {
	ps := &a.previewScaling
	if ps.base != a.previewBase {
		return
	}
	if !ps.settled {
		m := a.charMetaFor(a.activeState().urls, ps.char)
		ps.mode, ps.settled = m.scaling, m.done
	}
	user := scene.ScalingMode(a.d.Prefs.SpriteScalingMode())
	page.ApplyScaleMode(a.ctx.Ren, render.SpriteScaleMode(user, ps.mode, nativeH, targetH))
}

// previewGripRect is the resize grip's hit rect, shared by the draw and the input handler.
func previewGripRect(frame sdl.Rect) sdl.Rect {
	return sdl.Rect{X: frame.X + frame.W - 16, Y: frame.Y + frame.H - previewCaptionH - 16, W: 16, H: 16}
}

// The preview box's top-right buttons: pop-out, pin and close, with rects shared by the draw and the input handler.
const (
	previewChromeBtn   = int32(18) // square px per chrome button
	previewChromeGap   = int32(2)  // inset from the frame edge, and between buttons
	previewChromeSlots = int32(3)  // pop-out + pin + close (preview-window-wire)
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

// previewIsPinned is the box's stays-open state: the session flag, the preference, or its own window.
func (a *App) previewIsPinned() bool {
	return a.previewPinned || a.d.Prefs.Load().PreviewPinned || a.previewIsOut()
}

// togglePreviewPin flips both flag and preference; clearing the flag alone would leave a pref-pinned box up.
func (a *App) togglePreviewPin() {
	on := !a.previewIsPinned()
	a.previewPinned = on
	a.d.Prefs.Update(func(sn *config.Settings) { sn.PreviewPinned = on })
}

// dismissPreviewOnClick is the click dismiss for surfaces off the hover corridor; it honours the pin and disarms the
// dwell.
func (a *App) dismissPreviewOnClick() {
	if a.ctx.clicked && !a.previewIsPinned() {
		a.closeSpritePreview()
	}
}

// closeSpritePreviewOnLeave dismisses the hover preview, which opens on a cell but lives elsewhere on screen.
// Until the cursor reaches the box it survives over the cell, box or corridor between; after, leaving it closes it.
// Any click also dismisses.
func (a *App) closeSpritePreviewOnLeave() {
	c := a.ctx
	if a.previewIsPinned() {
		return // pinned: the box stays open until its x is clicked (handlePreviewInput)
	}
	// A gesture owns the box: hovering() reads false while the pointer is blocked, which would close it on the first
	// frame.
	if a.previewDrag || a.previewResize {
		a.previewEntered = true
		return
	}
	if c.clicked {
		a.closeSpritePreview()
		return
	}
	overBox := c.hovering(a.previewFrameRect)
	// hoverID goes stale when the trigger stops drawing, so a bare id would hold close-on-leave open forever.
	overTrigger := c.hoverID != "" && c.hovering(c.hoverRect)
	if overTrigger && !overBox {
		a.previewEntered = false           // back on a cell → (re)enter the travel phase
		a.previewTriggerRect = c.hoverRect // remember it so the corridor spans cell→box
	}
	if overBox {
		a.previewEntered = true
	}
	switch {
	case a.previewEntered:
		if !overBox && !overTrigger {
			a.closeSpritePreview() // used the box, then left it → close
		}
	case overTrigger || overBox || c.hovering(unionRect(a.previewTriggerRect, a.previewFrameRect)):
		// still on the cell, the box, or the corridor between them → keep it up to travel
	default:
		a.closeSpritePreview() // strayed off the travel path → close
	}
}

// closeSpritePreview tears down the hover-preview box and resets its travel state.
func (a *App) closeSpritePreview() {
	a.previewBase = ""
	a.previewEntered = false
	a.previewPinned = false
	// Disarm the dwell: with the pointer still on the trigger, the elapsed hoverSince would reopen it next frame.
	a.ctx.hoverID = ""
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
	if a.previewIsOut() {
		a.ctx.hoverID = "" // its window stays, whatever the main one shows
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

// unionRect is the smallest rect covering both; a zero-area rect contributes nothing.
func unionRect(a, b sdl.Rect) sdl.Rect {
	if a.W <= 0 || a.H <= 0 {
		return b
	}
	if b.W <= 0 || b.H <= 0 {
		return a
	}
	x0, y0 := min(a.X, b.X), min(a.Y, b.Y)
	x1, y1 := max(a.X+a.W, b.X+b.W), max(a.Y+a.H, b.Y+b.H)
	return sdl.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

// previewDragBottomReserve keeps the zoom buttons out of the drag-start region.
const previewDragBottomReserve = 22

// previewFenceLatch is the preview box's per-frame overlay block: the registry depth before publishing its footprint.
// Stored because it is published at the top of the courtroom pass, while the box paints near the bottom.
type previewFenceLatch struct {
	mark int  // registry depth before our publication (0 when nothing was published)
	on   bool // we published — so the draw must suspend it for its own widgets
}

// fenceSpritePreview publishes the box's footprint as an overlay block, so a click on it does not also fire rows
// beneath.
// Call after fenceCompactToolbox: the toolbox paints above the preview, so its mark-scoped suspend must cover this too.
// The footprint is last frame's rect; the box appears after a hover dwell, and a drag blocks the whole pointer instead.
func (a *App) fenceSpritePreview() {
	c := a.ctx
	a.previewFence = previewFenceLatch{mark: c.overlayFenceMark()}
	// No preview up or drawn last frame: nothing is painted there to block.
	if a.previewBase == "" || a.previewFrameRect.W <= 0 || a.previewFrameRect.H <= 0 {
		return
	}
	c.fenceOverlay(a.previewFrameRect)
	a.previewFence.on = true
}
