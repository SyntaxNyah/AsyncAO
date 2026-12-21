package ui

// Multi-server tabs. Every tab owns a courtTab with its sessionState, its model value (tab.Tab: Logs, Draft, Prompts
// and chip identity) and its view state (tabScreen); passes over a tab (the pinned pane, the editor preview) point
// at its state and screen instead of copying them. Background tabs stay connected and drain into their own reducer,
// logs and room. The room is hidden: it animates nothing off screen and stages the latest message settled when the
// tab comes back (courtroom.ViewHidden).
// The shared log caches key on the per-session seq plus a per-view epoch (logViewEpoch, splitPinEpoch), because seqs
// start at 0 in every tab and would collide across a switch.
// Asset caches need nothing: their keys are full URLs.

import (
	"fmt"
	"slices"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/connection"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/helper/text"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/tab"
	"github.com/SyntaxNyah/AsyncAO/internal/tabs"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
)

const (
	// connectionDispatchBudget bounds packets handled for one background tab per frame (and packets drained per
	// background connection), so a busy room can't starve the active tab.
	connectionDispatchBudget = 64
	// backgroundPacketBacklogCap bounds packets deferred for one background tab sharing the active connection; when one
	// fills, the active connection stops draining until the next frame.
	backgroundPacketBacklogCap = connectionDispatchBudget * 4
	// tabChipMaxName clips each part (server name, character, area) of a tab chip's label.
	tabChipMaxName = 14
	// tabBarH is the server-tab strip's height, part of the app-chrome band every screen offsets by.
	tabBarH = 22
	// addTabChipW is the width of the "+" new-session chip at the end of the strip.
	addTabChipW = 26
	// tabDragThreshold is the cursor travel (logical px) past which a press on a chip becomes a reorder drag.
	tabDragThreshold = 6
	// tabTearOffY is the Y (logical px) below which a chip drag stops reordering and pops the tab out on release.
	// Sized for the docked strip; with the menu bar hidden the only effect is a slightly longer pull.
	tabTearOffY = menuBarH + tabBarH + 34
	// themeTabBarKey is the courtroom_design.ini rect that parks the server-tab strip inside a theme's design canvas.
	// Its X/Y are canvas-relative client px, not scaled design px (see tabStripCacheRect). No shipped theme declares
	// it, so seedTabBarDesignRect synthesizes it.
	themeTabBarKey = "asyncao_tabbar"
	// tabBarDesignSeedW is the synthesized rect's width in design px; nothing paints at it, the strip sizes from its
	// chips.
	tabBarDesignSeedW = 240
	// tabChipTextPadX is a chip's padding around its label, including the trailing "✕" on background chips; tabChipGapX
	// is the gap between chips.
	tabChipTextPadX = 28
	tabChipGapX     = 4
	// tabChipBackdropAlpha is the chip fill's opacity in the tab strip and the Settings preview.
	tabChipBackdropAlpha uint8 = 235
	// tabChipTintH is the height of the colour-coding stripe along a chip's top edge.
	tabChipTintH int32 = 3
	// tabChipLabelX and tabChipLabelY place a chip's text; tabChipLabelClip reserves room for the close mark at its
	// right edge, which sits tabChipCloseInset in from that edge.
	tabChipLabelX     int32 = 6
	tabChipLabelY     int32 = 3
	tabChipLabelClip  int32 = 24
	tabChipCloseInset int32 = 14
	// tabChipCloseW is the close hit width; the chip body and drag hit end where it begins.
	tabChipCloseW int32 = 15
)

// courtTab is one player-tab: its session state, its model value in the tab set and its view state. The model
// (t.ref) owns the tab's Logs, Draft, Prompts, colour, name and connection role; nothing here copies them.
type courtTab struct {
	state *sessionState
	scope uikit.Scope
	// ref is the tab's model: identity in the tab set and owner of Logs, Draft and Prompts. Created by tabRefFor.
	ref    *tab.Tab
	unread int  // IC+OOC lines landed while backgrounded
	dead   bool // connection ended while backgrounded
	// deadReason is the close reason, held until the tab is activated: a background drop must not open a dialog over
	// the tab in view.
	deadReason string
	inCourt    bool // a room existed when parked (activation re-enters it)
	// scr is this tab's view state (App.screens entry), resolved once so the per-frame lookups are a pointer read.
	scr *tabScreen
	// chipLabel memoizes the strip label so the always-on tab bar allocates nothing while chipKey is stable.
	chipLabel string
	chipKey   tabChipKey
	// pktWork counts the packets this background tab handled this frame; deferred holds packets waiting for a
	// later frame when a shared active connection delivers more than its budget.
	pktWork  int
	deferred []deferredPacket
}

// bind makes the tab's state use the tab's own Logs, Draft and Prompts: whatever the session built before the tab
// existed is adopted as the tab's, never copied.
func (t *courtTab) bind() {
	if t.state == nil || t.ref == nil {
		return
	}
	if t.state.logs != nil {
		t.ref.Logs = t.state.logs
	}
	if t.state.draft != nil {
		t.ref.Draft = t.state.draft
	}
	if t.state.prompts != nil {
		t.ref.Prompts = t.state.prompts
	}
	t.state.logs = t.ref.Logs
	t.state.draft = t.ref.Draft
	t.state.prompts = t.ref.Prompts
}

// tabLabelHide marks the parts of a chip label the player switched off in Settings; the zero value shows every
// part.
type tabLabelHide struct {
	server    bool
	character bool
	area      bool
}

// tabLabelSegmentID identifies one part of a server-tab label; the values index tabLabelSegments.
type tabLabelSegmentID = config.TabLabelSegmentID

const (
	tabLabelSegmentServer    = config.TabLabelSegmentServerID
	tabLabelSegmentCharacter = config.TabLabelSegmentCharacterID
	tabLabelSegmentArea      = config.TabLabelSegmentAreaID
	tabLabelSegmentCount     = config.TabLabelSegmentCount
)

// tabLabelFormat is the saved tab-label formatting: hidden segments, display order and the delimiter between shown
// segments. The zero value keeps the default order and delimiter.
type tabLabelFormat struct {
	hide      tabLabelHide
	order     string
	delimiter string
	set       bool
}

// tabChipKey is everything a chip's text depends on.
type tabChipKey struct {
	name         string
	char         string
	area         string
	active       bool
	dead         bool
	reconnecting bool
	unread       int
	format       tabLabelFormat
}

