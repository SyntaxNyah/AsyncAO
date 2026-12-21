package ui

// The floating Extras box: a non-blocking panel for AsyncAO features an AO2 theme has no button for.
// Floating windows draw last in their kit layers and share one per-frame press edge.

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/helper/parse"
	"github.com/SyntaxNyah/AsyncAO/internal/helper/value"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	extrasBoxW = int32(380) // main box default width
	extrasBoxH = int32(520) // main box default height
	extrasMinW = int32(300) // resize floor: 2 columns stay readable
	// extrasMinH is the resize floor: title, 4 volume rows, 2 cells and the hint; the grid scrolls the rest.
	extrasMinH    = int32(240)
	extrasVolRowH = int32(21) // one volume-slider row at the top of the box
	extrasTitleH  = int32(26) // title bar / drag handle height (main + torn boxes)
	extrasGripSz  = int32(16) // bottom-right resize grip
	// extrasHintH reserves the bottom hint line so the scrolling grid stops clear of it.
	extrasHintH = int32(24)
	// extrasScrollW is the scrollbar width; extrasScrollStep is one wheel notch, under a cell plus gap.
	extrasScrollW    = int32(10)
	extrasScrollStep = int32(38)

	detachedBoxW   = int32(176) // a torn-off widget's own little box (default)
	detachedBoxH   = int32(66)
	detachedMinW   = int32(120) // resize floor: the label + close still fit
	detachedMinH   = int32(54)
	detachedGripSz = int32(12) // smaller resize grip for the little torn-off boxes
	extrasTearPx   = int32(8)  // drag a grid cell this far to tear it loose
)

// extrasWidget is one entry in the Extras box: a labelled action to click or drag out into its own box.
type extrasWidget struct {
	label, desc, key string // key = hotkey id ("" = none), surfaced in the tooltip
	run              func()
}

// detachedWidget is a widget in its own box; id indexes extrasWidgets, w/h are 0 until resized.
type detachedWidget struct {
	id   int
	x, y int32
	w, h int32
}

// panelSlot is one row of panelSlotTable; fw and open are plain functions because the table is package-level
// (zero-alloc rule) and the state is per App. open gates magnetism: a closed floatWin keeps a real rect().
type panelSlot struct {
	slot                   string
	fw                     func(*App) *floatWin
	defW, defH, minW, minH int32
	open                   func(*App) bool
}

// Nominal heights for panels whose real default is computed at draw time; only the magnetism list uses them.
const (
	panelNomBanH    = int32(600) // banBoxDims default (ban kind) height
	panelNomBanMinH = int32(556) // banBoxDims default (ban kind) minimum height
	panelNomHKH     = int32(520) // hotkey sheet's usual opened height
	panelNomPairH   = int32(560) // pairPanelRect's default-height clamp ceiling
)

// panelSlotTable lists the persistable floatWin panels except msgWin, for applyProfile's .placed reset and the live
// magnetism list; it is iterated only on cold paths and during a drag, so no settled frame touches it.
// Adding a panel needs a slotPanel const, a row here and seed/persist wiring in its draw.
var panelSlotTable = []panelSlot{
	{slotPanelPair, func(a *App) *floatWin { return &a.pairWin }, pairPanelDefW, panelNomPairH, pairPanelMinW, pairPanelMinH, func(a *App) bool { return a.panelShown(floatID{layer: floatPair}) }},
	// The mod dashboard hides while its ban box is open, so the magnetism list must skip it too.
	{slotPanelMod, func(a *App) *floatWin { return &a.modWin }, modDashW, modDashH, modDashMinW, modDashMinH, func(a *App) bool { return a.panelShown(floatID{layer: floatModDash}) }},
	{slotPanelCM, func(a *App) *floatWin { return &a.cmWin }, cmPanelDefW, cmPanelDefH, cmPanelMinW, cmPanelMinH, func(a *App) bool { return a.panelShown(floatID{layer: floatCM}) }},
	{slotPanelHK, func(a *App) *floatWin { return &a.hkWin }, hkSheetDefW, panelNomHKH, hkSheetMinW, hkSheetMinH, func(a *App) bool { return a.panelShown(floatID{layer: floatHotkeys}) }},
	{slotPanelEvid, func(a *App) *floatWin { return &a.evidWin }, evidPanelDefW, evidPanelDefH, evidPanelMinW, evidPanelMinH, func(a *App) bool { return a.panelShown(floatID{layer: floatEvidence}) }},
	{slotPanelModcall, func(a *App) *floatWin { return &a.modcallWin }, modcallPanelDefW, modcallPanelDefH, modcallPanelMinW, modcallPanelMinH, func(a *App) bool { return a.panelShown(floatID{layer: floatModcall}) }},
	{slotPanelBan, func(a *App) *floatWin { return &a.banWin }, banBoxDefW, panelNomBanH, banBoxMinW, panelNomBanMinH, func(a *App) bool { return a.panelShown(floatID{layer: floatBan}) }},
	{slotPanelDebug, func(a *App) *floatWin { return &a.debugWin }, debugPanelW, debugPanelH, debugPanelMinW, debugPanelMinH, func(a *App) bool { return a.panelShown(floatID{layer: floatDebug}) }},
	{slotPanelClient, func(a *App) *floatWin { return &a.clientWin }, clientWinDefW, clientWinDefH, clientWinMinW, clientWinMinH, func(a *App) bool { return a.panelShown(floatID{layer: floatClient}) }},
	{slotPanelPieces, func(a *App) *floatWin { return &a.piecesWin }, toolboxPiecesW, toolboxPiecesMaxH, toolboxPiecesMinW, toolboxPiecesMinH, func(a *App) bool { return a.panelShown(floatID{layer: floatPieces}) }},
	{slotPanelTimer, func(a *App) *floatWin { return &a.timerWin }, timerPanelDefW, timerPanelDefH, timerPanelMinW, timerPanelMinH, func(a *App) bool { return a.panelShown(floatID{layer: floatTimer}) }},
	{slotPanelLogin, func(a *App) *floatWin { return &a.loginWin }, loginPanelDefW, loginPanelDefH, loginPanelMinW, loginPanelMinH, func(a *App) bool { return a.panelShown(floatID{layer: floatLogin}) }},
	{slotPanelPairPop, func(a *App) *floatWin { return &a.pairPopWin }, pairPopPanelDefW, pairPopPanelDefH, pairPopPanelMinW, pairPopPanelMinH, func(a *App) bool { return a.panelShown(floatID{layer: floatPairPopup}) }},
}

