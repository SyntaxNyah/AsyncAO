package ui

// The Players tab, built from the /getarea snapshot the click-to-pair parser harvests.
// IPIDs are mod-only data shown in-session, never persisted.

import (
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/helper/parse"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	playerRowH    = int32(44) // a char icon flanked by two text rows (IC identity, OOC) — actions live in the … menu, so rows never grow past the icon
	playerIconSz  = int32(38)
	playerHeaderH = int32(26) // a /gas area-group header row (name + count, click to jump)
	// currentAreaStatusStripH is the fixed height of the flat roster's current-area ARUP status line.
	currentAreaStatusStripH = int32(20)
)

// areaJumpFollowWindow is how long a jump keeps re-nudging the target area header into view.
// It must outlive the server round-trip that reorders the list, yet expire so a lost transfer cannot pin the scroll.
const areaJumpFollowWindow = 3 * time.Second

// Roster sort modes, cycled by the Sort button; they order players, flat or within each /gas area group.
const (
	playerSortUID      = iota // by client UID, numeric
	playerSortName            // by IC name (showname, else character)
	playerSortSpeaking        // whoever spoke most recently, first
	playerSortModes           // count, for the cycle
)

// Area-group sort modes, cycled by the Rooms button; the default keeps the server's /gas order.
const (
	areaSortGas   = iota // our current area first, then the server's /gas order — default
	areaSortName         // area name, A→Z
	areaSortPop          // most players first
	areaSortModes        // count, for the cycle
)

// clampMode keeps a remembered sort index inside [0, n), so a stale pref cannot select an out-of-range sort.
func clampMode(v, n int) int {
	if v < 0 || v >= n {
		return 0
	}
	return v
}

func areaSortLabel(mode int) string {
	switch mode {
	case areaSortName:
		return "A–Z"
	case areaSortPop:
		return "Most"
	default:
		return "/gas"
	}
}

// sortAreaOrder orders area-group names in place for the A-Z and most-populated modes; ties keep the incoming order.
func sortAreaOrder(order []string, groups map[string][]int, mode int) {
	switch mode {
	case areaSortName:
		sort.SliceStable(order, func(i, j int) bool {
			return strings.ToLower(order[i]) < strings.ToLower(order[j])
		})
	case areaSortPop:
		sort.SliceStable(order, func(i, j int) bool {
			return len(groups[order[i]]) > len(groups[order[j]])
		})
	}
}

// applyGasAreaOrder orders headers for the default mode: our area, then the server's /gas order, then live-only areas.
// Runs only on a grouped-rows rebuild, so it adds nothing to the per-frame draw.
func (a *App) applyGasAreaOrder(order []string, groups map[string][]int) {
	mine := a.myAreaName()
	gasRank := make(map[string]int, len(order)) // area → its index in the /gas snapshot
	for i := range a.activeScreen().areaPlayers {
		ar := a.activeScreen().areaPlayers[i].area
		if _, ok := gasRank[ar]; !ok {
			gasRank[ar] = len(gasRank)
		}
	}
	after := len(gasRank) + 1 // live-only areas (no snapshot row) sort after the /gas ones
	rank := func(ar string) int {
		switch {
		case ar != "" && ar == mine:
			return -1 // our current area floats to the very top
		default:
			if r, ok := gasRank[ar]; ok {
				return r
			}
			return after
		}
	}
	sort.SliceStable(order, func(i, j int) bool { return rank(order[i]) < rank(order[j]) })
}

// Role chip colors (Spectator / case master), drawn as small filled pills.
var (
	chipSpecColor = sdl.Color{R: 96, G: 96, B: 104, A: 255}  // spectator: muted grey
	chipCMColor   = sdl.Color{R: 235, G: 195, B: 70, A: 255} // case master: gold
)

func playerSortLabel(mode int) string {
	switch mode {
	case playerSortName:
		return "Name"
	case playerSortSpeaking:
		return "Speaking"
	default:
		return "UID"
	}
}

// rosterMenuThemed reports whether a themed music list is the list the roster's overflow menu acts on.
// The Volume-sliders row draws nothing there (drawMusicList) yet would persist the flip, so it must not be offered.
// It re-derives the answer from a.themeLay because drawPlayerList has three callers, two outside this panel.
// Not based on logTab: the canvas music list is the row's target whichever view is up.
func (a *App) rosterMenuThemed() bool {
	if !a.themeLay.valid || !a.d.Prefs.Load().ThemeLayoutOn {
		return false // classic geometry: this panel is chrome, and so is any torn panel
	}
	if a.panelHidden(panelLog) {
		return false // the themed panel that hosts the music list is not on screen
	}
	_, ok := a.themeLay.rect("music_list")
	return ok
}

