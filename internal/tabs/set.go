package tabs

import (
	"slices"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/connection"
	"github.com/SyntaxNyah/AsyncAO/internal/tab"
)

// minTabs is the lowest tab limit the settings allow.
const minTabs = 1

// Set is the ordered tabs, the active tab, the pinned tab and the tab limit. It owns the music policy; history holds
// the tabs that were active before, newest last, so closing the active tab returns to the one before it (R32).
type Set struct {
	tabs    []*tab.Tab
	active  *tab.Tab
	pinned  *tab.Tab
	history []*tab.Tab
	limit   int
	Music   *Music
	// dialing holds connections whose retry dial is in flight, one entry per connection, bounded by MaxTabs.
	dialing []*connection.Connection
	// scan is the reused per-pump buffer of connections awaiting a retry, bounded by MaxTabs.
	scan []*connection.Connection
}

// NewSet returns an empty set with the tab limit clamped to the settings range and the music policy at acrossTabs.
func NewSet(limit int, acrossTabs bool) *Set {
	s := &Set{Music: NewMusic(acrossTabs)}
	s.SetLimit(limit)
	return s
}

// SetLimit changes the tab limit; open tabs stay, and new tabs are refused while the count is at or above it.
func (s *Set) SetLimit(limit int) {
	if limit < minTabs {
		limit = minTabs
	}
	if limit > MaxTabs {
		limit = MaxTabs
	}
	s.limit = limit
}

func (s *Set) Limit() int       { return s.limit }
func (s *Set) Len() int         { return len(s.tabs) }
func (s *Set) Tabs() []*tab.Tab { return s.tabs }
func (s *Set) Active() *tab.Tab { return s.active }
func (s *Set) Pinned() *tab.Tab { return s.pinned }

// At returns the i-th tab, or nil outside the set.
func (s *Set) At(i int) *tab.Tab {
	if i < 0 || i >= len(s.tabs) {
		return nil
	}
	return s.tabs[i]
}

// Index returns the tab's position, or -1 when it is not in the set.
func (s *Set) Index(t *tab.Tab) int { return slices.Index(s.tabs, t) }

// ActiveIndex returns the active tab's position, or -1 when there is no active tab.
func (s *Set) ActiveIndex() int { return slices.Index(s.tabs, s.active) }

// Full reports whether the limit would refuse a new tab; a dead tab without a connection does not count (R29).
func (s *Set) Full() bool {
	open := 0
	for _, t := range s.tabs {
		if !reapable(t) {
			open++
		}
	}
	return open >= s.limit
}

// reapable reports whether a tab slot can be dropped when a new tab opens: ended and already detached from its
// connection (R28).
func reapable(t *tab.Tab) bool {
	return t != nil && t.Conn == nil && t.Status.Phase == connection.Ended
}

// Open adds a tab and makes it active, reaping dead tabs first. It reports false when the tab limit is full.
func (s *Set) Open(t *tab.Tab) bool {
	if t == nil {
		return false
	}
	s.reapDead()
	if s.Full() {
		return false
	}
	s.tabs = append(s.tabs, t)
	s.Activate(t)
	return true
}

// reapDead removes ended tabs whose connection is gone and clears any pinned or active reference to them.
func (s *Set) reapDead() {
	kept := s.tabs[:0]
	for _, t := range s.tabs {
		if !reapable(t) {
			kept = append(kept, t)
			continue
		}
		if s.pinned == t {
			s.pinned = nil
		}
		if s.active == t {
			s.active = nil
		}
	}
	for i := len(kept); i < len(s.tabs); i++ {
		s.tabs[i] = nil
	}
	s.tabs = kept
	s.pruneHistory()
}

// Activate makes t the active tab and remembers the tab it replaced. It reports false if t is not in the set or is
// already active.
func (s *Set) Activate(t *tab.Tab) bool {
	if t == nil || s.Index(t) < 0 || t == s.active {
		return false
	}
	if s.active != nil {
		s.openHistory()
	}
	s.active = t
	if s.pinned == t {
		s.pinned = nil // a pinned tab that becomes active is no longer pinned
	}
	return true
}

