package ui

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/helper/parse"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// drawSettingsStudio: the Studio tab (scene recording, recordings library and replay, GIF/WebP/Comic export).
func (a *App) drawSettingsStudio(y, _ int32) int32 {
	c := a.ctx
	pad := a.formX
	w := a.formW2()
	y = a.drawContentToolsCallout(y, w)
	y = a.settingsSection(y, w, "Scene recording")
	c.Text.Label(pad, y, "Record the courtroom to a tiny .aorec replay file — it stores the scene EVENTS (who spoke,", uikit.ColTextDim)
	y += 18
	c.Text.Label(pad, y, "emote, text, timing), not video — so it's near-free and replays at perfect quality. All off by default.", uikit.ColTextDim)
	y += 18
	c.Text.Label(pad, y, "Record: "+a.actionLabel(hotkeyRecordScene)+"   ·   Replay last: "+a.actionLabel(hotkeyReplayLast)+"   (rebind in Controls). Files save under recordings\\.", uikit.ColTextDim)
	y += 26
	srb := a.d.Prefs.Load().ShowRecordButton
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsStudio/Show a small ● Record button on the courtroom stage (OFF by default)"), pad, y, "Show a small ● Record button on the courtroom stage (OFF by default)", srb); next != srb {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.ShowRecordButton = next })
	}
	y += 28
	// On stop, package the recorded scene's warm assets into a bundle so the recording outlives its CDN.
	rka := a.d.Prefs.Load().RecordingsKeepAssets
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsStudio/Recordings keep their assets (ON): on stop, also save a self-contained bundle so the replay survives its server"), pad, y, "Recordings keep their assets (ON): on stop, also save a self-contained bundle so the replay survives its server", rka); next != rka {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.RecordingsKeepAssets = next })
	}
	y += 32

	y = a.settingsSection(y, w, "Instant replay (clip what just happened)")
	c.Text.Label(pad, y, "Optionally keep a rolling buffer of the recent conversation, so the clip key can save the last minute or", uikit.ColTextDim)
	y += 18
	c.Text.Label(pad, y, "two as a .aorec — WITHOUT starting a recording first. Off by default; nothing is kept until you tick it.", uikit.ColTextDim)
	y += 24
	ir := a.d.Prefs.Load().InstantReplay
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsStudio/Pre-record recent conversation (Instant Replay)"), pad, y, "Pre-record recent conversation (Instant Replay)", ir); next != ir {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				InstantReplay =

				next

		})

	}
	y += 30
	if ir {
		secs := a.d.Prefs.Load().InstantReplaySecondsValue()
		c.Text.Label(pad+16, y+4, "Capture window:", uikit.ColTextDim)
		track := sdl.Rect{X: pad + 140, Y: y + 5, W: 240, H: 16}
		lo, hi := config.InstantReplayMinSeconds, config.InstantReplayMaxSeconds
		if nv := int(c.Widgets.Slider(uikit.ID("ir_window"), track, int32(secs-lo), int32(hi-lo))) + lo; nv != secs {
			a.d.Prefs.SetInstantReplaySeconds(nv)
			secs = nv
		}
		c.Text.Label(track.X+track.W+10, y+4, formatReplayWindow(time.Duration(secs)*time.Second)+"  (10s … 1 hour)", uikit.ColAccent)
		y += 26
		c.Text.Label(pad+16, y, "Clip the last window: "+a.actionLabel(hotkeyClipReplay)+"  (rebind in Controls). Saves to recordings\\ — open it in the Scene Maker to trim/export.", uikit.ColTextDim)
		y += 22
	}
	y += 6

	y = a.settingsSection(y, w, "Scene maker")
	c.Text.Label(pad, y, "Build a scene from scratch — or edit a recording — line by line: pick the character, emote, text,", uikit.ColTextDim)
	y += 18
	c.Text.Label(pad, y, "background and music, set the Origin/CDN the assets load from, then Preview and Save a .aorec.", uikit.ColTextDim)
	y += 18
	c.Text.Label(pad, y, ".aorec files are plain text (JSON) — you can also open one in any text editor to tweak it by hand.", uikit.ColTextDim)
	y += 18
	c.Text.Label(pad, y, "The Scene Maker's ⇄ .demo button writes scenes AO2's own demo player can watch (import a .demo above).", uikit.ColTextDim)
	y += 26
	if c.Widgets.Button(uikit.ID("App.drawSettingsStudio/🎬 New scene"), sdl.Rect{X: pad, Y: y, W: 150, H: btnH}, "🎬 New scene") {
		a.newScene()
	}
	c.Text.Label(pad+162, y+5, "opens the in-app Scene Maker (works offline — no server needed)", uikit.ColTextDim)
	y += 36

	y = a.settingsSection(y, w, "Recordings")
	if c.Widgets.Button(uikit.ID("App.drawSettingsStudio/📁 Open folder"), sdl.Rect{X: pad, Y: y, W: 150, H: btnH}, "📁 Open folder") {
		a.openRecordingsFolder()
	}
	c.Text.Label(pad+162, y+5, "the default recordings\\ folder (next to AsyncAO) where .aorec files are saved", uikit.ColTextDim)
	y += 32
	// Settings only, never the render path, so the directory read is fine.
	recs := a.listRecordings()
	if len(recs) == 0 {
		c.Text.Label(pad, y+4, "No recordings yet — press the Record key (or the on-stage button) during a scene.", uikit.ColTextDim)
		y += 26
	} else {
		c.Text.Label(pad, y+4, "Newest first — Play watches it back (it plays over the screen; ■ Stop to end):", uikit.ColText)
		y += 26
		const maxShow = 12
		for i, r := range recs {
			if i >= maxShow {
				c.Text.Label(pad+16, y+4, "… and "+strconv.Itoa(len(recs)-maxShow)+" more in the recordings\\ folder.", uikit.ColTextDim)
				y += 24
				break
			}
			if c.Widgets.Button(uikit.ID("App.drawSettingsStudio/▶ Play").At(i), sdl.Rect{X: pad + 16, Y: y, W: 64, H: btnH}, "▶ Play") {
				a.replayFromPath(r.path)
			}
			if c.Widgets.Button(uikit.ID("App.drawSettingsStudio/✎ Edit").At(i), sdl.Rect{X: pad + 84, Y: y, W: 58, H: btnH}, "✎ Edit") {
				a.editRecordingInMaker(r.path)
			}
			if c.Widgets.Button(uikit.ID("App.drawSettingsStudio/🎞 GIF").At(i), sdl.Rect{X: pad + 146, Y: y, W: 54, H: btnH}, "🎞 GIF") {
				a.sceneExportFromPath(r.path, exportGIF)
			}
			if c.Widgets.Button(uikit.ID("App.drawSettingsStudio/🎬 WebP").At(i), sdl.Rect{X: pad + 204, Y: y, W: 74, H: btnH}, "🎬 WebP") {
				a.sceneExportFromPath(r.path, exportWebP) // higher-quality animated WebP
			}
			if c.Widgets.Button(uikit.ID("App.drawSettingsStudio/🖼 Comic").At(i), sdl.Rect{X: pad + 282, Y: y, W: 82, H: btnH}, "🖼 Comic") {
				a.sceneExportFromPath(r.path, exportComic) // single PNG storyboard page (pure Go)
			}
			c.Text.LabelClipped(pad+368, y+4, w-pad-368-uikit.ScrollBarW, r.name, uikit.ColText)
			y += 28
		}
	}
	y += 10

	y = a.settingsSection(y, w, "Replay playback")
	c.Text.Label(pad, y, "How fast a replay plays. Lower = slower, so the whole message types out and lingers long enough", uikit.ColTextDim)
	y += 18
	c.Text.Label(pad, y, "to read; higher = a quick recap. 100% is the readable default — adjusts live while a replay runs.", uikit.ColTextDim)
	y += 26
	// Bounds mirror the config clamp.
	const (
		minReplayPct  = 25
		maxReplayPct  = 200
		replayPctStep = 5
	)
	rspd := a.d.Prefs.Load().ReplayPlaybackSpeed
	if next := a.sliderRow(y, uikit.ID("Playback speed %"), "  Playback speed %", rspd, replayPctStep, minReplayPct, maxReplayPct); next != rspd {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.ReplayPlaybackSpeed = next })
	}
	y += 32

	y = a.settingsSection(y, w, "Export to GIF / WebP / Video")
	c.Text.Label(pad, y, "Turn a recording into a shareable animation. Use 🎞 GIF (works everywhere) or 🎬 WebP (true-colour, smaller)", uikit.ColTextDim)
	y += 18
	c.Text.Label(pad, y, "on a recording above, or build one in the Scene Maker. These settings apply to every export:", uikit.ColTextDim)
	y += 26
	y = a.drawExportOptions(uikit.ID("App.drawSettingsStudio/drawExportOptions"), a.formX, y, false) // speed lives in the Replay-playback section above
	return y
}

