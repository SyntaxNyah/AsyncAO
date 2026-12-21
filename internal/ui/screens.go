package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/helper/value"
	"github.com/SyntaxNyah/AsyncAO/internal/scene"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	pad      int32 = 8 // base unit, rebased ~0.8 toward classic-Windows compactness (was 10)
	rowH     int32 = 22
	fieldH   int32 = 21
	btnH     int32 = 22
	iconCell int32 = 64
	// previewZoomMax caps the preview magnifier (× the fit scale).
	previewZoomMax = 8
	// Every character previews at the same height (config.Settings.PreviewHeightPx); the corner grip resizes per
	// session within [previewMinH, previewMaxH]. previewMaxW / previewMinW keep extreme aspects on screen.
	previewMinH     int32 = config.MinPreviewHeightPx
	previewMaxH     int32 = config.MaxPreviewHeightPx
	previewMaxW     int32 = 960 // fits 4:3 art at the 720 px height cap (was 560; the window clamp still applies)
	previewMinW     int32 = 48
	previewCaptionH int32 = 20
	// previewNameStripH is the top-of-box emote-name caption band, one text row high.
	previewNameStripH int32 = 18
	// emoteBtnCell matches AO2's 40×40 emotions/button<N> art.
	emoteBtnCell int32 = 40
	// emoteTextCellW is the fixed cell width for text-mode emote chips, so they page in the same grid as image chips.
	emoteTextCellW int32 = 104
	// scrollBarGap separates the scrollbar lane from the list beside it.
	scrollBarGap int32 = 6
	// cleanOOCMinH floors the new-layout OOC box and the IC log above it; cleanGapPx is the gap between stacked panels.
	cleanOOCMinH int32 = 96
	cleanGapPx   int32 = 6
	cleanHeaderH int32 = 20 // titled-header bar height on clean-layout boxes
	// boxBodyInsetPx is the side inset a titled, bordered box gives its body, clearing the outline and the header bar's
	// frame.
	boxBodyInsetPx int32 = 5
	// boxHeaderGapPx separates a titled box's header bar from the body.
	boxHeaderGapPx int32 = 4
	// cleanOOCBottomInsetPx is the clean OOC box's bottom inset, a pixel tighter than boxBodyInsetPx; unifying them
	// moves pixels.
	cleanOOCBottomInsetPx int32 = 4
	// courtBottomFurnitureH is the height the classic courtroom keeps below the stage for the IC input, control rows
	// and emote grid; the stage is capped so it can't eat that band.
	courtBottomFurnitureH int32 = 220
)

