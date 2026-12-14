package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// The server list screen around the list: the bar at the top, the red strip below it and the line at the bottom.

const (
	serverBarH        int32 = 36
	serverStripH      int32 = 42
	serverFooterH     int32 = 38
	serverColumnsH    int32 = 26
	serverPadWide     int32 = 16
	serverPadNarrow   int32 = 12
	serverBarButtonH  int32 = 26
	serverBarButtonW  int32 = 36
	serverFormButtonH int32 = 32
	serverSearchW     int32 = 280
	serverSearchWMin  int32 = 120
	serverLastNameW   int32 = 180
	serverGap         int32 = 8
	serverBarGap      int32 = 20
	serverSmallIcon   int32 = 14
	serverFanatW      int32 = 106
	serverFactsGap    int32 = 18
)

// drawLobby draws the server list, the first screen.
func (a *App) drawLobby(w, h int32) {
	a.pollLobbyFetch()
	c, list := a.ctx, &a.lobby
	a.ward.accent = rgbColor(a.d.Prefs.Load().WardrobeAccentRGB())
	defer c.popPanelFont(c.pushPanelFont(c.ListFont(serverListFontPct)))
	if a.d.Prefs.Load().PlainLobby {
		c.Fill(sdl.Rect{W: w, H: h}, lcPanel)
	} else {
		a.drawScreenBackdrop(w, h, "lobbybackground")
	}
	isNarrow, pad := w < serverNarrowW, serverPadWide
	if isNarrow {
		pad = serverPadNarrow
	}
	bar := sdl.Rect{Y: a.topChromeH(), W: w, H: serverBarH}
	footer := sdl.Rect{Y: h - serverFooterH, W: w, H: serverFooterH}
	strip := sdl.Rect{Y: bar.Y + bar.H, W: w}
	if a.updateServerStrip() {
		strip.H = serverStripH
	}
	head := sdl.Rect{X: pad, Y: strip.Y + strip.H, W: w - 2*pad, H: serverColumnsH}
	view := sdl.Rect{Y: head.Y + head.H, W: w, H: max(footer.Y-head.Y-head.H, 0)}

	a.layOutServers(head.W, isNarrow)
	a.handleServerKeys()
	a.dragServers(view, view.Y-list.scroll)
	a.layOutServers(head.W, isNarrow)
	a.showMarkedServer(view.H)
	list.scroll = a.toolScroll("servers", sdl.Rect{Y: view.Y, W: w - 2, H: view.H}, list.scroll, list.height)

	a.drawServerBar(bar, pad, isNarrow)
	if strip.H > 0 {
		a.drawServerStrip(strip, pad)
	}
	cols := serverColumnsFor(pad, head.W, isNarrow)
	textY := head.Y + (head.H-a.wardLineH())/2
	c.Label(cols.name.x, textY, "Server", lcQuiet)
	c.Label(cols.about.x, textY, "About", lcQuiet)
	c.Label(cols.players.right()-c.TextWidth("Players"), textY, "Players", lcQuiet)

	prev, had := c.pushClip(view)
	a.drawServerRows(sdl.Rect{X: pad, Y: view.Y - list.scroll, W: head.W, H: list.height}, view, cols, isNarrow)
	c.popClip(prev, had)
	a.drawServerFooter(footer, pad, isNarrow)
	a.doServerPress()
}

// showMarkedServer scrolls the marked row into view when something asked for it.
func (a *App) showMarkedServer(viewH int32) {
	list := &a.lobby
	if !list.wantShow {
		return
	}
	list.wantShow = false
	row := list.row(list.sel)
	if row == nil {
		return
	}
	if bottom := row.y + row.h + serverRowPad; bottom > list.scroll+viewH {
		list.scroll = bottom - viewH
	}
	if row.y-serverCardGap < list.scroll {
		list.scroll = max(row.y-serverCardGap, 0)
	}
}

func (a *App) drawServerBar(r sdl.Rect, pad int32, isNarrow bool) {
	c, list, midY := a.ctx, &a.lobby, r.Y+r.H/2
	c.Fill(r, mixColor(lcPanel, a.ward.accent, serverMixBar))
	c.Fill(sdl.Rect{Y: r.Y + r.H - 1, W: r.W, H: 1}, mixColor(lcPanel, a.ward.accent, serverMixBarLine))
	x := pad
	if c.fontBig != nil {
		const title = "AsyncAO"
		c.LabelClippedFont(c.fontBig, x, midY-int32(c.fontBig.Height())/2, r.W, title, wcText)
		w, _ := c.fontTextWidth(c.fontBig, title)
		x += w
	}

	reload := sdl.Rect{X: r.W - pad - serverBarButtonW, Y: midY - serverBarButtonH/2, W: serverBarButtonW, H: serverBarButtonH}
	look := a.outlineLook(true)
	if a.lobbyFetching {
		look = a.joiningLook()
	}
	if a.serverButton(reload, "", look, false) && !a.lobbyFetching {
		list.press(serverReload, nil)
	}
	a.drawServerIcon(iconShapeRefresh, reload, serverIcon+2, look.ink)
	c.Tooltip(reload, "Load the list again")

	search := sdl.Rect{X: reload.X - serverGap - serverSearchW, Y: reload.Y, W: serverSearchW, H: serverBarButtonH}
	if isNarrow {
		search.X = x + serverBarGap
		search.W = max(reload.X-serverGap-search.X, serverSearchWMin)
	} else {
		x += 2 * serverGap
		x += c.Label(x, midY-a.wardLineH()/2, list.count, lcDim) + serverBarGap
		a.drawLastServer(x, search.X-serverBarGap, midY, true)
	}
	a.drawServerSearch(search)
}