// drawPlayerList renders the area roster, one row per UID, under a one-row header with per-row icon and actions.
func (a *App) drawPlayerList(id uikit.WidgetID, r sdl.Rect) {
	// The user's font for this panel, if set; every control below follows it, so the panel changes as a whole.
	defer a.ctx.Fonts.PopPanel(a.ctx.Fonts.PushPanel(a.elemChromeFont(uikit.ElemPlayerList, a.playerPct)))
	c := a.ctx
	scr := a.activeScreen()
	if a.playerPct < config.MinLogScalePercent { // uninit / stale → match the log
		a.playerPct = a.logPct
	}
	// Pull the /getarea snapshot when the live tab opens and on each area change; join/leave does not refresh it.
	if !scr.rosterLegacy && a.activeState().sess != nil && a.activeScreen().liveDetailsArea != a.activeState().curArea {
		a.activeScreen().liveDetailsArea = a.activeState().curArea
		a.fetchRoster()
	}
	// The toolbar is one wrapping strip (playerlisttoolbar.go), which cannot overlap.
	// Labels are built here because they come from App state, keeping the planner pure.
	labels := plToolbarLabels{
		sort: "Sort: " + playerSortLabel(scr.playerSort),
	}
	// Built only when the roster spans areas: a single-area list has nothing to order and would waste a concatenation.
	multiArea := a.rosterMultiArea()
	if multiArea {
		labels.rooms = "Rooms: " + areaSortLabel(scr.playerAreaSort)
	}
	// Read here, not at the menu-side switches: drawPlayerRow needs them per row and the menu is usually closed.
	a.activeScreen().followShow, a.activeScreen().pairStatusShow = a.d.Prefs.Load().FollowEnabled, a.d.Prefs.Load().ShowPairStatus
	plan := planPlayerToolbar(r, labels, multiArea, c.Text.Width)
	for i := 0; i < plan.n; i++ {
		it := &plan.items[i]
		switch it.id {
		case plItemSort:
			if c.Widgets.Button(id.With(it.label).At(i), it.r, it.label) {
				scr.playerSort = (scr.playerSort + 1) % playerSortModes
				{
					pv1 := scr.playerSort
					a.d.Prefs.Update(func(sn *config.Settings) {
						sn. // remember it across sessions
							PlayerListSort = pv1
					})
				}
			}
		case plItemRooms:
			if c.Widgets.Button(id.With(it.label).At(i), it.r, it.label) {
				scr.playerAreaSort = (scr.playerAreaSort + 1) % areaSortModes
				{
					pv2 := scr.playerAreaSort
					a.d.Prefs.Update(func(sn *config.Settings) {
						sn.PlayerListAreaSort = // remember it across sessions
							pv2
					})
				}
			}
			c.Tips.Tooltip(it.r, "Order the area groups: /gas (the server's own order), A–Z, or most players first.")
		case plItemMenu:
			// themed is derived: inside the theme's music_list, drawMusicList discards the Volume-sliders row.
			if a.musicIconButton(it.r, iconKebab, "Roster options — refresh details, legacy snapshot, pair status, follow") {
				a.openMusicMenu(sdl.Point{X: it.r.X, Y: it.r.Y + it.r.H}, a.rosterMenuThemed(), musicMenuFromRoster)
			}
		}
	}
	r.Y += plan.h
	r.H -= plan.h

	// The flat single-area roster has no area header row to carry the ARUP status, so give it one fixed line.
	if !multiArea {
		a.drawCurrentAreaStatusStrip(sdl.Rect{X: r.X, Y: r.Y, W: r.W - uikit.ScrollBarW - 6, H: currentAreaStatusStripH})
		r.Y += currentAreaStatusStripH
		r.H -= currentAreaStatusStripH
	}

	if len(a.rosterView()) == 0 {
		hint := "Run /ga (or /gas, /getarea) to list who's in this area."
		if !scr.rosterLegacy {
			hint = "Nobody with a character here yet — the list fills live as people join."
		}
		if n, ok := a.curAreaPlayers(); ok {
			hint = "This area has " + strconv.Itoa(n) + " player(s) right now."
			if scr.rosterLegacy {
				hint += " Run /ga for names."
			}
		}
		c.Text.LabelClippedFont(a.elemFont(uikit.ElemPlayerList, a.playerPct), r.X, r.Y+4, r.W, hint, uikit.ColTextDim, false)
		return
	}

	speaker := a.currentSpeakerName()
	myUID := ""
	if a.activeState().sess != nil && a.activeState().sess.PlayerID > 0 {
		myUID = strconv.Itoa(a.activeState().sess.PlayerID)
	}
	cmSet := a.cmNameSet()
	rows := a.playerRosterRows(speaker) // flat for a /ga, area-grouped for a /gas

	a.zoomWheel(r, &a.playerPct, config.MinLogScalePercent, config.MaxLogScalePercent) // Ctrl+wheel zooms text
	if !c.Input.Ctrl() {
		// Input.WheelIn consumes the event, so read the delta once; a plain-wheel scroll disarms the area-jump follow.
		// Ctrl+wheel is text zoom, which changes row heights, so it does not disarm.
		if dy := c.Input.WheelIn(r); dy != 0 {
			scr.playerScroll -= dy * uikit.ScrollStepPx
			a.activeScreen().areaJumpFollow = "" // user scrolled — stop pinning
		}
	}
	rowW := r.W - uikit.ScrollBarW - 6
	contentH := int32(0)
	for i := range rows {
		contentH += a.rowHeight(rows[i])
	}
	track := sdl.Rect{X: r.X + r.W - uikit.ScrollBarW, Y: r.Y, W: uikit.ScrollBarW, H: r.H}
	scr.playerScroll = c.Widgets.VScrollbar(uikit.ID("playerlist"), track, scr.playerScroll, contentH, r.H)
	// Disarm on a thumb drag, not a value change: Widgets.VScrollbar also clamps with no drag when the roster shrinks,
	// which would wrongly end the follow on the very reorder frame it must track.
	if c.Input.HasCapture(uikit.ID("playerlist")) {
		a.activeScreen().areaJumpFollow = "" // the user is dragging the scrollbar — user scroll wins over the follow
	}
	// Placed after the wheel and scrollbar disarms so a user scroll wins, after Widgets.VScrollbar so the nudge sets the final
	// scroll, and before the draw loop reads playerScroll.
	a.applyAreaJumpFollow(rows, r.H)
	clipPrev := c.Draw.PushClip(r)
	y := r.Y - scr.playerScroll
	for i := range rows {
		rh := a.rowHeight(rows[i])
		if y > r.Y+r.H {
			break
		}
		if y >= r.Y-rh {
			if rows[i].header {
				a.drawAreaHeaderRow(id.With("drawAreaHeaderRow").At(i), rows[i], sdl.Rect{X: r.X, Y: y, W: rowW, H: rh - 2})
			} else {
				a.drawPlayerRow(id.With("drawPlayerRow").At(i), rows[i].idx, sdl.Rect{X: r.X, Y: y, W: rowW, H: rh - 4}, myUID, speaker, cmSet)
			}
		}
		y += rh
	}
	c.Draw.PopClip(clipPrev)
}

