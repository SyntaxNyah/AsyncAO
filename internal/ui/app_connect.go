package ui

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/connection"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/hwid"
	"github.com/SyntaxNyah/AsyncAO/internal/media"
	"github.com/SyntaxNyah/AsyncAO/internal/netproxy"
	"github.com/SyntaxNyah/AsyncAO/internal/network"
	"github.com/SyntaxNyah/AsyncAO/internal/presence"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/scene"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/tab"
)

func (a *App) Connect(name, wsURL string) {
	a.startDial(name, wsURL, 0)
}

// pendingDial is the one dial in progress; nothing about the session changes until it finishes. target is set when
// the dial reconnects one existing tab in place (the disconnect dialog's Reconnect) rather than opening a
// new one through the lobby.
type pendingDial struct {
	name, url string
	// label is the line at the bottom of the server list, built once because the list draws every frame.
	label     string
	startedAt time.Time
	cancel    context.CancelFunc
	// res has room for the one result, so the worker never waits on a dial nobody wants.
	res chan dialResult
	// target is the tab to reconnect in place; nil for a normal lobby connect.
	target *courtTab
	// addedPlayers is the added-player count of a restored tab.
	addedPlayers int
}

type dialResult struct {
	conn *connection.Connection
	err  error
}

// startDial runs the dial on a worker, so a slow or dead server can't freeze the UI; pollDial picks up the result.
// A timeout of 0 means the dial's own. Dialling a new server replaces a dial in progress.
func (a *App) startDial(name, wsURL string, timeout time.Duration) {
	a.startDialFor(name, wsURL, timeout, nil, 0)
}

// startDialFor is startDial with an optional existing tab to reconnect in place when the dial finishes, and the
// number of added players a restored tab should ask for again once its handshake is ready.
func (a *App) startDialFor(name, wsURL string, timeout time.Duration, target *courtTab, addedPlayers int) {
	if d := a.dial; d != nil {
		if d.url == wsURL && d.target == target {
			return
		}
		a.cancelDial()
	}
	a.connErr = ""
	ctx, cancel := context.WithCancel(context.Background())
	if timeout > 0 {
		ctx, cancel = context.WithTimeout(context.Background(), timeout)
	}
	label := "Joining " + name + ". Press the button again or Escape to stop."
	if target != nil {
		label = "Reconnecting to " + name + ". Press the button again or Escape to stop."
	}
	d := &pendingDial{
		name: name, url: wsURL, label: label, startedAt: a.now(),
		cancel: cancel, res: make(chan dialResult, 1), target: target, addedPlayers: addedPlayers,
	}
	a.dial = d
	a.Scheduler.Invalidate(reasonDamage)
	sockets := a.sockets()
	go func() {
		defer cancel()
		conn, err := connection.Dial(ctx, sockets, connection.Config{
			Address: wsURL, Name: name, HDID: hdid(wsURL),
			AutoReconnect: a.d.Prefs.Load().AutoReconnect, Now: a.now,
		})
		d.res <- dialResult{conn: conn, err: err}
		PushWake()
	}()
}

// cancelDial abandons the dial in progress.
func (a *App) cancelDial() {
	d := a.dial
	if d == nil {
		return
	}
	a.dial = nil
	a.Scheduler.Invalidate(reasonDamage)
	d.cancel()
	// The dial may have connected just before the cancel. Ends when the dial does, which the cancel makes prompt.
	go func() {
		if r := <-d.res; r.conn != nil {
			r.conn.Close()
		}
	}()
}

// pollDial finishes a dial whose result has arrived; called from Frame and Background.
func (a *App) pollDial() {
	d := a.dial
	if d == nil {
		return
	}
	select {
	case r := <-d.res:
		a.finishDial(d, r)
	default:
	}
}

func (a *App) finishDial(d *pendingDial, r dialResult) {
	a.dial = nil
	a.Scheduler.Invalidate(reasonDamage)
	if d.target != nil {
		a.finishTabReconnect(d, r)
		return
	}
	a.connectWith(d.name, d.url, d.addedPlayers, r.conn, r.err)
}

// finishTabReconnect lands a dialog Reconnect dial on the tab it started from: the same tab, state and
// id, with a fresh connection and handshake; on failure the frozen tab keeps its dialog with the error as reason.
func (a *App) finishTabReconnect(d *pendingDial, r dialResult) {
	t := d.target
	inSet := false
	for _, cand := range a.tabs {
		if cand == t {
			inSet = true
			break
		}
	}
	if t == nil || t.state == nil || !inSet {
		if r.conn != nil {
			r.conn.Close()
		}
		return
	}
	if r.err != nil || r.conn == nil {
		reason := "connection closed"
		if r.err != nil {
			reason = friendlyConnError(d.url, r.err)
			a.pushDebug("reconnect failed: " + r.err.Error())
		}
		a.connErr = reason
		a.openDisconnectDialog(d.name, d.url, reason, time.Now())
		return
	}
	s := t.state
	oldChar := sessionCharName(s)
	conn := r.conn
	conn.SetNotify(PushWake)
	sess := courtroom.NewSession(a.senderFor(conn, connection.FirstPlayerID), conn.HDID())
	behind := t
	if a.activeTab >= 0 && a.activeTab < len(a.tabs) && a.tabs[a.activeTab] == t {
		behind = nil
	}
	a.replaceSessionForReconnect(s, behind, conn, sess, connection.FirstPlayerID, oldChar)
	if behind == nil {
		conn.SetKeepalive(sess.KeepalivePacket())
	}
	a.activeScreen().disconnectDlg = disconnectDialog{}
	a.deliberateClose = false
	a.ensureThemeForSession()
	a.updatePresence()
}

// friendlyConnError turns a raw dial error into plain lobby guidance; the raw error still goes to the debug log.
func friendlyConnError(wsURL string, err error) string {
	// A server that answered and refused comes first: the library's "expected handshake response status code 101 but
	// got 503" would otherwise match the " status" arm below and wrongly say the server isn't WebSocket. The full text
	// goes to the notice box (connectWith).
	var de *protocol.DialError
	if errors.As(err, &de) && de.StatusCode != 0 {
		switch de.StatusCode {
		case http.StatusTooManyRequests:
			return "The server is rate-limiting connections — wait a moment and try again."
		case http.StatusForbidden, http.StatusUnauthorized:
			return "The server refused your connection. It may be whitelisting who can join."
		case http.StatusServiceUnavailable:
			return "The server is not accepting connections right now (it may be locked down)."
		default:
			return "The server refused your connection (" + de.Status + ")."
		}
	}
	s := strings.ToLower(err.Error())
	switch {
	// Proxy cases come first: the websocket library wraps every dial failure with its own name, so a proxy error would
	// fall into the "not a WebSocket server" arm below.
	case errors.Is(err, netproxy.ErrBadProxyAddress):
		return "The proxy address in Settings is missing or can't be read, so connections are blocked rather than sent around it. Settings → Power user → Proxy: fix the address, or choose \"Don't use a proxy\"."
	case strings.Contains(s, "proxyconnect") || strings.Contains(s, "proxy"):
		return "Couldn't reach the proxy. Settings → Power user → Proxy shows which one is in use; \"Don't use a proxy\" connects directly instead."
	case strings.Contains(s, "no such host") || strings.Contains(s, "lookup"):
		return "Couldn't find that server — double-check the address."
	case strings.Contains(s, "refused"):
		return "Connection refused — the server may be offline, or the port is wrong."
	case strings.Contains(s, "timeout") || strings.Contains(s, "deadline exceeded") || strings.Contains(s, "timed out"):
		return "Timed out — the server didn't respond (it may be down or unreachable)."
	case strings.Contains(s, "certificate") || strings.Contains(s, "x509") || strings.Contains(s, "tls"):
		msg := "Secure (wss://) connection failed — the server's certificate looks invalid or expired."
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(wsURL)), "wss://") {
			msg += " If the server isn't actually secure, try ws:// instead."
		}
		return msg
	case strings.Contains(s, "network is unreachable") || strings.Contains(s, "no route"):
		return "Network unreachable — check your internet connection."
	case strings.Contains(s, "bad handshake") || strings.Contains(s, "unexpected") || strings.Contains(s, " status") || strings.Contains(s, "426") || strings.Contains(s, "websocket"):
		return "The server didn't accept a WebSocket connection — it may not be a WebSocket (AO2 2.11) server. AsyncAO can't use legacy raw-TCP servers."
	case strings.Contains(s, "unsupported") || strings.Contains(s, "invalid") || strings.Contains(s, "missing") || strings.Contains(s, "parse"):
		return "That address doesn't look right — use ws:// or wss:// (or host:port)."
	default:
		return "Couldn't connect: " + err.Error()
	}
}