// extrasWidgets returns the widget table, built once; the closures capture the stable *App, so caching is safe.
func (a *App) extrasWidgets() []extrasWidget {
	if a.extrasWidgetCache == nil {
		a.extrasWidgetCache = []extrasWidget{
			{"Character", "Open character select", hotkeyCharMenu, func() { a.runHotkeyAction(hotkeyCharMenu) }},
			{"Random char", "Swap to a random free character", hotkeyRandomChar, func() { a.runHotkeyAction(hotkeyRandomChar) }},
			{"Jukebox", "Your saved music playlists", hotkeyJukebox, func() { a.runHotkeyAction(hotkeyJukebox) }},
			{"Background", "Change the courtroom background", hotkeyBackground, func() { a.runHotkeyAction(hotkeyBackground) }},
			{"Evidence", "Add / view case evidence", hotkeyEvidence, func() { a.runHotkeyAction(hotkeyEvidence) }},
			{"Call Mod", "Call a moderator to this room", hotkeyModcall, func() { a.runHotkeyAction(hotkeyModcall) }},
			{"Mod / CM", "Server-aware moderation + room (CM) controls — ban/kick with a live command preview", hotkeyModDash, func() { a.runHotkeyAction(hotkeyModDash) }},
			{"Pair", "Pair up — share the stage with another character", hotkeyPairMenu, func() { a.runHotkeyAction(hotkeyPairMenu) }},
			{"Login", "Log in with saved credentials", hotkeyLogin, func() { a.openLoginDialog() }},
			{"★ Fav Emotes", "Floating box of just your starred emotes", hotkeyFavEmotes, func() {
				a.openFloatPanel(floatFavEmotes)
			}},
			{"Hotkeys", "Show every keyboard shortcut, including your custom ones (F1)", "", func() { a.openHotkeyCheatSheet() }},
			{"Debug", "Diagnostics: server software, live packet inspector, performance + asset/prefetch stats, and the failure log (F8, or Settings → Power user)", "", func() { a.toggleDebugPanel() }},
			{"Timer", "A personal countdown timer + alarm (for RP / casing pace)", "", func() { a.openTimer() }},
			{"Sprite Style", "Recolour / glow / warp your character — other AsyncAO players see it", "", func() { a.openSpriteStyle() }},
			{"SFX Browser", "Browse, preview (▶) and favourite (★) sounds for your next IC message — incl. any sound by name", "", func() { a.toggleSfxBrowser() }},
			{"Screenshot", "Save a PNG of the current frame to the screenshots\\ folder next to AsyncAO — for sharing a moment", hotkeyScreenshot, func() { a.runHotkeyAction(hotkeyScreenshot) }},
			{"Logs", "Search your saved chat transcripts — any server, any session, filter by text", "", func() { a.openLogBrowser(); a.navigation.Go(ScreenLogs) }},
			{"Help", "Glossary of AO terms + a privacy explainer — what IC / OOC / CM / WTCE / HDID mean, and what a server can see", "", func() { a.openHelp(0) }},
			{"Group Chat", "Private DMs & group chats with other AsyncAO players — over the server's /pm, never the room", "", func() { a.toggleMessages() }},
			{"Settings", "Open settings", hotkeySettings, func() { a.runHotkeyAction(hotkeySettings) }},
			{"Disconnect", "Leave this server", "", func() { a.requestDisconnect() }},
			// Last on purpose: torn-off boxes are saved by their place in this table, so a new entry goes at the end.
			{"Wardrobe", "Your saved characters, in folders, and the server's iniswaps", hotkeyWardrobe, func() { a.runHotkeyAction(hotkeyWardrobe) }},
			{"Server settings", "What you can change about this area, the server and its plugins (servers with the settings_list feature)", "", func() { a.toggleServerSettings() }},
			{"Commands", "Every command you may use here, in groups, with fields to fill in (servers with the command_packets feature)", "", func() { a.toggleTool(toolCommands) }},
			{"Quick commands", "A small window with your own buttons, your favourite commands and a search", "", func() { a.toggleTool(toolQuick) }},
		}
	}
	return a.extrasWidgetCache
}

// toggleExtrasBox shows or hides the box (hotkeyExtras, or Esc in the bare courtroom).
func (a *App) toggleExtrasBox() {
	a.toggleFloatPanel(floatExtras)
}

// extrasPalette is the resolved Extras-box theme for a frame; empty prefs keep the stock kit colours.
type extrasPalette struct {
	bg, bg2, border, title, text sdl.Color
	gradient                     bool
}

// extrasPalette resolves the hex prefs over the stock palette; blank or invalid entries keep the stock colour.
func (a *App) extrasPalette() extrasPalette {
	bgH, bg2H, brH, tiH, txH, grad := a.d.Prefs.Load().ExtrasBoxStyle()
	p := extrasPalette{bg: uikit.ColPanel, bg2: uikit.ColPanel, border: uikit.ColAccent, title: uikit.ColPanelHi, text: uikit.ColText, gradient: grad}
	if c, ok := parse.HexColor(bgH); ok {
		col := sdl.Color(c)
		p.bg, p.bg2 = col, col // gradient bottom defaults to the top until set
	}
	if c, ok := parse.HexColor(bg2H); ok {
		col := sdl.Color(c)
		p.bg2 = col
	}
	if c, ok := parse.HexColor(brH); ok {
		col := sdl.Color(c)
		p.border = col
	}
	if c, ok := parse.HexColor(tiH); ok {
		col := sdl.Color(c)
		p.title = col
	}
	if c, ok := parse.HexColor(txH); ok {
		col := sdl.Color(c)
		p.text = col
	}
	return p
}

