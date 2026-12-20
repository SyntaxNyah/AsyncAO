package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/helper/value"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/scene"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// noteChatDrawn adds r to the region the chatbox drew into this frame.
func (a *App) noteChatDrawn(r sdl.Rect) {
	if a.frameChatDrawn {
		r = a.frameChat.Union(&r)
	}
	a.frameChat, a.frameChatDrawn = r, true
}

// handleChatSelect runs chatbox text selection and copy: drag selects a rune range, double-click a word, triple-click
// the whole message, a plain click clears. The animated path (msAnim) selects the whole message. Activating this clears
// the log selection so they never fight over Ctrl+C. Shared by the classic overlay and the themed chatbox. scrollY is
// the crawl-follow offset the text is drawn with (chatcrawlscroll.go); rune lookups must measure from it.
func (a *App) handleChatSelect(textRect sdl.Rect, scrollY int32, sc *scene.Scene) {
	c := a.ctx
	dragID := uikit.ID("App.handleChatSelect")
	raster := a.chatRaster()
	pressed := c.Input.MouseDown() && !a.chatSelPrevDown
	a.chatSelPrevDown = c.Input.MouseDown()
	inText := c.Input.Hovering(textRect)
	if pressed {
		if inText {
			c.Input.Capture(dragID)
			mx, my, _, _, _ := c.Input.Drag(dragID)
			a.chatSelDragging = true
			if raster != nil { // anchor the range at the pressed boundary
				a.chatSelA = raster.RuneAt(mx-textRect.X, my-textRect.Y+scrollY)
				a.chatSelB = a.chatSelA
			}
		} else {
			a.chatSelActive = false // a press elsewhere clears the highlight
		}
	}
	if a.chatSelDragging {
		mx, my, dx, dy, ok := c.Input.Drag(dragID)
		if c.Input.MouseDown() && ok {
			if raster != nil { // the held drag moves the range's head
				a.chatSelB = raster.RuneAt(mx-textRect.X, my-textRect.Y+scrollY)
			}
			if value.Abs(int(dx))+value.Abs(int(dy)) > 3 {
				if !a.chatSelActive {
					a.chatSelActive = true // moved enough → a selection, not a click
					a.logSelActive = false // …and it owns the highlight now
				}
			}
		} else if !c.Input.MouseDown() {
			a.chatSelDragging = false
			switch {
			case a.chatSelActive && raster != nil && a.chatSelA == a.chatSelB:
				a.chatSelActive = false // wobbled past the slop but landed on one boundary — not a selection
			case a.chatSelActive:
				c.Input.TakeClick() // a real drag isn't a click on whatever's under it
				c.Focus.Blur()      // unfocus so Ctrl+C copies the selection, not a still-focused field
			}
		}
	}
	// Double-click: the word under the cursor; triple-click: the whole message.
	if raster != nil && inText && (c.Input.DoubleClicked() || c.Input.TripleClicked()) && sc.MessageText != "" {
		mx, my := c.Input.Mouse()
		runes := []rune(sc.MessageText)
		if c.Input.TripleClicked() {
			a.chatSelA, a.chatSelB = 0, len(runes)
			c.Input.TakeTripleClick()
		} else {
			idx := raster.RuneAt(mx-textRect.X, my-textRect.Y+scrollY)
			a.chatSelA, a.chatSelB = uikit.WordBoundsAt(runes, idx)
			c.Input.TakeDoubleClick()
		}
		if a.chatSelB > a.chatSelA {
			a.chatSelActive = true
			a.logSelActive = false
			c.Input.TakeClick()
			c.Focus.Blur()
		}
	}
	if a.chatSelActive && sc.MessageText != "" {
		if (c.Input.CopyRequested() && c.Focus.ID() == uikit.NoWidget) || (c.Input.RightClicked() && inText) {
			_ = sdl.SetClipboardText(a.chatSelText(sc))
			a.toast.Show("Copied selection to clipboard", time.Now())
			c.Input.TakeCopy()
			if inText {
				c.Input.TakeRightClick()
			}
		}
	}
}

// chatSelText is the text the chatbox selection copies: the selected range, else the whole message.
func (a *App) chatSelText(sc *scene.Scene) string {
	if a.chatRaster() == nil {
		return sc.MessageText
	}
	runes := []rune(sc.MessageText)
	lo, hi := a.chatSelA, a.chatSelB
	if lo > hi {
		lo, hi = hi, lo
	}
	if lo < 0 {
		lo = 0
	}
	if hi > len(runes) {
		hi = len(runes)
	}
	if lo >= hi {
		return sc.MessageText
	}
	return string(runes[lo:hi])
}

// sfxAutoLabel is the SFX picker's "no override" entry: AO2's "Default" row (courtroom.cpp:5488-5493, 5680-5683).
const sfxAutoLabel = "SFX: auto"

// ensureSFXChoices rebuilds the SFX picker list when the character or its emote list changes: auto, then the
// character's distinct char.ini sounds ("0"/"1"/empty are AO silence).
func (a *App) ensureSFXChoices() {
	// Plain-field guard, not a concatenated key: building a string here every frame allocated.
	name := a.activeCharName()
	if a.activeScreen().sfxChoicesForName == name && a.activeScreen().sfxChoicesForCount == len(a.activeScreen().emotes) {
		return
	}
	a.activeScreen().sfxChoicesForName, a.activeScreen().sfxChoicesForCount = name, len(a.activeScreen().emotes)
	a.activeScreen().sfxChoices = append(a.activeScreen().sfxChoices[:0], sfxAutoLabel)
	for i := range a.activeScreen().emotes {
		s := a.activeScreen().emotes[i].SFXName
		if s == "" || s == "0" || s == "1" {
			continue
		}
		dup := false
		for _, ex := range a.activeScreen().sfxChoices {
			if ex == s {
				dup = true
				break
			}
		}
		if !dup {
			a.activeScreen().sfxChoices = append(a.activeScreen().sfxChoices, s)
		}
	}
	if a.draftRef().SFXChoice >= len(a.activeScreen().sfxChoices) {
		a.draftRef().SFXChoice = 0
	}
}

// chatMsgLines is the chatbox message's wrapped-line count: the raster's own, else an approximate re-wrap.
func (a *App) chatMsgLines(wrapW int32, sc *scene.Scene) int {
	if r := a.chatRaster(); r != nil {
		if n := r.Lines(); n > 0 {
			return n
		}
	}
	if n := len(a.ctx.Text.Wrap(sc.MessageText, wrapW, 0)); n > 0 {
		return n
	}
	return 1
}

// ensureChatRaster re-rasterizes the message when text, color, zoom, wrap width or skin presence changed. pct is the
// resolved message scale, passed in because the themed chatbox folds the theme canvas scale into it (chatboxfit.go).
// fitH > 0 is an export frame's height: plain text only, shrunk until it fits.
// The viewport's chat key remembers what was built, so a change re-rasters exactly once.
func (a *App) ensureChatRaster(sc *scene.Scene, wrapW int32, skinned bool, pct int, fitH int32) {
	st := a.stage()
	effSig := effectsSig(sc.MessageEffects)
	// staleAnimChain: an effects line built before a lazily-loaded CJK/emoji font tier landed must re-raster against
	// the new chain.
	anim := st.Animated()
	staleAnimChain := anim != nil && anim.ChainGen() != a.ctx.Fonts.Generation()
	key := render.ChatTextKey{
		Raw:        sc.MessageRaw,
		Text:       sc.MessageText,
		Color:      sc.TextColor,
		Scale:      pct,
		WrapW:      wrapW,
		Skinned:    skinned,
		MsgR:       sc.ChatSkinMsgColor.R,
		MsgG:       sc.ChatSkinMsgColor.G,
		MsgB:       sc.ChatSkinMsgColor.B,
		MsgColorOn: sc.ChatSkinMsgHas,
		DevPct:     a.ctx.Scale.TextDevPct(), // #77: a UI-scale change re-rasterizes at the new device size
		EffSig:     effSig,
		Centered:   sc.Centered,
	}
	if !staleAnimChain && st.ChatMatches(key) {
		return
	}
	if oldRaw := st.BeginChatRebuild(); oldRaw != sc.MessageRaw && fitH == 0 {
		a.chatSelActive = false // a new message — drop the stale chatbox highlight/selection
	}
	if sc.MessageText == "" {
		return
	}
	// A message with effect spans takes the per-glyph animated path; every other message keeps the MessageRaster fast
	// path.
	if fitH > 0 {
		if raster := a.fitChatRaster(sc, wrapW, fitH, pct, skinned, false); raster != nil {
			st.SetChatRaster(key, raster)
		}
		return
	}
	if len(sc.MessageEffects) == 0 {
		raster, err := renderRaster(a, sc, wrapW, skinned, pct, false)
		if err == nil {
			st.SetChatRaster(key, raster)
			return
		}
		// The per-glyph painter needs no line texture, so it still shows a message whose raster SDL refused.
		a.pushDebug("chatbox raster failed: " + err.Error() + " — drawing the message glyph by glyph")
	}
	glyphs := st.EnsureGlyphCache(glyphCacheCap)
	anim, font := renderAnimated(a, sc, wrapW, skinned, pct)
	anim.Warm(a.ctx.Ren, glyphs, font) // render all glyphs up front → 0-alloc draws
	st.SetChatAnimated(key, anim, font)
}