// loadServerSettings fills a fresh tab with what depends on its server; serverKey must be set.
func (a *App) loadServerSettings() {
	a.activeState().connAt = time.Now()
	a.refreshShownameKeys()
	a.refreshICPhraseKeys()
	a.syncLoginBuffers() // settings/dialog boxes show this server's creds
	a.activeState().themeBound = a.d.Prefs.Load().ServerWarmInfoFor(a.activeState().serverKey).Theme
	a.ensureThemeForSession()
	// Case notebook: per-server pins load off-thread; the payload carries the key so it routes even after a tab switch.
	ch := a.notebookRes
	go func(key string) {
		if nb, err := config.LoadNotebook(key); err == nil {
			select {
			case ch <- notebookLoad{key: key, nb: nb}:
			default:
			}
		}
	}(a.activeState().serverKey)
}

// attachSession makes a connected session the active tab's, at the character selection.
func (a *App) attachSession(conn *connection.Connection, sess *courtroom.Session, player connection.PlayerID) {
	a.activeState().conn = conn
	a.activeState().playerID = player
	// Wake the render loop the instant a packet lands (event-driven loop); the wake is never treated as user input.
	conn.SetNotify(PushWake)
	a.pkts.reset() // a fresh connection starts a clean packet history
	a.pktConn = conn
	a.activeState().sess = sess
	// Prime the keepalive goroutine immediately so the CH ping flows even if the first frame is delayed or the window
	// is minimized; dispatchConnection refreshes it as MyCharID changes. Only the first player's session owns the ping.
	if player == connection.FirstPlayerID {
		conn.SetKeepalive(a.activeState().sess.KeepalivePacket())
	}
	a.resetWardrobeForSession()
	a.screen = ScreenCharSelect
}

// connectWith opens the tab and session for a finished dial, or reports the dial's failure in the lobby.
func (a *App) connectWith(name, wsURL string, addedPlayers int, conn *connection.Connection, err error) {
	a.connErr = ""                              // a fresh attempt clears any stale lobby error/reason
	a.deliberateClose = false                   // a fresh connection starts with no pending deliberate-close intent
	a.lastConnName, a.lastConnURL = name, wsURL // remember for one-click Reconnect on a drop/failure
	a.d.Prefs.SetLastServer(name, wsURL)        // persist for auto-connect / quick-connect on next launch
	a.parkActive()
	if !a.allocateTab() {
		if conn != nil {
			conn.Close()
		}
		return // connErr set; lobby shows it
	}
	a.resetSessionState()
	a.activeState().serverName = name
	a.activeState().serverKey = wsURL
	a.loadServerSettings()
	if err != nil {
		a.connErr = friendlyConnError(wsURL, err) // #9: human guidance, not a raw Go error
		a.pushDebug("connect failed: " + err.Error())
		// A refusal the server explained gets the notice box (the explanation is how you get in; the lobby line can't
		// hold it). Snapshot the name before the teardown: serverName is on sessionState.
		noticeServer := a.activeState().serverName
		var de *protocol.DialError
		refused := errors.As(err, &de) && de.Body != ""
		a.deliberateClose = true
		a.closeActiveTab()
		a.deliberateClose = false
		a.resetSessionState()
		if prev := a.takePreviousActiveTab(); prev >= 0 {
			a.activateTab(prev) // a failed new tab returns to the tab that was active before it
		} else {
			a.screen = ScreenLobby
		}
		if refused {
			a.openServerNotice(serverNoticeRemoved, a.connErr, noticeServer, de.Body)
		}
		return
	}
	// Rejoin a pending carry from this server's own drop only after the dial succeeds, so a failed auto-reconnect
	// attempt doesn't burn the one-shot carry. No-ops unless wsURL matches the server the carry was captured from.
	a.applySessionCarryIfPending(wsURL)
	a.attachSession(conn, courtroom.NewSession(a.senderFor(conn, connection.FirstPlayerID), hdid(wsURL)), connection.FirstPlayerID)
	a.activeState().restoreAddedPlayers = addedPlayers
	a.enterFromServerList()
}

// pumpTabRestore reconnects remembered tabs one dial at a time, each on a short budget, so tabs reopen in order.
func (a *App) pumpTabRestore() {
	if len(a.restoreQueue) == 0 || a.dial != nil {
		return
	}
	tab := a.restoreQueue[0]
	a.restoreQueue = a.restoreQueue[1:]
	a.startDialFor(tab.Name, tab.URL, restoreDialTimeout, nil, tab.AddedPlayers)
}

// collectOpenTabs snapshots the open server tabs for restore-on-launch in strip order: the active tab from the
// session fields, parked tabs from their stored state. Dead and blank-URL tabs are skipped and separate connections
// to one URL are deduplicated (today's behaviour); added-player tabs are counted on their connection's first-player
// tab so restore re-asks for them.
func (a *App) collectOpenTabs() []config.OpenTab {
	stateOf := func(i int, t *courtTab) *sessionState {
		if i == a.activeTab {
			return a.activeState()
		}
		return t.state
	}
	out := make([]config.OpenTab, 0, len(a.tabs))
	seen := make(map[string]struct{}, len(a.tabs))
	roots := make(map[*connection.Connection]int)
	for i, t := range a.tabs {
		s := stateOf(i, t)
		if s == nil || t.dead || s.serverKey == "" || s.playerID != connection.FirstPlayerID {
			continue
		}
		if _, dup := seen[s.serverKey]; dup {
			continue
		}
		seen[s.serverKey] = struct{}{}
		if s.conn != nil {
			roots[s.conn] = len(out)
		}
		out = append(out, config.OpenTab{Name: s.serverName, URL: s.serverKey})
	}
	for i, t := range a.tabs {
		s := stateOf(i, t)
		if s == nil || t.dead || s.conn == nil || s.playerID == connection.FirstPlayerID {
			continue
		}
		if idx, ok := roots[s.conn]; ok {
			out[idx].AddedPlayers++
		}
	}
	return out
}

// RememberOpenTabs persists the open tabs at shutdown; no-op unless restore-on-launch is on or a relaunch asked to keep
// them.
func (a *App) RememberOpenTabs() {
	if !a.d.Prefs.Load().RestoreTabs && !a.relaunchKeepTabs {
		return
	}
	a.d.Prefs.SetOpenTabs(a.collectOpenTabs())
}

// Disconnect tears the active session down (its tab closes, other tabs keep running). When another tab was
// active before it, that tab comes back on screen; otherwise the lobby. Explicit "Back to lobby" uses
// disconnectToLobby.
func (a *App) Disconnect() { a.disconnectActive(true) }

