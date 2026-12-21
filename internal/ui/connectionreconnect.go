package ui

import (
	"context"
	"strings"
	"sync/atomic"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/connection"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// pendingReconnect is one off-thread dial for a reconnecting connection; its result is picked up on the main thread.
type pendingReconnect struct {
	conn      *connection.Connection
	res       *uikit.AsyncResult[reconnectDialResult]
	cancel    context.CancelFunc
	cancelled atomic.Bool
}

type reconnectDialResult struct {
	sock *protocol.Conn
	err  error
}

// watchPinnedConnectionDrop closes the pinned pane and tells the player which server dropped and why as soon as its
// connection leaves Live, including while it is only reconnecting (auto-reconnect on).
func (a *App) watchPinnedConnectionDrop() {
	t := a.splitTab
	if t == nil || t.state == nil || t.state.conn == nil {
		return
	}
	st := t.state.conn.Status()
	if st.Phase != connection.Reconnecting {
		return
	}
	reason := st.Text
	if reason == "" {
		reason = "connection lost"
	}
	a.toast.Show(clampLine("Pinned server "+t.state.serverName+" disconnected: "+reason), time.Now())
	a.clearSplit()
}

// anyConnectionOpen reports whether the active session or any tab has a connection that could need reconnect work.
func (a *App) anyConnectionOpen() bool {
	if len(a.tabs) == 0 {
		return a.activeState().conn != nil // the common tab-less test/lobby case: no loop to walk
	}
	if a.activeState().conn != nil {
		return true
	}
	for _, t := range a.tabs {
		if t != nil && t.state != nil && t.state.conn != nil {
			return true
		}
	}
	return false
}

// pollConnectionReconnects is the reconnect pump, called from both Frame and Background. The tab set decides which
// connections are due; finished retry dials are landed first, then an off-thread dial starts for each due connection.
func (a *App) pollConnectionReconnects() {
	if len(a.reconnectDials) == 0 && len(a.tabs) == 0 && a.splitTab == nil && a.activeState().conn == nil {
		return // nothing connected and nothing retrying: the idle pass touches no tab machinery
	}
	a.watchPinnedConnectionDrop()
	a.drainReconnectDials()
	if len(a.reconnectDials) == 0 && !a.anyConnectionOpen() {
		return // nothing to retry: keep the idle/Background path free of tab-set syncing
	}
	set := a.syncTabSet()
	set.Pump(a.wallNow(), func(c *connection.Connection) {
		first, _ := a.findTab(c, connection.FirstPlayerID)
		if first == nil || first.sess == nil || a.reconnectDialFor(c) != nil {
			a.dialFinished(c) // nothing to restore, or a dial already in flight
			return
		}
		a.startReconnectDial(c)
	})
}

// dialFinished clears the set's in-flight mark for a retry dial.
func (a *App) dialFinished(c *connection.Connection) {
	if a.tabSet != nil {
		a.tabSet.DialFinished(c)
	}
}

// forEachConnection visits every distinct connection the open tabs and the active session reference.
func (a *App) forEachConnection(fn func(*connection.Connection)) {
	a.reconnectScan = a.reconnectScan[:0]
	visit := func(c *connection.Connection) {
		if c == nil || connectionIn(a.reconnectScan, c) {
			return
		}
		a.reconnectScan = append(a.reconnectScan, c)
		fn(c)
	}
	if a.activeState().conn != nil && a.activeState().sess != nil {
		visit(a.activeState().conn)
	}
	for _, t := range a.tabs {
		if t != nil && t.state != nil {
			visit(t.state.conn)
		}
	}
}

func (a *App) reconnectDialFor(c *connection.Connection) *pendingReconnect {
	for _, p := range a.reconnectDials {
		if p.conn == c {
			return p
		}
	}
	return nil
}

func (a *App) startReconnectDial(c *connection.Connection) {
	ctx, cancel := context.WithTimeout(context.Background(), restoreDialTimeout)
	p := &pendingReconnect{conn: c, cancel: cancel}
	p.res = uikit.NewAsyncResult[reconnectDialResult](a.async, func() {
		a.asyncWake()
		if p.cancelled.Load() {
			p.closeLateResult()
		}
	})
	a.reconnectDials = append(a.reconnectDials, p)
	sockets := a.sockets()
	p.res.Start("server reconnect", func(context.Context) (reconnectDialResult, error) {
		defer cancel()
		sock, err := c.Redial(ctx, sockets)
		return reconnectDialResult{sock: sock, err: err}, nil
	})
}

// drainReconnectDials lands any finished retry dial. A failed dial advances the connection's backoff; a successful
// one installs the replacement socket and starts the first player's fresh handshake.
func (a *App) drainReconnectDials() {
	if len(a.reconnectDials) == 0 {
		return
	}
	remaining := a.reconnectDials[:0]
	for _, p := range a.reconnectDials {
		if r, err, ok := p.res.Take(); ok {
			if err != nil {
				r.err = err
			}
			p.cancel()
			if r.err != nil || r.sock == nil {
				if p.conn.Status().Phase == connection.Reconnecting {
					p.conn.MarkReconnectFailed(a.wallNow())
					if r.err != nil {
						a.pushDebug("reconnect failed: " + r.err.Error())
					}
				}
				a.dialFinished(p.conn)
				continue
			}
			if p.conn.Status().Phase != connection.Reconnecting {
				r.sock.Close()
				a.dialFinished(p.conn)
				continue
			}
			if err := p.conn.AttachReconnected(r.sock); err != nil {
				r.sock.Close()
				a.dialFinished(p.conn)
				continue
			}
			a.onConnectionReconnected(p.conn)
			a.dialFinished(p.conn)
		} else {
			remaining = append(remaining, p)
		}
	}
	for i := len(remaining); i < len(a.reconnectDials); i++ {
		a.reconnectDials[i] = nil
	}
	a.reconnectDials = remaining
}

// onConnectionReconnected replaces the first player's Session with a fresh handshake while keeping the tab's logs
// and drafts. The handshake-ready path restores its character/position, writes the reconnected line, replays login
// once and asks the connection for the added players again.
func (a *App) onConnectionReconnected(c *connection.Connection) {
	s, behind := a.findTab(c, connection.FirstPlayerID)
	if s == nil || s.sess == nil {
		c.Close()
		return
	}
	c.SetNotify(uikit.PushWake)
	if a.autoDropConn == c {
		// the automatic retry landed; the frozen-courtroom drop dialog has done its job.
		a.autoDropConn = nil
		if a.tabLayerOpen(disconnectDialogLayerID) {
			a.closeDisconnectDialog()
		}
	}
	oldChar := sessionCharName(s)
	sess := courtroom.NewSession(a.senderFor(c, connection.FirstPlayerID), c.HDID())
	a.replaceSessionForReconnect(s, behind, c, sess, connection.FirstPlayerID, oldChar)
	if behind == nil {
		c.SetKeepalive(sess.KeepalivePacket())
	}
	a.pushDebug("connection " + c.Name() + " reconnected; handshake started")
}

// replaceSessionForReconnect installs sess on s, keeping the draft's character/position/iniswap for the handshake
// ready path. A fresh session normally enters at char select; logs and drafts on s are untouched.
func (a *App) replaceSessionForReconnect(s *sessionState, behind *courtTab, c *connection.Connection, sess *courtroom.Session, id connection.PlayerID, charName string) {
	if charName == "" {
		charName = s.reconnectChar
	}
	s.reconnectChar = charName
	s.reconnectSide = s.draftRef().Side
	s.reconnectIni = s.draftRef().Iniswap
	s.conn = c
	s.playerID = id
	s.sess = sess
	s.autoLoginTried = true // the connection owns the once-per-reconnect login replay
	s.reconnectPending = true
	if behind == nil {
		a.activeState().sess = sess
		// Keep the frozen courtroom on screen while the fresh handshake runs: the room is rebuilt when the server
		// confirms the draft's character, so a reconnect never flashes character select.
	} else if s.room != nil {
		s.room.Silence()
		s.room = nil
	}
}

// onTabHandshakeReady runs when a tab's fresh session reaches DONE. For a reconnected session it restores the draft
// character, logs the reconnected line, and triggers the once-per-connection login and AP replay on the first player.
func (a *App) onTabHandshakeReady(s *sessionState, behind *courtTab) {
	if s == nil || s.sess == nil {
		return
	}
	c := s.conn
	if s.reconnectPending {
		s.reconnectPending = false
		name := s.serverName
		if name == "" && c != nil {
			name = c.Name()
		}
		a.logTabLine(s, behind, "Reconnected to "+name+".", a.tabRulesFor(s))
		if s.reconnectChar != "" {
			for i := range s.sess.Chars {
				if s.sess.Chars[i].Name == s.reconnectChar {
					s.sess.PickCharacter(i)
					break
				}
			}
		}
	}
	if c == nil || s.playerID != connection.FirstPlayerID {
		return
	}
	if c.ReplayPending() {
		c.ReplayAddedPlayers()
	}
	if c.TakeLoginReplay() {
		a.replayAutoLoginFor(s)
	}
	// a restored tab asks the server for its added players again, in the old order, once the first player is back.
	if n := s.restoreAddedPlayers; n > 0 {
		s.restoreAddedPlayers = 0
		for range n {
			if err := c.AddPlayer(connection.FirstPlayerID); err != nil {
				a.pushDebug("restore added player: " + err.Error())
				break
			}
		}
	}
}

// replayAutoLoginFor sends the saved auto-login once on a reconnected connection's first-player session.
func (a *App) replayAutoLoginFor(s *sessionState) {
	if s == nil || s.sess == nil {
		return
	}
	info := a.d.Prefs.Load().ServerWarmInfoFor(s.serverKey)
	if !info.AutoLogin || info.LoginUser == "" {
		return
	}
	name := strings.TrimSpace(s.draftRef().OOCName)
	if name == "" {
		name = a.oocNameOrDefault()
	}
	for _, line := range loginLinesFor(s.sess.Software, info.LoginUser, info.LoginPass) {
		s.sess.SendOOC(name, line)
	}
	a.pushDebug("login replayed after reconnect for " + s.serverKey)
}

// endReplayRefusedTab ends the waiting tab whose AP replay the server refused: it gets its reason and the dead chip's
// ✕. An active added-player tab is switched away from after the dispatch pass so its dead chip and reason stay
// readable.
func (a *App) endReplayRefusedTab(c *connection.Connection, id connection.PlayerID, reason string) {
	if strings.TrimSpace(reason) == "" {
		reason = "the server refused this player"
	}
	for i, t := range a.tabs {
		s := t.state
		if s == nil || s.conn != c || s.playerID != id {
			continue
		}
		a.appendOOC(s, "SERVER: "+reason, "", false)
		if i == a.activeTab {
			a.pendingRefusedTab = t
		}
		a.markBackgroundTabDead(t, reason)
		return
	}
}

// settleRefusedActiveTab moves off an active added-player tab whose replay was refused, landing on the server's first
// player tab (or another live tab), so the refused tab stays as a dead background chip with its reason in its log.
func (a *App) settleRefusedActiveTab() {
	t := a.pendingRefusedTab
	a.pendingRefusedTab = nil
	if t == nil || a.activeTab < 0 || a.activeTab >= len(a.tabs) || a.tabs[a.activeTab] != t {
		return
	}
	target := -1
	serverKey := ""
	if t.state != nil {
		serverKey = t.state.serverKey
	}
	for i, other := range a.tabs {
		if other == t || other.dead || other.state == nil {
			continue
		}
		if other.state.playerID == connection.FirstPlayerID && other.state.serverKey == serverKey {
			target = i
			break
		}
		if target < 0 {
			target = i
		}
	}
	if target >= 0 {
		a.activateTab(target)
		return
	}
	a.parkActive()
	a.navigation.Go(ScreenLobby)
	a.updatePresence()
}

// cancelReconnectDialFor stops an in-flight retry for c and drains its possible socket so it cannot leak.
func (a *App) cancelReconnectDialFor(c *connection.Connection) {
	for i, p := range a.reconnectDials {
		if p.conn != c {
			continue
		}
		a.reconnectDials = append(a.reconnectDials[:i], a.reconnectDials[i+1:]...)
		a.dialFinished(c)
		p.cancelled.Store(true)
		p.cancel()
		p.closeLateResult()
		return
	}
}

// closeLateResult closes a socket that finished after its retry was cancelled.
func (p *pendingReconnect) closeLateResult() {
	if r, _, ok := p.res.Take(); ok && r.sock != nil {
		r.sock.Close()
	}
}
