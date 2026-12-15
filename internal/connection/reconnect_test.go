package connection

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/SyntaxNyah/AsyncAO/internal/netproxy"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
)

// TestReconnectDelay pins the backoff curve: 2s doubling to the 30s cap, negative tries clamped to the base, and
// large attempts returning the cap without a shift overflow.
func TestReconnectDelay(t *testing.T) {
	cases := []struct {
		tries int
		want  time.Duration
	}{
		{-1, BaseDelay},
		{0, BaseDelay},
		{1, 2 * BaseDelay},
		{2, 4 * BaseDelay},
		{3, 8 * BaseDelay},
		{4, MaxDelay},
		{8, MaxDelay},
		{99, MaxDelay},
	}
	for _, tc := range cases {
		if got := ReconnectDelay(tc.tries); got != tc.want {
			t.Errorf("ReconnectDelay(%d) = %v, want %v", tc.tries, got, tc.want)
		}
	}
	prev := time.Duration(0)
	for i := 0; i <= 20; i++ {
		d := ReconnectDelay(i)
		if d < prev {
			t.Errorf("backoff decreased at attempt %d: %v < %v", i, d, prev)
		}
		if d > MaxDelay {
			t.Errorf("backoff %v exceeds MaxDelay %v at attempt %d", d, MaxDelay, i)
		}
		prev = d
	}
}

// TestShouldAutoReconnect pins the negative side: a kick, a ban or our own close must never auto-reconnect, while
// a genuine drop and a refused dial may retry.
func TestShouldAutoReconnect(t *testing.T) {
	cases := []struct {
		reason EndReason
		want   bool
	}{
		{Unknown, false}, // the zero value must fail closed
		{Dropped, true},
		{Refused, true},
		{Kicked, false},
		{Banned, false},
		{Closed, false},
	}
	for _, tc := range cases {
		if got := ShouldAutoReconnect(tc.reason); got != tc.want {
			t.Errorf("ShouldAutoReconnect(%v) = %v, want %v", tc.reason, got, tc.want)
		}
	}
}

// TestReconnectStatusTransitionsAndRetrySchedule pins the connection-owned reconnect state: a drop moves Live to
// Reconnecting{Attempt:1, NextAt:now+BaseDelay}, each failed dial steps the attempt and doubles the wait.
func TestReconnectStatusTransitionsAndRetrySchedule(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	c := &Connection{
		autoReconnect: true,
		clock:         func() time.Time { return now },
		status:        Status{Phase: Live},
		players:       []Player{{Number: protocol.NoPlayer, ID: FirstPlayerID}},
		nextPlayerID:  1,
	}
	c.MarkDropped("socket lost")
	st := c.Status()
	if st.Phase != Reconnecting || st.Attempt != 1 || st.Text != "socket lost" {
		t.Fatalf("after drop: %+v, want Reconnecting attempt 1", st)
	}
	if want := now.Add(ReconnectDelay(0)); !st.NextAt.Equal(want) {
		t.Errorf("first retry NextAt = %v, want %v", st.NextAt, want)
	}
	if c.ReconnectDue(now) {
		t.Error("the first retry must not be due before NextAt")
	}
	if !c.ReconnectDue(st.NextAt) {
		t.Error("the first retry must be due at NextAt")
	}
	c.MarkDropped("again") // idempotent while already reconnecting
	if st := c.Status(); st.Attempt != 1 || !st.NextAt.Equal(now.Add(ReconnectDelay(0))) {
		t.Errorf("second drop changed the pending retry: %+v", st)
	}

	c.MarkReconnectFailed(now)
	st = c.Status()
	if st.Attempt != 2 {
		t.Errorf("after first failed dial: attempt = %d, want 2", st.Attempt)
	}
	if want := now.Add(ReconnectDelay(1)); !st.NextAt.Equal(want) {
		t.Errorf("second retry NextAt = %v, want %v", st.NextAt, want)
	}
	c.MarkReconnectFailed(now)
	if st := c.Status(); st.Attempt != 3 || !st.NextAt.Equal(now.Add(ReconnectDelay(2))) {
		t.Errorf("after second failed dial: %+v, want attempt 3 at %v", st, now.Add(ReconnectDelay(2)))
	}
	for i := 0; i < 20; i++ {
		c.MarkReconnectFailed(now)
	}
	if st := c.Status(); st.NextAt.Sub(now) != MaxDelay {
		t.Errorf("backoff never reached MaxDelay: attempt %d NextAt +%v", st.Attempt, st.NextAt.Sub(now))
	}
}