// disconnectToLobby is Disconnect without the return-to-previous-tab landing (an explicit Back to lobby choice).
func (a *App) disconnectToLobby() { a.disconnectActive(false) }

func (a *App) disconnectActive(returnToPrevious bool) {
	// A full teardown ends any frozen-courtroom dialog: it only makes sense while a session is drawn-but-dead, and a
	// modal must not be stranded over the empty lobby. Invariant: disconnectDlg.open implies screen == Courtroom.
	if a.activeScreen().disconnectDlg.open {
		a.activeScreen().disconnectDlg = disconnectDialog{}
	}
	a.autoDropConn = nil
	if a.activeState().conn != nil {
		if a.activeState().playerID == connection.FirstPlayerID {
			a.cancelReconnectDialFor(a.activeState().conn)
		}
		a.releaseConnectionPlayer(a.activeState().conn, a.activeState().playerID)
	}
	// The server's area music must not outlive the connection.
	if a.d.Audio != nil {
		a.d.Audio.StopMusic()
	}
	a.musicPolicy().Stop()
	if a.activeState().notebook != nil {
		go func(nb *config.Notebook) { _ = nb.Flush() }(a.activeState().notebook)
	}
	// Drop the closed tab's stage state and chat graphics from the main pane; its glyph cache and post-FX caches
	// belong to the pane/App and are released below or on the next bind.
	st := a.stage()
	st.Rebind()
	st.PurgeChat() // the #M5 white-glyph textures
	if a.d.Viewport != nil {
		a.d.Viewport.PurgePostFX() // #10: free the cached retro-overlay textures
	}
	// Remember which server dropped so the lobby's Reconnect and auto-reconnect target it even with other tabs
	// connected (lastConn* is global). Guarded on a live socket so a dead tab can't claim a phantom
	// target.
	if a.activeState().conn != nil {
		a.lastConnName, a.lastConnURL = a.activeState().serverName, a.activeState().serverKey
	}
	a.closeActiveTab()
	a.resetSessionState()
	// Consume the deliberate-close intent: it applied only to this teardown.
	a.deliberateClose = false
	if returnToPrevious {
		if prev := a.takePreviousActiveTab(); prev >= 0 {
			a.activateTab(prev) // the tab that was active before this one comes back
			return
		}
	}
	a.lobby.mark("") // Enter must not join a server nobody picked
	a.activeScreen().bgPick.show = false
	// Drain in-flight fetches so stale payloads can't land later.
	select {
	case <-a.activeScreen().bgPick.res:
	default:
	}
	if a.d.Media != nil { // nil only in headless tests
		a.d.Media.WithdrawIf(func(asset *media.Asset) bool { return !asset.Sticky() }) // queued work for the old server
	}
	a.updatePresence() // sess is nil now → clears the Discord activity
	// A bound theme leaves with its server; the global pick returns.
	a.ensureThemeForSession()
	a.screen = ScreenLobby
}

// applyWindowSize resizes the window to a clamped, recentered size and persists it; it leaves fullscreen first.
func (a *App) applyWindowSize(w, h int) {
	if a.d.Prefs.Load().WindowFull {
		a.ctx.SetWindowFullscreen(false)
		a.d.Prefs.Update(func(sn *config.Settings) { sn.WindowFull = false })
	}
	// A maximized window swallows the resize (SDL_SetWindowSize has no maximized guard, and on Windows SetWindowPos
	// runs against an HWND still carrying WS_MAXIMIZE), so unmaximize first. Not in Ctx.ResizeWindow: applyFullscreen
	// shares it and F11 must not un-maximize. See Ctx.UnmaximizeWindow for the SDL sources.
	a.ctx.UnmaximizeWindow()
	uw, uh := a.ctx.WindowDisplayUsable()
	w, h = config.ClampWindowSize(w, h, uw, uh)
	a.ctx.ResizeWindow(w, h)
	a.d.Prefs.SetWindowSize(w, h)
}

// themeDesignWindowSize reports the window size the active theme was drawn for (its courtroom_design.ini `courtroom`
// rect) and whether it declares one. Stock AO2 sizes its window to that rect, so themes render 1:1 (AO2-Client
// charselect.cpp:83). `courtroom` is the one rect every reference theme has; char_select is often absent or differs.
// Reads the pristine geometry, so a layout-editor override can't drag the window.
//
// `viewport` must be declared too: themeLayout() needs both, and a theme without a viewport draws through the classic
// layout, so its canvas isn't on screen.
func (a *App) themeDesignWindowSize() (int, int, bool) {
	r, ok := a.themeRectsOrig["courtroom"]
	if !ok || r.W <= 0 || r.H <= 0 {
		return 0, 0, false
	}
	if _, ok := a.themeRectsOrig["viewport"]; !ok {
		return 0, 0, false
	}
	return r.W, r.H, true
}

// themeDesignSizeOffer reports the theme's design size and whether the manual "Theme's design size" affordance is
// offered: not while the themed courtroom layout is off, since the classic layout is drawn and the canvas isn't on
// screen.
func (a *App) themeDesignSizeOffer() (int, int, bool) {
	w, h, ok := a.themeDesignWindowSize()
	return w, h, ok && a.d.Prefs.Load().ThemeLayoutOn
}

// themeDesignWindowInset is the extra window height a snap-to-canvas needs so the canvas still lands 1:1: the
// app-chrome band (chrometop.go) sits above it. Deliberately the full band (menu bar + tab strip), not a.topChromeH():
// the live band varies with open sessions, and a constant keeps the snap the same from any screen.
const themeDesignWindowInset = menuBarH + tabBarH

// themeDesignWindowTarget is the window size a snap-to-canvas asks for: the theme's canvas plus the chrome band.
func (a *App) themeDesignWindowTarget() (int, int, bool) {
	w, h, ok := a.themeDesignWindowSize()
	if !ok {
		return 0, 0, false
	}
	return w, h + int(themeDesignWindowInset), true
}

// applyThemeDesignWindowSize snaps the window to the active theme's design size, reporting whether there was one. This
// is the manual path: an explicit command that doesn't second-guess a maximized or fullscreen window.
func (a *App) applyThemeDesignWindowSize() bool {
	w, h, ok := a.themeDesignWindowTarget()
	if !ok {
		return false
	}
	a.applyWindowSize(w, h)
	return true
}

// maybeResizeToThemeDesign is the automatic snap: it consumes the one-shot armed at the user-initiated theme-pick sites
// and resizes to the new theme's canvas. gen is the themeGen of the apply that just landed.
//
// One-shot because pollThemeApply also runs at boot, on healTheme, on the texture-filter Purge recovery and when a
// server binds a theme, where a jumping window would be worse. Only the apply the arming named may spend it: an older
// landing carries the previous theme's geometry, a newer one may be a server's own theme. A newer landing also disarms,
// since the armed apply can then never arrive (themeRes is a single slot and generations only increase).
//
// Skipped under fullscreen, maximized, the themed-layout opt-out, and a no-op resize (ResizeWindow recenters).
func (a *App) maybeResizeToThemeDesign(gen uint64) {
	if a.themeResizeArmGen == 0 {
		return
	}
	if gen != a.themeResizeArmGen {
		if gen > a.themeResizeArmGen {
			// Outraced: a later apply landed, so the armed one can never land. Disarm; the snap is lost, which is the
			// safe failure.
			a.themeResizeArmGen = 0
		}
		return
	}
	a.themeResizeArmGen = 0
	if a.d.Prefs.Load().WindowFull || a.ctx.WindowMaximized() || !a.d.Prefs.Load().ThemeLayoutOn {
		return
	}
	w, h, ok := a.themeDesignWindowTarget()
	if !ok {
		return
	}
	// ClampWindowSize is pure, so clamping here to compare and again inside applyWindowSize gives the same target.
	uw, uh := a.ctx.WindowDisplayUsable()
	tw, th := config.ClampWindowSize(w, h, uw, uh)
	if cw, ch := a.ctx.WindowSize(); cw == tw && ch == th {
		return
	}
	a.applyWindowSize(w, h)
}

