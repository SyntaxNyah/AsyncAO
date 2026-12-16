package connection

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/SyntaxNyah/AsyncAO/internal/netproxy"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
)

const (
	testWait = 5 * time.Second
	// testFrames is the server-to-client frame queue in the test helper.
	testFrames = 32
)

func wsURL(srv *httptest.Server) string {
	return "ws" + strings.TrimPrefix(srv.URL, "http")
}

// testServer returns a wrapped connection plus the server side's send and received-frame channels.
func testServer(t *testing.T) (*Connection, chan<- string, <-chan string) {
	t.Helper()
	out, in := make(chan string, testFrames), make(chan string, testFrames)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = ws.CloseNow() }()
		go func() {
			for frame := range out {
				_ = ws.Write(context.Background(), websocket.MessageText, []byte(frame))
			}
		}()
		for {
			_, data, err := ws.Read(context.Background())
			if err != nil {
				close(in)
				return
			}
			in <- string(data)
		}
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(out) })
	c, err := Dial(context.Background(), netproxy.Direct(), Config{
		Address: wsURL(srv), Name: "Test Server", HDID: "test-hdid",
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Close)
	return c, out, in
}

// seenPacket remembers one callback result; to is copied because NextUntil reuses its slice.
type seenPacket struct {
	p  protocol.Packet
	to []PlayerID
}

func pumpOnce(c *Connection, seen *[]seenPacket, budget int) int {
	n := 0
	c.NextUntil(budget, func(p protocol.Packet, to []PlayerID) bool {
		*seen = append(*seen, seenPacket{p: p, to: append([]PlayerID(nil), to...)})
		n++
		return true
	})
	return n
}

func pumpUntil(t *testing.T, c *Connection, seen *[]seenPacket, what string, cond func() bool) {
	t.Helper()
	for deadline := time.Now().Add(testWait); !cond(); time.Sleep(2 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("never happened: %s (seen %d packets)", what, len(*seen))
		}
		pumpOnce(c, seen, DrainAll)
	}
}

// waitQueued waits until the socket's single queue holds n packets, so a budgeted NextUntil sees them.
func waitQueued(t *testing.T, c *Connection, n int) {
	t.Helper()
	for deadline := time.Now().Add(testWait); len(c.socket.Incoming()) < n; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("queued %d packets, want %d", len(c.socket.Incoming()), n)
		}
	}
}

func expectFrame(t *testing.T, got <-chan string, want string) {
	t.Helper()
	select {
	case frame := <-got:
		if frame != want {
			t.Fatalf("server got %q, want %q", frame, want)
		}
	case <-time.After(testWait):
		t.Fatalf("server never got %q", want)
	}
}

// waitIncomingClosed drains Incoming until the socket teardown closes it.
func waitIncomingClosed(t *testing.T, c *Connection) {
	t.Helper()
	deadline := time.After(testWait)
	for {
		select {
		case _, ok := <-c.socket.Incoming():
			if !ok {
				return
			}
		case <-deadline:
			t.Fatal("socket Incoming never closed after the connection ended")
		}
	}
}

func TestConnectionStartsWithFirstPlayer(t *testing.T) {
	c, _, _ := testServer(t)
	if c.Name() != "Test Server" || c.HDID() != "test-hdid" || c.address == "" {
		t.Errorf("config = (%q, %q, %q)", c.address, c.Name(), c.HDID())
	}
	if st := c.Status(); st.Phase != Live {
		t.Errorf("status = %+v, want Live", st)
	}
	players := c.Players()
	if len(players) != 1 || players[0].ID != FirstPlayerID || players[0].Number != protocol.NoPlayer {
		t.Fatalf("players = %+v, want one first player with unknown number", players)
	}
}