// rowHeight is the display height of one roster row; player rows scale with the Players-tab text zoom.
func (a *App) rowHeight(row rosterRow) int32 {
	if row.header {
		return playerHeaderH
	}
	return playerRowH * int32(a.playerPct) / 100
}

// scrollAreaIntoView nudges playerScroll just enough to show area's header row; a missing header is a no-op.
func (a *App) scrollAreaIntoView(area string, rows []rosterRow, viewH int32) {
	if area == "" {
		return
	}
	scr := a.activeScreen()
	top := int32(0) // content-space offset (pre-scroll) of the target header's top
	for i := range rows {
		if rows[i].header && rows[i].area == area {
			headerH := a.rowHeight(rows[i])
			if top < scr.playerScroll {
				scr.playerScroll = top // header is above the viewport — pull up to its top
			} else if top+headerH > scr.playerScroll+viewH {
				scr.playerScroll = top + headerH - viewH // below — pull down just enough to reveal it
			}
			if scr.playerScroll < 0 {
				scr.playerScroll = 0
			}
			return
		}
		top += a.rowHeight(rows[i])
	}
	// Not present as a header (flat roster or gone): leave the scroll alone.
}

// applyAreaJumpFollow re-nudges the target header each frame while armed, so the position after the reorder wins.
func (a *App) applyAreaJumpFollow(rows []rosterRow, viewH int32) {
	if a.activeScreen().areaJumpFollow == "" {
		return
	}
	if !a.wallNow().Before(a.activeScreen().areaJumpFollowUntil) { // window elapsed (or a lost/rejected transfer) → stop pinning
		a.activeScreen().areaJumpFollow = ""
		a.activeScreen().areaJumpFollowUntil = time.Time{}
		return
	}
	a.scrollAreaIntoView(a.activeScreen().areaJumpFollow, rows, viewH)
}

// joinFlashColor is the amber "just joined" row tint, faded out over joinFlashWindow.
var joinFlashColor = sdl.Color{R: 240, G: 200, B: 90, A: 255}

