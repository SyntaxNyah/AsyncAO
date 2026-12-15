package tabs

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/SyntaxNyah/AsyncAO/internal/connection"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/netproxy"
	"github.com/SyntaxNyah/AsyncAO/internal/tab"
)

const (
	testLimit = 2
	addedOne  = connection.PlayerID(1)
	addedTwo  = connection.PlayerID(2)
	// flashTotal and advanceStep drive the room-advance test through the scene's flash countdown.
	flashTotal  = 100 * time.Millisecond
	advanceStep = 20 * time.Millisecond
)

func mustLen(t *testing.T, s *Set, want int) {
	t.Helper()
	if s.Len() != want {
		t.Fatalf("len = %d, want %d", s.Len(), want)
	}
}

// Opening stops at the limit; a dead tab without a connection does not count and is reaped first (R29, R28).
func TestSetOpenRespectsLimitAndReapsDeadTabs(t *testing.T) {
	s := NewSet(testLimit, false)
	tabs := testTabs(3)
	if !s.Open(tabs[0]) || !s.Open(tabs[1]) {
		t.Fatal("opening under the limit must succeed")
	}
	if s.Active() != tabs[1] || s.ActiveIndex() != 1 {
		t.Fatalf("active = %v at %d, want the newly opened tab", s.Active(), s.ActiveIndex())
	}
	if s.Open(tabs[2]) {
		t.Fatal("opening at the limit must be refused")
	}
	if s.Limit() != testLimit {
		t.Fatalf("limit = %d, want %d", s.Limit(), testLimit)
	}

	tabs[0].Status.Phase = connection.Ended // dead, connection already gone
	if s.Full() {
		t.Fatal("a dead detached tab must not count against the limit")
	}
	if !s.Open(tabs[2]) {
		t.Fatal("opening must reap the dead tab and succeed")
	}
	if s.Index(tabs[0]) >= 0 || s.Index(tabs[2]) != 1 {
		t.Fatalf("reap left wrong tabs: %v", s.Tabs())
	}
	mustLen(t, s, testLimit)
}

// Lowering the limit keeps the open tabs and blocks new ones until the count is under it (R29).
func TestSetLoweringLimitKeepsTabs(t *testing.T) {
	s := NewSet(testLimit+1, false)
	tabs := testTabs(testLimit + testLimit)
	if !s.Open(tabs[0]) || !s.Open(tabs[1]) || !s.Open(tabs[2]) {
		t.Fatal("opening under the initial limit must succeed")
	}
	s.SetLimit(minTabs)
	mustLen(t, s, testLimit+1)
	if s.Open(tabs[3]) {
		t.Fatal("a lowered limit must block a new tab")
	}
	s.Close(tabs[0])
	s.Close(tabs[1])
	s.Close(tabs[2])
	if !s.Open(tabs[3]) {
		t.Fatal("once the count is under the limit a new tab must open")
	}
	s.SetLimit(MaxTabs + testLimit)
	if s.Limit() != MaxTabs {
		t.Fatalf("limit = %d, want clamped to %d", s.Limit(), MaxTabs)
	}
}

// Closing the active tab returns to the previously active tab, else to none; closing a background tab keeps the
// active tab (R32).
func TestSetCloseActiveReturnsToHistory(t *testing.T) {
	s := NewSet(MaxTabs, false)
	all := testTabs(3)
	a, b, c := all[0], all[1], all[2]
	s.Open(a)
	s.Open(b)
	s.Open(c)
	if !s.Activate(a) || s.Active() != a {
		t.Fatal("activating a must make it the active tab")
	}
	if s.Activate(a) {
		t.Fatal("activating the active tab must report no change")
	}

	s.Close(b) // background tab: active stays
	if s.Active() != a {
		t.Fatalf("active = %v, want a after closing a background tab", s.Active())
	}
	closed := s.Close(a)
	if len(closed) != 1 || closed[0] != a {
		t.Fatalf("closed = %v, want only a", closed)
	}
	if s.Active() != c {
		t.Fatalf("active = %v, want previously active c", s.Active())
	}
	s.Close(c)
	if s.Active() != nil {
		t.Fatalf("active = %v, want none after the last tab closed", s.Active())
	}
	if s.Close(nil) != nil || s.Close(a) != nil {
		t.Fatal("closing a tab that is not open must return nil")
	}
}

