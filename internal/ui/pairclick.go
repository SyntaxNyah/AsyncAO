package ui

// Click-to-pair: a shortcut for the OOC command `/pair <UID>` (tsuserver family). IC packets carry only the
// character, so the UID comes from the /getarea list (parsed in pushOOC), with manual entry as the fallback;
// the UID is pre-filled only on a confident match.

import (
	"strconv"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// pairPartnersCap bounds the per-tab pair-tracking map (hard rule 4).
const pairPartnersCap = 256

// notePairPartner records or clears a speaker's pair partner from an IC message, for the opt-in player-list chip.
// Keyed by lowercased character (the MS wire identity, as friends/ignore are).
func (a *App) notePairPartner(s *sessionState, behind *courtTab, m *protocol.ChatMessage) {
	if m == nil {
		return
	}
	char := strings.ToLower(strings.TrimSpace(m.CharName))
	if char == "" {
		return
	}
	scr := a.screenForTabState(s, behind)
	if m.Pair.Active() {
		if scr.pairPartners == nil {
			scr.pairPartners = make(map[string]string)
		}
		if _, ok := scr.pairPartners[char]; !ok && len(scr.pairPartners) >= pairPartnersCap {
			return // bounded: don't grow past the cap with new speakers
		}
		scr.pairPartners[char] = strings.TrimSpace(m.Pair.Name)
	} else if scr.pairPartners != nil {
		delete(scr.pairPartners, char) // a solo line clears their pairing
	}
}

// pairPartnerOf returns the partner a roster player is paired with ("" = none), matched by lowercased character.
func (a *App) pairPartnerOf(p *areaPlayer) string {
	if len(a.activeScreen().pairPartners) == 0 || p.name == "" {
		return ""
	}
	return a.activeScreen().pairPartners[strings.ToLower(p.name)]
}

// areaPlayer is one parsed /getarea player, one row per UID (two "Spectator" rows are two people). ipid is mod-only
// data, never persisted or logged. area is from a /gas block ("" for a header-less /ga).
type areaPlayer struct{ uid, name, showname, ooc, ipid, area string }

// areaPlayersCap bounds the parsed /getarea picker.
const areaPlayersCap = 200

// parseAreaLine parses a /getarea row "[<uid>] <name>" (optional trailing "(showname)") into the UID map and
// picker list. Server formats vary, so a miss is fine. Called per OOC line, so no regexp.
func (a *App) parseAreaLine(line string) {
	s := strings.TrimSpace(line)
	// Find the first "[<digits>]"; a server may put a "[Title]" tag first, so scan past non-numeric brackets.
	for i := 0; i < len(s); i++ {
		if s[i] != '[' {
			continue
		}
		rel := strings.IndexByte(s[i+1:], ']')
		if rel < 1 {
			continue
		}
		end := i + 1 + rel
		uid := s[i+1 : end]
		if _, err := strconv.Atoi(uid); err != nil {
			continue // "[Title]" etc. — keep looking for "[<digits>]"
		}
		name := strings.TrimSpace(s[end+1:])
		if name == "" {
			return
		}
		a.activeScreen().areaLastUID = uid // a following "Showname:" line aliases to this player
		a.addAreaPlayer(name, uid)
		return
	}
}

// addAreaPlayer records one roster row per UID plus a lossy name-to-uid entry (last writer wins) for double-click.
func (a *App) addAreaPlayer(name, uid string) {
	// Akashi's mod /getarea packs everything on one line: "<char> (<showname>) (<ipid>): <ooc name>" (parts optional).
	// Peel ": ooc", "(ipid)" and a leading "(showname)/(pos)" to leave the bare character, the CharsCheck merge key.
	// tsuserver's separate Showname:/OOC:/IPID: lines still fill in via setAreaField.
	var showname, ipid, ooc string
	if i := strings.LastIndex(name, "): "); i >= 0 { // "(ipid): ooc" tail (mod view)
		ooc = strings.TrimSpace(name[i+3:])
		name = name[:i+1] // keep through the ")" of "(ipid)"
		if j := strings.LastIndexByte(name, '('); j >= 0 {
			ipid = strings.TrimSpace(strings.TrimRight(name[j+1:], ")"))
			name = name[:j]
		}
	}
	if i := strings.LastIndexByte(name, '('); i > 0 { // a remaining "(showname)" / "(pos)"
		showname = strings.TrimSpace(strings.Trim(name[i:], "()"))
		name = name[:i]
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	if a.activeScreen().pairAreaReset { // a fresh /getarea: start the roster over (replace, never accumulate)
		a.activeScreen().areaUIDs = nil
		a.activeScreen().areaPlayers = a.activeScreen().areaPlayers[:0]
		a.drawingPane().clearPlayerIconPages() // re-resolve icons: a same-length new roster reuses indices
		a.activeScreen().pairAreaReset = false
		a.activeScreen().areaListAt = a.now()
	}
	if a.activeScreen().areaUIDs == nil {
		a.activeScreen().areaUIDs = map[string]string{}
	}
	a.activeScreen().areaUIDs[strings.ToLower(name)] = uid
	if showname != "" {
		a.activeScreen().areaUIDs[strings.ToLower(showname)] = uid // IC name → UID for the pair auto-fill
	}
	if len(a.activeScreen().areaPlayers) < areaPlayersCap {
		a.activeScreen().areaPlayers = append(a.activeScreen().areaPlayers, areaPlayer{uid: uid, name: name, showname: showname, ooc: ooc, ipid: ipid, area: a.activeScreen().areaCurName})
	}
}

// setAreaField attaches a Showname/OOC/IPID value to the most recent player row.
func (a *App) setAreaField(field, val string) {
	val = strings.TrimSpace(val)
	n := len(a.activeScreen().areaPlayers)
	if val == "" || n == 0 || a.activeScreen().areaPlayers[n-1].uid != a.activeScreen().areaLastUID {
		return
	}
	switch field {
	case "showname":
		a.activeScreen().areaPlayers[n-1].showname = val
		a.activeScreen().areaUIDs[strings.ToLower(val)] = a.activeScreen().areaLastUID // the IC name → UID, for auto-fill
	case "ooc":
		a.activeScreen().areaPlayers[n-1].ooc = val
	case "ipid":
		a.activeScreen().areaPlayers[n-1].ipid = val
	}
}

// parseAreaBlock parses a /getarea payload. The first "----" divider REPLACES the roster (servers recycle UIDs, so
// accumulating would mispair); later dividers are a /gas's extra areas and accumulate. After a divider come the area
// name, a skipped "N players online." line, then "[uid]" rows with their field lines. Fast-rejects ordinary chat.
func (a *App) parseAreaBlock(text string) {
	low := strings.ToLower(text)
	if !strings.ContainsRune(text, '[') && !strings.Contains(low, "showname") && !strings.Contains(low, "players online") {
		return
	}
	wantShowname := false
	firstArea := true       // first block REPLACES; a /gas's later blocks accumulate
	expectAreaName := false // the line right after a divider names the area
	for _, line := range strings.Split(text, "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "----") { // area divider (/ga: one; /gas: one per non-empty area)
			if firstArea {
				a.activeScreen().pairAreaReset = true // the next "[uid]" starts a clean roster + stamps the time
				firstArea = false
			}
			a.activeScreen().areaCurName = "" // the name line below sets it ("" = a nameless block)
			expectAreaName = true
			wantShowname = false
			continue
		}
		if expectAreaName {
			expectAreaName = false
			if isAreaNameLine(t) { // "Lobby:" / "Pizza Room 3:" — tags the players that follow
				a.activeScreen().areaCurName = strings.TrimSpace(strings.TrimSuffix(t, ":"))
				continue
			}
			// else fall through: a nameless block, or the "N empty area(s) hidden." footer
		}
		if isPlayerCountLine(t) { // "13 players online." — informational, not a player
			continue
		}
		if wantShowname { // the line right after a bare "Showname:" is the name
			wantShowname = false
			if t != "" {
				a.setAreaField("showname", t)
				continue
			}
		}
		switch lt := strings.ToLower(t); {
		case strings.HasPrefix(lt, "showname:"):
			if name := strings.TrimSpace(t[len("showname:"):]); name != "" {
				a.setAreaField("showname", name) // inline "Showname: X"
			} else {
				wantShowname = true // bare "Showname:" → the next line
			}
		case strings.HasPrefix(lt, "ooc:"):
			a.setAreaField("ooc", t[len("ooc:"):])
		case strings.HasPrefix(lt, "ipid:"):
			a.setAreaField("ipid", t[len("ipid:"):])
		default:
			a.parseAreaLine(line) // "[uid] name" sets areaLastUID + adds the roster row
		}
	}
}

// isAreaNameLine spots a /gas area-name line ("Lobby:"): ends in ":" and is not a per-player field label.
func isAreaNameLine(t string) bool {
	if t == "" || !strings.HasSuffix(t, ":") {
		return false
	}
	low := strings.ToLower(t)
	return !strings.HasPrefix(low, "showname:") && !strings.HasPrefix(low, "ooc:") && !strings.HasPrefix(low, "ipid:")
}

// isPlayerCountLine spots the "N players online." line under each area name.
func isPlayerCountLine(t string) bool {
	low := strings.ToLower(t)
	return strings.Contains(low, "players online") || strings.Contains(low, "player online")
}

// looksLikeAreaList reports whether an OOC payload is a /getarea reply, so it never fires your own callword.
func looksLikeAreaList(text string) bool {
	t := strings.ToLower(strings.TrimSpace(text))
	if strings.Contains(t, "players online") ||
		strings.HasPrefix(t, "showname:") || strings.HasPrefix(t, "ooc:") || strings.HasPrefix(t, "ipid:") {
		return true
	}
	for i := 0; i < len(text); i++ { // a "[<digits>] name" roster line (past any "[Title]")
		if text[i] != '[' {
			continue
		}
		if j := strings.IndexByte(text[i+1:], ']'); j >= 1 {
			if _, err := strconv.Atoi(strings.TrimSpace(text[i+1 : i+1+j])); err == nil {
				return true
			}
		}
	}
	return false
}

// openPairPopup opens the popup for char, pre-filling the UID only on a confident /getarea name match.
func (a *App) openPairPopup(char string) {
	a.activeScreen().pairPopupOpen = true
	a.activeScreen().pairPopupChar = char
	a.activeScreen().pairPopupUID = a.activeScreen().areaUIDs[strings.ToLower(strings.TrimSpace(char))]
	a.activeScreen().pairListScroll = 0
}

// Pair-popup geometry: the floatWin default.
const (
	pairPopPanelDefW = int32(470)
	pairPopPanelDefH = int32(400)
	pairPopPanelMinW = int32(360) // the UID field + Send, and the three fetch-command buttons
	pairPopPanelMinH = int32(260) // header rows + a couple of roster rows worth of list
)

// pairPopPanelRect is the panel's screen rect: seeded from its persisted layout, clamped on-screen after first open.
func (a *App) pairPopPanelRect(w, h int32) sdl.Rect {
	if r, ok := a.seedPanelFromSlot(&a.pairPopWin, slotPanelPairPop, pairPopPanelDefW, pairPopPanelDefH, pairPopPanelMinW, pairPopPanelMinH, w, h); ok {
		return r
	}
	return a.pairPopWin.rect(pairPopPanelDefW, pairPopPanelDefH, pairPopPanelMinW, pairPopPanelMinH, w, h)
}

// drawPairPopup is the click-to-pair surface: target, editable UID box + Send, a Refresh that runs /getarea, and a
// clickable roster. A non-blocking floatWin, so the OOC log and the player to pair with stay visible.
func (a *App) drawPairPopup(w, h int32, pressed *bool) {
	c := a.ctx
	wasActive := a.pairPopWin.dragging || a.pairPopWin.resizing // detect the drag/resize-end frame for slot persistence
	panel := a.pairPopPanelRect(w, h)
	pw := panel.W
	c.Draw.Fill(panel, uikit.ColPanel)
	c.Draw.Border(panel, uikit.ColAccent)
	c.Draw.Fill(sdl.Rect{X: panel.X, Y: panel.Y, W: panel.W, H: floatTitleH}, uikit.ColPanelHi)
	c.Text.Heading(panel.X+pad, panel.Y+6, "Pair via /pair <UID>", uikit.ColText)
	closeB := sdl.Rect{X: panel.X + pw - 74 - pad, Y: panel.Y + 4, W: 74, H: btnH}
	if c.Widgets.Button(uikit.ID("App.drawPairPopup/Close"), closeB, "Close") {
		a.activeScreen().pairPopupOpen = false
		return
	}
	a.floatWinDrag(&a.pairPopWin, sdl.Rect{X: panel.X, Y: panel.Y, W: closeB.X - panel.X - 4, H: floatTitleH}, pressed)
	grip := sdl.Rect{X: panel.X + panel.W - floatGripSz, Y: panel.Y + panel.H - floatGripSz, W: floatGripSz, H: floatGripSz}
	a.floatWinResize(&a.pairPopWin, grip, panel, pairPopPanelMinW, pairPopPanelMinH, pressed)
	a.ctx.Widgets.ResizeGrip(grip)
	if wasActive && !a.pairPopWin.dragging && !a.pairPopWin.resizing { // drag/resize just ended → remember where
		a.persistPanelSlot(slotPanelPairPop, panel, w, h)
	}
	x := panel.X + 18
	y := panel.Y + floatTitleH + 10
	if a.activeScreen().pairPopupChar != "" {
		c.Text.LabelClipped(x, y, pw-36, "Clicked: "+a.activeScreen().pairPopupChar, uikit.ColTextDim)
		y += 22
	}
	// Reliable core: an editable UID + Send, pre-filled only on a confident match.
	c.Text.Label(x, y+5, "UID:", uikit.ColTextDim)
	a.activeScreen().pairPopupUID, _ = c.Fields.TextField(uikit.ID("pairuid"), sdl.Rect{X: x + 40, Y: y, W: 150, H: fieldH}, a.activeScreen().pairPopupUID, "client id")
	uid := strings.TrimSpace(a.activeScreen().pairPopupUID)
	if c.Widgets.Button(uikit.ID("App.drawPairPopup/Send /pair"), sdl.Rect{X: x + 200, Y: y, W: 120, H: btnH}, "Send /pair") && uid != "" {
		a.queueOOCLines([]string{"/pair " + uid})
		a.warnLine = clampLine("Sent /pair " + uid + " (pairs on servers that support it).")
		a.warnAt = a.now()
		a.activeScreen().pairPopupOpen = false
		return
	}
	y += fieldH + 10
	// Fetch the roster; some servers only have the /ga alias, so offer all three. The reply is parsed regardless.
	c.Text.Label(x, y+5, "Fetch list:", uikit.ColTextDim)
	bx := x + 78
	for _, cmd := range []string{"/ga", "/gas", "/getarea"} {
		bw := c.Text.Width(cmd) + 16
		if c.Widgets.Button(uikit.ID("App.drawPairPopup").With(cmd), sdl.Rect{X: bx, Y: y, W: bw, H: btnH}, cmd) {
			a.activeScreen().pairAreaReset = true
			a.queueOOCLines([]string{cmd})
			a.warnLine = clampLine("Sent " + cmd + " — the roster fills from the reply.")
			a.warnAt = a.now()
		}
		bx += bw + 6
	}
	y += btnH + 10
	c.Text.LabelClipped(x, y, pw-36, "Players parsed from the area list: "+strconv.Itoa(len(a.activeScreen().areaPlayers)), uikit.ColTextDim)
	y += 20
	// The roster takes the remaining height, clear of the resize grip.
	a.drawPairPlayerList(sdl.Rect{X: x, Y: y, W: pw - 36, H: panel.Y + panel.H - y - 20})
}

// drawPairPlayerList renders the roster as a clickable list; each row carries the real UID, so no name match is needed.
func (a *App) drawPairPlayerList(r sdl.Rect) {
	c := a.ctx
	scr := a.activeScreen()
	if len(a.activeScreen().areaPlayers) == 0 {
		c.Text.LabelClipped(r.X+2, r.Y+4, r.W-4, "No area data yet — run /ga, /gas, or hit Refresh; or type the UID above.", uikit.ColTextDim)
		return
	}
	if a.playerPct < config.MinLogScalePercent { // uninit / stale → match the log
		a.playerPct = a.logPct
	}
	lineH := int32(24) * int32(a.playerPct) / 100
	a.zoomWheel(r, &a.playerPct, config.MinLogScalePercent, config.MaxLogScalePercent) // Ctrl+wheel zooms text
	if !c.Input.Ctrl() {
		scr.pairListScroll -= c.Input.WheelIn(r) * uikit.ScrollStepPx
	}
	contentH := int32(len(a.activeScreen().areaPlayers)) * lineH
	track := sdl.Rect{X: r.X + r.W - uikit.ScrollBarW, Y: r.Y, W: uikit.ScrollBarW, H: r.H}
	scr.pairListScroll = c.Widgets.VScrollbar(uikit.ID("pairlist"), track, scr.pairListScroll, contentH, r.H)
	clipPrev := c.Draw.PushClip(r)
	defer c.Draw.PopClip(clipPrev)
	rowY := r.Y - scr.pairListScroll
	rowW := r.W - uikit.ScrollBarW - 6
	for _, p := range a.activeScreen().areaPlayers {
		if rowY > r.Y+r.H {
			break
		}
		if rowY >= r.Y-lineH {
			row := sdl.Rect{X: r.X, Y: rowY, W: rowW, H: lineH - 3}
			press := c.Input.Pressable(uikit.ID("App.drawPairPlayerList/row").With(p.uid), row, uikit.PressOpts{})
			if press.Hover {
				c.Draw.Fill(row, uikit.ColPanelHi)
			}
			if press.Clicked {
				a.activeScreen().pairPopupUID = p.uid
				a.activeScreen().pairPopupChar = p.name
				if p.showname != "" {
					a.activeScreen().pairPopupChar = p.showname // recognise them by the IC name
				}
			}
			label := "[" + p.uid + "]  " + p.name
			if p.showname != "" && !strings.EqualFold(p.showname, p.name) {
				label = "[" + p.uid + "]  " + p.showname + "  ·  " + p.name // showname first (the IC name)
			}
			c.Text.LabelClippedFont(c.Fonts.LogFor(a.playerPct, label), row.X+6, row.Y+4, row.W-12, label, uikit.ColText, false)
		}
		rowY += lineH
	}
}
