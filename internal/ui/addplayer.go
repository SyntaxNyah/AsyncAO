package ui

import (
	"strconv"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/connection"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// One more player on the server we are on, over the same connection (the several_players feature). It gets a tab of its
// own, beside the tabs of other servers and of separate connections to this one.

// addPlayerChipText labels the tab strip's button, which shows only while the active tab's server offers more players.
const addPlayerChipText = "+ player"

// addPlayerChipW is the width the button adds to the strip, its gap included, 0 while it doesn't show.
func (a *App) addPlayerChipW() int32 {
	if !a.canAddPlayer() {
		return 0
	}
	return a.ctx.Text.Width(addPlayerChipText) + tabChipTextPadX/2 + tabChipGapX
}

// addPlayerChipRect places the button after the "+" chip, with W 0 while it doesn't show.
func (a *App) addPlayerChipRect(add sdl.Rect) sdl.Rect {
	w := a.addPlayerChipW()
	if add.W == 0 || w == 0 {
		return sdl.Rect{}
	}
	return sdl.Rect{X: add.X + add.W + tabChipGapX, Y: add.Y, W: w - tabChipGapX, H: add.H}
}

// addedPlayer is a player the server granted, waiting for its tab.
type addedPlayer struct {
	conn       *connection.Connection
	player     connection.Player
	sess       *courtroom.Session
	serverName string
	serverKey  string
}

// canAddPlayer reports whether this tab's server takes more players on one connection.
func (a *App) canAddPlayer() bool {
	return a.activeState().conn != nil && a.activeState().sess != nil && a.activeState().sess.Phase() == courtroom.PhaseReady &&
		a.activeState().sess.Features.Has(protocol.FeatureSeveralPlayers)
}

// requestAddPlayer asks the server for one more player; the answer comes as an event.
func (a *App) requestAddPlayer() {
	switch {
	case !a.canAddPlayer():
		a.showWarning("This server does not take a second player on one connection — open it in a new tab instead.")
	case a.tabsFull():
		a.showWarning("No room for another tab — close one first.")
	default:
		if err := a.activeState().conn.AddPlayer(a.activeState().playerID); err != nil {
			a.showWarning("Couldn't ask for another player: " + err.Error())
		}
	}
}

func (a *App) showWarning(line string) {
	a.warnLine = line
	a.warnAt = time.Now()
}

// adoptAddedPlayers turns the connection's admitted players and AP refusals into pending tabs and warnings.
func (a *App) adoptAddedPlayers(c *connection.Connection) {
	for _, ref := range c.DrainRefusals() {
		if ref.Replay {
			a.endReplayRefusedTab(c, ref.To, ref.Text)
			continue
		}
		a.showWarning(ref.Text)
	}
	admitted := c.DrainAdmitted()
	if len(admitted) == 0 {
		return
	}
	s, _ := a.findTab(c, connection.FirstPlayerID)
	if s == nil || s.sess == nil {
		return
	}
	for _, pl := range admitted {
		if existing, behind := a.findTab(c, pl.ID); existing != nil && existing.conn == c {
			// A reconnect replay reuses the tab that held this stable PlayerID; give it a fresh added-player
			// Session while keeping its logs and drafts.
			oldChar := sessionCharName(existing)
			sess := s.sess.ForAddedPlayer(a.senderFor(c, pl.ID), pl.Number)
			existing.isAddedPlayer = true
			a.replaceSessionForReconnect(existing, behind, c, sess, pl.ID, oldChar)
			continue
		}
		a.addedPlayers = append(a.addedPlayers, addedPlayer{
			conn:       c,
			player:     pl,
			sess:       s.sess.ForAddedPlayer(a.senderFor(c, pl.ID), pl.Number),
			serverName: s.serverName,
			serverKey:  s.serverKey,
		})
	}
}

// openAddedPlayers opens the tabs of the players granted this frame.
func (a *App) openAddedPlayers() {
	for _, player := range a.addedPlayers {
		if a.tabsFull() { // tabs opened since the request
			_ = player.conn.RemovePlayer(player.player.ID)
			a.showWarning("No room for another tab — close one first.")
			continue
		}
		a.parkActive()
		a.allocateTab()
		a.resetSessionState()
		a.activeState().serverName, a.activeState().serverKey = player.serverName, player.serverKey
		a.loadServerSettings()
		a.activeState().isAddedPlayer = true
		a.activeState().autoLoginTried = true // the login belongs to the connection
		a.attachSession(player.conn, player.sess, player.player.ID)
		a.rebuildAssetOrigin()
	}
	a.addedPlayers = a.addedPlayers[:0]
}

// senderFor is the send function of a session for player id on conn.
func (a *App) senderFor(conn *connection.Connection, id connection.PlayerID) func(protocol.Packet) error {
	return func(p protocol.Packet) error {
		if conn == a.activeState().conn && id == a.activeState().playerID { // record only the ACTIVE tab's sends
			a.recordPacket(p, true)
		}
		return conn.Send(id, p)
	}
}

// endsOtherPlayers reports whether closing the player id tab also ends other players on its connection: the server
// ties a connection to its first player.
func (a *App) endsOtherPlayers(conn *connection.Connection, id connection.PlayerID) bool {
	return conn != nil && id == connection.FirstPlayerID && len(conn.Players()) > 1
}

// closingTabNames names the tabs that close with t: its added players on the same connection, by character
// name when picked, else by player number. An added player or a lone tab closes with nothing. The set decides
// which tabs close with t (tabs.Set.ClosesWith); this names them for the dialog.
func (a *App) closingTabNames(t *courtTab) []string {
	if t == nil {
		return nil
	}
	var names []string
	for _, ref := range a.syncTabSet().ClosesWith(a.tabRefFor(t)) {
		other := a.courtTabForRef(ref)
		if other == nil || other.state == nil {
			continue
		}
		if name := sessionCharName(other.state); name != "" {
			names = append(names, name)
			continue
		}
		if other.state.sess != nil {
			names = append(names, "player "+strconv.Itoa(other.state.sess.PlayerID))
			continue
		}
		names = append(names, "tab")
	}
	return names
}

// releaseConnectionPlayer detaches player id from conn when its tab leaves. A shared connection outlives an added
// player: only the first player leaving closes the socket, so closing an added player's tab must not kill the others.
func (a *App) releaseConnectionPlayer(conn *connection.Connection, id connection.PlayerID) {
	if conn == nil {
		return
	}
	if id == connection.FirstPlayerID {
		conn.Close()
		return
	}
	if _, ok := conn.Player(id); ok {
		_ = conn.RemovePlayer(id)
		return
	}
	if len(conn.Players()) == 0 {
		conn.Close() // a stale unknown player on an empty connection: don't leak the socket
	}
}
