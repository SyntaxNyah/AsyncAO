package ui

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/helper/value"
	"github.com/SyntaxNyah/AsyncAO/internal/media"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// dropRoom lets go of the live courtroom and the sounds it has still to make.
func (a *App) dropRoom() {
	if a.room != nil {
		a.room.Silence()
		a.room = nil
	}
}

// buildRoom builds the active tab's courtroom from session state, keeping iniChar and sidePref so a tab keeps its
// iniswap and /pos. hpPrev re-arms at the current bars because background tabs apply HP without the penalty sound.
func (a *App) buildRoom() {
	if a.sess == nil {
		return
	}
	a.dropRoom()
	a.room = a.newRoom(a.urls, a.sess, a.d.Audio, a.sessionState) // construction IS wiring (newroom.go): char.ini callbacks, the overlay engine, the visual prefs
	// Seeded hidden: setting it audible below stages the background and last message settled, after the timing and
	// visual prefs are on it (begin() bakes ForceCharNames, HideSpriteStyles and ReduceMotion into the scene).
	a.room.SetView(courtroom.ViewHidden)
	seedRoom(a.room, a.sess, a.serverKey, a.ignoreSpeaker)
	a.putRoomOnScreen()
	a.d.Prefs.RememberServerChar(a.serverKey, a.myCharName())
	// Court extras are per room.
	a.wtceName = ""
	a.showModcall, a.modReason = false, ""
	a.showEvid, a.evidEditing, a.evidPresent, a.evidIdx = false, false, false, -1
	a.evidPresentImage = ""
	a.evidCtxMenu = false
	a.evidAsk = nil
	a.evShowImg = ""
	a.enterRoomScreen()
}

// showRoom puts the active tab's room back on screen after a switch, with whatever arrived while it was hidden; a
// tab that has none yet gets one built. Panels and the evidence box stay as the player left them.
func (a *App) showRoom() {
	if a.room == nil {
		a.buildRoom()
		return
	}
	a.putRoomOnScreen()
	a.enterRoomScreen()
}

// putRoomOnScreen makes the active tab's room the audible one on the main viewport, with this server's volumes and
// music. hpPrev re-arms at the current bars because background tabs apply HP without the penalty sound.
func (a *App) putRoomOnScreen() {
	// Apply this server's volume profile before the music below is re-seeded.
	a.applyAudioVolumes()
	a.applyTimingTo(a.room)
	a.pushRealizationToRoom()
	a.room.SetView(courtroom.ViewAudible)
	a.d.Viewport.OnPreanimDone = a.room.NotifyPreanimDone
	a.d.Viewport.OnPreanimStart = a.room.NotifyPreanimStarted // extend the fallback for long decoded preanims (phase-guarded — safe if a preview later shares this viewport)
	// Must track the room owning the on-screen sprite, like OnPreanimDone: NotifyFrameShown has no stale check,
	// so a replay sprite's frames would otherwise fire SFX from the live room's trigger table.
	a.d.Viewport.OnFrameShown = a.room.NotifyFrameShown
	// The viewport is App-global and its scenery is sticky until the new background is resident, so without this
	// a tab switch keeps painting the previous tab's background. A brief blank beats the wrong background.
	a.d.Viewport.RebindScenery(a.room.Scene.BackgroundBase, a.room.Scene.DeskBase)
	// The track was announced before this room existed or while it was hidden, so without this the music stays
	// silent.
	if a.sess.MusicTrack != "" {
		a.room.StreamMusic = a.d.Prefs.Load().MusicStreaming
		a.resumeActiveTabMusic()
	}
	a.hpPrev = [2]int{a.sess.HPDef, a.sess.HPPro}
}

// enterRoomScreen shows the courtroom screen for the active tab's room.
func (a *App) enterRoomScreen() {
	a.screen = ScreenCourtroom
	a.loadCharINI()
	a.updatePresence()         // character (and server) just became known
	a.liveDetailsArea = "\x00" // force a fresh rich-roster pull for the new session
	a.rebuildLiveRoster()      // seed the live player list from the handshake's CharsCheck
}

// seedRoom gives a new, hidden room what its session already knows: the background, the track and the last message,
// unless its speaker is ignored on serverKey. Showing the room stages them.
func seedRoom(room *courtroom.Courtroom, sess *courtroom.Session, serverKey string, ignored func(string, *protocol.ChatMessage) bool) {
	if sess.Background != "" {
		room.HandleEvent(courtroom.Event{Kind: courtroom.EventBackground, Text: sess.Background})
	}
	if sess.MusicTrack != "" {
		room.HandleEvent(courtroom.Event{Kind: courtroom.EventMusic, Text: sess.MusicTrack, Loop: true}) // #15 loop default
	}
	if m := sess.LastIC; m != nil && !ignored(serverKey, m) {
		room.HandleEvent(courtroom.Event{Kind: courtroom.EventMessage, Message: m})
	}
}

// feedBackgroundRoom hands a background tab's event to its room, which keeps it hidden or, pinned, plays it silently.
// handleTabEvent has already kept ignored speakers out.
func (a *App) feedBackgroundRoom(s *sessionState, ev courtroom.Event) {
	if s.room != nil {
		s.room.HandleEvent(ev)
	}
}

// A pinned background tab renders as a floating second client window over the primary courtroom.
// Its room uses courtroom.NopAudio so the one music stream stays with the primary; texture keys are origin-qualified.

const splitInputH = 30 // pinned client's IC input row height (pass 2c)
const (
	clientWinDefW = 520 // floating client window default size
	clientWinDefH = 470
	clientWinMinW = 360 // resize floor: stage + log + input stay usable
	clientWinMinH = 300
	// Full-theme view zoom: 1 is the whole client shrunk to fit the window.
	clientZoomMin  = 1.0
	clientZoomMax  = 6.0
	clientZoomStep = 1.15 // wheel multiplier per notch
	// clientClickSlop is the most the cursor may travel (logical px) for a press to count as a click, not a pan.
	clientClickSlop = 4
)

// splitActive reports whether a pinned background tab with a live session and room should render.
func (a *App) splitActive() bool {
	return a.splitTab != nil && a.splitRoom != nil && a.splitVP != nil &&
		a.splitTab.state.sess != nil && !a.splitTab.dead
}

// clearSplit closes the floating client, keeping the viewport for reuse; this tab alone owns its chat raster. Its
// room goes back to hidden, as a background tab's.
func (a *App) clearSplit() {
	if a.splitTab != nil && a.splitTab.state.msRaster != nil {
		a.splitTab.state.msRaster.Destroy()
		a.splitTab.state.msRaster = nil
	}
	if a.splitRoom != nil {
		a.splitRoom.SetView(courtroom.ViewHidden)
	}
	if a.splitVP != nil {
		a.splitVP.OnPreanimDone, a.splitVP.OnPreanimStart, a.splitVP.OnFrameShown = nil, nil, nil
	}
	a.splitTab, a.splitRoom = nil, nil
	if a.ctx != nil && a.ctx.focusID == "ic-split" {
		a.ctx.focusID = "" // the client's field is gone — don't leave focus dangling on it
	}
	if a.clientTex != nil {
		_ = a.clientTex.Destroy()
		a.clientTex = nil
	}
}