// themeFitOption pairs one dropdown row with its mode constant. Modes are persisted append-only, but Native is listed
// first, so the dropdown index must not be used as the mode.
type themeFitOption struct {
	mode  int
	label string
}

var themeFitOptions = [...]themeFitOption{
	{config.ThemeFitNative, "Native — 1:1, stock AO2 size"},
	{config.ThemeFitStretch, "Stretch — fill, no bars"},
	{config.ThemeFitLetterbox, "Letterbox — keep shape (bars)"},
	{config.ThemeFitCrop, "Crop — fill, trim edges"},
	{config.ThemeFitCustom, "Custom — zoom + pan"},
}

// themeFitLabels is the dropdown row text, built once so drawing never allocates.
var themeFitLabels = func() []string {
	out := make([]string, len(themeFitOptions))
	for i, o := range themeFitOptions {
		out[i] = o.label
	}
	return out
}()

// themeFitRow maps a stored mode to its row; an unknown mode (newer build's prefs) falls back to row 0.
func themeFitRow(mode int) int {
	for i, o := range themeFitOptions {
		if o.mode == mode {
			return i
		}
	}
	return 0
}

// themeFitModeAt maps a dropdown row back to its mode constant.
func themeFitModeAt(row int) int {
	if row < 0 || row >= len(themeFitOptions) {
		return themeFitOptions[0].mode
	}
	return themeFitOptions[row].mode
}