// Closing the first player closes its added players, named beforehand by ClosesWith; closing an added player leaves
// the connection's other tabs open (J6, RJ6).
func TestSetClosesWithFirstPlayer(t *testing.T) {
	s := NewSet(MaxTabs, false)
	shared := &connection.Connection{}
	other := &connection.Connection{}
	first := &tab.Tab{ID: 10, Conn: shared, PlayerID: connection.FirstPlayerID}
	addedA := &tab.Tab{ID: 11, Conn: shared, PlayerID: addedOne}
	addedB := &tab.Tab{ID: 12, Conn: shared, PlayerID: addedTwo}
	solo := &tab.Tab{ID: 13, Conn: other, PlayerID: connection.FirstPlayerID}
	for _, tb := range []*tab.Tab{first, addedA, addedB, solo} {
		if !s.Open(tb) {
			t.Fatalf("open tab %d failed", tb.ID)
		}
	}

	if with := s.ClosesWith(solo); with != nil {
		t.Fatalf("a lone first player closes with nothing, got %v", with)
	}
	if with := s.ClosesWith(addedA); with != nil {
		t.Fatal("an added player closes alone")
	}
	with := s.ClosesWith(first)
	if len(with) != testLimit || with[0] != addedA || with[1] != addedB {
		t.Fatalf("ClosesWith = %v, want the added players in order", with)
	}

	// Closing the added player closes only it; the connection's other tabs stay.
	closed := s.Close(addedA)
	if len(closed) != 1 || closed[0] != addedA {
		t.Fatalf("closing added player closed %v", closed)
	}
	if s.Index(first) < 0 || s.Index(addedB) < 0 {
		t.Fatal("closing an added player must leave the connection's other tabs open")
	}

	// Closing the first player closes it and the remaining added player, not the other connection's tab.
	closed = s.Close(first)
	if len(closed) != testLimit || closed[0] != first || closed[1] != addedB {
		t.Fatalf("closing first player closed %v, want first and addedB", closed)
	}
	if s.Index(solo) < 0 || s.Len() != 1 {
		t.Fatalf("tabs left = %v, want only the other connection's tab", s.Tabs())
	}
}

// Pinning a background tab, swapping it with the active tab and unpinning (R30, R34-R36).
func TestSetPinSwapUnpin(t *testing.T) {
	s := NewSet(MaxTabs, false)
	all := testTabs(2)
	a, b := all[0], all[1]
	s.Open(a)
	s.Open(b)
	if s.Pin(b) {
		t.Fatal("the active tab cannot be pinned")
	}
	if !s.Pin(a) || s.Pinned() != a {
		t.Fatal("pinning a background tab must succeed")
	}
	if !s.Pin(a) {
		t.Fatal("pinning the pinned tab again must be a no-op that succeeds")
	}
	if !s.Swap() {
		t.Fatal("swap must succeed with a pinned tab and an active tab")
	}
	if s.Active() != a || s.Pinned() != b {
		t.Fatalf("after swap active=%v pinned=%v, want a and b", s.Active(), s.Pinned())
	}
	if s.Unpin() != b || s.Pinned() != nil {
		t.Fatal("unpin must clear and report the pinned tab")
	}
	if s.Swap() {
		t.Fatal("swap without a pinned tab must fail")
	}
	if s.Unpin() != nil {
		t.Fatal("unpinning nothing returns nil")
	}

	// Activating a pinned tab takes it out of the pinned slot.
	if !s.Pin(b) {
		t.Fatal("pin b")
	}
	if !s.Activate(b) || s.Pinned() != nil {
		t.Fatal("activating the pinned tab must unpin it")
	}
}

// testConnection dials a local websocket server that keeps the socket open, for connection-driven set tests.
func testConnection(t *testing.T, autoReconnect bool) *connection.Connection {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = ws.CloseNow() }()
		for {
			if _, _, err := ws.Read(r.Context()); err != nil {
				return
			}
		}
	}))
	t.Cleanup(srv.Close)
	c, err := connection.Dial(context.Background(), netproxy.Direct(), connection.Config{
		Address: "ws" + strings.TrimPrefix(srv.URL, "http"), Name: "SetTest", HDID: "test-hdid",
		AutoReconnect: autoReconnect,
	})
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	t.Cleanup(c.Close)
	return c
}

// TestSetAdvanceStepsActiveAndPinnedRooms pins that Advance updates the active and pinned rooms only; a background
// tab's room does not animate.
func TestSetAdvanceStepsActiveAndPinnedRooms(t *testing.T) {
	all := testTabs(3)
	rooms := make([]*courtroom.Courtroom, len(all))
	for i, tb := range all {
		rooms[i] = &courtroom.Courtroom{}
		rooms[i].Scene.FlashLeft = flashTotal
		tb.Room = rooms[i]
	}
	s := NewSet(MaxTabs, false)
	s.Open(all[0])
	s.Open(all[1])
	s.Open(all[2]) // active
	if !s.Pin(all[0]) {
		t.Fatal("pin first tab")
	}
	s.Advance(advanceStep)

	if got := rooms[2].Scene.FlashLeft; got != flashTotal-advanceStep {
		t.Errorf("active room flash = %v, want advanced", got)
	}
	if got := rooms[0].Scene.FlashLeft; got != flashTotal-advanceStep {
		t.Errorf("pinned room flash = %v, want advanced", got)
	}
	if got := rooms[1].Scene.FlashLeft; got != flashTotal {
		t.Errorf("background room flash = %v, want untouched", got)
	}
}