// blockingCourtPopup reports a popup that takes the whole screen, so the Extras box and torn-off panels yield to it.
func (a *App) blockingCourtPopup() bool {
	// Floating panels (pair, mod, CM, evidence, ban box, timer, login, pair popup, pinned pieces) stay out: they fence
	// by footprint, and adding one would make extrasSurfaceLive false and disable its own fence.
	// Not courtroomModalUp's set: this adds classicEdit. Ask courtroomModalUp whether drawCourtroomModals will take the
	// screen.
	return a.ctx.Layers.IsOpen(wardrobeLayerID) || a.ctx.Layers.IsOpen(jukeboxLayerID) || a.tabLayerOpen(bgPickerLayerID) || a.tabLayerOpen(sfxBrowserInputID) ||
		a.classicEdit
}

// courtModalOpen reports whether any pointer-fencing popup is up.
// Input paths use this, while panel visibility uses blockingCourtPopup.
func (a *App) courtModalOpen() bool {
	return a.blockingCourtPopup()
}

// Key-capture targets are kind:value strings. The value stays with its owner; the one KeyCapture owns only the arm.
const (
	captureHotkeyKind      = "hotkey"
	captureMacroKind       = "macro"
	captureHoldKind        = "hold"
	captureJukeKind        = "juke"
	captureShownameKind    = "showname"
	captureICPhraseKind    = "ic"
	captureStylePresetKind = "style"
)

func (a *App) armKeyCapture(kind, value string) {
	a.keyCapture.Arm(kind + ":" + value)
}

func (a *App) keyCaptureIs(kind, value string) bool {
	targetKind, targetValue, ok := strings.Cut(a.keyCapture.Target(), ":")
	return ok && targetKind == kind && targetValue == value
}

func (a *App) keyCaptureKind(kind string) bool {
	targetKind, _, ok := strings.Cut(a.keyCapture.Target(), ":")
	return ok && targetKind == kind
}

func (a *App) cancelKeyCaptureKind(kind string) {
	if a.keyCaptureKind(kind) {
		a.keyCapture.Cancel()
	}
}

// capturingKey reports whether the one key-bind capture is armed; Escape cancels it before layers see input.
func (a *App) capturingKey() bool { return a.keyCapture.Armed() }

// handleKeyCapture delivers the one capture result to its owner. User key maps keep their bare-key storage; hotkeys
// keep the complete chord so an explicit modifier override fires exactly as displayed.
func (a *App) handleKeyCapture() {
	result := a.keyCapture.HandleInput(a.ctx.Input)
	if result.Cancelled {
		a.hkCache = nil
		return
	}
	if !result.Completed {
		return
	}
	kind, value, _ := strings.Cut(result.Target, ":")
	key := altBindKey(result.Chord)
	switch kind {
	case captureHotkeyKind:
		a.d.Prefs.SetHotkey(value, result.Chord.String())
		a.hkCache = nil
	case captureMacroKind:
		settings.macroKey = key
	case captureHoldKind:
		// Hold-to-clear stores one unmodified key; keep waiting rather than saving a chord its timer cannot fire.
		if result.Chord.Ctrl || result.Chord.Alt || result.Chord.Shift {
			a.armKeyCapture(captureHoldKind, value)
			return
		}
		a.d.Prefs.SetHoldClearKey(result.Chord.Key)
	case captureJukeKind:
		if a.juke != nil {
			a.applyJukeKey(value, key)
		}
	case captureShownameKind:
		a.d.Prefs.SetShownameKeyBind(key, value)
		a.pushDebug(fmt.Sprintf("key %q now sets showname %q", key, value))
		a.refreshShownameKeys()
	case captureICPhraseKind:
		a.d.Prefs.SetICPhraseKey(key, value)
		a.pushDebug(fmt.Sprintf("key %q now sends IC: %q", key, value))
		a.refreshICPhraseKeys()
	case captureStylePresetKind:
		for i, preset := range a.d.Prefs.Load().StylePresets() {
			if preset.Name == value {
				a.d.Prefs.SetStylePresetKey(i, key)
				a.pushDebug(fmt.Sprintf("key %q now applies style %q", key, preset.Name))
				break
			}
		}
	}
}

// extrasSurfaceLive reports whether the Extras surface may show: a live courtroom with no blocking popup;
// torn-off boxes ride on this alone, so they stay when the main box closes.
func (a *App) extrasSurfaceLive() bool {
	return a.activeState().room != nil && a.activeState().sess != nil && !a.blockingCourtPopup()
}

// extrasBoxRect is the main box's rect, clamped on-screen: dragged position once placed, else centred near the top.
func (a *App) extrasBoxRect(w, h int32) sdl.Rect {
	// Seed here so floatRect and the draw agree on frame one.
	a.seedExtrasFromSlot(w, h)
	bw, bh := extrasBoxW, extrasBoxH
	if a.extrasUserW > 0 {
		bw = a.extrasUserW
	}
	if a.extrasUserH > 0 {
		bh = a.extrasUserH
	}
	hiW, hiH := w-16, h-16 // never wider/taller than the window
	if hiW < extrasMinW {
		hiW = extrasMinW
	}
	if hiH < extrasMinH {
		hiH = extrasMinH
	}
	bw, bh = value.Clamp(bw, extrasMinW, hiW), value.Clamp(bh, extrasMinH, hiH)
	x, y := a.extrasBoxX, a.extrasBoxY
	if !a.extrasPlaced {
		x, y = (w-bw)/2, 76
	}
	maxX, maxY := w-bw-8, h-bh-8
	if maxX < 8 {
		maxX = 8
	}
	if maxY < 8 {
		maxY = 8
	}
	return sdl.Rect{X: value.Clamp(x, 8, maxX), Y: value.Clamp(y, 8, maxY), W: bw, H: bh}
}