func TestIDPacketNamesFirstPlayer(t *testing.T) {
	c, send, _ := testServer(t)
	var seen []seenPacket
	send <- "ID#3#akashi#x#%"
	pumpUntil(t, c, &seen, "ID delivered", func() bool { return len(seen) > 0 })
	if len(seen[0].to) != 1 || seen[0].to[0] != FirstPlayerID {
		t.Errorf("ID recipients = %v, want [0]", seen[0].to)
	}
	if p, _ := c.Player(FirstPlayerID); p.Number != 3 {
		t.Errorf("first player number = %d, want 3", p.Number)
	}
}

func TestMalformedIDLeavesNumberUnknown(t *testing.T) {
	for _, field := range []string{"bad", "-2", ""} {
		c := &Connection{players: []Player{{Number: protocol.NoPlayer, ID: FirstPlayerID}}}
		c.handleID(protocol.NewPacket("ID", field))
		if c.players[0].Number != protocol.NoPlayer {
			t.Fatalf("ID %q changed the number to %d", field, c.players[0].Number)
		}
	}
}

func TestAddPlayerAdmitsInOrderAndMarksSend(t *testing.T) {
	c, send, got := testServer(t)
	var seen []seenPacket
	send <- "ID#3#%"
	pumpUntil(t, c, &seen, "ID", func() bool { return len(seen) > 0 })

	if err := c.AddPlayer(FirstPlayerID); err != nil {
		t.Fatal(err)
	}
	expectFrame(t, got, "AP#%")
	send <- "@3#AP#4#%"
	pumpUntil(t, c, &seen, "first AP", func() bool { return len(c.Players()) == 2 })
	if pl, ok := c.Player(1); !ok || pl.Number != 4 {
		t.Fatalf("added player = %+v ok=%v", pl, ok)
	}
	if admitted := c.DrainAdmitted(); len(admitted) != 1 || admitted[0] != (Player{Number: 4, ID: 1}) {
		t.Fatalf("DrainAdmitted = %+v", admitted)
	}
	if c.DrainAdmitted() != nil {
		t.Error("DrainAdmitted must clear the queue")
	}

	if err := c.AddPlayer(1); err != nil {
		t.Fatal(err)
	}
	expectFrame(t, got, "@4#AP#%")
	send <- "@4#AP#5#%"
	pumpUntil(t, c, &seen, "second AP", func() bool { return len(c.Players()) == 3 })
	admitted := c.DrainAdmitted()
	if len(admitted) != 1 || admitted[0] != (Player{Number: 5, ID: 2}) {
		t.Fatalf("second admitted = %+v", admitted)
	}

	if err := c.Send(FirstPlayerID, protocol.NewPacket("CT", "name", "hi")); err != nil {
		t.Fatal(err)
	}
	expectFrame(t, got, "CT#name#hi#%")
	if err := c.Send(1, protocol.NewPacket("CT", "name", "hi")); err != nil {
		t.Fatal(err)
	}
	expectFrame(t, got, "@4#CT#name#hi#%")
	if err := c.Send(2, protocol.NewPacket("CT", "name", "hi")); err != nil {
		t.Fatal(err)
	}
	expectFrame(t, got, "@5#CT#name#hi#%")
	if err := c.Send(NoPlayerID, protocol.NewPacket("CT", "name", "hi")); err == nil {
		t.Error("Send for an unknown player must fail")
	}
}

func TestUnaskedAPIsIgnored(t *testing.T) {
	c, send, _ := testServer(t)
	var seen []seenPacket
	send <- "AP#4#%"
	send <- "PR#1#%"
	waitQueued(t, c, 2)
	pumpOnce(c, &seen, DrainAll)
	if len(seen) != 1 || seen[0].p.Header != "PR" {
		t.Errorf("unasked AP reached fn: %+v", seen)
	}
	if len(c.Players()) != 1 || c.DrainAdmitted() != nil || c.DrainRefusals() != nil {
		t.Errorf("unasked AP changed state: players=%+v admitted=%+v refusals=%+v",
			c.Players(), c.DrainAdmitted(), c.DrainRefusals())
	}
	if err := c.AddPlayer(FirstPlayerID); err != nil {
		t.Fatal(err)
	}
	if len(c.pendingAP) != 1 {
		t.Errorf("pending AP = %d, want 1 (unasked answer must not consume it)", len(c.pendingAP))
	}
}