func (a *App) drawCourtroom(w, h int32) {
	c := a.ctx
	// The registry is rebuilt from this frame's draws while editing, so a piece hidden mid-session stops showing
	// handles.
	if a.classicEdit {
		clear(a.slotReg)
	}
	// Before the pointer block below, which walks a.classicOv and a.extrasDetached; otherwise frame one blocks a stale
	// set. Both are memoized, so this stays alloc-free.
	a.ensureClassicOv()
	a.reconstructTornWidgets(w, h)
	c.Draw.Fill(sdl.Rect{X: 0, Y: 0, W: w, H: h}, uikit.ColBackground)
	// Only drawCourtroomThemed re-arms this; a stale true would misplace the classic toolbox, which draws
	// post-court in app.go.
	a.toolboxThemeRectOn = false
	// Decided once here and replayed by both paint sites (chrometop.go). It must precede anything that arms or disarms
	// an editor mid-pass, or the strip paints twice or not at all.
	a.decideTabStripPaint()
	a.pollCharINI()
	a.pollBackgroundDesigns()
	if a.activeState().room == nil || a.activeState().sess == nil {
		if a.classicEdit {
			a.stopClassicEdit() // session dropped mid-edit — disarm it so the lobby isn't stuck
		}
		a.navigation.Go(ScreenLobby)
		return
	}

	// When the theme ships courtroom_design.ini and the toggle is on, the courtroom is the theme's layout.
	// themeWindowLayout fits the canvas under the app-chrome band.
	if lay := a.themeWindowLayout(w, h); lay.Valid && a.d.Prefs.Load().ThemeLayoutOn {
		if a.classicEdit {
			a.stopClassicEdit() // a themed layout took over; classic edit is default-only
		}
		a.drawCourtroomThemed(w, h, lay)
		return
	}
	// The themed editor only exists over themed geometry; release it if the theme or toggle went away mid-edit.
	if a.layoutEdit {
		a.stopLayoutEdit()
	}
	// Classic editor: block the pointer before any widget draws so clicks reach the editor; its overlay draws last.
	a.classicEditFence(w, h)
	// Must sit below the theme dispatch: compactToolboxStripRect consults a.toolboxThemeRectOn, so publishing earlier
	// would block the default rect under a theme that parks the toolbox elsewhere. drawCompactToolboxInPass replays
	// this decision.
	a.fenceCompactToolbox(w, h)

	// The app-chrome band owns the top of the window; the classic courtroom lays out below it.
	top := a.topChromeH()
	vpW := w * int32(a.vpPct) / uikit.DefaultScalePct
	vpH := vpW * 3 / 4
	if vpH > h-top-courtBottomFurnitureH {
		vpH = h - top - courtBottomFurnitureH
		vpW = vpH * 4 / 3
	}
	// Exact-px sizing overrides the % knob, since integer multiples of the 256×192 art stay crisp. If it doesn't fit,
	// snap down to the largest multiple that does; clamping to raw px would blur.
	if ew := int32(a.d.Prefs.Load().ViewportExactW); ew > 0 {
		vpW, vpH = ew, ew*config.ViewportArtH/config.ViewportArtW
		if vpW > w-2*pad || vpH > h-top-courtBottomFurnitureH {
			fitM := (h - top - courtBottomFurnitureH) / config.ViewportArtH
			if wM := (w - 2*pad) / config.ViewportArtW; wM < fitM {
				fitM = wM
			}
			if fitM < 1 {
				fitM = 1
			}
			vpW, vpH = fitM*config.ViewportArtW, fitM*config.ViewportArtH
		}
	}
	vpDef := sdl.Rect{X: pad, Y: top + pad, W: vpW, H: vpH}
	// With no override the View knob and divider own the 4:3 size; a viewport handle drag in the editor wins until
	// reset.
	vp := a.slotRect(slotViewport, vpDef, w, h)
	// Black shows only where the background leaves the stage uncovered; a zoomed camera can pan past the art.
	if a.activeScreen().vpZoom > 1 || a.d.Viewport == nil || !a.d.Viewport.CoversStage(a.renderScene(), vp) {
		c.Draw.Fill(vp, sdl.Color{R: 0, G: 0, B: 0, A: 255})
	}
	a.renderViewportZoomed(uikit.ID("App.drawCourtroom/renderViewportZoomed"), vp)
	a.drawStageRecordButton(vp)
	a.handleVpDivider(vp, w) // drag the right edge to resize (claims the press BEFORE zoom/sprite-drag)
	// Camera input first; sprite drag only at 1×, because zoomed hit rects would be wrong.
	chatBandH := vp.H / 4 * int32(a.boxPct) / uikit.DefaultScalePct
	chatBand := sdl.Rect{X: vp.X, Y: vp.Y + vp.H - chatBandH, W: vp.W, H: chatBandH}
	a.handleViewportZoom(vp, c.Input.Hovering(chatBand))
	if a.activeScreen().vpZoom <= 1 {
		a.handleSpriteDrag(vp)
		a.handleSpriteHide(vp) // right-click → hide-sprite confirm (default ON)
	}
	a.handleHotkeys() // Ctrl-chords (shouts, pos, music, screenshot...)
	// Classic layout: the chatbox is a movable slot.
	a.drawChatbox(a.renderScene(), chatboxSpec{vp: vp, movable: true, winW: w, winH: h})
	a.drawCourtOverlays(vp, nil) // HP bars, clocks, badges, splashes

	// The kit has no z-aware input, so controls under a modal simply don't draw. Skipped for either layout editor; see
	// modalReturnSkippedWhileEditing.
	if !a.modalReturnSkippedWhileEditing() && a.drawCourtroomModals(w, h) {
		return // skipped while editing: modals are closed on entry, so the editor is never stranded
	}

	// Right column: anchored to the default stage spot (vpDef), so dragging the stage doesn't drag the column.
	rx := vpDef.X + vpDef.W + pad
	rw := w - rx - pad
	if !a.panelHidden(panelLog) {
		rcolDef := sdl.Rect{X: rx, Y: vpDef.Y, W: rw, H: vpDef.H}
		rcol := a.slotRect(slotRightCol, rcolDef, w, h)
		// OOC gets its own box unless the Legacy theme or the "OOC in the log tab" toggle routes it to a log tab.
		if a.d.Prefs.Load().LegacyDevTheme || a.d.Prefs.Load().OOCInLogTab {
			a.drawLogPanel(uikit.ID("App.drawCourtroom/drawLogPanel"), rcol, vpDef)
		} else {
			a.drawCleanRightColumn(rcol, vpDef, w, h)
		}
	}

	// Bottom controls are anchored to the default stage spot so moving the viewport doesn't drag them.
	a.drawICControls(w, h, vpDef)

	// The pinned per-piece panel draws post-courtroom so its own pointer fence stays scoped.
	a.drawCompactToolboxInPass()

	// Torn-off tabs draw here while editing, so slotRect registers them and the editor gives them handles this frame;
	// in normal play they draw post-courtroom.
	// The strip replays the paint decision taken at the top, because this pass can force-stop the classic editor.
	a.drawTabBarInPass(w, h)
	if a.classicEdit {
		a.drawTornTabsWhileEditing(w, h)
		a.drawMessagesSlotGhost(w, h) // Group Chat panel: inert placeholder so the editor gives it handles
		a.drawClassicEditor(w, h)
	}
}