// tabLabelFormat reads the saved tab-label switches, order and delimiter; no prefs keeps every default.
func (a *App) tabLabelFormat() tabLabelFormat {
	if a.d.Prefs == nil {
		return tabLabelFormat{}
	}
	s := a.d.Prefs.Load()
	return tabLabelFormat{
		hide:      tabLabelHide{server: !s.TabLabelServer, character: !s.TabLabelCharacter, area: !s.TabLabelArea},
		order:     s.TabLabelOrder,
		delimiter: s.TabLabelDelimiter,
		set:       true,
	}
}

func (a *App) tabName(i int) string {
	if i == a.activeTab {
		return a.activeState().serverName
	}
	return a.tabs[i].state.serverName
}

// fieldScope names the undo/redo history scope of the active tab's text fields: the lobby's tab-less fields use
// scope "tab:0", each tab uses its stable tab ID.
func (a *App) fieldScope() string {
	if t := a.activeTabRef(); t != nil {
		return fmt.Sprintf("tab:%d", a.tabRefFor(t).ID)
	}
	return "tab:0"
}

func (t *courtTab) layerScope() uikit.Scope {
	if t.scope == uikit.GlobalScope {
		t.scope = uikit.NewScope()
	}
	return t.scope
}

func (a *App) activeLayerScope() uikit.Scope {
	if a.drawnPopup != nil {
		return uikit.GlobalScope // a pop-out has its own Ctx and layer list
	}
	if a.passState != nil {
		if t := a.courtTabForState(a.passState); t != nil {
			return t.layerScope()
		}
		if a.splitTab != nil && a.splitTab.state == a.passState {
			return a.splitTab.layerScope()
		}
		if a.passScope == uikit.GlobalScope {
			a.passScope = uikit.NewScope()
		}
		return a.passScope
	}
	if t := a.activeTabRef(); t != nil {
		return t.layerScope()
	}
	return uikit.GlobalScope
}

func (a *App) pinnedLayerScope() uikit.Scope {
	if a.splitActive() {
		return a.splitTab.layerScope()
	}
	return uikit.GlobalScope
}

func (a *App) openTabLayer(id uikit.WidgetID, kind uikit.Layer, opts uikit.CloseOpts) {
	if a.ctx != nil {
		a.ctx.Layers.OpenIn(a.activeLayerScope(), id, kind, opts)
	}
}

func (a *App) closeTabLayer(id uikit.WidgetID) {
	if a.ctx != nil {
		a.ctx.Layers.CloseIn(a.activeLayerScope(), id)
	}
}

func (a *App) tabLayerOpen(id uikit.WidgetID) bool {
	return a.ctx != nil && a.ctx.Layers.IsOpenIn(a.activeLayerScope(), id)
}

func (a *App) beginTabLayer(id uikit.WidgetID, r sdl.Rect) bool {
	return a.ctx != nil && a.ctx.Layers.BeginIn(a.activeLayerScope(), id, r)
}

func (a *App) takeTabLayerClosed(id uikit.WidgetID) (uikit.CloseReason, bool) {
	if a.ctx == nil {
		return 0, false
	}
	return a.ctx.Layers.TakeClosedIn(a.activeLayerScope(), id)
}

func (a *App) raiseTabLayer(id uikit.WidgetID) {
	if a.ctx != nil {
		a.ctx.Layers.RaiseIn(a.activeLayerScope(), id)
	}
}

// activeTabRef is the active tab, or nil while no tab is active (the lobby).
func (a *App) activeTabRef() *courtTab {
	if a.activeTab >= 0 && a.activeTab < len(a.tabs) {
		return a.tabs[a.activeTab]
	}
	return nil
}

// tabKey returns a tab's serverKey, so per-tab colour follows the server; "" for an unkeyed tab.
func (a *App) tabKey(i int) string {
	if i == a.activeTab {
		return a.activeState().serverKey
	}
	if i >= 0 && i < len(a.tabs) {
		return a.tabs[i].state.serverKey
	}
	return ""
}

// tabPalette is the cycle of tab-chip tints; index 0 is no tint.
var tabPalette = []sdl.Color{
	{},                               // 0 = none
	{R: 200, G: 70, B: 70, A: 255},   // red
	{R: 210, G: 140, B: 50, A: 255},  // amber
	{R: 90, G: 170, B: 90, A: 255},   // green
	{R: 70, G: 140, B: 210, A: 255},  // blue
	{R: 160, G: 110, B: 210, A: 255}, // violet
	{R: 200, G: 110, B: 170, A: 255}, // pink
}

// cycleTabColor advances a tab's own chip colour, wrapping back to none.
func (a *App) cycleTabColor(i int) {
	if i < 0 || i >= len(a.tabs) {
		return
	}
	ref := a.tabRefFor(a.tabs[i])
	ref.Colour = uint8((int(ref.Colour) + 1) % len(tabPalette))
}

// tabChipTint returns a tab chip's tint and whether one is set.
func (a *App) tabChipTint(i int) (sdl.Color, bool) {
	if i < 0 || i >= len(a.tabs) {
		return sdl.Color{}, false
	}
	idx := int(a.tabRefFor(a.tabs[i]).Colour)
	if idx <= 0 || idx >= len(tabPalette) {
		return sdl.Color{}, false
	}
	return tabPalette[idx], true
}

// allocateTab claims a tab for a new session, reaping dead tabs first, and reports failure at the cap.
func (a *App) allocateTab() bool {
	if a.activeTab >= 0 {
		a.parkActive() // the new tab must get a fresh state, never share the active tab's
	}
	reaped := false
	for i := 0; i < len(a.tabs); i++ {
		if a.tabs[i].dead && a.tabs[i].state.conn == nil {
			a.forgetTabHistory(a.tabs[i])
			a.ctx.Layers.CloseScope(a.tabs[i].layerScope())
			a.dropTabScreen(a.tabs[i])
			a.tabs = append(a.tabs[:i], a.tabs[i+1:]...)
			if a.activeTab > i {
				a.activeTab--
			}
			i--
			reaped = true
		}
	}
	if reaped {
		a.reapTranscripts() // a reaped dead tab's transcript writer goes with it (F4)
	}
	ct := &courtTab{state: a.activeState(), scope: uikit.NewScope()}
	ref := a.tabRefFor(ct)
	ct.bind()
	if !a.syncTabSet().Open(ref) {
		a.connErr = fmt.Sprintf("%d tabs max — close one first (click its ✕)", a.d.Prefs.Load().TabCap())
		return false
	}
	a.tabs = append(a.tabs, ct)
	a.activeTab = len(a.tabs) - 1
	a.musicActivate(ct)
	return true
}

// tabsFull reports whether allocateTab would find no room; dead tabs give theirs up.
func (a *App) tabsFull() bool {
	return a.syncTabSet().Full()
}

