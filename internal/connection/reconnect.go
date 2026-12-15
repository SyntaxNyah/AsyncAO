package connection

import (
	"context"
	"slices"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/netproxy"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
)

// EndReason says why a connection stopped; Kicked and Banned never reconnect automatically.
type EndReason uint8

const (
	Unknown EndReason = iota // the fail-closed zero value: never auto-reconnect on an unset reason
	Dropped
	Kicked
	Banned
	Closed
	Refused
)

// Phase is a connection's lifecycle state; Reconnecting and Ended carry their fields in Status.
type Phase uint8

const (
	Connecting Phase = iota
	Live
	Reconnecting
	Ended
)

// Status is a connection's current lifecycle value, copied into every tab on that connection each pump.
type Status struct {
	Phase Phase
	// Attempt and NextAt matter while Phase is Reconnecting.
	Attempt int
	NextAt  time.Time
	// Reason and Text matter while Phase is Ended.
	Reason EndReason
	Text   string
}

// Retry policy: the first retry waits BaseDelay, doubles up to MaxDelay, and never gives up.
const (
	BaseDelay       = 2 * time.Second
	MaxDelay        = 30 * time.Second
	maxShiftAttempt = 16 // 2s<<16 already dwarfs MaxDelay; guards against a huge/negative shift
)

// ReconnectDelay is the backoff before attempt tries: BaseDelay·2^tries, capped at MaxDelay. Negative attempts
// clamp to zero.
func ReconnectDelay(tries int) time.Duration {
	if tries < 0 {
		tries = 0
	}
	if tries >= maxShiftAttempt {
		return MaxDelay
	}
	if d := BaseDelay << uint(tries); d < MaxDelay {
		return d
	}
	return MaxDelay
}

// ShouldAutoReconnect reports whether a connection that ended for reason retries automatically: only a genuine
// transport drop or a refused dial does; a kick, a ban or a close by us never does (reconnecting after a ban
// reads as ban evasion).
func ShouldAutoReconnect(reason EndReason) bool {
	return reason == Dropped || reason == Refused
}

// MarkDropped records a transport drop: with auto-reconnect on it moves the connection to Reconnecting and schedules
// the first retry, otherwise it ends as Dropped. A kick, ban or close already ended the connection and is left alone.
func (c *Connection) MarkDropped(text string) {
	if c.status.Phase == Ended || c.status.Phase == Reconnecting {
		return
	}
	if text == "" {
		text = c.dropText()
	}
	if c.autoReconnect {
		c.status = Status{
			Phase:   Reconnecting,
			Attempt: 1,
			NextAt:  c.nowTime().Add(ReconnectDelay(0)),
			Text:    text,
		}
		c.keepalive = ""
		if c.socket != nil {
			c.socket.Close()
		}
		return
	}
	c.end(Dropped, text)
}

// ReconnectDue reports whether the connection is waiting for a retry whose schedule has come round.
func (c *Connection) ReconnectDue(now time.Time) bool {
	return c.status.Phase == Reconnecting && !now.Before(c.status.NextAt)
}

// MarkReconnectFailed advances the retry schedule after a failed dial: the next attempt waits one step further
// along the backoff curve. It is a no-op outside Reconnecting.
func (c *Connection) MarkReconnectFailed(now time.Time) {
	if c.status.Phase != Reconnecting {
		return
	}
	c.status.Attempt++
	c.status.NextAt = now.Add(ReconnectDelay(c.status.Attempt - 1))
}

// Redial opens a replacement socket for this connection without touching its state; the caller attaches it on the
// main thread with AttachReconnected once the off-thread dial succeeds. It reuses the address, HDID and options of
// the original dial.
func (c *Connection) Redial(ctx context.Context, sockets *netproxy.Factory) (*protocol.Conn, error) {
	return protocol.Dial(ctx, sockets, c.address, c.options)
}

// AttachReconnected installs a replacement socket after a successful retry. The first player keeps its tab and gets a
// fresh handshake; the added players stay queued in their old order for ReplayAddedPlayers to ask for again, and login
// replay is armed once.
func (c *Connection) AttachReconnected(sock *protocol.Conn) error {
	if c.status.Phase == Ended {
		if sock != nil {
			sock.Close()
		}
		return ErrConnectionEnded
	}
	if sock == nil {
		return ErrConnectionEnded
	}
	var waiting []PlayerID
	for _, p := range c.players {
		if p.ID != FirstPlayerID {
			waiting = append(waiting, p.ID)
		}
	}
	// A request that was still unanswered at the drop is asked again: a replayed added player keeps waiting in
	// order, and a fresh AddPlayer becomes a fresh request after the waiting players.
	fresh := 0
	for i, target := range c.pendingTargets {
		if i >= len(c.pendingAP) {
			break
		}
		if target == NoPlayerID {
			fresh++
			continue
		}
		if !slices.Contains(waiting, target) {
			waiting = append(waiting, target)
		}
	}
	if c.socket != nil && c.socket != sock {
		c.socket.Close()
	}
	c.socket = sock
	c.status = Status{Phase: Live}
	c.players = []Player{{Number: protocol.NoPlayer, ID: FirstPlayerID}}
	c.pendingAP = c.pendingAP[:0]
	c.pendingTargets = c.pendingTargets[:0]
	c.admitted = c.admitted[:0]
	c.refusals = c.refusals[:0]
	c.replayWaiting = waiting
	c.replayFresh = fresh
	c.replaySent = false
	c.loginReplay = true
	c.loggedIn, c.rights, c.muted = false, 0, false
	c.keepalive = ""
	return nil
}

// ReplayPending reports whether the reconnect has added players or fresh requests waiting for their AP requests to
// be sent.
func (c *Connection) ReplayPending() bool {
	return c.status.Phase == Live && (len(c.replayWaiting) > 0 || c.replayFresh > 0) && !c.replaySent
}

// WaitingPlayers returns the added players' stable IDs waiting for AP replay, in their old order.
func (c *Connection) WaitingPlayers() []PlayerID {
	return append([]PlayerID(nil), c.replayWaiting...)
}

// ReplayAddedPlayers sends one AP request per waiting added player in the old order, once per reconnect. Each answer
// binds to the next waiting tab's PlayerID; a refusal is reported against that tab with Replay set.
func (c *Connection) ReplayAddedPlayers() int {
	if c.status.Phase != Live || c.replaySent {
		return 0
	}
	c.replaySent = true
	sent := 0
	for _, id := range c.replayWaiting {
		if len(c.players)+len(c.pendingAP) >= maxPlayersPerConn {
			break
		}
		if err := c.requestAP(FirstPlayerID, id); err != nil {
			break
		}
		sent++
	}
	for ; c.replayFresh > 0; c.replayFresh-- {
		if len(c.players)+len(c.pendingAP) >= maxPlayersPerConn {
			break
		}
		if err := c.requestAP(FirstPlayerID, NoPlayerID); err != nil {
			break
		}
		sent++
	}
	c.replayFresh = 0
	return sent
}

// TakeLoginReplay reports whether this reconnect still owes its one login replay, consuming the flag at the same
// time so repeated DONE packets can never log in twice.
func (c *Connection) TakeLoginReplay() bool {
	if !c.loginReplay {
		return false
	}
	c.loginReplay = false
	return true
}