// drawSettingsTheme: theme picker/folder, layout toggle, live preview, bind.
func (a *App) drawSettingsTheme(y, w, h int32) int32 {
	c := a.ctx
	pad := a.formX
	winW := w // real window width, kept for the aspect-true fit preview
	w = a.formW2()
	y = a.settingsSection(y, w, "Theme")
	c.Text.Label(pad, y+4, "Theme:", uikit.ColText)
	// Direct-jump dropdown; the < > buttons stay for fine stepping.
	selIdx := 0
	for i, n := range settings.themeList {
		if n == settings.themeName {
			selIdx = i
			break
		}
	}
	// Opening the picker asks for a fresh catalog, on the rising edge only so a list held open does not rescan.
	// The edge flag is updated outside the non-empty arm so a dropdown that stops drawing cannot leave it set.
	themeDDOpen := c.Dropdowns.Open() == themeDropdownID
	if themeDDOpen && !settings.themeDDWasOpen {
		a.requestThemeCatalog(themeScanOnOpen)
	}
	settings.themeDDWasOpen = themeDDOpen
	if len(settings.themeList) > 0 {
		if next, changed := c.Dropdowns.Show(themeDropdownID, sdl.Rect{X: pad + 60, Y: y, W: 240, H: btnH}, settings.themeList, selIdx); changed {
			settings.themeName = settings.themeList[next]
			a.d.Prefs.SetTheme(settings.themeName, strings.TrimSpace(settings.themeDir))
			// Arm the generation this apply allocated so an in-flight heal cannot spend it on the old canvas.
			a.themeResizeArm = a.applyThemeAsync()
		}
	} else {
		c.Text.Label(pad+60, y+6, settings.themeName, uikit.ColAccent)
	}
	if c.Widgets.Button(uikit.ID("App.drawSettingsTheme/<"), sdl.Rect{X: pad + 308, Y: y, W: 26, H: btnH}, "<") {
		a.cycleTheme(-1)
	}
	if c.Widgets.Button(uikit.ID("App.drawSettingsTheme/>"), sdl.Rect{X: pad + 338, Y: y, W: 26, H: btnH}, ">") {
		a.cycleTheme(1)
	}
	if settings.themeBusy {
		c.Text.Label(pad+372, y+6, "scanning...", uikit.ColTextDim)
	} else {
		c.Text.Label(pad+372, y+6, themeFoundText(settings.themeList), uikit.ColTextDim)
	}
	y += 32
	c.Text.Label(pad, y+4, "Theme folder:", uikit.ColText)
	settings.themeDir, _ = c.Fields.TextField(uikit.ID("themedir"), sdl.Rect{X: pad + 130, Y: y, W: 320, H: fieldH}, settings.themeDir, `optional root holding themes\<name> — or drop a folder anywhere`)
	if c.Widgets.Button(uikit.ID("App.drawSettingsTheme/Apply & rescan"), sdl.Rect{X: pad + 460, Y: y, W: 130, H: btnH}, "Apply & rescan") {
		a.d.Prefs.SetTheme(settings.themeName, strings.TrimSpace(settings.themeDir))
		a.scanThemes(true) // user-driven: the scan landing may arm the #35 auto-resize
		a.applyThemeAsync()
	}
	if c.Widgets.Button(uikit.ID("App.drawSettingsTheme/Browse..."), sdl.Rect{X: pad + 600, Y: y, W: 90, H: btnH}, "Browse...") {
		if !a.browseForFolder() {
			settings.statusLine = "The folder picker is already open — finish or close it first (Alt-Tab if you don't see it)."
		}
	}
	y += 36
	watch := a.d.Prefs.Load().WatchThemeFilesOn()
	if next := a.ctx.Widgets.Checkbox(uikit.ID("App.drawSettingsTheme/Watch theme files"), pad, y, "Watch theme files", watch); next != watch {
		a.d.Prefs.SetWatchThemeFiles(next)
	}
	y += 30
	y = a.drawThemeCatalogRows(y, w)
	y = a.drawThemeArtBudgetRow(y, w)

	y = a.settingsSection(y, w, "Layout & fit")
	// Emote-grid icon spacing sits here because it is a layout measurement that an AO2 theme overrides.
	gap := a.d.Prefs.EmoteGridGap()
	if next := a.emoteGridGapRow(y, gap); next != gap {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				EmoteGridGapPx =

				next

		})

	}
	c.Text.Label(pad+340, y+4, "gap between emote icons (default 6 px; 0 butts them together). AO2 themes keep their own spacing.", uikit.ColTextDim)
	y += 30
	// Built-in look is the main layout; "Legacy Developer" restores the old developer layout (OOC in a tab).
	legacy := a.d.Prefs.Load().LegacyDevTheme
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsTheme/Legacy Developer theme (revert to the old built-in look — OOC back in a tab; off = the new optimal layout)"), pad, y, "Legacy Developer theme (revert to the old built-in look — OOC back in a tab; off = the new optimal layout)", legacy); next != legacy {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				LegacyDevTheme =

				next

		})

	}
	y += 28
	// Theme-driven courtroom geometry (courtroom_design.ini).
	tlay := a.d.Prefs.Load().ThemeLayoutOn
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsTheme/Use the theme's courtroom layout (courtroom_design.ini positions every widget; off = classic layout)"), pad, y, "Use the theme's courtroom layout (courtroom_design.ini positions every widget; off = classic layout)", tlay); next != tlay {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.ThemeLayoutOn = next })
		a.invalidateThemeCanvases()
	}
	y += 28
	// Re-applies the theme so the fonts table is rebuilt and the faces read off-thread, like a theme swap.
	tfonts := a.d.Prefs.Load().ThemeFonts
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsTheme/Use the theme's fonts (courtroom_fonts.ini — per-element family, point size and bold)"), pad, y, "Use the theme's fonts (courtroom_fonts.ini — per-element family, point size and bold)", tfonts); next != tfonts {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.ThemeFonts = next })
		a.applyThemeAsync()
	}
	y += 28
	// Per-panel font and size override the checkbox above for the panels they name.
	y = a.drawPanelFontSettings(y, w)

	// Theme fit: how the theme's fixed design size fills the window.
	c.Text.Label(pad, y+4, "Theme fit:", uikit.ColText)
	fit := a.d.Prefs.Load().ThemeFit
	if next, changed := c.Dropdowns.Show(uikit.ID("themefit"), sdl.Rect{X: pad + 90, Y: y, W: 230, H: fieldH}, themeFitLabels, themeFitRow(fit)); changed {
		fit = themeFitModeAt(next) // rows are ordered for the user, modes for the disk
		a.d.Prefs.SetThemeFit(fit)
		a.invalidateThemeCanvases() // both canvases re-fit under the new mode
	}
	c.Text.LabelClipped(pad+330, y+4, w-pad-330-uikit.ScrollBarW, "applies under a theme that drives the courtroom layout (above)", uikit.ColTextDim)
	y += 30
	if fit == config.ThemeFitCustom {
		// Big interactive preview (window-shaped): drag to pan, scroll to zoom.
		boxW := int32(560)
		if avail := a.formW; boxW > avail {
			boxW = avail
		}
		boxH := boxW * h / winW // match the real window aspect so the crop is true
		if boxH > 340 {
			boxH, boxW = 340, 340*winW/h
		}
		if boxH < 160 {
			boxH = 160
		}
		a.drawThemeFitPreview(sdl.Rect{X: pad, Y: y, W: boxW, H: boxH})
		y += boxH + 10
		zoom := a.d.Prefs.Load().ThemeZoom()
		if next := a.sliderRow(y, uikit.ID("Zoom %"), "  Zoom %", zoom, 5, config.MinThemeZoom, config.MaxThemeZoom); next != zoom {
			a.d.Prefs.Update(func(sn *config.Settings) { sn.ThemeFitZoom = next })
			a.invalidateThemeCanvases()
		}
		y += 28
		px, py := a.d.Prefs.Load().ThemePan()
		if next := a.sliderRow(y, uikit.ID("Pan X %"), "  Pan X %", px, 1, -config.MaxThemePan, config.MaxThemePan); next != px {
			a.d.Prefs.SetThemeFitPan(next, py)
			a.invalidateThemeCanvases()
		}
		y += 28
		if next := a.sliderRow(y, uikit.ID("Pan Y %"), "  Pan Y %", py, 1, -config.MaxThemePan, config.MaxThemePan); next != py {
			a.d.Prefs.SetThemeFitPan(px, next)
			a.invalidateThemeCanvases()
		}
		y += 30
	}

	// Layout presets save the default-courtroom arrangement as window fractions; applying takes effect the same frame.
	y = a.settingsSection(y, w, "Layout profiles")
	for _, ln := range c.Text.Wrap("Save the WHOLE courtroom layout (the bottom-right toolbox's Edit chip — or "+a.actionLabel(hotkeyPalette)+" → Edit Layout — lets you drag every box) under a name and switch between arrangements — a big stage for watching, a wide log for moderating. A profile captures the box positions, their corner anchors, their rotations, which chrome you hid, and the snap-grid step, so loading one restores everything at once. Stored as window fractions, so it looks right at any window size. Profiles cover the default courtroom layout; an AO2 theme's own layout, tilts and the chrome shape are saved separately (per-theme overrides / the chrome shape picker).", a.formW-8, 0) {
		c.Text.Label(pad, y, ln, uikit.ColTextDim)
		y += 16
	}
	y += 8
	// Stage premades overlay only the stage; other boxes keep their place.
	c.Text.Label(pad, y+4, "Quick stage:", uikit.ColText)
	bx := pad + c.Text.Width("Quick stage:") + 12
	for _, pm := range []struct {
		label string
		vp    [4]float64
	}{
		{"Theater 4:3", a.theaterStageFrac(winW, h)},
		{"Wide stage", [4]float64{0, 0, 0.74, 0.66}},
		{"Compact", [4]float64{0, 0, 0.50, 0.46}},
	} {
		bw := c.Text.Width(pm.label) + 16
		if c.Widgets.Button(uikit.ID("App.drawSettingsTheme").With(pm.label), sdl.Rect{X: bx, Y: y, W: bw, H: btnH}, pm.label) {
			a.applyStagePreset(pm.vp)
			a.pushDebug("layout: stage preset applied")
		}
		bx += bw + 6
	}
	y += btnH + 8
	if c.Widgets.Button(uikit.ID("App.drawSettingsTheme/Reset to stock"), sdl.Rect{X: pad, Y: y, W: 150, H: btnH}, "Reset to stock") {
		a.applyLayoutPreset(nil)
		a.pushDebug("layout: reset to stock")
	}
	// Chrome recovery: the pieces panel refuses to hide both the toolbox and Settings so this stays reachable.
	// Drawn only while something is hidden.
	if len(a.hidden) > 0 {
		lbl := "Show all hidden UI pieces"
		if c.Widgets.Button(uikit.ID("App.drawSettingsTheme").With(lbl), sdl.Rect{X: pad + 158, Y: y, W: c.Text.Width(lbl) + 16, H: btnH}, lbl) {
			a.hidden = map[string]bool{}
			a.d.Prefs.SetHiddenPanels(nil)
			a.pushDebug("layout: all hidden UI pieces restored")
		}
	}
	y += btnH + 12

	// Save the CURRENT arrangement under a name.
	c.Text.Label(pad, y+4, "Save current as:", uikit.ColText)
	nameX := pad + c.Text.Width("Save current as:") + 10
	saveW := int32(64)
	fieldW := int32(200)
	if maxW := w - nameX - saveW - 10; fieldW > maxW {
		fieldW = maxW
	}
	if fieldW < 80 {
		fieldW = 80
	}
	a.layoutPresetName, _ = c.Fields.TextField(uikit.ID("layoutpreset"), sdl.Rect{X: nameX, Y: y, W: fieldW, H: fieldH}, a.layoutPresetName, "profile name")
	if c.Widgets.Button(uikit.ID("App.drawSettingsTheme/Save"), sdl.Rect{X: nameX + fieldW + 8, Y: y, W: saveW, H: fieldH}, "Save") {
		if name := strings.TrimSpace(a.layoutPresetName); name != "" {
			a.d.Prefs.SaveLayoutProfile(name, config.LayoutProfile{
				Classic:   a.d.Prefs.Load().ClassicLayoutOverrides(),
				Anchors:   a.d.Prefs.Load().ClassicAnchorSnapshot(),
				Hidden:    a.d.Prefs.Load().HiddenPanels(),
				GridPx:    a.d.Prefs.Load().LayoutGridSize(),
				Rotations: a.d.Prefs.Load().ClassicRotationSnapshot(), // A4: classic rotations travel with the profile
			})
			a.layoutPresetName = ""
		}
	}
	y += fieldH + 10

	// Saved profiles: load / delete each.
	if names := a.d.Prefs.Load().LayoutProfileNames(); len(names) == 0 {
		c.Text.Label(pad, y, "No saved profiles yet — arrange your layout, then Save it above.", uikit.ColTextDim)
		y += 20
	} else {
		sort.Strings(names)
		for _, name := range names {
			if c.Widgets.Button(uikit.ID("App.drawSettingsTheme/Load"), sdl.Rect{X: pad, Y: y, W: 60, H: btnH}, "Load") {
				a.applyProfile(a.d.Prefs.Load().LayoutProfile(name))
				a.pushDebug("layout: profile loaded")
			}
			if c.Widgets.Button(uikit.ID("App.drawSettingsTheme/Delete"), sdl.Rect{X: pad + 66, Y: y, W: 64, H: btnH}, "Delete") {
				a.d.Prefs.DeleteLayoutProfile(name)
			}
			c.Text.LabelClipped(pad+140, y+4, w-(pad+140)-8, name, uikit.ColText)
			y += btnH + 6
		}
	}
	y += 4

	y = a.settingsSection(y, w, "Lobby")
	// Plain lobby keeps the readable client backdrop instead of the theme's lobbybackground.
	plain := a.d.Prefs.Load().PlainLobby
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsTheme/Plain lobby — keep my readable server-list backdrop, ignore the theme's lobby image (ON by default; the courtroom still uses the theme)"), pad, y, "Plain lobby — keep my readable server-list backdrop, ignore the theme's lobby image (ON by default; the courtroom still uses the theme)", plain); next != plain {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.PlainLobby = next })
	}
	y += 28

	y = a.settingsSection(y, w, "Preview & binding")
	// Live preview of the applied chatbox skin + theme text colors.
	y = a.drawThemePreview(y)
	// Per-server theme binding: "this server always uses that theme".
	y = a.drawThemeBindRow(y, w)
	y = a.drawSettingsStageFX(y)
	return y
}