// rememberActiveTab records t as the tab to return to after the active one closes.
func (a *App) rememberActiveTab(t *courtTab) {
	if t == nil {
		return
	}
	a.tabHistory = slices.DeleteFunc(a.tabHistory, func(x *courtTab) bool { return x == t })
	a.tabHistory = append(a.tabHistory, t)
	if len(a.tabHistory) > tabs.MaxTabs {
		a.tabHistory = a.tabHistory[len(a.tabHistory)-tabs.MaxTabs:]
	}
}

// takePreviousActiveTab pops the most recent tab in the return history that is still open and alive, and returns its
// index, or -1 when there is none.
func (a *App) takePreviousActiveTab() int {
	for len(a.tabHistory) > 0 {
		last := a.tabHistory[len(a.tabHistory)-1]
		a.tabHistory = a.tabHistory[:len(a.tabHistory)-1]
		if last == nil || last.dead || last.state == nil || last.state.sess == nil {
			continue
		}
		for i, t := range a.tabs {
			if t == last {
				return i
			}
		}
	}
	return -1
}

// forgetTabHistory drops t from the return history: a closed tab is never returned to.
func (a *App) forgetTabHistory(t *courtTab) {
	a.tabHistory = slices.DeleteFunc(a.tabHistory, func(x *courtTab) bool { return x == t })
}

// parkActive leaves the live session with its tab, its room hidden and its message raster dropped, and gives App a
// fresh one.
func (a *App) parkActive() {
	if a.activeTab < 0 || a.activeTab >= len(a.tabs) {
		return
	}
	a.closeRosterMenu()
	a.closeMusicMenu()
	a.rememberActiveTab(a.activeTabRef())
	// where the reader was at the bottom when leaving, the messages that arrive in the background start the
	// unread stretch, so the divider is drawn at the position last seen.
	if a.activeScreen().icStick {
		a.logs().MarkICRead()
	}
	// The main pane is a stage, not a tab: rebind it away from this tab (chat text, animation state, held sprites and
	// icon pages) while keeping the pane's bounded white-glyph cache. No background tab owns graphics memory.
	mp := a.mainDrawingPane()
	mp.stage.Rebind()
	mp.clearAllPageCaches()
	a.tabs[a.activeTab].inCourt = a.activeState().room != nil
	if a.activeState().room != nil {
		a.activeState().room.SetView(courtroom.ViewHidden) // the room lives with its tab and stages what arrives when shown again
	}
	// Clear the message duck before composing volumes, or a cross-tab stream sticks at 35% with nothing on stage:
	// resetSessionState clears the flag without re-applying volumes. buildRoom recomputes it on return.
	a.activeScreen().musicDucked = false
	a.activeTab = -1 // first, so the fresh state below is not given to the parked tab
	a.musicActivate(nil)
	a.applyAudioVolumes() // push the volume change to the mixer (no-op if no Audio)
	a.resetSessionState()
}

// activateTab restores a parked session, parking whatever is active and landing on the right screen.
func (a *App) activateTab(i int) {
	if i < 0 || i >= len(a.tabs) || i == a.activeTab {
		return
	}
	// The URL builder is per-tab and rebuildAssetOrigin doesn't run on a switch, so the local-pack layer must
	// re-register this tab's origin here. Deferred because the dead-tab arms return early.
	defer a.applyFolders()
	if a.tabs[i] == a.splitTab {
		a.clearSplit() // the pinned tab is becoming the primary
	}
	a.parkActive()
	t := a.tabs[i]
	a.tabRefFor(t)
	t.bind()
	a.forgetDrawnFrame()
	t.unread = 0
	a.activeTab = i
	if lg := t.state.logsRef(); lg.ICReadMark() < len(lg.IC()) {
		a.tabScreen(t).jumpUnread = true // show where the missed messages start
	}
	a.lobby.isForNewTab = false
	// Bump the epoch so the shared log caches can't serve the parked tab's lines, even on a rapid A→B→A round trip.
	a.logViewEpoch++
	a.toast.Clear() // warnings are per-session context
	// Field undo histories are per tab: switch to this tab's own stacks instead of wiping them all.
	a.ctx.Fields.SetHistoryScope(a.fieldScope())
	if t.dead && a.activeState().sess != nil && t.inCourt {
		// Died in the background while in court: the drop couldn't open a dialog then, so show the stored reason now,
		// over the restored courtroom. The socket is already gone.
		a.showRoom() // back on screen WITHOUT fresh-entry resets (parked iniswap/pos survive)
		// freezeSessionUnderDialog stops the audio: buildRoom re-seeds the area's music assuming a live session, and a
		// dead tab must not play.
		a.freezeSessionUnderDialog(t.deadReason)
		t.dead = false    // consumed: the dialog now owns this drop (Back to lobby / Reconnect finish it)
		t.deadReason = "" // and the latched reason has been shown
		a.ensureThemeForSession()
		a.updatePresence()
		return
	}
	if t.dead {
		// a tab that died in the background keeps its logs until the player closes it. With a session it
		// opens on a frozen courtroom under the disconnect dialog; with none, the lobby shows the latched reason.
		name, reason := a.activeState().serverName, t.deadReason
		if reason == "" {
			reason = "connection closed"
		}
		if a.activeState().sess != nil {
			t.inCourt = true
			a.showRoom()
			t.dead = false
			t.deadReason = ""
			a.freezeSessionUnderDialog(reason)
			a.ensureThemeForSession()
			a.updatePresence()
			return
		}
		a.updatePresence()
		a.ensureThemeForSession()
		a.navigation.Go(ScreenLobby)
		a.connErr = name + ": " + reason
		return
	}
	if a.activeState().sess == nil {
		// A tab without a session at all (never created in a connected state): tear it down, returning to the
		// previously active tab or the lobby.
		name := a.activeState().serverName
		a.deliberateClose = true
		a.closeActiveTab()
		a.deliberateClose = false
		a.resetSessionState()
		if prev := a.takePreviousActiveTab(); prev >= 0 {
			a.applyAudioVolumes()
			a.activateTab(prev)
			return
		}
		a.updatePresence()
		a.ensureThemeForSession()
		a.navigation.Go(ScreenLobby)
		a.connErr = name + " disconnected while backgrounded"
		return
	}
	a.musicActivate(t)
	if t.inCourt {
		a.showRoom() // the tab's own room, WITHOUT the fresh-entry resets (enterCourtroom is for a fresh entry only)
	} else {
		a.navigation.Go(ScreenCharSelect)
	}
	a.revealPendingEffects(t.state, a.activeScreen()) // background WT/CE banner and evidence popup wait for this
	a.ensureThemeForSession()                         // the tab's theme binding follows it in
	a.updatePresence()
}

