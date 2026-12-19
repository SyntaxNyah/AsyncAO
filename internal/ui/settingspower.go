package ui

import (
	"strconv"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/helper/value"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// drawSettingsPowerUser is the advanced card: message sequencing, the frame rate, crossfade and proxy, which can break
// connections or fetching if set wrong. It hides behind a reveal button; warnings are red.
func (a *App) drawSettingsPowerUser(y, _ int32) int32 {
	c := a.ctx
	pad := a.formX
	w := a.formW2()

	// Diagnostics: the Debug panel only reads state, so it sits above the reveal. Also on F8 and Extras > Debug.
	y = a.settingsSection(y, w, "Diagnostics")
	if c.Widgets.Button(uikit.ID("App.drawSettingsPowerUser/Open Debug panel (F8)"), sdl.Rect{X: pad, Y: y, W: 260, H: btnH}, "Open Debug panel (F8)") {
		a.activeScreen().showDebugPanel = true
		a.screen = a.prevScreen // back to the courtroom, where the panel is drawn
	}
	y += btnH + 6
	y = a.settingsDesc(pad, y, "Server software, live packet inspector, performance (frame graph, heap, GC), the three-tier asset cache, and the failure log — one floating panel. Also opens with F8 anywhere, or Extras → Debug.", uikit.ColTextDim)
	y += settSectionGap
	y = a.drawCPURendererSetting(y)

	y = a.settingsSection(y, w, "Power user (advanced)")
	y = a.settingsDesc(pad, y, "⚠ Everything here is for people who KNOW what their server needs. The wrong value can make characters fetch 0 assets or stop you connecting. If unsure, leave it all at the defaults.", uikit.ColDanger)
	y += 4
	if c.Widgets.Button(uikit.ID("App.drawSettingsPowerUser/#34"), sdl.Rect{X: pad, Y: y, W: 270, H: btnH}, powerUserToggleLabel(a.showPowerUser)) {
		a.showPowerUser = !a.showPowerUser
		a.powerNukeArm = false // never carry an armed nuke across a hide/reveal
	}
	y += btnH + 8
	if !a.showPowerUser {
		return y
	}

	// Resets every option on this tab to its default (two-click confirm); the image-format block keeps its own.
	nukeLabel := "⟲ Reset ALL power-user options to defaults"
	if a.powerNukeArm {
		nukeLabel = "⚠ Click again to confirm the reset"
	}
	if c.Widgets.Button(uikit.ID("App.drawSettingsPowerUser").With(nukeLabel), sdl.Rect{X: pad, Y: y, W: 340, H: btnH}, nukeLabel) {
		if a.powerNukeArm {
			a.d.Prefs.ResetPowerUser()
			a.applyTimingTo(a.activeState().room) // push the reset loading-mode and shout knobs to the live room
			a.warnLine = "Power-user options reset to defaults."
			a.warnAt = a.now()
		}
		a.powerNukeArm = !a.powerNukeArm
	}
	y += btnH + 6
	y = a.settingsDesc(pad, y, "Puts every option on this tab back to its default. Image-format probing keeps its own controls below; saved presets and mod chips are untouched.", uikit.ColTextDim)
	y += 10

	// Message sequencing: how each IC message is presented while assets stream and decode. Default (strict) is shipped;
	// it touches the render/message path, so it sits behind the reveal.
	y = a.settingsSection(y, w, "Message sequencing")
	slm := a.d.Prefs.Load().SpriteLoadModeVal
	if c.Widgets.Button(uikit.ID("App.drawSettingsPowerUser/#65"), sdl.Rect{X: pad, Y: y, W: 520, H: btnH}, spriteLoadModeLabel(slm)) {
		a.d.Prefs.SetSpriteLoadMode((slm + 1) % config.SpriteLoadModeCount)
		a.applyTimingTo(a.activeState().room) // the wait gate lives on the live room — flip it now
	}
	y += btnH + 6
	y = a.settingsDesc(pad, y, spriteLoadModeDesc(slm), uikit.ColTextDim)
	y += 6
	if slm == config.SpriteLoadWait {
		c.Text.Label(pad, y+4, "Max hold per message:", uikit.ColText)
		waitMs := a.d.Prefs.Load().SpriteWaitMs()
		wtrack := sdl.Rect{X: pad + 170, Y: y + 2, W: 260, H: 16}
		nw := int(value.Clamp(c.Widgets.Slider(uikit.ID("spritewaitms"), wtrack, int32(waitMs), config.SpriteWaitMaxMs), config.SpriteWaitMinMs, config.SpriteWaitMaxMs))
		c.Tips.Tooltip(wtrack, "How long one message may wait for its sprite before playing anyway (50 ms – 30 s).")
		c.Text.Label(pad+170+266, y+4, formatWaitMs(nw), uikit.ColTextDim)
		if nw != waitMs {
			a.d.Prefs.SetSpriteWaitMs(nw)
			a.applyTimingTo(a.activeState().room)
		}
		y += 26
		wp := a.d.Prefs.Load().SpriteWaitPair
		if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsPowerUser/Also wait for the pair partner's sprite"), pad, y, "Also wait for the pair partner's sprite", wp); next != wp {
			a.d.Prefs.Update(func(sn *config.Settings) { sn.SpriteWaitPair = next })
			a.applyTimingTo(a.activeState().room)
		}
		y += 24
		wpre := a.d.Prefs.Load().SpriteWaitPreanim
		if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsPowerUser/Also wait for the pre-animation"), pad, y, "Also wait for the pre-animation", wpre); next != wpre {
			a.d.Prefs.Update(func(sn *config.Settings) { sn.SpriteWaitPreanim = next })
			a.applyTimingTo(a.activeState().room)
		}
		y += 26
	}
	if slm != config.SpriteLoadBlank { // hold-previous applies in Hold mode AND as Wait's timeout fallback
		c.Text.Label(pad, y+4, "Keep the previous sprite for:", uikit.ColText)
		ageMs := a.d.Prefs.Load().HoldPrevMaxAgeMsVal
		atrack := sdl.Rect{X: pad + 200, Y: y + 2, W: 230, H: 16}
		na := int(value.Clamp(c.Widgets.Slider(uikit.ID("holdmaxage"), atrack, int32(ageMs), config.HoldPrevMaxAgeMaxMs), 0, config.HoldPrevMaxAgeMaxMs))
		if na != 0 && na < config.HoldPrevMaxAgeMinMs {
			na = 0 // the bottom of the track snaps to "forever" (0)
		}
		c.Tips.Tooltip(atrack, "How long the stand-in may bridge a still-loading sprite before giving up to blank. Far left = forever.")
		ageLabel := "forever"
		if na != 0 {
			ageLabel = formatWaitMs(na)
		}
		c.Text.Label(pad+200+236, y+4, ageLabel, uikit.ColTextDim)
		if na != ageMs {
			a.d.Prefs.Update(func(
				sn *config.
					Settings) {

				sn.
					HoldPrevMaxAgeMsVal =

					na

			})

		}
		y += 26
		tint := a.d.Prefs.Load().HoldDebugTint
		if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsPowerUser/Tint stand-in sprites amber (diagnostic: shows when a stand-in is bridging a load)"), pad, y, "Tint stand-in sprites amber (diagnostic: shows when a stand-in is bridging a load)", tint); next != tint {
			a.d.Prefs.Update(func(
				sn *config.
					Settings) {

				sn.
					HoldDebugTint =

					next

			})

		}
		y += 26
	}
	c.Text.Label(pad, y+4, "Speaker-swap crossfade:", uikit.ColText)
	cfMs := a.d.Prefs.Load().CrossfadeMsVal
	cftrack := sdl.Rect{X: pad + 200, Y: y + 2, W: 230, H: 16}
	ncf := int(value.Clamp(c.Widgets.Slider(uikit.ID("crossfadems"), cftrack, int32(cfMs), config.CrossfadeMaxMs), 0, config.CrossfadeMaxMs))
	if ncf != 0 && ncf < config.CrossfadeMinMs {
		ncf = 0 // bottom of the track = off (the default hard swap)
	}
	c.Tips.Tooltip(cftrack, "Blend a sprite change: the new sprite fades in over this long instead of snapping (0 = off). Suppressed by Reduce motion.")
	cfLabel := "off (hard swap)"
	if ncf != 0 {
		cfLabel = formatWaitMs(ncf)
	}
	c.Text.Label(pad+200+236, y+4, cfLabel, uikit.ColTextDim)
	if ncf != cfMs {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				CrossfadeMsVal =

				ncf

		})

	}
	y += 26
	y = a.settingsDesc(pad, y, "Fades the new sprite in over the old on every character/emote change instead of hard-swapping. Local only; a still-loading sprite starts its fade when it arrives. With a crossfade set, the idle frame-rate cap stands down so fades stay smooth.", uikit.ColTextDim)
	y += 10

	// Shouts: AO2 plays an interjection at once, skipping the queue. Off queues shouts like any message, so under
	// the Default mode they wait for their bubble art and cry.
	y = a.settingsSection(y, w, "Shouts")
	shoutBypass := a.d.Prefs.Load().ShoutBypassQueue
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsPowerUser/Shouts skip the queue and play immediately (AO2 default)"), pad, y, "Shouts skip the queue and play immediately (AO2 default)", shoutBypass); next != shoutBypass {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.ShoutBypassQueue = next })
		a.applyTimingTo(a.activeState().room)
	}
	y += 26
	y = a.settingsDesc(pad, y, "ON (default): a shout clears the backlog and plays at once, exactly like AO2. OFF: shouts queue in order and, under the Default loading mode, wait for their bubble art and cry like any other message.", uikit.ColTextDim)
	y += 10

	// The missing-sprite placeholder controls are on Settings > Assets.

	// Frame rate and GPU: adaptive pacing.
	y = a.settingsSection(y, w, "Frame rate & GPU")
	y = a.settingsDesc(pad, y, "AsyncAO renders adaptively: the active rate while you interact or anything animates, the idle rate when nothing needs redrawing, the unfocused rate when another window has focus (minimized draws nothing). Any change returns to the active rate instantly. Each rate takes a typed exact number; 0 on Idle/Unfocused means never redraw in that state (0 GPU when nothing moves), and ∞ removes the cap — for Active that means vsync paces the frames.", uikit.ColTextDim)
	y += 6
	y = a.fpsSettingRow(y, uikit.ID("fpscap"), "Active frame rate:",
		config.FPSCapMin, config.FPSCapMax, config.FPSCapUnlimitedOff, config.FPSCapMin,
		func() int { return a.d.Prefs.Load().FPSCap() }, func(v int) {
			a.d.Prefs.Update(func(sn *config.Settings) {
				sn.FPSCapVal = v
			})
		}, &settings.fpsBufs[0],
		"The ceiling while interacting or animating (1–240, type an exact number, or ∞ = uncapped/vsync). Default is ∞ (vsync); turning ∞ off drops to 60, plenty for AO.")
	y = a.fpsSettingRow(y, uikit.ID("idlefps"), "Idle frame rate:",
		config.IdleFPSMin, config.IdleFPSMax, config.IdleFPSDefault, config.FPSOff,
		func() int { return a.d.Prefs.Load().IdleFPS() }, func(v int) {
			a.d.Prefs.Update(func(sn *config.Settings) {
				sn.IdleFPSVal = v
			})
		}, &settings.fpsBufs[1],
		"The rate when nothing needs redrawing (1–120, 0 = never redraw when idle, or ∞ = uncapped). Any change returns to the active rate instantly.")
	y = a.fpsSettingRow(y, uikit.ID("unfocusedfps"), "Unfocused frame rate:",
		config.UnfocusedFPSMin, config.UnfocusedFPSMax, config.UnfocusedFPSDefault, config.FPSOff,
		func() int { return a.d.Prefs.Load().UnfocusedFPS() }, func(v int) {
			a.d.Prefs.Update(func(sn *config.Settings) {
				sn.UnfocusedFPSVal = v
			})
		}, &settings.fpsBufs[2],
		"The rate while another window has focus (1–60, 0 = never redraw when unfocused, or ∞ = uncapped). Minimized draws nothing.")
	// Ignore the background rate entirely (pacingfocus.go): overrides the focus boolean the pacer branches on, so the
	// background rate, static park and wake schedule all stop applying.
	ufr := a.d.Prefs.Load().UnfocusedFullRate
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsPowerUser/Keep full speed when another window has focus (OFF by default)"), pad, y, "Keep full speed when another window has focus (OFF by default)", ufr); next != ufr {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.UnfocusedFullRate = next })
	}
	y += 26
	y = a.settingsDesc(pad, y, "On, the client paces an unfocused window exactly like a focused one — the Unfocused frame rate above stops applying, including its 0 = never-redraw setting. For a second monitor, or for capture software recording AsyncAO while you work in another app. Costs power: leave it off unless you can see the window.", uikit.ColTextDim)
	y += 6
	// Post-input full-rate hold, in frames: default 1, so the input's own frame shows and the rate then drops to idle.
	c.Text.Label(pad, y+4, "Input responsiveness:", uikit.ColText)
	ig := a.d.Prefs.Load().InputGraceFrames()
	igtrack := sdl.Rect{X: pad + 210, Y: y + 2, W: 220, H: 16}
	nig := int(value.Clamp(c.Widgets.Slider(uikit.ID("inputgrace"), igtrack, int32(ig), config.InputGraceFramesMax), 0, config.InputGraceFramesMax))
	c.Tips.Tooltip(igtrack, "How long the frame rate stays at the active cap after a click or keypress, in frames (0–60). 0 = off (just the input's own frame), 1 = snappiest, higher = a smoother tail. Mouse movement isn't affected.")
	igLabel := strconv.Itoa(nig) + " frame"
	if nig != 1 {
		igLabel += "s"
	}
	if nig == 0 {
		igLabel = "off"
	}
	c.Text.Label(pad+210+226, y+4, igLabel, uikit.ColTextDim)
	if nig != ig {
		a.d.Prefs.SetInputGraceFrames(nig)
	}
	y += 26
	y = a.settingsDesc(pad, y, "After a click or keypress the client holds the active rate for this many frames, then falls back to the idle rate. 0 turns the hold off entirely; 1 (the default) is nearly as snappy — the input still shows instantly either way, it just doesn't keep the frame rate up afterward. Mouse movement has its own brief hold and isn't affected.", uikit.ColTextDim)
	y += 6
	y = a.settingsDesc(pad, y, "\"Animating\" = messages typing or queued, shouts/preanims, shakes/flashes, replays, the Scene Maker, exports, toasts, the pinned second courtroom, the F3 graph, and any always-moving effect you enable. Sprite loops and theme art run at their own ≤15 fps timings, so the idle default never visibly slows them; raise it if something looks choppy while idle.", uikit.ColTextDim)
	y += 10
	mrp := a.d.Prefs.Load().MotionRedrawPerEvent
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsPowerUser/Redraw once per mouse-move event (less power on cursor motion)"), pad, y, "Redraw once per mouse-move event (less power on cursor motion)", mrp); next != mrp {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				MotionRedrawPerEvent =

				next

		})

	}
	y += 26
	y = a.settingsDesc(pad, y, "Event-driven renderer only. On (default): each mouse-move event draws a single frame and the renderer parks again — the cursor still tracks, but sweeping it over static UI stops burning frames and power. Off: moving the mouse holds the full frame rate for a moment, so a hover sweep renders at your active cap. Clicks, keys and the scroll wheel keep their normal full-rate response.", uikit.ColTextDim)
	y += 10
	nolimit := a.d.Prefs.Load().DisableFrameLimiter
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsPowerUser/Disable the frame limiter entirely (render every frame — vsync only, HIGH GPU)"), pad, y, "Disable the frame limiter entirely (render every frame — vsync only, HIGH GPU)", nolimit); next != nolimit {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				DisableFrameLimiter =

				next

		})

	}
	y += 26
	y = a.settingsDesc(pad, y, "Off by default. On = no idle skipping and no pacing at all: the client redraws continuously, paced only by vsync (or a 60 fps floor with -vsync=false). The opposite of everything above — it trades GPU for the last drop of responsiveness. Leave it off unless you have a specific reason.", uikit.ColTextDim)
	y += 10

	y = a.drawProxySettings(y, w)
	return y
}