// drawSettingsStageFX: render-side stage and viewport looks (washes, motion FX, overlays, skins, frame, ambient).
func (a *App) drawSettingsStageFX(y int32) int32 {
	c := a.ctx
	pad := a.formX // rebase every pad-relative box into the content card
	w := a.formW2()
	y = a.settingsSection(y, w, "Stage & viewport effects")
	// The master off-switch overrules the rows below without rewriting them; they stay visible but muted.
	noFX := a.d.Prefs.Load().DisableEffects
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsStageFX/Disable all visual effects (OFF by default): one switch for a calm screen — stops other players' spinning / glowing / moving sprite styles, screen shake and flash, animated text, entrance slides, sprite washes and the post-processing overlays. Your settings below are remembered, just overruled while this is ticked."), pad, y, "Disable all visual effects (OFF by default): one switch for a calm screen — stops other players' spinning / glowing / moving sprite styles, screen shake and flash, animated text, entrance slides, sprite washes and the post-processing overlays. Your settings below are remembered, just overruled while this is ticked.", noFX); next != noFX {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				DisableEffects =

				next

		})

		noFX = next
		if a.activeState().room != nil { // apply to the live room immediately, like the rows below do
			a.activeState().room.ReduceMotion = a.d.Prefs.Load().ReduceMotionOn || noFX
			a.activeState().room.ScreenEffects = a.d.Prefs.Load().ScreenEffects && !noFX
			a.activeState().room.HideSpriteStyles = a.d.Prefs.Load().HideSpriteStyles || noFX
		}
	}
	y += 26
	// Mute only the rows the master overrules; the chatbox skin and stage frame are AO2 parity and decor, not effects.
	unmute := c.Draw.PushMuted(noFX)
	// Screen effects (AO2 parity, default ON): \s shake and \f flash codes plus field-based shake and realization.
	seff := a.d.Prefs.Load().ScreenEffects
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsStageFX/Enable screen effects (ON by default): screenshake (\\s) and flash (\\f) typed into messages, plus authored shake / realization. Turn off to keep your screen still."), pad, y, "Enable screen effects (ON by default): screenshake (\\s) and flash (\\f) typed into messages, plus authored shake / realization. Turn off to keep your screen still.", seff); next != seff {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.ScreenEffects = next })
		if a.activeState().room != nil {
			a.activeState().room.ScreenEffects = next // apply to the live room immediately
		}
	}
	y += 26
	// Sprite colour FX (default OFF): a local render-side wash on on-stage characters.
	rbs := a.d.Prefs.Load().RainbowSprites
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsStageFX/Rainbow character sprites (OFF by default): washes every on-stage sprite through a hue cycle — local eye-candy only, nobody else sees it, zero render cost when off"), pad, y, "Rainbow character sprites (OFF by default): washes every on-stage sprite through a hue cycle — local eye-candy only, nobody else sees it, zero render cost when off", rbs); next != rbs {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.RainbowSprites = next })
	}
	y += 26
	if rbs {
		sp := a.d.Prefs.Load().RainbowSpriteSpeed
		c.Text.Label(pad+16, y+4, "Speed:", uikit.ColTextDim)
		if next := int(c.Widgets.Slider(uikit.ID("rbspeed"), sdl.Rect{X: pad + 130, Y: y + 5, W: 170, H: 16}, int32(sp), 100)); next != sp {
			a.d.Prefs.Update(func(sn *config.Settings) { sn.RainbowSpriteSpeed = next })
			sp = next
		}
		c.Text.Label(pad+312, y+4, fmt.Sprintf("%3d%%", sp), uikit.ColAccent)
		y += 26
		vv := a.d.Prefs.Load().RainbowSpriteVividness
		c.Text.Label(pad+16, y+4, "Vividness:", uikit.ColTextDim)
		if next := int(c.Widgets.Slider(uikit.ID("rbvivid"), sdl.Rect{X: pad + 130, Y: y + 5, W: 170, H: 16}, int32(vv), 100)); next != vv {
			a.d.Prefs.Update(func(sn *config.Settings) { sn.RainbowSpriteVividness = next })
			vv = next
		}
		c.Text.Label(pad+312, y+4, fmt.Sprintf("%3d%%", vv), uikit.ColAccent)
		y += 26
		dsy := a.d.Prefs.Load().RainbowPairDesync
		if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsStageFX/Desync the pair's colour (the two characters show different hues at once)"), pad+16, y, "Desync the pair's colour (the two characters show different hues at once)", dsy); next != dsy {
			a.d.Prefs.Update(func(sn *config.Settings) { sn.RainbowPairDesync = next })
		}
		y += 26
		pch := a.d.Prefs.Load().RainbowPerChar
		if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsStageFX/Different hue per character (each on-stage character cycles to its own colour)"), pad+16, y, "Different hue per character (each on-stage character cycles to its own colour)", pch); next != pch {
			a.d.Prefs.Update(func(sn *config.Settings) { sn.RainbowPerChar = next })
		}
		y += 26
	}
	sst := a.d.Prefs.Load().SpriteSolidTint
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsStageFX/Solid colour sprite tint (OFF by default): wash sprites in one fixed colour instead of a cycle (rainbow takes priority if both are on)"), pad, y, "Solid colour sprite tint (OFF by default): wash sprites in one fixed colour instead of a cycle (rainbow takes priority if both are on)", sst); next != sst {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.SpriteSolidTint = next })
	}
	y += 26
	if sst {
		c.Text.Label(pad+16, y+4, "Tint colour:", uikit.ColTextDim)
		cur := a.d.Prefs.Load().SpriteTintColorRGB()
		sw := sdl.Rect{X: pad + 130, Y: y, W: 28, H: fieldH}
		c.Draw.Fill(sw, sdl.Color{R: uint8(cur >> 16 & 0xFF), G: uint8(cur >> 8 & 0xFF), B: uint8(cur & 0xFF), A: 255})
		c.Draw.Border(sw, uikit.ColPanelHi)
		if c.Focus.ID() != uikit.ID("spritetinthex") {
			a.spriteTintHex = fmt.Sprintf("%06x", cur) // reflect the pref when not typing
		}
		if next, _ := c.Fields.TextField(uikit.ID("spritetinthex"), sdl.Rect{X: pad + 166, Y: y, W: 100, H: fieldH}, a.spriteTintHex, "RRGGBB"); next != a.spriteTintHex {
			a.spriteTintHex = next
			if c, ok := parse.HexColor(next); ok {
				rgb := packRGB(c.R, c.G, c.B)
				a.d.Prefs.Update(func(sn *config.Settings) { sn.SpriteTintColor = rgb })
			}
		}
		y += 28
	}
	if rbs || sst { // glow applies to whichever wash is on
		glw := a.d.Prefs.Load().RainbowSpriteGlow
		if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsStageFX/Neon glow (additive): the tint adds light so sprites glow — they become translucent neon ghosts (you can see the room through them)"), pad+16, y, "Neon glow (additive): the tint adds light so sprites glow — they become translucent neon ghosts (you can see the room through them)", glw); next != glw {
			a.d.Prefs.Update(func(sn *config.Settings) { sn.RainbowSpriteGlow = next })
		}
		y += 26
	}
	// Motion FX (independent of the colour wash, OFF by default).
	wob := a.d.Prefs.Load().SpriteWobble
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsStageFX/Wobble sprites (OFF by default): a gentle, continuous sway"), pad, y, "Wobble sprites (OFF by default): a gentle, continuous sway", wob); next != wob {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.SpriteWobble = next })
	}
	y += 26
	spn := a.d.Prefs.Load().SpriteSpin
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsStageFX/Spin sprites (OFF by default): the on-stage characters rotate slowly — maximum chaos"), pad, y, "Spin sprites (OFF by default): the on-stage characters rotate slowly — maximum chaos", spn); next != spn {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.SpriteSpin = next })
	}
	y += 26
	punch := a.d.Prefs.Load().ShoutPunch
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsStageFX/Shout punch (OFF by default): a quick zoom-pop of the whole stage when an objection/shout appears"), pad, y, "Shout punch (OFF by default): a quick zoom-pop of the whole stage when an objection/shout appears", punch); next != punch {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.ShoutPunch = next })
	}
	y += 26
	// Post-processing overlays: retro looks over the whole stage, all OFF; the CRT preset leads the group.
	crt := a.d.Prefs.Load().PostCRT
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsStageFX/CRT / retro TV (OFF by default): scanlines + an RGB phosphor grille + vignette — the whole old-TV look in one toggle"), pad, y, "CRT / retro TV (OFF by default): scanlines + an RGB phosphor grille + vignette — the whole old-TV look in one toggle", crt); next != crt {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.PostCRT = next })
	}
	y += 26
	vig := a.d.Prefs.Load().PostVignette
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsStageFX/Vignette (OFF by default): darken the stage edges for a cinematic frame"), pad, y, "Vignette (OFF by default): darken the stage edges for a cinematic frame", vig); next != vig {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.PostVignette = next })
	}
	y += 26
	scan := a.d.Prefs.Load().PostScanlines
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsStageFX/Scanlines (OFF by default): faint CRT scan lines over the stage"), pad, y, "Scanlines (OFF by default): faint CRT scan lines over the stage", scan); next != scan {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.PostScanlines = next })
	}
	y += 26
	grain := a.d.Prefs.Load().PostGrain
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsStageFX/Film grain (OFF by default): subtle animated noise over the stage"), pad, y, "Film grain (OFF by default): subtle animated noise over the stage", grain); next != grain {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.PostGrain = next })
	}
	y += 26
	c.Draw.PopMuted(unmute) // the next two rows are parity/decor, not effects — keep them live
	// Per-character chatbox skins (char.ini chat=<misc>), default ON; off also stops the misc art fetches.
	ccb := a.d.Prefs.Load().CharChatbox
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsStageFX/Per-character chatbox skins (ON by default): a speaker with their own chatbox art (char.ini chat=) shows it, like AO2/webAO"), pad, y, "Per-character chatbox skins (ON by default): a speaker with their own chatbox art (char.ini chat=) shows it, like AO2/webAO", ccb); next != ccb {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				CharChatbox =

				next

		})

	}
	y += 26
	// Stage frame: a decorative viewport border, Off by default.
	c.Text.Label(pad, y+4, "Stage frame:", uikit.ColText)
	sf := a.d.Prefs.StageFrame()
	if next, changed := c.Dropdowns.Show(uikit.ID("stageframe"), sdl.Rect{X: pad + 130, Y: y, W: 170, H: fieldH}, stageFrameNames, sf); changed {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.StageFrameKind = next })
	}
	c.Text.Label(pad+312, y+4, "a decorative border on the stage — pure looks, zero cost when Off", uikit.ColTextDim)
	y += 30
	defer c.Draw.PopMuted(c.Draw.PushMuted(noFX)) // back under the master for the rest of the section
	ent := a.d.Prefs.Load().AnimateEntrances
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsStageFX/Animate entrances (OFF by default): a new speaker slides in when they take the stage"), pad, y, "Animate entrances (OFF by default): a new speaker slides in when they take the stage", ent); next != ent {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				AnimateEntrances =

				next

		})

	}
	y += 26
	dof := a.d.Prefs.Load().DepthOfField
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsStageFX/Depth of field (OFF by default): soft-focus + dim the background behind the speaker"), pad, y, "Depth of field (OFF by default): soft-focus + dim the background behind the speaker", dof); next != dof {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				DepthOfField =

				next

		})

	}
	y += 26
	// Speaker spotlight: dims non-speaker characters and the desk; the Dim slider shows only while on.
	spot := a.d.Prefs.Load().Spotlight
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsStageFX/Speaker spotlight (OFF by default): dim the other characters + the desk so the talking character pops"), pad, y, "Speaker spotlight (OFF by default): dim the other characters + the desk so the talking character pops", spot); next != spot {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.Spotlight = next })
		spot = next
	}
	y += 26
	if spot {
		lv := a.d.Prefs.Load().SpotlightLevel()
		c.Text.Label(pad+16, y+4, "Dim:", uikit.ColTextDim)
		if next := int(c.Widgets.Slider(uikit.ID("spotdim"), sdl.Rect{X: pad + 130, Y: y + 5, W: 170, H: 16}, int32(lv), 100)); next != lv {
			a.d.Prefs.SetSpotlightLevel(next)
			lv = next
		}
		c.Text.Label(pad+312, y+4, fmt.Sprintf("%3d%%", lv), uikit.ColAccent)
		y += 26
	}
	// Idle breathing (AsyncAO-only): bob and scale on static sprites; the sliders and toggles show only while on.
	brth := a.d.Prefs.Load().IdleBreath
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsStageFX/Idle breathing (OFF by default): static sprites gently bob + breathe so they feel alive — only other AsyncAO users won't see your local view, this is your viewer"), pad, y, "Idle breathing (OFF by default): static sprites gently bob + breathe so they feel alive — only other AsyncAO users won't see your local view, this is your viewer", brth); next != brth {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				IdleBreath =

				next

		})

		brth = next
	}
	y += 26
	if brth {
		amp := a.d.Prefs.Load().BreathAmp()
		c.Text.Label(pad+16, y+4, "Amount:", uikit.ColTextDim)
		if next := int(c.Widgets.Slider(uikit.ID("breathamp"), sdl.Rect{X: pad + 130, Y: y + 5, W: 170, H: 16}, int32(amp), 100)); next != amp {
			a.d.Prefs.SetBreathAmp(next)
			amp = next
		}
		c.Text.Label(pad+312, y+4, fmt.Sprintf("%3d%%", amp), uikit.ColAccent)
		y += 26
		spd := a.d.Prefs.Load().BreathSpeed()
		c.Text.Label(pad+16, y+4, "Speed:", uikit.ColTextDim)
		if next := int(c.Widgets.Slider(uikit.ID("breathspd"), sdl.Rect{X: pad + 130, Y: y + 5, W: 170, H: 16}, int32(spd), 100)); next != spd {
			a.d.Prefs.SetBreathSpeed(next)
			spd = next
		}
		c.Text.Label(pad+312, y+4, fmt.Sprintf("%3d%%", spd), uikit.ColAccent)
		y += 26
		bob := a.d.Prefs.Load().BreathBobOn()
		if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsStageFX/Vertical bob"), pad+16, y, "Vertical bob", bob); next != bob {
			a.d.Prefs.SetBreathBob(next)
		}
		scl := a.d.Prefs.Load().BreathScaleOn()
		if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsStageFX/Breathing scale"), pad+180, y, "Breathing scale", scl); next != scl {
			a.d.Prefs.SetBreathScale(next)
		}
		y += 26
	}
	// Glass-floor reflection: a flipped, faded mirror of the sprites below the floor line.
	refl := a.d.Prefs.Load().Reflection
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsStageFX/Glass-floor reflection (OFF by default): a flipped, faded mirror of the characters on the floor below them"), pad, y, "Glass-floor reflection (OFF by default): a flipped, faded mirror of the characters on the floor below them", refl); next != refl {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.Reflection = next })
		refl = next
	}
	y += 26
	if refl {
		op := a.d.Prefs.Load().ReflectStrength()
		c.Text.Label(pad+16, y+4, "Opacity:", uikit.ColTextDim)
		if next := int(c.Widgets.Slider(uikit.ID("reflop"), sdl.Rect{X: pad + 130, Y: y + 5, W: 170, H: 16}, int32(op), 100)); next != op {
			a.d.Prefs.SetReflectStrength(next)
			op = next
		}
		c.Text.Label(pad+312, y+4, fmt.Sprintf("%3d%%", op), uikit.ColAccent)
		y += 26
	}
	// Ambient weather: a cycle picker plus an Intensity slider while a weather is on.
	wk := a.d.Prefs.WeatherType()
	c.Text.Label(pad, y+4, "Weather (OFF by default):", uikit.ColTextDim)
	if c.Widgets.Button(uikit.ID("App.drawSettingsStageFX/#741"), sdl.Rect{X: pad + 210, Y: y, W: 90, H: 22}, render.WeatherName(render.Weather(wk))) {
		a.d.Prefs.SetWeatherType((wk + 1) % int(render.WeatherCount))
	}
	y += 26
	if wk != 0 {
		wi := a.d.Prefs.Load().WeatherIntensity()
		c.Text.Label(pad+16, y+4, "Intensity:", uikit.ColTextDim)
		if next := int(c.Widgets.Slider(uikit.ID("wxint"), sdl.Rect{X: pad + 130, Y: y + 5, W: 170, H: 16}, int32(wi), 100)); next != wi {
			a.d.Prefs.SetWeatherIntensity(next)
			wi = next
		}
		c.Text.Label(pad+312, y+4, fmt.Sprintf("%3d%%", wi), uikit.ColAccent)
		y += 26
	}
	return y
}