// drawCleanRightColumn draws the IC log with the OOC as its own box below, about a third of the height with a floor.
func (a *App) drawCleanRightColumn(rcol sdl.Rect, vp sdl.Rect, w, h int32) {
	c := a.ctx
	oocH := rcol.H * 32 / 100
	if oocH < cleanOOCMinH {
		oocH = cleanOOCMinH
	}
	if oocH > rcol.H-cleanOOCMinH { // never starve the IC log either
		oocH = rcol.H - cleanOOCMinH
	}
	logH := rcol.H - oocH - cleanGapPx
	boxDef := sdl.Rect{X: rcol.X, Y: rcol.Y + logH + cleanGapPx, W: rcol.W, H: oocH}
	// A hidden or moved OOC box leaves the column free, so the log reclaims all of it.
	_, oocMoved := a.classicOv[slotOOC]
	oocHidden := a.panelHidden(panelOOC)
	if oocMoved || oocHidden {
		logH = rcol.H
	}
	a.drawLogPanel(uikit.ID("App.drawCleanRightColumn/drawLogPanel"), sdl.Rect{X: rcol.X, Y: rcol.Y, W: rcol.W, H: logH}, vp)
	if oocHidden {
		return // the log fills the column; there's no OOC box to draw
	}
	box := a.slotRect(slotOOC, boxDef, w, h)
	// A stale override saved at another window size can drop the OOC box onto the log's tab strip; keep its top below
	// the tab row.
	if box.X < rcol.X+rcol.W && box.X+box.W > rcol.X {
		if top := rcol.Y + btnH + 4; box.Y < top {
			box.H -= top - box.Y
			box.Y = top
			if box.H < cleanOOCMinH {
				box.H = cleanOOCMinH
			}
		}
	}
	c.Draw.Fill(box, a.partPanelOr(partOOC, uikit.ColPanel)) // per-part tint
	c.Draw.Border(box, uikit.ColAccent)
	hdr := sdl.Rect{X: box.X + 1, Y: box.Y + 1, W: box.W - 2, H: cleanHeaderH}
	c.Draw.Fill(hdr, uikit.ColPanelHi)
	c.Text.Label(hdr.X+7, hdr.Y+3, "OOC", uikit.ColText)
	a.drawOOCPanel(sdl.Rect{
		X: box.X + boxBodyInsetPx,
		Y: box.Y + cleanHeaderH + boxHeaderGapPx,
		W: box.W - 2*boxBodyInsetPx,
		H: box.H - cleanHeaderH - boxHeaderGapPx - cleanOOCBottomInsetPx,
	}, true)
}

// courtroomModal is one return-to-top courtroom popup. A table, so "is one open?", "draw it" and "close it" share one
// list: a rect over pixels nothing painted eats clicks, and a modal left open locks a layout editor out of drawing.
type courtroomModal struct {
	open  func(*App) bool
	draw  func(*App, int32, int32)
	close func(*App)
}

// courtroomModals is that list in priority order; plain function values, so walking it allocates nothing. A row here
// ends the courtroom pass, so non-blocking panels belong in drawFloatingPanels instead.
var courtroomModals = []courtroomModal{
	{func(a *App) bool { return a.ctx.Layers.IsOpen(wardrobeLayerID) }, (*App).drawWardrobePanel, (*App).closeWardrobe},
	{func(a *App) bool { return a.ctx.Layers.IsOpen(jukeboxLayerID) }, (*App).drawJukeboxPanel, (*App).closeJukebox},
	{func(a *App) bool { return a.tabLayerOpen(bgPickerLayerID) }, (*App).drawBgPanel, (*App).closeBgPicker},
	{func(a *App) bool { return a.tabLayerOpen(sfxBrowserInputID) }, (*App).drawSfxBrowser, (*App).closeSfxBrowser}, // #12 SFX Browser (preview + favourites)
}

// closeCourtroomModals shuts every popup in the table; both layout editors call it as they arm.
func (a *App) closeCourtroomModals() {
	for i := range courtroomModals {
		courtroomModals[i].close(a)
	}
}

// modalReturnSkippedWhileEditing reports that the pass must skip its modal return because a layout editor owns the
// screen.
// An open modal would remove the editor from the frame, and with kit widgets inert and the bar stood down nothing would
// answer. One predicate holds in both passes.
func (a *App) modalReturnSkippedWhileEditing() bool { return a.layoutEditorArmed() }

// courtroomModalUp reports whether drawCourtroomModals will take the screen, for decisions made before the pass reaches
// it.
// Not blockingCourtPopup (floatbox.go): that set adds classicEdit, so it would answer wrongly here.
func (a *App) courtroomModalUp() bool {
	for i := range courtroomModals {
		if courtroomModals[i].open(a) {
			return true
		}
	}
	return false
}

