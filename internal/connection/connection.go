package connection

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/netproxy"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
)

// PlayerID is the small integer a tab holds to name one player on a connection.
type PlayerID int

const (
	// FirstPlayerID is the connection's primary player: the server ties the connection to it.
	FirstPlayerID PlayerID = 0
	// NoPlayerID is not a player on any connection.
	NoPlayerID PlayerID = -1
)

// Player is one player on a connection: the server's number for it (the wire mark) and the tab's PlayerID.
type Player struct {
	Number int
	ID     PlayerID
}

// APRefusal carries the server's reason for refusing an AP request back to the player that asked.
type APRefusal struct {
	To   PlayerID
	Text string
	// Replay marks a refusal of a reconnect replay request, so the UI ends that waiting tab instead of warning the
	// first player who asked.
	Replay bool
}

// Errors AddPlayer, RemovePlayer and Send return.
var (
	ErrUnknownPlayer   = errors.New("connection: unknown player")
	ErrTooManyPlayers  = errors.New("connection: too many players on one connection")
	ErrConnectionEnded = errors.New("connection: connection ended")
	ErrFirstPlayerLeft = errors.New("the first player of this connection left")
)

const (
	headerRemovePlayer  = "RP"
	muteAllCharID       = protocol.UnpairedCharID
	maxPlayersPerConn   = 16
	droppedTextFallback = "connection closed"
)

// DrainAll asks Connection.Next to drain every currently queued packet instead of stopping at a budget.
const DrainAll = 0

// Config identifies one server connection: the address as dialled, the display name, the per-server HDID, and the
// transport options.
type Config struct {
	Address string
	Name    string
	HDID    string
	Options protocol.DialOptions
	// AutoReconnect lets a transport drop move the connection to Reconnecting and schedule retries instead of ending
	// it. A kick, ban or deliberate close still ends it.
	AutoReconnect bool
	// Now is the retry-schedule clock; nil means time.Now.
	Now func() time.Time
}

// Connection owns the socket and the players, pending AP requests, login state and status of one server connection.
type Connection struct {
	socket        *protocol.Conn
	address       string
	name          string
	hdid          string
	options       protocol.DialOptions
	autoReconnect bool
	clock         func() time.Time
	status        Status

	players        []Player
	pendingAP      []PlayerID
	pendingTargets []PlayerID
	nextPlayerID   PlayerID
	admitted       []Player
	refusals       []APRefusal

	// replayWaiting holds the added players' stable IDs in old order across a reconnect, replayFresh counts
	// unanswered new-player requests to ask again, and replaySent makes ReplayAddedPlayers send their AP requests
	// once.
	replayWaiting []PlayerID
	replayFresh   int
	replaySent    bool
	loginReplay   bool

	loggedIn  bool
	rights    int
	muted     bool
	keepalive string

	toBuf  []PlayerID
	single [1]PlayerID
	// held is a packet a caller declined this frame (NextUntil); offered again on the next call.
	held *heldPacket
}

// Dial opens a WebSocket connection to cfg.Address and wraps it with its first player.
func Dial(ctx context.Context, sockets *netproxy.Factory, cfg Config) (*Connection, error) {
	sock, err := protocol.Dial(ctx, sockets, cfg.Address, cfg.Options)
	if err != nil {
		return nil, err
	}
	return newConnection(sock, cfg), nil
}

func newConnection(sock *protocol.Conn, cfg Config) *Connection {
	clock := cfg.Now
	if clock == nil {
		clock = time.Now
	}
	return &Connection{
		socket:        sock,
		address:       cfg.Address,
		name:          cfg.Name,
		hdid:          cfg.HDID,
		options:       cfg.Options,
		autoReconnect: cfg.AutoReconnect,
		clock:         clock,
		status:        Status{Phase: Live},
		players:       []Player{{Number: protocol.NoPlayer, ID: FirstPlayerID}},
		nextPlayerID:  FirstPlayerID + 1,
	}
}

// AutoReconnects reports whether a transport drop schedules automatic retries for this connection.
func (c *Connection) AutoReconnects() bool { return c.autoReconnect }

// SetAutoReconnect changes whether future transport drops schedule automatic retries for this connection; the settings
// toggle applies it to the connections already open.
func (c *Connection) SetAutoReconnect(on bool) { c.autoReconnect = on }