func TestRefusedAPReportsReasonAndAllowsRetry(t *testing.T) {
	c, send, got := testServer(t)
	var seen []seenPacket
	if err := c.AddPlayer(FirstPlayerID); err != nil {
		t.Fatal(err)
	}
	expectFrame(t, got, "AP#%")
	send <- "AP#-1#The server is full.#%"
	pumpUntil(t, c, &seen, "refusal", func() bool {
		pumpOnce(c, &seen, DrainAll)
		return len(c.refusals) > 0
	})
	refusals := c.DrainRefusals()
	if len(refusals) != 1 || refusals[0].To != FirstPlayerID || refusals[0].Text != "The server is full." {
		t.Fatalf("refusals = %+v", refusals)
	}
	if len(c.Players()) != 1 {
		t.Errorf("players = %+v, want only the first", c.Players())
	}
	if err := c.AddPlayer(FirstPlayerID); err != nil {
		t.Fatalf("a refused request must leave the queue ready for another: %v", err)
	}
	expectFrame(t, got, "AP#%")
	send <- "AP#4#%"
	pumpUntil(t, c, &seen, "retry admitted", func() bool {
		pumpOnce(c, &seen, DrainAll)
		return len(c.players) == 2
	})
	if admitted := c.DrainAdmitted(); len(admitted) != 1 || admitted[0] != (Player{Number: 4, ID: 1}) {
		t.Errorf("retry admitted = %+v", admitted)
	}
}

func TestAPDuplicateNumberAndMalformedAreRefused(t *testing.T) {
	c, send, got := testServer(t)
	var seen []seenPacket
	send <- "ID#3#%"
	pumpUntil(t, c, &seen, "ID", func() bool {
		pumpOnce(c, &seen, DrainAll)
		return len(c.players) > 0 && c.players[0].Number == 3
	})
	if err := c.AddPlayer(FirstPlayerID); err != nil {
		t.Fatal(err)
	}
	expectFrame(t, got, "AP#%")
	send <- "AP#3#duplicate#%"
	pumpUntil(t, c, &seen, "duplicate refusal", func() bool {
		pumpOnce(c, &seen, DrainAll)
		return len(c.refusals) > 0
	})
	if r := c.DrainRefusals(); len(r) != 1 || r[0].Text != "duplicate" {
		t.Fatalf("duplicate refusal = %+v", r)
	}
	if len(c.Players()) != 1 {
		t.Errorf("duplicate number admitted: %+v", c.Players())
	}

	if err := c.AddPlayer(FirstPlayerID); err != nil {
		t.Fatal(err)
	}
	expectFrame(t, got, "AP#%")
	send <- "AP#abc#bad number#%"
	pumpUntil(t, c, &seen, "malformed refusal", func() bool {
		pumpOnce(c, &seen, DrainAll)
		return len(c.refusals) > 0
	})
	if r := c.DrainRefusals(); len(r) != 1 || r[0].Text != "bad number" {
		t.Fatalf("malformed refusal = %+v", r)
	}
	if len(c.Players()) != 1 || len(c.DrainAdmitted()) != 0 {
		t.Errorf("malformed AP admitted a player: %+v", c.Players())
	}
}