// TestReconnectEndedByKickBanNeverRetries is the negative side with auto-reconnect on: a kick or ban ends the
// connection and leaves no retry due.
func TestReconnectEndedByKickBanNeverRetries(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	for _, tc := range []struct {
		header string
		reason EndReason
		text   string
		wire   string
	}{
		{"KK", Kicked, "Kicked: rude", "KK#rude#%"},
		{"KB", Banned, "Banned: bad", "KB#bad#%"},
		{"BD", Banned, "Banned: bye", "BD#bye#%"},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ws, err := websocket.Accept(w, r, nil)
			if err != nil {
				return
			}
			_ = ws.Write(r.Context(), websocket.MessageText, []byte(tc.wire))
			<-r.Context().Done()
		}))
		c, err := Dial(context.Background(), netproxy.Direct(), Config{
			Address: "ws" + strings.TrimPrefix(srv.URL, "http"), Name: "Kick", HDID: "h",
			AutoReconnect: true, Now: func() time.Time { return now },
		})
		if err != nil {
			srv.Close()
			t.Fatalf("Dial: %v", err)
		}
		var seen []seenPacket
		pumpUntil(t, c, &seen, tc.header, func() bool {
			pumpOnce(c, &seen, DrainAll)
			return c.Status().Phase == Ended
		})
		st := c.Status()
		if st.Reason != tc.reason || st.Text != tc.text {
			t.Errorf("%s status = %+v, want Ended %v %q", tc.header, st, tc.reason, tc.text)
		}
		if c.ReconnectDue(now) || c.ReconnectDue(now.Add(24*time.Hour)) {
			t.Errorf("%s armed a reconnect despite ending", tc.header)
		}
		c.Close()
		srv.Close()
	}
}

// multiConnServer accepts one connection per handler so a test can model a server restart: the first connection
// carries the original session, the second the reconnect.
func multiConnServer(t *testing.T, handlers ...func(*websocket.Conn)) string {
	t.Helper()
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = ws.CloseNow() }()
		i := int(n.Add(1)) - 1
		if i >= len(handlers) {
			return
		}
		handlers[i](ws)
	}))
	t.Cleanup(srv.Close)
	return "ws" + strings.TrimPrefix(srv.URL, "http")
}

func writeFrame(ws *websocket.Conn, frame string) {
	_ = ws.Write(context.Background(), websocket.MessageText, []byte(frame))
}

// joinTwoAdded admits two added players (IDs 1 and 2, server numbers 4 and 5) on a running first connection.
func joinTwoAdded(t *testing.T, c *Connection, got <-chan string, seen *[]seenPacket) {
	t.Helper()
	pumpUntil(t, c, seen, "ID", func() bool {
		pumpOnce(c, seen, DrainAll)
		return len(c.players) == 1 && c.players[0].Number == 3
	})
	for i := 0; i < 2; i++ {
		if err := c.AddPlayer(FirstPlayerID); err != nil {
			t.Fatal(err)
		}
		expectFrame(t, got, "AP#%")
		want := i + 2
		pumpUntil(t, c, seen, "AP admitted", func() bool {
			pumpOnce(c, seen, DrainAll)
			return len(c.players) == want
		})
	}
	c.DrainAdmitted()
}