// chatZoomWheel: Ctrl+wheel over the chatbox zooms the chat text, shared by both chatbox flavors.
func (a *App) chatZoomWheel(box sdl.Rect) {
	a.zoomWheel(box, &a.chatPct, config.MinChatScalePercent, config.MaxChatScalePercent)
}

// volStripRowsH is the height of the volume popover's two slider rows, shared with drawLogPanel's box height.
const volStripRowsH = int32(44)

// persistChannelMute saves one channel's click-to-mute toggle. id matches drawVolumeStrip's cell ids; the SFX channel
// is session-only and not persisted.
func (a *App) persistChannelMute(id string, on bool) {
	switch id {
	case "master":
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				MasterVolMuted =

				on

		})

	case "music":
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				MusicVolMuted =

				on

		})

	case "blip":
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				BlipVolMuted =

				on

		})

	}
}

// drawVolumeStrip draws the on-screen volume row (Master + the channels + blip rate) at the top of the log panel.
func (a *App) drawVolumeStrip(r sdl.Rect) {
	c := a.ctx
	// Drive the effective (per-server when connected) volumes like the Settings and Extras sliders; the global prefs
	// are overridden by a connected server's audio profile.
	master, music, sfx, blip := a.effectiveVolumes()
	rate, onSpaces := a.d.Prefs.Load().BlipTyping()
	const cols = 5
	colW := r.W / cols
	// Two rows per column: "label NN%" (the label is the click-to-mute) over a full-width slider.
	cell := func(i int32, id, label, valText, tip string, val, lo, hi int32, mute *bool) int32 {
		x := r.X + i*colW
		labelCol := uikit.ColTextDim
		if mute != nil { // #10: the channel label is a click-to-mute toggle (red = muted)
			lbl := sdl.Rect{X: x, Y: r.Y, W: colW - 6, H: 16}
			if c.Input.Pressable(uikit.ID("App.drawVolumeStrip/lbl"), lbl, uikit.PressOpts{}).Clicked {
				*mute = !*mute
				a.applyAudioVolumes()           // the muted channel goes silent; the slider level is kept
				a.persistChannelMute(id, *mute) // survives a restart, and Connect/Disconnect (resetSessionState reseeds it)
			}
			if *mute {
				labelCol = uikit.ColDanger
				valText = "muted"
			}
			c.Tips.Tooltip(lbl, "Click to mute / unmute (the slider level is kept)")
		}
		c.Text.Label(x, r.Y+2, label, labelCol)
		c.Text.LabelClipped(x+c.Text.Width(label)+6, r.Y+2, colW-c.Text.Width(label)-12, valText, uikit.ColAccent)
		track := sdl.Rect{X: x, Y: r.Y + 22, W: colW - 8, H: 14}
		v := value.Clamp(c.Widgets.Slider(uikit.ID("volstrip:").With(id), track, val, hi), lo, hi)
		if tip != "" {
			c.Tips.Tooltip(track, tip)
		}
		return v
	}
	if nv := cell(0, "master", "Master", fmt.Sprintf("%d%%", master), "", int32(master), 0, 100, &a.activeState().masterMuted); int(nv) != master {
		a.setEffectiveVolumes(int(nv), music, sfx, blip)
	}
	if nv := cell(1, "music", "Music", fmt.Sprintf("%d%%", music), "", int32(music), 0, 100, &a.activeState().musicMuted); int(nv) != music {
		a.setEffectiveVolumes(master, int(nv), sfx, blip)
	}
	if nv := cell(2, "sfx", "SFX", fmt.Sprintf("%d%%", sfx), "", int32(sfx), 0, 100, &a.activeState().sfxMuted); int(nv) != sfx {
		a.setEffectiveVolumes(master, music, int(nv), blip)
	}
	if nv := cell(3, "blip", "Blips", fmt.Sprintf("%d%%", blip), "", int32(blip), 0, 100, &a.activeState().blipMuted); int(nv) != blip {
		a.setEffectiveVolumes(master, music, sfx, int(nv))
	}
	// Blip cadence: 1 blip per N letters; no mute.
	if nv := cell(4, "rate", "Rate", fmt.Sprintf("1/%d", rate), "Blip cadence: 1 blip every N letters (left = faster)", int32(rate), int32(config.MinBlipRate), int32(config.MaxBlipRate), nil); int(nv) != rate {
		a.d.Prefs.SetBlipTyping(int(nv), onSpaces)
		a.applyTimingTo(a.activeState().room)
	}
}