func TestAPCapRefusesMorePlayers(t *testing.T) {
	c, send, got := testServer(t)
	var seen []seenPacket
	send <- "ID#1#%"
	pumpUntil(t, c, &seen, "ID", func() bool {
		pumpOnce(c, &seen, DrainAll)
		return len(c.players) > 0 && c.players[0].Number == 1
	})
	for i := 1; i < maxPlayersPerConn; i++ {
		if err := c.AddPlayer(FirstPlayerID); err != nil {
			t.Fatalf("AddPlayer %d: %v", i, err)
		}
		expectFrame(t, got, "AP#%")
		send <- "@1#AP#" + strconv.Itoa(i+1) + "#%"
		want := i + 1
		pumpUntil(t, c, &seen, "AP admit", func() bool {
			pumpOnce(c, &seen, DrainAll)
			return len(c.players) == want
		})
		c.DrainAdmitted()
	}
	if len(c.players) != maxPlayersPerConn {
		t.Fatalf("players = %d, want cap %d", len(c.players), maxPlayersPerConn)
	}
	if err := c.AddPlayer(FirstPlayerID); err != ErrTooManyPlayers {
		t.Errorf("AddPlayer at cap = %v, want ErrTooManyPlayers", err)
	}
}

func TestRemoveAddedPlayerSendsRPAndFirstCloseEndsAll(t *testing.T) {
	c, send, got := testServer(t)
	var seen []seenPacket
	send <- "ID#3#%"
	pumpUntil(t, c, &seen, "ID", func() bool {
		pumpOnce(c, &seen, DrainAll)
		return len(c.players) > 0 && c.players[0].Number == 3
	})
	if err := c.AddPlayer(FirstPlayerID); err != nil {
		t.Fatal(err)
	}
	expectFrame(t, got, "AP#%")
	send <- "@3#AP#4#%"
	pumpUntil(t, c, &seen, "AP", func() bool {
		pumpOnce(c, &seen, DrainAll)
		return len(c.players) == 2
	})
	c.DrainAdmitted()

	if err := c.RemovePlayer(1); err != nil {
		t.Fatal(err)
	}
	expectFrame(t, got, "@4#RP#%")
	if len(c.Players()) != 1 {
		t.Errorf("players after remove = %+v, want first only", c.Players())
	}
	// Removing an added player leaves the shared connection alive: its socket and Incoming stay open for the first
	// player.
	if st := c.Status(); st.Phase != Live {
		t.Errorf("removing an added player ended the shared connection: %+v", st)
	}
	select {
	case _, ok := <-c.socket.Incoming():
		if !ok {
			t.Error("removing an added player closed the shared socket")
		}
	default:
	}
	if err := c.Send(FirstPlayerID, protocol.NewPacket("CT", "a", "still here")); err != nil {
		t.Errorf("first player cannot send after an added player left: %v", err)
	}
	expectFrame(t, got, "CT#a#still here#%")
	if err := c.Send(1, protocol.NewPacket("CT", "a", "b")); err == nil {
		t.Error("removed player must not send")
	}
	if err := c.RemovePlayer(1); err != ErrUnknownPlayer {
		t.Errorf("second remove = %v, want ErrUnknownPlayer", err)
	}
	if err := c.RemovePlayer(NoPlayerID); err != ErrUnknownPlayer {
		t.Errorf("unknown remove = %v, want ErrUnknownPlayer", err)
	}
	if err := c.AddPlayer(NoPlayerID); err != ErrUnknownPlayer {
		t.Errorf("unknown AddPlayer from = %v, want ErrUnknownPlayer", err)
	}

	c.Close()
	if st := c.Status(); st.Phase != Ended || st.Reason != Closed || st.Text != ErrFirstPlayerLeft.Error() {
		t.Errorf("Close status = %+v", st)
	}
	if err := c.Send(FirstPlayerID, protocol.NewPacket("CT", "a", "b")); err == nil {
		t.Error("sending after Close must fail")
	}
	if err := c.AddPlayer(FirstPlayerID); err != ErrConnectionEnded {
		t.Errorf("AddPlayer after Close = %v, want ErrConnectionEnded", err)
	}
}

