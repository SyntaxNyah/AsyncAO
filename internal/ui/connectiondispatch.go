package ui

import (
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/connection"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/tab"
	"github.com/SyntaxNyah/AsyncAO/internal/tabs"
)

// dispatchActiveConnection drains the active connection with no budget and routes each packet to the tabs of its players.
func (a *App) dispatchActiveConnection() {
	c := a.activeState().conn
	if c == nil || a.activeState().sess == nil {
		return
	}
	a.primeKeepalive(c)
	if err := a.activeState().sess.SendErr(); err != nil {
		reason := "connection lost: " + err.Error()
		if c.AutoReconnects() {
			if c.Status().Phase == connection.Live {
				c.MarkDropped(reason)
				a.pushDebug("connection dropped: " + reason)
			}
			a.freezeAutoReconnectDrop(c, reason)
			return
		}
		a.connErr = reason
		a.pushDebug("disconnected: " + reason)
		a.handleInvoluntaryDrop(reason)
		return
	}
	a.resetPacketWork(c)
	a.drainDeferredForConnection(c)
	a.dispatchConnectionPackets(c, connection.DrainAll)
	a.settleRefusedActiveTab()
	st := c.Status()
	if st.Phase == connection.Reconnecting && a.activeState().conn == c {
		// The socket closed during the drain; auto-reconnect keeps retrying behind the frozen-courtroom dialog.
		a.freezeAutoReconnectDrop(c, st.Text)
	}
	if st.Phase == connection.Ended {
		if a.activeState().conn == c && st.Reason != connection.Closed {
			reason := endedReason(st)
			a.connErr = reason
			a.pushDebug("disconnected: " + reason)
			a.handleInvoluntaryDrop(reason)
		}
		a.markConnectionTabsEnded(c, endedReason(st))
	}
}

// freezeAutoReconnectDrop shows the drop reason over the frozen active courtroom while the connection keeps
// retrying automatically. The connection stays on the tab so the tab set's retry pump keeps owning it; the
// dialog closes when the retry lands (onConnectionReconnected).
func (a *App) freezeAutoReconnectDrop(c *connection.Connection, reason string) {
	if a.deliberateClose || c == nil || a.activeState().conn != c {
		return
	}
	if a.autoDropConn == c {
		return // the dialog is already up for this drop
	}
	if a.activeState().room == nil || a.activeState().sess == nil || a.Screen() != ScreenCourtroom {
		return // no courtroom to freeze
	}
	if reason == "" {
		reason = "connection lost"
	}
	a.autoDropConn = c
	a.connErr = reason
	if a.d.Audio != nil {
		a.d.Audio.StopMusic()
	}
	a.musicPolicy().Stop()
	a.openDisconnectDialog(a.activeState().serverName, a.activeState().serverKey, reason, time.Time{})
}

// deferredPacket is one packet waiting for a background player tab that already used its per-frame work budget.
type deferredPacket struct {
	p             protocol.Packet
	suppressAlert bool // another recipient of the same packet already delivered the connection's alerts
}

// dispatchConnectionPackets drains one connection and hands every packet to each player tab it is for.
func (a *App) dispatchConnectionPackets(c *connection.Connection, budget int) {
	c.NextUntil(budget, func(p protocol.Packet, to []connection.PlayerID) bool {
		if !a.handleConnectionPacket(c, p, to) {
			return false // a background tab's backlog is full: hold the packet for the next frame
		}
		if c == a.activeState().conn {
			a.lastPktHdr, a.lastPktAt = p.Header, time.Now()
			a.notePktConn()
			a.recordPacket(p, false)
		}
		a.Scheduler.Invalidate(reasonDamage)
		return true
	})
}

// backgroundWorkTab reports whether t is a tab behind the screen that the per-frame packet budget applies to (the pinned pane is on screen).
func (a *App) backgroundWorkTab(t *courtTab) bool { return t != nil && t != a.splitTab }

// resetPacketWork zeroes the per-frame background packet counters for the tabs on c.
func (a *App) resetPacketWork(c *connection.Connection) {
	for _, t := range a.tabs {
		if t != nil && t.state != nil && t.state.conn == c {
			t.pktWork = 0
		}
	}
}