// drawCourtroomModals draws the open popup and reports whether one took the screen; the caller then returns. Shared by
// both courtroom layouts.
func (a *App) drawCourtroomModals(w, h int32) bool {
	for i := range courtroomModals {
		if courtroomModals[i].open(a) {
			courtroomModals[i].draw(a, w, h)
			return true
		}
	}
	return false
}

// handleVpDivider drags the viewport's right edge to resize the viewport/log split (vpPct). Called before zoom and
// sprite drag so a grab on the edge wins. Past the height clamp the edge stops tracking the mouse.
func (a *App) handleVpDivider(vp sdl.Rect, w int32) {
	c := a.ctx
	dragID := uikit.ID("App.handleVpDivider")
	if !a.d.Prefs.Load().DragLayout || a.activeScreen().vpZoom > 1 || a.courtModalOpen() || a.viewportOverridden() { // off, zoomed, a blocking popup, or the stage has an editor size override (the divider would change the now-shadowed vpPct)
		a.activeScreen().dragVpDivider = false
		a.activeScreen().dividerPrevDwn = c.Input.MouseDown()
		return
	}
	handle := sdl.Rect{X: vp.X + vp.W - 4, Y: vp.Y, W: 12, H: vp.H}
	hot := c.Input.Hovering(handle)
	grip := uikit.ColPanelHi
	if hot {
		c.Window.SetCursor(sdl.CursorResizeWidth)
	}
	if hot || a.activeScreen().dragVpDivider {
		grip = uikit.ColAccent
	}
	c.Draw.Fill(sdl.Rect{X: vp.X + vp.W - 1, Y: vp.Y + vp.H/2 - 24, W: 3, H: 48}, grip) // a subtle edge grip
	pressed := c.Input.MouseDown() && !a.activeScreen().dividerPrevDwn
	a.activeScreen().dividerPrevDwn = c.Input.MouseDown()
	if pressed && hot {
		c.Input.Capture(dragID)
		a.activeScreen().dragVpDivider = true
	}
	if !c.Input.MouseDown() {
		if a.activeScreen().dragVpDivider {
			a.saveLayout() // persist the new width on release
		}
		a.activeScreen().dragVpDivider = false
		return
	}
	if a.activeScreen().dragVpDivider && w > 0 {
		// Grabbing the edge takes control from an exact-px pin, or the drag would silently do nothing.
		if a.d.Prefs.Load().ViewportExactW != 0 {
			a.d.Prefs.Update(func(sn *config.Settings) { sn.ViewportExactW = 0 })
		}
		x, _, _, _, ok := c.Input.Drag(dragID)
		if ok {
			pct := int(int64(x-vp.X) * int64(uikit.DefaultScalePct) / int64(w))
			pct = value.Clamp(pct, config.MinViewportPercent, config.MaxViewportPercent)
			a.vpPct = pct
		}
	}
}

// spriteHitRect mirrors Viewport.drawSprite's placement math, so drags hit-test what's drawn.
func (a *App) spriteHitRect(vp sdl.Rect, layer *scene.SpriteLayer) (sdl.Rect, bool) {
	if !layer.Visible || layer.Active == "" {
		return sdl.Rect{}, false
	}
	page, ok := a.d.Store.Get(layer.Active)
	if !ok || page.H == 0 {
		return sdl.Rect{}, false
	}
	scaledW := page.WidthAt(vp.H)
	return sdl.Rect{
		X: vp.X + (vp.W-scaledW)/2 + vp.W*int32(layer.OffsetX)/100,
		Y: vp.Y + vp.H*int32(layer.OffsetY)/100,
		W: scaledW,
		H: vp.H,
	}, true
}