// armBootThemeResize gives the one boot apply named by gen the same window snap as a theme pick, only on the launch
// where the theme-fit default move (Stretch to Native) ran for this preferences file: Native draws the canvas 1:1 and
// centred, so without a matching window the upgrade shows a small canvas ringed by bars.
//
// It is driven by the stamp being newly written (persisted synchronously on the migrating launch, so a crash inside the
// saver's debounce can't resurrect it), never by "is this boot". A file with a deliberate Letterbox/Crop/Custom pick
// reports false. Naming one generation keeps it off healTheme, the purge recovery and server-bound themes.
func (a *App) armBootThemeResize(gen uint64) {
	if a.d.Prefs.ThemeFitDefaultJustMoved() {
		a.themeResizeArmGen = gen
	}
}

// fitWindowToScreen sizes the window to the display's usable area and recenters: the rescue for a window bigger than
// the monitor.
func (a *App) fitWindowToScreen() {
	uw, uh := a.ctx.WindowDisplayUsable()
	if uw <= 0 || uh <= 0 {
		a.applyWindowSize(config.DefaultWindowW, config.DefaultWindowH)
		return
	}
	a.applyWindowSize(uw, uh) // ClampWindowSize keeps it within the usable bounds
}

// applyFullscreen toggles borderless fullscreen and persists it; leaving snaps back to a clamped windowed size.
func (a *App) applyFullscreen(on bool) {
	a.ctx.SetWindowFullscreen(on)
	a.d.Prefs.Update(func(sn *config.Settings) { sn.WindowFull = on })
	if !on {
		w, h := a.d.Prefs.Load().WindowSize()
		if w <= 0 || h <= 0 {
			w, h = config.DefaultWindowW, config.DefaultWindowH
		}
		uw, uh := a.ctx.WindowDisplayUsable()
		w, h = config.ClampWindowSize(w, h, uw, uh)
		a.ctx.ResizeWindow(w, h)
	}
}

// toggleFullscreen flips fullscreen, shared by F11 and the Settings checkbox.
func (a *App) toggleFullscreen() { a.applyFullscreen(!a.d.Prefs.Load().WindowFull) }

// effectiveShowname is the name outgoing messages carry: the courtroom override when filled, else the Settings
// showname.
func (a *App) effectiveShowname() string {
	if s := strings.TrimSpace(a.draftRef().Showname); s != "" {
		return s
	}
	return a.d.Prefs.Load().Showname
}

// ensureNameOpts rebuilds the cached name-picker options (a leading "▾", then the saved shownames) only when the preset
// count changes.
func (a *App) ensureNameOpts() {
	if n := a.d.Prefs.Load().ShownameCount(); a.nameOpts == nil || n != a.nameOptsLen {
		a.nameOptsLen = n
		a.nameOpts = append([]string{"▾"}, a.d.Prefs.Load().ShownameList()...)
	}
}

// pickNameDropdown draws the ▾ showname picker at r and returns the chosen preset, or "" if none; shown only when
// presets exist.
func (a *App) pickNameDropdown(id string, r sdl.Rect) string {
	if len(a.nameOpts) <= 1 {
		return ""
	}
	if next, changed := a.ctx.Dropdown(id, r, a.nameOpts, 0); changed && next > 0 {
		return a.nameOpts[next]
	}
	return ""
}

// updatePresence pushes (or clears) the Discord activity from the user's per-field choices; the presence worker owns
// all I/O.
func (a *App) updatePresence() {
	if a.d.Presence == nil {
		return
	}
	dp := a.d.Prefs.Load().DiscordRPC
	if !dp.Enabled {
		a.d.Presence.Clear()
		return
	}
	if a.activeState().sess == nil {
		// In the lobby, keep "Playing AsyncAO" up; no server/character applies and no elapsed timer (it would reset on
		// every connect).
		a.d.Presence.Set(presence.Activity{Details: "In the lobby"})
		return
	}
	act := presence.Activity{Start: a.activeState().connAt, Details: "In court"}
	if dp.ShowServer && a.activeState().serverName != "" {
		act.Details = "On " + a.activeState().serverName
	}
	var parts []string
	if dp.ShowName {
		if n := strings.TrimSpace(a.effectiveShowname()); n != "" {
			parts = append(parts, n)
		}
	}
	if dp.ShowChar {
		if ch := a.myCharName(); ch != "" {
			if len(parts) > 0 {
				parts = append(parts, "as "+ch)
			} else {
				parts = append(parts, ch)
			}
		}
	}
	if dp.ShowArea && a.activeState().curArea != "" {
		parts = append(parts, "— "+a.activeState().curArea)
	}
	act.State = strings.Join(parts, " ")
	a.d.Presence.Set(act)
}

// hdid is the device ID AO servers key bans on, for the server at wsURL: derived from stable per-machine roots and
// bound to that one server (hwid.For), so the id a server receives can't be replayed against another. See
// internal/hwid.
func hdid(wsURL string) string { return hwid.For(wsURL) }

// dispatchConnection drains the active connection's incoming packets into the tabs of its players each frame.
func (a *App) dispatchConnection() {
	if st := a.activeState(); st.conn == nil || st.sess == nil {
		return
	}
	a.dispatchActiveConnection()
}

func (a *App) handleSessionEvents(events []courtroom.Event) {
	var alerts tab.Alerts
	a.handleSessionEventsWith(events, &alerts)
	a.deliverAlertsForState(a.activeState(), &alerts)
}

