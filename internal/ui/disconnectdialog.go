package ui

import (
	"strings"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/connection"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// Involuntary-disconnect dialog. Both drop arms reach it through freezeSessionUnderDialog. An active tab whose
// link dies freezes in place; a parked tab that died in the background keeps its reason and surfaces the same
// modal when reactivated (tabs.go, activateTab), so it can't boot the user off the tab they're viewing.
// The tab's courtroom stays on screen frozen, with the IC/OOC log tail readable (the frozen pass is pointer-fenced,
// so scrolling history is unavailable), under a modal offering Reconnect or Back to lobby.
// Frozen means the network session is torn down (conn closed and nilled, music stopped) but a.activeState().sess and
// a.activeState().room are kept so drawCourtroom keeps rendering the last scene. The pointer fence makes the courtroom pass
// click-proof and handleHotkeys short-circuits while the dialog is up. The non-blocking floating panels (Extras,
// Pair, the pinned second-server client) draw after the fence lifts and stay live; a send into the closed conn
// is harmless (recorded in sendErr), and the pinned client is a different server. handleTabBar is inert while the
// dialog is up so a chip click can't park the session into a zombie tab (tabs.go). Back to lobby runs the real
// Disconnect(); Reconnect tears the frozen session down and reconnects to the same server and name.
// It follows the confirm-modal family (drawDisconnectConfirm / drawCloseTabConfirm / drawQuitConfirm): dimmed
// backdrop and a modal layer in the frame tail; Escape takes the Back to lobby action.

// disconnectDialog is the modal's state. The zero value is closed, so an idle App pays one bool check per frame.
// It lives on sessionState (see the field doc in app.go) and parks with its tab. A tab that drops while
// backgrounded can't pop a modal over another tab, so it arms its own deadReason and surfaces this dialog on
// reactivation (tabs.go, activateTab). The close paths (closeDisconnectDialogToLobby /
// reconnectFromDisconnectDialog) snapshot name/url and clear the dialog before any teardown.
type disconnectDialog struct {
	reason disconnectReason
	// name/url are the server we dropped from, captured at freeze time so Reconnect reconnects to exactly it; the teardown
	// would otherwise re-point the global lastConn*.
	name string
	url  string
	// wrap memoizes the laid-out raw reason. A kick/ban reason is the server's multi-line prose, and an access code
	// or
	// appeal link may sit on a later line (see paraWrapCache, qol.go).
	wrap paraWrapCache
	// hiddenUntil defers drawing the modal until this time (open stays true; the pointer fence keys on open). The zero
	// value shows it immediately.
	hiddenUntil time.Time
}

// disconnectReason is what the dialog tells the user: an optional friendly line (empty when the cause is unknown)
// and always the raw close code or error, so a server restart and a local failure never look identical.
type disconnectReason struct {
	friendly string // "" when we can't name the cause — only the raw line shows then
	raw      string
}

// friendlyDisconnectReason maps a raw close reason to a disconnectReason. The friendly line is set only for known
// cases; otherwise it stays "" and the raw string shows alone. The raw strings are what the drop paths build
// (dispatchConnection's "connection lost: …" / conn.Err(), EventDisconnect's "Kicked: …" / "Banned: …", dial errors).
// Unrecognised reasons are shown raw rather than guessed at.
func friendlyDisconnectReason(raw string) disconnectReason {
	r := disconnectReason{raw: raw}
	low := strings.ToLower(raw)
	switch {
	case strings.HasPrefix(raw, "Kicked"):
		// KK/KB surface as "Kicked: <reason>" from EventDisconnect; auto-reconnect stays off (shouldAutoReconnect).
		r.friendly = "The server kicked you."
	case strings.HasPrefix(raw, "Banned"):
		// BD surfaces as "Banned: <reason>"; never auto-reconnects.
		r.friendly = "The server banned you."
	case raw == connection.ErrFirstPlayerLeft.Error():
		r.friendly = "You closed this connection's first player, and the others leave with it."
	case strings.Contains(low, "network is unreachable") || strings.Contains(low, "no route"):
		// The local link is down, distinct from the server going away.
		r.friendly = "Your network is unreachable — check your internet connection."
	case strings.Contains(low, "timeout") || strings.Contains(low, "deadline exceeded") ||
		strings.Contains(low, "stale") || strings.Contains(low, "i/o timeout"):
		// A write/keepalive timed out: the connection went quiet rather than closing cleanly.
		r.friendly = "The connection timed out — the server stopped responding."
	case strings.Contains(low, "connection closed") || strings.Contains(low, "eof") ||
		strings.Contains(low, "connection lost") || strings.Contains(low, "closed") ||
		strings.Contains(low, "reset by peer") || strings.Contains(low, "going away"):
		// The socket closed under us, often a server restart or clean close. Phrased as a likely cause.
		r.friendly = "The server closed the connection (it may have restarted)."
	}
	return r
}

// serverRemovalMessage pulls the server's own words out of a drop reason, the only thing the notice box is for.
// EventDisconnect builds "Kicked: " / "Banned: " plus the raw wire field (internal/courtroom/session.go, KK/KB/BD).
// Anything else (transport drop, timeout, our dial error) is our own prose, already said by the lobby line and
// friendly sentence, and must not raise a modal. A removal with no reason returns false too.
func serverRemovalMessage(raw string) (string, bool) {
	rest, cut := strings.CutPrefix(raw, "Kicked: ")
	if !cut {
		rest, cut = strings.CutPrefix(raw, "Banned: ")
	}
	if !cut {
		return "", false
	}
	// Trailing newlines are common in server reasons and would waste a body row; interior newlines stay.
	if rest = strings.TrimSpace(rest); rest == "" {
		return "", false
	}
	return rest, true
}

// serverNoticeRemovedFallbackTitle heads a removal we could not name. It is unreachable today
// (friendlyDisconnectReason
// names both prefixes serverRemovalMessage matches) and keeps the box from drawing a blank heading.
const serverNoticeRemovedFallbackTitle = "The server closed your connection"

// freezeSessionUnderDialog is the one freeze both drop arms use. It performs the network and audio part of
// Disconnect() that must happen the instant the link dies, and leaves the session reset, tab close and navigation
// for Back to lobby / Reconnect so the room stays drawable. Its guards make it a no-op for what a parked tab
// already did (its socket was nilled), so both arms call it unconditionally.
func (a *App) freezeSessionUnderDialog(raw string) {
	// Re-capture the reconnect target before nilling the conn, as Disconnect does: lastConn* is global and in a
	// multi-tab session may hold whichever server connected most recently.
	if a.activeState().conn != nil {
		a.lastConnName, a.lastConnURL = a.activeState().serverName, a.activeState().serverKey
	}
	// Close any courtroom-owned confirm open at freeze time so it doesn't stack with this modal. The disconnect and
	// hide-sprite confirms are moot after the drop. Not cleared: the global quit choice and another tab's close confirm.
	a.closeDisconnectConfirm()
	a.closeHideSpriteConfirm()
	if a.activeState().conn != nil {
		a.releaseConnectionPlayer(a.activeState().conn, a.activeState().playerID) // an added player leaves only itself; first player closes
	}
	a.activeState().conn = nil // dispatchConnection early-returns on a nil conn, so the room freezes
	if a.d.Audio != nil {
		// The server's area music must not outlive the connection (as Disconnect does).
		a.d.Audio.StopMusic()
	}
	a.musicPolicy().Stop()
	// hiddenUntil is the zero value: the dialog is always visible immediately, so a drop never self-heals silently.
	a.openDisconnectDialog(a.activeState().serverName, a.activeState().serverKey, raw, time.Time{})
}

// handleInvoluntaryDrop is the shared tail every active-tab drop path runs once its reason is known:
// dispatchConnection's SendErr and closed-Incoming branches, and handleSessionEvents' EventDisconnect (kick/ban).
func (a *App) handleInvoluntaryDrop(reason string) {
	deliberate := a.deliberateClose
	a.connErr = reason // set FIRST: it must survive whichever branch runs below
	// A live courtroom freezes under the dialog instead of being torn down, the same end state a parked tab reaches
	// via activateTab. No grace window (see freezeSessionUnderDialog); the dialog's Reconnect button is the action.
	if !deliberate && a.activeState().room != nil && a.activeState().sess != nil && a.screen == ScreenCourtroom {
		a.freezeSessionUnderDialog(reason)
		return
	}
	// No room to freeze (char-select, already torn down) or a deliberate close: plain teardown to the lobby.
	// A server that refuses during the handshake (locked down, IP whitelist) sends its instructions as the BD reason
	// and closes with a.activeState().room == nil, so there is no frozen courtroom to sit on. The lobby's single clipped label
	// could not show a later line, where a lockdown puts the access code. Snapshot before the teardown:
	// serverName is on sessionState and resetSessionState rebuilds it, so reading it after Disconnect names nobody.
	// The two surfaces are exclusive: the branch above returns, so a drop either freezes under the disconnect dialog
	// or lands here and raises the notice box. An open disconnect dialog implies screen == Courtroom.
	noticeBody, showNotice := "", false
	if !deliberate {
		noticeBody, showNotice = serverRemovalMessage(reason)
	}
	noticeTitle, noticeServer := friendlyDisconnectReason(reason).friendly, a.activeState().serverName
	if noticeTitle == "" {
		noticeTitle = serverNoticeRemovedFallbackTitle
	}
	// A genuine transport drop is "coming back": snapshot today's log before Disconnect wipes it so a manual Reconnect
	// to the same server can restore it (applySessionCarryIfPending); a kick, ban or deliberate close starts clean.
	if shouldAutoReconnect(reason, deliberate) {
		a.snapshotSessionCarry()
	}
	a.Disconnect() // → lobby; nils conn/sess
	if showNotice {
		// Open the notice after the teardown, so no teardown step runs with a modal already fenced over the screen.
		// The box is App-level and survives resetSessionState.
		a.openServerNotice(serverNoticeRemoved, noticeTitle, noticeServer, noticeBody)
	}
}

var disconnectDialogLayerID = uikit.ID("App.drawDisconnectDialog/layer")

// openDisconnectDialog is the single place the dialog's open state is set, so both entry paths (activating a tab
// that died in the background, and an active-tab drop through the shared freeze) show the same modal. name/url
// are the reconnect target captured for Reconnect (see the disconnectDialog field doc). hiddenUntil is the zero value
// for immediate display.
func (a *App) openDisconnectDialog(name, url, raw string, hiddenUntil time.Time) {
	// A BB popup notice can be on screen when the link dies, and two blocking modals would stack. Only an info notice
	// is dismissed: a serverNoticeRemoved box is the only copy of the appeal instructions. (It can't be open here,
	// since a removal takes the other branch of handleInvoluntaryDrop.)
	if a.ctx.Layers.IsOpen(serverNoticeLayerID) && a.serverNoticeDlg.kind == serverNoticeInfo {
		a.closeServerNotice()
	}
	a.activeScreen().disconnectDlg = disconnectDialog{
		reason:      friendlyDisconnectReason(raw),
		name:        name,
		url:         url,
		hiddenUntil: hiddenUntil,
	}
	a.openTabLayer(disconnectDialogLayerID, uikit.LayerModal, uikit.CloseOpts{Escape: true})
	if hiddenUntil.IsZero() {
		// Flash only for a drop we're showing now, using the same Window.Flash idiom as modcalls and callwords;
		// FLASH_UNTIL_FOCUSED keeps the taskbar icon flashing until the user returns.
		a.flash()
	}
}

func (a *App) closeDisconnectDialog() {
	a.closeTabLayer(disconnectDialogLayerID)
	a.activeScreen().disconnectDlg = disconnectDialog{}
}

// closeDisconnectDialogToLobby is Back to lobby: it runs the real Disconnect() (session reset, tab closed, lobby,
// connErr showing the reason). The freeze already nilled a.activeState().conn, so Disconnect's conn-guarded steps skip. The
// auto-reconnect decision was made on the drop path, so mark this teardown deliberate to avoid re-arming. The
// dialog is cleared last so its fence releases this frame.
func (a *App) closeDisconnectDialogToLobby() {
	a.closeDisconnectDialog()
	a.deliberateClose = true // Back to lobby is a user choice — this teardown must not auto-reconnect
	a.disconnectToLobby()
}

// reconnectFromDisconnectDialog is Reconnect: tear the frozen session down (deliberate, so the teardown doesn't
// auto-retry) and reconnect the same server and name through Connect, so the normal join flow takes over. The dialog
// is cleared first so its fence releases; a failed dial lands on the lobby with connErr.
func (a *App) reconnectFromDisconnectDialog() {
	name, url := a.activeScreen().disconnectDlg.name, a.activeScreen().disconnectDlg.url
	a.closeDisconnectDialog()
	if url == "" {
		a.disconnectToLobby()
		return
	}
	// The frozen tab keeps its state: drop the old connection reference and redial in place; the dialog's
	// Reconnect reuses the same tab, so it neither counts as a new tab nor resets logs or drafts.
	if c := a.activeState().conn; c != nil {
		a.cancelReconnectDialFor(c)
		a.activeState().conn = nil
		a.releaseConnectionPlayer(c, a.activeState().playerID)
	}
	a.deliberateClose = false
	a.lastConnName, a.lastConnURL = name, url
	a.startDialFor(name, url, 0, a.activeTabRef(), 0)
}

// drawDisconnectDialog paints the modal over the frozen courtroom: dimmed backdrop, the friendly line (when
// known), the raw reason, an optional auto-reconnect countdown, and Reconnect / Back to lobby buttons. Drawn at
// the frame tail with its family on the modal layer list. Only while open.
func (a *App) drawDisconnectDialog(w, h int32) {
	c := a.ctx
	if reason, closed := a.takeTabLayerClosed(disconnectDialogLayerID); closed && reason == uikit.CloseEscape {
		a.closeDisconnectDialogToLobby()
		return
	}
	if !a.tabLayerOpen(disconnectDialogLayerID) {
		return
	}
	if a.now().Before(a.activeScreen().disconnectDlg.hiddenUntil) {
		return // still within the grace window — a quick self-heal must stay invisible
	}
	if !a.beginTabLayer(disconnectDialogLayerID, sdl.Rect{W: w, H: h}) {
		return
	}
	defer c.Layers.End()
	raw := a.activeScreen().disconnectDlg.reason.raw
	if raw == "" {
		raw = "connection ended"
	}
	friendly := a.activeScreen().disconnectDlg.reason.friendly
	friendlyH := int32(0)
	if friendly != "" {
		friendlyH = discDlgFriendlyH
	}

	// The raw reason wraps instead of being one clipped label. For a kick or ban it is the server's prose, and the
	// tail matters (a lockdown puts its access code on the last line). Copy hands over the whole string.
	textW := int32(discDlgW) - 2*pad
	rows := discDlgRawRows(h, friendlyH)
	lines, _ := a.activeScreen().disconnectDlg.wrap.get(a.chromeWrapMeasure(), a.ctx.Fonts.Generation(),
		raw, textW, rows, serverNoticeTruncMark)

	mh := discDlgChromeH() + friendlyH + int32(len(lines))*discDlgLineH
	if mh < discDlgMinH {
		mh = discDlgMinH // the common one-line drop keeps exactly today's proportions
	}
	if lim := h - 2*serverNoticeMargin; mh > lim {
		mh = lim
	}
	// Same floor and edge clamps as the notice box: the window clamp can return a height smaller than the chrome, and
	// the buttons' y is measured from the panel's bottom, so a collapsed panel would stack Reconnect on the heading.
	// friendlyH is inside the floor so one row of the server's own reason is always visible.
	if floor := discDlgChromeH() + friendlyH + discDlgLineH; mh < floor {
		mh = floor
	}
	c.Draw.Fill(sdl.Rect{X: 0, Y: 0, W: w, H: h}, sdl.Color{R: 0, G: 0, B: 0, A: 160})
	const mw = discDlgW
	mx, my := (w-mw)/2, (h-mh)/2
	if mx < 0 {
		mx = 0 // narrower than the panel: Reconnect is left-anchored, keep it clickable
	}
	if my < 0 {
		my = 0 // taller than the window: heading and first reason rows stay on screen
	}
	m := sdl.Rect{X: mx, Y: my, W: mw, H: mh}
	c.Draw.Fill(m, uikit.ColPanel)
	c.Draw.Border(m, uikit.ColAccent)
	c.Text.Heading(m.X+pad, m.Y+pad, "Disconnected from the server", uikit.ColText)

	// The friendly line (when we could name the cause) in the normal colour, then the raw reason always below it,
	// dimmer. Both are variable length, so clip to the panel.
	y := m.Y + discDlgHeadH
	if friendly != "" {
		c.Text.LabelClipped(m.X+pad, y, mw-2*pad, friendly, uikit.ColText)
		y += friendlyH
	}
	bodyLimit := m.Y + mh - btnH - pad - discDlgFooterGap
	for _, line := range lines {
		if y+discDlgLineH > bodyLimit {
			break // the height clamp already told the wrap its budget; belt and braces
		}
		c.Text.LabelClipped(m.X+pad, y, mw-2*pad, line, uikit.ColTextDim)
		y += discDlgLineH
	}

	by := m.Y + mh - btnH - pad
	if c.Widgets.Button(uikit.ID("App.drawDisconnectDialog/Reconnect"), sdl.Rect{X: m.X + pad, Y: by, W: 150, H: btnH}, "Reconnect") {
		a.reconnectFromDisconnectDialog()
		return
	}
	// Copy, between the two actions: the raw reason is the server's own text and for a kick or ban may carry an
	// appeal
	// link, invite or whitelist code. It sends the whole raw string, never the wrapped view.
	if c.Widgets.Button(uikit.ID("App.drawDisconnectDialog/Copy"), sdl.Rect{X: m.X + (mw-discDlgCopyW)/2, Y: by, W: discDlgCopyW, H: btnH}, "Copy") {
		_ = sdl.SetClipboardText(raw)
		a.warnLine = clampLine("Copied the disconnect reason.")
		a.warnAt = a.now()
	}
	if c.Widgets.Button(uikit.ID("App.drawDisconnectDialog/Back to lobby"), sdl.Rect{X: m.X + mw - pad - 150, Y: by, W: 150, H: btnH}, "Back to lobby") {
		a.closeDisconnectDialogToLobby()
	}
}

// Involuntary-disconnect dialog geometry (hard rule 9). The panel grows with the wrapped reason, so the
// arithmetic is shared with discDlgRawRows.
const (
	// discDlgW is the panel width.
	discDlgW = 520
	// discDlgMinH is a floor, so a one-line transport drop keeps the standard size.
	discDlgMinH = 220
	// discDlgHeadH is the heading band, the m.Y+48 the whole modal family uses.
	discDlgHeadH = 48
	// discDlgFriendlyH is the row the named-cause sentence occupies; zero when friendly == "".
	discDlgFriendlyH = 24
	// discDlgLineH is one wrapped raw-reason row.
	discDlgLineH = 20
	// discDlgFooterGap is the strip above the buttons.
	discDlgFooterGap = 26
	// discDlgRawMaxRows caps the wrapped reason. Lower than the notice box's budget because this panel also carries a
	// heading, the friendly line, the footer gap and three buttons; Copy covers anything longer.
	discDlgRawMaxRows = 8
	// discDlgCopyW is the middle button; it fits in the 204 px gap between two 150 px buttons in a 520 px panel.
	discDlgCopyW = 110
)

// discDlgChromeH is every vertical pixel the panel spends other than on the friendly line and wrapped body.
func discDlgChromeH() int32 {
	return discDlgHeadH + discDlgFooterGap + btnH + pad
}

// discDlgRawRows is how many wrapped reason rows fit in a window h tall, from the same arithmetic as
// drawDisconnectDialog so the wrap budget and drawn area can't drift.
func discDlgRawRows(h, friendlyH int32) int {
	avail := h - 2*serverNoticeMargin - discDlgChromeH() - friendlyH
	rows := int(avail / discDlgLineH)
	if rows > discDlgRawMaxRows {
		rows = discDlgRawMaxRows
	}
	if rows < 1 {
		rows = 1 // unreachable above config.MinWindowH; never wrap to nothing
	}
	return rows
}