// moveTab reorders the strip through the tab set, keeping activeTab on the same session.
func (a *App) moveTab(from, to int) {
	s := a.syncTabSet()
	if !s.Move(from, to) {
		return
	}
	ordered := make([]*courtTab, 0, len(a.tabs))
	for _, ref := range s.Tabs() {
		if t := a.courtTabForRef(ref); t != nil {
			ordered = append(ordered, t)
		}
	}
	a.tabs = ordered
	a.activeTab = s.ActiveIndex()
}

// closeActiveTab disconnects the live session and removes its tab.
func (a *App) closeActiveTab() {
	a.dropRoom() // the room lives as long as its tab
	if a.activeTab >= 0 && a.activeTab < len(a.tabs) {
		a.musicApply(a.musicPolicy().Closed(a.tabRefFor(a.tabs[a.activeTab]), a.wallNow()))
		a.forgetTabHistory(a.tabs[a.activeTab])
		a.ctx.Layers.CloseScope(a.tabs[a.activeTab].layerScope())
		a.dropTabScreen(a.tabs[a.activeTab])
		a.tabs = append(a.tabs[:a.activeTab], a.tabs[a.activeTab+1:]...)
	}
	a.activeTab = -1
	a.reapTranscripts() // F4: any session this slot held is over — don't strand its writer
}

// closeParkedTab disconnects a BACKGROUND tab (chip ✕).
func (a *App) closeParkedTab(i int) {
	if i < 0 || i >= len(a.tabs) || i == a.activeTab {
		return
	}
	t := a.tabs[i]
	if t == a.splitTab {
		a.clearSplit()
	}
	if t.state.room != nil {
		t.state.room.Silence()
		t.state.room = nil // the room lives as long as its tab
	}
	if t.state.conn != nil {
		_ = t.state.conn.RemovePlayer(t.state.playerID)
	}
	if t.state.notebook != nil {
		go func(nb *config.Notebook) { _ = nb.Flush() }(t.state.notebook)
	}
	a.musicApply(a.musicPolicy().Closed(a.tabRefFor(t), a.wallNow()))
	a.forgetTabHistory(t)
	a.ctx.Layers.CloseScope(t.layerScope())
	a.dropTabScreen(t)
	a.tabs = append(a.tabs[:i], a.tabs[i+1:]...)
	if a.activeTab > i {
		a.activeTab--
	}
	a.reapTranscripts() // the closed tab's session is gone: release its transcript file + goroutine (F4)
}

// requestCloseTab confirms a manual chip-✕ click, since the ✕ abuts the switch zone on the same chip.
// Instant if the pref is set or the tab is dead. Internal teardowns call closeParkedTab directly.
func (a *App) requestCloseTab(i int) {
	if i < 0 || i >= len(a.tabs) || i == a.activeTab {
		return // the active chip has no ✕; guard anyway
	}
	t := a.tabs[i]
	if a.d.Prefs.Load().InstantDisconnect || t.dead {
		a.closeParkedTab(i) // nothing to confirm — close now (unchanged behavior)
		return
	}
	a.pendingCloseTab = t // stash the pointer; the modal revalidates it before acting
	a.ctx.Layers.Open(closeTabConfirmLayerID, uikit.LayerModal, uikit.CloseOpts{Escape: true})
}

func (a *App) closePendingCloseTab() {
	a.ctx.Layers.Close(closeTabConfirmLayerID)
	a.pendingCloseTab = nil
}

// tabRenameFieldID is the rename modal's text field id.
var tabRenameFieldID = uikit.ID("tabrename")

// tabRenameMaxLen caps a custom tab label in runes.
const tabRenameMaxLen = 40

// openTabRename opens the rename modal for tab i, starting from its current custom label (blank = automatic).
func (a *App) openTabRename(i int) {
	if i < 0 || i >= len(a.tabs) {
		return
	}
	a.tabRename = a.tabs[i]
	a.tabRenameInput = a.tabRefFor(a.tabs[i]).CustomLabel
	if a.ctx != nil {
		a.ctx.Layers.Open(tabRenameLayerID, uikit.LayerModal, uikit.CloseOpts{Escape: true})
		a.ctx.Focus.Set(tabRenameFieldID)
	}
}

// confirmTabRename applies the rename modal's draft and closes it; blank restores the automatic label.
func (a *App) confirmTabRename() {
	if t := a.tabRename; t != nil {
		label := strings.TrimSpace(a.tabRenameInput)
		a.tabRefFor(t).CustomLabel = text.Truncate(label, tabRenameMaxLen)
	}
	a.closeTabRename()
}

// closeTabRename closes the rename modal without changing the tab.
func (a *App) closeTabRename() {
	if a.ctx != nil {
		a.ctx.Layers.Close(tabRenameLayerID)
	}
	a.tabRename = nil
	a.tabRenameInput = ""
	if a.ctx != nil && a.ctx.Focus.ID() == tabRenameFieldID {
		a.ctx.Focus.Blur()
	}
}

// confirmPendingCloseTab closes the pending tab at its current index; it may have moved or gone while the modal was up.
func (a *App) confirmPendingCloseTab() {
	t := a.pendingCloseTab
	a.closePendingCloseTab()
	if t == nil {
		return
	}
	for i := range a.tabs {
		if a.tabs[i] == t {
			a.closeParkedTab(i)
			return
		}
	}
}

// tabBarRects computes the chip rects plus the "+" chip (add.W == 0 at the tab cap). It reuses a.tabRects, so
// drawing the strip allocates nothing.
func (a *App) tabBarRects(w, h int32) (rects []sdl.Rect, add sdl.Rect) {
	if len(a.tabs) == 0 {
		return nil, sdl.Rect{}
	}
	a.tabRects = a.tabRects[:0]
	if cap(a.tabRects) < len(a.tabs) {
		a.tabRects = make([]sdl.Rect, 0, len(a.tabs))
	}
	total := int32(0)
	for i := range a.tabs {
		r := sdl.Rect{W: a.tabChipW(i)}
		total += r.W + tabChipGapX
		a.tabRects = append(a.tabRects, r)
	}
	rects = a.tabRects
	showAdd := len(a.tabs) < a.d.Prefs.Load().TabCap() // no "+" once every slot is full
	if showAdd {
		total += addTabChipW + tabChipGapX + a.addPlayerChipW()
	}
	// ensureClassicOv loads the override map slotRect reads.
	a.ensureClassicOv()
	def := a.tabStripDockedRect(total, w)
	origin := a.tabStripOrigin(def, w, h)
	x, y := origin.X, origin.Y
	for i := range rects {
		rects[i].X, rects[i].Y, rects[i].H = x, y, tabBarH
		x += rects[i].W + tabChipGapX
	}
	if showAdd {
		add = sdl.Rect{X: x, Y: y, W: addTabChipW, H: tabBarH}
	}
	return rects, add
}