func TestRemoveFirstPlayerClosesConnection(t *testing.T) {
	c, _, _ := testServer(t)
	if err := c.RemovePlayer(FirstPlayerID); err != nil {
		t.Fatal(err)
	}
	if st := c.Status(); st.Phase != Ended || st.Reason != Closed {
		t.Errorf("status = %+v, want Ended/Closed", st)
	}
	waitIncomingClosed(t, c)
}

func TestKickAndBanEndEveryPlayer(t *testing.T) {
	c, send, got := testServer(t)
	var seen []seenPacket
	send <- "ID#3#%"
	pumpUntil(t, c, &seen, "ID", func() bool {
		pumpOnce(c, &seen, DrainAll)
		return len(c.players) > 0 && c.players[0].Number == 3
	})
	if err := c.AddPlayer(FirstPlayerID); err != nil {
		t.Fatal(err)
	}
	expectFrame(t, got, "AP#%")
	send <- "@3#AP#4#%"
	pumpUntil(t, c, &seen, "AP", func() bool {
		pumpOnce(c, &seen, DrainAll)
		return len(c.players) == 2
	})
	c.DrainAdmitted()
	seen = seen[:0]

	send <- "KK#rude#%"
	pumpUntil(t, c, &seen, "KK", func() bool { return len(seen) > 0 })
	st := c.Status()
	if st.Phase != Ended || st.Reason != Kicked || st.Text != "Kicked: rude" {
		t.Fatalf("KK status = %+v", st)
	}
	if ShouldAutoReconnect(st.Reason) {
		t.Error("a kick must never auto-reconnect")
	}
	if len(seen) != 1 || seen[0].p.Header != "KK" || len(seen[0].to) != 2 {
		t.Errorf("KK callback = %+v, want one packet for both players", seen)
	}
	// The kick must tear the socket down, not leave the transport goroutines alive behind an Ended status.
	waitIncomingClosed(t, c)

	c.Close()
	if st := c.Status(); st.Reason != Kicked {
		t.Errorf("Close overwrote kick reason: %+v", st)
	}

	for _, tc := range []struct{ header, reason, want string }{
		{"KB", "bad", "Banned: bad"},
		{"BD", "bye", "Banned: bye"},
	} {
		c2, send2, _ := testServer(t)
		var s2 []seenPacket
		send2 <- tc.header + "#" + tc.reason + "#%"
		pumpUntil(t, c2, &s2, tc.header, func() bool { return len(s2) > 0 })
		if st := c2.Status(); st.Phase != Ended || st.Reason != Banned || st.Text != tc.want {
			t.Errorf("%s status = %+v", tc.header, st)
		}
		if ShouldAutoReconnect(c2.Status().Reason) {
			t.Errorf("%s must never auto-reconnect", tc.header)
		}
		waitIncomingClosed(t, c2)
	}
}

func TestAuthAndMuteState(t *testing.T) {
	c, send, _ := testServer(t)
	var seen []seenPacket
	send <- "AUTH#1#%"
	pumpUntil(t, c, &seen, "AUTH", func() bool {
		pumpOnce(c, &seen, DrainAll)
		return len(seen) > 0
	})
	if !c.LoggedIn() || c.Rights() != 1 {
		t.Errorf("AUTH#1: loggedIn=%v rights=%d", c.LoggedIn(), c.Rights())
	}
	c.handleAuth(protocol.NewPacket("AUTH", "2"))
	if !c.LoggedIn() || c.Rights() != 2 {
		t.Errorf("AUTH#2: loggedIn=%v rights=%d", c.LoggedIn(), c.Rights())
	}
	send <- "AUTH#0#%"
	pumpUntil(t, c, &seen, "AUTH fail", func() bool {
		pumpOnce(c, &seen, DrainAll)
		return len(seen) > 1
	})
	if c.LoggedIn() || c.Rights() != 0 {
		t.Errorf("AUTH#0: loggedIn=%v rights=%d", c.LoggedIn(), c.Rights())
	}
	c.handleAuth(protocol.NewPacket("AUTH", "x"))
	if c.LoggedIn() || c.Rights() != 0 {
		t.Errorf("malformed AUTH changed state: loggedIn=%v rights=%d", c.LoggedIn(), c.Rights())
	}

	send <- "MU#-1#%"
	pumpUntil(t, c, &seen, "MU", func() bool {
		pumpOnce(c, &seen, DrainAll)
		return c.Muted()
	})
	if !c.Muted() {
		t.Error("MU#-1 must mute the connection")
	}
	send <- "MU#5#%"
	send <- "PR#1#%"
	waitQueued(t, c, 2)
	pumpOnce(c, &seen, DrainAll)
	if !c.Muted() {
		t.Error("MU for one character must not change the connection mute state")
	}
	send <- "UM#-1#%"
	pumpUntil(t, c, &seen, "UM", func() bool {
		pumpOnce(c, &seen, DrainAll)
		return !c.Muted()
	})
	if c.Muted() {
		t.Error("UM#-1 must unmute the connection")
	}
}