// drainDeferredForConnection handles up to connectionDispatchBudget deferred packets for each background tab on c
// that shares the active connection.
func (a *App) drainDeferredForConnection(c *connection.Connection) {
	for _, t := range a.tabs {
		if t == nil || t.state == nil || t.state.conn != c || t == a.activeTabRef() {
			continue
		}
		a.drainDeferredTab(t)
	}
}

func (a *App) drainDeferredTab(t *courtTab) {
	if len(t.deferred) == 0 {
		return
	}
	pending := t.deferred
	i := 0
	for ; i < len(pending) && t.pktWork < connectionDispatchBudget; i++ {
		d := pending[i]
		pending[i] = deferredPacket{}
		var alerts tab.Alerts
		if d.suppressAlert {
			a.routePacket(t.state, t, d.p, nil)
		} else {
			a.routePacket(t.state, t, d.p, &alerts)
		}
		if !alerts.Empty() {
			a.alertModcallAudible = true
			a.alertURLs = t.state.urls
			tabs.DeliverAlerts(a, t.state.serverName, sessionCharName(t.state), &alerts)
			a.alertModcallAudible = false
		}
		t.pktWork++
	}
	if i > 0 {
		n := copy(pending, pending[i:])
		for j := n; j < len(pending); j++ {
			pending[j] = deferredPacket{}
		}
		t.deferred = pending[:n]
	}
}

// handleConnectionPacket handles connection-level packets and routes the rest to the receiving player tabs. One
// tab.Alerts value gathers the packet's alert requests across every player (one alert per packet per kind); tabs.DeliverAlerts
// plays them once through the UI sink afterwards, naming the connection's server and the first receiving tab. It
// returns false, without handling anything, when a background recipient's frame backlog is full: the
// connection then holds the packet for the next frame.
func (a *App) handleConnectionPacket(c *connection.Connection, p protocol.Packet, to []connection.PlayerID) bool {
	if p.Header == protocol.HeaderAddPlayer {
		a.adoptAddedPlayers(c)
		a.openAddedPlayers()
		return true
	}
	server, character := "", ""
	var urls courtroom.URLBuilder
	first := true
	willHandle := false
	for _, id := range to {
		s, behind := a.findTab(c, id)
		if s == nil || s.sess == nil {
			continue
		}
		if first {
			first = false
			server, character = s.serverName, sessionCharName(s)
			urls = s.urls
		}
		if a.backgroundWorkTab(behind) && behind.pktWork >= connectionDispatchBudget {
			if len(behind.deferred) >= backgroundPacketBacklogCap {
				return false // backlog full: hold the whole packet rather than partially handling it
			}
			continue
		}
		willHandle = true
	}
	if server == "" {
		server = c.Name()
	}
	var alerts tab.Alerts
	deferredFirst := false
	for _, id := range to {
		s, behind := a.findTab(c, id)
		if s == nil || s.sess == nil {
			continue
		}
		if a.backgroundWorkTab(behind) && behind.pktWork >= connectionDispatchBudget {
			behind.deferred = append(behind.deferred, deferredPacket{p: p, suppressAlert: willHandle || deferredFirst})
			deferredFirst = true
			continue
		}
		if a.backgroundWorkTab(behind) {
			behind.pktWork++
		}
		a.routePacket(s, behind, p, &alerts)
	}
	if willHandle {
		// The active tab's screen half played its own mod-call sound/flash; a connection with no active tab needs the
		// alert sink to play them instead.
		a.alertModcallAudible = a.activeState().conn != c
		a.alertURLs = urls
		tabs.DeliverAlerts(a, server, character, &alerts)
		a.alertModcallAudible = false
	}
	return true
}

// routePacket applies p to one tab: the screen-side handler for the active tab, or the tab-side one behind the screen.
func (a *App) routePacket(s *sessionState, behind *courtTab, p protocol.Packet, alerts *tab.Alerts) {
	if behind == nil {
		a.handleSessionEventsWith(s.sess.HandlePacket(p), alerts)
		return
	}
	for _, ev := range s.sess.HandlePacket(p) {
		if a.handleTabEventWith(s, behind, ev, alerts) {
			a.feedBackgroundRoom(s, ev)
		}
	}
}