func (a *App) drawLogPanel(id uikit.WidgetID, r sdl.Rect, vp sdl.Rect) {
	c := a.ctx
	scr := a.activeScreen()
	c.Draw.Fill(r, a.partPanelOr(partLog, uikit.ColPanel)) // per-part tint: the log column can carry its own colour
	c.Draw.Border(r, uikit.ColAccent)                      // match the rest of the UI (buttons/OOC box/panels all border in the accent) — playtest: the log panel was the lone grey outline
	// A toggle at the right end drops a compact volume strip above the panel content; the tabs share the rest of the
	// row.
	const volBtnW = int32(36)
	// OOC is its own box by default, so the OOC tab is dropped; the Legacy theme or "OOC in the log tab" keeps it in
	// the strip. A hidden or torn-off active tab falls back to the IC log.
	oocAsTab := a.d.Prefs.Load().LegacyDevTheme || a.d.Prefs.Load().OOCInLogTab
	if (!oocAsTab && scr.logTab == logTabOOC) || a.tabTorn(scr.logTab) || a.tabHidden(scr.logTab) {
		scr.logTab = logTabLog
	}
	// The docked strip skips torn-off tabs and compacts the rest.
	docked, numLogTabs := a.dockedLogTabs(oocAsTab)
	tab := (r.W - volBtnW) / numLogTabs
	for i := int32(0); i < numLogTabs; i++ {
		bw := tab
		if i == numLogTabs-1 {
			bw = (r.W - volBtnW) - (numLogTabs-1)*tab // last tab takes the remainder before the Vol toggle
		}
		if c.Widgets.Button(id.With(docked[i].label).At(int(i)), sdl.Rect{X: r.X + i*tab, Y: r.Y, W: bw, H: btnH}, docked[i].label) {
			scr.logTab = docked[i].id
		}
	}
	volBtn := sdl.Rect{X: r.X + r.W - volBtnW, Y: r.Y, W: volBtnW, H: btnH}
	if c.Widgets.Button(id.With("Vol"), volBtn, "Vol") {
		scr.volStripOn = !scr.volStripOn
		{
			pv1 := scr.volStripOn
			a.d.Prefs.Update(func(sn *config.Settings) { // persist so it survives a restart
				sn.VolStripOn = pv1
			})
		}
	}
	if scr.volStripOn {
		c.Draw.Border(volBtn, uikit.ColAccent) // active cue
	}
	c.Tips.Tooltip(volBtn, "Show/hide volume sliders on screen (chat stays usable)")
	innerY := r.Y + btnH + logPanelRowGapPx
	if scr.volStripOn {
		a.drawVolumeStrip(sdl.Rect{X: r.X + logPanelInsetPx, Y: innerY, W: r.W - 2*logPanelInsetPx, H: volStripRowsH})
		innerY += volStripRowsH + logPanelRowGapPx
	}
	inner := sdl.Rect{X: r.X + logPanelInsetPx, Y: innerY, W: r.W - 2*logPanelInsetPx, H: r.Y + r.H - innerY - logPanelInsetPx}
	// Ctrl+wheel anywhere on the panel resizes the active tab's text; taking the wheel here stops the inner lists
	// double-stepping. The Music tab has its own scale (musicPct).
	scale := &a.logPct
	switch scr.logTab {
	case logTabMusic:
		scale = &a.musicPct // the Music tab tunes its own scale
	case logTabAreas:
		scale = &a.areaPct // the Areas tab tunes its own scale (the inner drawAreaList zoomWheel then no-ops via wheelTaken — no double-step)
	case logTabPlayers:
		scale = &a.playerPct // the Players tab tunes its own scale — without this case the panel handler took Ctrl+wheel into logPct and the inner drawPlayerList zoomWheel never fired (wheelTaken)
	case logTabOOC:
		scale = &a.oocPct // the OOC tab resizes OOC text, independent of the IC log
	}
	a.zoomWheel(r, scale, config.MinLogScalePercent, config.MaxLogScalePercent)
	if a.drawTabBody(id, scr.logTab, inner) {
		return
	}
	// IC log tab: search box and Copy/TXT/HTML row, then the colored scrollback. The row height follows the chrome
	// font, since textField centres its text and a taller font would spill onto the first log line.
	rowY := inner.Y
	rowH := logSearchRowH(int32(c.Fonts.Base().Height()))
	// Filter toggles the showname/pos filter sub-panel, reserved at the row's left edge.
	const filterBtnW = int32(48)
	filterBtn := sdl.Rect{X: inner.X, Y: rowY, W: filterBtnW, H: rowH}
	if c.Widgets.Button(id.With("Filter"), filterBtn, "Filter") {
		scr.logFilterOpen = !scr.logFilterOpen
	}
	if scr.logFilterOpen {
		c.Draw.Border(filterBtn, uikit.ColAccent) // active cue, matching the Vol toggle
	}
	c.Tips.Tooltip(filterBtn, "Show/hide advanced filters (only showname / position)")
	searchX := inner.X + filterBtnW + 4
	searchW := inner.W - filterBtnW - 4 - 3*logExportBtnPitch - 12
	// A layout-edited slot can be too narrow for the export buttons: give the search field the rest of the row.
	showExports := searchW >= logSearchMinW
	if !showExports {
		searchW = inner.W - (filterBtnW + 4)
	}
	scr.logSearch, _ = c.Fields.TextField(uikit.ID("logsearch"), sdl.Rect{X: searchX, Y: rowY, W: searchW, H: rowH}, scr.logSearch, "Search log...")
	if showExports {
		bx := searchX + searchW + 4
		if c.Widgets.Button(id.With("Copy"), sdl.Rect{X: bx, Y: rowY, W: logExportBtnW, H: rowH}, "Copy") {
			a.copyICLog()
		}
		if c.Widgets.Button(id.With("TXT"), sdl.Rect{X: bx + logExportBtnPitch, Y: rowY, W: logExportBtnW, H: rowH}, "TXT") {
			a.exportICLog(false)
		}
		if c.Widgets.Button(id.With("HTML"), sdl.Rect{X: bx + 2*logExportBtnPitch, Y: rowY, W: logExportBtnW, H: rowH}, "HTML") {
			a.exportICLog(true)
		}
	}
	listY := rowY + rowH + logSearchRowGap
	// Advanced filters: showname and position fields, inclusive, stacked on the text search.
	if scr.logFilterOpen {
		frH := rowH
		half := (inner.W - 4) / 2
		scr.logFilterShowname, _ = c.Fields.TextField(uikit.ID("logfilter_showname"), sdl.Rect{X: inner.X, Y: listY, W: half, H: frH}, scr.logFilterShowname, "Showname…")
		scr.logFilterPos, _ = c.Fields.TextField(uikit.ID("logfilter_pos"), sdl.Rect{X: inner.X + half + 4, Y: listY, W: inner.W - half - 4, H: frH}, scr.logFilterPos, "Pos (e.g. wit)…")
		// Colour filter: narrows to entries using the picked colour (message-level or inline span); "Any color" is off.
		scr.logFilterColor, _ = c.Dropdowns.Show(uikit.ID("logfilter_color"), sdl.Rect{X: inner.X, Y: listY + frH + logSearchRowGap, W: inner.W, H: frH}, logColorFilterChoices, scr.logFilterColor)
		listY += 2*frH + 2*logSearchRowGap
	}
	// false: the classic docked Log tab sits outside any theme design canvas.
	a.drawICLogList(sdl.Rect{X: inner.X, Y: listY, W: inner.W, H: inner.H - (listY - inner.Y)}, false)
}

const (
	// logPanelInsetPx is the body inset inside the panel's accent border. The classic path insets before calling the
	// list drawers, which carry no padding of their own; the themed path uses themedLogInsetPx.
	logPanelInsetPx = int32(4)
	// logPanelRowGapPx is the vertical gap between the log panel's stacked rows.
	logPanelRowGapPx = int32(4)
	// logSearchRowMinH is the search/export row's minimum height.
	logSearchRowMinH = int32(24)
	// logSearchRowPadV is the vertical padding around the chrome font in the search field.
	logSearchRowPadV = int32(8)
	// logSearchRowGap separates the row from the log list below it.
	logSearchRowGap = int32(4)
	// logSearchMinW is the narrowest useful search field; below it the export buttons yield the row.
	logSearchMinW = int32(60)
	// logExportBtnW/Pitch are the Copy/TXT/HTML button width and spacing.
	logExportBtnW     = int32(50)
	logExportBtnPitch = int32(52)
)

// icBarUnderStage places the IC input bar directly under the stage and the control-button block fH plus a gap below it.
func icBarUnderStage(vp sdl.Rect, fH int32) (icBarTop, defY int32) {
	icBarTop = vp.Y + vp.H + pad
	defY = icBarTop + fH + 8 // gap below the input row
	return
}