// handleSpriteDrag repositions a sprite client-side; the override, keyed by character, wins over server positions. Math
// runs on press and drag edges only.
func (a *App) handleSpriteDrag(vp sdl.Rect) {
	if a.activeScreen().dragVpDivider || a.courtModalOpen() {
		return // the resize divider owns this press, or a blocking popup fences the stage
	}
	if !a.d.Prefs.Load().SpriteMoveOn {
		return // opt-in (Settings → General); off by default so stray clicks can't nudge sprites
	}
	c := a.ctx
	sc := &a.activeState().room.Scene
	pressed := c.Input.MouseDown() && !a.activeScreen().prevDown
	a.activeScreen().prevDown = c.Input.MouseDown()
	if !c.Input.MouseDown() {
		a.activeScreen().dragName = "" // release keeps the override, ends the drag
	}

	// Front-most first, matching render z-order; the chat box area belongs to the text.
	boxH := vp.H / 4 * int32(a.boxPct) / uikit.DefaultScalePct
	chatBand := sdl.Rect{X: vp.X, Y: vp.Y + vp.H - boxH, W: vp.W, H: boxH}
	inChatBox := c.Input.Hovering(chatBand)
	layers := [2]*scene.SpriteLayer{&sc.Speaker, &sc.Pair}
	if sc.PairActive && !sc.SpeakerInFront {
		layers[0], layers[1] = &sc.Pair, &sc.Speaker
	}

	if pressed && c.Input.Hovering(vp) && !inChatBox && a.activeScreen().dragName == "" {
		for _, layer := range layers {
			if r, ok := a.spriteHitRect(vp, layer); ok && c.Input.Hovering(r) && layer.Name != "" {
				if _, have := a.activeScreen().spriteOv[strings.ToLower(layer.Name)]; !have && len(a.activeScreen().spriteOv) >= spriteOvCap {
					break // table full; never unbounded
				}
				name := strings.ToLower(layer.Name)
				dragID := uikit.ID("App.handleSpriteDrag").With(name)
				c.Input.Capture(dragID)
				a.activeScreen().dragName = name
				a.activeScreen().dragBase = [2]int{layer.OffsetX, layer.OffsetY}
				break
			}
		}
	}

	if a.activeScreen().dragName != "" && c.Input.MouseDown() && vp.W > 0 && vp.H > 0 {
		dragID := uikit.ID("App.handleSpriteDrag").With(a.activeScreen().dragName)
		_, _, dx, dy, ok := c.Input.Drag(dragID)
		if ok {
			moveX := int(dx) * 100 / int(vp.W)
			moveY := int(dy) * 100 / int(vp.H)
			a.activeScreen().spriteOv[a.activeScreen().dragName] = [2]int{
				clampOffset(a.activeScreen().dragBase[0] + moveX),
				clampOffset(a.activeScreen().dragBase[1] + moveY),
			}
		}
	}

	// Right-click drops the move override, only when right-click-to-hide is off so the two don't both fire.
	if c.Input.RightClicked() && !a.d.Prefs.Load().RightClickHideSprite && len(a.activeScreen().spriteOv) > 0 && c.Input.Hovering(vp) && !inChatBox {
		for _, layer := range layers {
			if r, ok := a.spriteHitRect(vp, layer); ok && c.Input.Hovering(r) {
				delete(a.activeScreen().spriteOv, strings.ToLower(layer.Name))
				break
			}
		}
	}
}

var disconnectConfirmLayerID = uikit.ID("App.drawDisconnectConfirm/layer")
var closeTabConfirmLayerID = uikit.ID("App.drawCloseTabConfirm/layer")
var tabRenameLayerID = uikit.ID("App.drawTabRename/layer")
var quitConfirmLayerID = uikit.ID("App.drawQuitConfirm/layer")
var hideSpriteConfirmLayerID = uikit.ID("App.drawHideSpriteConfirm/layer")

// requestDisconnect acts at once if "instant disconnect" is set, else opens a confirm. Internal disconnects call
// Disconnect() directly.
func (a *App) requestDisconnect() {
	if a.d.Prefs.Load().InstantDisconnect {
		a.deliberateClose = true // user chose to leave — the drop paths must not auto-reconnect (#1)
		a.Disconnect()
		return
	}
	a.openTabLayer(disconnectConfirmLayerID, uikit.LayerModal, uikit.CloseOpts{Escape: true})
}

func (a *App) closeDisconnectConfirm() {
	a.closeTabLayer(disconnectConfirmLayerID)
}

// drawDisconnectConfirm paints the confirm modal, top-level so it works from any Disconnect button.
func (a *App) drawDisconnectConfirm(w, h int32) {
	c := a.ctx
	if _, closed := a.takeTabLayerClosed(disconnectConfirmLayerID); closed {
		a.closeDisconnectConfirm()
		return
	}
	if !a.beginTabLayer(disconnectConfirmLayerID, sdl.Rect{W: w, H: h}) {
		return
	}
	defer c.Layers.End()
	c.Draw.Fill(sdl.Rect{X: 0, Y: 0, W: w, H: h}, sdl.Color{R: 0, G: 0, B: 0, A: 160})
	const mw, mh = 480, 176
	m := sdl.Rect{X: (w - mw) / 2, Y: (h - mh) / 2, W: mw, H: mh}
	c.Draw.Fill(m, uikit.ColPanel)
	c.Draw.Border(m, uikit.ColAccent)
	c.Text.Heading(m.X+pad, m.Y+pad, "Disconnect from the server?", uikit.ColText)
	question := "Yes will disconnect you from the server (you'll return to the lobby)."
	if a.endsOtherPlayers(a.activeState().conn, a.activeState().playerID) {
		question = "This also ends your other players on this connection."
	}
	c.Text.Label(m.X+pad, m.Y+50, question, uikit.ColText)
	// "Don't ask again" ticks the Instant-disconnect pref, which requestDisconnect reads.
	inst := a.d.Prefs.Load().InstantDisconnect
	if next := c.Widgets.Checkbox(uikit.ID("App.drawDisconnectConfirm/Don't ask again (disconnect instantly from now on)"), m.X+pad, m.Y+78, "Don't ask again (disconnect instantly from now on)", inst); next != inst {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				InstantDisconnect =

				next

		})

	}
	if c.Widgets.Button(uikit.ID("App.drawDisconnectConfirm/Yes, disconnect"), sdl.Rect{X: m.X + pad, Y: m.Y + mh - btnH - pad, W: 170, H: btnH}, "Yes, disconnect") {
		a.closeDisconnectConfirm()
		a.deliberateClose = true // user confirmed leaving — suppress auto-reconnect on this teardown (#1)
		a.Disconnect()
		return
	}
	if c.Widgets.Button(uikit.ID("App.drawDisconnectConfirm/Cancel"), sdl.Rect{X: m.X + mw - pad - 110, Y: m.Y + mh - btnH - pad, W: 110, H: btnH}, "Cancel") {
		a.closeDisconnectConfirm()
	}
}