func (a *App) drawSettingsAccount(y, _ int32) int32 {
	w := a.formW2()
	y = a.settingsSection(y, w, "Login")
	// Auto-login: per-server creds with a detected wire flow; fires on join or via hotkey/button.
	y = a.drawLoginSettings(y, w)
	y += 8

	y = a.drawDiscordSection(y, w)
	return y
}

// drawSettingsHotkeys: hotkey rebinds, macros, and the whole-settings bundle.
func (a *App) drawSettingsHotkeys(y, _ int32) int32 {
	c := a.ctx
	pad := a.formX
	w := a.formW2()
	y = a.settingsSection(y, w, "Hotkeys")
	y = a.settingsDesc(pad, y, "Click a binding, then press a key (Ctrl + that key triggers it). Esc cancels · right-click resets to default.", uikit.ColTextDim)
	y += 8
	// Hotkeys are opt-in: every Ctrl+key chord is OFF until ticked. Bindings stay editable either way.
	hk := a.d.Prefs.Load().HotkeysEnabled
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsHotkeys/Enable hotkeys (Ctrl+key shortcuts) — OFF by default"), pad, y, "Enable hotkeys (Ctrl+key shortcuts) — OFF by default", hk); next != hk {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				HotkeysEnabled =

				next

		})

	}
	y += 28
	// Conflict scan: only the first action in the dispatch switch fires for a shared key, so flag both.
	hkConflicts := a.hotkeyConflictKeys()
	hx := pad
	for _, def := range hotkeyDefs {
		c.Text.LabelClipped(hx, y+4, 190, def.label, uikit.ColText)
		key := a.hotkeyFor(def.id)
		lbl := "Ctrl+" + strings.ToUpper(key)
		switch {
		case a.hkCapture == def.id:
			lbl = "press a key…"
		case key == "":
			lbl = "(unset)"
		}
		br := sdl.Rect{X: hx + 198, Y: y, W: 110, H: btnH}
		if c.Widgets.Button(uikit.ID("App.drawSettingsHotkeys").With(lbl), br, lbl) {
			a.hkCapture = def.id // arm capture for this action
			c.Focus.Blur()       // the capture owns the next keypress
		}
		if c.Input.RightClicked() && c.Input.Hovering(br) {
			a.d.Prefs.SetHotkey(def.id, "") // reset to the built-in default
			if a.hkCapture == def.id {
				a.hkCapture = ""
			}
		}
		if a.hkCapture != def.id && hkConflicts[key] {
			c.Draw.Border(br, uikit.ColDanger) // clash: another action shares this key
			c.Tips.Tooltip(br, "Ctrl+"+strings.ToUpper(key)+" is bound to more than one action — only the first fires. Rebind one.")
		}
		hx += 340
		if hx > 560 {
			hx = pad
			y += 30
		}
	}
	if hx != pad {
		y += 30 // finish a partial row
	}
	a.consumeHotkeyCapture()
	y += 8
	if c.Widgets.Button(uikit.ID("App.drawSettingsHotkeys/Reset all to defaults"), sdl.Rect{X: pad, Y: y, W: 170, H: btnH}, "Reset all to defaults") {
		for _, def := range hotkeyDefs {
			a.d.Prefs.SetHotkey(def.id, "")
		}
		settings.statusLine = "All hotkeys reset to their defaults."
	}
	y += 36

	y = a.settingsSection(y, w, "Macros")
	// Macros: user-defined OOC command sequences with optional keybinds.
	y = a.drawMacroSettings(y, w)
	y += 8

	y = a.settingsSection(y, w, "IC quick-phrases")
	// Bind a key to a canned IC line your character says (the IC counterpart to macros).
	y = a.drawICPhraseSettings(y, w)
	y += 8
	// Export / Import / Open config are on the Data tab.
	return y
}