// seedExtrasFromSlot adopts the saved position and size once, before any drag.
func (a *App) seedExtrasFromSlot(w, h int32) {
	if a.extrasPlaced {
		return
	}
	ov, ok := a.classicOv[slotExtras]
	if !ok {
		return
	}
	r := a.anchoredRect(slotExtras, ov, w, h)
	a.extrasBoxX, a.extrasBoxY = r.X, r.Y
	if r.W > 0 && r.H > 0 {
		a.extrasUserW, a.extrasUserH = value.Clamp(r.W, extrasMinW, w), value.Clamp(r.H, extrasMinH, h)
	}
	a.extrasPlaced = true
}

// persistExtrasSlot saves the box's rect on a drag or resize end frame, never per frame.
func (a *App) persistExtrasSlot(w, h int32) {
	a.persistPanelSlot(slotExtras, a.extrasBoxRect(w, h), w, h)
}

// detachedBoxRect is the i-th torn-off box's rect, clamped to the window.
func (a *App) detachedBoxRect(i int, w, h int32) sdl.Rect {
	d := a.extrasDetached[i]
	bw, bh := detachedBoxW, detachedBoxH
	if d.w > 0 {
		bw = d.w
	}
	if d.h > 0 {
		bh = d.h
	}
	hiW, hiH := w-8, h-8
	if hiW < detachedMinW {
		hiW = detachedMinW
	}
	if hiH < detachedMinH {
		hiH = detachedMinH
	}
	bw, bh = value.Clamp(bw, detachedMinW, hiW), value.Clamp(bh, detachedMinH, hiH)
	maxX, maxY := w-bw-4, h-bh-4
	if maxX < 4 {
		maxX = 4
	}
	if maxY < 4 {
		maxY = 4
	}
	return sdl.Rect{X: value.Clamp(d.x, 4, maxX), Y: value.Clamp(d.y, 4, maxY), W: bw, H: bh}
}

// widgetDetached reports whether widget id is torn out, so the grid skips it.
func (a *App) widgetDetached(id int) bool {
	for _, d := range a.extrasDetached {
		if d.id == id {
			return true
		}
	}
	return false
}

// handleExtrasDrag moves the main box by its title bar; pressed is zeroed when this handle grabs it, one press one box.
func (a *App) handleExtrasDrag(handle sdl.Rect, w, h int32, pressed *bool) {
	c := a.ctx
	dragID := uikit.ID("App.handleExtrasDrag")
	mx, my, _, _, dragging := c.Input.Drag(dragID)
	wasDragging := a.extrasDragging
	if *pressed && a.floatHover(handle) {
		*pressed = false
		c.Input.Capture(dragID)
		mx, my, _, _, dragging = c.Input.Drag(dragID)
		r := a.extrasBoxRect(w, h)
		a.extrasDragging = true
		a.extrasGrabDX, a.extrasGrabDY = mx-r.X, my-r.Y
	}
	if a.extrasDragging && !dragging && c.Input.MouseDown() {
		a.extrasDragging = false
	}
	if !c.Input.MouseDown() {
		a.extrasDragging = false
	}
	if a.extrasDragging {
		a.extrasBoxX, a.extrasBoxY = mx-a.extrasGrabDX, my-a.extrasGrabDY
		a.extrasPlaced = true
		// Piece-to-piece magnet, before the persist below so the snapped spot is saved; extrasBoxRect re-clamps it.
		if !a.siblingMagnetOff() && len(a.panelMagnetRects) > 0 {
			r := a.extrasBoxRect(w, h)
			a.extrasBoxX, a.extrasBoxY, a.alignGuides = snapRectToSiblings(r, a.panelMagnetRects, w, h, a.alignGuides)
		}
	}
	if wasDragging && !a.extrasDragging { // drag just ended → remember where (slot:panel:extras)
		a.persistExtrasSlot(w, h)
	}
}

// handleDetachedDrag moves the i-th torn-off box by its title bar, sharing the press edge and the single grab offset.
func (a *App) handleDetachedDrag(i int, handle sdl.Rect, w, h int32, pressed *bool) {
	c := a.ctx
	dragID := uikit.ID("App.handleDetachedDrag").At(a.extrasDetached[i].id)
	mx, my, _, _, dragging := c.Input.Drag(dragID)
	wasDragging := a.extrasDetachDragging && a.extrasDetachIdx == i // detect this box's drag-end frame
	if *pressed && a.floatHover(handle) {
		*pressed = false
		c.Input.Capture(dragID)
		mx, my, _, _, dragging = c.Input.Drag(dragID)
		a.extrasDetachDragging = true
		a.extrasDetachIdx = i
		a.extrasGrabDX, a.extrasGrabDY = mx-a.extrasDetached[i].x, my-a.extrasDetached[i].y
	}
	if a.extrasDetachDragging && a.extrasDetachIdx == i {
		if !c.Input.MouseDown() {
			a.extrasDetachDragging = false
		} else if !dragging {
			a.extrasDetachDragging = false
		} else {
			a.extrasDetached[i].x = mx - a.extrasGrabDX
			a.extrasDetached[i].y = my - a.extrasGrabDY
			// Magnet, before the drag-end persist: snap the clamped rect, write the top-left back to the raw fields.
			if !a.siblingMagnetOff() && len(a.panelMagnetRects) > 0 {
				r := a.detachedBoxRect(i, w, h)
				a.extrasDetached[i].x, a.extrasDetached[i].y, a.alignGuides = snapRectToSiblings(r, a.panelMagnetRects, w, h, a.alignGuides)
			}
		}
	}
	if wasDragging && !a.extrasDetachDragging { // drag just ended → remember where (torn:widget:<id>)
		a.persistTornWidgetSlot(i, w, h)
	}
}

