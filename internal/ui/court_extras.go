package ui

// Court extras: what the 2.6-2.8 protocol layers on top of IC chat (penalty bars, testimony/verdict splashes,
// server clocks, judge controls, modcalls, evidence, case announcements, the SD position dropdown) plus the
// hide-this-chrome panel. Cites AO2-Client courtroom.cpp / packet_distribution.cpp; the session reducer owns the
// state, this file owns pixels and sends.

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/helper/value"
	"github.com/SyntaxNyah/AsyncAO/internal/media"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	// hpBarWidthPct sizes each penalty bar as a % of viewport width.
	hpBarWidthPct = 28
	// splashWidthPct sizes the WT/CE/verdict splash as a % of viewport width.
	splashWidthPct = 80
	// badgeWidthPct sizes the looping "Testimony" recording badge.
	badgeWidthPct = 18
	// evidPopupWidthPct sizes the presented-evidence popup.
	evidPopupWidthPct = 22
	// splashStaticDuration holds a static splash (or the text fallback); animated splashes run their own length
	// (AO2-Client plays the animation once; wtce_max_time caps frames).
	splashStaticDuration = 1500 * time.Millisecond
	// evidenceShowDuration keeps the presented-evidence popup visible, approximating AOEvidenceDisplay's linger.
	evidenceShowDuration = 4 * time.Second
	// hpBarSegments is the pip count of the procedural fallback bar.
	hpBarSegments = courtroom.HPBarMax
)

// Hideable chrome ids (persisted via Prefs.HiddenPanels).
const (
	panelShouts    = "shouts"
	panelKnobs     = "knobs"
	panelEmotes    = "emotes"
	panelLog       = "log"
	panelOOC       = "ooc"
	panelHP        = "hp"
	panelTimers    = "timers"
	panelTestimony = "testimony"
	panelJudge     = "judge"
	// panelExtras is retired: the bottom-left Extras chip row it hid was deleted, its commands are Extras-menu rows.
	// The const stays because it is a persisted prefs key; seedHiddenFromPrefs reads "extras" back verbatim.
	panelExtras = "extras"
	// panelMenuBar hides the top menu strip. On a themed courtroom it is the one band above the theme's design
	// canvas,
	// so hiding it gives the canvas the whole window. menuBarHeight() reports 0 when hidden and screens offset by
	// topChromeH(). It is a mouse lifeline (mouseLifelines, courttoolbox.go); hiding the last one is refused.
	panelMenuBar = "menubar"
	// panelToolbox hides the compact hover toolbox, the bottom-right grip that reveals Edit-layout / Hide-UI
	// chips. Hideable from the dialog one of its chips opens.
	panelToolbox = "toolbox"
	// Individual right-column tabs. A hidden tab leaves the docked strip and isn't drawn even if torn out.
	panelTabMusic   = "tab.music"
	panelTabAreas   = "tab.areas"
	panelTabPlayers = "tab.players"
	panelTabNotes   = "tab.notes"
	// Players-list per-row actions. Each id hides its entry in the per-row "…" / right-click menu (rostermenu.go).
	rosterBtnPair   = "roster.pair"
	rosterBtnUID    = "roster.uid"
	rosterBtnIPID   = "roster.ipid"
	rosterBtnIgnore = "roster.ignore"
)

// hideableRosterButtons drives the "Players-list row buttons" grid in the UI popup.
var hideableRosterButtons = []struct{ id, label string }{
	{rosterBtnPair, "Pair"},
	{rosterBtnUID, "UID copy"},
	{rosterBtnIPID, "IPID copy (mods)"},
	{rosterBtnIgnore, "Ignore"},
}

// hideablePanels drives the UI popup and the editor toolbox: id, checkbox label, short toolbox chip label, draw
// order.
var hideablePanels = []struct{ id, label, short string }{
	{panelShouts, "Shout buttons (Hold It / Objection / Take That)", "Shouts"},
	{panelKnobs, "Layout knobs (View/Text/MsgBox/Log/Input)", "Knobs"},
	{panelEmotes, "Emote buttons", "Emotes"},
	{panelLog, "Right column (log/music/areas tabs, and the OOC box)", "Right column"},
	{panelTabMusic, "Music tab", "Music tab"},
	{panelTabAreas, "Areas tab", "Areas tab"},
	{panelTabPlayers, "Players tab", "Players tab"},
	{panelTabNotes, "Notes tab", "Notes tab"},
	// short is what the Hide-UI checkbox renders; label only feeds the search filter, so it carries both layouts'
	// names.
	{panelOOC, "OOC chat box / bottom OOC row / out of character", "OOC chat"},
	{panelHP, "Penalty bars", "Penalty bars"},
	{panelTimers, "Server timers", "Timers"},
	{panelTestimony, "Testimony recording badge", "Testimony"},
	{panelJudge, "Judge controls (even when granted)", "Judge"},
	{panelMenuBar, "Top menu bar (Servers / View / Window / Extras / Help)", "Menu bar"},
	{panelToolbox, "Compact toolbox (bottom-right hover chips: Edit layout / Hide UI)", "Toolbox"},
}

// ctrlSettingsSlot is the toolbar Settings button's ctrl.* key; it and panelToolbox are two of the mouse lifelines
// (setPanelHiddenGuarded / seedHiddenFromPrefs).
const ctrlSettingsSlot = "ctrl.settings"

// hideableButtons drives the "Control buttons" grid: each id is a ctrl.* key (screens.go ctrlSlot) and ticking it
// hides the button. "UI…" is absent (it opens this popup) as are the contextual buttons (Mod/CM/Group/Disconnect)
// that appear on their own.
var hideableButtons = []struct{ id, label string }{
	{"ctrl.wardrobe", "Wardrobe"},
	{"ctrl.restyle", "Restyle"},
	{"ctrl.background", "Background"},
	{"ctrl.evidence", "Evidence"},
	{"ctrl.mods", "Mods"},
	{ctrlSettingsSlot, "Settings"},
	{"ctrl.hotkeys", "Hotkeys"},
	{"ctrl.about", "About"},
	{"ctrl.login", "Login"},
	// The once-contextual buttons are hideable too. Each still self-checks (GC behind its pref); hiding wins. Mod/CM stay auto-only.
	{"ctrl.pair", "Pair"},
	{"ctrl.pos", "Pos selector"},
	{"ctrl.groupchat", "Group Chat"},
	{"ctrl.disconnect", "Disconnect (Esc still leaves)"},
	{"ctrl.randchar", "Rand char (emote grid)"},
	{"ctrl.favsfilter", "★ Favs filter (emote grid)"},
	// Individually hideable shouts (the "Shout buttons" toggle hides the whole row) and the IC bar's Pre toggle.
	{"ctrl.holdit", "Hold It! shout"},
	{"ctrl.objection", "Objection! shout"},
	{"ctrl.takethat", "Take That! shout"},
	{slotICPre, "Pre (preanim) toggle (IC bar)"},
}

// panelHidden reports whether the user hid a chrome region.
func (a *App) panelHidden(id string) bool { return a.hidden[id] }

// setPanelHidden flips one region and persists the full set.
func (a *App) setPanelHidden(id string, hide bool) {
	if hide {
		// Created on demand: this is reachable from a hotkey pressed before the map was seeded, and a nil-map write
		// panics.
		if a.hidden == nil {
			a.hidden = make(map[string]bool, 4)
		}
		a.hidden[id] = true
	} else {
		delete(a.hidden, id)
	}
	ids := make([]string, 0, len(a.hidden))
	for k := range a.hidden {
		ids = append(ids, k)
	}
	sort.Strings(ids) // stable JSON, stable diffs
	a.d.Prefs.SetHiddenPanels(ids)
}

// seedHiddenFromPrefs rebuilds the hidden-chrome map from the persisted set and enforces the no-strand rule: a
// set hiding all the mouse lifelines un-hides the toolbox and persists the correction. Interactive toggles refuse
// the second hide (setPanelHiddenGuarded); this covers wholesale writes (startup, prefs reset/import, layout
// profile).
func (a *App) seedHiddenFromPrefs() {
	a.hidden = map[string]bool{}
	for _, id := range a.d.Prefs.Load().HiddenPanels() {
		a.hidden[id] = true
	}
	// If every mouse lifeline is hidden, un-hide the toolbox, which works in both layouts (ctrlSettingsSlot draws
	// only
	// on the classic path; see mouseLifelines).
	stranded := true
	for _, l := range mouseLifelines {
		if !a.hidden[l] {
			stranded = false
			break
		}
	}
	if stranded {
		a.setPanelHidden(panelToolbox, false)
	}
	// panelExtras is retired: the row no longer exists, so a stale entry is dropped on load rather than migrated.
	if a.hidden[panelExtras] {
		a.setPanelHidden(panelExtras, false)
	}
}

// --- sounds -----------------------------------------------------------------

// playThemeSFX streams the theme-configured sound for key (from courtroom_sounds.ini / penalty.ini, with stock AO2
// fallbacks). Missing keys stay silent. Callword alerts use the built-in ping so a sparse theme can't silence
// them.
func (a *App) playThemeSFX(key string) {
	if a.activeState().room == nil {
		return
	}
	a.playThemeSFXAt(a.activeState().urls, key)
}

// playThemeSFXAt plays one of the theme's courtroom sound files using the given tab's asset URLs (the active tab's
// sound needs a room; an alert from a background-only connection does not).
func (a *App) playThemeSFXAt(urls courtroom.URLBuilder, key string) {
	if a.d.Audio == nil {
		return
	}
	if name := a.themeSounds[key]; name != "" {
		a.d.Audio.PlaySFX(urls.SFX(name), 0) // AssetType: SFX (court sound)
	}
}

// --- WTCE splashes + testimony badge -----------------------------------------

// wtceFallbackText is the no-theme banner text per splash stem.
var wtceFallbackText = map[string]string{
	"witnesstestimony": "WITNESS TESTIMONY",
	"crossexamination": "CROSS EXAMINATION",
	"notguilty":        "NOT GUILTY",
	"guilty":           "GUILTY",
}

// wtceVisual maps a WTCE packet name and variant to its splash stem and theme sound key. ok is false for the 2.9
// "end recording" marker, which only stops the testimony badge. A custom WTCE returns its own name as stem and an
// empty sfx key (its sound is the packet name's file).
func wtceVisual(name string, variant int) (stem, sfxKey string, ok bool) {
	switch name {
	case "testimony1":
		if variant == 1 {
			return "", "", false
		}
		return "witnesstestimony", "witness_testimony", true
	case "testimony2":
		return "crossexamination", "cross_examination", true
	case "judgeruling":
		if variant == 1 {
			return "guilty", "guilty", true
		}
		return "notguilty", "not_guilty", true
	default:
		return name, "", true
	}
}