func (c *Connection) nowTime() time.Time {
	if c.clock != nil {
		return c.clock()
	}
	return time.Now()
}

func (c *Connection) Name() string   { return c.name }
func (c *Connection) HDID() string   { return c.hdid }
func (c *Connection) Status() Status { return c.status }

// SetNotify registers fn to wake the render loop when a packet lands (no-op without a socket).
func (c *Connection) SetNotify(fn func()) {
	if c.socket != nil {
		c.socket.SetNotify(fn)
	}
}

// JSONMode reports whether the socket uses JSON packet framing (false without a socket).
func (c *Connection) JSONMode() bool { return c.socket != nil && c.socket.JSONMode() }

// Stats reports the socket's traffic counters; the zero value without a socket.
func (c *Connection) Stats() protocol.ConnStats {
	if c.socket == nil {
		return protocol.ConnStats{}
	}
	return c.socket.Stats()
}
func (c *Connection) LoggedIn() bool { return c.loggedIn }
func (c *Connection) Rights() int    { return c.rights }
func (c *Connection) Muted() bool    { return c.muted }

// Players returns the ordered players on the connection, first player first.
func (c *Connection) Players() []Player { return c.players }

// Player returns the player with id.
func (c *Connection) Player(id PlayerID) (Player, bool) {
	_, p, ok := c.findPlayer(id)
	return p, ok
}

func (c *Connection) findPlayer(id PlayerID) (int, Player, bool) {
	for i, p := range c.players {
		if p.ID == id {
			return i, p, true
		}
	}
	return -1, Player{}, false
}

func (c *Connection) playerIDForNumber(number int) (PlayerID, bool) {
	for _, p := range c.players {
		if p.Number == number {
			return p.ID, true
		}
	}
	return NoPlayerID, false
}

func (c *Connection) numberTaken(number int) bool {
	_, ok := c.playerIDForNumber(number)
	return ok
}

// SetKeepalive stores the CH ping payload and arms the socket's keepalive loop.
func (c *Connection) SetKeepalive(payload string) {
	c.keepalive = payload
	c.socket.SetKeepalive(payload)
}

// Send queues p for the player id; the first player writes unmarked, an added player gets its server mark.
func (c *Connection) Send(id PlayerID, p protocol.Packet) error {
	_, pl, ok := c.findPlayer(id)
	if !ok {
		return fmt.Errorf("connection: sending %s: %w", p.Header, ErrUnknownPlayer)
	}
	if c.status.Phase != Live {
		return fmt.Errorf("connection: sending %s: %w", p.Header, ErrConnectionEnded)
	}
	if id == FirstPlayerID {
		return c.socket.Send(p)
	}
	return c.socket.SendAs(pl.Number, p)
}

// AddPlayer asks the server for one more player on the connection, sent as from; the answer arrives as an AP packet
// that Next admits or refuses. Players and unanswered requests together are capped at maxPlayersPerConn.
func (c *Connection) AddPlayer(from PlayerID) error {
	if _, _, ok := c.findPlayer(from); !ok {
		return ErrUnknownPlayer
	}
	if c.status.Phase != Live {
		return ErrConnectionEnded
	}
	if len(c.players)+len(c.pendingAP) >= maxPlayersPerConn {
		return ErrTooManyPlayers
	}
	return c.requestAP(from, NoPlayerID)
}

// requestAP sends AP as from and remembers which stable tab ID the next AP answer binds to; NoPlayerID allocates a
// fresh ID on admission (a first-time AddPlayer), while replay reuses the waiting tab's old PlayerID.
func (c *Connection) requestAP(from, target PlayerID) error {
	if err := c.Send(from, protocol.NewPacket(protocol.HeaderAddPlayer)); err != nil {
		return err
	}
	c.pendingAP = append(c.pendingAP, from)
	c.pendingTargets = append(c.pendingTargets, target)
	return nil
}