const (
	themeFitPreviewHint  = "Drag to pan · scroll to zoom"
	themeFitNoDesignText = "This theme has no courtroom_design.ini — the fit modes don't apply to it."
)

// drawThemeFitPreview draws the Custom theme fit preview; drag pans, scroll zooms, both write prefs and re-fit live.
func (a *App) drawThemeFitPreview(box sdl.Rect) {
	c := a.ctx
	dragID := uikit.ID("App.drawThemeFitPreview/drag")
	c.Draw.Fill(box, sdl.Color{R: 0, G: 0, B: 0, A: 255})
	court, ok := a.themeRects["courtroom"]
	if ok && court.W > 0 && court.H > 0 {
		base := float64(box.W) / float64(court.W) // min-fit within the box
		if by := float64(box.H) / float64(court.H); by < base {
			base = by
		}
		s := base * float64(a.d.Prefs.Load().ThemeZoom()) / 100
		artW, artH := int32(float64(court.W)*s), int32(float64(court.H)*s)
		px, py := a.d.Prefs.Load().ThemePan()
		art := sdl.Rect{
			X: box.X + (box.W-artW)/2 + int32(px)*box.W/100,
			Y: box.Y + (box.H-artH)/2 + int32(py)*box.H/100,
			W: artW, H: artH,
		}
		clipPrev := c.Draw.PushClip(box)
		if page, pok := a.themePage("courtroombackground"); pok {
			c.Draw.Texture(a.themeFrame(page), art)
		} else {
			c.Draw.Fill(art, uikit.ColPanel)
			c.Draw.Border(art, uikit.ColAccent)
			c.Text.LabelClipped(art.X+6, art.Y+6, art.W-12, "(theme ships no courtroombackground — this outline is its design area)", uikit.ColTextDim)
		}
		c.Draw.PopClip(clipPrev)
	} else {
		c.Text.LabelClipped(box.X+8, box.Y+8, box.W-16, themeFitNoDesignText, uikit.ColTextDim)
	}
	c.Draw.Border(box, uikit.ColAccent)
	// Without a design there is nothing to pan, and the hint would sit on the line above.
	if ok {
		c.Text.Label(box.X+6, box.Y+4, themeFitPreviewHint, uikit.ColTextDim)
	}

	// Wheel zooms and drag pans via the setters, then invalidate the geometry cache.
	if ticks := c.Input.WheelIn(box); ticks != 0 {
		{
			pv1 := a.d.Prefs.Load().ThemeZoom() + int(ticks)*5
			a.d.Prefs.Update(func(sn *config.Settings) {
				sn.ThemeFitZoom = pv1
			})
		}
		a.invalidateThemeCanvases()
	}
	if c.Input.Hovering(box) && c.Input.MouseDown() && !a.themeFitDrag {
		c.Input.Capture(dragID)
		a.themeFitDrag = true
		px, py := a.d.Prefs.Load().ThemePan()
		a.themeFitDragBase = [2]int{px, py}
	}
	if a.themeFitDrag {
		_, _, dx, dy, ok := c.Input.Drag(dragID)
		if !ok || !c.Input.MouseDown() {
			a.themeFitDrag = false
		} else if box.W > 0 && box.H > 0 {
			moveX := int(dx) * 100 / int(box.W)
			moveY := int(dy) * 100 / int(box.H)
			a.d.Prefs.SetThemeFitPan(a.themeFitDragBase[0]+moveX, a.themeFitDragBase[1]+moveY)
			a.invalidateThemeCanvases()
		}
	}
}