// tabStripDefaultX centres the strip in the window, clamped to the left edge so a wider strip still starts on screen.
func tabStripDefaultX(total, w int32) int32 {
	x := (w - total) / 2
	if x < 0 {
		x = 0
	}
	return x
}

// tabChipW is the i-th chip's width; alloc-free because tabChipLabel and Text.Width are memoized.
func (a *App) tabChipW(i int) int32 {
	return a.ctx.Text.Width(a.tabChipLabel(i)) + tabChipTextPadX
}

// tabStripTotalW is the strip's intrinsic width, without allocating rects or reading the layout cache being built.
func (a *App) tabStripTotalW() int32 {
	if len(a.tabs) == 0 {
		return 0
	}
	total := int32(0)
	for i := range a.tabs {
		total += a.tabChipW(i) + tabChipGapX
	}
	if len(a.tabs) < a.d.Prefs.Load().TabCap() {
		total += addTabChipW + tabChipGapX + a.addPlayerChipW()
	}
	return total
}

// tabStripDockedRect is the strip's home: window-centred under the menu bar; total is its intrinsic width.
func (a *App) tabStripDockedRect(total, w int32) sdl.Rect {
	return sdl.Rect{X: tabStripDefaultX(total, w), Y: a.menuBarHeight(), W: total, H: tabBarH}
}

// seedTabBarDesignRect adds a default "asyncao_tabbar" rect when the theme is silent, and reports whether it did.
// Call on the pristine map before both override tiers, which only rewrite existing keys; the layout cache, the themed
// editor's editable set and both reset paths all need the key present.
// The default is centred at the canvas top; W/H are inert, and the strip stays in the chrome band until parked.
func seedTabBarDesignRect(layout map[string]theme.Rect) bool {
	if layout == nil {
		return false
	}
	if _, declared := layout[themeTabBarKey]; declared {
		return false
	}
	court, ok := layout["courtroom"]
	if !ok || court.W <= 0 || court.H <= 0 {
		return false // no canvas ⇒ no themed layout at all ⇒ nothing to seed into
	}
	w := tabBarDesignSeedW
	if w > court.W {
		w = court.W
	}
	layout[themeTabBarKey] = theme.Rect{X: (court.W - w) / 2, Y: 0, W: w, H: int(tabBarH)}
	return true
}

// seedTabBarThroughOverrides seeds, folds the author's [overrides], and reports whether only this client placed the
// strip.
// Seed first because the fold only rewrites existing keys. Compare after because the seed alone reports true even when
// the author placed the strip; comparing the rect keeps one copy of the fold's policy.
func seedTabBarThroughOverrides(layout map[string]theme.Rect, sc *theme.Sidecar) bool {
	seeded := seedTabBarDesignRect(layout)
	before := layout[themeTabBarKey]
	foldSidecarOverrides(layout, sc)
	if seeded && layout[themeTabBarKey] != before {
		return false // the author DID place the strip — in the AsyncAO tier, not AO2's
	}
	return seeded
}

// tabStripThemeParked reports whether the theme's layout, not the chrome band, owns where the strip sits.
// Recorded rather than inferred from geometry: a drag landing on the seed's coordinates would look unmoved.
// A themed-editor drag in flight also counts: nothing persists until release, so the strip would otherwise sit frozen.
func (a *App) tabStripThemeParked() bool {
	if a.tabStripPlacementRecorded() {
		return true
	}
	if !a.layoutEdit || a.editDrag == 0 || a.editTgt.designKey() != themeTabBarKey {
		return false
	}
	_, present := a.themeRects[themeTabBarKey]
	return present // a placement is happening right now
}

// tabStripPlacementRecorded is tabStripThemeParked without the drag in flight: the theme's declaration or the persisted
// override.
// layoutSnapshotNow needs this one: restoreLayout writes the flag back, and drawLayoutEditor sets editDrag before
// pushing the pre-press snapshot.
func (a *App) tabStripPlacementRecorded() bool {
	if _, present := a.themeRects[themeTabBarKey]; !present {
		return false // no key at all ⇒ no themed home
	}
	if !a.tabBarSeeded {
		return true // the theme author placed it
	}
	name, _ := a.d.Prefs.Load().Theme()
	return a.d.Prefs.Load().HasThemeRectOverride(name, themeTabBarKey)
}

// tabStripIntrinsicW is tabStripTotalW with a guard, because themeLayoutIn runs in fixtures and export paths without a
// Ctx.
func (a *App) tabStripIntrinsicW() int32 {
	if a.ctx == nil || len(a.tabs) == 0 {
		return 0
	}
	return a.tabStripTotalW()
}

// tabStripWindowBox is the strip as a window box: its size is measured from the chips and its origin is the live
// painted one, parked or not, so the editor's box matches the widget.
// Parked X/Y are canvas-relative client px: a scaled map over integers has gaps above scale 1, so a one-pixel drag
// couldn't be expressed, and the strip's size is already unscaled.
// The layout asks both again on every refresh, so a tab change or a park moves the box with no rebuild key.
func (a *App) tabStripWindowBox(lay *themeLayoutCache, w, h int32) layout.WindowBox {
	return layout.WindowBox{
		Key: themeTabBarKey,
		Measure: func() (int32, int32) {
			total := a.tabStripIntrinsicW()
			if total < minThemedElementPx {
				return 0, 0 // no chips (or a degenerate strip): nothing to place
			}
			return total, tabBarH
		},
		Origin: func(total, _ int32) (int32, int32, bool) {
			if total <= 0 {
				return 0, 0, false
			}
			def := a.tabStripDockedRect(total, w)
			if !a.tabStripThemeParked() {
				// Only the origin survives: the persisted W/H are window fractions and the strip is move-only.
				a.ensureClassicOv()
				r := a.slotRect(slotTabBar, def, w, h)
				return r.X, r.Y, false
			}
			// Its exact inverse is editBaseFor and its clamp twin is clampTabStripScreen; all three must keep the same
			// form and order of operations or the grab point drifts.
			d := a.themeRects[themeTabBarKey]
			return lay.Area.X + int32(d.X), lay.Area.Y + int32(d.Y), true
		},
	}
}