// detachWidget tears widget id into a new box under the cursor and starts dragging it in the same gesture.
func (a *App) detachWidget(id int, mx, my int32) {
	if a.widgetDetached(id) {
		return // defensive: the grid already hides detached ids
	}
	x, y := mx-detachedBoxW/2, my-extrasTitleH/2
	a.extrasDetached = append(a.extrasDetached, detachedWidget{id: id, x: x, y: y})
	a.openFloatWindow(floatID{layer: floatTornWidget, item: id})
	a.extrasDetachDragging = true
	a.extrasDetachIdx = len(a.extrasDetached) - 1
	a.extrasGrabDX, a.extrasGrabDY = mx-x, my-y
	a.ctx.Input.Capture(uikit.ID("App.handleDetachedDrag").At(id))
}

// tornWidgetSlotKey is the saved key "torn:widget:<id>"; formatted off the hot path only.
func tornWidgetSlotKey(id int) string {
	return tornWidgetSlotPrefix + strconv.Itoa(id)
}

// persistTornWidgetSlot saves the i-th torn-off box's rect as a plain frac, never window-pinned.
func (a *App) persistTornWidgetSlot(i int, w, h int32) {
	if i < 0 || i >= len(a.extrasDetached) {
		return
	}
	key := tornWidgetSlotKey(a.extrasDetached[i].id)
	frac := rectToFrac(a.detachedBoxRect(i, w, h), w, h)
	if a.classicOv == nil {
		a.classicOv = make(map[string][4]float64, classicSlotRegCap)
	}
	a.classicOv[key] = frac
	a.d.Prefs.SetClassicSlot(key, frac)
}

// reattachWidget closes the i-th torn-off box and clears its saved key, so the widget does not re-tear next launch.
func (a *App) reattachWidget(i int) {
	if i < 0 || i >= len(a.extrasDetached) {
		return
	}
	a.clearClassicSlot(tornWidgetSlotKey(a.extrasDetached[i].id)) // capture id BEFORE the splice
	a.closeFloatWindow(floatID{layer: floatTornWidget, item: a.extrasDetached[i].id})
	a.extrasDetached = append(a.extrasDetached[:i], a.extrasDetached[i+1:]...)
	a.extrasDetachDragging = false
}

// reconstructTornWidgets re-tears widgets a prior session left torn, once per session, before the floats draw.
// It runs from drawCourtroom because a detachedWidget stores pixels and needs the window size.
// Unknown ids are ignored, not deleted, so a downgrade round-trips.
func (a *App) reconstructTornWidgets(w, h int32) {
	if a.extrasTornRebuilt {
		return
	}
	a.extrasTornRebuilt = true
	if len(a.classicOv) == 0 {
		return
	}
	widgets := a.extrasWidgets()
	for key, frac := range a.classicOv {
		rest, ok := strings.CutPrefix(key, tornWidgetSlotPrefix)
		if !ok {
			continue
		}
		id, err := strconv.Atoi(rest)
		if err != nil || id < 0 || id >= len(widgets) {
			continue // unknown / malformed id: leave the slot persisted, don't re-tear it
		}
		if a.widgetDetached(id) {
			continue // dedup: already torn (e.g. re-entry after a mid-session detach)
		}
		r := fracToRect(frac, w, h) // torn widgets are unanchored → plain frac→px
		a.extrasDetached = append(a.extrasDetached, detachedWidget{id: id, x: r.X, y: r.Y, w: r.W, h: r.H})
		a.openFloatWindow(floatID{layer: floatTornWidget, item: id})
	}
}

func extrasWidgetID(id int) uikit.WidgetID { return uikit.ID("App.extrasTearDetect").At(id) }

// extrasTearDetect starts a tear-off when cell id is dragged past the threshold; on true the caller must stop the grid.
func (a *App) extrasTearDetect(id int, cell sdl.Rect, pressed *bool) bool {
	c := a.ctx
	dragID := extrasWidgetID(id)
	mx, my, _, _, dragging := c.Input.Drag(dragID)
	if *pressed && a.floatHover(cell) {
		*pressed = false
		c.Input.Capture(dragID)
		mx, my, _, _, dragging = c.Input.Drag(dragID)
		a.extrasPressing = true
		a.extrasPressID = id
		a.extrasPressX, a.extrasPressY = mx, my
	}
	if a.extrasPressing && a.extrasPressID == id && c.Input.MouseDown() && dragging &&
		(value.Abs(int(mx-a.extrasPressX)) > int(extrasTearPx) || value.Abs(int(my-a.extrasPressY)) > int(extrasTearPx)) {
		a.extrasPressing = false
		a.detachWidget(id, mx, my)
		return true
	}
	return false
}

