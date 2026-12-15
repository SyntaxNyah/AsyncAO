// Package tab holds one player-tab: its connection role and the state that belongs to the tab.
package tab

import (
	"github.com/SyntaxNyah/AsyncAO/internal/connection"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
)

// ID identifies one player-tab for the life of the process.
type ID uint64

// Tab is one player-tab: the players and session it stands for, its chip labels and the connection status copied
// into it each pump.
type Tab struct {
	ID          ID
	Name        string
	Colour      uint8
	CustomLabel string
	// Conn and PlayerID say which player on which connection this tab is; the first player owns the connection.
	Conn     *connection.Connection
	PlayerID connection.PlayerID
	Session  *courtroom.Session
	Room     *courtroom.Courtroom
	Status   connection.Status
}