func (a *App) drawPlayerRow(id uikit.WidgetID, idx int, row sdl.Rect, myUID, speaker string, cmSet map[string]bool) {
	c := a.ctx
	mx, my := c.Input.Mouse()
	p := &a.rosterView()[idx]
	isSpec := strings.EqualFold(p.name, "Spectator")
	isMe := myUID != "" && p.uid == myUID
	isSpeaker := speaker != "" && (strings.EqualFold(p.showname, speaker) || strings.EqualFold(p.name, speaker))
	isCM := cmSet != nil && (cmSet[strings.ToLower(p.showname)] || cmSet[strings.ToLower(p.name)])
	display := rosterName(p) // showname → OOC → character
	nameCol := uikit.ColText

	// Background, role tint (you > speaking) and a left accent bar.
	c.Draw.Fill(row, uikit.ColPanel)
	switch {
	case isMe:
		c.Draw.Fill(row, sdl.Color{R: uikit.ColAccent.R, G: uikit.ColAccent.G, B: uikit.ColAccent.B, A: 46})
	case isSpeaker:
		c.Draw.Fill(row, sdl.Color{R: uikit.ColTierGreen.R, G: uikit.ColTierGreen.G, B: uikit.ColTierGreen.B, A: 46})
	}
	// A brief, fading amber tint when this UID just appeared in the live roster.
	if p.uid != "" {
		if t, ok := a.activeScreen().joinFlash[p.uid]; ok && !t.IsZero() {
			if el := a.wallNow().Sub(t); el >= 0 && el < joinFlashWindow {
				fa := uint8(70 * int64(joinFlashWindow-el) / int64(joinFlashWindow))
				c.Draw.Fill(row, sdl.Color{R: joinFlashColor.R, G: joinFlashColor.G, B: joinFlashColor.B, A: fa})
				a.NoteAnimating() // the tint fades on the wall clock: keep frames coming so it eases out instead of freezing at idle=0
			}
		}
	}
	if bar, ok := rosterBarColor(isMe, isSpeaker); ok {
		c.Draw.Fill(sdl.Rect{X: row.X, Y: row.Y, W: 3, H: row.H}, bar)
	}
	if c.Input.Hovering(row) {
		c.Draw.Border(row, uikit.ColPanelHi)
	}

	// Scaled with the zoom so the icon never overflows a short row.
	iconSz := playerIconSz * int32(a.playerPct) / 100
	iconR := sdl.Rect{X: row.X + 6, Y: row.Y + (row.H-iconSz)/2, W: iconSz, H: iconSz}
	a.drawPlayerIcon(p, idx, iconR, isSpec)

	// One trigger: single-player actions live in its popup menu (rostermenu.go);
	// right-clicking the row is the shortcut.
	bx := row.X + row.W - 4
	if hasRosterMenu(p) {
		bx -= rosterMenuBtnW
		mb := sdl.Rect{X: bx, Y: row.Y + (row.H-22)/2, W: rosterMenuBtnW, H: 22}
		if c.Widgets.Button(id.With("…"), mb, "…") {
			a.openRosterMenu(p, isMe, isSpec, sdl.Point{X: mb.X + mb.W, Y: mb.Y + mb.H + 2})
			c.Input.TakeClick() // the opening click is the menu's, not a later widget's
		}
		c.Tips.Tooltip(mb, "Actions for this player (Message, Pair, Copy, Ignore…) — right-clicking the row works too")
		if c.Input.RightClicked() && c.Input.Hovering(row) {
			a.openRosterMenu(p, isMe, isSpec, sdl.Point{X: mx, Y: my})
			c.Input.TakeRightClick()
		}
	}

	textX := row.X + 6 + iconSz + 8
	textW := bx - textX - 8
	if textW < 40 {
		textW = 40
	}
	cx := textX
	if isCM {
		cx += a.drawRosterChip(cx, row.Y+4, "CM", chipCMColor, uikit.ColBackground) + 5
	}
	if isSpec {
		cx += a.drawRosterChip(cx, row.Y+4, "SPEC", chipSpecColor, uikit.ColText) + 5
	}
	// Pair chip: who this player is paired with, from their IC messages.
	if a.activeScreen().pairStatusShow {
		if partner := a.pairPartnerOf(p); partner != "" {
			cx += a.drawRosterChip(cx, row.Y+4, "⇄ "+partner, chipPairColor, uikit.ColBackground) + 5
		}
	}
	ic := "[" + p.uid + "]  " + p.name
	if !strings.EqualFold(display, p.name) {
		ic = "[" + p.uid + "]  " + display + "  ·  " + p.name
	}
	// a.playerPct is the per-panel zoom on top of the per-element font.
	// Text.LabelEmoji, not Text.LabelClippedFont: a server-supplied name may need more than one face, or it renders as tofu.
	rosterEmoji := a.elemEmoji(uikit.ElemPlayerList, a.playerPct)
	a.ctx.Text.LabelEmoji(a.elemFontFor(uikit.ElemPlayerList, a.playerPct, ic), rosterEmoji, cx, row.Y+5, textW-(cx-textX), ic, nameCol, false)
	// OOC name, plus IPID for mods; skip OOC when it was promoted to the display name above.
	sub := ""
	if p.ooc != "" && p.showname != "" {
		sub = "OOC: " + p.ooc
	}
	if p.ipid != "" { // mod-only server data; show it whenever we actually have it
		if sub != "" {
			sub += "   ·   "
		}
		sub += "IPID: " + p.ipid
	}
	if sub != "" {
		// As on the identity line: the OOC name is the player's own text.
		a.ctx.Text.LabelEmoji(a.elemFontFor(uikit.ElemPlayerList, a.playerPct, sub), rosterEmoji, textX, row.Y+row.H-int32(16*a.playerPct/100), textW, sub, uikit.ColTextDim, false)
	}
}