// controlPinnedClient swaps the pinned server and the primary using activateTab and pinToSplit.
// A second interactive courtroom would collide widget ids and leak App-global state.
func (a *App) controlPinnedClient() {
	if !a.splitActive() {
		return
	}
	pinned := a.splitTab
	pi := -1
	for i, t := range a.tabs {
		if t == pinned {
			pi = i
			break
		}
	}
	if pi < 0 {
		return
	}
	prev := a.activeTab
	a.activateTab(pi) // parks the current primary, activates the pinned (this clears the split)
	if prev >= 0 && prev < len(a.tabs) && a.tabs[prev] != a.splitTab {
		a.pinToSplit(a.tabs[prev]) // the old primary becomes the new floating view
	}
}

// clientControlClick requests a control swap on a click, deferred so the session never changes mid-render.
func (a *App) clientControlClick(view sdl.Rect) {
	c := a.ctx
	if c.clicked && !a.clientPanning && pointIn(c.mouseX, c.mouseY, view) &&
		absInt(int(c.mouseX-c.downX))+absInt(int(c.mouseY-c.downY)) <= clientClickSlop {
		a.pendingControlSwap = true
	}
}

// pinToSplit pins a background tab as the floating client, or closes it when the same tab is pinned again.
func (a *App) pinToSplit(t *courtTab) {
	if t == nil || t.state.sess == nil || t.dead {
		return
	}
	if a.splitTab == t { // toggle off
		a.clearSplit()
		return
	}
	if a.splitVP == nil {
		a.splitVP = render.NewViewport(a.d.Store, a.d.FlushLayers)
	}
	a.splitTab = t
	// The split row cache is keyed by the pinned session's icLogSeq, which can collide across tabs.
	a.splitPinEpoch++
	// The pane shows the tab's own room, silent; a tab that never entered the court gets one, seeded from its session.
	if t.state.room == nil {
		t.state.room = a.newRoom(t.state.urls, t.state.sess, a.d.Audio, t.state)
		a.applyTimingTo(t.state.room)
		t.state.room.SetView(courtroom.ViewHidden)
		seedRoom(t.state.room, t.state.sess, t.state.serverKey, a.ignoreSpeaker)
	}
	a.splitRoom = t.state.room
	a.splitRoom.SetView(courtroom.ViewSilent)
	a.splitVP.OnPreanimDone = a.splitRoom.NotifyPreanimDone
	a.splitVP.OnPreanimStart = a.splitRoom.NotifyPreanimStarted
	a.splitVP.OnFrameShown = a.splitRoom.NotifyFrameShown              // #17 (silent view → shake/flash only)
	a.clientZoom, a.clientPanX, a.clientPanY = clientZoomMin, 0.5, 0.5 // fresh pin starts at fit
	// The split viewport is reused across pins, so without this its sticky scenery keeps the previous tab's background.
	a.splitVP.RebindScenery(a.splitRoom.Scene.BackgroundBase, a.splitRoom.Scene.DeskBase)
}

// placeClientAt centres the floating client under (mx,my), for dropping a torn-off tab.
func (a *App) placeClientAt(mx, my int32) {
	w := a.clientWin.w
	if w <= 0 {
		w = clientWinDefW
	}
	a.clientWin.x = mx - w/2
	a.clientWin.y = my - floatTitleH/2
	a.clientWin.placed = true
}

func (a *App) clientWinRect(w, h int32) sdl.Rect {
	if r, ok := a.seedPanelFromSlot(&a.clientWin, slotPanelClient, clientWinDefW, clientWinDefH, clientWinMinW, clientWinMinH, w, h); ok {
		return r
	}
	return a.clientWin.rect(clientWinDefW, clientWinDefH, clientWinMinW, clientWinMinH, w, h)
}

// drawFloatClient draws the pinned server's window; pressed is the per-frame press edge, so one press grabs one window.
func (a *App) drawFloatClient(w, h int32, pressed *bool) {
	if !a.splitActive() {
		return
	}
	c := a.ctx
	wasActive := a.clientWin.dragging || a.clientWin.resizing // detect the drag/resize-end frame for slot persistence
	r := a.clientWinRect(w, h)
	c.Fill(r, ColBackground)
	c.Border(r, ColAccent)
	c.Fill(sdl.Rect{X: r.X, Y: r.Y, W: r.W, H: floatTitleH}, ColPanelHi)
	if a.clientHdrName != a.splitTab.state.serverName { // memoized: no per-frame concat
		a.clientHdrName = a.splitTab.state.serverName
		a.clientHdr = "▣ " + a.clientHdrName
	}
	c.LabelClipped(r.X+10, r.Y+8, r.W-102, a.clientHdr, ColAccent)
	tgl := sdl.Rect{X: r.X + r.W - 92, Y: r.Y + 5, W: 60, H: floatTitleH - 10}
	tglLabel := "Full view"
	if a.clientFull {
		tglLabel = "Compact"
	}
	if c.Button(tgl, tglLabel) {
		a.clientFull = !a.clientFull
	}
	c.TooltipAfter("cli-full", tgl, "Show the WHOLE theme (emote grid, buttons…) — view-only; chat in the strip below. Roughly doubles render cost while open.")
	if c.Button(sdl.Rect{X: r.X + r.W - 26, Y: r.Y + 5, W: 20, H: floatTitleH - 10}, "x") {
		a.clearSplit()
		return
	}
	a.floatWinDrag(&a.clientWin, sdl.Rect{X: r.X, Y: r.Y, W: r.W - 98, H: floatTitleH}, pressed)
	// Before the body, so a corner press resizes rather than landing in the log or input beneath it.
	grip := sdl.Rect{X: r.X + r.W - floatGripSz, Y: r.Y + r.H - floatGripSz, W: floatGripSz, H: floatGripSz}
	a.floatWinResize(&a.clientWin, grip, r, clientWinMinW, clientWinMinH, pressed)
	if wasActive && !a.clientWin.dragging && !a.clientWin.resizing { // drag/resize just ended → remember where
		a.persistPanelSlot(slotPanelClient, r, w, h)
	}
	body := sdl.Rect{X: r.X, Y: r.Y + floatTitleH, W: r.W, H: r.H - floatTitleH}
	if a.clientFull && a.canRenderFullClient() {
		a.drawClientFull(w, h, body, pressed)
	} else {
		a.drawClientBody(body)
	}
	a.drawResizeGrip(grip)
}