// handleWTCE drives splash, badge and sfx per courtroom.cpp handle_wtce for the tab on screen.
func (a *App) handleWTCE(name string, variant int) {
	stem, sfxKey, ok := wtceVisual(name, variant)
	if !ok {
		return
	}
	a.startSplash(stem)
	if sfxKey != "" {
		a.playThemeSFX(sfxKey)
		return
	}
	if a.d.Audio != nil {
		a.d.Audio.PlaySFX(a.activeState().urls.SFX(name), 0) // AssetType: SFX (custom wtce)
	}
}

// showWTCEForTab shows a WT/CE banner for a tab not in front: a pinned tab shows it on its own screen at
// once; a hidden background tab keeps it pending and reveals it when the player returns. No sound is played.
func (a *App) showWTCEForTab(s *sessionState, behind *courtTab, onScreen bool, name string, variant int) {
	stem, _, ok := wtceVisual(name, variant)
	if !ok {
		return
	}
	if onScreen {
		scr := a.tabScreen(behind)
		scr.wtceName, scr.wtceAt = stem, a.animationNow()
		return
	}
	s.pendingWTCE = stem
}

// revealPendingEffects shows the background effects a tab kept until it came back: a WT/CE banner and a
// presented-evidence popup, each with a fresh display window.
func (a *App) revealPendingEffects(s *sessionState, scr *tabScreen) {
	if s == nil || scr == nil {
		return
	}
	if s.pendingWTCE != "" {
		scr.wtceName, scr.wtceAt = s.pendingWTCE, a.animationNow()
		s.pendingWTCE = ""
	}
	if s.pendingEvShowImg != "" {
		img := s.pendingEvShowImg
		s.pendingEvShowImg = ""
		scr.evShowImg, scr.evShowAt = img, a.animationNow()
		if a.d.Media != nil {
			a.d.Media.Get(assets.ExactKey(a.evidURLFor(s, scr, img), assets.AssetTypeMisc), media.Now, 0) // AssetType: Misc
		}
	}
}

func (a *App) startSplash(stem string) {
	a.activeScreen().wtceName, a.activeScreen().wtceAt = stem, a.animationNow()
}

// pageFrameAt maps elapsed time onto a one-shot animation's frame index; done reports completion. Static pages
// hold for splashStaticDuration.
func pageFrameAt(page *render.TexturePage, elapsed time.Duration) (idx int, done bool) {
	if !page.Animated || len(page.Frames) < 2 {
		return 0, elapsed >= splashStaticDuration
	}
	var total time.Duration
	for _, d := range page.Delays {
		total += d
	}
	if total <= 0 {
		return 0, elapsed >= splashStaticDuration
	}
	if elapsed >= total {
		return len(page.Frames) - 1, true
	}
	var acc time.Duration
	for i, d := range page.Delays {
		acc += d
		if elapsed < acc {
			return i, false
		}
	}
	return len(page.Frames) - 1, true
}

// pageFrameLoop maps elapsed time onto a looping animation's frame index.
func pageFrameLoop(page *render.TexturePage, elapsed time.Duration) int {
	if !page.Animated || len(page.Frames) < 2 {
		return 0
	}
	var total time.Duration
	for _, d := range page.Delays {
		total += d
	}
	if total <= 0 {
		return 0
	}
	elapsed %= total
	var acc time.Duration
	for i, d := range page.Delays {
		acc += d
		if elapsed < acc {
			return i
		}
	}
	return 0
}

// --- viewport overlays ---------------------------------------------------------

// timerChipLabels returns the visible server clocks' "Tn mm:ss" labels, into a reused slice and memoized per
// displayed second, so a stable clock allocates nothing in the courtroom draw.
func (a *App) timerChipLabels(now time.Time) []string {
	chips := a.timerChips[:0]
	for id := 0; id < courtroom.TimerCount; id++ {
		t := &a.activeState().sess.Timers[id]
		if !t.Visible {
			continue
		}
		secs := int(t.Remaining(now).Seconds())
		if secs < 0 {
			secs = 0
		}
		// A built label is never "", which doubles as the "not yet built" check.
		if a.timerLabels[id] == "" || a.timerLabelSecs[id] != secs {
			a.timerLabels[id] = fmt.Sprintf("T%d %02d:%02d", id+1, secs/60, secs%60)
			a.timerLabelSecs[id] = secs
		}
		chips = append(chips, a.timerLabels[id])
	}
	a.timerChips = chips // keep the grown backing for next frame's reuse
	return chips
}

// drawCourtOverlays paints the live court state over the viewport: penalty bars, server clocks, testimony badge,
// presented-evidence popup and the WT/CE/verdict splash on top. lay positions the bars at their design rects when
// the theme defines them (nil = classic corners).
func (a *App) drawCourtOverlays(vp sdl.Rect, lay *themeLayoutCache) {
	c := a.ctx
	now := time.Now()

	barH := int32(0)
	if !a.panelHidden(panelHP) {
		defR, okDef := sdl.Rect{}, false
		proR, okPro := sdl.Rect{}, false
		if lay != nil {
			defR, okDef = lay.rect("defense_bar")
			proR, okPro = lay.rect("prosecution_bar")
		}
		if okDef {
			// Themed HP bars resolve their angle from the baked layout cache (lay is non-nil here); an unrotated bar
			// reads 0.
			a.drawHPBarRect(defR, true, a.activeState().sess.HPDef, lay.angle("defense_bar"))
		} else {
			barH = a.drawHPBar(vp, true, a.activeState().sess.HPDef)
		}
		if okPro {
			a.drawHPBarRect(proR, false, a.activeState().sess.HPPro, lay.angle("prosecution_bar"))
		} else if h2 := a.drawHPBar(vp, false, a.activeState().sess.HPPro); h2 > barH {
			barH = h2
		}
	}

	// Server clocks: centered chips along the viewport top, only while the server marked them visible.
	if !a.panelHidden(panelTimers) {
		chips := a.timerChipLabels(now)
		var totalW int32
		for _, label := range chips {
			totalW += c.Text.Width(label) + 12 + 6
		}
		tx := vp.X + (vp.W-totalW)/2
		for _, label := range chips {
			w := c.Text.Width(label) + 12
			r := sdl.Rect{X: tx, Y: vp.Y + 4, W: w, H: 20}
			c.Draw.Fill(r, sdl.Color{R: 0, G: 0, B: 0, A: 185})
			c.Draw.Border(r, uikit.ColPanelHi)
			c.Text.Label(r.X+6, r.Y+3, label, uikit.ColText)
			tx += w + 6
		}
		a.drawTimerChip(vp) // #97 local alarm countdown — same visibility group as the server clocks
	}

	// Testimony recording badge under the defense bar; loops while recording (RT testimony1 starts it, testimony1#1
	// ends).
	if a.activeState().sess != nil && a.activeState().sess.Testimony && !a.panelHidden(panelTestimony) {
		by := vp.Y + 6 + barH + 4
		if page, ok := a.themePage("testimony"); ok {
			if len(page.Frames) > 1 {
				a.NoteAnimating() // the badge loops: keep frames coming through the static skip
			}
			w := vp.W * badgeWidthPct / 100
			h := w * page.H / page.W
			dst := sdl.Rect{X: vp.X + 6, Y: by, W: w, H: h}
			frame := page.Frames[pageFrameLoop(page, a.animationNow().Sub(a.activeScreen().wtceAt))]
			c.Draw.TextureRotated(frame, dst, badgeAngle(lay, "testimony"))
		} else {
			r := sdl.Rect{X: vp.X + 6, Y: by, W: c.Text.Width("● Testimony") + 12, H: 20}
			c.Draw.Fill(r, sdl.Color{R: 120, G: 0, B: 0, A: 200})
			c.Text.Label(r.X+6, r.Y+3, "● Testimony", uikit.ColText)
		}
	}

	// Presented-evidence popup (display_evidence_image): right side, gone after evidenceShowDuration.
	if a.activeScreen().evShowImg != "" {
		if a.animationNow().Sub(a.activeScreen().evShowAt) >= evidenceShowDuration {
			a.activeScreen().evShowImg = ""
		} else if page, ok := a.d.Store.Get(a.evidURL(a.activeScreen().evShowImg)); ok && len(page.Frames) > 0 {
			w := vp.W * evidPopupWidthPct / 100
			h := w * page.H / page.W
			dst := sdl.Rect{X: vp.X + vp.W - w - 8, Y: vp.Y + vp.H/4, W: w, H: h}
			c.Draw.TextureRotated(page.Frames[0], dst, badgeAngle(lay, "evidence_display"))
			c.Draw.Border(dst, uikit.ColAccent)
		}
	}

	// WT/CE/verdict splash, top-most overlay.
	if a.activeScreen().wtceName != "" {
		// Splash in flight (animated page or timed fallback banner): both step and expire on the draw clock, so the
		// static skip must not apply.
		a.NoteAnimating()
		elapsed := a.animationNow().Sub(a.activeScreen().wtceAt)
		if page, ok := a.themePage(a.activeScreen().wtceName); ok {
			idx, done := pageFrameAt(page, elapsed)
			if done {
				a.activeScreen().wtceName = ""
			} else {
				w := vp.W * splashWidthPct / 100
				h := w * page.H / page.W
				dst := sdl.Rect{X: vp.X + (vp.W-w)/2, Y: vp.Y + (vp.H-h)/2, W: w, H: h}
				c.Draw.TextureRotated(page.Frames[idx], dst, badgeAngle(lay, "wtce_splash"))
			}
		} else if elapsed >= splashStaticDuration {
			a.activeScreen().wtceName = ""
		} else {
			text := wtceFallbackText[a.activeScreen().wtceName]
			if text == "" {
				text = strings.ToUpper(a.activeScreen().wtceName)
			}
			banner := sdl.Rect{X: vp.X, Y: vp.Y + vp.H/2 - 24, W: vp.W, H: 48}
			c.Draw.Fill(banner, sdl.Color{R: 0, G: 0, B: 0, A: 210})
			c.Text.Heading(banner.X+(banner.W-c.Text.Width(text)*2)/2, banner.Y+10, text, uikit.ColAccent)
		}
	}
}