// TestReconnectReplaysAddedPlayersInOldOrder pins AP replay: after a drop and attach the old added players wait in
// their original order, ReplayAddedPlayers sends once, and each answer binds to the next waiting PlayerID.
func TestReconnectReplaysAddedPlayersInOldOrder(t *testing.T) {
	got := make(chan string, 32)
	first := func(ws *websocket.Conn) {
		writeFrame(ws, "ID#3#%")
		next := 4
		for {
			_, data, err := ws.Read(context.Background())
			if err != nil {
				return
			}
			got <- string(data)
			if strings.HasSuffix(string(data), "AP#%") {
				writeFrame(ws, "AP#"+strconv.Itoa(next)+"#%")
				next++
			}
		}
	}
	second := func(ws *websocket.Conn) {
		writeFrame(ws, "ID#7#%")
		numbers := []int{10, 11}
		for i := 0; i < 2; i++ {
			_, data, err := ws.Read(context.Background())
			if err != nil {
				return
			}
			got <- string(data)
			if strings.HasSuffix(string(data), "AP#%") {
				writeFrame(ws, "AP#"+strconv.Itoa(numbers[i])+"#%")
			}
		}
		if _, data, err := ws.Read(context.Background()); err == nil {
			got <- string(data)
		}
	}
	url := multiConnServer(t, first, second)
	c, err := Dial(context.Background(), netproxy.Direct(), Config{
		Address: url, Name: "Replay", HDID: "test-hdid", AutoReconnect: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Close)
	var seen []seenPacket
	joinTwoAdded(t, c, got, &seen)

	c.MarkDropped("server restarted")
	if st := c.Status(); st.Phase != Reconnecting {
		t.Fatalf("status after drop = %+v, want Reconnecting", st)
	}
	sock, err := c.Redial(context.Background(), netproxy.Direct())
	if err != nil {
		t.Fatalf("Redial: %v", err)
	}
	if err := c.AttachReconnected(sock); err != nil {
		t.Fatalf("AttachReconnected: %v", err)
	}
	if st := c.Status(); st.Phase != Live || st.Attempt != 0 || !st.NextAt.IsZero() {
		t.Errorf("status after attach = %+v, want Live", st)
	}
	if got := c.WaitingPlayers(); len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Fatalf("WaitingPlayers = %v, want [1 2]", got)
	}
	if !c.ReplayPending() {
		t.Error("a reconnect with added players must have replay pending")
	}
	if !c.TakeLoginReplay() {
		t.Error("a reconnect must arm the one-time login replay")
	}
	if c.TakeLoginReplay() {
		t.Error("login replay must be consumed once")
	}
	if n := c.ReplayAddedPlayers(); n != 2 {
		t.Errorf("ReplayAddedPlayers sent %d AP requests, want 2", n)
	}
	if n := c.ReplayAddedPlayers(); n != 0 {
		t.Errorf("ReplayAddedPlayers repeated sent %d, want 0", n)
	}
	expectFrame(t, got, "AP#%")
	expectFrame(t, got, "AP#%")
	pumpUntil(t, c, &seen, "replayed AP admissions", func() bool {
		pumpOnce(c, &seen, DrainAll)
		return len(c.players) == 3
	})
	adm := c.DrainAdmitted()
	want := []Player{{Number: 10, ID: 1}, {Number: 11, ID: 2}}
	if len(adm) != 2 || adm[0] != want[0] || adm[1] != want[1] {
		t.Fatalf("replay admissions = %+v, want %+v", adm, want)
	}
	wantPlayers := []Player{{Number: 7, ID: FirstPlayerID}, want[0], want[1]}
	for i, p := range wantPlayers {
		if len(c.players) <= i || c.players[i] != p {
			t.Errorf("players[%d] = %+v, want %+v", i, c.players, p)
		}
	}
	if err := c.Send(1, protocol.NewPacket("CT", "me", "back")); err != nil {
		t.Fatal(err)
	}
	expectFrame(t, got, "@10#CT#me#back#%")
}