// RemovePlayer sends the leaving mark for an added player and removes it from the connection; the first player owns
// the connection, so removing it closes the whole connection.
func (c *Connection) RemovePlayer(id PlayerID) error {
	idx, pl, ok := c.findPlayer(id)
	if !ok {
		waiting := slices.DeleteFunc(c.replayWaiting, func(who PlayerID) bool { return who == id })
		wasWaiting := len(waiting) != len(c.replayWaiting)
		c.replayWaiting = waiting
		pending := c.removePending(func(from, target PlayerID) bool { return target == id })
		if wasWaiting || pending {
			return nil
		}
		return ErrUnknownPlayer
	}
	if idx == 0 {
		c.Close()
		return nil
	}
	var err error
	if c.status.Phase != Ended {
		err = c.socket.SendAs(pl.Number, protocol.NewPacket(headerRemovePlayer))
	}
	c.players = append(c.players[:idx], c.players[idx+1:]...)
	c.removePending(func(from, target PlayerID) bool { return from == id || target == id })
	c.replayWaiting = slices.DeleteFunc(c.replayWaiting, func(who PlayerID) bool { return who == id })
	return err
}

// removePending drops the pending AP requests matching match, keeping pendingAP and pendingTargets aligned.
func (c *Connection) removePending(match func(from, target PlayerID) bool) bool {
	if len(c.pendingAP) == 0 {
		return false
	}
	from := c.pendingAP[:0]
	targets := c.pendingTargets[:0]
	removed := false
	for i, who := range c.pendingAP {
		target := NoPlayerID
		if i < len(c.pendingTargets) {
			target = c.pendingTargets[i]
		}
		if match(who, target) {
			removed = true
			continue
		}
		from = append(from, who)
		targets = append(targets, target)
	}
	c.pendingAP, c.pendingTargets = from, targets
	return removed
}

// Close ends the connection deliberately (the first player left); an earlier end reason such as a kick is kept.
func (c *Connection) Close() {
	if c.status.Phase != Ended {
		c.status = Status{Phase: Ended, Reason: Closed, Text: ErrFirstPlayerLeft.Error()}
	}
	c.keepalive = ""
	if c.socket != nil {
		c.socket.Close()
	}
}

// DrainAdmitted returns the players admitted since the last call and clears the queue.
func (c *Connection) DrainAdmitted() []Player {
	if len(c.admitted) == 0 {
		return nil
	}
	out := append([]Player(nil), c.admitted...)
	c.admitted = c.admitted[:0]
	return out
}

// DrainRefusals returns the AP refusals since the last call and clears the queue.
func (c *Connection) DrainRefusals() []APRefusal {
	if len(c.refusals) == 0 {
		return nil
	}
	out := append([]APRefusal(nil), c.refusals...)
	c.refusals = c.refusals[:0]
	return out
}

// heldPacket is a packet whose recipients the caller could not handle this frame; NextUntil keeps it (connection
// level handling already done) and offers it again on the next call so nothing is lost.
type heldPacket struct {
	p  protocol.Packet
	to []PlayerID
}

// Next drains up to budget packets (DrainAll or negative: every queued packet), handling connection packets itself
// and calling fn once per packet with the players it is for. The to slice is reused and valid only during fn.
func (c *Connection) Next(budget int, fn func(protocol.Packet, []PlayerID)) {
	c.NextUntil(budget, func(p protocol.Packet, to []PlayerID) bool {
		fn(p, to)
		return true
	})
}

// NextUntil is Next where fn can decline a packet (return false) because the caller is at its work limit for this
// frame. The declined packet is held and offered again on the next call; connection-level handling (ID, AP, AUTH,
// kick/ban, mute) is not repeated when it is re-offered.
func (c *Connection) NextUntil(budget int, fn func(protocol.Packet, []PlayerID) bool) {
	for n := 0; budget <= 0 || n < budget; {
		if c.status.Phase != Live {
			return
		}
		if c.held != nil {
			h := c.held
			c.held = nil
			if !fn(h.p, h.to) {
				c.held = h
				return
			}
			n++
			continue
		}
		select {
		case p, ok := <-c.socket.Incoming():
			if !ok {
				c.MarkDropped(c.dropText())
				return
			}
			n++
			if !c.handleReceivedUntil(p, fn) {
				return
			}
			if c.status.Phase != Live {
				return
			}
		default:
			return
		}
	}
}

