// Package tab holds one player-tab: its connection role and the state that belongs to the tab.
package tab

import (
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/connection"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
)

// ID identifies one player-tab for the life of the process.
type ID uint64

// Transcript receives the lines a tab writes to its detailed transcript; a nil Transcript drops them.
type Transcript interface {
	WriteIC(m *protocol.ChatMessage)
	WriteOOC(line string)
}

// AlertRules is one snapshot of the preference rules a tab logs and sends under.
type AlertRules struct {
	NotifyOnOOC     bool
	CallwordsOOC    bool
	MentionSelf     bool
	ForceCharNames  bool
	DetailedLog     bool
	ShowSongURL     bool
	PerAreaScroll   bool
	AutoClipModcall bool
	Showname        string
	Callwords       []string
	Ignored         []string
}

// Deps are the dependencies injected into one tab; a nil Transcript drops transcript lines and the zero Rules is
// neutral.
type Deps struct {
	Transcript Transcript
	Rules      AlertRules
	Now        func() time.Time
}

// Tab is one player-tab: the players and session it stands for, its chip labels and the connection status copied
// into it each pump. Pointers to Logs, Draft and Prompts let the UI keep one value per tab and hand it to a send or
// an event handler without copying.
type Tab struct {
	ID          ID
	Name        string
	Colour      uint8
	CustomLabel string
	// Address is the dialled server address; Conn.Address() wins when non-empty.
	Address string
	// Area is the player's current area name as last seen from the live roster.
	Area string
	// Conn and PlayerID say which player on which connection this tab is; the first player owns the connection.
	Conn     *connection.Connection
	PlayerID connection.PlayerID
	Session  *courtroom.Session
	Room     *courtroom.Courtroom
	Status   connection.Status
	Logs     *Logs
	Draft    *Draft
	Prompts  *Prompts
	// Rules is the per-frame preference snapshot; New seeds it from Deps.
	Rules AlertRules
	// ReconnectPending makes the next ready handshake log the reconnected line and re-pick Draft.Char.
	ReconnectPending bool

	transcript Transcript
	now        func() time.Time
}

// New returns a tab with its dependencies injected and its Logs, Draft and Prompts ready for use.
func New(deps Deps) *Tab {
	return &Tab{
		Logs:       new(Logs),
		Draft:      new(Draft),
		Prompts:    new(Prompts),
		transcript: deps.Transcript,
		Rules:      deps.Rules,
		now:        deps.Now,
	}
}