// canRenderFullClient is false in the layout editors: they reskin drawCourtroom globally.
func (a *App) canRenderFullClient() bool {
	return !a.classicEdit && !a.layoutEdit
}

// drawClientBody lays out the pinned server's stage, chat log and IC input; clicking the stage takes control.
func (a *App) drawClientBody(r sdl.Rect) {
	c := a.ctx
	inputRow := sdl.Rect{X: r.X, Y: r.Y + r.H - splitInputH, W: r.W, H: splitInputH}
	sceneH := r.W * 3 / 4
	if maxH := (r.H - splitInputH) * 55 / 100; sceneH > maxH {
		sceneH = maxH
	}
	stage := sdl.Rect{X: r.X, Y: r.Y, W: r.W, H: sceneH}
	a.splitVP.Render(c.Ren, &a.splitRoom.Scene, stage)
	a.clientControlClick(stage) // click the stage → take control of this server
	logTop := stage.Y + stage.H + 3
	logRect := sdl.Rect{X: r.X, Y: logTop, W: r.W, H: inputRow.Y - logTop}
	c.Fill(sdl.Rect{X: logRect.X, Y: logRect.Y - 2, W: logRect.W, H: 1}, ColPanelHi) // rule above the log
	a.drawSplitLog(logRect, a.splitTab.state)
	a.drawSplitInput(inputRow)
}

// drawClientFull blits the view-only pinned courtroom into the window above a live IC input strip.
func (a *App) drawClientFull(w, h int32, body sdl.Rect, pressed *bool) {
	c := a.ctx
	inputRow := sdl.Rect{X: body.X, Y: body.Y + body.H - splitInputH, W: body.W, H: splitInputH}
	view := sdl.Rect{X: body.X, Y: body.Y, W: body.W, H: body.H - splitInputH}
	a.renderFullClientTexture(w, h)
	if a.clientTex == nil {
		c.LabelClipped(view.X+10, view.Y+10, view.W-20, "Full-theme view unavailable on this renderer.", ColTextDim)
		a.drawSplitInput(inputRow)
		return
	}
	a.handleClientZoomPan(view, pressed) // scroll = zoom (cursor-anchored), drag = pan
	a.clientControlClick(view)           // a plain click on the client = take control of that server
	src := a.clientViewSrc()             // sub-rect of the texture from zoom + pan
	c.copy(a.clientTex, &src, &view)
	const ctlHint = "▶ Click to control this server (buttons + chat)"
	hintPill := sdl.Rect{X: view.X, Y: view.Y, W: c.TextWidth(ctlHint) + 12, H: 18}
	c.Fill(hintPill, sdl.Color{R: 0, G: 0, B: 0, A: 150})
	c.LabelClipped(hintPill.X+6, hintPill.Y+3, view.W-12, ctlHint, ColAccent)
	// Memoized so the per-frame draw never calls Sprintf.
	pct := int(a.clientZoom*100 + 0.5)
	if pct != a.clientZoomLblPct {
		a.clientZoomLblPct = pct
		a.clientZoomLbl = fmt.Sprintf("Zoom %d%%  ·  scroll to zoom · drag to pan", pct)
	}
	pill := sdl.Rect{X: view.X, Y: view.Y + view.H - 18, W: c.TextWidth(a.clientZoomLbl) + 12, H: 18}
	c.Fill(pill, sdl.Color{R: 0, G: 0, B: 0, A: 150})
	c.LabelClipped(pill.X+6, pill.Y+3, view.W-12, a.clientZoomLbl, ColAccent)
	a.drawSplitInput(inputRow) // quick-chat strip (sendICSplit) — fire a line without taking control
}

// clientViewSrc is the sub-rectangle of clientTex shown in the window for the current zoom and pan.
func (a *App) clientViewSrc() sdl.Rect {
	z := a.clientZoom
	if z < clientZoomMin {
		z = clientZoomMin
	}
	tw, th := float64(a.clientTexW), float64(a.clientTexH)
	sw, sh := tw/z, th/z
	sx := a.clientPanX*tw - sw/2
	sy := a.clientPanY*th - sh/2
	sx = value.Clamp(sx, 0, tw-sw)
	sy = value.Clamp(sy, 0, th-sh)
	return sdl.Rect{X: int32(sx), Y: int32(sy), W: int32(sw), H: int32(sh)}
}

// handleClientZoomPan applies wheel zoom at the cursor, drag pan and double-click reset over the full view.
func (a *App) handleClientZoomPan(view sdl.Rect, pressed *bool) {
	c := a.ctx
	if a.clientZoom < clientZoomMin {
		a.clientZoom = clientZoomMin
	}
	hover := pointIn(c.mouseX, c.mouseY, view)
	if hover && c.wheelY != 0 { // zoom around the cursor
		old := a.clientZoom
		nz := old * clientZoomStep
		if c.wheelY < 0 {
			nz = old / clientZoomStep
		}
		nz = value.Clamp(nz, clientZoomMin, clientZoomMax)
		if nz != old {
			src := a.clientViewSrc()
			fx := float64(c.mouseX-view.X) / float64(view.W)
			fy := float64(c.mouseY-view.Y) / float64(view.H)
			texX := float64(src.X) + fx*float64(src.W) // texture point under the cursor
			texY := float64(src.Y) + fy*float64(src.H)
			tw, th := float64(a.clientTexW), float64(a.clientTexH)
			sw, sh := tw/nz, th/nz
			a.clientZoom = nz
			a.clientPanX = (texX - fx*sw + sw/2) / tw // keep that point under the cursor
			a.clientPanY = (texY - fy*sh + sh/2) / th
			a.clampClientPan()
		}
		c.wheelY = 0 // consumed
	}
	if a.clientZoom > clientZoomMin { // drag to pan (only meaningful when zoomed)
		if *pressed && hover {
			*pressed = false
			a.clientPanning = true
			a.clientPanGrabX, a.clientPanGrabY = c.mouseX, c.mouseY
			a.clientPanBaseX, a.clientPanBaseY = a.clientPanX, a.clientPanY
		}
		if !c.mouseDown {
			a.clientPanning = false
		}
		if a.clientPanning {
			tw, th := float64(a.clientTexW), float64(a.clientTexH)
			sw, sh := tw/a.clientZoom, th/a.clientZoom
			a.clientPanX = a.clientPanBaseX - float64(c.mouseX-a.clientPanGrabX)/float64(view.W)*sw/tw
			a.clientPanY = a.clientPanBaseY - float64(c.mouseY-a.clientPanGrabY)/float64(view.H)*sh/th
			a.clampClientPan()
		}
	} else {
		a.clientPanning = false
		a.clientPanX, a.clientPanY = 0.5, 0.5
	}
}