func (a *App) drawSettingsAssets(y, _ int32) int32 {
	w := a.formW2()

	y = a.settingsSection(y, w, "Asset source")
	y = a.drawAssetSourceSettings(y, w)

	y = a.settingsSection(y, w, "Cache")
	y = a.drawCacheSettings(y)

	y = a.settingsSection(y, w, "Missing sprites (missingno)")
	return a.drawMissingSpriteSettings(y)
}

var resetConfirmLayerID = uikit.ID("App.drawResetConfirm/layer")

func (a *App) openResetConfirm() {
	a.ctx.Layers.Open(resetConfirmLayerID, uikit.LayerModal, uikit.CloseOpts{Escape: true})
}

func (a *App) closeResetConfirm() {
	a.ctx.Layers.Close(resetConfirmLayerID)
}

// drawSettingsReset is the Reset tab: the factory-reset launcher, on its own to avoid misclicks.
func (a *App) drawSettingsReset(y, _ int32) int32 {
	c := a.ctx
	pad := a.formX
	w := a.formW2()
	y = a.settingsSection(y, w, "Reset")
	c.Text.Label(pad, y, "Reset the settings page, or wipe everything (favourites, logins, data, cache).", uikit.ColTextDim)
	y += 26
	// Factory reset: opens a pop-up offering settings-only or a full wipe.
	if c.Widgets.Button(uikit.ID("App.drawSettingsReset/Reset to defaults…"), sdl.Rect{X: pad, Y: y, W: 220, H: btnH}, "Reset to defaults…") {
		a.openResetConfirm()
	}
	y += 34
	return y
}