// Pin sets the pinned tab; the active tab cannot be pinned. Pinning the pinned tab again is a no-op that succeeds.
func (s *Set) Pin(t *tab.Tab) bool {
	if t == nil || t == s.active || s.Index(t) < 0 {
		return false
	}
	s.pinned = t
	return true
}

// Unpin clears the pinned tab and returns what was pinned (nil when nothing was).
func (s *Set) Unpin() *tab.Tab {
	was := s.pinned
	s.pinned = nil
	return was
}

// Swap exchanges the pinned tab and the active tab. It reports false when either is missing.
func (s *Set) Swap() bool {
	if s.active == nil || s.pinned == nil || s.Index(s.pinned) < 0 {
		return false
	}
	oldActive := s.active
	s.openHistory()
	s.active, s.pinned = s.pinned, oldActive
	s.pruneHistory()
	return true
}

// Move reorders the strip, keeping the active and pinned tabs on the same sessions.
func (s *Set) Move(from, to int) bool {
	n := len(s.tabs)
	if from == to || from < 0 || to < 0 || from >= n || to >= n {
		return false
	}
	t := s.tabs[from]
	s.tabs = append(s.tabs[:from], s.tabs[from+1:]...)
	s.tabs = append(s.tabs, nil)
	copy(s.tabs[to+1:], s.tabs[to:])
	s.tabs[to] = t
	return true
}

// openHistory records the active tab as the one to return to; it is newest last and bounded by the tab ceiling.
func (s *Set) openHistory() {
	if s.active == nil {
		return
	}
	s.history = slices.DeleteFunc(s.history, func(x *tab.Tab) bool { return x == s.active })
	s.history = append(s.history, s.active)
	if len(s.history) > MaxTabs {
		s.history = s.history[len(s.history)-MaxTabs:]
	}
}

// ClosesWith lists the tabs that must close with t: closing a connection's first player ends its added players
// (RJ6). An added player or a lone tab closes alone.
func (s *Set) ClosesWith(t *tab.Tab) []*tab.Tab {
	if t == nil || t.PlayerID != connection.FirstPlayerID || t.Conn == nil || s.Index(t) < 0 {
		return nil
	}
	var with []*tab.Tab
	for _, other := range s.tabs {
		if other != t && other.Conn == t.Conn {
			with = append(with, other)
		}
	}
	return with
}

// Close removes t and the tabs that close with it. An added player sends its leaving marker; the first player closes
// the connection. The returned slice lists every closed tab in strip order.
func (s *Set) Close(t *tab.Tab) []*tab.Tab {
	if t == nil || s.Index(t) < 0 {
		return nil
	}
	group := append([]*tab.Tab{t}, s.ClosesWith(t)...)
	if t.PlayerID == connection.FirstPlayerID && t.Conn != nil {
		t.Conn.Close()
	} else if t.Conn != nil {
		_ = t.Conn.RemovePlayer(t.PlayerID)
	}
	var closed []*tab.Tab
	for _, cand := range s.tabs {
		if slices.Contains(group, cand) {
			closed = append(closed, cand)
		}
	}
	for _, c := range closed {
		s.remove(c)
	}
	return closed
}

// Sync replaces the set's membership and pointers from a caller that keeps its own view of the same tabs; unlike
// Open it neither reaps nor enforces the limit, and history is pruned to tabs still present. It is the bridge for a
// caller migrating its tab list over to the set.
func (s *Set) Sync(tabs []*tab.Tab, active, pinned *tab.Tab) {
	s.tabs = s.tabs[:0]
	s.tabs = append(s.tabs, tabs...)
	if active == nil || s.Index(active) < 0 {
		active = nil
	}
	if pinned == nil || pinned == active || s.Index(pinned) < 0 {
		pinned = nil
	}
	oldActive := s.active
	s.active, s.pinned = active, pinned
	if oldActive != nil && oldActive != active && s.Index(oldActive) >= 0 {
		s.history = slices.DeleteFunc(s.history, func(x *tab.Tab) bool { return x == oldActive })
		s.history = append(s.history, oldActive)
		if len(s.history) > MaxTabs {
			s.history = s.history[len(s.history)-MaxTabs:]
		}
	}
	s.pruneHistory()
}