// drawCloseTabConfirm paints the confirm for a manual background-tab ✕. Unlike the disconnect modal the user stays on
// their screen, so the copy must not say "return to the lobby".
func (a *App) drawCloseTabConfirm(w, h int32) {
	c := a.ctx
	t := a.pendingCloseTab
	if t == nil {
		return // defensive: the outer guard only draws this while pending
	}
	if _, closed := c.Layers.TakeClosed(closeTabConfirmLayerID); closed {
		a.closePendingCloseTab()
		return
	}
	if !c.Layers.Begin(closeTabConfirmLayerID, sdl.Rect{W: w, H: h}) {
		return
	}
	defer c.Layers.End()
	c.Draw.Fill(sdl.Rect{X: 0, Y: 0, W: w, H: h}, sdl.Color{R: 0, G: 0, B: 0, A: 160})
	const mw, mh = 480, 176
	m := sdl.Rect{X: (w - mw) / 2, Y: (h - mh) / 2, W: mw, H: mh}
	c.Draw.Fill(m, uikit.ColPanel)
	c.Draw.Border(m, uikit.ColAccent)
	// The name is variable-length on a fixed-width panel, so clip it.
	name := t.state.serverName
	if name == "" {
		name = "this server"
	}
	c.Text.Heading(m.X+pad, m.Y+pad, "Close this tab?", uikit.ColText)
	question := "Close and disconnect from " + name + "? You'll stay where you are."
	if names := a.closingTabNames(t); len(names) > 0 {
		question = "This also closes: " + strings.Join(names, ", ") + "."
	} else if a.endsOtherPlayers(t.state.conn, t.state.playerID) {
		question = "This also ends your other players on this connection to " + name + "."
	}
	c.Text.LabelClipped(m.X+pad, m.Y+50, mw-2*pad, question, uikit.ColText)
	// "Don't ask again" ticks the same Instant-disconnect pref as the disconnect modal.
	inst := a.d.Prefs.Load().InstantDisconnect
	if next := c.Widgets.Checkbox(uikit.ID("App.drawCloseTabConfirm/Don't ask again (close/disconnect instantly from now on)"), m.X+pad, m.Y+78, "Don't ask again (close/disconnect instantly from now on)", inst); next != inst {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				InstantDisconnect =

				next

		})

	}
	if c.Widgets.Button(uikit.ID("App.drawCloseTabConfirm/Yes, close tab"), sdl.Rect{X: m.X + pad, Y: m.Y + mh - btnH - pad, W: 170, H: btnH}, "Yes, close tab") {
		a.confirmPendingCloseTab() // revalidates the pointer's current index, then closeParkedTab
		return
	}
	if c.Widgets.Button(uikit.ID("App.drawCloseTabConfirm/Cancel"), sdl.Rect{X: m.X + mw - pad - 110, Y: m.Y + mh - btnH - pad, W: 110, H: btnH}, "Cancel") {
		a.closePendingCloseTab()
	}
}

