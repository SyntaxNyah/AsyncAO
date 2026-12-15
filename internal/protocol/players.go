package protocol

import (
	"bytes"
	"strconv"
)

// Several players on one connection (Akashi's several_players feature). As soon as there are two, a packet about one
// player starts with that player's number, "@12#MC#song.opus#3#%"; an unmarked one from the server is for everybody.
// This package only splits and stamps the mark; internal/connection owns the players of a connection.

const (
	// HeaderAddPlayer asks for a player (no fields) and answers with its number, or -1 and a reason.
	HeaderAddPlayer = "AP"
	// playerMark starts the mark in front of a packet.
	playerMark = '@'
	// noPlayer is the number of an unmarked packet and of a player whose number is not known yet.
	noPlayer = -1
)

// NoPlayer is Packet.Player's value for a packet marked for nobody in particular (delivered to every player).
const NoPlayer = noPlayer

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