// findTab returns the tab state of player id on connection c; behind is nil for the active tab.
func (a *App) findTab(c *connection.Connection, id connection.PlayerID) (s *sessionState, behind *courtTab) {
	if a.activeState().conn == c && a.activeState().sess != nil && a.activeState().playerID == id {
		return a.activeState(), nil
	}
	for i, t := range a.tabs {
		if t.state.conn != c || t.state.playerID != id {
			continue
		}
		if i == a.activeTab {
			return t.state, nil
		}
		return t.state, t
	}
	return nil, nil
}

// primeKeepalive refreshes a connection's CH payload from its first player's session (the ping belongs to the socket).
func (a *App) primeKeepalive(c *connection.Connection) {
	if s, _ := a.findTab(c, connection.FirstPlayerID); s != nil && s.sess != nil {
		c.SetKeepalive(s.sess.KeepalivePacket())
	}
}

// dispatchBackgroundConnections drains every connection that has no active tab, budgeted per connection.
func (a *App) dispatchBackgroundConnections() {
	a.bgDispatchConns = a.bgDispatchConns[:0]
	for i := 0; i < len(a.tabs); i++ {
		t := a.tabs[i]
		s := t.state
		if i == a.activeTab || t.dead || s == nil || s.conn == nil || s.sess == nil {
			continue
		}
		c := s.conn
		if a.activeState().conn != nil && a.activeState().sess != nil && c == a.activeState().conn {
			continue // the active dispatch pass drains the whole shared connection, including its background players
		}
		if connectionIn(a.bgDispatchConns, c) {
			continue
		}
		a.bgDispatchConns = append(a.bgDispatchConns, c)
		a.primeKeepalive(c)
		a.resetPacketWork(c)
		a.dispatchConnectionPackets(c, connectionDispatchBudget)
		if st := c.Status(); st.Phase == connection.Ended {
			a.markConnectionTabsEnded(c, endedReason(st))
		}
	}
}

func connectionIn(list []*connection.Connection, c *connection.Connection) bool {
	for _, have := range list {
		if have == c {
			return true
		}
	}
	return false
}

func endedReason(st connection.Status) string {
	if st.Text != "" {
		return st.Text
	}
	return "connection closed"
}

// markConnectionTabsEnded marks a connection's background tabs dead with the reason when the connection ended.
// It also clears conn on tabs already marked dead, so no dead tab keeps a reference that makes tabsFull count it and
// allocateTab skip reaping it.
func (a *App) markConnectionTabsEnded(c *connection.Connection, reason string) {
	if reason == "" {
		reason = "connection closed"
	}
	for i := 0; i < len(a.tabs); i++ {
		if i == a.activeTab {
			continue
		}
		t := a.tabs[i]
		s := t.state
		if s == nil || s.conn != c {
			continue
		}
		a.markBackgroundTabDead(t, reason)
	}
}

// markBackgroundTabDead detaches a background tab from a dead connection and records its reason. A tab already dead
// from the EventDisconnect path still loses its conn reference; its original reason is kept.
func (a *App) markBackgroundTabDead(t *courtTab, reason string) {
	if t == nil || t.state == nil {
		return
	}
	if reason == "" {
		reason = "connection closed"
	}
	s := t.state
	a.musicApply(a.musicPolicy().Disconnected(a.tabRefFor(t), a.wallNow()))
	s.conn = nil
	if !t.dead {
		t.dead = true
		t.deadReason = reason
		a.pushDebug("tab " + s.serverName + ": connection closed in background")
		// the tab's OOC log carries why it died, whichever drop path reached here.
		a.appendOOC(s, "SERVER: disconnected: "+reason, "", false)
	}
	if t == a.splitTab {
		a.toast.Show(clampLine("Pinned server "+s.serverName+" disconnected: "+reason), time.Now())
		a.clearSplit()
	}
}