// tabStripOrigin resolves the strip's top-left: theme rect first, then a layout-editor override, else the docked
// default.
// Only X/Y are taken: the cache entry is already clamped and chip-sized, and re-clamping would separate the editor's
// box from the paint.
func (a *App) tabStripOrigin(def sdl.Rect, w, h int32) sdl.Rect {
	if tr, ok := a.tabStripThemeRect(); ok {
		cur := def
		cur.X, cur.Y = tr.X, tr.Y
		return cur
	}
	return a.slotRect(slotTabBar, def, w, h)
}

// tabStripThemeRect returns the theme's home for the strip when the themed courtroom is on screen.
// Excludes gif export, replay and scene maker: they keep the courtroom current but rebuild the shared layout cache at
// the export's own dimensions.
func (a *App) tabStripThemeRect() (sdl.Rect, bool) {
	if a.Screen() != ScreenCourtroom || a.activeState().room == nil || a.screenDispatchPreempted() {
		return sdl.Rect{}, false
	}
	if !a.themeLay.Valid || !a.d.Prefs.Load().ThemeLayoutOn {
		return sdl.Rect{}, false
	}
	if !a.tabStripThemeParked() {
		// The key exists but nobody placed it: hand the decision back to the classic override or docked default.
		return sdl.Rect{}, false
	}
	return a.themeLay.Rect(themeTabBarKey)
}

// clipTabChipPart clips one label part to the chip's maximum part length.
func clipTabChipPart(s string) string {
	clipped := text.Truncate(s, tabChipMaxName)
	if clipped != s {
		return clipped + "…"
	}
	return s
}

// buildTabChipLabel formats a chip's text: the enabled segments in their saved order, joined by the saved delimiter,
// plus " ✕" when dead or " (N)" for unread on a background tab.
func buildTabChipLabel(key tabChipKey) string {
	order, delimiter := config.DefaultTabLabelOrder, config.DefaultTabLabelDelimiter
	if key.format.set {
		order, delimiter = key.format.order, key.format.delimiter
	}
	name := ""
	for _, id := range config.ParseTabLabelOrder(order) {
		var part string
		switch id {
		case tabLabelSegmentServer:
			if key.format.hide.server {
				continue
			}
			part = key.name
			if part == "" {
				part = "tab"
			}
		case tabLabelSegmentCharacter:
			if key.format.hide.character || key.char == "" {
				continue
			}
			part = key.char
		case tabLabelSegmentArea:
			if key.format.hide.area || key.area == "" {
				continue
			}
			part = key.area
		}
		if name != "" {
			name += delimiter
		}
		name += clipTabChipPart(part)
	}
	if name == "" {
		name = "tab"
	}
	if !key.active {
		if key.dead {
			return name + " ✕"
		}
		if key.reconnecting {
			return name + " (reconnecting)"
		}
		if key.unread > 0 {
			return fmt.Sprintf("%s (%d)", name, key.unread)
		}
		return name
	}
	if key.reconnecting {
		return name + " (reconnecting)"
	}
	return name
}

// sessionAreaName is the tab's current area from its session, falling back to the last area clicked.
func sessionAreaName(s *sessionState) string {
	if s.sess != nil {
		if id, ok := s.sess.PlayerArea(s.sess.PlayerID); ok && id >= 0 && id < len(s.sess.Areas) {
			return s.sess.Areas[id]
		}
	}
	return s.curArea
}

// tabChipLabel is the memoized chip text, because the strip asks for every chip several times per frame.
func (a *App) tabChipLabel(i int) string {
	t := a.tabs[i]
	name := a.tabName(i)
	if ref := a.tabRefFor(t); ref.CustomLabel != "" {
		name = ref.CustomLabel
	}
	key := tabChipKey{name: name, active: i == a.activeTab, dead: t.dead, unread: t.unread, format: a.tabLabelFormat()}
	if s := t.state; s != nil {
		key.char = sessionCharName(s)
		key.area = sessionAreaName(s)
		key.reconnecting = s.conn != nil && s.conn.Status().Phase == connection.Reconnecting
	}
	if t.chipLabel == "" || t.chipKey != key {
		t.chipLabel = buildTabChipLabel(key)
		t.chipKey = key
	}
	return t.chipLabel
}

// handleTabBar consumes clicks on the strip before the screens draw, so chips can't double-act with widgets underneath.
func (a *App) handleTabBar(w, h int32) {
	c := a.ctx
	rects, add := a.tabBarRects(w, h) // also registers the strip's slot for the editor
	// The Edit Layout editor owns the strip while open; tabBarRects above already registered it for the editor.
	if a.classicEdit {
		a.tabDragFrom, a.tabDragging = -1, false
		return
	}
	// The tab-close and rename modals overlay this strip, and this runs before the frame's pointer blocking, so keep
	// the strip inert or clicks leak through.
	if c.Layers.IsOpen(closeTabConfirmLayerID) || c.Layers.IsOpen(tabRenameLayerID) {
		a.tabDragFrom, a.tabDragging = -1, false
		return
	}
	// A chip click here would park the frozen session (conn nil) into a tab dispatchBackgroundConnections never drains. Resolve
	// the dialog first.
	if a.tabLayerOpen(disconnectDialogLayerID) {
		a.tabDragFrom, a.tabDragging = -1, false
		return
	}
	// The notice box stays on App and doesn't park with the tab, and a removal notice's appeal text must not be
	// switched away from unread.
	if a.ctx.Layers.IsOpen(serverNoticeLayerID) {
		a.tabDragFrom, a.tabDragging = -1, false
		return
	}
	pressed := c.Input.MouseDown() && !a.tabPrevDown
	a.tabPrevDown = c.Input.MouseDown()
	if rects == nil {
		a.tabDragFrom, a.tabDragging = -1, false
		return
	}
	var chipPress, closePress [tabs.MaxTabs]uikit.PressResult
	for i, r := range rects {
		// The model id follows the tab through reordering; its position in the strip does not.
		id := uikit.ID("App.handleTabBar/tab").At(int(a.tabRefFor(a.tabs[i]).ID))
		chipRect := r
		if i != a.activeTab {
			closeRect := sdl.Rect{X: r.X + r.W - tabChipCloseW, Y: r.Y, W: tabChipCloseW, H: r.H}
			closePress[i] = c.Input.Pressable(id.With("close"), closeRect, uikit.PressOpts{})
			chipRect.W -= tabChipCloseW
		}
		chipPress[i] = c.Input.Pressable(id.With("chip"), chipRect, uikit.PressOpts{})
	}
	addPress := uikit.PressResult{}
	if add.W > 0 {
		addPress = c.Input.Pressable(uikit.ID("App.handleTabBar/add"), add, uikit.PressOpts{})
	}
	addPlayerRect := a.addPlayerChipRect(add)
	addPlayerPress := uikit.PressResult{}
	if addPlayerRect.W > 0 {
		addPlayerPress = c.Input.Pressable(uikit.ID("App.handleTabBar/addPlayer"), addPlayerRect, uikit.PressOpts{})
	}
	if a.handleTabDrag(rects, pressed) {
		return // a reorder drag consumed this gesture; don't switch/close
	}
	// Right-click a BACKGROUND tab to pin/unpin it as the split's right pane.
	if c.Input.RightClicked() {
		for i, r := range rects {
			if i != a.activeTab && c.Input.Hovering(r) {
				a.pinToSplit(a.tabs[i])
				c.Input.TakeRightClick()
				return
			}
		}
	}
	// Shift+click a chip opens its rename modal; consumes the click so it doesn't switch or close.
	if c.Input.Shift() {
		for i := range rects {
			if chipPress[i].Clicked || closePress[i].Clicked {
				a.openTabRename(i)
				c.Input.TakeClick()
				return
			}
		}
	}
	// Ctrl+click a chip cycles its colour; consumes the click so it doesn't switch or close.
	if c.Input.Ctrl() {
		for i := range rects {
			if chipPress[i].Clicked || closePress[i].Clicked {
				a.cycleTabColor(i)
				c.Input.TakeClick()
				return
			}
		}
	}
	if addPress.Clicked {
		// Park the active session, which keeps running, and show the lobby, where connecting opens the new tab.
		a.parkActive()
		a.ensureThemeForSession()
		a.navigation.Go(ScreenLobby)
		a.lobby.isForNewTab = true
		a.updatePresence()
		return
	}
	if addPlayerPress.Clicked {
		a.requestAddPlayer()
		return
	}
	for i := range rects {
		if closePress[i].Clicked {
			a.requestCloseTab(i) // manual click confirms first (easy to fat-finger) — internal teardowns still call closeParkedTab direct
			c.Input.TakeClick()
			return
		}
		if !chipPress[i].Clicked {
			continue
		}
		if i == a.activeTab {
			// Clicking the active chip parks it and shows the lobby, to browse while connected.
			a.parkActive()
			a.ensureThemeForSession() // lobby shows the global theme
			a.navigation.Go(ScreenLobby)
			a.updatePresence()
		} else {
			a.activateTab(i)
		}
		c.Input.TakeClick() // swallowed: nothing underneath reacts
		return
	}
}