// drawPlayerIcon paints a row's character icon through the char grid's demand pipeline; spectators get a placeholder.
func (a *App) drawPlayerIcon(p *areaPlayer, idx int, cell sdl.Rect, isSpec bool) {
	c := a.ctx
	c.Draw.Fill(cell, uikit.ColPanelHi)
	if isSpec {
		return
	}
	base := a.activeState().urls.CharIcon(p.name)
	pn := a.drawingPane()
	if page, ok := a.cachedPage(&pn.playerIconPages, &pn.playerIconPagesGen, len(a.rosterView()), idx, base); ok && len(page.Frames) > 0 {
		c.Draw.Texture(page.Frames[0], cell)
		return
	}
	a.demandAsset(&pn.playerIconAsk, len(a.rosterView()), idx, base, assets.AssetTypeCharIcon) // AssetType: CharIcon
	initial := p.name
	if len(initial) > 2 {
		initial = initial[:2]
	}
	c.Text.Label(cell.X+4, cell.Y+cell.H/2-8, initial, uikit.ColTextDim)
}

// chipPairColor is the pair-status chip's fill, distinct from the CM and SPEC chips.
var chipPairColor = sdl.Color{R: 168, G: 140, B: 224, A: 255}

// drawRosterChip draws a small filled pill and returns its width so the caller can advance the cursor.
func (a *App) drawRosterChip(x, y int32, text string, bg, fg sdl.Color) int32 {
	c := a.ctx
	w := c.Text.Width(text) + 10
	c.Draw.Fill(sdl.Rect{X: x, Y: y, W: w, H: 16}, bg)
	c.Text.Label(x+5, y+1, text, fg)
	return w
}

// rosterBarColor picks the left-edge accent for a row's most salient role.
func rosterBarColor(isMe, isSpeaker bool) (sdl.Color, bool) {
	switch {
	case isMe:
		return uikit.ColAccent, true
	case isSpeaker:
		return uikit.ColTierGreen, true
	}
	return sdl.Color{}, false
}

// currentSpeakerName is the lowercased name of the latest IC line; "" when there is none or it was a system line.
func (a *App) currentSpeakerName() string {
	ic := a.logs().IC()
	if n := len(ic); n > 0 {
		return strings.ToLower(strings.TrimSpace(ic[n-1].Speaker))
	}
	return ""
}

// areaInfoByName returns the live ARUP record for the named area, matched by index against a.activeState().sess.Areas.
// ok is false with no session, no such name, or an index out of range for AreaInfo (partial snapshot mid-connect).
func (a *App) areaInfoByName(name string) (*courtroom.AreaInfo, bool) {
	if a.activeState().sess == nil || len(a.activeState().sess.AreaInfo) == 0 {
		return nil, false
	}
	for i, nm := range a.activeState().sess.Areas {
		if nm == name {
			if i >= len(a.activeState().sess.AreaInfo) {
				return nil, false
			}
			return &a.activeState().sess.AreaInfo[i], true
		}
	}
	return nil, false
}

// areaIDByName returns the server's 0-based room id for an area name: its index in sess.Areas.
// ok=false without a session, for a nameless block, or when the name is not in the list (a stale /gas row).
func (a *App) areaIDByName(name string) (int, bool) {
	if a.activeState().sess == nil || name == "" {
		return 0, false
	}
	for i, nm := range a.activeState().sess.Areas {
		if nm == name {
			return i, true
		}
	}
	return 0, false
}

// curAreaPlayers returns the live ARUP head-count for the area we are in; ok=false when unknown.
func (a *App) curAreaPlayers() (int, bool) {
	if a.activeState().sess == nil || len(a.activeState().sess.AreaInfo) == 0 {
		return 0, false
	}
	var info *courtroom.AreaInfo
	if a.activeState().curArea == "" {
		info = &a.activeState().sess.AreaInfo[0] // fresh join, no area click yet: assume the spawn area (index 0)
	} else {
		var ok bool
		if info, ok = a.areaInfoByName(a.activeState().curArea); !ok { // navigated, but the name didn't match the list
			return 0, false
		}
	}
	if info.Players < 0 { // -1 = server hasn't reported it
		return 0, false
	}
	return info.Players, true
}