// handleSessionEventsWith is handleSessionEvents plus the per-packet alert collector shared by a connection's players.
func (a *App) handleSessionEventsWith(events []courtroom.Event, alerts *tab.Alerts) {
	for _, ev := range events {
		// The tab half first: logs, alerts and tab state follow the rules every tab follows (tabevents.go).
		if !a.handleTabEventWith(a.activeState(), nil, ev, alerts) {
			continue
		}
		// The screen half: what only the tab on screen does.
		switch ev.Kind {
		case courtroom.EventAssetURL:
			a.rebuildAssetOrigin()
		case courtroom.EventReady:
			a.rebuildAssetOrigin()
			a.prefetchCharIcons()
			a.sendCasingPrefs()
			a.prewarmServer()
			a.d.Prefs.RememberServerOrigin(a.activeState().serverKey, a.activeState().sess.AssetURL)
			a.d.Prefs.RememberServerVisit(a.activeState().serverKey, a.activeState().serverName, a.now())
			a.autoLoginOnReady()
		case courtroom.EventMusic:
			// The tab half logs the change (tabevents.go); the stream itself is the music policy's job.
		// These arms only rebuild the roster from what the server pushed; there is no automatic /gas refetch (see
		// liveroster.go).
		case courtroom.EventCharsUpdated:
			a.activeScreen().charLower = nil // names may have changed; rebuild lazily
			a.ward.rosterRev++               // and the Wardrobe's list
			a.rebuildLiveRoster()            // pre-snapshot fallback only
		case courtroom.EventAreasUpdated:
			a.rebuildLiveRoster()
			a.activeState().amICMNow = a.amICM() // the ARUP CM column may have changed — refresh the cached flag
			a.activeScreen().areaInfoSeq++       // invalidate the area-list word-wrap cache (screens.go areaWrapped)
		case courtroom.EventPlayersUpdated:
			a.rebuildLiveRoster()
			a.activeState().amICMNow = a.amICM() // a PU may have moved us to another area — refresh the cached flag  // server-pushed PR/PU: the live roster's primary source
			a.maybeFollowJump()                  // follow-a-player (M3): trail the followed UID across areas
			a.recordAreaHistory()                // area history (M3): note our own area into the MRU list
		case courtroom.EventCharPicked:
			// Diagnostic: the server's PV echo, the char_id it actually assigned us. Compare with the CC char_id logged
			// on pick to tell a wire/server desync from a roster-display problem.
			if ev.Int >= 0 && ev.Int < len(a.activeState().sess.Chars) {
				a.pushDebug(fmt.Sprintf("server assigned char_id=%d (%s)", ev.Int, a.activeState().sess.Chars[ev.Int].Name))
			}
			side, ini := a.activeState().reconnectSide, a.activeState().reconnectIni
			a.enterCourtroom()
			// A reconnect re-picks the draft's character and keeps the chosen position/iniswap, which a fresh entry
			// normally clears.
			if side != "" {
				a.draftRef().Side = side
			}
			if ini != "" {
				a.draftRef().Iniswap = ini
				a.loadCharINI()
			}
			a.activeState().reconnectSide, a.activeState().reconnectIni, a.activeState().reconnectChar = "", "", ""
		case courtroom.EventOOC:
			a.scanModActionOOC(ev.Name, ev.Text) // #60: optional ban/kick/mute feedback sound
		case courtroom.EventMessage:
			if ev.Message != nil {
				if sn := ev.Message.SFXName; sn != "" && sn != "0" && sn != "1" {
					a.activeScreen().lastSFXName = sn // M11: remember the most-recent SFX for one-click "Mute last SFX"
				}
				if cn := ev.Message.CharName; cn != "" {
					a.activeScreen().lastBlipChar = cn // M11: remember the most-recent speaker for one-click per-char blip volume
				}
			}
		case courtroom.EventHP:
			// Direction decides the penalty sfx (set_hp_bar compares the new state with the previous one).
			if idx := ev.Int - 1; idx >= 0 && idx < len(a.activeScreen().hpPrev) {
				if ev.Int2 > a.activeScreen().hpPrev[idx] {
					a.playThemeSFX("hp_increased_sfx")
				} else if ev.Int2 < a.activeScreen().hpPrev[idx] {
					a.playThemeSFX("hp_decreased_sfx")
				}
				a.activeScreen().hpPrev[idx] = ev.Int2
			}
		case courtroom.EventWTCE:
			a.handleWTCE(ev.Text, ev.Int)
		case courtroom.EventModcall:
			// AO2's ui_guard silences only the modcall alert (courtroom.cpp:4997-5001: sound and window flash); the OOC
			// line and auto-clip still land, so a guarded mod loses the interruption, never the report. The screen
			// sound/flash belongs to this active tab even when a background player was the first recipient and already
			// took the connection's once-per-packet toast/clip alert.
			if !a.activeState().modcallGuard {
				a.playThemeSFX("mod_call")
				a.ctx.FlashWindow()
			}
		case courtroom.EventAuth:
			// Mod now: re-pull /getarea so IPIDs (mod-only, absent from PR/PU) reach the roster; the first auto-pull
			// can fire before this auto-login lands.
			if ev.Int >= 1 && a.activeState().sess != nil {
				a.fetchRoster()
			}
		case courtroom.EventCase:
			if enabled, roles := a.d.Prefs.Load().Casing(); enabled && ev.Int&roles != 0 {
				a.playThemeSFX("case_call")
				a.ctx.FlashWindow()
			}
		case courtroom.EventNotice:
			// BB is AO2's call_notice, shown in a modal (courtroom.cpp). Do both: the OOC log keeps it searchable, the
			// box makes it copyable and unmissable. serverNoticeInfo, so dismissing touches nothing; the connection is
			// fine.
			if strings.TrimSpace(ev.Text) != "" {
				a.openServerNotice(serverNoticeInfo, serverNoticeInfoTitle, a.activeState().serverName, ev.Text)
			}
			a.ctx.FlashWindow()
		case courtroom.EventMuted:
			// The server (un)muted us: the IC input shows a muted chip and refuses sends while Session.Muted is set
			// (AO2 set_mute disables ui_ic_chat_message).
			a.ctx.FlashWindow()
		case courtroom.EventEvidence:
			a.activeScreen().evidAsk = nil  // list replaced; thumbnail pacing resets
			a.activeScreen().evidScroll = 0 // a fresh list scrolls from the top
			if a.activeScreen().evidIdx >= len(a.activeState().sess.Evidence) {
				a.activeScreen().evidIdx = -1
			}
		case courtroom.EventEvidenceChanged:
			// One item changed (PE/EE/DE relay): keep the selection and scroll, only fix the cursor when a delete
			// removed or shifted it.
			if ev.Int2 == courtroom.EvidenceOpDelete {
				if a.activeScreen().evidIdx == ev.Int {
					a.activeScreen().evidIdx = -1
					a.activeScreen().evidEditing = false
					a.activeScreen().evidConflict = false
				} else if a.activeScreen().evidIdx > ev.Int {
					a.activeScreen().evidIdx--
				}
			} else if ev.Int2 == courtroom.EvidenceOpEdit && a.activeScreen().evidEditing && a.activeScreen().evidIdx == ev.Int {
				// Someone else edited the item we're mid-edit on: snapshot the incoming values and offer Keep mine /
				// Accept theirs instead of clobbering unsaved work.
				a.activeScreen().evidIncoming = a.activeState().sess.Evidence[ev.Int]
				a.activeScreen().evidConflict = true
			}
		case courtroom.EventDisconnect:
			a.connErr = ev.Text
			a.pushDebug("disconnected: " + ev.Text)
			// KK/KB/BD surface as "Kicked: ..." / "Banned: ...": play the matching sound (cooldown-gated) before the
			// session tears down; the audio device is app-level and keeps playing.
			switch {
			case strings.HasPrefix(ev.Text, "Kicked"):
				a.playModActionSFX(render.ModKick)
			case strings.HasPrefix(ev.Text, "Banned"):
				a.playModActionSFX(render.ModBan)
			}
			// Freeze the courtroom under the dialog (or tear down to the lobby with no room).
			// EventDisconnect is only ever a KK/KB/BD kick/ban (session.go:696-701), so a kick or ban never arms a
			// retry. Return, not continue: the freeze keeps a.activeState().sess/a.activeState().room alive, so further events in this batch would
			// apply to the frozen room.
			a.handleInvoluntaryDrop(ev.Text)
			return
		case courtroom.EventCommandsUpdated, courtroom.EventSettingsUpdated:
			continue
		case courtroom.EventDebug:
			// Protocol-level diagnostics (unhandled headers, dropped MS): debug overlay only.
			a.pushDebug("server: " + ev.Text)
			continue
		}
		if a.recActive { // M16: tap the scene event stream for a replay recording
			a.recordEvent(ev)
		}
		a.bufferReplayEvent(ev) // instant-replay rolling buffer (no-op unless the opt-in pref is on)
		if a.activeState().room != nil {
			a.activeState().room.HandleEvent(ev)
		}
	}
}

// musicLogColor is the IC colour of the "has played a song" line: AO default white, as AO2-Client handle_song's
// p_color.
const musicLogColor = 0

// logMusicChange adds AO2/webAO's "<name> has played a song: <song>" (or "has stopped the music") line to the IC log
// when a real player changed the music; system/area music and area-name transfers don't log.
func (a *App) logMusicChange(s *sessionState, ev courtroom.Event) {
	a.logMusicChangeWithRules(s, a.tabRulesFor(s), ev)
}