// drawTabRename paints the rename modal: a text field for the tab's custom label (blank restores the automatic label).
func (a *App) drawTabRename(w, h int32) {
	c := a.ctx
	t := a.tabRename
	if t == nil {
		return
	}
	if _, closed := c.Layers.TakeClosed(tabRenameLayerID); closed {
		a.closeTabRename()
		return
	}
	if !c.Layers.Begin(tabRenameLayerID, sdl.Rect{W: w, H: h}) {
		return
	}
	defer c.Layers.End()
	c.Draw.Fill(sdl.Rect{X: 0, Y: 0, W: w, H: h}, sdl.Color{R: 0, G: 0, B: 0, A: 160})
	const mw, mh = 460, 158
	m := sdl.Rect{X: (w - mw) / 2, Y: (h - mh) / 2, W: mw, H: mh}
	c.Draw.Fill(m, uikit.ColPanel)
	c.Draw.Border(m, uikit.ColAccent)
	c.Text.Heading(m.X+pad, m.Y+pad, "Rename tab", uikit.ColText)
	next, enter := c.Fields.TextField(tabRenameFieldID, sdl.Rect{X: m.X + pad, Y: m.Y + 42, W: mw - 2*pad, H: fieldH}, a.tabRenameInput, "Tab name (blank = automatic)")
	a.tabRenameInput = next
	if enter {
		a.confirmTabRename()
		return
	}
	c.Text.LabelClipped(m.X+pad, m.Y+70, mw-2*pad, "Shown before the character and area; leave blank for the server name.", uikit.ColTextDim)
	if c.Widgets.Button(uikit.ID("App.drawTabRename/Rename"), sdl.Rect{X: m.X + pad, Y: m.Y + mh - btnH - pad, W: 120, H: btnH}, "Rename") {
		a.confirmTabRename()
		return
	}
	if c.Widgets.Button(uikit.ID("App.drawTabRename/Cancel"), sdl.Rect{X: m.X + mw - pad - 110, Y: m.Y + mh - btnH - pad, W: 110, H: btnH}, "Cancel") {
		a.closeTabRename()
	}
}

// requestQuit quits at once if "don't ask again" is ticked, else opens the confirm.
func (a *App) requestQuit() {
	if a.d.Prefs.Load().QuitConfirmSkip {
		a.doQuit()
		return
	}
	a.openQuitConfirm()
}

func (a *App) openQuitConfirm() {
	a.ctx.Layers.Open(quitConfirmLayerID, uikit.LayerModal, uikit.CloseOpts{Escape: true})
}

func (a *App) closeQuitConfirm() {
	a.ctx.Layers.Close(quitConfirmLayerID)
}

// doQuit pushes an SDL quit event, which the main loop drains to shut down cleanly.
func (a *App) doQuit() {
	_, _ = sdl.PushEvent(&sdl.QuitEvent{Type: sdl.QUIT})
}

// drawQuitConfirm is the "Quit AsyncAO?" modal, drawn top-level.
func (a *App) drawQuitConfirm(w, h int32) {
	c := a.ctx
	if _, closed := c.Layers.TakeClosed(quitConfirmLayerID); closed {
		a.closeQuitConfirm()
		return
	}
	if !c.Layers.Begin(quitConfirmLayerID, sdl.Rect{W: w, H: h}) {
		return
	}
	defer c.Layers.End()
	c.Draw.Fill(sdl.Rect{X: 0, Y: 0, W: w, H: h}, sdl.Color{R: 0, G: 0, B: 0, A: 160})
	const mw, mh = 460, 184
	m := sdl.Rect{X: (w - mw) / 2, Y: (h - mh) / 2, W: mw, H: mh}
	c.Draw.Fill(m, uikit.ColPanel)
	c.Draw.Border(m, uikit.ColAccent)
	c.Text.Heading(m.X+pad, m.Y+pad, "Quit AsyncAO?", uikit.ColText)
	c.Text.Label(m.X+pad, m.Y+50, "Close the AsyncAO window?", uikit.ColText)
	skip := a.d.Prefs.Load().QuitConfirmSkip
	if next := c.Widgets.Checkbox(uikit.ID("App.drawQuitConfirm/Don't ask again"), m.X+pad, m.Y+82, "Don't ask again", skip); next != skip {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.QuitConfirmSkip = next })
	}
	if c.Widgets.Button(uikit.ID("App.drawQuitConfirm/Quit"), sdl.Rect{X: m.X + pad, Y: m.Y + mh - btnH - pad, W: 120, H: btnH}, "Quit") {
		a.closeQuitConfirm()
		a.doQuit()
		return
	}
	if c.Widgets.Button(uikit.ID("App.drawQuitConfirm/Cancel"), sdl.Rect{X: m.X + mw - pad - 110, Y: m.Y + mh - btnH - pad, W: 110, H: btnH}, "Cancel") {
		a.closeQuitConfirm()
	}
}

// handleSpriteHide opens the hide confirm on right-clicking a sprite, only at 1× zoom and not over the chatbox.
func (a *App) handleSpriteHide(vp sdl.Rect) {
	c := a.ctx
	if !c.Input.RightClicked() || a.activeState().room == nil || !a.d.Prefs.Load().RightClickHideSprite || a.courtModalOpen() {
		return // a blocking popup fences the stage
	}
	boxH := vp.H / 4 * int32(a.boxPct) / uikit.DefaultScalePct
	chatBand := sdl.Rect{X: vp.X, Y: vp.Y + vp.H - boxH, W: vp.W, H: boxH}
	if !c.Input.Hovering(vp) || c.Input.Hovering(chatBand) {
		return
	}
	sc := &a.activeState().room.Scene
	layers := [2]*scene.SpriteLayer{&sc.Speaker, &sc.Pair}
	if sc.PairActive && !sc.SpeakerInFront {
		layers[0], layers[1] = &sc.Pair, &sc.Speaker
	}
	for _, layer := range layers {
		if r, ok := a.spriteHitRect(vp, layer); ok && c.Input.Hovering(r) && layer.Name != "" {
			a.openHideSpriteConfirm(layer.Name)
			break
		}
	}
}

