package ui

import (
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/connection"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
)

// dispatchActiveConnection drains the active connection with no budget and routes each packet to the tabs of its players.
func (a *App) dispatchActiveConnection() {
	c := a.conn
	if c == nil || a.sess == nil {
		return
	}
	a.primeKeepalive(c)
	if err := a.sess.SendErr(); err != nil {
		reason := "connection lost: " + err.Error()
		if c.AutoReconnects() {
			if c.Status().Phase == connection.Live {
				c.MarkDropped(reason)
				a.pushDebug("connection dropped: " + reason)
			}
			return
		}
		a.connErr = reason
		a.pushDebug("disconnected: " + reason)
		a.handleInvoluntaryDrop(reason)
		return
	}
	a.dispatchConnectionPackets(c, connection.DrainAll)
	a.settleRefusedActiveTab()
	st := c.Status()
	if st.Phase == connection.Ended {
		if a.conn == c && st.Reason != connection.Closed {
			reason := endedReason(st)
			a.connErr = reason
			a.pushDebug("disconnected: " + reason)
			a.handleInvoluntaryDrop(reason)
		}
		a.markConnectionTabsEnded(c, endedReason(st))
	}
}

// dispatchConnectionPackets drains one connection and hands every packet to each player tab it is for.
func (a *App) dispatchConnectionPackets(c *connection.Connection, budget int) {
	c.Next(budget, func(p protocol.Packet, to []connection.PlayerID) {
		if c == a.conn {
			a.lastPktHdr, a.lastPktAt = p.Header, time.Now()
			a.notePktConn()
			a.recordPacket(p, false)
		}
		a.Scheduler.Invalidate(reasonDamage)
		a.handleConnectionPacket(c, p, to)
	})
}

// packetAlerts is the per-packet alert gate for the players of one connection (RJ3/R13 collapse). Alerts fire once per
// packet per connection whichever player is active or background, while logs still reach every tab. Mark each alert
// kind only when it actually fires, so a background tab that doesn't match (a different player's mention, an ignored
// speaker) cannot consume the active tab's alert.
type packetAlerts struct {
	callword bool
	friend   bool
	modcall  bool
}

func (g *packetAlerts) callwordFree() bool { return g == nil || !g.callword }
func (g *packetAlerts) markCallword() {
	if g != nil {
		g.callword = true
	}
}

func (g *packetAlerts) takeFriend() bool {
	if g == nil {
		return true
	}
	if g.friend {
		return false
	}
	g.friend = true
	return true
}

func (g *packetAlerts) takeModcall() bool {
	if g == nil {
		return true
	}
	if g.modcall {
		return false
	}
	g.modcall = true
	return true
}

// handleConnectionPacket handles connection-level packets and routes the rest to the receiving player tabs.
func (a *App) handleConnectionPacket(c *connection.Connection, p protocol.Packet, to []connection.PlayerID) {
	if p.Header == protocol.HeaderAddPlayer {
		a.adoptAddedPlayers(c)
		a.openAddedPlayers()
		return
	}
	alerts := &packetAlerts{}
	for _, id := range to {
		s, behind := a.findTab(c, id)
		if s == nil || s.sess == nil {
			continue
		}
		a.routePacket(s, behind, p, alerts)
	}
}

// routePacket applies p to one tab: the screen-side handler for the active tab, or the tab-side one behind the screen.
func (a *App) routePacket(s *sessionState, behind *courtTab, p protocol.Packet, alerts *packetAlerts) {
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
	if a.conn == c && a.sess != nil && a.playerID == id {
		return a.sessionState, nil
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
		if a.conn != nil && a.sess != nil && c == a.conn {
			continue // the active dispatch pass drains the whole shared connection, including its background players
		}
		if connectionIn(a.bgDispatchConns, c) {
			continue
		}
		a.bgDispatchConns = append(a.bgDispatchConns, c)
		a.primeKeepalive(c)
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

// markConnectionTabsEnded latches dead and the reason on a connection's background tabs for a connection that ended.
// It also clears conn on tabs already latched dead, so no dead tab keeps a reference that makes tabsFull count it and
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

// markBackgroundTabDead detaches a background tab from a dead connection and latches its reason. A tab already dead
// from the EventDisconnect path still loses its conn reference; its original reason is kept.
func (a *App) markBackgroundTabDead(t *courtTab, reason string) {
	if t == nil || t.state == nil {
		return
	}
	if reason == "" {
		reason = "connection closed"
	}
	s := t.state
	a.musicApply(a.musicPolicy().Disconnected(a.tabRefFor(t), a.now()))
	s.conn = nil
	if !t.dead {
		t.dead = true
		t.deadReason = reason
		a.pushDebug("tab " + s.serverName + ": connection closed in background")
	}
	if t == a.splitTab {
		a.jukeWarn("Pinned server " + s.serverName + " disconnected: " + reason)
		a.clearSplit()
	}
}