// TestReconnectAPRefusalBindsToWaitingTab pins the negative side of AP replay: the refused request is reported against
// the waiting tab's PlayerID with Replay set, and the next answer still binds to the following waiting tab.
func TestReconnectAPRefusalBindsToWaitingTab(t *testing.T) {
	got := make(chan string, 32)
	first := func(ws *websocket.Conn) {
		writeFrame(ws, "ID#3#%")
		next := 4
		for {
			_, data, err := ws.Read(context.Background())
			if err != nil {
				return
			}
			got <- string(data)
			if strings.HasSuffix(string(data), "AP#%") {
				writeFrame(ws, "AP#"+strconv.Itoa(next)+"#%")
				next++
			}
		}
	}
	second := func(ws *websocket.Conn) {
		writeFrame(ws, "ID#7#%")
		for i := 0; i < 2; i++ {
			_, data, err := ws.Read(context.Background())
			if err != nil {
				return
			}
			got <- string(data)
			if strings.HasSuffix(string(data), "AP#%") {
				if i == 0 {
					writeFrame(ws, "AP#-1#server is full#%")
				} else {
					writeFrame(ws, "AP#12#%")
				}
			}
		}
	}
	url := multiConnServer(t, first, second)
	c, err := Dial(context.Background(), netproxy.Direct(), Config{
		Address: url, Name: "Refusal", HDID: "test-hdid", AutoReconnect: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Close)
	var seen []seenPacket
	joinTwoAdded(t, c, got, &seen)

	c.MarkDropped("bye")
	sock, err := c.Redial(context.Background(), netproxy.Direct())
	if err != nil {
		t.Fatal(err)
	}
	if err := c.AttachReconnected(sock); err != nil {
		t.Fatal(err)
	}
	if n := c.ReplayAddedPlayers(); n != 2 {
		t.Fatalf("ReplayAddedPlayers = %d, want 2", n)
	}
	expectFrame(t, got, "AP#%")
	expectFrame(t, got, "AP#%")
	var refusals []APRefusal
	pumpUntil(t, c, &seen, "refusal and admission", func() bool {
		pumpOnce(c, &seen, DrainAll)
		refusals = append(refusals, c.DrainRefusals()...)
		return len(refusals) > 0 && len(c.players) == 2
	})
	if len(refusals) != 1 || refusals[0].To != 1 || refusals[0].Text != "server is full" || !refusals[0].Replay {
		t.Fatalf("refusals = %+v, want one replay refusal for player 1", refusals)
	}
	if _, ok := c.Player(1); ok {
		t.Error("the refused replay player must not be admitted")
	}
	if pl, ok := c.Player(2); !ok || pl.Number != 12 {
		t.Errorf("second waiting player = %+v ok=%v, want number 12", pl, ok)
	}
	adm := c.DrainAdmitted()
	if len(adm) != 1 || adm[0] != (Player{Number: 12, ID: 2}) {
		t.Errorf("admitted = %+v, want only player 2", adm)
	}
}

// TestReconnectReplaysUnansweredFreshAddPlayer pins that a new-player request the server never answered is asked
// again after the reconnect, and its admission gets the next fresh PlayerID.
func TestReconnectReplaysUnansweredFreshAddPlayer(t *testing.T) {
	got := make(chan string, 16)
	first := func(ws *websocket.Conn) {
		writeFrame(ws, "ID#3#%")
		for {
			_, data, err := ws.Read(context.Background())
			if err != nil {
				return
			}
			got <- string(data)
			if strings.HasSuffix(string(data), "AP#%") {
				return // drop before answering the request
			}
		}
	}
	second := func(ws *websocket.Conn) {
		writeFrame(ws, "ID#7#%")
		answered := false
		for {
			_, data, err := ws.Read(context.Background())
			if err != nil {
				return
			}
			got <- string(data)
			if !answered && strings.HasSuffix(string(data), "AP#%") {
				answered = true
				writeFrame(ws, "AP#5#%")
			}
		}
	}
	url := multiConnServer(t, first, second)
	c, err := Dial(context.Background(), netproxy.Direct(), Config{
		Address: url, Name: "Fresh", HDID: "test-hdid", AutoReconnect: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Close)
	var seen []seenPacket
	pumpUntil(t, c, &seen, "first ID", func() bool {
		pumpOnce(c, &seen, DrainAll)
		return len(c.players) == 1 && c.players[0].Number == 3
	})
	if err := c.AddPlayer(FirstPlayerID); err != nil {
		t.Fatal(err)
	}
	expectFrame(t, got, "AP#%")

	c.MarkDropped("dropped before the answer")
	sock, err := c.Redial(context.Background(), netproxy.Direct())
	if err != nil {
		t.Fatal(err)
	}
	if err := c.AttachReconnected(sock); err != nil {
		t.Fatal(err)
	}
	if !c.ReplayPending() {
		t.Fatal("an unanswered fresh request must be replayed after reconnect")
	}
	if waiting := c.WaitingPlayers(); len(waiting) != 0 {
		t.Fatalf("WaitingPlayers = %v, want none for a fresh request", waiting)
	}
	if n := c.ReplayAddedPlayers(); n != 1 {
		t.Fatalf("ReplayAddedPlayers = %d, want 1 fresh request", n)
	}
	expectFrame(t, got, "AP#%")
	pumpUntil(t, c, &seen, "fresh admission", func() bool {
		pumpOnce(c, &seen, DrainAll)
		return len(c.players) == 2
	})
	adm := c.DrainAdmitted()
	if len(adm) != 1 || adm[0] != (Player{Number: 5, ID: 1}) {
		t.Fatalf("admitted = %+v, want player number 5 with a fresh id", adm)
	}
}

// TestReconnectKeepsPendingReplayRequests pins that replay APs still unanswered at a second drop are asked again in
// the old order.
func TestReconnectKeepsPendingReplayRequests(t *testing.T) {
	got := make(chan string, 32)
	first := func(ws *websocket.Conn) {
		writeFrame(ws, "ID#3#%")
		next := 4
		for {
			_, data, err := ws.Read(context.Background())
			if err != nil {
				return
			}
			got <- string(data)
			if strings.HasSuffix(string(data), "AP#%") {
				writeFrame(ws, "AP#"+strconv.Itoa(next)+"#%")
				next++
			}
		}
	}
	second := func(ws *websocket.Conn) {
		writeFrame(ws, "ID#7#%")
		for {
			_, data, err := ws.Read(context.Background())
			if err != nil {
				return
			}
			got <- string(data) // read the replay requests, never answer them
		}
	}
	third := func(ws *websocket.Conn) {
		writeFrame(ws, "ID#9#%")
		numbers := []int{21, 22}
		i := 0
		for {
			_, data, err := ws.Read(context.Background())
			if err != nil {
				return
			}
			got <- string(data)
			if strings.HasSuffix(string(data), "AP#%") && i < len(numbers) {
				writeFrame(ws, "AP#"+strconv.Itoa(numbers[i])+"#%")
				i++
			}
		}
	}
	url := multiConnServer(t, first, second, third)
	c, err := Dial(context.Background(), netproxy.Direct(), Config{
		Address: url, Name: "Pending", HDID: "test-hdid", AutoReconnect: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Close)
	var seen []seenPacket
	joinTwoAdded(t, c, got, &seen)

	c.MarkDropped("first drop")
	sock, err := c.Redial(context.Background(), netproxy.Direct())
	if err != nil {
		t.Fatal(err)
	}
	if err := c.AttachReconnected(sock); err != nil {
		t.Fatal(err)
	}
	if n := c.ReplayAddedPlayers(); n != 2 {
		t.Fatalf("first ReplayAddedPlayers = %d, want 2", n)
	}
	expectFrame(t, got, "AP#%")
	expectFrame(t, got, "AP#%")

	// Drop again while both replay requests are still unanswered.
	c.MarkDropped("second drop")
	sock, err = c.Redial(context.Background(), netproxy.Direct())
	if err != nil {
		t.Fatal(err)
	}
	if err := c.AttachReconnected(sock); err != nil {
		t.Fatal(err)
	}
	if waiting := c.WaitingPlayers(); len(waiting) != 2 || waiting[0] != 1 || waiting[1] != 2 {
		t.Fatalf("WaitingPlayers = %v, want [1 2] kept across the drop", waiting)
	}
	if n := c.ReplayAddedPlayers(); n != 2 {
		t.Fatalf("second ReplayAddedPlayers = %d, want 2", n)
	}
	expectFrame(t, got, "AP#%")
	expectFrame(t, got, "AP#%")
	pumpUntil(t, c, &seen, "replay admissions", func() bool {
		pumpOnce(c, &seen, DrainAll)
		return len(c.players) == 3
	})
	adm := c.DrainAdmitted()
	want := []Player{{Number: 21, ID: 1}, {Number: 22, ID: 2}}
	if len(adm) != 2 || adm[0] != want[0] || adm[1] != want[1] {
		t.Fatalf("admitted = %+v, want %+v", adm, want)
	}
}

// TestRemovePlayerDropsItsPendingRequest pins that closing a waiting tab cancels its pending replay request, so the
// request is not asked again or bound to a closed tab.
func TestRemovePlayerDropsItsPendingRequest(t *testing.T) {
	got := make(chan string, 32)
	first := func(ws *websocket.Conn) {
		writeFrame(ws, "ID#3#%")
		next := 4
		for {
			_, data, err := ws.Read(context.Background())
			if err != nil {
				return
			}
			got <- string(data)
			if strings.HasSuffix(string(data), "AP#%") {
				writeFrame(ws, "AP#"+strconv.Itoa(next)+"#%")
				next++
			}
		}
	}
	second := func(ws *websocket.Conn) {
		writeFrame(ws, "ID#7#%")
		for {
			_, data, err := ws.Read(context.Background())
			if err != nil {
				return
			}
			got <- string(data)
		}
	}
	url := multiConnServer(t, first, second)
	c, err := Dial(context.Background(), netproxy.Direct(), Config{
		Address: url, Name: "Cancel", HDID: "test-hdid", AutoReconnect: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Close)
	var seen []seenPacket
	joinTwoAdded(t, c, got, &seen)

	c.MarkDropped("drop")
	sock, err := c.Redial(context.Background(), netproxy.Direct())
	if err != nil {
		t.Fatal(err)
	}
	if err := c.AttachReconnected(sock); err != nil {
		t.Fatal(err)
	}
	if n := c.ReplayAddedPlayers(); n != 2 {
		t.Fatalf("ReplayAddedPlayers = %d, want 2", n)
	}
	expectFrame(t, got, "AP#%")
	expectFrame(t, got, "AP#%")

	// Closing one waiting tab cancels only its pending request.
	if err := c.RemovePlayer(1); err != nil {
		t.Fatalf("RemovePlayer(1): %v", err)
	}
	if len(c.pendingAP) != 1 || len(c.pendingTargets) != 1 || c.pendingTargets[0] != 2 {
		t.Fatalf("pending after cancel = %+v / %+v, want only target 2", c.pendingAP, c.pendingTargets)
	}
	if waiting := c.WaitingPlayers(); len(waiting) != 1 || waiting[0] != 2 {
		t.Fatalf("WaitingPlayers = %v, want only [2]", waiting)
	}
}