func (a *App) drawServerSearch(r sdl.Rect) {
	c, list, midY := a.ctx, &a.lobby, r.Y+r.H/2
	edge := lcLine
	if c.focusID == serverSearchID {
		edge = a.ward.accent
	}
	c.RoundRect(r, a.wardRad(wardRadSeg), 1, lcInset, edge)
	a.drawServerIcon(iconShapeSearch, sdl.Rect{X: r.X + serverGap, Y: r.Y, W: serverSmallIcon, H: r.H}, serverSmallIcon, lcDim)
	field := sdl.Rect{X: r.X + serverGap + serverSmallIcon + 2, Y: r.Y + 1, W: r.W - 2*serverGap - serverSmallIcon, H: r.H - 2}
	if list.search != "" {
		field.W -= serverBarButtonH
		a.serverClose(r.X+r.W-serverBarButtonH, midY, serverClearSearch)
	}
	search, _ := c.TextFieldBare(serverSearchID, field, list.search, "Search servers")
	a.setSearch(search)
}

// drawLastServer draws the last server with its button between x and right, when there is room.
func (a *App) drawLastServer(x, right, midY int32, hasLead bool) {
	const lead = "Last server"
	c, list := a.ctx, &a.lobby
	_, url := a.d.Prefs.Load().LastServer()
	if url == "" || list.strip.isOn {
		return
	}
	label, look := "Join again", a.outlineLook(true)
	switch {
	case a.isJoining(url):
		label, look = "Joining…", a.joiningLook()
	case a.tabToGoTo(url) >= 0:
		label = "Go to tab"
	}
	face, textY := c.chromeFace(), midY-a.wardLineH()/2
	nameW, _ := c.fontTextWidthWeight(face, list.lastName, true)
	buttonW := a.serverButtonW(label)
	if hasLead {
		leadW := c.TextWidth(lead) + serverGap
		if x+serverBarGap+leadW+nameW+serverGap+buttonW > right {
			return
		}
		c.Fill(sdl.Rect{X: x, Y: midY - serverBarButtonH/2, W: 1, H: serverBarButtonH}, lcLineHi)
		x += serverBarGap
		c.Label(x, textY, lead, lcDim)
		x += leadW
	}
	nameW = min(nameW, right-x-serverGap-buttonW)
	c.LabelClippedFontWeight(face, x, textY, nameW, list.lastName, wcText, true)
	if a.serverButton(sdl.Rect{X: x + nameW + serverGap, Y: midY - serverBarButtonH/2, W: buttonW, H: serverBarButtonH}, label, look, false) {
		list.press(serverJoinLast, nil)
	}
}

func (a *App) isJoining(url string) bool { return a.dial != nil && a.dial.url == url && url != "" }

// serverStripState is what the red strip under the bar is written from.
type serverStripState struct {
	err, badField, name string
	isRetry             bool
	// seconds is the time to the next try, 0 while it is trying.
	seconds int
}

type serverStripText struct {
	serverStripState
	isOn        bool
	text, again string
	canJoin     bool
}

// updateServerStrip writes the red strip again when its sources changed, and reports whether it is shown.
func (a *App) updateServerStrip() bool {
	strip := &a.lobby.strip
	next := serverStripState{err: a.connErr, badField: a.lobby.badField, name: a.lastConnName, isRetry: !a.autoReconnectAt.IsZero()}
	if next.isRetry && a.dial == nil {
		next.seconds = max(int((a.autoReconnectAt.Sub(a.now())+time.Second-1)/time.Second), 1)
	}
	if next == strip.serverStripState {
		return strip.isOn
	}
	text := ""
	switch {
	case next.badField != "":
		text = "That is not an address. Write it like 127.0.0.1:50001 or wss://example.com:443."
	case next.isRetry && next.seconds == 0:
		text = "Connection to " + next.name + " lost. Trying again now."
	case next.isRetry:
		text = fmt.Sprintf("Connection to %s lost. Trying again in %d s.", next.name, next.seconds)
	case next.err != "":
		text = a.connErrLabel()
	}
	again := "Join again"
	switch {
	case next.isRetry:
		again = "Join now"
	case !strings.Contains(text, next.name):
		name, _ := a.ctx.cutText(next.name, serverLastNameW, false)
		again = "Join " + name + " again"
	}
	*strip = serverStripText{serverStripState: next, isOn: text != "", text: text, again: again, canJoin: next.badField == "" && a.lastConnURL != ""}
	return strip.isOn
}