// drawHPBar draws one penalty bar at the classic corner placement and returns its height.
func (a *App) drawHPBar(vp sdl.Rect, def bool, val int) int32 {
	w := vp.W * hpBarWidthPct / 100
	x := vp.X + vp.W - w - 6 // prosecution right
	if def {
		x = vp.X + 6 // defense left
	}
	h := int32(12)
	if page, ok := a.themePage(a.hpBarStem(def, val)); ok {
		h = w * page.H / page.W
	}
	// The classic HP bar isn't a draggable control (no slotHP; it is panelHP), so its angle is nonzero only through an
	// applied LayoutProfile with a classic HP-bar rotation.
	rotKey := classicRotHPBarPro
	if def {
		rotKey = classicRotHPBarDef
	}
	a.drawHPBarRect(sdl.Rect{X: x, Y: vp.Y + 6, W: w, H: h}, def, val, a.classicSlotRotation(rotKey))
	return h
}

// hpBarStems holds the theme-art key for every penalty value ([0] = defense, [1] = prosecution) so the HP draw
// looks a key up instead of concatenating. val is 0..HPBarMax (the session clamps it). The courtroom draw calls
// hpBarStem up to 4 times per frame.
var hpBarStems = func() [2][hpBarSegments + 1]string {
	var t [2][hpBarSegments + 1]string
	for v := 0; v <= hpBarSegments; v++ {
		t[0][v] = "defensebar" + strconv.Itoa(v)
		t[1][v] = "prosecutionbar" + strconv.Itoa(v)
	}
	return t
}()

func (a *App) hpBarStem(def bool, val int) string {
	// Out of range (an odd server value): fall back to the concat, which keeps the table bounded.
	if val < 0 || val > hpBarSegments {
		if def {
			return "defensebar" + strconv.Itoa(val)
		}
		return "prosecutionbar" + strconv.Itoa(val)
	}
	if def {
		return hpBarStems[0][val]
	}
	return hpBarStems[1][val]
}

// drawHPBarRect draws one penalty bar into an exact rect: theme art (defensebar<N>/prosecutionbar<N>, the images
// set_hp_bar swaps) stretched like AO2, or a procedural pip strip.
func (a *App) drawHPBarRect(bar sdl.Rect, def bool, val int, angleDeg float64) {
	c := a.ctx
	if page, ok := a.themePage(a.hpBarStem(def, val)); ok {
		c.Draw.TextureRotated(a.themeFrame(page), bar, angleDeg)
		return
	}
	// Procedural fallback: pip strip, blue defense / red prosecution.
	c.Draw.Fill(bar, sdl.Color{R: 0, G: 0, B: 0, A: 185})
	fill := sdl.Color{R: 200, G: 40, B: 40, A: 235}
	if def {
		fill = sdl.Color{R: 50, G: 110, B: 230, A: 235}
	}
	segW := (bar.W - 2) / hpBarSegments
	for i := 0; i < val && i < hpBarSegments; i++ {
		seg := sdl.Rect{X: bar.X + 1 + int32(i)*segW, Y: bar.Y + 1, W: segW - 1, H: bar.H - 2}
		c.Draw.Fill(seg, fill)
	}
	c.Draw.Border(bar, uikit.ColPanelHi)
}

// Judge controls.

// judgeVisible mirrors show_judge_controls: the JD state wins; otherwise "are we on the judge stand"
// (get_pos_is_judge).
func (a *App) judgeVisible() bool {
	if a.panelHidden(panelJudge) {
		return false
	}
	switch a.activeState().sess.Judge {
	case courtroom.JudgeShow:
		return true
	case courtroom.JudgeHide:
		return false
	default:
		return a.mySide() == "jud"
	}
}

// drawJudgeRow renders the judge button strip and returns its height (0 when nothing drew), mirroring courtroom.cpp's
// judge handlers.
func (a *App) drawJudgeRow(x, y int32) int32 {
	c := a.ctx
	put := func(label string) bool {
		w := c.Text.Width(label) + 16
		hit := c.Widgets.Button(uikit.ID("App.drawJudgeRow").With(label), sdl.Rect{X: x, Y: y, W: w, H: btnH}, label)
		x += w + 6
		return hit
	}
	if put("Witness Testimony") {
		a.activeState().sess.SendWTCE("testimony1", 0)
	}
	if put("Cross Examination") {
		a.activeState().sess.SendWTCE("testimony2", 0)
	}
	if put("Not Guilty") {
		a.activeState().sess.SendWTCE("judgeruling", 0)
	}
	if put("Guilty") {
		a.activeState().sess.SendWTCE("judgeruling", 1)
	}
	if put("Def -") {
		a.activeState().sess.SendHP(1, a.activeState().sess.HPDef-1)
	}
	if put("Def +") {
		a.activeState().sess.SendHP(1, a.activeState().sess.HPDef+1)
	}
	if put("Pro -") {
		a.activeState().sess.SendHP(2, a.activeState().sess.HPPro-1)
	}
	if put("Pro +") {
		a.activeState().sess.SendHP(2, a.activeState().sess.HPPro+1)
	}
	return btnH + 4
}

// prewarmServer warms what this server needed last visit: the last-used character's icon and core sprites and the
// last-seen background's standard position parts, all low priority.
func (a *App) prewarmServer() {
	info := a.d.Prefs.Load().ServerWarmInfoFor(a.activeState().serverKey)
	if info.Char != "" {
		a.d.Media.Get(assets.ChainKey(a.activeState().urls.CharIcon(info.Char), assets.AssetTypeCharIcon), media.Later, 0) // AssetType: CharIcon (pre-warm)
		idle := a.activeState().urls.Emote(info.Char, "normal", courtroom.EmoteIdle)
		talk := a.activeState().urls.Emote(info.Char, "normal", courtroom.EmoteTalk)
		a.d.Media.Get(assets.ChainKey(idle, assets.AssetTypeCharSprite), media.Later, 0, a.activeState().urls.EmoteAlts(info.Char, "normal", courtroom.EmoteIdle)...) // AssetType: CharSprite (pre-warm)
		a.d.Media.Get(assets.ChainKey(talk, assets.AssetTypeCharSprite), media.Later, 0, a.activeState().urls.EmoteAlts(info.Char, "normal", courtroom.EmoteTalk)...) // AssetType: CharSprite (pre-warm)
	}
	if info.Background != "" {
		// wit/def/pro/jud cover the courtroom core (standardPositions leads with those four).
		for _, pos := range standardPositions[:4] {
			s := a.activeState().urls.PositionScenery(info.Background, pos, nil)
			a.d.Media.Get(assets.ChainKey(s.Background, assets.AssetTypeBackground), media.Later, 0, s.Alts...) // AssetType: Background (pre-warm)
		}
	}
}

// speculateEmote warms what the picked emote will need on send: idle/talk loops, the preanim and its char.ini SFX.
// Low priority, so it is shed under load.
func (a *App) speculateEmote(me string, e *courtroom.Emote) {
	idle := a.activeState().urls.Emote(me, e.Anim, courtroom.EmoteIdle)
	talk := a.activeState().urls.Emote(me, e.Anim, courtroom.EmoteTalk)
	a.d.Media.Get(assets.ChainKey(idle, assets.AssetTypeCharSprite), media.Later, 0, a.activeState().urls.EmoteAlts(me, e.Anim, courtroom.EmoteIdle)...) // AssetType: CharSprite (picked emote idle)
	a.d.Media.Get(assets.ChainKey(talk, assets.AssetTypeCharSprite), media.Later, 0, a.activeState().urls.EmoteAlts(me, e.Anim, courtroom.EmoteTalk)...) // AssetType: CharSprite (picked emote talk)
	if e.Preanim != "" && e.Preanim != "-" {
		a.d.Media.Get(assets.ChainKey(a.activeState().urls.Emote(me, e.Preanim, courtroom.EmotePreanim), assets.AssetTypeCharSprite), media.Later, 0) // AssetType: CharSprite (picked preanim)
	}
	if e.SFXName != "" && e.SFXName != "0" && e.SFXName != "1" {
		a.d.Media.Get(assets.ChainKey(a.activeState().urls.SFX(e.SFXName), assets.AssetTypeSFX), media.Later, 0) // AssetType: SFX (picked emote)
	}
}

// hasCustomShout reports whether the current character ships a custom interjection. AO2-Client shows
// ui_custom_objection only when the char folder holds custom art (courtroom.cpp set_widgets file_exists checks).
// A streaming client can't stat the folder, so char.ini is the evidence: a custom_name rename or named [Shouts]
// entries.
func (a *App) hasCustomShout() bool {
	return len(a.activeScreen().customShouts) > 0 || a.activeScreen().customName != ""
}

// customShoutLabel is the custom-shout button text: a named [Shouts] pick, the char.ini custom_name, or "Custom!".
func (a *App) customShoutLabel() string {
	if a.activeScreen().customIdx >= 0 && a.activeScreen().customIdx < len(a.activeScreen().customShouts) {
		return a.activeScreen().customShouts[a.activeScreen().customIdx].Name + "!"
	}
	if a.activeScreen().customName != "" {
		return a.activeScreen().customName + "!"
	}
	return "Custom!"
}

// --- position cycler -------------------------------------------------------------

// standardPositions is the classic AO side set used until an SD packet supplies the server's own list.
var standardPositions = []string{"wit", "def", "pro", "jud", "hld", "hlp", "jur", "sea"}

// posChoices is the server's SD list, else AO2's list for the background (courtroom.cpp:1395-1426): its positions
// with art of their own, each shown until its art is known; the standard set when none qualifies. Kept until the
// background, its design.ini or the texture store changes, as the frame must not allocate.
func (a *App) posChoices() []string {
	if a.activeState().sess != nil && len(a.activeState().sess.PosList) > 0 {
		return a.activeState().sess.PosList
	}
	if a.activeState().sess == nil || a.activeState().sess.Background == "" {
		return standardPositions
	}
	if bg := a.activeState().sess.Background; bg != a.posListBg {
		a.posListBg, a.posListDesignURL, a.posList = bg, a.activeState().urls.BackgroundDesign(bg), nil
	}
	design, _ := a.backgroundDesign(a.posListDesignURL)
	gen := a.d.Store.Generation()
	if a.posList != nil && gen == a.posListGen && design == a.posListDesign {
		return a.posList
	}
	list := make([]string, 0, len(standardPositions))
	for _, pos := range courtroom.BackgroundPositions(design) {
		base := a.activeState().urls.PositionScenery(a.posListBg, pos, design).Background
		if courtroom.PositionHasArt(pos, a.d.Store.FileOf(base), design) {
			list = append(list, pos)
		}
	}
	if len(list) == 0 {
		list = standardPositions
	}
	a.posList, a.posListGen, a.posListDesign = list, gen, design
	return list
}