func (a *App) drawICControls(w, h int32, vp sdl.Rect) {
	c := a.ctx
	// The IC input bar sits directly under the stage (the classic AO spot); controls, judge strip and emote grid follow
	// below.
	fH := a.inputFieldH()
	icBarTop, defY := icBarUnderStage(vp, fH) // IC bar under the stage; control block below it

	// Control block ("controls" slot): both button rows move together; its width drives the wrap edge and its height is
	// content-driven. Un-edited, every rect and wrap edge matches the classic layout.
	ctrlOv, ctrlEdited := a.classicOv[slotControls]
	var ctrlRect sdl.Rect
	if ctrlEdited {
		ctrlRect = a.anchoredRect(slotControls, ctrlOv, w, h) // window pin honoured
	}
	clusterX, y, dy, clusterRight := controlsBlockOrigin(ctrlRect, ctrlEdited, w, defY)

	// Row 1: shouts, pairing and the layout knobs. Shouts arm the draft's ICShout; nothing is returned to a send.
	a.drawICShoutRow(clusterX, y, w, h)

	// Row 2: utility buttons, wrapping as needed. Each variant returns the row bottom y2 and done=true if Disconnect
	// fired.
	y2 := y + btnH + 4
	var done bool
	if a.d.Prefs.Load().LegacyDevTheme {
		y2, done = a.drawICUtilityRowLegacy(clusterX, y2, clusterRight, w, h)
	} else {
		y2, done = a.drawICUtilityRowGrouped(clusterX, y2, clusterRight, w, h)
	}
	if done {
		return // Disconnect requested — skip the rest of this frame (was an inline return)
	}

	// Register the block for the layout editor: the grab box spans the live content width, def the default width.
	if a.classicEdit {
		a.regSlot(slotControls,
			sdl.Rect{X: clusterX, Y: y, W: clusterRight - clusterX, H: y2 + btnH - y},
			sdl.Rect{X: pad, Y: defY, W: w - 2*pad, H: y2 - dy + btnH - defY})
	}

	// Judge strip and emote grid anchor to the control block's unmoved bottom (y2 - dy); the IC bar anchors to icBarTop
	// independently, so the judge strip never pushes it.
	postY := y2 - dy + btnH + 6
	if a.judgeVisible() {
		postY += a.drawJudgeRow(pad, postY)
	}

	// IC input row (height follows the Box knob), led by the AO2 text color selector. The showname box overrides the
	// Settings showname for the session. Every element below is its own movable slot; the bar is only the default row
	// geometry.
	icBar := sdl.Rect{X: pad, Y: icBarTop, W: vp.W, H: fH}
	rowY := icBar.Y
	// Colour swatch + dropdown (movable slot): also the extended AsyncAO colours and the fun-colour modes.
	// icColorSelected and applyICColorPick are shared with the themed row so the layouts can't drift.
	colorBox := a.slotRect(slotICColor, sdl.Rect{X: icBar.X, Y: rowY, W: 32 + colorSelectW, H: fH}, w, h)
	a.drawICColorStrip(colorBox) // swatch + colour dropdown (rect by value — alloc-free)
	// The rest of the IC bar is one sequential cursor chain in drawICInputRow, flowing from the default positions so
	// freeing one slot never cascades. Enter is the only sender: shouts arm (courtroom.cpp:6048-6127), sendIC reads
	// the draft's armed shout.
	//
	// Sending is also gated on the notice box: layers block the mouse, not Enter, so the field still takes the keystroke.
	if a.drawICInputRow(icBar, rowY, w, h, fH) && !a.ctx.Layers.IsOpen(serverNoticeLayerID) {
		a.sendIC()
	}

	// Emote row slot; slotRect stays inside the hidden guard so the editor registers no handle for an undrawn grid.
	emoteY := postY // #8: the emote grid follows the control block + judge strip, below the IC bar
	if !a.panelHidden(panelEmotes) {
		emoteDef := sdl.Rect{X: pad, Y: emoteY, W: w - 2*pad, H: h - emoteY - 30}
		a.drawEmoteRow(a.slotRect(slotEmotes, emoteDef, w, h), vp)
	}
	a.drawSpritePreviewFallback(false)

	// OOC row at the bottom: a full-width OOC input (no name box), shown when OOC is a tab, as a second always-visible
	// input.
	oocY := h - fH - 4
	// Also the fallback when the right column is hidden, since the OOC box lives in that column; only an explicit "hide
	// OOC chat" may leave no OOC input.
	oocBoxUnreachable := a.panelHidden(panelLog)
	if !a.panelHidden(panelOOC) && (a.d.Prefs.Load().LegacyDevTheme || a.d.Prefs.Load().OOCInLogTab || oocBoxUnreachable) {
		// The bottom OOC bar is its own movable slot ("oocbar"), registered only while it draws.
		oocBarDef := sdl.Rect{X: pad, Y: oocY, W: w - 3*pad, H: fH}
		oocBar := a.slotRect(slotOOCBar, oocBarDef, w, h)
		oocRowY := oocBar.Y
		if oocBar.H > fH {
			oocRowY = oocBar.Y + (oocBar.H-fH)/2
		}
		oocPrimary, oocEmoji := a.ctx.Fonts.ICFields(a.draftRef().OOC) // #M5: emoji/unicode in the OOC bar too
		var sendOOC bool
		field := sdl.Rect{X: oocBar.X, Y: oocRowY, W: oocBar.W, H: fH}
		a.draftRef().OOC, sendOOC = c.Fields.TextFieldEmoji(oocFieldID, field, a.draftRef().OOC, "OOC chat…  (set your OOC name in the OOC tab)", oocPrimary, oocEmoji)
		if sendOOC {
			a.submitOOC() // shared OOC send: uses your OOC name (or the server default) + clears
		}
		a.recallOOC() // Up/Down recall recently-sent OOC lines when the bar is focused
		a.noteOOCField(oocFieldID, field)
		if c.Input.Ctrl() {
			if ticks := c.Input.WheelIn(field); ticks != 0 {
				a.oocPct = value.Clamp(a.oocPct+int(ticks)*config.ScaleStepPercent,
					config.MinLogScalePercent, config.MaxLogScalePercent)
				a.saveLayout()
			}
		}
	}
	if warning := a.toast.Line(time.Now()); warning != "" {
		c.Text.LabelClipped(pad, oocY-20, w-2*pad, warning, uikit.ColDanger)
	}

}

// drawICShoutRow draws control-block Row 1: the shout buttons (plus the 2.10 custom interjection), Pair and the layout
// knobs. Buttons arm (toggleShout, icarms.go); the armed one wears drawArmedOverlay, standing in for AO2's "*_selected"
// sprite (courtroom.cpp:6062).
func (a *App) drawICShoutRow(clusterX, y, w, h int32) {
	c := a.ctx
	x := clusterX
	if !a.panelHidden(panelShouts) {
		shoutW := int32(96)
		// Each shout is individually movable (literal slot keys keep the row alloc-free).
		shouts := []struct {
			key   string
			label string
			mod   int
		}{
			{"ctrl.holdit", "Hold It!", protocol.ShoutHoldIt},
			{"ctrl.objection", "Objection!", protocol.ShoutObjection},
			{"ctrl.takethat", "Take That!", protocol.ShoutTakeThat},
		}
		for _, s := range shouts {
			if a.panelHidden(s.key) {
				continue // individually hideable (the row compacts); the group toggle still hides all
			}
			// slotRect once and reuse it: the armed overlay must land on the rect the button actually drew at.
			shoutRect := a.slotRect(s.key, sdl.Rect{X: x, Y: y, W: shoutW, H: btnH}, w, h)
			if c.Widgets.Button(uikit.ID("App.drawICShoutRow").With(s.label), shoutRect, s.label) {
				a.toggleShout(s.mod)
			}
			a.drawArmedOverlay(shoutRect, a.draftRef().ICShout == s.mod)
			x += shoutW + 6
		}
		// Custom interjection (2.10): the button arms the active pick; the ▾ cycler steps base custom then each
		// [Shouts] entry. Only for characters that ship one.
		if a.activeState().sess.Features.Has(protocol.FeatureCustomObjections) && a.hasCustomShout() {
			label := a.customShoutLabel()
			bw := c.Text.Width(label) + 16
			customRect := sdl.Rect{X: x, Y: y, W: bw, H: btnH}
			if c.Widgets.Button(uikit.ID("App.drawICShoutRow").With(label), customRect, label) {
				a.toggleShout(protocol.ShoutCustom)
			}
			a.drawArmedOverlay(customRect, a.draftRef().ICShout == protocol.ShoutCustom)
			x += bw + 4
			if len(a.activeScreen().customShouts) > 0 {
				if c.Widgets.Button(uikit.ID("App.drawICShoutRow/▾"), sdl.Rect{X: x, Y: y, W: 26, H: btnH}, "▾") {
					// −1 (base) → 0 → … → len−1 → −1
					a.activeScreen().customIdx++
					if a.activeScreen().customIdx >= len(a.activeScreen().customShouts) {
						a.activeScreen().customIdx = -1
					}
				}
				x += 32
			}
		}
	}
	if !a.panelHidden("ctrl.pair") { // hideable: hiding compacts, like ctrlSlot
		if a.movableButton(uikit.ID("App.drawICShoutRow/movableButton/ctrl.pair"), "ctrl.pair", sdl.Rect{X: x, Y: y, W: 70, H: btnH}, "Pair...", w, h) {
			a.toggleFloatPanel(floatPair)
		}
		x += 80
	}
	if !a.panelHidden(panelKnobs) && !a.d.Prefs.Load().DragLayout { // drag-resize mode hides the +/− knobs
		if a.d.Prefs.Load().ViewportExactW == 0 { // exact-px sizing shadows vpPct, so the View knob would no-op — hide it (set the size in Settings instead)
			x = a.scaleControl(uikit.ID("App.drawICShoutRow/scaleControl/View"), x, y, "View", &a.vpPct, config.ViewportStepPercent, config.MinViewportPercent, config.MaxViewportPercent)
		}
		x = a.scaleControl(uikit.ID("App.drawICShoutRow/scaleControl/Text"), x, y, "Text", &a.chatPct, config.ScaleStepPercent, config.MinChatScalePercent, config.MaxChatScalePercent)
		x = a.scaleControl(uikit.ID("App.drawICShoutRow/scaleControl/MsgBox"), x, y, "MsgBox", &a.boxPct, config.ScaleStepPercent, config.MinChatBoxPercent, config.MaxChatBoxPercent)
		x = a.scaleControl(uikit.ID("App.drawICShoutRow/scaleControl/Log"), x, y, "Log", &a.logPct, config.ScaleStepPercent, config.MinLogScalePercent, config.MaxLogScalePercent)
		_ = a.scaleControl(uikit.ID("App.drawICShoutRow/scaleControl/Input"), x, y, "Input", &a.inputPct, config.ScaleStepPercent, config.MinInputPercent, config.MaxInputPercent)
	}
}