func TestUnknownMarkIsDropped(t *testing.T) {
	c, send, _ := testServer(t)
	var seen []seenPacket
	send <- "ID#3#%"
	pumpUntil(t, c, &seen, "ID", func() bool {
		pumpOnce(c, &seen, DrainAll)
		return len(c.players) > 0 && c.players[0].Number == 3
	})
	seen = seen[:0]
	send <- "@9#CT#a#nobody#0#%"
	send <- "@3#CT#a#me#0#%"
	pumpUntil(t, c, &seen, "marked packet", func() bool { return len(seen) > 0 })
	if len(seen) != 1 || seen[0].p.Field(1) != "me" || len(seen[0].to) != 1 || seen[0].to[0] != FirstPlayerID {
		t.Errorf("seen = %+v, want only the marked packet for the first player", seen)
	}
}

func TestNextUntilHonoursBudget(t *testing.T) {
	c, send, _ := testServer(t)
	const packets = 5
	const budget = 2
	for i := 0; i < packets; i++ {
		send <- "PR#" + strconv.Itoa(i) + "#0#%"
	}
	var seen []seenPacket
	for deadline := time.Now().Add(testWait); len(seen) < packets; time.Sleep(2 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("only %d of %d packets drained", len(seen), packets)
		}
		if got := pumpOnce(c, &seen, budget); got > budget {
			t.Fatalf("NextUntil(%d) delivered %d packets", budget, got)
		}
	}
	if len(seen) != packets {
		t.Errorf("drained %d packets, want %d", len(seen), packets)
	}

	c2, send2, _ := testServer(t)
	send2 <- "PR#1#0#%"
	waitQueued(t, c2, 1)
	var one []seenPacket
	if got := pumpOnce(c2, &one, 1); got != 1 {
		t.Errorf("NextUntil(1) delivered %d packets, want 1", got)
	}
	send2 <- "PR#2#0#%"
	waitQueued(t, c2, 1)
	one = one[:0]
	if got := pumpOnce(c2, &one, DrainAll); got != 1 {
		t.Errorf("NextUntil(DrainAll) delivered %d packets, want 1", got)
	}
}

func TestServerDropEndsDropped(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		_ = ws.CloseNow()
	}))
	defer srv.Close()
	c, err := Dial(context.Background(), netproxy.Direct(), Config{Address: wsURL(srv), Name: "Drop", HDID: "h"})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	var seen []seenPacket
	pumpUntil(t, c, &seen, "drop", func() bool {
		pumpOnce(c, &seen, DrainAll)
		return c.Status().Phase == Ended
	})
	st := c.Status()
	if st.Reason != Dropped || st.Text == "" {
		t.Fatalf("status = %+v, want Ended Dropped with text", st)
	}
	if !ShouldAutoReconnect(st.Reason) {
		t.Error("a transport drop must be eligible for auto-reconnect")
	}
	// NextUntil on an ended connection must do nothing further.
	pumpOnce(c, &seen, DrainAll)
}
