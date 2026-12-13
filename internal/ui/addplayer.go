package ui

import (
	"time"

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
	return a.ctx.TextWidth(addPlayerChipText) + tabChipTextPadX/2 + tabChipGapX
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
	conn       *protocol.Conn
	sess       *courtroom.Session
	serverName string
	serverKey  string
}

// canAddPlayer reports whether this tab's server takes more players on one connection.
func (a *App) canAddPlayer() bool {
	return a.conn != nil && a.sess != nil && a.sess.Phase() == courtroom.PhaseReady &&
		a.sess.Features.Has(protocol.FeatureSeveralPlayers)
}

// requestAddPlayer asks the server for one more player; the answer comes as an event.
func (a *App) requestAddPlayer() {
	switch {
	case !a.canAddPlayer():
		a.showWarning("This server does not take a second player on one connection — open it in a new tab instead.")
	case a.tabsFull():
		a.showWarning("No room for another tab — close one first.")
	default:
		if err := a.conn.AddPlayer(); err != nil {
			a.showWarning("Couldn't ask for another player: " + err.Error())
		}
	}
}

func (a *App) showWarning(line string) {
	a.warnLine = line
	a.warnAt = time.Now()
}

// noteAddedPlayer keeps a granted player until openAddedPlayers, because its tab must not open while the tabs are being
// walked. Its session is taken from s now: the packets that follow reach both players.
func (a *App) noteAddedPlayer(s *sessionState, ev courtroom.Event) {
	a.addedPlayers = append(a.addedPlayers, addedPlayer{
		conn:       ev.Conn,
		sess:       s.sess.ForAddedPlayer(a.senderFor(ev.Conn), ev.Int),
		serverName: s.serverName,
		serverKey:  s.serverKey,
	})
}

// openAddedPlayers opens the tabs of the players granted this frame.
func (a *App) openAddedPlayers() {
	for _, player := range a.addedPlayers {
		if a.tabsFull() { // tabs opened since the request
			player.conn.Close()
			a.showWarning("No room for another tab — close one first.")
			continue
		}
		a.parkActive()
		a.allocateTab()
		a.resetSessionState()
		a.serverName, a.serverKey = player.serverName, player.serverKey
		a.loadServerSettings()
		a.isAddedPlayer = true
		a.autoLoginTried = true // the login belongs to the connection
		a.attachSession(player.conn, player.sess)
		a.rebuildAssetOrigin()
	}
	a.addedPlayers = a.addedPlayers[:0]
}

// senderFor is the send function of a session on conn.
func (a *App) senderFor(conn *protocol.Conn) func(protocol.Packet) error {
	return func(p protocol.Packet) error {
		if conn == a.conn { // record only the ACTIVE connection's sends (a parked tab's Ping won't match)
			a.recordPacket(p, true)
		}
		return conn.Send(p)
	}
}

// endsOtherPlayers reports whether closing conn also ends players in other tabs: the server ties a connection to its
// first player.
func (a *App) endsOtherPlayers(conn *protocol.Conn) bool {
	if conn == nil || conn.IsAdded() {
		return false
	}
	if conn.SharesSocket(a.conn) {
		return true
	}
	for _, t := range a.tabs {
		if conn.SharesSocket(t.state.conn) {
			return true
		}
	}
	return false
}