// clampClientPan keeps the zoomed source window inside the texture (half-extent is 0.5/zoom, normalized).
func (a *App) clampClientPan() {
	half := 0.5 / a.clientZoom
	a.clientPanX = value.Clamp(a.clientPanX, half, 1-half)
	a.clientPanY = value.Clamp(a.clientPanY, half, 1-half)
}

// renderFullClientTexture draws the pinned courtroom into clientTex at the logical screen size, with input cleared.
// View-only because the kit is single-instance: an interactive second courtroom collides widget ids and App state.
func (a *App) renderFullClientTexture(w, h int32) {
	c := a.ctx
	if w <= 0 || h <= 0 {
		return
	}
	if a.clientTex == nil || a.clientTexW != w || a.clientTexH != h {
		if a.clientTex != nil {
			_ = a.clientTex.Destroy()
			a.clientTex = nil
		}
		tex, err := c.Ren.CreateTexture(uint32(sdl.PIXELFORMAT_ABGR8888), sdl.TEXTUREACCESS_TARGET, w, h)
		if err != nil {
			return
		}
		a.clientTex, a.clientTexW, a.clientTexH = tex, w, h
	}

	// Deferred so a panic inside drawCourtroom cannot leave the screen rendering into the texture.
	prevTarget := c.Ren.GetRenderTarget()
	if c.Ren.SetRenderTarget(a.clientTex) != nil {
		return
	}
	// Inherits the ambient text device scale: changing textDevPct here would purge the font caches every frame.
	// clientTex is logical-sized and blitLabel divides back to logical, so text stays its logical size.
	defer func() {
		_ = c.Ren.SetRenderTarget(prevTarget)
		s := float32(a.UIScale()) / 100 // restore main's per-frame render scale
		if s <= 0 {
			s = 1 // never strand the renderer at scale 0 (UIScale unset)
		}
		_ = c.Ren.SetScale(s, s)
		c.endRenderScaleOverride()
	}()
	// Without this the chatbox's device-exact blit reads the live UI scale and draws pinned chat text too big.
	c.beginRenderScaleOverride(DefaultScalePct)
	_ = c.Ren.SetScale(1, 1)
	_ = c.Ren.SetDrawColor(0, 0, 0, 255)
	_ = c.Ren.Clear()

	// msRaster lives in sessionState, so pointing at the pinned tab's state gives the pass that tab's own.
	savedSess := a.sessionState
	savedVP := a.d.Viewport
	savedScreen := a.screen // view-only pass must not change the primary's screen…
	// …tooltip. c.tipAnchor needs no save: the mouse is parked off-screen and only Tooltip's hover check writes it.
	// If anything ever writes tipText outside that check, save tipAnchor with it.
	savedTip := c.tipText
	savedSeqLen := len(c.fieldSeq)
	in := a.snapshotInput() // …focus order, or handle any input

	a.sessionState = a.splitTab.state // promotes a.sess / a.room / a.icInput / a.emote* / msRaster … to the pinned tab
	a.d.Viewport = a.splitVP
	a.pinnedPass = true

	a.drawCourtroom(w, h)

	a.pinnedPass = false
	a.sessionState = savedSess // back to the primary; the pass's side effects stayed on the pinned tab's state
	a.d.Viewport = savedVP
	a.screen = savedScreen
	c.tipText = savedTip
	if len(c.fieldSeq) > savedSeqLen {
		c.fieldSeq = c.fieldSeq[:savedSeqLen] // drop the pinned client's field ids from Tab-cycle
	}
	a.restoreInput(in)
}

// ctxInput holds the per-frame Ctx input fields, cleared for the view-only pass with the mouse parked off-screen.
type ctxInput struct {
	mouseX, mouseY, downX, downY, wheelY      int32
	clicked, dblClick, tripleClick            bool
	rightClicked                              bool
	mouseDown, middleHeld                     bool
	backspace, enter, tabPressed, escPressed  bool
	keyPressed, hotkey                        sdl.Keycode
	typed, pasted, pastedRaw, dropped, dragID string
	copyReq, cutReq, selectAll, wheelTaken    bool
	undoReq, redoReq                          bool
	wordBack                                  bool
}

func (a *App) snapshotInput() ctxInput {
	c := a.ctx
	in := ctxInput{
		mouseX: c.mouseX, mouseY: c.mouseY, downX: c.downX, downY: c.downY, wheelY: c.wheelY,
		clicked: c.clicked, dblClick: c.dblClick, tripleClick: c.tripleClick, rightClicked: c.rightClicked,
		mouseDown: c.mouseDown, middleHeld: c.middleHeld,
		backspace: c.backspace, enter: c.enter, tabPressed: c.tabPressed, escPressed: c.escPressed,
		keyPressed: c.keyPressed, hotkey: c.hotkey,
		typed: c.typed, pasted: c.pasted, pastedRaw: c.pastedRaw, dropped: c.dropped, dragID: c.dragID,
		copyReq: c.copyReq, cutReq: c.cutReq, selectAll: c.selectAll, wheelTaken: c.wheelTaken,
		undoReq: c.undoReq, redoReq: c.redoReq,
		wordBack: c.wordBack,
	}
	c.mouseX, c.mouseY = -30000, -30000 // park off-screen: every hovering()/pointIn is false
	c.downX, c.downY, c.wheelY = -30000, -30000, 0
	c.clicked, c.dblClick, c.tripleClick, c.rightClicked = false, false, false, false
	c.mouseDown, c.middleHeld = false, false
	c.backspace, c.enter, c.tabPressed, c.escPressed = false, false, false, false
	c.keyPressed, c.hotkey = 0, 0
	c.typed, c.pasted, c.pastedRaw, c.dropped, c.dragID = "", "", "", "", ""
	c.copyReq, c.cutReq, c.selectAll, c.wheelTaken = false, false, false, false
	c.undoReq, c.redoReq = false, false
	c.wordBack = false
	return in
}

func (a *App) restoreInput(in ctxInput) {
	c := a.ctx
	c.mouseX, c.mouseY, c.downX, c.downY, c.wheelY = in.mouseX, in.mouseY, in.downX, in.downY, in.wheelY
	c.clicked, c.dblClick, c.tripleClick, c.rightClicked = in.clicked, in.dblClick, in.tripleClick, in.rightClicked
	c.mouseDown, c.middleHeld = in.mouseDown, in.middleHeld
	c.backspace, c.enter, c.tabPressed, c.escPressed = in.backspace, in.enter, in.tabPressed, in.escPressed
	c.keyPressed, c.hotkey = in.keyPressed, in.hotkey
	c.typed, c.pasted, c.pastedRaw, c.dropped, c.dragID = in.typed, in.pasted, in.pastedRaw, in.dropped, in.dragID
	c.copyReq, c.cutReq, c.selectAll, c.wheelTaken = in.copyReq, in.cutReq, in.selectAll, in.wheelTaken
	c.undoReq, c.redoReq = in.undoReq, in.redoReq
	c.wordBack = in.wordBack
}

