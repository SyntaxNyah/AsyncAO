package ui

import (
	"context"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/metrics"
	"github.com/SyntaxNyah/AsyncAO/internal/network"
	"github.com/SyntaxNyah/AsyncAO/internal/platform"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

func (a *App) RefreshServers() {
	if a.lobbyFetching {
		return
	}
	a.lobbyFetching = true
	// Stamped here so every fetch start pushes out the on-open auto-refresh cap, or entering the lobby after a manual
	// refresh fires a second request. Below the dedup check: a coalesced call started nothing.
	a.lastLobbyRefreshAt = a.wallNow()
	urls := a.masterListURLs()
	sockets := a.sockets()
	a.lobbyResult.Start("server list refresh", func(ctx context.Context) (lobbyFetch, error) {
		ctx, cancel := context.WithTimeout(ctx, lobbyRefreshTimeout)
		defer cancel()
		entries, err := network.FetchServerLists(ctx, sockets, urls)
		return lobbyFetch{entries: entries, err: err}, nil
	})
}

// masterListURLs resolves the endpoints to poll: a non-default --master flag, else Settings, else built-in defaults.
func (a *App) masterListURLs() []string {
	if a.d.MasterURL != "" && a.d.MasterURL != network.DefaultMasterServerURL {
		return []string{a.d.MasterURL}
	}
	if alt := a.d.Prefs.Load().MasterListURL; alt != "" {
		return []string{alt}
	}
	return network.DefaultMasterServerURLs
}

// lobbyAutoRefreshDue reports whether the last fetch started lobbyAutoRefreshMinInterval ago; a zero last is due.
func lobbyAutoRefreshDue(last, now time.Time) bool {
	return last.IsZero() || now.Sub(last) >= lobbyAutoRefreshMinInterval
}

func (a *App) pollLobbyFetch() {
	if res, _, ok := a.lobbyResult.Take(); ok {
		a.lobbyFetching = false
		if res.err != nil {
			// A failed fetch keeps the list: a master hiccup with no user action must not erase a joinable list.
			// Only a boot failure rebuilds, so favorites still show.
			a.lobby.isFailed, a.lobby.isReload = true, false
			if len(a.servers) == 0 {
				a.servers = a.mergedFavorites()
			}
			a.sayServers("The public list did not load: " + res.err.Error())
			return
		}
		a.masterEntries = res.entries
		a.servers = a.mergedFavorites()
		if a.lobby.isReload {
			a.sayServers("The list is up to date.")
		}
		a.lobby.isFailed, a.lobby.isReload = false, false
	}
}

// mergedFavorites merges the saved servers into a copy of the master list, sorted by players and legacy last.
func (a *App) mergedFavorites() []network.ServerEntry {
	entries := make([]network.ServerEntry, len(a.masterEntries))
	copy(entries, a.masterEntries)
	entries = network.MergeFavorites(entries, a.d.Prefs.Load().FavoriteServers())
	network.SortServers(entries)
	return entries
}

// fixedKeyPressed reports an unmodified function-key press. Modified function keys belong to the chord dispatchers.
func (a *App) fixedKeyPressed(key sdl.Keycode) bool {
	if a.ctx.Input.Key() != key {
		return false
	}
	chord, ok := a.ctx.Input.Chord()
	return ok && chordEqual(chord, uikit.Chord{Key: sdl.GetKeyName(key)})
}

// HandleEvent feeds one window event to the active screen. Markup screens own their input snapshot while active;
// the older hand-drawn screens retain the kit's direct input path.
func (a *App) HandleEvent(ev sdl.Event) bool {
	// The frame's key-capture pass runs before any screen input. Keep markup screens from consuming a captured chord
	// while it is armed; Frame handles the capture and consumes Escape or the chord before the About Escape path.
	if a.ctx != nil && a.ctx.Input != nil && a.capturingKey() {
		if _, ok := ev.(*sdl.KeyboardEvent); ok {
			a.ctx.Input.HandleEvent(ev)
			return true
		}
	}
	if a.Screen() == ScreenAbout && a.about.ready && a.about.screen != nil {
		consumed := a.about.screen.HandleEvent(a.ctx, ev)
		if key, ok := ev.(*sdl.KeyboardEvent); ok && key.Type == sdl.KEYDOWN && key.Keysym.Sym == sdl.K_ESCAPE {
			if consumed {
				a.ctx.Input.TakeEsc()
				return true
			}
			if !a.capturingKey() {
				a.about.leave()
				a.ctx.Input.TakeEsc()
				return true
			}
		}
		return consumed
	}
	if a.charMarkupInputActive() {
		return a.charMarkup.screen.HandleEvent(a.ctx, ev)
	}
	if a.ctx != nil && a.ctx.Input != nil {
		a.ctx.Input.HandleEvent(ev)
	}
	return false
}

// aboutOpenTimedOut reports whether About has been opening for longer than aboutOpenWait on the presented clock.
func (a *App) aboutOpenTimedOut() bool {
	return a.animationNow().Sub(a.about.openedAt) >= aboutOpenWait
}

func (a *App) Frame(dt time.Duration, winW, winH int32) {
	defer a.frameCrashLog() // last-resort: capture the stack of any unrecovered panic before it kills the app
	defer func() {
		if a.ctx.Scrolls.Animating() {
			a.NoteAnimating() // a scrollbar or text area is still easing: draw the next frame
		}
	}()
	a.ctx.FrameSteps = metrics.FrameSteps{}
	if a.Screen() != ScreenSettings {
		resetTabLabelDrag()
	}
	a.frameNow = time.Now()
	if a.d.now != nil {
		a.frameNow = a.d.now()
	}
	// Before anything is drawn, so a change made during this frame earns the next one.
	a.Scheduler.Begin(a.frameNow)
	a.lastFrameDrawn = a.frameNow
	// frameDt is the time since the last drawn frame, dt only since the loop's last pass. Bounded, so what it drives
	// does not jump after a long idle stretch.
	frameDt := dt + min(a.undrawnTime, maxHousekeepingGap)
	animationDt := frameDt
	if a.d.FrameDelta != nil {
		animationDt = a.d.FrameDelta()
	}
	if a.undrawnTime > maxHousekeepingGap {
		a.silencePreviews() // they stood still for what is left out
	}
	stalled := a.takeStalled()
	a.undrawnTime = 0

	if a.d.Audio != nil {
		for _, line := range render.PollDebugLogs() {
			a.pushDebug(line)
		}
	}

	// Snapshot the store generation at frame start: uploads during this frame earn at most one follow-up frame.
	if a.d.Store != nil {
		a.drawnGen = a.d.Store.Generation()
	}
	// Resolve the shape and its masks once so every widget draw is a field read; the "sharp" preset exits early.
	a.refreshShapeMasks()
	// Read once per frame: themeFrame reads it at theme-chrome sites on screens that never open an element pass.
	a.themeFXFrozen = a.reduceMotionNow()
	a.ctx.ReducedMotion = a.themeFXFrozen
	a.drawnCaretOn = a.ctx.Focus.CaretShown()
	// The draw sites below set this; it is promoted at frame end so RequestFrames reads what this frame drew.
	a.frameAnimChrome = false
	// A draw leaving a streaming cell blank sets this, so frames keep coming until it fills.
	a.frameDemandPending = false
	a.frameStages, a.frameChatDrawn, a.frameChatRotated, a.frameDebugDrawn = 0, false, false, false
	defer func() {
		a.drawnAnimChrome = a.frameAnimChrome
		a.drawnDemandPending = a.frameDemandPending
		// A stage that moved since the last frame waits one more full frame: a partial frame redraws the old rect.
		stageMoved := a.frameStageRect != a.stageRect
		// The pinned window draws a stage of its own, which a partial frame would not.
		a.stageRectOK = a.frameStages == 1 && !a.splitActive() && !stageMoved
		a.stageRect = a.frameStageRect
		// The chatbox hides during a pre-animation or shout, so its rect sticks: every place it drew since the stage
		// last moved.
		switch {
		case a.frameChatRotated || (stageMoved && !a.frameChatDrawn):
			a.chatRectOK = false
		case a.frameChatDrawn && a.chatRectOK && !stageMoved:
			a.chatRect = a.chatRect.Union(&a.frameChat)
		case a.frameChatDrawn:
			a.chatRect, a.chatRectOK = a.frameChat, true
		}
		a.debugRectOK, a.debugRect = a.frameDebugDrawn, a.frameDebug
	}()
	a.restoreFloatLayers()
	a.ctx.Layers.SetWindowRect(sdl.Rect{W: winW, H: winH})
	a.ctx.Layers.SetLive([uikit.LayerLiveScopeCap]uikit.Scope{a.activeLayerScope(), a.pinnedLayerScope()})
	a.ctx.Frame.BeginDraw()     // the visible-field order rebuilds as this frame's TextFields register
	a.winW, a.winH = winW, winH // cached for deep draw helpers (preview clamp)
	a.activeScreen().frameDtMs = float32(frameDt.Seconds() * 1000)
	a.recordFrameDt(a.activeScreen().frameDtMs)
	// Push the initial Discord presence so it appears on launch; updatePresence no-ops when unset or toggled off.
	if !a.activeState().presenceInit {
		a.activeState().presenceInit = true
		a.updatePresence()
	}
	// Once per frame, so every Tips.HoverPreview call this frame reads a consistent value without locks.
	a.ctx.Tips.SetHoverPreview(a.d.Prefs.Load().SpritePreviewOn, a.d.Prefs.PreviewHoverDelay())
	// The hold timer runs in Frame.Begin.
	if on, keyName, ms := a.d.Prefs.Load().HoldClear(); on {
		a.ctx.Fields.SetHoldClear(true, sdl.GetKeyFromName(keyName), time.Duration(ms)*time.Millisecond)
	} else {
		a.ctx.Fields.SetHoldClear(false, sdl.K_UNKNOWN, 0)
	}
	// Input.HandleEvent sets the chord flag when focused; the kit's text fields check this pref on consumption.
	a.ctx.Fields.SetWordDelete(a.d.Prefs.Load().WordDelete)
	// The one key capture owns the next chord, or Escape to cancel only itself, before any other key consumer or layer.
	a.handleKeyCapture()
	// Consumed so plain-key macro or character binds named "f3" can't double-fire.
	if a.fixedKeyPressed(sdl.K_F3) {
		a.perfHUD = !a.perfHUD
		a.ctx.Input.TakeKey()
	}
	// Consumed so plain-key macro or character binds named "f1" can't double-fire.
	if a.fixedKeyPressed(sdl.K_F1) {
		if a.ctx.Layers.IsOpen(hotkeyLayerID) {
			a.closeHotkeyCheatSheet()
		} else {
			a.openHotkeyCheatSheet() // (re)builds the rows so it reflects current bindings
		}
		a.ctx.Input.TakeKey()
	}
	// Consumed so plain-key macro or character binds named "f8" can't double-fire.
	if a.fixedKeyPressed(sdl.K_F8) {
		a.toggleDebugPanel()
		a.ctx.Input.TakeKey()
	}
	a.ctx.Layers.HandleInput()
	if a.ctx.Input.Esc() {
		handled := true
		switch a.Screen() {
		case ScreenAbout:
			a.about.leave()
		case ScreenSettings, ScreenChangelog, ScreenServerHelp, ScreenLogs, ScreenHelp:
			if a.ctx.Focus.ID() != uikit.NoWidget {
				a.ctx.Focus.Blur()
			} else {
				a.navigation.Back()
			}
		case ScreenLobby:
			if !a.closeServerPart() {
				a.requestQuit()
			}
		case ScreenCourtroom:
			if a.ctx.Focus.ID() != uikit.NoWidget {
				a.ctx.Focus.Blur()
			} else {
				a.toggleExtrasBox()
			}
		case ScreenCharSelect:
			if a.ctx.Focus.ID() != uikit.NoWidget {
				a.ctx.Focus.Blur()
			} else if a.activeState().room != nil {
				a.navigation.Go(ScreenCourtroom)
			} else {
				a.requestDisconnect()
			}
		default:
			handled = false
		}
		if handled {
			a.ctx.Input.TakeEsc()
		}
	}
	// The keyboard way out when a too-big window drags the Settings controls off the monitor.
	if a.ctx.Window.FullscreenRequested() {
		a.toggleFullscreen()
	}
	// Computed once so both on-screen logs read the same edge; whichever draws first can't steal it.
	a.logSelPressed = a.ctx.Input.MouseDown() && !a.logSelPrevDown
	a.logSelPrevDown = a.ctx.Input.MouseDown()
	// Consumed pre-screen so no later chord consumer (dispatcher, quick-connect, hotkey) double-fires.
	// Layout editors keep their own Ctrl+Z (editorUndoChord).
	if !a.classicEdit && !a.layoutEdit {
		a.ctx.Input.RouteUndoChords()
	}
	// The two overlay editors keep claiming their chords via handleHotkeys.
	a.advanceRoom(animationDt + stalled)
	a.pollDial()
	a.pollConnectionReconnects() // connection-owned retry schedule: starts due off-thread dials
	a.pumpTabRestore()           // restore-on-launch: one dial at a time, then idle
	a.fireAutoConnect()          // one-shot: auto-connect to the last server on launch (opt-in)
	// The courtroom hotkey handler never runs in the lobby, so dispatch quick-connect here while offline.
	a.handleQuickConnect()
	a.maybeKickUpdateCheck()        // one-shot, off the boot path (fires on frame 1)
	a.pollUpdate()                  // drain a found release
	a.handleUpdateInput(winW, winH) // modal/chip clicks resolve before screens
	a.dispatchConnection()
	a.dispatchBackgroundConnections()
	a.openAddedPlayers()       // after both pumps: it parks and opens tabs
	a.handleTabBar(winW, winH) // chip clicks resolve BEFORE screens see them
	if a.pendingControlSwap {  // a click on the floating client last frame → take control now (before any draw)
		a.pendingControlSwap = false
		// activateTab's parkActive would copy an open disconnect dialog into the frozen tab and resurface it cross-tab.
		// The pinned client draws after drawCourtroom's pointer block lifts, so stop it here; always consume the flag.
		if !a.tabLayerOpen(disconnectDialogLayerID) {
			a.controlPinnedClient()
		}
	}
	a.drainWarnings()
	a.drainMusicFailures() // transient music-fetch failures → jukebox warn line (§1.1)
	if a.d.Markup.TakeChanged() {
		a.applyThemeAsync()
	}
	a.pollThemeApply()
	if a.d.Markup != nil {
		a.d.Markup.Poll()
		if report := a.d.Markup.TakeReport(); len(report) != 0 {
			a.noteThemeReport("", report)
		}
	}
	if a.about.opening && a.drawnScreen != a.Screen() && a.Screen() != ScreenAbout {
		a.about.opening = false
	}
	if a.Screen() != ScreenAbout {
		a.about.prepare(winW, winH, a.animationNow())
	}
	if a.about.opening {
		timedOut := a.aboutOpenTimedOut()
		if a.about.prepared || timedOut {
			a.about.opening = false
			if timedOut && !a.about.prepared && a.about.screen != nil {
				a.about.screen.CancelPrepareWait()
			}
			a.navigation.Go(ScreenAbout)
		}
	}
	a.pollThemesFolder()
	a.pollThemeBundle() // lands a finished .aotheme inspect/extract (themeimport.go)
	a.pollManifest()
	a.logHostLists()
	a.pollFontChain()
	a.pollLogBrowser()
	a.pollEmojiFont()
	if a.ctx.Fonts.TakeWantsFallback() { // a non-ASCII rune was drawn → kick the one broad-font read
		a.ensureFallbackFontLoad()
	}
	a.pollFallbackFont()
	if a.ctx.Fonts.TakeWantsCJK() { // a CJK rune was drawn → kick the (independent) CJK-font read
		a.ensureCJKFontLoad()
	}
	a.pollCJKFont()
	a.drainMissingRunes() // a rune NOTHING covered → ask the font database for an installed face
	a.pollFontDiscovery()
	a.pollErrorSprite() // land an off-thread custom missingno image → UploadPinned over MissingKey
	a.pollRecordingSave()
	a.pollFolderChanges()
	a.pollOverlayRosters() // land resolved effects rosters + theme-tier overlay art (effectspicker.go)
	a.pollServerEvidencePicker()
	a.pollNotebook()
	a.pollJukebox()
	a.pollWardrobe()
	a.pollCacheFolder()
	a.claimTypingForIC()
	a.handleCommandHints() // Tab or a click on a hint, before any screen sees it
	a.pollTimer()          // #97 local alarm: one compare while running, zero cost when idle
	a.pollMakerExport()    // M16: deliver the self-contained archive export result
	a.tickContentJob()     // content report / package: drain probe results + poll the package goroutine (no-op when idle)
	a.pollGifExport()      // M16: deliver the off-thread GIF encode result
	a.pollCharMeta()       // land remote char.ini fetches (per-character blips + chatbox skins)
	if a.chatboxSkins != nil {
		a.chatboxSkins.poll()
	}
	a.pollBgList() // drain bg discovery even when the picker is closed (slideshow)
	a.processOOCQueue()
	a.iconAskBudget = charIconAskPerFrame // shared demand budget (icons, emote buttons)
	switch {
	case a.gifExporting:
		// GIF export drives the viewport in its draw-phase tick; driving the scene too would fight over it.
	case a.replaying && a.replayRoom != nil:
		// Feed the next event when the room goes idle; wrapped so a panic stops only the replay.
		a.driveReplay(frameDt + stalled)
	case a.makerOpen:
		// Drive the preview room, so the shared viewport's animation state tracks the previewed line.
		a.driveMakerPreview(frameDt + stalled)
	case a.activeState().room != nil:
		a.healScenery()
		a.applySpriteOverrides()
		a.d.Viewport.SetSpriteFX(a.spriteFX())
		a.d.Viewport.SetSpriteLoadMode(a.vpSpriteLoadMode())                                                  // cold-load flash mitigation (default hold-previous = webAO-style bridge; Blank = the original byte-identical gap)
		a.d.Viewport.SetHoldMaxAge(time.Duration(a.d.Prefs.Load().HoldPrevMaxAgeMsVal) * time.Millisecond)    // hold-previous stand-in cap (0 = forever)
		a.d.Viewport.SetHoldDebugTint(a.d.Prefs.Load().HoldDebugTint)                                         // amber-tint stand-ins (diagnostics)
		a.d.Viewport.SetMissingno(a.d.Prefs.Load().ShowMissingPlaceholder)                                    // AO2 placeholder for conclusively-missing sprites (default ON)
		a.d.Viewport.SetCrossfade(a.crossfadeDur())                                                           // speaker-swap blend (0 = off; zeroed under Reduce motion)
		a.d.Viewport.SetPostFX(a.postFX())                                                                    // #10 retro overlays
		a.d.Viewport.SetWeather(render.Weather(a.d.Prefs.WeatherType()), a.d.Prefs.Load().WeatherIntensity()) // #124 ambient weather
		a.activeState().room.Apply(a.d.Viewport.Update(&a.activeState().room.Scene, animationDt))
		a.logSpeakerAnimDiag() // #110: log the speaker sprite's frame/delay stats once per base change
		// This frame is the forced draw and the viewport is bound to the new effect, so just sync (noteEffectStart).
		a.drawnEffectGen = a.activeState().room.Scene.Effect.Gen
		if a.splitActive() { // drive the pinned right-pane stage on its OWN viewport
			a.splitRoom.Update(frameDt)
			a.applySpriteOverridesTo(a.splitRoom) // Hide-desk / Missingno / offsets are user choices, not per-room ones
			a.splitPane.stage.SetSpriteFX(a.spriteFX())
			a.splitPane.stage.SetSpriteLoadMode(a.vpSpriteLoadMode())
			a.splitPane.stage.SetHoldMaxAge(time.Duration(a.d.Prefs.Load().HoldPrevMaxAgeMsVal) * time.Millisecond)
			a.splitPane.stage.SetHoldDebugTint(a.d.Prefs.Load().HoldDebugTint)
			a.splitPane.stage.SetMissingno(a.d.Prefs.Load().ShowMissingPlaceholder)
			a.splitPane.stage.SetCrossfade(a.crossfadeDur())
			a.splitRoom.Apply(a.splitPane.stage.Update(&a.splitRoom.Scene, frameDt))
		}
		// Changes volumes only when the duck state flips, so it costs nothing between messages.
		a.rederiveMessageDuck()
		a.updateSlideshow(a.activeState().room.Phase())
	}
	uploadStarted := time.Now()
	a.d.Pump.Frame()
	a.ctx.FrameSteps.AssetUpload += time.Since(uploadStarted)
	// After the pump so the live stage wins recency over this tick's uploads and eviction cannot blank the picture.
	a.keepSceneAssetsWarm()
	a.d.Store.DrainDestroyQueue()

	// Close a hover preview on a screen switch: every close path is a per-screen draw tail, so it would have no owner
	// and keep claiming wheel and press. Must precede handlePreviewInput.
	a.noteScreenTransition()
	// Before any screen draws, so it wins the wheel and press over what is under the box.
	a.handlePreviewInput(uikit.ID("App.Frame/handlePreviewInput"))

	a.rosterMenuFrame(winW, winH)
	a.musicMenuFrame(winW, winH)
	a.sfxBrowserFrame(winW, winH)

	// Claimed before the bar publishes its strip block, which covers these rects and blanks Input.Hovering() for them.
	a.handleThemeErrChipInput(winW)

	// The input half stays above the screen dispatch; the paint half runs after the screens.
	a.menuBarFrame(winW, winH)

	// Editors set this by painting and drawMenuBar reads it, so clear it after phase 1 and before the dispatch.
	a.editorBannerPainted = false
	// Pre-screen: editors draw last in their pass, after every other arrow-key consumer has seen the key.
	// It claims nothing unless an editor's draw reaches the screen.
	a.editorNudgeKeys(winW, winH)

	floatingPanelsDrawn := false
	a.findMouseOwner(winW, winH)
	if a.gifExporting {
		// Owns the viewport and renders offscreen. Precedence: gif, replay, maker, screen.
		a.tickGifExport()
		a.drawGifProgress(winW, winH)
	} else if a.replaying && a.replayRoom != nil {
		// Drawn instead of any screen, so its controls own input and every render path is recover-wrapped.
		// On Stop the maker, still makerOpen, reappears intact.
		a.drawReplayOverlay(winW, winH)
	} else if a.makerOpen {
		// Drawn instead of any screen so it owns input.
		a.drawSceneMaker(winW, winH)
	} else {
		switch a.Screen() {
		case ScreenLobby:
			a.drawLobby(winW, winH)
		case ScreenCharSelect:
			a.drawCharSelect(winW, winH)
		case ScreenCourtroom:
			a.drawCourtroom(winW, winH)      // primary always full-screen; the pinned server floats on top
			a.drawFloatingPanels(winW, winH) // non-blocking Extras + Pair + the floating client window, on top of the live courtroom
			floatingPanelsDrawn = true
			// The editor's post-pass tools draw back inside its modal layer.
			editingLayout := a.classicEdit || a.layoutEdit
			if editingLayout {
				layerID := classicEditLayerID
				if a.layoutEdit {
					layerID = layoutEditLayerID
				}
				if a.ctx.Layers.Begin(layerID, sdl.Rect{W: winW, H: winH}) {
					a.drawCompactToolboxOverEditor(winW, winH)
					a.ctx.Layers.End()
				}
			}
			a.drawCommandHints(winW, winH) // help for the slash command being typed, above panels
			a.drawPalette(winW, winH)      // #39: command palette (Ctrl+Space), above panels, below pickers
			a.drawRosterMenu(winW, winH)   // player-row … menu (popover layer; docked AND torn-off players tabs)
			a.drawMusicMenu(winW, winH)    // music panel ⋮ menu (popover layer; same contract)
		case ScreenSettings:
			a.drawSettings(winW, winH)
		case ScreenAbout:
			a.about.draw(winW, winH)
		case ScreenChangelog:
			a.drawChangelog(winW, winH)
		case ScreenServerHelp:
			a.drawServerHelp(winW, winH)
		case ScreenLogs:
			a.drawLogBrowser(winW, winH)
		case ScreenHelp:
			a.drawHelp(winW, winH)
		}
	}
	// Over every screen, except while a layout editor owns the courtroom. Replays the courtroom pass's decision:
	// a re-test here sees an editor the pass already dismissed and paints twice. Exactly one site paints per frame.
	if a.tabStripPaintsOverEverything() {
		a.drawTabBar(winW, winH)
	}
	// The paint half of a.menuBarFrame: after the screens because the kit is single-pass, below diagnostics and modals.
	a.drawMenuBar(winW, winH)
	// Allocation is acceptable: opt-in diagnostics paths.
	if a.perfHUD {
		a.drawPerfHUD(winW, winH)
	}
	if a.d.Prefs.Load().DebugOverlay {
		a.drawDebugOverlay(winW, winH)
	}
	// A dropdown belongs above the F3 graph, so this paints separately from the strip, replaying phase 1's decision.
	a.drawMenuPanes()
	if !floatingPanelsDrawn && a.ctx.Layers.IsOpen(hotkeyLayerID) {
		a.drawHotkeyCheatSheet(winW, winH)
	}
	// A found update shows a persistent chip and, the first time, the patch-notes modal.
	a.drawUpdateAvailable(winW, winH)
	// Paint retained surfaces over everything; each draw begins its own layer.
	if a.ctx.Layers.IsOpen(exportPackConfirmLayerID) {
		a.drawExportPackConfirm(winW, winH)
	}
	if a.ctx.Layers.IsOpen(quitConfirmLayerID) {
		a.drawQuitConfirm(winW, winH)
	}
	if a.tabLayerOpen(disconnectConfirmLayerID) {
		a.drawDisconnectConfirm(winW, winH)
	}
	if a.ctx.Layers.IsOpen(tabRenameLayerID) {
		a.drawTabRename(winW, winH)
	}
	if a.ctx.Layers.IsOpen(closeTabConfirmLayerID) {
		a.drawCloseTabConfirm(winW, winH)
	}
	if a.tabLayerOpen(evidDiscardConfirmLayerID) {
		a.drawEvidenceDiscardConfirm(winW, winH)
	}
	if a.tabLayerOpen(evidServerPickerLayerID) {
		a.drawServerEvidencePicker(winW, winH)
	}
	if a.tabLayerOpen(hideSpriteConfirmLayerID) {
		a.drawHideSpriteConfirm(winW, winH)
	}
	a.drawDisconnectDialog(winW, winH)
	a.drawServerNotice(winW, winH)
	a.drawFontWarnDialog(winW, winH)
	a.drawDemoBrowser(uikit.ID("App.Frame/drawDemoBrowser"), winW, winH)
	a.ctx.Frame.Finish()
	a.ctx.Tips.DrawTooltip(winW, winH)
}

// themeLoadRoots orders the roots theme.Load searches, dropping the custom root for the stock "default":
// theme packs ship their own themes/default, which would otherwise shadow the built-in one.
func themeLoadRoots(name, customRoot, exeDir, configBase string) []string {
	if name == theme.DefaultThemeName {
		customRoot = ""
	}
	return themeSearchRoots(customRoot, exeDir, configBase)
}

// themeSearchRootCap is how many content roots exist: custom folder, executable directory, config base.
const themeSearchRootCap = 3

// themeSearchRoots is the one ordered list of directories that may hold themes/, shared by loader, picker and catalog.
// First hit per name wins downstream. configBase goes last: inserting it earlier flips which theme wins for anyone
// with the same name in two places. Do not align config.UserThemesDir to <configBase>/themes for portable installs:
// that moves their write root and strands their themes. The platform.SamePath skip is defensive; production never reaches it.
func themeSearchRoots(customRoot, exeDir, configBase string) []string {
	roots := make([]string, 0, themeSearchRootCap)
	if customRoot != "" {
		roots = append(roots, customRoot)
	}
	if exeDir != "" {
		roots = append(roots, exeDir)
	}
	if configBase != "" && !platform.SamePath(configBase, exeDir) {
		roots = append(roots, configBase)
	}
	return roots
}

// themeSearchRootsNow resolves the live inputs; it can block on a cold process, so goroutine only (hard rule 2).
// config.ExecutableDir, not os.Executable: only it applies EvalSymlinks, and platform.SamePath compares strings.
func themeSearchRootsNow(customRoot string) []string {
	exeDir := config.ExecutableDir()
	configBase, _ := config.ConfigBaseDir()
	return themeSearchRoots(customRoot, exeDir, configBase)
}

// forgetDrawnFrame makes the next frame a whole one, for when the window starts showing another session: the regions
// the last frame drew belong to the session shown before.
func (a *App) forgetDrawnFrame() {
	a.stageRectOK, a.chatRectOK, a.debugRectOK = false, false, false
	a.drawnGen = 0
}