var tabDragID = uikit.ID("App.handleTabDrag")

// tearOffPointerY is the pointer's height, which past tabTearOffY tears a dragged chip off.
func (a *App) tearOffPointerY() int32 {
	_, y, _, _, ok := a.ctx.Input.Drag(tabDragID)
	if !ok {
		return -1
	}
	return y
}

// tabTearingOff reports a background chip dragged below the strip; the active tab is already the primary and can't tear
// off.
func (a *App) tabTearingOff() bool {
	return a.tabDragging && a.tabDragFrom >= 0 && a.tabDragFrom != a.activeTab &&
		a.tearOffPointerY() > tabTearOffY
}

// dragSlotAt returns the slot under x, clamped to the ends, or cur while x sits in a gap.
func dragSlotAt(rects []sdl.Rect, x int32, cur int) int {
	if len(rects) == 0 {
		return cur
	}
	if x < rects[0].X {
		return 0
	}
	last := rects[len(rects)-1]
	if x >= last.X+last.W {
		return len(rects) - 1
	}
	for i, r := range rects {
		if x >= r.X && x < r.X+r.W {
			return i
		}
	}
	return cur
}

// handleTabDrag runs chip reorder and tear-off drags, and returns true when a release ended a drag so the caller
// swallows the click.
// Pressing the ✕ end never arms.
func (a *App) handleTabDrag(rects []sdl.Rect, pressed bool) bool {
	c := a.ctx
	mx, my, dx, dy, dragging := c.Input.Drag(tabDragID)
	pressX, _ := c.Input.PressPos()
	if pressed && a.tabDragFrom < 0 {
		for i, r := range rects {
			if c.Input.Hovering(r) && pressX < r.X+r.W-tabChipCloseW { // chip body, not the ✕
				c.Input.Capture(tabDragID)
				mx, my, dx, dy, dragging = c.Input.Drag(tabDragID)
				a.tabDragFrom = i
				a.tabDragStart = [2]int32{mx, my}
				a.tabDragging = false
				break
			}
		}
	}
	if a.tabDragFrom >= 0 && c.Input.MouseDown() && dragging {
		if !a.tabDragging {
			if dx*dx+dy*dy > tabDragThreshold*tabDragThreshold {
				a.tabDragging = true
			}
		}
		if a.tabDragging && !a.tabTearingOff() { // tear-off mode: hold position, don't reorder
			target := dragSlotAt(rects, mx, a.tabDragFrom)
			if target != a.tabDragFrom {
				a.moveTab(a.tabDragFrom, target)
				a.tabDragFrom = target // follow the slot to its new index
			}
		}
	}
	if !c.Input.MouseDown() {
		wasDragging := a.tabDragging
		tearOff := a.tabTearingOff() // capture before clearing the drag state
		from := a.tabDragFrom
		a.tabDragFrom, a.tabDragging = -1, false
		if wasDragging {
			c.Input.TakeClick()
			if tearOff && from >= 0 && from < len(a.tabs) {
				t := a.tabs[from]
				if a.splitTab != t {
					a.pinToSplit(t) // pop this background server out as a floating window
				}
				a.placeClientAt(mx, my) // land where you dropped it (reposition if already open)
			}
			return true
		}
	}
	return false
}

// drawTabChip paints one tab chip: its backdrop, the optional colour-coding stripe, border and clipped label, so the
// tab strip and the Settings preview cannot drift apart.
func drawTabChip(c *uikit.Ctx, r sdl.Rect, bg, border, tint sdl.Color, tinted bool, label string, col sdl.Color) {
	c.Draw.Fill(r, sdl.Color{R: bg.R, G: bg.G, B: bg.B, A: tabChipBackdropAlpha})
	if tinted { // #22: colour-coding stripe along the chip's top
		c.Draw.Fill(sdl.Rect{X: r.X, Y: r.Y, W: r.W, H: tabChipTintH}, tint)
	}
	c.Draw.Border(r, border)
	c.Text.LabelClipped(r.X+tabChipLabelX, r.Y+tabChipLabelY, r.W-tabChipLabelClip, label, col)
}