// applySide sets our side and, when connected, sends the /pos OOC command. AO2-Client's pos dropdown is
// local-only (on_pos_dropdown_changed sends nothing; the side rides the next IC message), so on tsuserver-family
// servers a pick felt inert until you spoke. Sending /pos here mirrors typing it in OOC, so the move and the
// server's SP/BG echo land at once; the draft's Side still rides later IC messages. A deliberate deviation from
// AO2-Client. User-initiated only, and re-picking the current side is a no-op.
func (a *App) applySide(side string) {
	side = strings.ToLower(strings.TrimSpace(side))
	if side == "" || side == a.draftRef().Side {
		return
	}
	a.draftRef().Side = side
	if a.activeState().sess != nil {
		a.activeState().sess.SendOOC(a.oocNameOrDefault(), "/pos "+side)
	}
}

// posSelectW fits the widest standard side ("Pos" label drawn separately).
const posSelectW = 64

// colorSelectW fits the widest colour name ("Orange") in the IC selector.
const colorSelectW = 86

// Pos-dropdown thumbnail geometry: open rows show a 4:3 thumbnail of each position's background, so you can see
// the placement and which positions this background has art for.
const (
	posThumbW       = 48
	posThumbRowH    = 40
	posSelectThumbW = 96 // closed Pos control width when it carries a bg thumbnail (thumb + side code + chevron)
)

// drawPosSelect renders the side selector as a dropdown (AO2's ui_pos_dropdown) at the given height and returns
// the next x. Ctrl+P still cycles (cyclePos). With a background loaded, each open row carries a thumbnail fetched
// on demand while the list is open (one probe per position); otherwise it is a plain text dropdown.
func (a *App) drawPosSelect(x, y, h int32) int32 {
	c := a.ctx
	labelW := c.Text.Width("Pos") + 6
	// The whole Pos control (label + dropdown) is a movable, resizable, hideable "ctrl.pos" control. The row cursor
	// advances by the default width either way, so moving or hiding it never shifts the rest of the row.
	ddDefW := int32(posSelectW)
	if a.activeState().sess != nil && a.activeState().sess.Background != "" {
		// Wider control so the closed box fits the current position's thumbnail, side code and chevron.
		ddDefW = int32(posSelectThumbW)
	}
	adv := labelW + ddDefW + 6
	if a.panelHidden("ctrl.pos") {
		return x // hidden: the row compacts, exactly like ctrlSlot
	}
	r := a.slotRect("ctrl.pos", sdl.Rect{X: x, Y: y, W: labelW + ddDefW, H: h}, a.winW, a.winH)
	c.Text.Label(r.X, r.Y+(r.H-int32(c.Fonts.Base().Height()))/2, "Pos", uikit.ColTextDim)
	ddW := r.W - labelW
	if ddW < 60 {
		ddW = 60 // floor: the dropdown stays clickable however small the slot is dragged
	}
	ctrl := sdl.Rect{X: r.X + labelW, Y: r.Y, W: ddW, H: r.H}
	choices := a.posChoices()
	cur := 0
	for i, p := range choices {
		if p == a.mySide() {
			cur = i
			break
		}
	}
	bg := ""
	if a.activeState().sess != nil {
		bg = a.activeState().sess.Background
	}
	if bg == "" { // no background yet → nothing to thumbnail; plain text dropdown
		if next, changed := c.Dropdowns.Show(uikit.ID("posdd"), ctrl, choices, cur); changed {
			a.applySide(choices[next]) // also /pos the server so the move is instant, not next-message
		}
		return x + adv
	}
	if a.activeScreen().posBgKey != bg { // bg changed: drop the now-wrong thumbnails (cachedPage keys by index, not URL)
		pn := a.drawingPane()
		pn.posBgPages, pn.posBgAsk, a.activeScreen().posBgKey = nil, nil, bg
	}
	if a.activeScreen().posThumbFn == nil { // bind once: a stable fn (reads the live bg/choices), so the per-frame Pos selector never allocates a closure
		a.activeScreen().posThumbFn = a.posThumbDraw
	}
	if next, changed := c.Dropdowns.ShowThumbs(uikit.ID("posdd"), ctrl, choices, cur, posThumbRowH, posThumbW, a.activeScreen().posThumbFn); changed {
		a.applySide(choices[next]) // also /pos the server so the move is instant, not next-message
	}
	return x + adv
}

// posThumbDraw paints the i-th position's background thumbnail into tr, for both the open rows and the closed
// control's selected chip. Stored once as a.activeScreen().posThumbFn (not a per-frame closure) and reads the live bg/choices.
// Runs on the render thread, so the on-demand cachedPage / paced fetch is safe.
func (a *App) posThumbDraw(i int, tr sdl.Rect) {
	c := a.ctx
	choices := a.posChoices()
	bg := ""
	if a.activeState().sess != nil {
		bg = a.activeState().sess.Background
	}
	if i < 0 || i >= len(choices) || bg == "" {
		c.Draw.Fill(tr, sdl.Color{R: 10, G: 10, B: 14, A: 255})
		c.Draw.Border(tr, uikit.ColPanelHi)
		return
	}
	scenery := a.activeState().urls.PositionScenery(bg, choices[i], nil)
	base := scenery.Background
	pn := a.drawingPane()
	if page, ok := a.cachedPage(&pn.posBgPages, &pn.posBgGen, len(choices), i, base); ok && len(page.Frames) > 0 {
		c.Draw.Texture(page.Frames[0], tr)
	} else {
		c.Draw.Fill(tr, sdl.Color{R: 10, G: 10, B: 14, A: 255})
		a.demandAsset(&pn.posBgAsk, len(choices), i, base, assets.AssetTypeBackground, scenery.Alts...) // AssetType: Background (pos thumb)
	}
	c.Draw.Border(tr, uikit.ColPanelHi)
}

// Casing.

// sendCasingPrefs pushes the persisted SETCASE subscription on join (the tsuserver family keeps it per connection).
func (a *App) sendCasingPrefs() {
	if a.activeState().sess == nil {
		return
	}
	enabled, roles := a.d.Prefs.Load().Casing()
	if !enabled || !a.activeState().sess.Features.Has(protocol.FeatureCasingAlerts) {
		return
	}
	a.activeState().sess.SetCasingPrefs(
		roles&courtroom.CaseRoleDef != 0,
		roles&courtroom.CaseRolePro != 0,
		roles&courtroom.CaseRoleJudge != 0,
		roles&courtroom.CaseRoleJury != 0,
		roles&courtroom.CaseRoleSteno != 0,
	)
}

// Evidence.

// noteEvidencePresentedFor mirrors display_evidence_image and the "has presented evidence" IC log line for a tab's
// incoming messages carrying an evidence id (wire ids are shifted by 1; 0 = none). every tab logs the
// line; an on-screen tab shows the popup at once and a hidden tab keeps it pending until it returns.
func (a *App) noteEvidencePresentedFor(s *sessionState, behind *courtTab, onScreen bool, msg *protocol.ChatMessage) {
	if s == nil || s.sess == nil {
		return
	}
	id := msg.EvidenceID
	if id <= 0 || id > len(s.sess.Evidence) {
		return
	}
	item := s.sess.Evidence[id-1]
	img := item.Image
	// The local presenter can override the displayed image, decoupling the shown picture from the evidence id; legacy
	// clients still show the evidence's own image.
	if msg.CharID == s.sess.MyCharID && s.draftRef().EvidenceImage != "" {
		img = s.draftRef().EvidenceImage
	}
	name := msg.Showname
	if name == "" {
		name = msg.CharName
	}
	a.pushIC(s, name+" presented evidence: "+item.Name, 0, "") // system line — no speaker tint
	if !onScreen {
		s.pendingEvShowImg = img
		return
	}
	scr := a.screenForTabState(s, behind)
	scr.evShowImg, scr.evShowAt = img, a.animationNow()
	if a.d.Media != nil {
		a.d.Media.Get(assets.ExactKey(a.evidURLFor(s, scr, img), assets.AssetTypeMisc), media.Now, 0) // AssetType: Misc
	}
}

// evidURLFor resolves an evidence image name to its pixel source, honouring the tab's "stream from server" toggle:
// off (default) reads local mounts (local://), on streams from the server; no local mounts falls back to streaming.
func (a *App) evidURLFor(s *sessionState, scr *tabScreen, name string) string {
	if scr != nil && !scr.evidStream && scr.evidLocalOrigin != "" {
		return courtroom.NewURLBuilder(scr.evidLocalOrigin).Evidence(name)
	}
	if s != nil {
		return s.urls.Evidence(name)
	}
	return a.activeState().urls.Evidence(name)
}

// evidURL is evidURLFor for the active tab's screen.
func (a *App) evidURL(name string) string {
	return a.evidURLFor(a.activeState(), a.activeScreen(), name)
}

// demandEvidence paces thumbnail fetches: one exact fetch per item per retry interval while the panel is open.
func (a *App) demandEvidence(idx int, url string) {
	if len(a.activeScreen().evidAsk) != len(a.activeState().sess.Evidence) {
		a.activeScreen().evidAsk = make([]time.Time, len(a.activeState().sess.Evidence))
	}
	if idx < 0 || idx >= len(a.activeScreen().evidAsk) || time.Since(a.activeScreen().evidAsk[idx]) < charIconRetryInterval {
		return
	}
	a.activeScreen().evidAsk[idx] = time.Now()
	a.d.Media.Get(assets.ExactKey(url, assets.AssetTypeMisc), media.Later, 0) // AssetType: Misc (evidence thumbnail, exact URL)
}

// toggleEvidence flips the Evidence floating window; its button and hotkey toggle rather than only open.
func (a *App) toggleEvidence() { a.toggleFloatPanel(floatEvidence) }

// evidPanelDefW etc. size the floating Evidence window; the min keeps the grid and inspector usable.
const (
	evidPanelDefW = 560
	evidPanelDefH = 420
	evidPanelMinW = 360
	evidPanelMinH = 240

	// evidInspectorDefW/DefH size the detached inspector window; it reuses the panel's min.
	evidInspectorDefW = 340
	evidInspectorDefH = 420
)

// evidDescLineH is the pixel height of one wrapped description line in the inspector. evidDescWrapMaxLines caps
// the wrap (hard rule 4) so one runaway description can't allocate without limit.
const (
	evidDescLineH        = 18
	evidDescWrapMaxLines = 200
	evidDescMinViewH     = evidDescLineH * 2 // floor so a tiny/minimized panel still shows something scrollable
	// evidInspectorImageLineH/evidInspectorBtnRowH/evidInspectorLastBtnH mirror the Y increments of the inspector's
	// trailing block (image line, present button, edit/delete row, pin button), keeping the description viewport
	// height in sync.
	evidInspectorImageLineH = 28
	evidInspectorBtnRowH    = btnH + 6
	evidInspectorLastBtnH   = btnH
)