// logMusicChangeWithRules is logMusicChange against an AlertRules snapshot (used by the tab event adapter).
func (a *App) logMusicChangeWithRules(s *sessionState, rules tab.AlertRules, ev courtroom.Event) {
	cid := ev.Int
	if s.sess == nil || cid < 0 || cid >= len(s.sess.Chars) {
		return // no player to attribute it to (system/area change or bad id)
	}
	action, song, ok := courtroom.MusicAction(ev.Text)
	if !ok {
		return // an area-name transfer, not a song
	}
	name := ev.Name // the MC packet's showname (field 2)
	if name == "" {
		name = s.sess.Chars[cid].Name // fall back to the character name
	}
	if name == "" {
		name = "Someone"
	}
	line := name + " " + action
	if song != "" {
		disp := song
		if rules.ShowSongURL && ev.Text != "" {
			disp = ev.Text // opt-in: the full song URL / raw track instead of the name
		}
		line += ": " + disp
	}
	a.pushIC(s, line, musicLogColor, "") // system line: no friend tint, no name-tint/pair
}

// icLogEntry builds what the IC log stores for an incoming message: the display line, the real speaker, the rune offset
// of the body in the line, and the body's colour runs. The head is resolved once so the offset and the line formatters
// can't disagree.
func icLogEntry(m *protocol.ChatMessage, forceChar bool, ini courtroom.IniShowname) (line, speaker string, bodyRuneStart int, styles []scene.StyleRun) {
	speaker = icSpeakerName(m, forceChar, ini)
	body, styles := icBodyStyled(m)
	if len(styles) == 1 && styles[0].Color == courtroom.ColorDefault && !styles[0].Bold && !styles[0].Italic {
		styles = nil // a plain message: keep the cheap single-colour log path
	}
	head := speaker + ": "
	return head + body, speaker, utf8.RuneCountInString(head), styles
}

// icBodyStyled returns an IC message's display body and its inline-colour runs. Emoji expand first (this commutes with
// markup stripping), then the typewriter strips markup and records the runs in one pass, the same parser the chatbox
// uses; styles is a single default run for a plain message.
func icBodyStyled(m *protocol.ChatMessage) (string, []scene.StyleRun) {
	raw := courtroom.ExpandInlineEmotes(courtroom.StripSpriteStyle(m.Message), inlineEmoteFor)
	tw := courtroom.NewTypewriter()
	tw.Start(raw)
	return tw.Text(), tw.Styles()
}

// icSpeakerName is the name an IC log line is prefixed with: the same chain the name plate draws
// (courtroom.DisplayName). Canon's log_chatmessage goes through get_showname too (courtroom.cpp:2528-2538); a second
// local rule would let the surfaces drift. Stored on the entry so per-speaker colours tint exactly that prefix.
func icSpeakerName(m *protocol.ChatMessage, forceChar bool, ini courtroom.IniShowname) string {
	return courtroom.DisplayName(m, forceChar, ini)
}

// icPos is an IC message's normalized position (wire Side), lowercased and trimmed so the pos filter and ICLine.Pos
// agree; "" for a system line.
func icPos(m *protocol.ChatMessage) string {
	if m == nil {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(m.Side))
}

// installAssetOrigin points this session's URL builder at origin, the one place rebuildAssetOrigin mints one. It also
// clears that origin's remembered misses, so reconnecting is the moment a repacked server gets a clean slate. Scoped to this origin because
// one media system serves every open tab. Both jobs live here so an origin can't be installed without the flush.
func (a *App) installAssetOrigin(origin string) {
	a.activeState().urls = courtroom.NewURLBuilder(origin).WithCharCase(a.charCasingFor(origin))
	if a.activeState().room != nil {
		a.activeState().room.SetURLs(a.activeState().urls) // the room lives with the tab, so it follows the new origin
	}
	a.d.Hosts.ForgetMissing(origin) // nil-safe: a headless App has no hosts and nothing to forget
}

// applyAssetHosts hands the connected server's extra asset hosts to the media system.
func (a *App) applyAssetHosts() {
	a.activeState().assetHosts = a.d.Prefs.Load().ServerAssetHosts(a.activeState().serverKey)
	a.d.Hosts.SetExtra(a.activeState().urls.Origin(), a.activeState().assetHosts)
}

// logHostLists writes each extra host's format-list result to the debug log once it lands.
func (a *App) logHostLists() {
	gen := a.d.Hosts.ExtraChanges()
	if gen == a.activeState().hostListsSeen {
		return
	}
	a.activeState().hostListsSeen = gen
	for _, host := range a.activeState().assetHosts {
		state := a.d.Hosts.ExtraState(host)
		if state == media.ManifestUnchecked || a.activeState().hostListsLogged[host] == state {
			continue
		}
		if a.activeState().hostListsLogged == nil {
			a.activeState().hostListsLogged = map[string]media.ManifestState{}
		}
		a.activeState().hostListsLogged[host] = state
		text, _ := hostListLabel(state)
		a.pushDebug("extensions.json: extra host " + host + ": " + text)
	}
}

// rebuildAssetOrigin wires the URL builder to local mounts or the server's
// asset URL, in that priority (the no-streaming checkbox wins).
func (a *App) rebuildAssetOrigin() {
	// Deferred and first: this function has three exits (local-mode, no-asset-URL error, normal tail), and
	// the folders need the origin the body installs. This is the one funnel settings.go routes mount changes through.
	defer a.applyFolders()
	// Cache the local:// origin the evidence panel's "stream from server" toggle reads local images from ("" when no
	// mounts, so it falls back to streaming).
	if _, mounts := a.localAssets(); len(mounts) > 0 {
		a.activeScreen().evidLocalOrigin = assets.LocalOriginFor(mounts)
	} else {
		a.activeScreen().evidLocalOrigin = ""
	}
	if enabled, mounts := a.localAssets(); enabled && len(mounts) > 0 {
		// The folders answer for this origin (applyFolders, deferred above).
		localOrigin := assets.LocalOriginFor(mounts)
		a.installAssetOrigin(localOrigin)
		log.Printf("ui: local asset mode over %d mounts", len(mounts))
		return
	}
	origin := ""
	if a.activeState().sess != nil {
		origin = a.activeState().sess.AssetURL
	}
	if origin == "" {
		a.connErr = `server provided no asset URL — set Settings > Assets > Asset source to "Only use my folders"`
		return
	}
	a.installAssetOrigin(origin)
	a.applyAssetHosts()
	if host := hostOfURL(origin); host != "" {
		a.d.Client.PreResolve(context.Background(), strings.Split(host, ":")[0])
	}
	a.fetchManifestAsync()
}

// pickCharacter asks the server for a character (CC -> PV -> EventCharPicked).
func (a *App) pickCharacter(idx int) {
	// Log the char_id we put on the wire in CC, to compare with the server-assigned id logged at EventCharPicked.
	if idx >= 0 && idx < len(a.activeState().sess.Chars) {
		a.pushDebug(fmt.Sprintf("char pick → CC char_id=%d (%s)", idx, a.activeState().sess.Chars[idx].Name))
	}
	// Warm this character's char.ini as we send CC so the fetch overlaps the CC -> PV round-trip (/randomchar and
	// Ctrl+R never pre-warm on hover). warmCharINI's iniWarmed guard makes hover-then-click a no-op.
	if idx >= 0 && idx < len(a.activeState().sess.Chars) {
		a.warmCharINI(a.activeState().sess.Chars[idx].Name)
	}
	a.activeState().sess.PickCharacter(idx)
}