// drawTabBar paints the strip (after the screens, before overlays).
func (a *App) drawTabBar(w, h int32) {
	c := a.ctx
	mx, my, _, _, _ := c.Input.Drag(tabDragID)
	// Tear-off preview: a ghost of the floating window under the cursor, at the size it will appear.
	if a.tabTearingOff() {
		pw, ph := a.clientWin.w, a.clientWin.h
		if pw <= 0 {
			pw = clientWinDefW
		}
		if ph <= 0 {
			ph = clientWinDefH
		}
		ghost := sdl.Rect{X: mx - pw/2, Y: my - floatTitleH/2, W: pw, H: ph}
		c.Draw.Fill(ghost, sdl.Color{R: uikit.ColAccent.R, G: uikit.ColAccent.G, B: uikit.ColAccent.B, A: 40})
		c.Draw.Border(ghost, uikit.ColAccent)
		c.Draw.Fill(sdl.Rect{X: ghost.X, Y: ghost.Y, W: ghost.W, H: floatTitleH}, sdl.Color{R: uikit.ColPanelHi.R, G: uikit.ColPanelHi.G, B: uikit.ColPanelHi.B, A: 220})
		c.Text.LabelClipped(ghost.X+10, ghost.Y+8, ghost.W-20, "▣ "+a.tabName(a.tabDragFrom), uikit.ColAccent)
		c.Text.LabelClipped(ghost.X+10, ghost.Y+floatTitleH+10, ghost.W-20, "Release to pop out as a floating window", uikit.ColText)
	}
	rects, add := a.tabBarRects(w, h)
	for i, r := range rects {
		bg := uikit.ColPanel
		col := uikit.ColTextDim
		switch {
		case i == a.activeTab:
			bg, col = uikit.ColPanelHi, uikit.ColText
		case a.tabs[i].dead:
			col = uikit.ColDanger
		case a.tabs[i].unread > 0:
			col = uikit.ColAccent
		}
		border := uikit.ColPanelHi
		if a.tabDragging && i == a.tabDragFrom {
			border = uikit.ColAccent // lifted: this chip is mid-reorder
		}
		tint, tinted := a.tabChipTint(i)
		drawTabChip(c, r, bg, border, tint, tinted, a.tabChipLabel(i), col)
		if i != a.activeTab {
			c.Text.Label(r.X+r.W-tabChipCloseInset, r.Y+tabChipLabelY, "✕", uikit.ColTextDim)
		}
		if !a.tabDragging {
			hint := "Click to switch  •  drag to reorder (↓ to pop out)  •  Ctrl+click to colour  •  ✕ to close"
			if i == a.activeTab {
				hint = "Drag to reorder  •  click to browse the lobby"
			}
			c.Tips.Tooltip(r, hint)
		}
	}
	if add.W > 0 {
		c.Draw.Fill(add, sdl.Color{R: uikit.ColPanel.R, G: uikit.ColPanel.G, B: uikit.ColPanel.B, A: 235})
		c.Draw.Border(add, uikit.ColAccent)
		c.Text.Label(add.X+9, add.Y+3, "+", uikit.ColAccent)
		c.Tips.Tooltip(add, "Open a server in a new tab, also one you are already on")
	}
	if r := a.addPlayerChipRect(add); r.W > 0 {
		c.Draw.Fill(r, sdl.Color{R: uikit.ColPanel.R, G: uikit.ColPanel.G, B: uikit.ColPanel.B, A: 235})
		c.Draw.Border(r, uikit.ColAccent)
		c.Text.Label(r.X+6, r.Y+3, addPlayerChipText, uikit.ColAccent)
		c.Tips.Tooltip(r, "Play another character on this server in its own tab")
	}
}

// loweredCache memoizes ToLower(TrimSpace(src)): search filters run per frame and re-lowering allocates.
type loweredCache struct{ src, out string }

func (l *loweredCache) get(src string) string {
	if l.src != src {
		l.src = src
		l.out = strings.ToLower(strings.TrimSpace(src))
	}
	return l.out
}

// resetSessionState replaces the live session with a pristine one (maps initialized, sentinel ids set).
func (a *App) resetSessionState() {
	if old := a.activeState(); old != nil {
		old.notebookRes.Cancel()
		old.manifestRes.Cancel()
	}
	if a.ctx != nil && a.activeTab >= 0 && a.activeTab < len(a.tabs) {
		a.ctx.Layers.CloseScope(a.activeLayerScope())
	}
	// Minted here, the one place a pristine state is built, so no tab can share another's log file; ids are never
	// reused.
	a.nextLogSession++
	st := &sessionState{
		logSession:  a.nextLogSession,
		notebookRes: uikit.NewAsyncResult[*config.Notebook](a.async, a.asyncWake),
		manifestRes: uikit.NewAsyncResult[manifestFetch](a.async, a.asyncWake),
		// OOC name is per-tab; fresh tabs start from the saved default. Pre defaults on; SelectEmote then follows
		// each emote pick (AO2-Client ui_pre).
		draft: &tab.Draft{OOCName: a.defaultOOCName(), ICPreanim: true},
		// Channel mutes persist but live on sessionState, which every connect and disconnect rebuilds, so reseed here.
		// sfxMuted is deliberately session-only so an accidental hotkey can't leave SFX muted across a restart.
		masterMuted: a.d.Prefs.Load().MasterVolMuted,
		musicMuted:  a.d.Prefs.Load().MusicVolMuted,
		sfxMuted:    false,
		blipMuted:   a.d.Prefs.Load().BlipVolMuted,
	}
	a.appState = st
	a.resetActiveScreen()
	a.forgetDrawnFrame()
	if a.activeTab >= 0 && a.activeTab < len(a.tabs) {
		t := a.tabs[a.activeTab]
		ref := a.tabRefFor(t)
		ref.Logs, ref.Prompts, ref.Draft = new(tab.Logs), new(tab.Prompts), st.draft
		t.state = st // the active tab shares the live state
		st.logs, st.prompts, st.draft = ref.Logs, ref.Prompts, ref.Draft
	}
	// The log text selection lives on App but is anchored into the active log's lines, so it must not cross sessions.
	a.logSelActive, a.logSelDragging = false, false
	// Bump the epoch so shared log caches miss: seqs start at 0 in every tab, so a matching seq would be a cross-tab
	// hit.
	a.logViewEpoch++
	// A fresh session re-resolves icon and emote art: the pane caches key by index, so a new roster or character list
	// must not reuse the previous one's entries.
	if a.mainPane != nil {
		a.mainPane.clearAllPageCaches()
	}
	// Field undo histories too: a fresh session must not Ctrl+Z into another session's drafts; only this tab's
	// histories are dropped, other tabs keep theirs.
	if a.ctx != nil {
		a.ctx.Fields.ClearHistoryScope(a.fieldScope())
	}
	// Reap last, after the new id is in place; parkActive copies the outgoing state first, which keeps a background
	// tab's log open.
	a.reapTranscripts()
}