// Evidence icon-size slider bounds and the grid name-label band: one in-memory size scales the list icons and
// grid cells; grid names wrap to at most two centred lines.
const (
	evidIconDefault  = 40
	evidIconMin      = 32
	evidIconMax      = 96
	evidIconRowH     = 26 // the icon-size slider strip's height above the list/grid
	evidNameLineH    = 16 // one grid name-label line
	evidNameMaxLines = 2  // grid name wrap cap
	evidNameBandH    = evidNameLineH*evidNameMaxLines + 2
)

// evidDescViewH is the description viewport height: what's left between descTop and panelBottom after the fixed
// trailing block, floored at evidDescMinViewH so a tiny panel still shows a scrollable region.
func evidDescViewH(panelBottom, descTop int32) int32 {
	trailH := int32(evidInspectorImageLineH + evidInspectorBtnRowH*2 + evidInspectorLastBtnH)
	viewH := panelBottom - descTop - trailH
	if viewH < evidDescMinViewH {
		viewH = evidDescMinViewH
	}
	return viewH
}

// evidPanelRect is the Evidence window's screen rect. Its first-open default sits top-left over the stage so the
// IC input and the log stay visible while you browse. Once dragged or resized the floatWin geometry wins.
func (a *App) evidPanelRect(w, h int32) sdl.Rect {
	if r, ok := a.seedPanelFromSlot(&a.evidWin, slotPanelEvid, evidPanelDefW, evidPanelDefH, evidPanelMinW, evidPanelMinH, w, h); ok {
		return r
	}
	if !a.evidWin.placed {
		dw := value.Clamp(evidPanelDefW, evidPanelMinW, w-2*floatWinMargin)
		dh := value.Clamp(evidPanelDefH, evidPanelMinH, h-2*floatWinMargin)
		return sdl.Rect{X: floatWinMargin, Y: floatTitleH, W: dw, H: dh}
	}
	return a.evidWin.rect(evidPanelDefW, evidPanelDefH, evidPanelMinW, evidPanelMinH, w, h)
}

// drawEvidencePanel is the evidence browser/editor, a non-blocking floating window (floatWin: drag the title,
// resize the bottom-right grip) so the courtroom stays live behind it. It shows an icon list of the server's LE
// evidence and an inspector for the selection. View/edit is a toggle, and the inspector can pop out into its own
// window (evidInspectorDetached, drawEvidenceInspectorWindow).
func (a *App) drawEvidencePanel(w, h int32, pressed *bool) {
	c := a.ctx
	wasActive := a.evidWin.dragging || a.evidWin.resizing // detect the drag/resize-end frame for slot persistence
	r := a.evidPanelRect(w, h)
	c.Draw.Fill(r, uikit.ColPanel)
	c.Draw.Border(r, uikit.ColAccent)
	// Title bar / drag handle, close, "Add new", "Pop out/in" and the resize grip. The strip is clipped so a narrow
	// panel can't let a button or the heading escape the window.
	c.Draw.Fill(sdl.Rect{X: r.X, Y: r.Y, W: r.W, H: floatTitleH}, uikit.ColPanelHi)
	titleClip := c.Draw.PushClip(sdl.Rect{X: r.X, Y: r.Y, W: r.W, H: floatTitleH})
	closeB := sdl.Rect{X: r.X + r.W - 80 - pad, Y: r.Y + 3, W: 80, H: btnH}
	addB := sdl.Rect{X: closeB.X - 90, Y: r.Y + 3, W: 84, H: btnH}
	popB := sdl.Rect{X: addB.X - 86, Y: r.Y + 3, W: 80, H: btnH}
	viewB := sdl.Rect{X: popB.X - 76, Y: r.Y + 3, W: 70, H: btnH}
	// The heading takes the width left of the button column and ellipsizes (Text.Heading doesn't clip, so use the big face
	// through Text.LabelClippedFont).
	availW := viewB.X - r.X - 2*pad
	if availW < 0 {
		availW = 0
	}
	c.Text.LabelClippedFont(c.Fonts.Big(), r.X+pad, r.Y+6, availW, fmt.Sprintf("Evidence (%d)", len(a.activeState().sess.Evidence)), uikit.ColText, false)
	if c.Widgets.Button(uikit.ID("App.drawEvidencePanel/Close"), closeB, "Close") {
		a.closeFloatPanel(floatEvidence)
		c.Draw.PopClip(titleClip)
		return
	}
	if c.Widgets.Button(uikit.ID("App.drawEvidencePanel/Add new"), addB, "Add new") {
		a.startEvidenceAdd()
	}
	popLabel := "Pop out"
	if a.activeScreen().evidInspectorDetached {
		popLabel = "Pop in"
	}
	if c.Widgets.Button(uikit.ID("App.drawEvidencePanel/PopToggle"), popB, popLabel) {
		a.setEvidenceInspectorDetached(!a.activeScreen().evidInspectorDetached)
	}
	// List/grid layout toggle: a quick flip between the DRO icon list and the AO2 thumbnail grid, not persisted.
	viewLabel := "View: List"
	if a.activeScreen().evidGridView {
		viewLabel = "View: Grid"
	}
	if c.Widgets.Button(uikit.ID("App.drawEvidencePanel/ViewToggle"), viewB, viewLabel) {
		a.activeScreen().evidGridView = !a.activeScreen().evidGridView
		a.activeScreen().evidScroll = 0 // reflow: start the new layout scrolled to the top
	}
	c.Draw.PopClip(titleClip)
	a.floatWinDrag(&a.evidWin, sdl.Rect{X: r.X, Y: r.Y, W: viewB.X - r.X - 4, H: floatTitleH}, pressed)
	grip := sdl.Rect{X: r.X + r.W - floatGripSz, Y: r.Y + r.H - floatGripSz, W: floatGripSz, H: floatGripSz}
	a.floatWinResize(&a.evidWin, grip, r, evidPanelMinW, evidPanelMinH, pressed)
	a.ctx.Widgets.ResizeGrip(grip)
	if wasActive && !a.evidWin.dragging && !a.evidWin.resizing { // drag/resize just ended → remember where
		a.persistPanelSlot(slotPanelEvid, r, w, h)
	}
	contentTop := r.Y + floatTitleH + 8

	// Icon-size slider: one in-memory value scales the list icons and grid cells, mapped onto [min,max].
	if a.activeScreen().evidIconSize == 0 {
		a.activeScreen().evidIconSize = evidIconDefault
	}
	c.Text.Label(r.X+pad, contentTop+4, "Icon size:", uikit.ColTextDim)
	a.activeScreen().evidIconSize = evidIconMin + c.Widgets.Slider(uikit.ID("evidiconsize"),
		sdl.Rect{X: r.X + pad + 66, Y: contentTop + 3, W: 120, H: 16},
		a.activeScreen().evidIconSize-evidIconMin, evidIconMax-evidIconMin)
	c.Text.Label(r.X+pad+196, contentTop+4, fmt.Sprintf("%d px", a.activeScreen().evidIconSize), uikit.ColTextDim)
	contentTop += evidIconRowH

	// Evidence image source: local folders by default, one click to stream from the server. evidAsk clears so
	// thumbnails re-demand against the new source.
	streamB := sdl.Rect{X: r.X + pad, Y: contentTop + 1, W: 176, H: btnH}
	if a.activeScreen().evidStream {
		if c.Widgets.ButtonCol(uikit.ID("App.drawEvidencePanel/StreamToggle"), streamB, "Streaming from server", uikit.ColAccent, uikit.ColAccent, uikit.ColAccent, uikit.ColBackground) {
			a.activeScreen().evidStream = false
			a.activeScreen().evidAsk = nil
		}
		c.Tips.Tooltip(streamB, "Evidence images are streaming from the server. Click to switch back to your local folders.")
	} else {
		if c.Widgets.Button(uikit.ID("App.drawEvidencePanel/StreamToggle"), streamB, "Stream from server") {
			a.activeScreen().evidStream = true
			a.activeScreen().evidAsk = nil
		}
		c.Tips.Tooltip(streamB, "Evidence images come from your local folders by default. Click to stream them from the server instead.")
	}
	contentTop += btnH + 4

	// List (left); when the inspector is detached the list takes the whole panel.
	var listRect, inspRect sdl.Rect
	if a.activeScreen().evidInspectorDetached {
		listRect = sdl.Rect{X: r.X + pad, Y: contentTop, W: r.W - 2*pad, H: r.Y + r.H - contentTop - pad}
	} else {
		leftW := r.W / 2
		listRect = sdl.Rect{X: r.X + pad, Y: contentTop, W: leftW - 2*pad, H: r.Y + r.H - contentTop - pad}
		inspRect = sdl.Rect{X: r.X + leftW + pad, Y: contentTop, W: leftW - 2*pad, H: r.Y + r.H - contentTop - pad}
	}
	a.publishEvidenceContextMenu()
	if a.activeScreen().evidGridView {
		a.drawEvidenceGrid(listRect)
	} else {
		a.drawEvidenceList(listRect)
	}
	a.drawEvidenceContextMenu(uikit.ID("App.drawEvidencePanel/drawEvidenceContextMenu"))
	if a.activeScreen().evidInspectorDetached {
		return // the inspector draws in its own window (drawEvidenceInspectorWindow)
	}
	a.drawEvidenceInspector(uikit.ID("App.drawEvidencePanel/drawEvidenceInspector"), inspRect)
}