// isOfficialVanilla matches the AO official vanilla base by asset host, or the official vanilla server by connected
// server key, so joining it uses the vanilla format profile.
func (a *App) isOfficialVanilla(assetHost string) bool {
	h := strings.ToLower(assetHost)
	return strings.Contains(h, "attorneyoffline.de") ||
		strings.Contains(strings.ToLower(a.activeState().serverKey), "vanilla.aceattorneyonline.com")
}

// casingProbeResult carries an asset-casing probe's outcome back to the render thread.
type casingProbeResult struct {
	host   string
	casing uint8
}

// charCasingFor resolves the character-folder casing for origin's host: the manual pref as-is, or with CharCaseAuto the
// learned casing (lowercase until learned). Resolving Auto here keeps it out of the SDL-free URLBuilder.
func (a *App) charCasingFor(origin string) uint8 {
	c := a.d.Prefs.Load().AssetCharCase
	if c != courtroom.CharCaseAuto {
		return c // manual (incl. the lowercase default) — no probing, no learning
	}
	if host := hostOfURL(origin); host != "" {
		if learned, ok := a.charCaseLearned[host]; ok {
			return learned
		}
	}
	return courtroom.CharCaseLower // Auto, not yet learned → the safe default
}

// maybeProbeCasing starts a one-time casing probe for the current server, only with Auto casing, a known char list and
// an unprobed host.
func (a *App) maybeProbeCasing() {
	if a.d.Prefs.Load().AssetCharCase != courtroom.CharCaseAuto || a.casingProbing || a.activeState().sess == nil {
		return
	}
	origin := a.activeState().urls.Origin()
	host := hostOfURL(origin)
	if host == "" || !strings.HasPrefix(origin, "http") || a.casingProbedHost == host {
		return // not a network origin, or already handled this host this session
	}
	name := ""
	for i := range a.activeState().sess.Chars {
		if n := strings.TrimSpace(a.activeState().sess.Chars[i].Name); n != "" {
			name = n
			break
		}
	}
	if name == "" {
		return // no character names yet — try again next frame
	}
	a.casingProbing = true
	a.casingProbedHost = host
	go a.probeCasing(host, name, origin)
}

// probeCasing fetches character name's icon in each casing (lowercase, first-cap, title) and reports the first that
// exists, so Auto stays lowercase unless lowercase 404s. Two icon formats per casing; the burst is one-time per server
// (the sanctioned exception to one probe per asset). Background goroutine: touches only the result channel.
func (a *App) probeCasing(host, name, origin string) {
	ctx, cancel := context.WithTimeout(context.Background(), smallFetchTimeout)
	defer cancel()
	winner := courtroom.CharCaseLower
	for _, cc := range []uint8{courtroom.CharCaseLower, courtroom.CharCaseFirstCap, courtroom.CharCaseTitle} {
		base := courtroom.NewURLBuilder(origin).WithCharCase(cc).CharIcon(name)
		found := false
		for _, ext := range []string{config.ExtPNG, config.ExtWebP} {
			if _, err := assets.Raw(ctx, a.d.Media, base+ext); err == nil {
				found = true
				break
			}
		}
		if found {
			winner = cc
			break
		}
	}
	select {
	case <-a.casingRes:
	default:
	}
	a.casingRes <- casingProbeResult{host: host, casing: winner}
}

// pollCasingProbe lands a casing probe: record the casing for its host and, if still on that server, apply it to the
// URL builder. Render thread.
func (a *App) pollCasingProbe() {
	select {
	case res := <-a.casingRes:
		a.casingProbing = false
		if a.charCaseLearned == nil {
			a.charCaseLearned = map[string]uint8{}
		}
		a.charCaseLearned[res.host] = res.casing
		if hostOfURL(a.activeState().urls.Origin()) == res.host { // still on this server → apply now
			a.activeState().urls = a.activeState().urls.WithCharCase(res.casing)
		}
		a.pushDebug("asset casing auto-detect: " + res.host + " → " + charCaseName(res.casing))
	default:
	}
}

// charCaseName is a short label for a resolved casing (debug log).
func charCaseName(c uint8) string {
	switch c {
	case courtroom.CharCaseFirstCap:
		return "First cap"
	case courtroom.CharCaseTitle:
		return "Title"
	default:
		return "lowercase"
	}
}

// vanillaManifest is the official vanilla server's formats: it publishes no extensions.json, and its art is PNG.
const vanillaManifest = `{
	"charicon_extensions": [".png"],
	"emote_extensions": [".apng", ".webp", ".png"],
	"emotions_extensions": [".png"],
	"background_extensions": [".png"]
}`

// fetchManifestAsync reads <origin>/extensions.json (webAO convention) into the media system, so the first asset of
// each class costs one request.
func (a *App) fetchManifestAsync() {
	origin := a.activeState().urls.Origin()
	if a.originSeeded(origin) || !strings.HasPrefix(origin, "http") {
		return
	}
	a.markOriginSeeded(origin)
	host := hostOfURL(origin)
	if a.isOfficialVanilla(host) {
		a.d.Hosts.AllowManifest(origin, []byte(vanillaManifest))
		a.pushDebug("formats: the vanilla server's built-in list for " + host)
		return
	}
	hosts := a.d.Hosts
	ch := a.manifestRes
	go func() {
		res := seedOriginFormats(hosts, origin)
		mf := manifestFetch{host: host, seeded: res.seeded, status: res.status, err: res.err}
		// pollManifest treats a nil err as "seeded". A host with no manifest or an unreadable one is not a seed, so
		// surface it as an error and let pollManifest log "learn per probe instead".
		if res.status != seedApplied && mf.err == nil {
			mf.err = network.ErrAssetNotFound
		}
		select {
		case <-ch:
		default:
		}
		ch <- mf
	}()
}

// originSeeded reports whether origin's extensions.json was already fetched and seeded this session. The empty origin
// is never seeded.
func (a *App) originSeeded(origin string) bool {
	if origin == "" {
		return false
	}
	_, ok := a.activeState().manifestSeeded[origin]
	return ok
}

// markOriginSeeded records origin as seeded this session. Render thread only (the map is unsynchronized).
func (a *App) markOriginSeeded(origin string) {
	if origin == "" {
		return
	}
	if a.activeState().manifestSeeded == nil {
		a.activeState().manifestSeeded = map[string]struct{}{}
	}
	a.activeState().manifestSeeded[origin] = struct{}{}
}

// seedStatus is the outcome of a diagnostic origin-seeding pass, so a content report can say why a host's formats were
// or weren't learned.
type seedStatus int

const (
	seedSkipped seedStatus = iota // not attempted (non-http origin)
	seedApplied                   // extensions.json fetched + parsed; N classes seeded
	seedAbsent                    // no reachable extensions.json (host publishes none)
	seedFailed                    // reachable but unparseable / transport fault
)

// seedResult carries a seed pass's outcome back to its caller. seeded is the number of classes written to the learned
// table (0 unless seedApplied); it only feeds the report's status line, since probeRef reads the learned table
// directly.
type seedResult struct {
	status seedStatus
	seeded int
	err    error
}

// seedOriginFormats reads origin's extensions.json into the media system; it blocks, so the connect path and the
// diagnostic passes (content report, export loader) run it off the render thread. absent (a clean 404) is distinct
// from failed (transport or parse fault) so the panel can say which.
func seedOriginFormats(hosts *assets.Hosts, origin string) seedResult {
	if hosts == nil || !strings.HasPrefix(origin, "http") || hostOfURL(origin) == "" {
		return seedResult{status: seedSkipped}
	}
	ctx, cancel := context.WithTimeout(context.Background(), smallFetchTimeout)
	defer cancel()
	data, err := hosts.FetchManifest(ctx, origin)
	if err != nil {
		if errors.Is(err, network.ErrAssetNotFound) {
			return seedResult{status: seedAbsent} // host ships no extensions.json
		}
		return seedResult{status: seedFailed, err: err}
	}
	lists, perr := media.ParseManifest(data)
	if perr != nil {
		return seedResult{status: seedFailed, err: perr}
	}
	return seedResult{status: seedApplied, seeded: len(lists)}
}