func (a *App) drawServerStrip(r sdl.Rect, pad int32) {
	c, list, midY := a.ctx, &a.lobby, r.Y+r.H/2
	strip := &list.strip
	c.Fill(r, mixColor(lcPanel, wcDanger, serverMixStrip))
	c.Fill(sdl.Rect{Y: r.Y + r.H - 1, W: r.W, H: 1}, mixColor(lcPanel, wcDanger, serverMixStripEnd))
	right := r.W - pad
	if !strip.isRetry {
		right -= serverBarButtonH
		a.serverClose(right, midY, serverCloseStrip)
		right -= serverGap
	}
	button := func(label string, do serverAction) {
		w := a.serverButtonW(label)
		right -= w
		if a.serverButton(sdl.Rect{X: right, Y: midY - serverBarButtonH/2, W: w, H: serverBarButtonH}, label, a.outlineLook(true), false) {
			list.press(do, nil)
		}
		right -= serverGap
	}
	if strip.canJoin {
		button(strip.again, serverJoinAgain)
	}
	if strip.isRetry {
		button("Stop", serverStopRetry)
	}
	text := sdl.Rect{X: pad, Y: r.Y, W: max(right-pad, 0), H: r.H}
	c.LabelClipped(text.X, midY-a.wardLineH()/2, text.W, strip.text, wcDangerSoft)
	if strip.err != "" {
		c.Tooltip(text, strip.err)
	}
}

func (a *App) drawServerFooter(r sdl.Rect, pad int32, isNarrow bool) {
	c, list, midY := a.ctx, &a.lobby, r.Y+r.H/2
	c.Fill(r, lcBar)
	c.Fill(sdl.Rect{Y: r.Y, W: r.W, H: 1}, lcLine)
	right := r.W - pad - serverFanatW
	look := a.outlineLook(false)
	look.fill, look.hoverFill, look.ink = lcBar, lcBar, lcDim
	if a.serverButton(sdl.Rect{X: right, Y: midY - serverBarButtonH/2, W: serverFanatW, H: serverBarButtonH}, "Phone Fanat", look, false) {
		list.press(serverFanat, nil)
	}
	gap := serverFactsGap
	if isNarrow {
		gap = serverSmallIcon
	}
	for _, link := range [...]struct {
		label string
		do    serverAction
	}{{"What's new", serverNews}, {"Glossary", serverGlossary}, {"Privacy", serverPrivacy}} {
		right -= gap + c.TextWidth(link.label)
		a.serverLink(right, midY, link.label, link.do)
	}
	right -= gap
	text, ink := a.serverHint(isNarrow)
	if text == "" {
		a.drawLastServer(pad, right, midY, false)
		return
	}
	c.LabelClipped(pad, midY-a.wardLineH()/2, right-pad, text, ink)
	if c.TextWidth(text) > right-pad {
		c.Tooltip(sdl.Rect{X: pad, Y: r.Y, W: right - pad, H: r.H}, text)
	}
}

// serverHint is the text at the bottom: a warning, a message, what is going on, or what can be done.
func (a *App) serverHint(isNarrow bool) (string, sdl.Color) {
	list := &a.lobby
	row := list.row(list.sel)
	switch {
	case a.warnActive():
		return a.warnLine, wcDangerSoft
	case a.serverNoteIsOn():
		return list.note, wcText
	case a.dial != nil:
		return a.dial.label, wcSoft
	case isNarrow:
		return "", lcQuiet
	case list.isOpen && row != nil:
		return "Enter or a second click joins, Escape closes it.", lcQuiet
	case row != nil && list.canDrag(row):
		return "Drag saved servers to reorder them.", lcQuiet
	}
	return "Click a server to read about it, Enter joins it.", lcQuiet
}

// connErrLabel is the one-line view of connErr, memoized because the clamp allocates and the list draws per frame.
// SDL_ttf does not break lines, and a long enough string fails at the texture, so connErr is never drawn as it is.
func (a *App) connErrLabel() string {
	if a.connErrSrc != a.connErr {
		a.connErrSrc = a.connErr
		s := a.connErr
		if i := strings.IndexByte(s, '\n'); i >= 0 {
			// Mark the cut: a reason stopping at its first line reads as whole, and what matters is usually below it.
			s = strings.TrimRight(s[:i], " \t\r") + " …"
		}
		a.connErrLine = clampLine(s) // logLineMax runes, the shared single-line UI cap
	}
	return a.connErrLine
}