// drawEvidenceList draws the DRO-style icon list with a right-click context menu. The wheel scrolls the list
// (Input.WheelIn is single-consumer and the list doesn't overlap the inspector), and rows are clipped to the viewport.
func (a *App) drawEvidenceList(list sdl.Rect) {
	c := a.ctx
	mx, my := c.Input.Mouse()
	if a.activeScreen().evidIconSize == 0 {
		a.activeScreen().evidIconSize = evidIconDefault
	}
	icon := a.activeScreen().evidIconSize
	rowH := icon + 8
	contentH := int32(len(a.activeState().sess.Evidence)) * (rowH + 4)
	a.activeScreen().evidScroll -= c.Input.WheelIn(list) * uikit.ScrollStepPx
	track := sdl.Rect{X: list.X + list.W - uikit.ScrollBarW, Y: list.Y, W: uikit.ScrollBarW, H: list.H}
	a.activeScreen().evidScroll = c.Widgets.VScrollbar(uikit.ID("evidlist"), track, a.activeScreen().evidScroll, contentH, list.H)
	listClipPrev := c.Draw.PushClip(list)
	rowW := list.W - uikit.ScrollBarW
	for i := range a.activeState().sess.Evidence {
		item := &a.activeState().sess.Evidence[i]
		cy := list.Y + int32(i)*(rowH+4) - a.activeScreen().evidScroll
		if cy+rowH <= list.Y || cy >= list.Y+list.H {
			continue // culled: only a screenful of rows draws, not the whole list
		}
		row := sdl.Rect{X: list.X, Y: cy, W: rowW, H: rowH}
		if i == a.activeScreen().evidIdx {
			c.Draw.Fill(row, uikit.ColPanelHi)
		}
		iconR := sdl.Rect{X: row.X + 4, Y: row.Y + (rowH-icon)/2, W: icon, H: icon}
		url := a.evidURL(item.Image)
		if page, ok := a.d.Store.Get(url); ok && len(page.Frames) > 0 {
			c.Draw.Texture(page.Frames[0], iconR)
		} else {
			c.Draw.Fill(iconR, uikit.ColPanelHi)
			a.demandEvidence(i, url)
		}
		c.Draw.Border(iconR, uikit.ColPanelHi)
		c.Text.LabelClipped(row.X+icon+8, row.Y+(rowH-evidNameLineH)/2, rowW-icon-12, item.Name, uikit.ColText)
		if c.Input.Pressable(uikit.ID("App.drawEvidenceList/row").At(i), row, uikit.PressOpts{}).Clicked {
			a.requestEvidenceSelection(i)
			a.closeEvidenceContextMenu()
		}
		if c.Input.Hovering(row) && c.Input.RightClicked() {
			a.requestEvidenceSelection(i)
			a.openEvidenceContextMenu(mx, my)
		}
	}
	c.Draw.PopClip(listClipPrev)
}

// drawEvidenceGrid draws the AO2-style thumbnail grid (the grid side of the list/grid toggle), with the same
// selection, context menu and demand behaviour as the list, and the name beneath each cell.
func (a *App) drawEvidenceGrid(grid sdl.Rect) {
	c := a.ctx
	mx, my := c.Input.Mouse()
	if a.activeScreen().evidIconSize == 0 {
		a.activeScreen().evidIconSize = evidIconDefault
	}
	cell := a.activeScreen().evidIconSize + 32
	const cellGap = int32(8)
	cellW := grid.W - uikit.ScrollBarW
	if cellW < cell {
		cellW = cell // degenerate-width guard (very narrow panel)
	}
	cols := cellW / (cell + cellGap)
	if cols < 1 {
		cols = 1
	}
	rows := (int32(len(a.activeState().sess.Evidence)) + cols - 1) / cols
	contentH := rows*(cell+cellGap+evidNameBandH) - cellGap
	a.activeScreen().evidScroll -= c.Input.WheelIn(grid) * uikit.ScrollStepPx
	track := sdl.Rect{X: grid.X + grid.W - uikit.ScrollBarW, Y: grid.Y, W: uikit.ScrollBarW, H: grid.H}
	a.activeScreen().evidScroll = c.Widgets.VScrollbar(uikit.ID("evidgrid"), track, a.activeScreen().evidScroll, contentH, grid.H)
	clipPrev := c.Draw.PushClip(grid)
	for i := range a.activeState().sess.Evidence {
		item := &a.activeState().sess.Evidence[i]
		col, row := int32(i)%cols, int32(i)/cols
		cx := grid.X + col*(cell+cellGap)
		cy := grid.Y + row*(cell+cellGap+evidNameBandH) - a.activeScreen().evidScroll
		if cy+cell+evidNameBandH <= grid.Y || cy >= grid.Y+grid.H {
			continue
		}
		rc := sdl.Rect{X: cx, Y: cy, W: cell, H: cell}
		if i == a.activeScreen().evidIdx {
			c.Draw.Fill(sdl.Rect{X: rc.X - 2, Y: rc.Y - 2, W: rc.W + 4, H: rc.H + 4}, uikit.ColAccent)
		}
		url := a.evidURL(item.Image)
		if page, ok := a.d.Store.Get(url); ok && len(page.Frames) > 0 {
			c.Draw.Texture(page.Frames[0], rc)
		} else {
			c.Draw.Fill(rc, uikit.ColPanelHi)
			a.demandEvidence(i, url)
		}
		c.Draw.Border(rc, uikit.ColPanelHi)
		// Name: word-wrapped and centred beneath the cell.
		nameLines := c.Text.Wrap(item.Name, cell, evidNameMaxLines)
		ny := cy + cell + 2
		for _, line := range nameLines {
			lw := c.Text.Width(line)
			c.Text.LabelClipped(cx+(cell-lw)/2, ny, cell, line, uikit.ColTextDim)
			ny += evidNameLineH
		}
		if c.Input.Pressable(uikit.ID("App.drawEvidenceGrid/rc").At(i), rc, uikit.PressOpts{}).Clicked {
			a.requestEvidenceSelection(i)
			a.closeEvidenceContextMenu()
		}
		if c.Input.Hovering(rc) && c.Input.RightClicked() {
			a.requestEvidenceSelection(i)
			a.openEvidenceContextMenu(mx, my)
		}
	}
	c.Draw.PopClip(clipPrev)
}

func (a *App) setEvidenceInspectorDetached(detached bool) {
	a.activeScreen().evidInspectorDetached = detached
	id := floatID{layer: floatEvidInspector}
	if detached && a.floatPanelOpen(floatID{layer: floatEvidence}) {
		a.openFloatWindow(id)
		return
	}
	if !detached {
		a.closeFloatWindow(id)
	}
}

// drawEvidenceInspector draws the inspector (right column or popped-out window body) into rect. Editing is merged
// in as a toggle rather than swapping the whole panel.
func (a *App) drawEvidenceInspector(id uikit.WidgetID, rect sdl.Rect) {
	c := a.ctx
	ix, iw := rect.X, rect.W

	// Incoming-edit compare (an EE arrived for the item being edited): show Keep mine / Accept theirs.
	if a.activeScreen().evidConflict && a.activeScreen().evidEditing {
		a.drawEvidenceCompare(rect)
		return
	}

	// Edit toggle (add when evidIdx == -1, edit the selection otherwise).
	if a.activeScreen().evidEditing {
		a.drawEvidenceEditor(rect)
		return
	}

	iy := rect.Y
	if a.activeScreen().evidIdx < 0 || a.activeScreen().evidIdx >= len(a.activeState().sess.Evidence) {
		c.Text.Label(ix, iy, "Select an item.", uikit.ColTextDim)
		return
	}
	sel := &a.activeState().sess.Evidence[a.activeScreen().evidIdx]
	if a.activeScreen().evidDescScrollIdx != a.activeScreen().evidIdx { // switched item: don't carry over the old description's scroll offset
		a.activeScreen().evidDescScroll, a.activeScreen().evidDescScrollIdx = 0, a.activeScreen().evidIdx
	}
	c.Text.Label(ix, iy, sel.Name, uikit.ColAccent)
	iy += 22

	// Description viewport: a fixed-height scrollable region, with URLs rendered as clickable links like the OOC log.
	descTextW := iw - uikit.ScrollBarW - scrollBarGap
	if descTextW < 40 {
		descTextW = 40 // degenerate-width guard (very narrow panel)
	}
	viewH := evidDescViewH(rect.Y+rect.H-pad, iy)
	lines := c.Text.Wrap(sel.Description, descTextW, evidDescWrapMaxLines)
	descContentH := int32(len(lines)) * evidDescLineH
	viewport := sdl.Rect{X: ix, Y: iy, W: descTextW, H: viewH}
	a.activeScreen().evidDescScroll -= c.Input.WheelIn(viewport) * uikit.ScrollStepPx
	descTrack := sdl.Rect{X: ix + descTextW, Y: iy, W: uikit.ScrollBarW, H: viewH}
	a.activeScreen().evidDescScroll = c.Widgets.VScrollbar(uikit.ID("eviddescscroll"), descTrack, a.activeScreen().evidDescScroll, descContentH, viewH)
	clipPrev := c.Draw.PushClip(viewport)
	dy := iy - a.activeScreen().evidDescScroll
	for _, line := range lines {
		if dy+evidDescLineH >= iy && dy <= iy+viewH {
			a.drawEvidenceDescriptionLine(ix, dy, descTextW, line)
		}
		dy += evidDescLineH
	}
	c.Draw.PopClip(clipPrev)
	iy += viewH

	c.Text.LabelClipped(ix, iy, iw, "image: "+sel.Image, uikit.ColTextDim)
	iy += 24
	// Present-image override: present this picture instead of the evidence's own image.
	c.Text.Label(ix, iy, "Present image (optional):", uikit.ColTextDim)
	iy += 16
	a.draftRef().EvidenceImage, _ = c.Fields.TextField(uikit.ID("evpresentimg"), sdl.Rect{X: ix, Y: iy, W: iw, H: fieldH}, a.draftRef().EvidenceImage, "leave blank to use the evidence's image")
	iy += fieldH + 8
	presentLabel := "Present with next message"
	if a.draftRef().EvidencePresent {
		presentLabel = "Presenting — click to cancel"
	}
	if c.Widgets.Button(id.With("PresentToggle"), sdl.Rect{X: ix, Y: iy, W: iw, H: btnH}, presentLabel) {
		a.draftRef().EvidencePresent = !a.draftRef().EvidencePresent
	}
	iy += btnH + 6
	if c.Widgets.Button(id.With("Edit"), sdl.Rect{X: ix, Y: iy, W: (iw - 6) / 2, H: btnH}, "Edit") {
		a.activeScreen().evidEditing = true
		a.activeScreen().evidName, a.activeScreen().evidDesc, a.activeScreen().evidImage = sel.Name, sel.Description, sel.Image
	}
	if c.Widgets.Button(id.With("Delete"), sdl.Rect{X: ix + (iw-6)/2 + 6, Y: iy, W: (iw - 6) / 2, H: btnH}, "Delete") {
		a.activeState().sess.DeleteEvidence(a.activeScreen().evidIdx)
		a.draftRef().EvidencePresent = false
	}
	iy += btnH + 6
	// Pin to the case notebook: name + description in one quoted line.
	if c.Widgets.Button(id.With("Pin to notebook"), sdl.Rect{X: ix, Y: iy, W: iw, H: btnH}, "Pin to notebook") {
		a.pinNote("[evidence] " + sel.Name + ": " + sel.Description)
	}
}