func (a *App) openHideSpriteConfirm(name string) {
	a.activeScreen().hidePrompt = name
	a.openTabLayer(hideSpriteConfirmLayerID, uikit.LayerModal, uikit.CloseOpts{Escape: true})
}

func (a *App) closeHideSpriteConfirm() {
	a.closeTabLayer(hideSpriteConfirmLayerID)
	a.activeScreen().hidePrompt = ""
}

// drawHideSpriteConfirm paints the hide modal; Yes hides the sprite for the session.
func (a *App) drawHideSpriteConfirm(w, h int32) {
	c := a.ctx
	if _, closed := a.takeTabLayerClosed(hideSpriteConfirmLayerID); closed {
		a.closeHideSpriteConfirm()
		return
	}
	if !a.beginTabLayer(hideSpriteConfirmLayerID, sdl.Rect{W: w, H: h}) {
		return
	}
	defer c.Layers.End()
	c.Draw.Fill(sdl.Rect{X: 0, Y: 0, W: w, H: h}, sdl.Color{R: 0, G: 0, B: 0, A: 160})
	const mw, mh = 520, 184
	m := sdl.Rect{X: (w - mw) / 2, Y: (h - mh) / 2, W: mw, H: mh}
	c.Draw.Fill(m, uikit.ColPanel)
	c.Draw.Border(m, uikit.ColAccent)
	c.Text.Heading(m.X+pad, m.Y+pad, "Hide this sprite?", uikit.ColText)
	c.Text.Label(m.X+pad, m.Y+50, "Hide \""+a.activeScreen().hidePrompt+"\" from the viewport for this session?", uikit.ColText)
	c.Text.Label(m.X+pad, m.Y+74, "Reshow all with the \"Reshow hidden sprites\" key, or turn this off in Settings → General.", uikit.ColTextDim)
	if c.Widgets.Button(uikit.ID("App.drawHideSpriteConfirm/Hide it"), sdl.Rect{X: m.X + pad, Y: m.Y + mh - btnH - pad, W: 150, H: btnH}, "Hide it") {
		if a.activeScreen().hiddenSprites == nil {
			a.activeScreen().hiddenSprites = make(map[string]struct{}, 4)
		}
		a.activeScreen().hiddenSprites[strings.ToLower(a.activeScreen().hidePrompt)] = struct{}{}
		a.closeHideSpriteConfirm()
		return
	}
	if c.Widgets.Button(uikit.ID("App.drawHideSpriteConfirm/Cancel"), sdl.Rect{X: m.X + mw - pad - 110, Y: m.Y + mh - btnH - pad, W: 110, H: btnH}, "Cancel") {
		a.closeHideSpriteConfirm()
	}
}

// reshowSprites un-hides every sprite hidden this session.
func (a *App) reshowSprites() {
	if len(a.activeScreen().hiddenSprites) == 0 {
		return
	}
	a.activeScreen().hiddenSprites = nil
	a.toast.Show("Hidden sprites are showing again.", time.Now())
}

// chatBoxTopStrip is the showname strip above the message text and chatBoxBottomPad the air under the last line. These
// are AsyncAO's own furniture, not courtroom_design.ini rects; they also serve as the fallback for a theme with an
// ao2_chatbox but no showname or message child (chatboxfit.go).
const (
	chatBoxTopStrip  = int32(26)
	chatBoxBottomPad = int32(8)
	// chatOverlayPadX is the left/right gutter; the usable width loses 2× it.
	chatOverlayPadX = int32(8)
	// chatOverlayNameY is the showname row's offset from the box's top edge.
	chatOverlayNameY = int32(4)
)

// grownChatBoxH is the height showing lines of lineH text in full, between baseH and 3/5 of vpH. A theme's own skin
// keeps its authored size.
func grownChatBoxH(baseH, vpH, lines, lineH int32) int32 {
	needH := chatBoxTopStrip + lines*lineH + chatBoxBottomPad
	if maxH := vpH * 3 / 5; needH > maxH {
		needH = maxH
	}
	if needH < baseH {
		return baseH
	}
	return needH
}

func (m *shownTotalMemo) text(shown, total int) string {
	if m.label == "" || m.shown != shown || m.total != total {
		m.label = fmt.Sprintf("%d / %d", shown, total)
		m.shown, m.total = shown, total
	}
	return m.label
}

func (m *nowPlayingMemo) text(track string) string {
	if m.label == "" || m.track != track {
		m.label = musicNowPrefix + courtroom.MusicDisplayName(track)
		m.track = track
	}
	return m.label
}