// TestSetPumpSyncsStatusAndDialsDueOnce pins that Pump copies connection status into every tab on it and starts one
// retry dial for a due reconnecting connection until DialFinished.
func TestSetPumpSyncsStatusAndDialsDueOnce(t *testing.T) {
	c := testConnection(t, true)
	all := testTabs(2)
	first, added := all[0], all[1]
	first.Conn, first.PlayerID = c, connection.FirstPlayerID
	added.Conn, added.PlayerID = c, addedOne
	s := NewSet(MaxTabs, false)
	s.Open(first)
	s.Open(added)
	c.MarkDropped("connection lost")
	due := time.Now().Add(connection.MaxDelay + time.Second)

	dials := 0
	dial := func(got *connection.Connection) {
		if got != c {
			t.Errorf("dialled %p, want the reconnecting connection %p", got, c)
		}
		dials++
	}
	s.Pump(due, dial)
	if dials != 1 {
		t.Fatalf("dials = %d, want 1", dials)
	}
	if first.Status.Phase != connection.Reconnecting || added.Status.Phase != connection.Reconnecting {
		t.Fatalf("statuses = %+v / %+v, want both copied as reconnecting", first.Status, added.Status)
	}
	s.Pump(due, dial)
	if dials != 1 {
		t.Fatalf("a retry in flight was started twice: dials = %d", dials)
	}
	s.DialFinished(c)
	s.Pump(due, dial)
	if dials != 2 {
		t.Fatalf("after DialFinished a due retry must start again: dials = %d", dials)
	}
}

// TestSetPumpSkipsConnectionsWithoutFirstPlayerOrAutoReconnect pins the two Pump guards: a connection with only an
// added-player tab cannot be redialled, and a connection with auto-reconnect off is never dialled.
func TestSetPumpSkipsConnectionsWithoutFirstPlayerOrAutoReconnect(t *testing.T) {
	off := testConnection(t, false)
	tabOff := &tab.Tab{ID: 1, Conn: off, PlayerID: connection.FirstPlayerID}
	off.MarkDropped("lost")
	s := NewSet(MaxTabs, false)
	s.Open(tabOff)
	dials := 0
	s.Pump(time.Now().Add(connection.MaxDelay+time.Second), func(*connection.Connection) { dials++ })
	if dials != 0 {
		t.Errorf("a connection with auto-reconnect off started %d dials", dials)
	}
	if tabOff.Status.Phase != connection.Ended {
		t.Errorf("status = %+v, want the ended status copied", tabOff.Status)
	}

	on := testConnection(t, true)
	tabAdded := &tab.Tab{ID: 2, Conn: on, PlayerID: addedOne}
	on.MarkDropped("lost")
	s2 := NewSet(MaxTabs, false)
	s2.Open(tabAdded)
	s2.Pump(time.Now().Add(connection.MaxDelay+time.Second), func(*connection.Connection) { dials++ })
	if dials != 0 {
		t.Errorf("a connection without a first-player tab started %d dials", dials)
	}
}

// Moving a chip reorders the strip and keeps the active and pinned tabs on the same sessions (R30).
func TestSetMoveKeepsActiveAndPinned(t *testing.T) {
	s := NewSet(MaxTabs, false)
	all := testTabs(3)
	a, b, c := all[0], all[1], all[2]
	s.Open(a)
	s.Open(b)
	s.Open(c) // active c
	s.Pin(a)
	if !s.Move(0, 2) {
		t.Fatal("a valid move must succeed")
	}
	if s.At(0) != b || s.At(1) != c || s.At(2) != a {
		t.Fatalf("order after move = %v", s.Tabs())
	}
	if s.Active() != c || s.ActiveIndex() != 1 {
		t.Fatalf("active = %v at %d, want c at 1", s.Active(), s.ActiveIndex())
	}
	if s.Pinned() != a {
		t.Fatalf("pinned = %v, want a", s.Pinned())
	}
	if s.Move(1, 1) || s.Move(-1, 0) || s.Move(0, 3) {
		t.Fatal("invalid or no-op moves must fail")
	}
}

// TestSetSyncReplacesMembershipWithoutLimitOrReaping pins the UI bridge: Sync takes the given order and pointers,
// ignores the limit, and clears invalid active/pinned references.
func TestSetSyncReplacesMembershipWithoutLimitOrReaping(t *testing.T) {
	s := NewSet(minTabs, false)
	all := testTabs(3)
	all[0].Conn = &connection.Connection{}
	all[0].Status.Phase = connection.Ended // would be reaped by Open
	s.Sync(all, all[2], all[0])
	if s.Len() != len(all) {
		t.Fatalf("len = %d, want %d (Sync must not enforce the limit or reap)", s.Len(), len(all))
	}
	if s.Active() != all[2] || s.Pinned() != all[0] {
		t.Fatalf("active=%v pinned=%v, want %v / %v", s.Active(), s.Pinned(), all[2], all[0])
	}
	// Pinning the active tab through Sync is not valid: it is cleared.
	s.Sync(all, all[1], all[1])
	if s.Active() != all[1] || s.Pinned() != nil {
		t.Fatalf("active=%v pinned=%v, want active kept and pinned cleared", s.Active(), s.Pinned())
	}
	// Pointers outside the membership are cleared.
	s.Sync(all[:2], all[2], all[0])
	if s.Active() != nil || s.Pinned() != all[0] {
		t.Fatalf("active=%v pinned=%v, want nil active and pinned a", s.Active(), s.Pinned())
	}
}