// drawICUtilityRowLegacy draws control-block Row 2 for the legacy-dev theme (flat button run). It returns the wrapped
// row cursor y2 and done=true if Disconnect fired.
func (a *App) drawICUtilityRowLegacy(clusterX, y2, clusterRight, w, h int32) (int32, bool) {
	c := a.ctx
	x := clusterX
	a.courtWardrobeButton(uikit.ID("App.drawICUtilityRowLegacy/courtWardrobeButton"), sdl.Rect{X: x, Y: y2, W: 90, H: btnH})
	x += 96
	if c.Widgets.Button(uikit.ID("App.drawICUtilityRowLegacy/Background"), sdl.Rect{X: x, Y: y2, W: 100, H: btnH}, "Background") {
		a.openBgPicker()
	}
	x += 106
	if c.Widgets.Button(uikit.ID("App.drawICUtilityRowLegacy/Settings"), sdl.Rect{X: x, Y: y2, W: 90, H: btnH}, "Settings") {
		a.prevScreen = ScreenCourtroom
		a.screen = ScreenSettings
	}
	x += 96
	if c.Widgets.Button(uikit.ID("App.drawICUtilityRowLegacy/About"), sdl.Rect{X: x, Y: y2, W: 80, H: btnH}, "About") {
		a.prevScreen = ScreenCourtroom
		a.screen = ScreenAbout
	}
	x += 86
	if c.Widgets.Button(uikit.ID("App.drawICUtilityRowLegacy/Disconnect"), sdl.Rect{X: x, Y: y2, W: 110, H: btnH}, "Disconnect") {
		a.requestDisconnect() // confirm first unless instant-disconnect is set
		return y2, true
	}
	x += 116
	evLabel := "Evidence"
	if a.draftRef().EvidencePresent {
		evLabel = "Evidence ●" // armed: next IC message presents it
	}
	if c.Widgets.Button(uikit.ID("App.drawICUtilityRowLegacy").With(evLabel), sdl.Rect{X: x, Y: y2, W: 100, H: btnH}, evLabel) {
		a.toggleEvidence()
	}
	x += 106
	if c.Widgets.Button(uikit.ID("App.drawICUtilityRowLegacy/Mods..."), sdl.Rect{X: x, Y: y2, W: 80, H: btnH}, "Mods...") {
		a.openFloatPanel(floatModcall)
	}
	x += 86
	if c.Widgets.Button(uikit.ID("App.drawICUtilityRowLegacy/Login..."), sdl.Rect{X: x, Y: y2, W: 70, H: btnH}, "Login...") {
		a.openLoginDialog()
	}
	x += 76
	x = a.drawPosSelect(x, y2, btnH)
	// Hotkeys and Restyle trail after Pos so no existing button shifts; they wrap to a fresh row when they won't fit,
	// and everything below keys off y2.
	const keysW, styleW, btnGap int32 = 90, 84, 6
	if x+keysW+btnGap+styleW > clusterRight {
		y2 += btnH + 4
		x = clusterX
	}
	keysR := sdl.Rect{X: x, Y: y2, W: keysW, H: btnH}
	if c.Widgets.Button(uikit.ID("App.drawICUtilityRowLegacy/Hotkeys"), keysR, "Hotkeys") {
		a.openHotkeyCheatSheet()
	}
	c.Tips.Tooltip(keysR, "Show all your hotkeys & custom binds (also F1)")
	x += keysW + btnGap
	styleR := sdl.Rect{X: x, Y: y2, W: styleW, H: btnH}
	if c.Widgets.Button(uikit.ID("App.drawICUtilityRowLegacy/Restyle"), styleR, "Restyle") {
		a.openSpriteStyle()
	}
	c.Tips.Tooltip(styleR, "Recolour / glow your character on the fly — other AsyncAO players see it")
	x += styleW + btnGap

	// Mod / CM launchers wrap to a fresh row as a group if they won't fit.
	modW, cmW := int32(0), int32(0)
	if a.amIMod() {
		modW = 54
	}
	if a.activeState().amICMNow {
		cmW = 46
	}
	// Only wrap when the group draws something.
	if modW+cmW > 0 && x+modW+cmW+btnGap > clusterRight {
		y2 += btnH + 4
		x = clusterX
	}
	if modW > 0 {
		mR := sdl.Rect{X: x, Y: y2, W: modW, H: btnH}
		if c.Widgets.Button(uikit.ID("App.drawICUtilityRowLegacy/Mod"), mR, "Mod") {
			a.toggleModDash()
		}
		c.Draw.Border(mR, uikit.ColDanger)
		c.Tips.Tooltip(mR, "Moderation tools — server-aware ban / kick")
		x += modW + btnGap
	}
	if cmW > 0 {
		cR := sdl.Rect{X: x, Y: y2, W: cmW, H: btnH}
		if c.Widgets.Button(uikit.ID("App.drawICUtilityRowLegacy/CM"), cR, "CM") {
			a.toggleCMPanel()
		}
		c.Draw.Border(cR, chipCMColor)
		c.Tips.Tooltip(cR, "CM area controls — lock / kick-from-area")
		x += cmW + btnGap
	}
	// Group Chat / DMs launcher (Settings -> Chat to hide); appended last, no x advance when off.
	if a.d.Prefs.Load().GroupChatButton && !a.panelHidden("ctrl.groupchat") {
		const gcW = int32(96)
		if x+gcW > clusterRight {
			y2 += btnH + 4
			x = clusterX
		}
		gcR := sdl.Rect{X: x, Y: y2, W: gcW, H: btnH}
		if c.Widgets.Button(uikit.ID("App.drawICUtilityRowLegacy/Group Chat"), gcR, "Group Chat") {
			a.toggleMessages()
		}
		c.Draw.Border(gcR, uikit.ColAccent)
		c.Tips.Tooltip(gcR, "Private DMs & group chats with other AsyncAO players (also Extras → Group Chat)")
		// No cursor advance: this is the row's last block and nothing reads x after it (staticcheck SA4006).
	}
	return y2, false
}