// cmNameSet is the lowercased set of case-master names across all areas, excluding ""/FREE; nil when there are none.
func (a *App) cmNameSet() map[string]bool {
	if a.activeState().sess == nil {
		return nil
	}
	var set map[string]bool
	for i := range a.activeState().sess.AreaInfo {
		cm := strings.TrimSpace(a.activeState().sess.AreaInfo[i].CM)
		if cm == "" || strings.EqualFold(cm, "FREE") {
			continue
		}
		for _, nm := range strings.Split(cm, ",") {
			nm = strings.ToLower(strings.TrimSpace(nm))
			if nm == "" {
				continue
			}
			if set == nil {
				set = map[string]bool{}
			}
			set[nm] = true
		}
	}
	return set
}

// playerRosterOrder returns the display order (indices into areaPlayers), recomputed on roster, sort or speaker change.
func (a *App) playerRosterOrder(speaker string) []int {
	scr := a.activeScreen()
	spk := ""
	if scr.playerSort == playerSortSpeaking {
		spk = speaker // only this mode depends on who's talking
	}
	if scr.playerOrder != nil && scr.playerOrderLen == len(a.rosterView()) &&
		scr.playerOrderSort == scr.playerSort && scr.playerOrderSpk == spk &&
		scr.playerOrderAt.Equal(a.rosterStamp()) {
		return scr.playerOrder
	}
	ord := scr.playerOrder[:0]
	if cap(ord) < len(a.rosterView()) {
		ord = make([]int, 0, len(a.rosterView()))
	}
	for i := range a.rosterView() {
		ord = append(ord, i)
	}
	a.sortRosterIdxs(ord, spk)
	scr.playerOrder = ord
	scr.playerOrderLen = len(a.rosterView())
	scr.playerOrderSort = scr.playerSort
	scr.playerOrderSpk = spk
	scr.playerOrderAt = a.rosterStamp()
	return ord
}

// sortRosterIdxs orders indices into areaPlayers in place by the current sort mode.
func (a *App) sortRosterIdxs(ord []int, spk string) {
	switch a.activeScreen().playerSort {
	case playerSortName:
		sort.SliceStable(ord, func(i, j int) bool {
			return strings.ToLower(rosterName(&a.rosterView()[ord[i]])) <
				strings.ToLower(rosterName(&a.rosterView()[ord[j]]))
		})
	case playerSortSpeaking:
		sort.SliceStable(ord, func(i, j int) bool { // speakers first; stable keeps parse order otherwise
			return rosterIsSpeaker(&a.rosterView()[ord[i]], spk) && !rosterIsSpeaker(&a.rosterView()[ord[j]], spk)
		})
	default: // playerSortUID
		sort.SliceStable(ord, func(i, j int) bool {
			return uidLess(a.rosterView()[ord[i]].uid, a.rosterView()[ord[j]].uid)
		})
	}
}

// rosterRow is one display row: a /gas area-group header (name and count) or a player (index into areaPlayers).
type rosterRow struct {
	header bool
	area   string // header: the area name
	count  int    // header: players in the group
	idx    int    // player: index into areaPlayers
}

// rosterMultiArea reports whether the roster spans two or more named areas, so the list groups by area.
func (a *App) rosterMultiArea() bool {
	first, seen := "", false
	for i := range a.rosterView() {
		ar := a.rosterView()[i].area
		if ar == "" {
			continue
		}
		if !seen {
			first, seen = ar, true
		} else if ar != first {
			return true
		}
	}
	return false
}

// playerRosterRows is the memoized display: flat for a single area, an area header before each group for a /gas.
func (a *App) playerRosterRows(speaker string) []rosterRow {
	scr := a.activeScreen()
	spk := ""
	if scr.playerSort == playerSortSpeaking {
		spk = speaker
	}
	if scr.playerRows != nil && scr.playerRowsLen == len(a.rosterView()) &&
		scr.playerRowsSort == scr.playerSort && scr.playerRowsAreaSort == scr.playerAreaSort &&
		scr.playerRowsSpk == spk && scr.playerRowsAt.Equal(a.rosterStamp()) &&
		scr.playerRowsAreaAt.Equal(a.activeScreen().areaListAt) { // a /gas refresh changes the default area order
		return scr.playerRows
	}
	rows := scr.playerRows[:0]
	if !a.rosterMultiArea() {
		for _, idx := range a.playerRosterOrder(speaker) {
			rows = append(rows, rosterRow{idx: idx})
		}
	} else {
		order := make([]string, 0, 8) // areas in first-seen (parse) order
		groups := map[string][]int{}
		for i := range a.rosterView() {
			ar := a.rosterView()[i].area
			if _, ok := groups[ar]; !ok {
				order = append(order, ar)
			}
			groups[ar] = append(groups[ar], i)
		}
		if scr.playerAreaSort == areaSortGas {
			a.applyGasAreaOrder(order, groups) // default: current area first, then the server's /gas order
		} else {
			sortAreaOrder(order, groups, scr.playerAreaSort) // A→Z or most-populated
		}
		for _, ar := range order {
			idxs := groups[ar]
			a.sortRosterIdxs(idxs, spk)
			rows = append(rows, rosterRow{header: true, area: ar, count: len(idxs)})
			for _, idx := range idxs {
				rows = append(rows, rosterRow{idx: idx})
			}
		}
	}
	scr.playerRows = rows
	scr.playerRowsLen, scr.playerRowsSort, scr.playerRowsAreaSort, scr.playerRowsSpk, scr.playerRowsAt, scr.playerRowsAreaAt =
		len(a.rosterView()), scr.playerSort, scr.playerAreaSort, spk, a.rosterStamp(), a.activeScreen().areaListAt
	return rows
}

