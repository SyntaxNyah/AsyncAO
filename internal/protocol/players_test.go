package protocol

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/SyntaxNyah/AsyncAO/internal/netproxy"
)

const playersTestWait = 5 * time.Second

// playersServer hands the test both directions of one connection: what it writes to send reaches the client as frames,
// and got carries every frame the client sent.
func playersServer(t *testing.T) (conn *Conn, send chan<- string, got <-chan string) {
	t.Helper()
	const frames = 16
	out, in := make(chan string, frames), make(chan string, frames)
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
	conn, err := Dial(context.Background(), netproxy.Direct(), wsURL(srv))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(conn.Close)
	return conn, out, in
}

func nextPacket(t *testing.T, c *Conn) Packet {
	t.Helper()
	select {
	case p, ok := <-c.Incoming():
		if !ok {
			t.Fatalf("Incoming closed: %v", c.Err())
		}
		return p
	case <-time.After(playersTestWait):
		t.Fatal("no packet arrived")
	}
	return Packet{}
}

func expectFrame(t *testing.T, got <-chan string, want string) {
	t.Helper()
	select {
	case frame := <-got:
		if frame != want {
			t.Fatalf("the server got %q, want %q", frame, want)
		}
	case <-time.After(playersTestWait):
		t.Fatalf("the server never got %q", want)
	}
}

// addPlayer runs the exchange that adds player 5 to a connection whose first player is 3.
func addPlayer(t *testing.T, first *Conn, send chan<- string, got <-chan string) *Conn {
	t.Helper()
	send <- "ID#3#akashi#x#%"
	nextPacket(t, first)
	if err := first.AddPlayer(); err != nil {
		t.Fatal(err)
	}
	expectFrame(t, got, "AP#%")
	// The new player's packets follow at once; none may be lost before anybody takes the player.
	send <- "@3#AP#5#%"
	send <- "@5#HP#1#7#%"
	added := nextPacket(t, first).AddedPlayer()
	if added == nil {
		t.Fatal("the answer carries no player")
	}
	if p := nextPacket(t, added); p.Header != "HP" || p.Field(1) != "7" {
		t.Fatalf("first packet of the new player = %+v", p)
	}
	return added
}

func TestEachPlayerGetsItsOwnPackets(t *testing.T) {
	first, send, got := playersServer(t)
	added := addPlayer(t, first, send, got)

	send <- "@3#CT#a#for three#0#%"
	send <- "@5#CT#a#for five#0#%"
	send <- "@9#CT#a#for nobody here#0#%"
	send <- "PR#7#0#%"
	if p := nextPacket(t, first); p.Field(1) != "for three" {
		t.Errorf("first player got %+v", p)
	}
	if p := nextPacket(t, added); p.Field(1) != "for five" {
		t.Errorf("added player got %+v", p)
	}
	for _, c := range []*Conn{first, added} {
		if p := nextPacket(t, c); p.Header != "PR" {
			t.Errorf("an unmarked packet is for everybody, got %+v", p)
		}
	}

	if err := added.Send(NewPacket("CT", "name", "hi")); err != nil {
		t.Fatal(err)
	}
	expectFrame(t, got, "@5#CT#name#hi#%")
	if err := first.Send(NewPacket("CT", "name", "hi")); err != nil {
		t.Fatal(err)
	}
	expectFrame(t, got, "CT#name#hi#%")
}

func TestAnAddedPlayerLeavesAlone(t *testing.T) {
	first, send, got := playersServer(t)
	added := addPlayer(t, first, send, got)
	added.Close()
	expectFrame(t, got, "@5#RP#%")
	if err := added.Send(NewPacket("CT", "name", "hi")); err == nil {
		t.Error("a player that left must not send")
	}
	send <- "@5#HP#1#2#%"
	send <- "CT#a#still here#0#%"
	if p := nextPacket(t, first); p.Field(1) != "still here" {
		t.Errorf("first player got %+v", p)
	}
	if err := added.Err(); err != nil {
		t.Errorf("leaving on purpose is no error: %v", err)
	}
}

func TestTheFirstPlayerTakesTheOthersAlong(t *testing.T) {
	first, send, got := playersServer(t)
	added := addPlayer(t, first, send, got)
	first.Close()
	select {
	case _, ok := <-added.Incoming():
		if ok {
			t.Fatal("expected the end of Incoming")
		}
	case <-time.After(playersTestWait):
		t.Fatal("the added player never heard of it")
	}
	if added.Err() != ErrFirstPlayerLeft {
		t.Errorf("Err = %v", added.Err())
	}
}

func TestRefusedAndUnaskedPlayers(t *testing.T) {
	first, send, got := playersServer(t)
	send <- "AP#4#%"
	if p := nextPacket(t, first); p.AddedPlayer() != nil {
		t.Error("a player nobody asked for must not be set up")
	}
	if err := first.AddPlayer(); err != nil {
		t.Fatal(err)
	}
	expectFrame(t, got, "AP#%")
	send <- "AP#-1#The server is full.#%"
	if p := nextPacket(t, first); p.AddedPlayer() != nil || p.Field(1) != "The server is full." {
		t.Errorf("refusal = %+v", p)
	}
}