// drawSplitInput draws the pinned pane's IC field, which edits that tab's own icInput and sends through sendICSplit.
func (a *App) drawSplitInput(r sdl.Rect) {
	c := a.ctx
	c.Fill(sdl.Rect{X: r.X, Y: r.Y, W: r.W, H: 1}, ColPanelHi) // rule above the input
	box := sdl.Rect{X: r.X + 6, Y: r.Y + 5, W: r.W - 12, H: r.H - 10}
	s := a.splitTab.state
	primary, emoji := a.icFieldFonts(s.icInput)
	var send bool
	s.icInput, send = c.TextFieldEmoji("ic-split", box, s.icInput, "Chat in the pinned server — click to focus", primary, emoji)
	// The notice box blocks the pointer for the whole frame, leaving a focused field's Enter able to fire during a ban
	// notice; a line the user did not see themselves send is wrong on whichever server receives it.
	if send && !a.serverNoticeDlg.open {
		a.sendICSplit()
	}
}

// sendICSplit sends on the pinned server by pointing App at the pinned tab's state around sendIC.
// sendIC and its helpers never touch a.room; this is synchronous, so no frame or tab pump can interleave.
func (a *App) sendICSplit() {
	if a.splitTab == nil {
		return
	}
	savedFocus := a.ctx.focusID
	saved := a.sessionState
	a.sessionState = a.splitTab.state // cleared input, lastSent* markers and the rate-limit stamp land on the pinned tab
	a.sendIC()
	a.sessionState = saved
	// sendIC's random-emote path refocuses "ic"; keep the caret in the pinned pane.
	if savedFocus == "ic-split" {
		a.ctx.focusNext = "ic-split"
	}
}

// splitLogWrapMaxLines caps one entry's wrapped rows, derived so a legitimate message is never clipped.
// wrapToWidth needs a finite cap: maxLines <= 0 cuts to nothing, unlike WrapText.
const splitLogWrapMaxLines = icLineCap / oocWrapMinCharsPerRow

type splitLogRow struct {
	text string
	col  sdl.Color
}

// drawSplitLog renders the pinned session's IC log into r, with wrapping cached by width and log seq.
func (a *App) drawSplitLog(r sdl.Rect, s *sessionState) {
	c := a.ctx
	font := c.LogFont(a.logPct)
	lineH := int32(font.Height()) + logRowGapPx
	wrapW := r.W - 8
	if wrapW != a.splitWrapW || s.icLogSeq != a.splitWrapSeq || a.splitPinEpoch != a.splitWrapEpoch ||
		a.logPct != a.splitWrapPct || c.fontChainGen != a.splitWrapGen {
		a.splitWrapW, a.splitWrapSeq, a.splitWrapEpoch = wrapW, s.icLogSeq, a.splitPinEpoch
		a.splitWrapPct, a.splitWrapGen = a.logPct, c.fontChainGen
		a.splitWrapRows = a.splitWrapRows[:0]
		for i := range s.icLog {
			e := &s.icLog[i]
			col := ColText
			if e.color > 0 {
				col = render.TextColor(e.color)
			}
			// Measure in the face this pane draws in, not WrapText's: they differ with a custom font or zoom.
			// constFont because every row uses the log's primary face, with no per-row font pick or emoji raster.
			for _, ln := range wrapToWidth(constFont(font), e.text, wrapW, splitLogWrapMaxLines) {
				a.splitWrapRows = append(a.splitWrapRows, splitLogRow{text: ln, col: col})
			}
		}
	}
	rows := a.splitWrapRows
	clipPrev, clipHad := c.pushClip(r)
	y := r.Y + r.H - lineH // newest line pinned to the bottom, drawing upward
	for ri := len(rows) - 1; ri >= 0; ri-- {
		if y < r.Y-lineH {
			break
		}
		c.LabelClippedFont(font, r.X+4, y, wrapW, rows[ri].text, rows[ri].col)
		y -= lineH
	}
	c.popClip(clipPrev, clipHad)
}

// crossfadeDur is the speaker-swap blend from prefs, zero under Reduce motion.
func (a *App) crossfadeDur() time.Duration {
	if a.d.Prefs.Load().ReduceMotionOn {
		return 0
	}
	return time.Duration(a.d.Prefs.Load().CrossfadeMsVal) * time.Millisecond
}

// SetSpriteCapBase stores the display-derived decode-downscale base, for applySpriteCap to re-derive the cap live.
func (a *App) SetSpriteCapBase(px int) { a.spriteCapBase = px }

// applySpriteCap pushes the effective decode-downscale cap to the decoder pool; decoded textures keep their size.
func (a *App) applySpriteCap() {
	a.d.Decoder.SetSpriteCap(config.EffectiveSpriteCap(a.spriteCapBase, a.d.Prefs.Load().SpriteDownscaleOff, a.d.Prefs.Load().SpriteDownscalePctVal))
	a.d.Decoder.SetAnimatedSpriteCap(a.d.Prefs.Load().AnimatedSpriteCapPxVal)
	a.d.Decoder.SetAnimatedBudgetMiB(a.d.Prefs.Load().AnimatedBudgetMiB())
	a.d.Decoder.SetAnimatedDecodeConcurrency(a.d.Prefs.Load().AnimDecodeConcurrency())
}

// webAOSpriteHold lets a cached sprite finish decoding, so it doesn't start on the previous sprite; too short to notice.
const webAOSpriteHold = 150 * time.Millisecond

// vpSpriteLoadMode maps the loading-mode pref to the renderer: Wait and Default are courtroom message gates,
// so they fall back to hold-previous and a timed-out hold keeps the previous sprite instead of a blank.
func (a *App) vpSpriteLoadMode() int {
	mode := a.d.Prefs.Load().SpriteLoadModeVal
	if mode == config.SpriteLoadWait || mode == config.SpriteLoadDefault {
		return config.SpriteLoadHoldPrev
	}
	return mode
}