// areaCurrentDefault is the stock current-area highlight; Settings recolours it.
var areaCurrentDefault = sdl.Color{R: 74, G: 201, B: 108, A: 255}

// areaHighlightWashAlpha tints the whole current-area row with the highlight colour at this alpha.
const areaHighlightWashAlpha = 56

// areaHighlightCol resolves the current-area colour: the user's hex pref, or the stock green when unset or malformed.
func (a *App) areaHighlightCol() sdl.Color {
	if c, ok := parse.HexColor(a.d.Prefs.Load().AreaHighlightHex); ok {
		col := sdl.Color(c)
		return col
	}
	return areaCurrentDefault
}

// noAreaID marks a header whose area name did not resolve against the server's list, so no room id is drawn.
const noAreaID = -1

// roomIdentity formats an area's name and server room id, either of which may be missing: "Lobby  ·  ID 0".
func roomIdentity(name string, id int, hasID bool) string {
	switch {
	case hasID && name != "":
		return name + "  ·  ID " + strconv.Itoa(id)
	case hasID:
		return "ID " + strconv.Itoa(id)
	default:
		return name
	}
}

// areaHeaderText is a group header's label: the area name, its server room id when known, and the player count.
func areaHeaderText(name string, areaID, count int) string {
	if name == "" {
		name = "(unnamed area)"
	}
	return roomIdentity(name, areaID, areaID != noAreaID) + "  ·  " + strconv.Itoa(count) + " player(s)"
}

// drawAreaHeaderRow draws a /gas area-group header, clickable to jump there; inert with no live session.
func (a *App) drawAreaHeaderRow(id uikit.WidgetID, hr rosterRow, r sdl.Rect) {
	c := a.ctx
	c.Draw.Fill(r, uikit.ColPanelHi)
	// The current area floats to the top of the /gas order, so mark it with a row wash, edge bar and "(current)".
	current := a.activeState().sess != nil && hr.area != "" && hr.area == a.myAreaName()
	nameCol := uikit.ColText
	switch {
	case current:
		hi := a.areaHighlightCol()
		c.Draw.Fill(r, sdl.Color{R: hi.R, G: hi.G, B: hi.B, A: areaHighlightWashAlpha})
		nameCol = hi
		c.Draw.Fill(sdl.Rect{X: r.X, Y: r.Y, W: 3, H: r.H}, hi)
		c.Text.LabelClipped(r.X+r.W-120, r.Y+6, 116, "(current)", hi)
	case a.activeState().sess != nil && hr.area != "":
		if c.Input.Hovering(r) {
			c.Draw.Border(r, uikit.ColAccent)
		}
		if c.Input.Pressable(id.With("r"), r, uikit.PressOpts{}).Clicked { // press+release in-row, so a drag-in release can't jump areas
			a.jumpToArea(hr.area)
		}
		c.Text.LabelClipped(r.X+r.W-120, r.Y+6, 116, "click to jump →", uikit.ColTextDim)
	}
	// The header is part of the roster, so it takes the roster's font.
	font := a.elemFont(uikit.ElemPlayerList, a.playerPct)
	areaID := noAreaID
	if id, ok := a.areaIDByName(hr.area); ok {
		areaID = id // live lookup: an FA refresh renumbers the list without rebuilding the roster memo
	}
	base := areaHeaderText(hr.area, areaID, hr.count)
	maxW := r.W - 132
	c.Text.LabelClippedFont(font, r.X+8, r.Y+6, maxW, base, nameCol, false)

	// Looked up every frame, never memoized with playerRosterRows: its key misses areaInfoSeq, so an ARUP-only change
	// such as a lock would leave a stale string. The status text and colours are the Areas tab's.
	if info, ok := a.areaInfoByName(hr.area); ok {
		if extra := arupStatusText(info); extra != "" {
			extraCol := uikit.ColTextDim
			switch {
			case strings.EqualFold(info.Lock, "LOCKED"):
				extraCol = areaLockedBorder
			case info.Status != "" && !strings.EqualFold(info.Status, "IDLE"):
				extraCol = areaStatusColor(info.Status)
			}
			if usedW, ok := c.Text.FontWidth(font, base, false); ok && usedW < maxW {
				c.Text.LabelClippedFont(font, r.X+8+usedW, r.Y+6, maxW-usedW, extra, extraCol, false)
			}
		}
	}
}