// drawResetConfirm is the factory-reset pop-up (settings-only or full wipe); it owns input while open.
func (a *App) drawResetConfirm(w, h int32) {
	c := a.ctx
	if _, closed := c.Layers.TakeClosed(resetConfirmLayerID); closed {
		a.closeResetConfirm()
		return
	}
	if !c.Layers.Begin(resetConfirmLayerID, sdl.Rect{W: w, H: h}) {
		return
	}
	defer c.Layers.End()
	c.Draw.Fill(sdl.Rect{X: 0, Y: 0, W: w, H: h}, sdl.Color{R: 0, G: 0, B: 0, A: 235})
	pw, ph := int32(620), int32(300)
	panel := sdl.Rect{X: (w - pw) / 2, Y: (h - ph) / 2, W: pw, H: ph}
	c.Draw.Fill(panel, uikit.ColPanel)
	c.Draw.Border(panel, uikit.ColAccent)
	x, y := panel.X+24, panel.Y+18
	c.Text.Heading(x, y, "Reset AsyncAO", uikit.ColText)
	y += 40

	c.Text.LabelClipped(x, y, pw-48, "Reset settings — restores the settings page to defaults (scales, volumes,", uikit.ColText)
	y += 18
	c.Text.LabelClipped(x, y, pw-48, "theme, hotkeys, colours, toggles). KEEPS favourites, wardrobes, servers &", uikit.ColTextDim)
	y += 18
	c.Text.LabelClipped(x, y, pw-48, "logins, callwords, learned formats, and your disk cache.", uikit.ColTextDim)
	y += 26
	if c.Widgets.Button(uikit.ID("App.drawResetConfirm/Reset settings (keep my data, logins & cache)"), sdl.Rect{X: x, Y: y, W: pw - 48, H: btnH}, "Reset settings (keep my data, logins & cache)") {
		a.applyFactoryReset(false)
	}
	y += 42

	c.Text.LabelClipped(x, y, pw-48, "Wipe everything — a brand-new install: ALSO erases favourites, wardrobes,", uikit.ColDanger)
	y += 18
	c.Text.LabelClipped(x, y, pw-48, "servers, logins, callwords, jukebox, notes, and the disk cache. No undo.", uikit.ColDanger)
	y += 26
	if c.Widgets.Button(uikit.ID("App.drawResetConfirm/WIPE EVERYTHING — logins, data, cache (no undo)"), sdl.Rect{X: x, Y: y, W: pw - 48, H: btnH}, "WIPE EVERYTHING — logins, data, cache (no undo)") {
		a.applyFactoryReset(true)
	}
	y += 42
	if c.Widgets.Button(uikit.ID("App.drawResetConfirm/Cancel"), sdl.Rect{X: x, Y: y, W: 120, H: btnH}, "Cancel") {
		a.closeResetConfirm()
	}
}