// drawICUtilityRowGrouped draws control-block Row 2 grouped by purpose (Character, Scene, Moderation, System), with
// Disconnect set apart at the end. Returns like the legacy variant.
func (a *App) drawICUtilityRowGrouped(clusterX, y2, clusterRight, w, h int32) (int32, bool) {
	c := a.ctx
	x := clusterX
	// Buttons grouped by purpose with a wider gap between groups; inline (no closures) to stay alloc-free.
	const gGap = int32(16) // gap between groups
	evLabel := "Evidence"
	if a.draftRef().EvidencePresent {
		evLabel = "Evidence ●"
	}
	// Character: each button is hideable and hidden ones compact away.
	if r, ok := a.ctrlSlot(&x, y2, 90, 96, w, h, "ctrl.wardrobe"); ok {
		a.courtWardrobeButton(uikit.ID("App.drawICUtilityRowGrouped/courtWardrobeButton"), r)
	}
	if r, ok := a.ctrlSlot(&x, y2, 84, 84+gGap, w, h, "ctrl.restyle"); ok {
		if c.Widgets.Button(uikit.ID("App.drawICUtilityRowGrouped/Restyle"), r, "Restyle") {
			a.openSpriteStyle()
		}
		c.Tips.Tooltip(r, "Recolour / glow your character on the fly — other AsyncAO players see it")
	}
	// — Scene —
	if r, ok := a.ctrlSlot(&x, y2, 100, 106, w, h, "ctrl.background"); ok {
		if c.Widgets.Button(uikit.ID("App.drawICUtilityRowGrouped/Background"), r, "Background") {
			a.openBgPicker()
		}
	}
	if r, ok := a.ctrlSlot(&x, y2, 100, 106, w, h, "ctrl.evidence"); ok {
		if c.Widgets.Button(uikit.ID("App.drawICUtilityRowGrouped").With(evLabel), r, evLabel) {
			a.toggleEvidence()
		}
	}
	x = a.drawPosSelect(x, y2, btnH)
	x += gGap
	// — Moderation —
	if r, ok := a.ctrlSlot(&x, y2, 80, 86, w, h, "ctrl.mods"); ok {
		if c.Widgets.Button(uikit.ID("App.drawICUtilityRowGrouped/Mods..."), r, "Mods...") {
			a.openFloatPanel(floatModcall)
		}
	}
	if a.amIMod() {
		mR := a.slotRect("ctrl.mod", sdl.Rect{X: x, Y: y2, W: 54, H: btnH}, w, h)
		if c.Widgets.Button(uikit.ID("App.drawICUtilityRowGrouped/Mod"), mR, "Mod") {
			a.toggleModDash()
		}
		c.Draw.Border(mR, uikit.ColDanger)
		c.Tips.Tooltip(mR, "Moderation tools — server-aware ban / kick")
		x += 60
	}
	if a.activeState().amICMNow {
		cR := a.slotRect("ctrl.cm", sdl.Rect{X: x, Y: y2, W: 46, H: btnH}, w, h)
		if c.Widgets.Button(uikit.ID("App.drawICUtilityRowGrouped/CM"), cR, "CM") {
			a.toggleCMPanel()
		}
		c.Draw.Border(cR, chipCMColor)
		c.Tips.Tooltip(cR, "CM area controls — lock / kick-from-area")
		x += 52
	}
	x += gGap
	// System: wraps to a fresh row as a block if it would run off the right edge.
	if x+90+96+86+76 > clusterRight {
		y2 += btnH + 4
		x = clusterX
	}
	if r, ok := a.ctrlSlot(&x, y2, 90, 96, w, h, "ctrl.settings"); ok {
		if c.Widgets.Button(uikit.ID("App.drawICUtilityRowGrouped/Settings"), r, "Settings") {
			a.prevScreen = ScreenCourtroom
			a.screen = ScreenSettings
		}
	}
	if r, ok := a.ctrlSlot(&x, y2, 90, 96, w, h, "ctrl.hotkeys"); ok {
		if c.Widgets.Button(uikit.ID("App.drawICUtilityRowGrouped/Hotkeys"), r, "Hotkeys") {
			a.openHotkeyCheatSheet()
		}
		c.Tips.Tooltip(r, "Show all your hotkeys & custom binds (also F1)")
	}
	if r, ok := a.ctrlSlot(&x, y2, 80, 86, w, h, "ctrl.about"); ok {
		if c.Widgets.Button(uikit.ID("App.drawICUtilityRowGrouped/About"), r, "About") {
			a.prevScreen = ScreenCourtroom
			a.screen = ScreenAbout
		}
	}
	// The login button shows the saved username (click: /account profile), else "Login..."; right-click always opens
	// the dialog. The account is per-server (a.activeState().serverKey).
	acct := strings.TrimSpace(a.d.Prefs.Load().ServerWarmInfoFor(a.activeState().serverKey).LoginUser)
	loginLabel, loginW := "Login...", int32(70)
	if acct != "" {
		loginLabel, loginW = acct, c.Text.Width(acct)+18
	}
	if loginR, ok := a.ctrlSlot(&x, y2, loginW, loginW+6, w, h, "ctrl.login"); ok {
		if c.Widgets.Button(uikit.ID("App.drawICUtilityRowGrouped").With(loginLabel), loginR, loginLabel) {
			if acct != "" {
				a.activeState().sess.SendOOC(a.oocNameOrDefault(), "/account") // view your profile
			} else {
				a.openLoginDialog()
			}
		}
		if acct != "" {
			if c.Input.RightClicked() && c.Input.Hovering(loginR) {
				a.openLoginDialog() // re-login / switch account
			} else if c.Input.Hovering(loginR) { // build the hint string only on hover (0-alloc otherwise)
				c.Tips.Tooltip(loginR, "Logged in as "+acct+" — click: view profile (/account) · right-click: log in / switch")
			}
		}
	}
	// Group Chat / DMs launcher (Settings -> Chat to hide); appended last so it never shifts earlier buttons, no x
	// advance when off.
	if a.d.Prefs.Load().GroupChatButton && !a.panelHidden("ctrl.groupchat") {
		const gcW = int32(96)
		if x+gcW > clusterRight {
			y2 += btnH + 4
			x = clusterX
		}
		gcR := a.slotRect("ctrl.groupchat", sdl.Rect{X: x, Y: y2, W: gcW, H: btnH}, w, h)
		if c.Widgets.Button(uikit.ID("App.drawICUtilityRowGrouped/Group Chat"), gcR, "Group Chat") {
			a.toggleMessages()
		}
		c.Draw.Border(gcR, uikit.ColAccent)
		c.Tips.Tooltip(gcR, "Private DMs & group chats with other AsyncAO players (also Extras → Group Chat)")
		x += gcW + 6
	}
	// — Leave — set apart at the end.
	x += gGap
	if x+110 > clusterRight {
		y2 += btnH + 4
		x = clusterX
	}
	if !a.panelHidden("ctrl.disconnect") { // hideable: Esc still leaves the server
		if a.movableButton(uikit.ID("App.drawICUtilityRowGrouped/movableButton/ctrl.disconnect"), "ctrl.disconnect", sdl.Rect{X: x, Y: y2, W: 110, H: btnH}, "Disconnect", w, h) {
			a.requestDisconnect()
			return y2, true
		}
		x += 116
	}
	return y2, false
}

// drawICColorStrip draws the IC text-colour swatch and naming dropdown inside colorBox; the pick logic is shared with
// the themed row.
func (a *App) drawICColorStrip(colorBox sdl.Rect) {
	c := a.ctx
	// The pieces fill the slot rect so a resize takes effect.
	swatch := sdl.Rect{X: colorBox.X, Y: colorBox.Y, W: 26, H: colorBox.H}
	icSel, sw := a.icColorSelected()
	c.Draw.Fill(swatch, sw)
	c.Draw.Border(swatch, uikit.ColPanelHi)
	a.activeScreen().icSwatchRect = swatch // the free-hex wheel anchors here
	if a.draftRef().ICCustomOn && c.Input.Pressable(uikit.ID("App.drawICColorStrip/swatch"), swatch, uikit.PressOpts{}).Clicked {
		a.toggleFloatPanel(floatColorWheel) // re-open to adjust (re-picking "Custom…" in the dropdown doesn't fire changed)
	}
	colorDDW := colorBox.W - 32
	if colorDDW < 60 {
		colorDDW = 60 // floor: the dropdown stays clickable however small the slot is dragged
	}
	// Freeze the IC field's selection before the dropdown so a picked colour can wrap it (AO2 on_text_color_changed):
	// the open-click unfocuses the field, so by the pick frame the live selection is gone.
	a.captureICColorSel()
	if next, changed := c.Dropdowns.Show(icColorDDID, sdl.Rect{X: colorBox.X + 32, Y: colorBox.Y, W: colorDDW, H: colorBox.H}, icColorChoices, icSel); changed {
		a.applyICColorPick(next)
	}
}

// icOptionalDraws reports whether a width-guarded optional IC-bar button draws: never when hidden, otherwise when the
// width guard passes, a slot override exists, or the editor is armed (so a dropped button can still be dragged out).
func icOptionalDraws(guardOK, hasOverride, editing, hidden bool) bool {
	return !hidden && (guardOK || hasOverride || editing)
}

// icBarButtonFits is the narrow-bar width guard: the button fits if tailReserve is still left after used and demand.
// The row draws in priority order, so the later buttons (SFX, effects) are the first dropped.
func icBarButtonFits(barW, used, demand, tailReserve int32) bool {
	return barW-used-demand >= tailReserve
}