// drawEvidenceEditor draws the inspector's edit view: name, multiline description and image fields, then
// Save/Cancel. Add when evidIdx == -1, replace otherwise.
func (a *App) drawEvidenceEditor(rect sdl.Rect) {
	c := a.ctx
	ix, iy, iw := rect.X, rect.Y, rect.W
	c.Text.Label(ix, iy+4, "Name:", uikit.ColText)
	a.activeScreen().evidName, _ = c.Fields.TextField(uikit.ID("evname"), sdl.Rect{X: ix + 60, Y: iy, W: iw - 60, H: fieldH}, a.activeScreen().evidName, "Evidence name")
	iy += fieldH + 8
	c.Text.Label(ix, iy, "Description:", uikit.ColText)
	iy += 18
	descH := rect.Y + rect.H - iy - fieldH - 10 - btnH - 8
	if descH < 60 {
		descH = 60
	}
	a.activeScreen().evidDesc = c.Fields.TextArea(uikit.ID("evdesc"), sdl.Rect{X: ix, Y: iy, W: iw, H: descH}, a.activeScreen().evidDesc, "What it proves")
	iy += descH + 8
	c.Text.Label(ix, iy+4, "Image file:", uikit.ColText)
	// One Browse button opens the merged local asset sources browser; the width goes to the image field, since asset
	// paths are long.
	const browseBtnW = 90
	imgW := iw - 60 - browseBtnW - 6
	if imgW < 60 {
		imgW = 60
	}
	a.activeScreen().evidImage, _ = c.Fields.TextField(uikit.ID("evimg"), sdl.Rect{X: ix + 60, Y: iy, W: imgW, H: fieldH}, a.activeScreen().evidImage, "knife.png (base/evidence/)")
	// The picker source follows the panel's "Stream from server" toggle: local folders, or the server's evidence/
	// index.
	browseLabel := "Browse…"
	if a.activeScreen().evidStream {
		browseLabel = "Server…"
	}
	if c.Widgets.Button(uikit.ID("App.drawEvidenceEditor/Browse"), sdl.Rect{X: ix + 60 + imgW + 6, Y: iy, W: browseBtnW, H: fieldH}, browseLabel) {
		if a.activeScreen().evidStream {
			a.openServerEvidencePicker()
		} else {
			a.openDemoBrowserFor(purposeEvidenceImage)
		}
	}
	iy += fieldH + 8
	if c.Widgets.Button(uikit.ID("App.drawEvidenceEditor/Save"), sdl.Rect{X: ix, Y: iy, W: 90, H: btnH}, "Save") {
		name, desc, img := strings.TrimSpace(a.activeScreen().evidName), strings.TrimSpace(a.activeScreen().evidDesc), strings.TrimSpace(a.activeScreen().evidImage)
		if name != "" {
			if a.activeScreen().evidIdx < 0 {
				a.activeState().sess.AddEvidence(name, desc, img)
			} else {
				a.activeState().sess.EditEvidence(a.activeScreen().evidIdx, name, desc, img)
			}
			a.activeScreen().evidEditing = false
			a.activeScreen().evidConflict = false
		}
	}
	if c.Widgets.Button(uikit.ID("App.drawEvidenceEditor/Cancel"), sdl.Rect{X: ix + 100, Y: iy, W: 90, H: btnH}, "Cancel") {
		a.activeScreen().evidEditing = false
		a.activeScreen().evidConflict = false
	}
}

var evidDiscardConfirmLayerID = uikit.ID("App.drawEvidenceDiscardConfirm/layer")

func (a *App) openEvidenceDiscardConfirm(idx int) {
	a.activeScreen().evidDiscardTarget = idx
	a.openTabLayer(evidDiscardConfirmLayerID, uikit.LayerModal, uikit.CloseOpts{Escape: true})
}

func (a *App) closeEvidenceDiscardConfirm() {
	a.closeTabLayer(evidDiscardConfirmLayerID)
	a.activeScreen().evidDiscardTarget = 0
}

// requestEvidenceSelection changes the evidence selection from the list/grid. While the editor is open it asks
// "Stop editing?" instead of discarding the unsaved work.
func (a *App) requestEvidenceSelection(idx int) {
	if a.activeScreen().evidEditing && idx != a.activeScreen().evidIdx {
		a.openEvidenceDiscardConfirm(idx)
		return
	}
	a.activeScreen().evidIdx = idx
}

// startEvidenceAdd opens a fresh "Add new" editor, asking the same confirm when an edit to an existing item is in
// progress (re-adding while adding resets the draft).
func (a *App) startEvidenceAdd() {
	if a.activeScreen().evidEditing && a.activeScreen().evidIdx != -1 {
		a.openEvidenceDiscardConfirm(-1)
		return
	}
	a.activeScreen().evidIdx = -1
	a.activeScreen().evidEditing = true
	a.activeScreen().evidConflict = false
	a.activeScreen().evidName, a.activeScreen().evidDesc, a.activeScreen().evidImage = "", "", "empty.png"
}

// drawEvidenceDiscardConfirm is the "Stop editing?" modal, drawn top-level over the courtroom like drawQuitConfirm.
func (a *App) drawEvidenceDiscardConfirm(w, h int32) {
	c := a.ctx
	if _, closed := a.takeTabLayerClosed(evidDiscardConfirmLayerID); closed {
		a.closeEvidenceDiscardConfirm()
		return
	}
	if !a.beginTabLayer(evidDiscardConfirmLayerID, sdl.Rect{W: w, H: h}) {
		return
	}
	defer c.Layers.End()
	c.Draw.Fill(sdl.Rect{X: 0, Y: 0, W: w, H: h}, sdl.Color{R: 0, G: 0, B: 0, A: 160})
	const mw, mh = 480, 180
	m := sdl.Rect{X: (w - mw) / 2, Y: (h - mh) / 2, W: mw, H: mh}
	c.Draw.Fill(m, uikit.ColPanel)
	c.Draw.Border(m, uikit.ColAccent)
	c.Text.Heading(m.X+pad, m.Y+pad, "Stop editing?", uikit.ColText)
	c.Text.Label(m.X+pad, m.Y+50, "You have an unsaved evidence edit. Switching away will discard it.", uikit.ColText)
	if c.Widgets.Button(uikit.ID("App.drawEvidenceDiscardConfirm/Discard"), sdl.Rect{X: m.X + pad, Y: m.Y + mh - btnH - pad, W: 120, H: btnH}, "Discard") {
		target := a.activeScreen().evidDiscardTarget
		a.closeEvidenceDiscardConfirm()
		a.activeScreen().evidEditing = false
		a.activeScreen().evidConflict = false
		a.activeScreen().evidIdx = target
		if a.activeScreen().evidIdx < 0 {
			a.activeScreen().evidEditing = true
			a.activeScreen().evidName, a.activeScreen().evidDesc, a.activeScreen().evidImage = "", "", "empty.png"
		}
		return
	}
	if c.Widgets.Button(uikit.ID("App.drawEvidenceDiscardConfirm/Keep editing"), sdl.Rect{X: m.X + mw - pad - 130, Y: m.Y + mh - btnH - pad, W: 130, H: btnH}, "Keep editing") {
		a.closeEvidenceDiscardConfirm()
	}
}

// drawEvidenceCompare is the incoming-edit compare view (shown while evidConflict is set): your unsaved edit beside
// the server's new values, for Keep mine or Accept theirs.
func (a *App) drawEvidenceCompare(rect sdl.Rect) {
	c := a.ctx
	ix, iy, iw := rect.X, rect.Y, rect.W
	c.Text.Label(ix, iy, "This evidence changed while you were editing.", uikit.ColAccent)
	iy += 22
	half := (iw - 12) / 2
	if half < 120 {
		half = 120
	}
	leftX, rightX := ix, ix+half+12
	c.Text.Label(leftX, iy, "Yours (unsaved):", uikit.ColText)
	c.Text.Label(rightX, iy, "Theirs (incoming):", uikit.ColText)
	iy += 20
	c.Text.LabelClipped(leftX, iy, half, a.activeScreen().evidName, uikit.ColTextDim)
	c.Text.LabelClipped(rightX, iy, half, a.activeScreen().evidIncoming.Name, uikit.ColTextDim)
	iy += evidDescLineH
	leftDesc := c.Text.Wrap(a.activeScreen().evidDesc, half, 3)
	rightDesc := c.Text.Wrap(a.activeScreen().evidIncoming.Description, half, 3)
	for i := 0; i < 3; i++ {
		l, r := "", ""
		if i < len(leftDesc) {
			l = leftDesc[i]
		}
		if i < len(rightDesc) {
			r = rightDesc[i]
		}
		c.Text.LabelClipped(leftX, iy, half, l, uikit.ColTextDim)
		c.Text.LabelClipped(rightX, iy, half, r, uikit.ColTextDim)
		iy += evidDescLineH
	}
	c.Text.LabelClipped(leftX, iy, half, "image: "+a.activeScreen().evidImage, uikit.ColTextDim)
	c.Text.LabelClipped(rightX, iy, half, "image: "+a.activeScreen().evidIncoming.Image, uikit.ColTextDim)
	iy += 28
	if c.Widgets.Button(uikit.ID("App.drawEvidenceCompare/Keep mine"), sdl.Rect{X: ix, Y: iy, W: 120, H: btnH}, "Keep mine") {
		a.activeScreen().evidConflict = false
	}
	if c.Widgets.Button(uikit.ID("App.drawEvidenceCompare/Accept theirs"), sdl.Rect{X: ix + 130, Y: iy, W: 130, H: btnH}, "Accept theirs") {
		a.activeScreen().evidConflict = false
		a.activeScreen().evidName, a.activeScreen().evidDesc, a.activeScreen().evidImage = a.activeScreen().evidIncoming.Name, a.activeScreen().evidIncoming.Description, a.activeScreen().evidIncoming.Image
	}
}

// drawEvidenceDescriptionLine draws one wrapped description line, rendering URLs as clickable links like the OOC log.
func (a *App) drawEvidenceDescriptionLine(x, y, maxW int32, line string) {
	c := a.ctx
	links := extractURLs(line, linksPerParagraphMax)
	if len(links) == 0 {
		c.Text.LabelClipped(x, y, maxW, line, uikit.ColText)
		return
	}
	cx := x
	rest := line
	for _, url := range links {
		idx := strings.Index(rest, url)
		if idx < 0 {
			break
		}
		if idx > 0 {
			seg := rest[:idx]
			c.Text.LabelClipped(cx, y, maxW-(cx-x), seg, uikit.ColText)
			cx += c.Text.Width(seg)
		}
		a.linkLabel(cx, y, maxW-(cx-x), url)
		cx += c.Text.Width(url)
		rest = rest[idx+len(url):]
	}
	if rest != "" {
		c.Text.LabelClipped(cx, y, maxW-(cx-x), rest, uikit.ColText)
	}
}