// drawFloatingPanels draws every floating panel in layer order, with one shared press edge for the ordinary panels.
func (a *App) drawFloatingPanels(w, h int32) {
	c := a.ctx
	live := a.extrasSurfaceLive()
	pressed := false
	if live {
		pressed = c.Input.MouseDown() && !a.extrasPrevDown
		a.extrasPrevDown = c.Input.MouseDown()
		// Rebuild the magnet list and clear guides before any drag handler reads them; no-ops on a settled frame.
		a.rebuildPanelMagnetRects(w, h)
		a.alignGuides = a.alignGuides[:0]
		// De-overlap: an open never-placed panel is cascaded off any sibling it nearly covers, once per panel.
		if !a.anyPanelDragging() {
			seeded := false
			for i := range panelSlotTable {
				row := &panelSlotTable[i]
				fw := row.fw(a)
				if !row.open(a) || fw.isOut || fw.placed || fw.deSeeded {
					continue
				}
				r := fw.rect(row.defW, row.defH, row.minW, row.minH, w, h)
				if nr := deOverlapRect(r, a.panelDeOverlapCensus(r, w, h), w, h); nr != r {
					fw.x, fw.y, fw.placed = nr.X, nr.Y, true
				}
				fw.deSeeded, seeded = true, true
			}
			if seeded {
				// Leave the shared buffer empty on settled frames, as rebuildPanelMagnetRects requires.
				a.panelMagnetRects = a.panelMagnetRects[:0]
			}
		}
		if !c.Input.MouseDown() {
			a.extrasPressing = false // a cell press can't outlive the button
			if a.movingFloat().layer != floatNone {
				c.Input.TakeClick() // a finished drag/resize isn't a click on whatever's now underneath
			}
		}
	}
	floating := c.Layers.Floating()
	for {
		widget, _, ok := floating.Next()
		if !ok {
			break
		}
		id, known := a.floatIDForWidget(widget)
		if !known || (!live && id.layer < floatPieces) {
			continue
		}
		if a.floatOpen(id) { // one drawn before it may have closed it
			a.drawFloat(id, w, h, &pressed)
		}
	}
	if live {
		// Alignment guides last, over every ordinary panel; a no-op on a settled frame.
		a.drawPanelAlignGuides(w, h)
	}
}

// drawFloat draws one floating window. pressed is the frame's press edge, which the window that takes it clears.
func (a *App) drawFloat(id floatID, w, h int32, pressed *bool) {
	c := a.ctx
	switch id.layer {
	case floatPieces, floatInvite, floatHotkeys:
		// These bodies publish their own layer scope; do not begin it a second time here.
		a.drawnFloat = id.layer
		defer func() { a.drawnFloat = floatNone }()
		switch id.layer {
		case floatPieces:
			a.drawToolboxPieces(uikit.ID("App.Frame/drawToolboxPieces"), w, h)
		case floatInvite:
			a.drawGroupInviteToast(w, h)
		case floatHotkeys:
			a.drawHotkeyCheatSheet(w, h)
		}
		return
	}
	if a.closeFloat(id) {
		return
	}
	if !a.beginFloatPanel(id, a.floatRect(id, w, h)) {
		return
	}
	defer c.Layers.End()
	a.drawnFloat = id.layer
	defer func() { a.drawnFloat = floatNone }()
	switch id.layer {
	case floatClient:
		a.drawFloatClient(w, h, pressed)
	case floatExtras:
		a.drawExtrasMainBox(w, h, pressed)
	case floatTornWidget:
		a.drawTornWidget(a.tornWidgetIndex(id.item), w, h, pressed)
	case floatFavEmotes:
		a.drawFavEmoteBox(w, h, pressed)
	case floatStyle:
		a.drawSpriteStyleBox(w, h, pressed)
	case floatPair:
		a.drawPairPanel(w, h, pressed)
	case floatModDash:
		a.drawModDashPanel(w, h, pressed)
	case floatDebug:
		a.drawDebugPanel(w, h, pressed)
	case floatFxPicker:
		a.drawFxPicker(w, h)
	case floatColorWheel:
		a.drawICColorWheel(w, h)
	case floatCM:
		a.drawCMPanel(w, h, pressed)
	case floatEvidence:
		a.drawEvidencePanel(w, h, pressed)
	case floatEvidInspector:
		a.drawEvidenceInspectorWindow(w, h, pressed)
	case floatTimer:
		a.drawTimerPanel(w, h, pressed)
	case floatLogin:
		a.drawLoginDialog(w, h, pressed)
	case floatPairPopup:
		a.drawPairPopup(w, h, pressed)
	case floatModcall:
		a.drawModcallPanel(w, h, pressed)
	case floatMessages:
		a.drawMessagesPanel(w, h, pressed)
	case floatBan:
		a.drawModDashBanBox(w, h, pressed)
	case floatTornTab:
		a.drawTornTab(id.item, w, h)
	}
}