// IC-bar optional-button widths, shared with the layout tests. Pre + Text-FX must fit the 720p classic bar: 666 - 372 -
// minICInputW = 144 >= Pre (58) + FX (78).
const (
	minICInputW  = 150 // the IC text input never shrinks below this (the tail reserve / floor)
	shownameBoxW = 140 // the per-session showname box width
	immedW       = 96  // "Immediate" toggle width (fits the full label without truncating)
	icAddW       = 84  // "Additive" toggle width (2.8 servers only; +icAddW+6 to the pre-optional band)
	// preW fits the "Pre" checkbox and label and keeps the Pre+FX pair inside the 720p bar.
	preW   = 52
	sfxDDW = 92 // SFX dropdown width
	// effectsDDW sizes the AO2 screen-effect picker (stock rect 89x22, ao2defaultrects.go). Drawn last, so it yields
	// to Pre/FX/SFX on a narrow bar; it draws only with a non-empty roster and not spectating
	// (courtroom.cpp:5586-5598).
	effectsDDW = 92
	// sfxCompactW is the collapsed SFX picker button used where the full dropdown doesn't fit; it opens the same choice
	// list (SFX Browser) and keeps the dropdown's drop order.
	sfxCompactW = 40
	// icFlipW sizes the "Flip" checkbox: box(16) + gap(6) + label width + slack so the label doesn't touch the edge.
	// Flip draws with no width guard when the server advertises flipping (courtroom.cpp:1629-1636) and never drops.
	icFlipW = 60
)