// applyTimingTo pushes the persisted prefs into a room; the crawl applies from the next message.
func (a *App) applyTimingTo(room *courtroom.Courtroom) {
	if room == nil {
		return
	}
	crawlMs, stayMs, _ := a.d.Prefs.Load().Timing()
	room.Typewriter.Interval = time.Duration(crawlMs) * time.Millisecond
	room.TextStay = time.Duration(stayMs) * time.Millisecond
	room.Typewriter.BlipRate, room.Typewriter.BlipOnSpaces = a.d.Prefs.Load().BlipTyping() // #7: blip cadence + skip-whitespace
	room.CatchUp, room.CatchUpThreshold = a.d.Prefs.Load().CatchUp()
	room.SpriteWait = a.d.Prefs.Load().SpriteLoadModeVal == config.SpriteLoadWait              // "Hold the message": hold until its speaker sprite decodes
	room.SpriteWaitTimeout = time.Duration(a.d.Prefs.Load().SpriteWaitMs()) * time.Millisecond // its user-tunable hold cap
	if a.d.Prefs.Load().SpriteLoadModeVal == config.SpriteLoadHoldPrev {
		room.SpriteWait, room.SpriteWaitTimeout = true, webAOSpriteHold
	}
	room.SpriteWaitPair = a.d.Prefs.Load().SpriteWaitPair                                // strictness: gate on the pair partner too
	room.SpriteWaitPreanim = a.d.Prefs.Load().SpriteWaitPreanim                          // strictness: gate on the preanim too
	room.SequentialWait = a.d.Prefs.Load().SpriteLoadModeVal == config.SpriteLoadDefault // "Default": wait for every asset a message presents
	room.ShoutBypassQueue = a.d.Prefs.Load().ShoutBypassQueue                            // AO2 parity: shouts skip the queue (toggleable)
	room.ShoutDuration = courtroom.DefaultShoutDuration                                  // core-timing knobs: 0 = the canonical defaults
	if ms := a.d.Prefs.Load().ShoutDurationMsVal; ms != 0 {
		room.ShoutDuration = time.Duration(ms) * time.Millisecond
	}
	room.PreanimTimeout = courtroom.DefaultPreanimTimeout
	if ms := a.d.Prefs.Load().PreanimTimeoutMsVal; ms != 0 {
		room.PreanimTimeout = time.Duration(ms) * time.Millisecond
	}
	room.QueueCap = courtroom.DefaultQueueCap // 0-pref = the canonical depth; always assigned so a nuke-reset restores it
	if n := a.d.Prefs.Load().ICQueueCapVal; n != 0 {
		room.QueueCap = n
	}
	room.CatchUpLinger = time.Duration(a.d.Prefs.Load().CatchUpLingerMsVal) * time.Millisecond
	// Shared with newRoom, which seeds every other room from it, so there is one definition of what a room shows.
	a.applyVisualPrefsToRoom(room)
	room.AdditiveText = a.d.Prefs.Load().AdditiveText  // #14 2.8 additive: honor incoming ADDITIVE=1 append (default ON)
	room.StreamMusic = a.d.Prefs.Load().MusicStreaming // §1.3: OFF = never fetch a /play track (Now-Playing still tracks it)
}

// applyMusicStreaming persists the streaming toggle and pushes it to the room; off stops the current track at once.
func (a *App) applyMusicStreaming(on bool) {
	a.d.Prefs.Update(func(
		sn *config.
			Settings) {

		sn.
			MusicStreaming =

			on

	})

	if a.room != nil {
		a.room.StreamMusic = on
	}
	if !on {
		a.d.Audio.StopMusic()           // halt the current track and cancel any pending fetch
		a.musicTabDucked = false        // stream stopped: not ducked (invariant)
		a.musicAwaitURL = ""            // and no pending un-duck (nothing will be delivered)
		a.musicAwaitSince = time.Time{} // clear the timeout stamp with the await it belongs to
	}
}

// applyMusicAcrossTabs persists the cross-tab music toggle; on clears both silencers, off re-ducks at once.
// On is unconditional so it also frees a stream stuck behind an await that never arrives (see settleAwaitedMusic).
// Off keeps the stream playing with its volume down, so flipping back on restores it in place.
func (a *App) applyMusicAcrossTabs(on bool) {
	a.d.Prefs.Update(func(
		sn *config.
			Settings) {

		sn.
			MusicAcrossTabs =

			on

	})

	if on {
		a.musicTabDucked = false
		a.musicAwaitURL = ""
		a.musicAwaitSince = time.Time{}
		a.applyAudioVolumes()
	} else {
		a.musicTabDucked = true
		a.applyAudioVolumes()
	}
}

// musicResumeMaxSeekSec caps the resume seek only when no takeover snapshot exists, so the duration is unknown:
// past this a seek likely overshoots the end. The snapshot path in resumeSeek wraps by real duration instead.
const musicResumeMaxSeekSec = 600 // 10 minutes

// resumeSeek returns where to seek a resumed stream from a swap-out snapshot and whether to play it at all.
// Unknown duration restarts from 0, because a clock seek could land past the end. A loop wraps by duration.
// A non-looping track that ended while parked does not play. Negative elapsed clamps to 0: a negative math.Mod
// would fail the seek and silently restart.
func resumeSeek(snapPos, snapDur, elapsedSec float64, loop bool) (seekSec float64, play bool) {
	if elapsedSec < 0 {
		elapsedSec = 0
	}
	if snapDur <= 0 {
		return 0, true // unknown length: honest restart-from-top
	}
	base := snapPos + elapsedSec
	if loop {
		return math.Mod(base, snapDur), true // multi-wrap is fine
	}
	if base >= snapDur {
		return 0, false // one-shot finished while parked: don't restart
	}
	return base, true
}

// resumeActiveTabMusic re-seeds the active tab's area song into the single stream on a room build.
// The same track just un-ducks, picking up where it was; a different one is fetched and seeks to where it would be.
// With StreamMusic off nothing is fetched and only Now-Playing is tracked.
func (a *App) resumeActiveTabMusic() {
	track := a.sess.MusicTrack
	if track == "" {
		return
	}
	a.room.Scene.MusicTrack = track
	if !a.room.StreamMusic || a.d.Audio == nil {
		return // §1.3: OFF fetches/plays nothing; no device = nothing to duck or seek
	}
	// The MC's loop flags are not kept on the session, so a resumed area track loops on the client.
	// No fade (effects = 0): to the listener the track was already playing.
	const resumeLoop = true
	const resumeEffects = 0
	url := a.urls.MusicURL(track)
	sameTrack := a.d.Audio.CurrentMusicURL() == url && a.d.Audio.MusicPlaying()
	if sameTrack {
		// The stream is already this track, kept rolling across the switch, so no delivery is coming: un-duck now.
		a.applyResumeDuck(true, url)
		return
	}
	// Decide seekSec and whether to play first, so an ended one-shot does not leave a dangling await below.
	seekSec := 0.0
	play := true
	if snapPos, snapDur, snapAt, ok := a.d.Audio.SwappedOutSnap(url); ok {
		// Exact path: the snapshot position plus the time played during the download, wrapped by real duration.
		elapsed := a.now().Sub(snapAt).Seconds()
		seekSec, play = resumeSeek(snapPos, snapDur, elapsed, resumeLoop)
	} else if !a.musicStartedAt.IsZero() {
		// No snapshot (resolver miss, mod or midi with unknown length, or a first play): capped wall-clock estimate.
		if el := a.now().Sub(a.musicStartedAt).Seconds(); el > 0 && el <= musicResumeMaxSeekSec {
			seekSec = el
		}
	}
	if !play {
		// The parked one-shot ended, reachable only if resumeLoop is false. Leave the stream and clear the await:
		// nothing will be delivered: a held await would duck this stream forever.
		a.musicAwaitURL = ""
		a.musicAwaitSince = time.Time{}
		a.musicTabDucked = false
		a.applyAudioVolumes()
		return
	}
	// Hold the duck and set the await before the fetch, so settleAwaitedMusic un-ducks only when the bytes land.
	a.applyResumeDuck(false, url)
	a.d.Audio.PlayMusicAt(url, resumeLoop, resumeEffects, seekSec) // AssetType: Music
}