// handleReceivedUntil applies connection-level packet handling then offers the packet to fn; false means fn
// declined it and the packet is held for the next call.
func (c *Connection) handleReceivedUntil(p protocol.Packet, fn func(protocol.Packet, []PlayerID) bool) bool {
	switch p.Header {
	case "ID":
		c.handleID(p)
	case protocol.HeaderAddPlayer:
		c.handleAP(p, func(p protocol.Packet, to []PlayerID) { fn(p, to) })
		return true
	case "AUTH":
		c.handleAuth(p)
	case "KK":
		c.end(Kicked, "Kicked: "+protocol.SanitizeText(p.Field(0)))
	case "KB", "BD":
		c.end(Banned, "Banned: "+protocol.SanitizeText(p.Field(0)))
	case "MU", "UM":
		c.handleMute(p)
	}
	to := c.recipients(p)
	if len(to) == 0 {
		return true
	}
	if !fn(p, to) {
		cp := make([]PlayerID, len(to))
		copy(cp, to)
		c.held = &heldPacket{p: p, to: cp}
		return false
	}
	return true
}

func (c *Connection) handleID(p protocol.Packet) {
	if len(c.players) == 0 {
		return
	}
	if n, err := strconv.Atoi(p.Field(0)); err == nil && n >= 0 {
		c.players[0].Number = n
	}
}

func (c *Connection) handleAuth(p protocol.Packet) {
	n, err := strconv.Atoi(p.Field(0))
	if err != nil {
		return
	}
	if n >= 1 {
		c.loggedIn, c.rights = true, n
		return
	}
	c.loggedIn, c.rights = false, 0
}

func (c *Connection) handleMute(p protocol.Packet) {
	cid, err := strconv.Atoi(p.Field(0))
	if err != nil || cid != muteAllCharID {
		return
	}
	c.muted = p.Header == "MU"
}

func (c *Connection) handleAP(p protocol.Packet, fn func(protocol.Packet, []PlayerID)) {
	if len(c.pendingAP) == 0 {
		return // a server cannot add a player nobody asked for
	}
	requester := c.pendingAP[0]
	c.pendingAP = c.pendingAP[1:]
	target := NoPlayerID
	if len(c.pendingTargets) > 0 {
		target = c.pendingTargets[0]
		c.pendingTargets = c.pendingTargets[1:]
	}
	number, err := strconv.Atoi(p.Field(0))
	admit := err == nil && number >= 0 && len(c.players) < maxPlayersPerConn && !c.numberTaken(number)
	who := requester
	if target != NoPlayerID {
		who = target
	}
	if !admit {
		if len(c.refusals) < maxPlayersPerConn {
			c.refusals = append(c.refusals, APRefusal{
				To: who, Text: protocol.SanitizeText(p.Field(1)), Replay: target != NoPlayerID,
			})
		}
		c.notifyAP(p, who, fn)
		return
	}
	id := target
	if id == NoPlayerID {
		id = c.nextPlayerID
		c.nextPlayerID++
	} else if id >= c.nextPlayerID {
		c.nextPlayerID = id + 1
	}
	pl := Player{Number: number, ID: id}
	c.players = append(c.players, pl)
	if len(c.admitted) < maxPlayersPerConn {
		c.admitted = append(c.admitted, pl)
	}
	c.notifyAP(p, who, fn)
}

func (c *Connection) notifyAP(p protocol.Packet, requester PlayerID, fn func(protocol.Packet, []PlayerID)) {
	if fn == nil {
		return
	}
	c.single[0] = requester
	fn(p, c.single[:])
}

func (c *Connection) recipients(p protocol.Packet) []PlayerID {
	if p.Player != protocol.NoPlayer {
		id, ok := c.playerIDForNumber(p.Player)
		if !ok {
			return nil
		}
		c.single[0] = id
		return c.single[:]
	}
	c.toBuf = c.toBuf[:0]
	for _, pl := range c.players {
		c.toBuf = append(c.toBuf, pl.ID)
	}
	return c.toBuf
}

// end records why the connection ended and starts the socket teardown, so a kick, ban or transport drop can't leave
// read/write/keepalive goroutines behind while Next refuses to drain an ended connection. Close is safe to repeat.
func (c *Connection) end(reason EndReason, text string) {
	if c.status.Phase == Ended {
		return
	}
	c.status = Status{Phase: Ended, Reason: reason, Text: text}
	c.keepalive = ""
	if c.socket != nil {
		c.socket.Close()
	}
}

func (c *Connection) dropText() string {
	if c.socket != nil {
		if err := c.socket.Err(); err != nil {
			return err.Error()
		}
	}
	return droppedTextFallback
}