// drawICInputRow draws the IC bar's input chain left to right from the default positions (showname, Immediate,
// Additive, Pre, FX, SFX, text field, muted chip). It returns whether Enter was pressed so the caller owns the
// send.
func (a *App) drawICInputRow(icBar sdl.Rect, rowY, w, h, fH int32) (send bool) {
	c := a.ctx
	nameX := icBar.X + 32 + colorSelectW + 6 // DEFAULT spot; downstream (immedX) flows from here
	namePlaceholder := a.d.Prefs.Load().Showname
	if namePlaceholder == "" {
		namePlaceholder = "Showname"
	}
	a.ensureNameOpts()
	// Showname box (+ saved-name picker), a movable slot; the cursor below flows from the default nameX so moving it
	// never cascades.
	nameBox := a.slotRect(slotICShowname, sdl.Rect{X: nameX, Y: rowY, W: shownameBoxW, H: fH}, w, h)
	// The field fills the slot's live width and height so the editor's resize handles work.
	snW, snDD := nameBox.W, int32(0)
	if len(a.nameOpts) > 1 { // a tiny ▾ saved-name picker, fitted INSIDE the box width so nothing downstream shifts
		snDD = 22
		snW -= snDD + 2
	}
	if snW < 40 {
		snW = 40 // floor: never collapse the field into an unclickable sliver
	}
	// CJK / non-Latin shownames must render real glyphs while typed (Fields.TextFieldEmoji + Fonts.ICFields, as the IC input
	// does); ASCII keeps the single-font fast path. The placeholder can itself be CJK.
	snPrimary, snEmoji := a.ctx.Fonts.ICFields(a.draftRef().Showname)
	if a.draftRef().Showname == "" {
		snPrimary, snEmoji = a.ctx.Fonts.ICFields(namePlaceholder) // route a CJK placeholder too
	}
	a.draftRef().Showname, _ = c.Fields.TextFieldEmoji(shownameFieldID, sdl.Rect{X: nameBox.X, Y: nameBox.Y, W: snW, H: nameBox.H}, a.draftRef().Showname, namePlaceholder, snPrimary, snEmoji)
	if name := a.pickNameDropdown(uikit.ID("snpick"), sdl.Rect{X: nameBox.X + snW + 2, Y: nameBox.Y, W: snDD, H: nameBox.H}); name != "" {
		a.draftRef().Showname = name
	}
	// Immediate (AO non-interrupting preanim): the preanim plays without holding back the text; session toggle sent via
	// OutgoingMS.Immediate.
	immedX := nameX + shownameBoxW + 6
	// The Immediate toggle is a movable slot; the row cursor flows from the default immedX, never the override, so
	// freeing it doesn't cascade.
	immedDef := sdl.Rect{X: immedX, Y: rowY, W: immedW, H: fH}
	immedBox := a.slotRect(slotICImmediate, immedDef, w, h)
	a.draftRef().ICImmediate = c.Widgets.Checkbox(uikit.ID("App.drawICInputRow/Immediate"), immedBox.X, immedBox.Y+(immedBox.H-16)/2, "Immediate", a.draftRef().ICImmediate)
	c.Tips.Tooltip(immedBox, "Immediate: the preanim plays without holding back the text (non-interrupting preanim)")
	icX := immedX + immedW + 6 // downstream flows from the DEFAULT position, not the override
	// Additive (2.8): the next message appends to your last one. Shown only when the server advertises it and the
	// master pref is on (courtroom.cpp:1638-1644); hiding forces it off so a stale check can't ride a message.
	if a.activeState().sess != nil && a.activeState().sess.Features.Has(protocol.FeatureAdditive) && a.d.Prefs.Load().AdditiveText {
		// Movable slot like Immediate: draws through slotRect, the cursor advances by the default width.
		addDef := sdl.Rect{X: icX, Y: rowY, W: icAddW, H: fH}
		addBox := a.slotRect(slotICAdditive, addDef, w, h)
		// bounceOnToggle: ui_additive -> on_additive_clicked -> focus_ic_input (courtroom.cpp:504, :6572). The
		// leading-space half is at the send site (AdditiveWantsLeadingSpace).
		a.draftRef().ICAdditive = a.bounceOnToggle(c.Widgets.Checkbox(uikit.ID("App.drawICInputRow/Additive"), addBox.X, addBox.Y+(addBox.H-16)/2, "Additive", a.draftRef().ICAdditive), a.draftRef().ICAdditive)
		c.Tips.Tooltip(addBox, "Additive: this message adds to your last one instead of replacing it (2.8 narration-style RP).")
		icX += icAddW + 6 // downstream flows from the DEFAULT position, not the override
	} else {
		a.draftRef().ICAdditive = false
	}
	icCounterOn := a.d.Prefs.Load().MessageCounter
	// The IC input always keeps at least minICInputW: each optional button is placed only if it leaves that room, so a
	// narrow bar drops them in reverse draw order (effects, SFX, FX, Pre) rather than pushing the input off the edge.
	// Widths key off icBar.W. Inlined (no closure) to stay alloc-free.
	//
	// Draw order is survival order: Pre, FX, SFX dropdown, effects. On 2.8 additive servers at 720p the Additive toggle
	// can push everything past the bar; the classic editor override forces any dropped button back.
	//
	// The message counter draws inside the input's right edge (drawMsgCounter), so tailReserve is just minICInputW.
	tailReserve := int32(minICInputW)
	// Pre toggle (AO2 ui_pre): send the emote's preanimation. Auto-follows each emote pick (selectEmote); unchecked
	// forces idle (NormalizeOutgoingEmoteMod at the send site). It sits inside the narrow-bar drop discipline so it
	// can't shove the input off the edge. Movable slot; the cursor advances by the default width.
	//
	// Pre draws first so it outranks SFX/effects: its guard prices only its own width plus the input floor. Inlined
	// arithmetic (no closure).
	// A saved override or an armed editor wins over the width drop (a dropped button never registers a slot, so it
	// couldn't be grabbed); hidden still hides. The cursor still advances by the default width so nothing cascades.
	_, preOv := a.classicOv[slotICPre]
	preGuardOK := icBarButtonFits(icBar.W, icX-icBar.X, preW+6, tailReserve)
	if icOptionalDraws(preGuardOK, preOv, a.classicEdit, a.panelHidden(slotICPre)) {
		preBox := a.slotRect(slotICPre, sdl.Rect{X: icX, Y: rowY, W: preW, H: fH}, w, h)
		// bounceOnToggle: ui_pre is wired straight to focus_ic_input (courtroom.cpp:502).
		a.draftRef().ICPreanim = a.bounceOnToggle(c.Widgets.Checkbox(uikit.ID("App.drawICInputRow/Pre"), preBox.X, preBox.Y+(preBox.H-16)/2, "Pre", a.draftRef().ICPreanim), a.draftRef().ICPreanim)
		c.Tips.Tooltip(preBox, "Pre: play this emote's pre-animation before the line. Follows each emote you pick; uncheck to skip an emote's intro.")
		icX += preW + 6 // downstream flows from the DEFAULT position, not the override
	}
	// Text FX cycle button (Off, Shake, Wave, Rainbow), movable. A core button like Pre: drawn before SFX/effects so
	// they yield first. Its guard prices fxBtnW+4 plus the input floor; no panelHidden gate in the classic row, so
	// hidden=false.
	_, fxOv := a.classicOv[slotICFx]
	fxGuardOK := icBarButtonFits(icBar.W, icX-icBar.X, fxBtnW+4, tailReserve)
	if icOptionalDraws(fxGuardOK, fxOv, a.classicEdit, false) {
		a.fxButton(uikit.ID("App.drawICInputRow/fxButton"), a.slotRect(slotICFx, sdl.Rect{X: icX, Y: rowY, W: fxBtnW, H: fH}, w, h))
		icX += fxBtnW + 4
	}
	// Flip toggle (AO2 ui_flip): mirror your emotes. Shown whenever the server advertises FLIPPING
	// (courtroom.cpp:1629-1636, tooltip courtroom.cpp:1087). One bool, two views: it mirrors the draft's Flip (the Pair
	// panel checkbox), and Checkbox returns the current value when unclicked, so they can't drift. pairFlip is session
	// state parked per tab, so no forced-off reset is needed when the feature vanishes.
	//
	// No width guard: AO2 shows ui_flip regardless of bar width; at narrow bars the input shrinks past its floor
	// instead.
	flipInChain := a.activeState().sess != nil && a.activeState().sess.Features.Has(protocol.FeatureFlipping)
	if flipInChain && !a.panelHidden(slotICFlip) {
		flipBox := a.slotRect(slotICFlip, sdl.Rect{X: icX, Y: rowY, W: icFlipW, H: fH}, w, h)
		// bounceOnToggle: ui_flip -> focus_ic_input (courtroom.cpp:503). Only the IC-bar view bounces; the Pair panel
		// mirror writes an equal value, so the two views can't bounce each other.
		a.draftRef().Flip = a.bounceOnToggle(c.Widgets.Checkbox(uikit.ID("App.drawICInputRow/Flip"), flipBox.X, flipBox.Y+(flipBox.H-16)/2, "Flip", a.draftRef().Flip), a.draftRef().Flip)
		c.Tips.Tooltip(flipBox, "Flip: mirror your character's emotes. Same setting as the Pair panel's flip toggle.")
		icX += icFlipW + 6 // downstream flows from the DEFAULT position, not the override
	}
	// SFX picker (AO2-style): the picked sound rides your next message, overriding the emote's until set back to auto;
	// picking one previews it. Drawn after Pre/FX, so it yields before them.
	a.ensureSFXChoices()
	// Override/editor win over the drop (like Pre). No panelHidden gate: hidden=false keeps this a pure
	// width/override/edit decision.
	//
	// Two-form drop: the full sfxDDW dropdown when it fits (or an override/editor forces it), else a compact
	// fixed-width "SFX" button opening the same list; at minuscule widths SFX drops, and the sfxOv override still
	// forces it back.
	_, sfxOv := a.classicOv[slotICSFX]
	sfxGuardOK := icBarButtonFits(icBar.W, icX-icBar.X, sfxDDW+4, tailReserve)
	sfxCompactGuardOK := icBarButtonFits(icBar.W, icX-icBar.X, sfxCompactW+4, tailReserve)
	switch {
	case icOptionalDraws(sfxGuardOK, sfxOv, a.classicEdit, false):
		sfxRect := a.slotRect(slotICSFX, sdl.Rect{X: icX, Y: rowY, W: sfxDDW, H: fH}, w, h) // movable (#4a)
		if next, changed := c.Dropdowns.Show(uikit.ID("sfxdd"), sfxRect, a.activeScreen().sfxChoices, a.draftRef().SFXChoice); changed {
			a.applySFXPick(next) // pick + audition + focus bounce (icsfx.go; courtroom.cpp:5498-5502)
		}
		a.sfxRowRightClickPreview() // right-click auditions a row without picking it
		c.Tips.TooltipAfter(uikit.ID("sfxdd-tip"), sfxRect, "Sound for your NEXT message — 'auto' uses the emote's own sound, or pick one to override. Picking previews it; right-click a row to hear it without picking. Extras → SFX Browser for favourites & any sound by name.")
		icX += sfxDDW + 4
	case sfxCompactGuardOK:
		// Compact fallback: opens the SFX Browser; a '•' marks an active override.
		compactRect := sdl.Rect{X: icX, Y: rowY, W: sfxCompactW, H: fH}
		label := "SFX"
		if a.draftRef().SFXChoice > 0 {
			label = "SFX•" // an override is active (not the "auto" default)
		}
		if c.Widgets.Button(uikit.ID("App.drawICInputRow").With(label), compactRect, label) {
			a.toggleSfxBrowser()
		}
		c.Tips.TooltipAfter(uikit.ID("sfxcompact-tip"), compactRect, "SFX picker (collapsed to fit the bar): opens the SFX Browser to pick the sound for your next message. Widen the window for the inline dropdown.")
		icX += sfxCompactW + 4
	}
	// effects_dropdown (AO2 ui_effects_dropdown, courtroom.cpp:968): the screen effect that rides your next message.
	// Hidden while spectating or with an empty roster (:5586-5598), so it needs no panelHidden gate; it is not a
	// movable classic slot.
	if a.overlayEffectsVisible() && icBarButtonFits(icBar.W, icX-icBar.X, effectsDDW+4, tailReserve) {
		a.drawEffectsPicker(sdl.Rect{X: icX, Y: rowY, W: effectsDDW, H: fH})
		icX += effectsDDW + 4
	}
	icW := icBar.W - (icX - icBar.X)
	if icW < minICInputW {
		icW = minICInputW // defensive floor: never collapse the input, even on a tiny stage
	}
	// The IC text input is a movable, resizable slot filling the rest of the bar; the message counter draws inside its
	// right edge (drawMsgCounter).
	icBox := a.slotRect(slotICInput, sdl.Rect{X: icX, Y: rowY, W: icW, H: fH}, w, h)
	icPrimary, icEmoji := a.ctx.Fonts.ICFields(a.draftRef().IC) // #M5: show typed emoji/unicode, not tofu
	// Reserve the counter and muted-chip band before the field draws so typed text clips short of them.
	c.Fields.ReserveTail(icFieldID, a.icFieldTailReserve(icCounterOn))
	a.draftRef().IC, send = c.Fields.TextFieldEmoji(icFieldID, icBox, a.draftRef().IC, "Talk in-character here…  (/pair <id>, /unpair, /offset <x> [y], /pos <side>)", icPrimary, icEmoji)
	a.recallIC() // #8: Up/Down recall recently-sent lines when the IC field is focused
	a.drawMsgCounter(icBox, icCounterOn)
	// Muted (MU): the server disabled our IC speech. Draw a chip over the input's right edge so the player sees why;
	// sendIC refuses the send and keeps the typed line.
	if a.activeState().sess != nil && a.activeState().sess.Muted {
		chipW := a.mutedChipW() // the ONE metric; icMutedBandW reserves off the same number
		if chipW < icBox.W {    // only when it fits inside the field
			chip := sdl.Rect{X: icBox.X + icBox.W - chipW - 2, Y: icBox.Y + 2, W: chipW, H: icBox.H - 4}
			c.Draw.Fill(chip, sdl.Color{R: 120, G: 30, B: 30, A: 210})
			c.Text.Label(chip.X+6, chip.Y+(chip.H-14)/2, mutedChipLabel, uikit.ColDanger)
		}
	}
	return send
}

// scaleControl draws one "Name − +" layout knob, stepping *value within [min, max] and saving the layout; returns the
// next x.
func (a *App) scaleControl(id uikit.WidgetID, x, y int32, name string, value *int, step, min, max int) int32 {
	c := a.ctx
	x += c.Text.Label(x, y+6, name, uikit.ColTextDim) + 4
	if c.Widgets.Button(id.With("-"), sdl.Rect{X: x, Y: y, W: 22, H: btnH}, "-") && *value-step >= min {
		*value -= step
		a.saveLayout()
	}
	x += 24
	if c.Widgets.Button(id.With("+"), sdl.Rect{X: x, Y: y, W: 22, H: btnH}, "+") && *value+step <= max {
		*value += step
		a.saveLayout()
	}
	return x + 30
}