// applyResumeDuck is the duck decision: on the same track un-duck now; otherwise hold the duck and await url,
// because un-ducking would make the foreign stream audible during the fetch.
func (a *App) applyResumeDuck(sameTrack bool, url string) {
	if sameTrack {
		a.musicAwaitURL = ""
		a.musicAwaitSince = time.Time{}
		a.musicTabDucked = false
	} else if a.musicTabDucked {
		// Arm only when there is a duck to hold, like the DJ /play path. Under MusicAcrossTabs it is already down,
		// and a track that never arrives would trip settleAwaitedMusic's timeout, silencing an audible stream.
		// There is no reliable 404 signal at release time, so this must be decided when arming.
		a.musicAwaitURL = url       // un-duck only once THIS track is the one playing
		a.musicAwaitSince = a.now() // stamp for the never-arrives timeout release
	}
	// The active tab now owns the stream, so its per-server music volume governs it.
	a.musicOwnerKey = a.serverKey
	a.applyAudioVolumes()
}

// activeCharName is the character folder outgoing messages use: the iniswap override if set (AO2-Client set_iniswap
// semantics, where the server keeps the list character), else our picked character.
func (a *App) activeCharName() string {
	if a.iniChar != "" {
		return a.iniChar
	}
	return a.myCharName()
}

// setIniswap applies a custom character override ("" reverts) and reloads the emote list.
func (a *App) setIniswap(name string) {
	a.iniChar = name
	a.charDefaultSide = "" // the new folder's char.ini decides the default side; until it lands there is none
	a.emoteAsk, a.emoteOnAsk = nil, nil
	a.emoteIdx, a.emoteRow = 0, 0 // new active folder = new emote list: start at the first
	if a.activeCharName() == "" {
		a.emotes = nil // a spectator has no character to go back to
	}
	a.loadCharINI()
}

// wornIniswap is the iniswap being worn, or "" in our own character.
func (a *App) wornIniswap() string {
	if strings.EqualFold(a.iniChar, a.myCharName()) {
		return ""
	}
	return a.iniChar
}

// cachedPage resolves a grid cell's texture page through a generation-keyed cache: evictions bump the generation
// and textures are destroyed only after that, so pointers are valid while it holds.
func (a *App) cachedPage(pages *[]*render.TexturePage, gen *uint64, n, idx int, base string) (*render.TexturePage, bool) {
	g := a.d.Store.Generation()
	if len(*pages) != n {
		*pages = make([]*render.TexturePage, n)
		*gen = g
	} else if *gen != g {
		for i := range *pages {
			(*pages)[i] = nil
		}
		*gen = g
	}
	if idx < 0 || idx >= n {
		return nil, false
	}
	if p := (*pages)[idx]; p != nil {
		return p, true
	}
	page, ok := a.d.Store.Get(base)
	if !ok {
		return nil, false
	}
	(*pages)[idx] = page
	return page, true
}

// demandAsset paces one visible cell's asset asks, reporting false only if every format was probed to exhaustion.
// That check precedes the pacing: a 404'd base never becomes resident, so asks would otherwise repeat forever.
// "Not asked yet" still answers true.
func (a *App) demandAsset(stamps *[]time.Time, n, idx int, base string, t assets.AssetType, alts ...string) bool {
	if idx < 0 || idx >= n {
		return false
	}
	if assets.IsMissing(a.d.Media, base, t) {
		return false
	}
	if a.iconAskBudget <= 0 {
		return true // budget spent this frame, not a verdict on the asset
	}
	if len(*stamps) != n {
		*stamps = make([]time.Time, n)
	}
	now := time.Now()
	if now.Sub((*stamps)[idx]) < charIconRetryInterval {
		return true
	}
	(*stamps)[idx] = now
	a.iconAskBudget--
	a.d.Media.Get(assets.ChainKey(base, t), media.Later, 0, alts...)
	return true
}

// charINIFileName is the per-character config every character folder holds.
const charINIFileName = "char.ini"

// charINIURL builds a character's char.ini location.
//
// Through CharFolder, which alone decides casing, per-segment escaping and nested names, so the cache key matches.
func (a *App) charINIURL(name string) string {
	return a.urls.CharFolder(name) + charINIFileName
}

// warmCharINI speculatively fetches a hovered character's char.ini so the eventual pick is a memory hit.
func (a *App) warmCharINI(name string) {
	if name == "" || name == a.iniWarmed || a.urls.Origin() == "" {
		return
	}
	a.iniWarmed = name
	a.d.Media.Get(assets.RawKey(a.charINIURL(name)), media.Later, media.Quiet) // raw text: char.ini
}

// previewEmoteCap bounds one previewed character's parsed emote list (hard rule 4).
const previewEmoteCap = 256

// previewIdleAnim is the conventional resting pose both preview surfaces probe first on hover (webAO URL convention);
// packs without it are corrected from their char.ini.
const previewIdleAnim = "normal"

// ensurePreviewEmotes loads a previewed character's emote list once, parsing off-thread into previewEmoteRes.
func (a *App) ensurePreviewEmotes(name string) {
	if name == "" || name == a.previewChar || a.urls.Origin() == "" {
		return
	}
	a.previewChar = name
	a.previewAnims = nil
	url := a.charINIURL(name)
	key := a.serverKey
	mgr := a.d.Media
	ch := a.previewEmoteRes
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), smallFetchTimeout)
		defer cancel()
		// Layered: a character from the user's own pack must show their emotes, not the server's.
		data, err := assets.Raw(ctx, mgr, url)
		if err != nil {
			return
		}
		ini, err := courtroom.ParseCharINI(data)
		if err != nil || ini == nil {
			return
		}
		anims := make([]string, 0, len(ini.Emotes))
		for i, e := range ini.Emotes {
			if i >= previewEmoteCap {
				break
			}
			anims = append(anims, e.Anim)
		}
		ch <- previewEmoteFetch{key: key, char: name, anims: anims}
	}()
}

// pollPreviewEmotes drains a finished parse. Every screen that can call ensurePreviewEmotes must call this,
// or the parse goroutine blocks on the one-element channel.
func (a *App) pollPreviewEmotes() {
	select {
	case res := <-a.previewEmoteRes:
		if res.key != a.serverKey || res.char != a.previewChar {
			return
		}
		a.previewAnims = res.anims
		if len(res.anims) == 0 {
			return
		}
		// The box outlives the trigger cell, so a late parse must correct it here.
		a.correctPortraitPreview(res.char)
	default:
	}
}