// pollManifest reports a finished extensions.json read on the debug lane.
func (a *App) pollManifest() {
	select {
	case res := <-a.manifestRes:
		a.noteManifestStatus(res.host, res.status)
		if res.err != nil {
			a.pushDebug("extensions.json: " + res.err.Error() + " — formats learn per probe instead")
			return
		}
		a.pushDebug(fmt.Sprintf("extensions.json: %d format classes for %s", res.seeded, res.host))
	default:
	}
}

// noteManifestStatus records whether a host published a usable extensions.json, for Settings -> Assets. Render thread
// only (the map is unsynchronized); bounded by the distinct asset hosts visited in a session.
func (a *App) noteManifestStatus(host string, st seedStatus) {
	if host == "" {
		return
	}
	if a.activeState().manifestStatus == nil {
		a.activeState().manifestStatus = map[string]seedStatus{}
	}
	a.activeState().manifestStatus[host] = st
}

// fontLoad is one font-override read result: file bytes in chain order plus a verdict for the settings status.
type fontLoad struct {
	names []string
	data  [][]byte
	note  string
}

// fontFileMaxBytes bounds one override font file (a CJK TTC is about 20 MiB).
const fontFileMaxBytes = 64 << 20

// applyFontConfig installs the IC/OOC override font chain from prefs through one resolver so launch and the live
// Settings toggles can't disagree: the dyslexia toggle first (embedded OpenDyslexic, no disk), else the manual
// font-path chain (read off-thread), else the built-in font.
func (a *App) applyFontConfig() {
	// The themed layout bakes each toggle label truncated against the chrome face (themeLayoutCache.toggleLabel) and
	// the cache key knows nothing about fonts, so changing the face must invalidate it or labels stay measured against
	// the old one. Theme applies already invalidate; this covers the font sources.
	defer a.invalidateThemeCanvases()

	switch fontChainSource(a.d.Prefs.Load().DyslexiaFont, a.d.Prefs.Load().FontOverridePaths) {
	case fontSourceDyslexia:
		a.ctx.SetFontChain([]string{dyslexiaFontName}, [][]byte{openDyslexicOTF})
		// Font-everywhere (opt-in): the same face drives the chrome; otherwise restore the embedded chrome.
		if a.d.Prefs.Load().FontEverywhere {
			a.ctx.SetChromeFont(openDyslexicOTF)
		} else {
			a.ctx.SetChromeFont(nil)
		}
		a.stage().InvalidateChatText() // re-raster the visible message in the new font
	default:
		// Manual font paths win; else the active theme's own bundled .ttf; else the embedded font (loadFontChainAsync
		// clears on an empty string).
		paths := strings.TrimSpace(a.d.Prefs.Load().FontOverridePaths)
		if paths == "" {
			paths = a.themeFontFile
		}
		a.loadFontChainAsync(paths)
	}
}

// loadFontChainAsync reads the override font files off-thread (semicolon- or comma-separated, chain order, at most
// fontChainCap) and lands them on fontRes. An empty list clears the override immediately.
func (a *App) loadFontChainAsync(raw string) {
	paths := strings.FieldsFunc(raw, func(r rune) bool { return r == ';' || r == ',' })
	if len(paths) == 0 {
		a.ctx.SetFontChain(nil, nil)
		a.ctx.SetChromeFont(nil)       // no override chain → the chrome is embedded again
		a.stage().InvalidateChatText() // re-raster the visible message with the embedded font
		return
	}
	if len(paths) > fontChainCap {
		paths = paths[:fontChainCap]
	}
	ch := a.fontRes
	go func() {
		var res fontLoad
		var failed []string
		for _, p := range paths {
			p = strings.TrimSpace(strings.Trim(strings.TrimSpace(p), `"`))
			if p == "" {
				continue
			}
			data, err := os.ReadFile(p)
			if err != nil || len(data) == 0 || len(data) > fontFileMaxBytes {
				failed = append(failed, filepath.Base(p))
				continue
			}
			res.names = append(res.names, filepath.Base(p))
			res.data = append(res.data, data)
		}
		switch {
		case len(res.data) == 0:
			res.note = "Font override: no readable font files — keeping the embedded font"
		case len(failed) > 0:
			res.note = fmt.Sprintf("Font chain: %s (skipped: %s)",
				strings.Join(res.names, " → "), strings.Join(failed, ", "))
		default:
			res.note = "Font chain: " + strings.Join(res.names, " → ")
		}
		select {
		case ch <- res:
		default: // a newer load superseded this one
		}
	}()
}

// pollFontChain lands override font bytes on the render thread: install the chain and force a chat re-raster.
func (a *App) pollFontChain() {
	select {
	case res := <-a.fontRes:
		// Precedence guard: if the dyslexia toggle flipped on while this chain loaded off-thread, the embedded font
		// already won.
		if len(res.data) > 0 && !a.d.Prefs.Load().DyslexiaFont {
			a.ctx.SetFontChain(res.names, res.data)
			// Font-everywhere (opt-in): the chain's primary face drives the chrome; otherwise restore the embedded
			// chrome. On a failed open the chrome keeps the embedded font and the note says so.
			if !a.d.Prefs.Load().FontEverywhere {
				a.ctx.SetChromeFont(nil)
			} else if !a.ctx.SetChromeFont(res.data[0]) {
				res.note += " — chrome font failed to open, whole-UI font stays embedded"
			}
		}
		a.stage().InvalidateChatText()
		settings.statusLine = clampLine(res.note)
		a.pushDebug(res.note)
	default:
	}
}

// prefetchCharIcons warms the first screenfuls of icons; the rest load on demand from drawCharCell, since a huge burst
// would only shed itself from the low lane.
func (a *App) prefetchCharIcons() {
	if a.activeState().sess == nil || a.activeState().urls.Origin() == "" {
		return
	}
	for i, c := range a.activeState().sess.Chars {
		if i >= charIconWarmup {
			break
		}
		a.d.Media.Get(assets.ChainKey(a.activeState().urls.CharIcon(c.Name), assets.AssetTypeCharIcon), media.Later, 0) // AssetType: CharIcon
	}
}

func (a *App) enterCourtroom() {
	if a.activeState().sess == nil {
		return
	}
	// Fresh entry from char select starts clean and the side waits on the new char.ini. Tab reactivation must not run
	// these: activateTab calls buildRoom directly so the parked iniswap and /pos override survive.
	a.draftRef().Iniswap = ""
	a.draftRef().Side = ""
	a.draftRef().SideFromINI = ""         // the fresh character's char.ini sets the side again
	a.activeScreen().charDefaultSide = "" // a fresh character declares its own default; the old one must not outlive it
	// A fresh entry or character switch starts at the first emote. Reactivation skips this so each tab keeps its emote
	// selection; pollCharINI clamps rather than resets.
	a.draftRef().EmoteIdx, a.activeScreen().emoteRow = 0, 0
	// A fresh character must not inherit the previous character's last staged message, or buildRoom's stageRestoreMsg
	// re-stages the old speaker's sprite. Tab reactivation keeps it.
	a.activeState().sess.LastIC = nil
	a.buildRoom()
	a.applyWardrobeWear()
}