// Advance steps the active and pinned rooms by dt; background rooms do not animate.
func (s *Set) Advance(dt time.Duration) {
	if s.active != nil && s.active.Room != nil {
		s.active.Room.Update(dt)
	}
	if s.pinned != nil && s.pinned != s.active && s.pinned.Room != nil {
		s.pinned.Room.Update(dt)
	}
}

// Pump copies each connection's status into the tabs it carries and calls dial once for every connection whose retry
// is due (a reconnecting connection with its first-player tab open). A connection stays marked as dialing until
// DialFinished, so a slow retry is not started twice in one due window.
func (s *Set) Pump(now time.Time, dial func(*connection.Connection)) {
	s.scan = s.scan[:0]
	s.scan = slices.DeleteFunc(s.scan, func(c *connection.Connection) bool {
		return !s.hasTabOn(c)
	})
	for _, t := range s.tabs {
		if t == nil || t.Conn == nil {
			continue
		}
		st := t.Conn.Status()
		t.Status = st
		if st.Phase != connection.Reconnecting || slices.Contains(s.scan, t.Conn) || len(s.scan) >= MaxTabs {
			continue
		}
		s.scan = append(s.scan, t.Conn)
	}
	for _, c := range s.scan {
		if !c.AutoReconnects() || !c.ReconnectDue(now) || slices.Contains(s.dialing, c) || !s.hasPlayer(c, connection.FirstPlayerID) {
			continue
		}
		if len(s.dialing) >= MaxTabs {
			break
		}
		s.dialing = append(s.dialing, c)
		dial(c)
	}
}

// DialFinished clears the in-flight mark for c after its retry dial reported back to the caller.
func (s *Set) DialFinished(c *connection.Connection) {
	s.dialing = slices.DeleteFunc(s.dialing, func(x *connection.Connection) bool { return x == c })
}

// hasTabOn reports whether any tab is on connection c.
func (s *Set) hasTabOn(c *connection.Connection) bool {
	for _, t := range s.tabs {
		if t != nil && t.Conn == c {
			return true
		}
	}
	return false
}

// hasPlayer reports whether c carries a tab for player id.
func (s *Set) hasPlayer(c *connection.Connection, id connection.PlayerID) bool {
	for _, t := range s.tabs {
		if t != nil && t.Conn == c && t.PlayerID == id {
			return true
		}
	}
	return false
}

// remove drops one tab and points active at the previously active tab still open, or none (R32).
func (s *Set) remove(t *tab.Tab) {
	if i := s.Index(t); i >= 0 {
		s.tabs = append(s.tabs[:i], s.tabs[i+1:]...)
	}
	if s.pinned == t {
		s.pinned = nil
	}
	s.history = slices.DeleteFunc(s.history, func(x *tab.Tab) bool { return x == t })
	if s.active != t {
		return
	}
	s.active = nil
	for len(s.history) > 0 {
		last := s.history[len(s.history)-1]
		s.history = s.history[:len(s.history)-1]
		if s.Index(last) >= 0 && last != s.active {
			s.active = last
			if s.pinned == last {
				s.pinned = nil
			}
			return
		}
	}
}

// pruneHistory drops entries for tabs that are no longer in the set or are active.
func (s *Set) pruneHistory() {
	s.history = slices.DeleteFunc(s.history, func(x *tab.Tab) bool {
		return x == s.active || s.Index(x) < 0
	})
}