// previewPortraitAnim returns the emote the char-select grid shows: "normal", or the pack's first emote once the
// parsed char.ini lacks it. Until then it answers "normal", so a common pack costs one probe.
func (a *App) previewPortraitAnim(name string) string {
	if name != a.previewChar || len(a.previewAnims) == 0 {
		return previewIdleAnim // not parsed (yet): the optimistic convention
	}
	for _, anim := range a.previewAnims {
		// Case-insensitive: emote anims are lowercased into the URL (segPath), so "Normal" is the base already probed.
		if strings.EqualFold(anim, previewIdleAnim) {
			return previewIdleAnim
		}
	}
	return a.previewAnims[0]
}

// setCharPortraitPreview points the hover box at name's portrait; idempotent, as HoverPreview fires every frame.
func (a *App) setCharPortraitPreview(name string) {
	anim := a.previewPortraitAnim(name)
	a.previewBase = a.urls.Emote(name, anim, courtroom.EmoteIdle)
	a.notePreviewChar(name)
	a.d.Media.Get(assets.ChainKey(a.previewBase, assets.AssetTypeCharSprite), media.Now, 0, a.urls.EmoteAlts(name, anim, courtroom.EmoteIdle)...) // AssetType: CharSprite (preview)
}

// correctPortraitPreview moves an open portrait only if "normal" is still shown and the pack has no such emote.
func (a *App) correctPortraitPreview(name string) {
	if a.previewBase != a.urls.Emote(name, previewIdleAnim, courtroom.EmoteIdle) {
		return
	}
	if a.previewPortraitAnim(name) == previewIdleAnim {
		return
	}
	a.setCharPortraitPreview(name)
}

// clampEmoteSel keeps a still-valid emote index and row across a reload, and otherwise zeroes both.
func clampEmoteSel(idx, row, n int) (int, int) {
	if idx < 0 || idx >= n {
		return 0, 0
	}
	return idx, row
}

// loadCharINI fetches the active character's char.ini, using the iniswap override if set.
func (a *App) loadCharINI() {
	name := a.activeCharName()
	if a.sess == nil || name == "" {
		return
	}
	url := a.charINIURL(name)
	a.charINIBusy = true
	key := a.serverKey
	mgr := a.d.Media
	ch := a.charINIres
	go func() {
		// Layered: a character from the user's own folders must bring its own emote list.
		data, err := assets.Raw(context.Background(), mgr, url)
		if err != nil {
			ch <- charINIFetch{key: key, char: name, err: err}
			PushWake() // wake the event-driven loop so Background drains this at idle=0
			return
		}
		ini, err := courtroom.ParseCharINI(data)
		ch <- charINIFetch{key: key, char: name, ini: ini, err: err}
		PushWake() // wake the event-driven loop so Background drains this at idle=0
	}()
}

func (a *App) pollCharINI() {
	if a.pinnedPass {
		return // the full-theme pinned render must not drain the primary's char.ini result
	}
	select {
	case res := <-a.charINIres:
		if res.key != a.serverKey || res.char != a.activeCharName() {
			return // another server's or another character's char.ini, landing after a tab switch or a swap
		}
		a.charINIBusy = false
		a.Scheduler.Invalidate(reasonDamage) // the emote list just changed (and "Loading emotes…" must clear): force one redraw, like the character list does on its packet
		// The page caches key by index, so a same-length iniswap would show the old character's buttons.
		a.emoteBtnOff, a.emoteBtnOn, a.emoteIconPages = nil, nil, nil
		if res.err != nil || res.ini == nil {
			// Say why the emote list is a bare default.
			reason := "empty char.ini"
			if res.err != nil {
				reason = res.err.Error()
			}
			a.warnLine = clampLine("char.ini for " + a.activeCharName() + ": " + reason + " — using a default emote")
			a.warnAt = time.Now()
			a.emotes = []courtroom.Emote{{Comment: "normal", Anim: "normal", Preanim: "-"}}
			a.emoteIdx, a.emoteRow = clampEmoteSel(a.emoteIdx, a.emoteRow, len(a.emotes))
			// Clear it, or the previous character's default survives and pos_remove offers a /pos it never asked for.
			// AO2 returns "wit" for an unreadable ini (text_file_functions.cpp:480-483), like defaultSide().
			a.charDefaultSide = ""
			return
		}
		a.emotes = res.ini.Emotes
		if len(a.emotes) == 0 {
			a.emotes = []courtroom.Emote{{Comment: "normal", Anim: "normal", Preanim: "-"}}
		}
		// Our side comes from our char.ini (AO2-Client semantics), never from whoever spoke last; /pos overrides it.
		// charDefaultSide is AO2's default_side (courtroom.cpp:4723), set even when empty to not survive an iniswap.
		side := strings.ToLower(strings.TrimSpace(res.ini.Side))
		a.charDefaultSide = side
		// AO2 takes the side from char.ini when the character or iniswap changes (update_character). A reload of the
		// character whose char.ini already set it, as coming back to a tab does, keeps the player's /pos (#141).
		if side != "" && res.char != a.sideFromINI {
			a.sidePref = side
		}
		a.sideFromINI = res.char
		a.charBlips = res.ini.Blips
		// Custom shout menu: the base "custom" entry (renamed by custom_name) plus the named 2.10 interjections.
		a.customShouts = res.ini.CustomShouts
		a.customIdx = -1 // base custom
		a.customName = res.ini.CustomName
		// Keep the selection across a reactivation reload. A real character change zeroes these before the fetch.
		a.emoteIdx, a.emoteRow = clampEmoteSel(a.emoteIdx, a.emoteRow, len(a.emotes))
		a.emoteAsk, a.emoteOnAsk = nil, nil // fresh char: re-demand its button art from scratch
		// LOW priority sheds under load: the first few emotes' idle sprites.
		me := a.activeCharName()
		for i, e := range a.emotes {
			if i >= 8 {
				break
			}
			// A mixed-naming pack may ship this emote unprefixed; one spelling would 404 and flag it missing.
			a.d.Media.Get(assets.ChainKey(a.urls.Emote(me, e.Anim, courtroom.EmoteIdle), assets.AssetTypeCharSprite), media.Later, 0, a.urls.EmoteAlts(me, e.Anim, courtroom.EmoteIdle)...) // AssetType: CharSprite
		}
	default:
	}
}

func (a *App) myCharName() string {
	if a.sess == nil || a.sess.MyCharID < 0 || a.sess.MyCharID >= len(a.sess.Chars) {
		return ""
	}
	return a.sess.Chars[a.sess.MyCharID].Name
}
