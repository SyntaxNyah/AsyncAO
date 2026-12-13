package protocol

import (
	"bytes"
	"errors"
	"slices"
	"strconv"
)

// Several players on one connection (Akashi's several_players feature). As soon as there are two, a packet about one
// player starts with that player's number, "@12#MC#song.opus#3#%"; an unmarked one from the server is for everybody.

const (
	// HeaderAddPlayer asks for a player (no fields) and answers with its number, or -1 and a reason.
	HeaderAddPlayer = "AP"
	// headerRemovePlayer makes the player it is marked with leave.
	headerRemovePlayer = "RP"
	// playerMark starts the mark in front of a packet.
	playerMark = '@'
	// noPlayer is the number of an unmarked packet and of a player whose number is not known yet.
	noPlayer = -1
)

// ErrFirstPlayerLeft is why an added player's Incoming closes when the first player's tab was closed.
var ErrFirstPlayerLeft = errors.New("the first player of this connection left")

func newPlayerConn(shared *socket, player int) *Conn {
	return &Conn{
		socket:   shared,
		incoming: make(chan Packet, incomingQueueCap),
		player:   player,
		left:     make(chan struct{}),
	}
}

// AddPlayer asks the server for one more player. The answer arrives on this player's Incoming as an AP packet, which
// carries the new player (Packet.AddedPlayer) or the server's reason in field 1.
func (c *Conn) AddPlayer() error {
	c.playersAsked.Add(1)
	if err := c.Send(NewPacket(HeaderAddPlayer)); err != nil {
		c.playersAsked.Add(-1)
		return err
	}
	return nil
}

// IsAdded reports a player from AddPlayer, which lives only as long as the connection's first player.
func (c *Conn) IsAdded() bool { return c.mark != "" }

// SharesSocket reports whether other is another player on this connection.
func (c *Conn) SharesSocket(other *Conn) bool {
	return other != nil && other != c && other.socket == c.socket
}

func (c *Conn) hasLeft() bool {
	select {
	case <-c.left:
		return true
	default:
		return false
	}
}

// splitPlayerMark takes the mark off a frame; a frame without a valid one is for everybody.
func splitPlayerMark(frame []byte) (player int, packet []byte) {
	if len(frame) == 0 || frame[0] != playerMark {
		return noPlayer, frame
	}
	number, packet, found := bytes.Cut(frame[1:], []byte(FieldSeparator))
	if !found {
		return noPlayer, frame
	}
	player, err := strconv.Atoi(string(number))
	if err != nil || player < 0 {
		return noPlayer, frame
	}
	return player, packet
}

// deliver hands a packet to the players it is for and reports false once the connection is closed.
// It blocks while a player's queue is full, and runs only on the deliverLoop goroutine.
func (c *socket) deliver(item sizedPacket) bool {
	c.players = slices.DeleteFunc(c.players, func(player *Conn) bool {
		if player.hasLeft() {
			close(player.incoming)
			return true
		}
		return false
	})
	first := c.players[0]
	switch item.p.Header {
	case "ID":
		if number, err := strconv.Atoi(item.p.Field(0)); err == nil {
			first.player = number
		}
	case HeaderAddPlayer:
		if item.player == noPlayer {
			item.player = first.player // an answer is for one player; unmarked while there is only the first
		}
		item.p.added = c.admitPlayer(item.p)
	}
	for _, player := range c.players {
		if item.player != noPlayer && item.player != player.player {
			continue
		}
		select {
		case player.incoming <- item.p:
		case <-player.left:
		case <-c.closed:
			return false
		}
	}
	return true
}

// admitPlayer sets up the player of a successful AP answer before the next packet, which may already be for it.
func (c *socket) admitPlayer(answer Packet) *Conn {
	if c.playersAsked.Load() <= 0 {
		return nil
	}
	c.playersAsked.Add(-1)
	number, err := strconv.Atoi(answer.Field(0))
	if err != nil || number < 0 {
		return nil
	}
	added := newPlayerConn(c, number)
	added.mark = string(playerMark) + strconv.Itoa(number) + FieldSeparator
	c.players = append(c.players, added)
	return added
}