// drawExtrasMainBox paints the main box and its 2-column widget grid, with tear-off detection per cell.
func (a *App) drawExtrasMainBox(w, h int32, pressed *bool) {
	c := a.ctx
	r := a.extrasBoxRect(w, h) // seeds from the persisted slot on first open (see extrasBoxRect)
	pal := a.extrasPalette()   // stock colours unless the user themed the box
	if pal.gradient {
		c.Draw.FillGradient(r, pal.bg, pal.bg2)
	} else {
		c.Draw.Fill(r, pal.bg)
	}
	c.Draw.Border(r, pal.border)
	// Title bar / drag handle.
	c.Draw.Fill(sdl.Rect{X: r.X, Y: r.Y, W: r.W, H: extrasTitleH}, pal.title)
	c.Text.Label(r.X+10, r.Y+6, "AsyncAO Extras", pal.text)
	if c.Widgets.ButtonCol(uikit.ID("App.drawExtrasMainBox/x"), sdl.Rect{X: r.X + r.W - 26, Y: r.Y + 4, W: 20, H: extrasTitleH - 8}, "x", pal.bg, pal.title, pal.border, pal.text) {
		a.closeFloatPanel(floatExtras)
		if !a.extrasCloseHintShown { // tell them how to get it back — once per session
			a.extrasCloseHintShown = true
			a.toast.Show(clampLine("Extras hidden — press "+a.actionLabel(hotkeyExtras)+" or Extras → AsyncAO Extras box to reopen"), a.wallNow())
		}
		return
	}
	a.handleExtrasDrag(sdl.Rect{X: r.X, Y: r.Y, W: r.W - 30, H: extrasTitleH}, w, h, pressed)

	// Handled before the grid so a corner press resizes rather than arming a tear on a cell.
	grip := sdl.Rect{X: r.X + r.W - extrasGripSz, Y: r.Y + r.H - extrasGripSz, W: extrasGripSz, H: extrasGripSz}
	a.handleExtrasResize(grip, r, w, h, pressed)
	a.ctx.Widgets.ResizeGrip(grip)

	// Master scales the others; each channel is independent.
	master, music, sfx, blip := a.effectiveVolumes() // per-server when connected, else global
	volY := r.Y + extrasTitleH + 4
	drawVol := func(id, label string, val int) int {
		c.Text.Label(r.X+10, volY+2, label, pal.text)
		track := sdl.Rect{X: r.X + 62, Y: volY + 4, W: r.W - 62 - 48, H: 12}
		nv := int(c.Widgets.Slider(uikit.ID("exvol:").With(id), track, int32(val), 100))
		c.Text.Label(r.X+r.W-42, volY+2, strconv.Itoa(nv)+"%", uikit.ColTextDim)
		volY += extrasVolRowH
		return nv
	}
	if nv := drawVol("master", "Master", master); nv != master {
		a.setEffectiveVolumes(nv, music, sfx, blip)
	}
	if nv := drawVol("music", "Music", music); nv != music {
		a.setEffectiveVolumes(master, nv, sfx, blip)
	}
	if nv := drawVol("sfx", "SFX", sfx); nv != sfx {
		a.setEffectiveVolumes(master, music, nv, blip)
	}
	if nv := drawVol("blip", "Blip", blip); nv != blip {
		a.setEffectiveVolumes(master, music, sfx, nv)
	}

	widgets := a.extrasWidgets()
	// Count shown cells first: content height decides the scrollbar, which takes width from the cells.
	shown := int32(0)
	for id := range widgets {
		if a.widgetDetached(id) {
			continue
		}
		shown++
	}
	g := extrasGridLayout(r, volY, shown)

	// The wheel is consumed so a sibling surface does not read it too; the fence is footprint-scoped.
	if g.maxScroll > 0 {
		if ticks := c.Input.WheelIn(g.view); ticks != 0 {
			a.extrasScroll = value.Clamp(a.extrasScroll-ticks*extrasScrollStep, 0, g.maxScroll)
		}
	}
	a.extrasScroll = value.Clamp(a.extrasScroll, 0, g.maxScroll) // a tear-off can shrink the content under us
	if g.barW > 0 {
		a.extrasScroll = c.Widgets.VScrollbar(uikit.ID("extrasgrid"),
			sdl.Rect{X: g.view.X + g.view.W - extrasScrollW, Y: g.view.Y, W: extrasScrollW, H: g.view.H},
			a.extrasScroll, g.contentH, g.view.H)
	}

	// Draw.PushClip, not SetClipRect: Input.Hovering() honours it, so a half-scrolled cell is not clickable.
	prevClip := c.Draw.PushClip(g.view)
	slot := int32(0) // visible cells compact past torn-off widgets
	for id, wd := range widgets {
		if a.widgetDetached(id) {
			continue
		}
		br := g.cellRect(slot, a.extrasScroll)
		slot++
		if br.Y >= g.view.Y+g.view.H || br.Y+br.H <= g.view.Y {
			continue // scrolled clean out of the viewport — nothing to draw or hit-test
		}
		// Tear-off has priority over the Button. Its cell is clipped to the viewport; it hit-tests with raw PointIn,
		// which the clip does not reach; a fully clipped cell has zero width and misses.
		if a.extrasTearDetect(id, intersectRect(br, g.view), pressed) {
			c.Draw.PopClip(prevClip)
			return // grid changed — stop drawing stale cells this frame
		}
		if c.Widgets.ButtonCol(extrasWidgetID(id), br, wd.label, pal.bg, pal.title, pal.border, pal.text) {
			c.Draw.PopClip(prevClip)
			wd.run()
			return // an action can open a sub-panel / switch screen — stop here
		}
		tip := wd.desc
		if wd.key != "" {
			tip += "  ·  " + a.actionLabel(wd.key)
		}
		c.Tips.TooltipAfter(uikit.ID("fextra:").With(wd.label), br, tip)
	}
	c.Draw.PopClip(prevClip)
	c.Text.LabelClipped(r.X+10, r.Y+r.H-18, r.W-20-extrasGripSz,
		"Drag a widget out to pop it loose · drag the title to move · × closes", pal.text)
}

// extrasGrid is the widget grid's resolved geometry for one frame.
type extrasGrid struct {
	view      sdl.Rect // the clipped scrolling viewport, inside the box
	cellW     int32    // column width after the scrollbar takes its cut
	contentH  int32    // full laid-out height of every visible cell
	maxScroll int32    // contentH - view.H, floored at 0
	barW      int32    // scrollbar column width including its gap (0 = everything fits)
}

// Grid metrics: two columns of 34px cells.
const (
	extrasGridCols = int32(2)
	extrasCellH    = int32(34)
	extrasCellGap  = int32(8)
)

// extrasGridLayout resolves the geometry; the viewport stops extrasHintH short of the bottom and is floored at zero
// height, since a negative one would invert every containment check.
func extrasGridLayout(box sdl.Rect, volY, shown int32) extrasGrid {
	g := extrasGrid{view: sdl.Rect{
		X: box.X + 10,
		Y: volY + 6,
		W: box.W - 20,
		H: box.Y + box.H - extrasHintH - (volY + 6),
	}}
	if g.view.H < 0 {
		g.view.H = 0
	}
	if g.view.W < 0 {
		g.view.W = 0
	}
	if rows := (shown + extrasGridCols - 1) / extrasGridCols; rows > 0 {
		g.contentH = rows*(extrasCellH+extrasCellGap) - extrasCellGap
	}
	if g.contentH > g.view.H {
		g.barW = extrasScrollW + extrasCellGap
		g.maxScroll = g.contentH - g.view.H
	}
	g.cellW = (g.view.W - g.barW - extrasCellGap) / extrasGridCols
	if g.cellW < 0 {
		g.cellW = 0
	}
	return g
}