// drawEvidenceInspectorWindow draws the detached inspector in its own floating window around drawEvidenceInspector.
func (a *App) drawEvidenceInspectorWindow(w, h int32, pressed *bool) {
	c := a.ctx
	r := a.evidInspectorRect(w, h)
	c.Draw.Fill(r, uikit.ColPanel)
	c.Draw.Border(r, uikit.ColAccent)
	c.Draw.Fill(sdl.Rect{X: r.X, Y: r.Y, W: r.W, H: floatTitleH}, uikit.ColPanelHi)
	title := "Evidence inspector"
	if a.activeScreen().evidIdx >= 0 && a.activeScreen().evidIdx < len(a.activeState().sess.Evidence) {
		title = a.activeState().sess.Evidence[a.activeScreen().evidIdx].Name
	}
	c.Text.Heading(r.X+pad, r.Y+6, title, uikit.ColText)
	popB := sdl.Rect{X: r.X + r.W - 80 - pad, Y: r.Y + 3, W: 80, H: btnH}
	if c.Widgets.Button(uikit.ID("App.drawEvidenceInspectorWindow/Pop in"), popB, "Pop in") {
		a.setEvidenceInspectorDetached(false)
		return
	}
	a.floatWinDrag(&a.activeScreen().evidInspectorWin, sdl.Rect{X: r.X, Y: r.Y, W: popB.X - r.X - 4, H: floatTitleH}, pressed)
	grip := sdl.Rect{X: r.X + r.W - floatGripSz, Y: r.Y + r.H - floatGripSz, W: floatGripSz, H: floatGripSz}
	a.floatWinResize(&a.activeScreen().evidInspectorWin, grip, r, evidPanelMinW, evidPanelMinH, pressed)
	a.ctx.Widgets.ResizeGrip(grip)
	contentTop := r.Y + floatTitleH + 8
	a.drawEvidenceInspector(uikit.ID("App.drawEvidenceInspectorWindow/drawEvidenceInspector"), sdl.Rect{X: r.X + pad, Y: contentTop, W: r.W - 2*pad, H: r.Y + r.H - contentTop - pad})
}

// evidInspectorRect is the detached inspector window's rect (floatWin default size, centred until first placed).
func (a *App) evidInspectorRect(w, h int32) sdl.Rect {
	return a.activeScreen().evidInspectorWin.rect(evidInspectorDefW, evidInspectorDefH, evidPanelMinW, evidPanelMinH, w, h)
}

// evidCtxAction is a row of the evidence right-click menu.
type evidCtxAction int

const (
	evidCtxEdit evidCtxAction = iota
	evidCtxDelete
	evidCtxPresent
	evidCtxPin
)

// evidCtxMenuLabels are the menu's rows, in order.
var evidCtxMenuLabels = [...]string{
	evidCtxEdit:    "Edit",
	evidCtxDelete:  "Delete",
	evidCtxPresent: "Present",
	evidCtxPin:     "Pin to notebook",
}

const (
	evidCtxMenuW    = int32(140)
	evidCtxMenuPad  = int32(6)
	evidCtxMenuRowG = int32(2)
)

// evidenceContextMenuRect is the open right-click menu's rect, empty while it is closed.
func (a *App) evidenceContextMenuRect() sdl.Rect {
	s := a.activeScreen()
	if !a.tabLayerOpen(evidenceContextMenuLayerID) {
		return sdl.Rect{}
	}
	h := int32(len(evidCtxMenuLabels))*btnH + 2*evidCtxMenuPad
	return sdl.Rect{X: s.evidCtxX, Y: s.evidCtxY, W: evidCtxMenuW, H: h}
}

var evidenceContextMenuLayerID = uikit.ID("App.drawEvidenceContextMenu/layer")

func (a *App) openEvidenceContextMenu(x, y int32) {
	a.activeScreen().evidCtxX, a.activeScreen().evidCtxY = x, y
	a.openTabLayer(evidenceContextMenuLayerID, uikit.LayerFloating, uikit.CloseOpts{OutsidePress: true})
	if a.beginTabLayer(evidenceContextMenuLayerID, a.evidenceContextMenuRect()) {
		a.ctx.Layers.End()
	}
}

func (a *App) closeEvidenceContextMenu() {
	a.closeTabLayer(evidenceContextMenuLayerID)
}

// publishEvidenceContextMenu covers the open menu's rect before the list draws.
func (a *App) publishEvidenceContextMenu() {
	if a.beginTabLayer(evidenceContextMenuLayerID, a.evidenceContextMenuRect()) {
		a.ctx.Layers.End()
	}
}

// drawEvidenceContextMenu draws the evidence list's right-click menu at the click spot. A press outside closes it.
func (a *App) drawEvidenceContextMenu(id uikit.WidgetID) {
	c := a.ctx
	if _, closed := a.takeTabLayerClosed(evidenceContextMenuLayerID); closed {
		a.closeEvidenceContextMenu()
		return
	}
	if a.activeScreen().evidIdx < 0 || a.activeScreen().evidIdx >= len(a.activeState().sess.Evidence) {
		a.closeEvidenceContextMenu()
		return
	}
	menu := a.evidenceContextMenuRect()
	if !a.beginTabLayer(evidenceContextMenuLayerID, menu) {
		return
	}
	defer c.Layers.End()
	c.Draw.Fill(menu, uikit.ColPanel)
	c.Draw.Border(menu, uikit.ColAccent)
	y := menu.Y + evidCtxMenuPad
	for i, label := range evidCtxMenuLabels {
		if c.Widgets.Button(id.With("item").At(i), sdl.Rect{X: menu.X + evidCtxMenuPad, Y: y, W: menu.W - 2*evidCtxMenuPad, H: btnH}, label) {
			a.evidenceContextMenuAct(evidCtxAction(i))
			a.closeEvidenceContextMenu()
		}
		y += btnH + evidCtxMenuRowG
	}
}

// evidenceContextMenuAct runs one menu row on the selected evidence.
func (a *App) evidenceContextMenuAct(act evidCtxAction) {
	switch act {
	case evidCtxEdit:
		sel := &a.activeState().sess.Evidence[a.activeScreen().evidIdx]
		a.activeScreen().evidEditing = true
		a.activeScreen().evidName, a.activeScreen().evidDesc, a.activeScreen().evidImage = sel.Name, sel.Description, sel.Image
	case evidCtxDelete:
		a.activeState().sess.DeleteEvidence(a.activeScreen().evidIdx)
		a.draftRef().EvidencePresent = false
	case evidCtxPresent:
		a.draftRef().EvidencePresent = !a.draftRef().EvidencePresent
	case evidCtxPin:
		sel := &a.activeState().sess.Evidence[a.activeScreen().evidIdx]
		a.pinNote("[evidence] " + sel.Name + ": " + sel.Description)
	}
}

// Modcall panel.

const (
	modcallPanelDefW = 460
	modcallPanelDefH = 150
	modcallPanelMinW = 300
	modcallPanelMinH = 120
)

// modcallPanelRect is the Call-Mod window's screen rect. First open sits top-left (like the evidence panel) so the
// IC input and log stay clear; once placed the floatWin geometry wins.
func (a *App) modcallPanelRect(w, h int32) sdl.Rect {
	if r, ok := a.seedPanelFromSlot(&a.modcallWin, slotPanelModcall, modcallPanelDefW, modcallPanelDefH, modcallPanelMinW, modcallPanelMinH, w, h); ok {
		return r
	}
	if !a.modcallWin.placed {
		dw := value.Clamp(modcallPanelDefW, modcallPanelMinW, w-2*floatWinMargin)
		dh := value.Clamp(modcallPanelDefH, modcallPanelMinH, h-2*floatWinMargin)
		return sdl.Rect{X: floatWinMargin, Y: floatTitleH, W: dw, H: dh}
	}
	return a.modcallWin.rect(modcallPanelDefW, modcallPanelDefH, modcallPanelMinW, modcallPanelMinH, w, h)
}

// drawModcallPanel collects the reason and fires ZZ in a non-blocking floating window (floatWin), so the courtroom
// stays live behind it. Servers without modcall_reason get the bare packet (Session.CallMod handles both).
func (a *App) drawModcallPanel(w, h int32, pressed *bool) {
	c := a.ctx
	wasActive := a.modcallWin.dragging || a.modcallWin.resizing // detect the drag/resize-end frame for slot persistence
	r := a.modcallPanelRect(w, h)
	c.Draw.Fill(r, uikit.ColPanel)
	c.Draw.Border(r, uikit.ColDanger)
	c.Draw.Fill(sdl.Rect{X: r.X, Y: r.Y, W: r.W, H: floatTitleH}, uikit.ColPanelHi)
	c.Text.Heading(r.X+pad, r.Y+6, "Call a moderator", uikit.ColText)
	closeB := sdl.Rect{X: r.X + r.W - 80 - pad, Y: r.Y + 3, W: 80, H: btnH}
	if c.Widgets.Button(uikit.ID("App.drawModcallPanel/Close"), closeB, "Close") {
		a.closeFloatPanel(floatModcall)
		return
	}
	a.floatWinDrag(&a.modcallWin, sdl.Rect{X: r.X, Y: r.Y, W: closeB.X - r.X - 4, H: floatTitleH}, pressed)
	grip := sdl.Rect{X: r.X + r.W - floatGripSz, Y: r.Y + r.H - floatGripSz, W: floatGripSz, H: floatGripSz}
	a.floatWinResize(&a.modcallWin, grip, r, modcallPanelMinW, modcallPanelMinH, pressed)
	a.ctx.Widgets.ResizeGrip(grip)
	if wasActive && !a.modcallWin.dragging && !a.modcallWin.resizing { // drag/resize just ended → remember where
		a.persistPanelSlot(slotPanelModcall, r, w, h)
	}

	c.Text.Label(r.X+pad, r.Y+floatTitleH+8, "Reason (some servers make it optional):", uikit.ColText)
	a.activeScreen().modReason, _ = c.Fields.TextField(uikit.ID("modreason"), sdl.Rect{X: r.X + pad, Y: r.Y + floatTitleH + 32, W: r.W - 2*pad, H: fieldH}, a.activeScreen().modReason, "What needs attention?")
	if c.Widgets.Button(uikit.ID("App.drawModcallPanel/Call mod"), sdl.Rect{X: r.X + pad, Y: r.Y + r.H - btnH - 12, W: 110, H: btnH}, "Call mod") {
		a.sendModCall(strings.TrimSpace(a.activeScreen().modReason))
		a.closeFloatPanel(floatModcall)
	}
}

// sendModCall routes the moderator call through the active tab's tab.SendModCall, which sends the reason and logs the
// client confirmation line in the tab's OOC log.
func (a *App) sendModCall(reason string) {
	if a.activeState().sess == nil {
		return
	}
	if t, commit := a.tabForSendState(a.activeState()); t != nil {
		t.SendModCall(reason)
		commit()
	}
}