// drawCurrentAreaStatusStrip draws the flat roster's room identity (name + id) and its ARUP status line, both
// read live as drawAreaHeaderRow explains. Blank only before the session resolves an area.
func (a *App) drawCurrentAreaStatusStrip(r sdl.Rect) {
	c := a.ctx
	name := a.myAreaName()
	info, hasInfo := a.areaInfoByName(name)
	id, hasID := a.areaIDByName(name)
	line := roomIdentity(name, id, hasID)
	extra := ""
	if hasInfo {
		extra = arupStatusText(info)
	}
	if line == "" {
		line = strings.TrimPrefix(extra, "  ·  ") // no headline: drop the orphaned separator
	} else {
		line += extra
	}
	if line == "" {
		return
	}
	col := uikit.ColTextDim
	switch {
	case hasInfo && strings.EqualFold(info.Lock, "LOCKED"):
		col = areaLockedBorder
	case hasInfo && info.Status != "" && !strings.EqualFold(info.Status, "IDLE"):
		col = areaStatusColor(info.Status)
	}
	c.Text.LabelClippedFont(a.elemFont(uikit.ElemPlayerList, a.playerPct), r.X, r.Y+3, r.W, line, col, false)
}

// jumpToArea transfers us to area by name through the music list (MC#<area name>#<char id>).
// The optimistic local updates live here so that every jump entry point moves the local selection identically.
func (a *App) jumpToArea(area string) {
	if a.activeState().sess == nil || area == "" {
		return
	}
	// Keep the header in view until expiry, so the Players tab follows the row after the server reorders the roster.
	a.activeScreen().areaJumpFollow = area
	a.activeScreen().areaJumpFollowUntil = a.wallNow().Add(areaJumpFollowWindow)
	a.switchAreaScrollback(area)   // per-area IC log (opt-in) — before curArea moves (it keys the outgoing log on the OLD curArea)
	a.activeState().curArea = area // optimistic local selection (Rich Presence, best-effort — myAreaName still prefers the server echo)
	a.updatePresence()
	a.activeState().sess.RequestMusic(area)
	// Wipe the stage on our own jump: Athena/Nyathena send a one-field BN, which the reducer's arity test would
	// not wipe on, leaving the old sprite and chatbox up. Server-pushed moves still rely on BN arity, like AO2.
	if a.activeState().room != nil {
		a.activeState().room.WipeStage()
	}
	a.activeScreen().wtceName, a.activeScreen().evShowImg = "", ""
	a.activeState().sess.Testimony = false // the wipe above drops the badge with the stage
	a.activeState().sess.LastIC = nil      // ...so tabbing back can't re-stage the area we just left
	a.toast.Show(clampLine("Jumping to "+area+"…"), a.wallNow())
}

// toggleServerIgnore adds or removes a name from this server's ignore list, matched by showname, else character.
func (a *App) toggleServerIgnore(name string) {
	if a.activeState().serverKey == "" || strings.TrimSpace(name) == "" {
		return
	}
	ignored := a.d.Prefs.Load().ServerIgnored(a.activeState().serverKey)
	out := ignored[:0]
	removed := false
	for _, n := range ignored {
		if strings.EqualFold(strings.TrimSpace(n), name) {
			removed = true
			continue
		}
		out = append(out, n)
	}
	if !removed {
		out = append(out, name)
	}
	a.d.Prefs.SetServerIgnored(a.activeState().serverKey, out)
	if removed {
		a.toast.Show(clampLine("Unignored "+name+" — their messages show again"), a.wallNow())
	} else {
		a.toast.Show(clampLine("Ignoring "+name+" — hiding their IC + OOC"), a.wallNow())
	}
}

// rosterName is the recognisable display name: showname, else OOC name, else character.
func rosterName(p *areaPlayer) string {
	if p.showname != "" {
		return p.showname
	}
	if p.ooc != "" {
		return p.ooc
	}
	return p.name
}

// rosterIsSpeaker reports whether p matches the lowercased current speaker name.
func rosterIsSpeaker(p *areaPlayer, spk string) bool {
	return spk != "" && (strings.EqualFold(p.showname, spk) || strings.EqualFold(p.name, spk))
}

// uidLess orders two UID strings numerically, falling back to lexical for a non-numeric id.
func uidLess(x, y string) bool {
	nx, ex := strconv.Atoi(x)
	ny, ey := strconv.Atoi(y)
	if ex == nil && ey == nil {
		return nx < ny
	}
	return x < y
}