// cellRect is a cell's screen rect at a scroll offset, row-major.
func (g extrasGrid) cellRect(slot, scroll int32) sdl.Rect {
	col, row := slot%extrasGridCols, slot/extrasGridCols
	return sdl.Rect{
		X: g.view.X + col*(g.cellW+extrasCellGap),
		Y: g.view.Y - scroll + row*(extrasCellH+extrasCellGap),
		W: g.cellW,
		H: extrasCellH,
	}
}

// handleExtrasResize resizes the main box from its grip, pinning the top-left; extrasBoxRect clamps the result.
func (a *App) handleExtrasResize(grip, r sdl.Rect, w, h int32, pressed *bool) {
	c := a.ctx
	resizeID := uikit.ID("App.handleExtrasResize")
	mx, my, _, _, resizing := c.Input.Drag(resizeID)
	wasResizing := a.extrasResizing
	if *pressed && a.floatHover(grip) {
		*pressed = false
		c.Input.Capture(resizeID)
		mx, my, _, _, resizing = c.Input.Drag(resizeID)
		a.extrasResizing = true
		a.extrasBoxX, a.extrasBoxY = r.X, r.Y // pin the corner so resizing doesn't re-center
		a.extrasPlaced = true
		a.extrasGrabDX, a.extrasGrabDY = (r.X+r.W)-mx, (r.Y+r.H)-my
	}
	if a.extrasResizing && !resizing && c.Input.MouseDown() {
		a.extrasResizing = false
	}
	if !c.Input.MouseDown() {
		a.extrasResizing = false
	}
	if a.extrasResizing {
		// Floor here: a size <= 0 would read as unset in extrasBoxRect.
		nw, nh := (mx+a.extrasGrabDX)-r.X, (my+a.extrasGrabDY)-r.Y
		if nw < extrasMinW {
			nw = extrasMinW
		}
		if nh < extrasMinH {
			nh = extrasMinH
		}
		a.extrasUserW, a.extrasUserH = nw, nh
	}
	if wasResizing && !a.extrasResizing { // resize just ended → remember the size (slot:panel:extras)
		a.persistExtrasSlot(w, h)
	}
}

// handleDetachedResize resizes the i-th torn-off box from its grip, pinning the top-left; saved on the end frame.
func (a *App) handleDetachedResize(i int, grip, r sdl.Rect, w, h int32, pressed *bool) {
	c := a.ctx
	resizeID := uikit.ID("App.handleDetachedResize").At(a.extrasDetached[i].id)
	mx, my, _, _, resizing := c.Input.Drag(resizeID)
	wasResizing := a.extrasDetachResizing && a.extrasDetachIdx == i // detect this box's resize-end frame
	if *pressed && a.floatHover(grip) {
		*pressed = false
		c.Input.Capture(resizeID)
		mx, my, _, _, resizing = c.Input.Drag(resizeID)
		a.extrasDetachResizing = true
		a.extrasDetachIdx = i
		a.extrasDetached[i].x, a.extrasDetached[i].y = r.X, r.Y // pin the corner
		a.extrasGrabDX, a.extrasGrabDY = (r.X+r.W)-mx, (r.Y+r.H)-my
	}
	if a.extrasDetachResizing && a.extrasDetachIdx == i {
		if !c.Input.MouseDown() {
			a.extrasDetachResizing = false
		} else if !resizing {
			a.extrasDetachResizing = false
		} else {
			nw, nh := (mx+a.extrasGrabDX)-r.X, (my+a.extrasGrabDY)-r.Y
			if nw < detachedMinW {
				nw = detachedMinW
			}
			if nh < detachedMinH {
				nh = detachedMinH
			}
			a.extrasDetached[i].w, a.extrasDetached[i].h = nw, nh
		}
	}
	if wasResizing && !a.extrasDetachResizing { // resize just ended → remember the size (torn:widget:<id>)
		a.persistTornWidgetSlot(i, w, h)
	}
}

// drawTornWidget draws the i-th torn-off box, draggable and closable.
func (a *App) drawTornWidget(i int, w, h int32, pressed *bool) {
	c := a.ctx
	wd := a.extrasWidgets()[a.extrasDetached[i].id]
	pal := a.extrasPalette() // torn-off boxes share the main box's theme
	r := a.detachedBoxRect(i, w, h)
	if pal.gradient {
		c.Draw.FillGradient(r, pal.bg, pal.bg2)
	} else {
		c.Draw.Fill(r, pal.bg)
	}
	c.Draw.Border(r, pal.border)
	// Title strip = drag handle + close. Identity lives on the body button.
	c.Draw.Fill(sdl.Rect{X: r.X, Y: r.Y, W: r.W, H: extrasTitleH}, pal.title)
	if c.Widgets.ButtonCol(uikit.ID("App.drawTornWidget/x"), sdl.Rect{X: r.X + r.W - 24, Y: r.Y + 4, W: 18, H: extrasTitleH - 8}, "x", pal.bg, pal.title, pal.border, pal.text) {
		a.reattachWidget(i)
		return
	}
	a.handleDetachedDrag(i, sdl.Rect{X: r.X, Y: r.Y, W: r.W - 28, H: extrasTitleH}, w, h, pressed)
	// Handled before the body button so a corner press resizes instead of running the widget.
	grip := sdl.Rect{X: r.X + r.W - detachedGripSz, Y: r.Y + r.H - detachedGripSz, W: detachedGripSz, H: detachedGripSz}
	a.handleDetachedResize(i, grip, r, w, h, pressed)
	body := sdl.Rect{X: r.X + 8, Y: r.Y + extrasTitleH + 6, W: r.W - 16, H: r.H - extrasTitleH - 12}
	if c.Widgets.ButtonCol(uikit.ID("App.drawTornWidget").With(wd.label), body, wd.label, pal.bg, pal.title, pal.border, pal.text) {
		wd.run()
		return
	}
	a.ctx.Widgets.ResizeGrip(grip) // over the body's corner, so it's always visible
	c.Tips.TooltipAfter(uikit.ID("fdetach:").With(wd.label), body, wd.desc)
}