// drawSettingsData is the Data tab: the settings file, its folder, and export/import.
func (a *App) drawSettingsData(y, _ int32) int32 {
	c := a.ctx
	pad := a.formX
	w := a.formW2()

	y = a.settingsSection(y, w, "Your settings file")
	y = a.settingsDesc(pad, y, "Every setting is ONE editable JSON file (asset_preferences.json). Close AsyncAO before hand-editing — it autosaves.", uikit.ColTextDim)
	y += 6
	c.Text.LabelClipped(pad, y, w-pad, configDir(), uikit.ColAccent) // the actual path
	y += 24
	if config.ConfigIsPortable() {
		y = a.settingsDesc(pad, y, "Storage: PORTABLE — this folder sits next to AsyncAO, so it travels with a copied install / USB stick.", uikit.ColAccent)
	} else {
		y = a.settingsDesc(pad, y, "Storage: OS config folder. Use \"Make portable\" to keep settings beside AsyncAO (USB stick / copy).", uikit.ColTextDim)
	}
	y += 6
	if c.Widgets.Button(uikit.ID("App.drawSettingsData/Open config folder"), sdl.Rect{X: pad, Y: y, W: 180, H: btnH}, "Open config folder") {
		a.openConfigFolder()
	}
	if c.Widgets.Button(uikit.ID("App.drawSettingsData/Open settings file"), sdl.Rect{X: pad + 190, Y: y, W: 180, H: btnH}, "Open settings file") {
		a.openSettingsFile()
	}
	y += 38
	if !config.ConfigIsPortable() {
		if c.Widgets.Button(uikit.ID("App.drawSettingsData/Make portable (copy beside AsyncAO)"), sdl.Rect{X: pad, Y: y, W: 260, H: btnH}, "Make portable (copy beside AsyncAO)") {
			makePortableAsync(a.d)
		}
		c.Text.Label(pad+270, y+6, "Copies settings next to the program; takes effect on restart.", uikit.ColTextDim)
		y += 38
	}

	y = a.settingsSection(y, w, "Back up / move to another PC")
	y = a.settingsDesc(pad, y, "Export everything (favourites, layout, hotkeys, wardrobes, learned formats — NOT passwords) to a portable JSON; import it elsewhere.", uikit.ColTextDim)
	y += 6
	if c.Widgets.Button(uikit.ID("App.drawSettingsData/Export settings"), sdl.Rect{X: pad, Y: y, W: 180, H: btnH}, "Export settings") {
		exportSettingsAsync(a.d)
	}
	importLabel := "Import settings..."
	if settings.importArmed {
		importLabel = "Drop the .json here"
	}
	if c.Widgets.Button(uikit.ID("App.drawSettingsData").With(importLabel), sdl.Rect{X: pad + 190, Y: y, W: 200, H: btnH}, importLabel) {
		settings.importArmed = !settings.importArmed
		if settings.importArmed {
			settings.statusLine = "Drop an exported asyncao-settings .json anywhere on this window."
		}
	}
	y += 38

	// Setting presets: named bundles of the whole settings file.
	y = a.settingsSection(y, w, "Setting presets")
	y = a.settingsDesc(pad, y, "Save your current settings under a name and switch between bundles. A preset is a full snapshot (passwords excluded); applying one replaces your settings on the next restart, like an import. Save your current setup as its own preset first if you'll want it back.", uikit.ColTextDim)
	y += 6
	settings.presetName, _ = c.Fields.TextField(uikit.ID("presetname"), sdl.Rect{X: pad, Y: y, W: 220, H: fieldH}, settings.presetName, "preset name (e.g. casing)")
	if c.Widgets.Button(uikit.ID("App.drawSettingsData/💾 Save as preset"), sdl.Rect{X: pad + 228, Y: y, W: 170, H: btnH}, "💾 Save as preset") {
		savePresetAsync(a.d, settings.presetName)
		settings.presetName = ""
	}
	y += btnH + 8
	for _, name := range a.d.Prefs.ListPresets() {
		c.Text.Label(pad, y+4, name, uikit.ColText)
		if c.Widgets.Button(uikit.ID("App.drawSettingsData/Apply (restart)"), sdl.Rect{X: pad + 240, Y: y, W: 150, H: btnH}, "Apply (restart)") {
			applyPresetAsync(a.d, name)
		}
		if c.Widgets.Button(uikit.ID("App.drawSettingsData/×"), sdl.Rect{X: pad + 396, Y: y, W: 30, H: btnH}, "×") {
			_ = a.d.Prefs.DeletePreset(name)
		}
		y += btnH + 4
	}
	y += 6

	y = a.settingsSection(y, w, "Other data")
	y = a.settingsDesc(pad, y, "logs / recordings / screenshots sit next to the AsyncAO program (portable).", uikit.ColTextDim)
	y = a.settingsDesc(pad, y, "The streamed-asset cache is separate — view or clear it under Assets → Cache.", uikit.ColTextDim)
	y += 8
	return y
}