// applyFactoryReset resets preferences, clears the disk cache on a full wipe, then refreshes UI state and the lobby.
func (a *App) applyFactoryReset(wipeAll bool) {
	var line string
	if wipeAll {
		a.d.Prefs.ResetAll()
		a.d.Hosts.ForgetLearned()
		if a.juke != nil {
			a.juke.Clear() // the jukebox library lives in its own file — wipe it too
		}
		if a.ward.store != nil {
			a.ward.store.Clear() // so does the Wardrobe
		}
		if a.activeState().notebook != nil {
			a.activeState().notebook.Clear() // empty + stop its flush before deleting the files
		}
		disk := a.d.Disk
		a.factoryWipeRes.Start("factory reset wipe", func(context.Context) (struct{}, error) {
			_ = disk.Clear()
			_ = config.WipeWardrobeImages()
			_ = config.WipeNotebooks() // per-server case notes live in their own dir
			return struct{}{}, nil
		})
		line = "Everything wiped — fresh-install state."
	} else {
		a.d.Prefs.ResetSettings()
		line = "Settings reset to defaults."
	}
	a.applyPrefsToState()
	a.RefreshServers() // favourites/master re-merge
	a.closeResetConfirm()
	a.toast.Show(line, time.Now())
}

// applyPrefsToState re-pulls the App-cached values NewApp seeds so a reset or import applies without a restart.
func (a *App) applyPrefsToState() {
	a.seedHiddenFromPrefs() // hidden-chrome set + the A6 no-strand normalization
	a.vpPct, a.chatPct, a.boxPct, a.logPct, a.inputPct = a.d.Prefs.Load().LayoutScales()
	a.oocPct = a.d.Prefs.Load().OOCScalePct
	a.uiScalePct = a.d.Prefs.Load().UIScalePct
	a.ctx.Scale.SetUI(a.UIScale())
	a.draftRef().OOCName = a.defaultOOCName() // the active tab re-seeds; parked tabs keep theirs
	a.applyThemeAsync()
	a.applyAudioVolumes()
	if a.activeState().room != nil {
		a.applyTimingTo(a.activeState().room)
		a.activeState().room.ForceCharNames = a.d.Prefs.Load().ForceCharNames
		a.activeState().room.ReduceMotion = a.d.Prefs.Load().ReduceMotionOn
		a.activeState().room.ScreenEffects = a.d.Prefs.Load().ScreenEffects
	}
}

// drawSettingsAudio: per-channel volumes and music ducking.
func (a *App) drawSettingsAudio(y, _ int32) int32 {
	c := a.ctx
	pad := a.formX
	w := a.formW2()
	y = a.settingsSection(y, w, "Volume")
	// Volumes save per server while connected; from the lobby they set the global default for new servers.
	if a.activeState().serverName != "" {
		c.Text.Label(pad, y, "Saved for this server ("+a.activeState().serverName+") — each tab keeps its own volumes; a channel you never touch follows the global default.", uikit.ColTextDim)
		y += 22
	}
	em, emu, es, eb := a.effectiveVolumes()
	nm := a.volumeRow(y, uikit.ID("Master volume"), "Master volume", em) // scales everything; also on the Extras box
	y += 30
	nmu := a.volumeRow(y, uikit.ID("Music volume"), "Music volume", emu)
	y += 26
	ns := a.volumeRow(y, uikit.ID("SFX volume"), "SFX volume", es)
	y += 26
	nb := a.volumeRow(y, uikit.ID("Blip volume"), "Blip volume", eb)
	y += 26
	if nm != em || nmu != emu || ns != es || nb != eb {
		a.setEffectiveVolumes(nm, nmu, ns, nb) // per-server when connected, else global
	}
	// Callword ping volume is global and independent of SFX, so muting SFX never silences name-pings.
	if av := a.volumeRow(y, uikit.ID("Callword/alert volume"), "Callword/alert volume", a.d.Prefs.Load().AlertVol); av != a.d.Prefs.Load().AlertVol {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				AlertVol =

				av

		})

		a.applyAudioVolumes()
	}
	y += 32
	// Music ducking (default OFF): dip the music while a message plays.
	duck := a.d.Prefs.Load().MusicDuckingOn
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsAudio/Duck music while someone talks (lower music during a message so dialogue stays clear)"), pad, y, "Duck music while someone talks (lower music during a message so dialogue stays clear)", duck); next != duck {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				MusicDuckingOn =

				next

		})

	}
	y += 28
	// Custom /play streaming (default ON); OFF downloads no custom music, so your own plays are silent for you too.
	stream := a.d.Prefs.Load().MusicStreaming
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsAudio/Stream custom /play music (off stops fetching /play tracks — including your own, which go silent for you)"), pad, y, "Stream custom /play music (off stops fetching /play tracks — including your own, which go silent for you)", stream); next != stream {
		a.applyMusicStreaming(next) // persists + re-syncs the room + stops playback on OFF
	}
	y += 28
	// Cross-tab music continuity (default OFF): ON keeps a backgrounded tab's music audible; OFF ducks it to silence.
	across := a.d.Prefs.Load().MusicAcrossTabs
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsAudio/Keep music playing (audible) across server tabs (off = keep it playing but silent while backgrounded)"), pad, y, "Keep music playing (audible) across server tabs (off = keep it playing but silent while backgrounded)", across); next != across {
		// Both directions act at once: ON clears both silencers and re-applies volumes; OFF re-ducks (not stops).
		// See applyMusicAcrossTabs.
		a.applyMusicAcrossTabs(next)
	}
	y += 28

	y = a.settingsSection(y, w, "Blips")
	rate, onSpaces := a.d.Prefs.Load().BlipTyping()
	if v := a.sliderRow(y, uikit.ID("Blip rate (1 blip / N letters)"), "Blip rate (1 blip / N letters)", rate, 1, config.MinBlipRate, config.MaxBlipRate); v != rate {
		a.d.Prefs.SetBlipTyping(v, onSpaces)
		a.applyTimingTo(a.activeState().room) // applies from the next message
	}
	c.Text.LabelClipped(pad+300, y+4, w-pad-300-uikit.ScrollBarW, "2 = Ace Attorney style · 1 = every letter", uikit.ColTextDim)
	y += 30
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsAudio/Blip on spaces too (off = skip whitespace, like Ace Attorney)"), pad, y, "Blip on spaces too (off = skip whitespace, like Ace Attorney)", onSpaces); next != onSpaces {
		a.d.Prefs.SetBlipTyping(rate, next)
		a.applyTimingTo(a.activeState().room)
	}
	y += 28
	return y
}
