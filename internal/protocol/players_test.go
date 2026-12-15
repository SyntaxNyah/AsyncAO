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

// TestOneIncomingQueueCarriesEveryPacket stamps each frame's player mark and shared sequence number on the single
// socket queue, preserving arrival order for marked and unmarked packets alike.
func TestOneIncomingQueueCarriesEveryPacket(t *testing.T) {
	conn, send, _ := playersServer(t)

	send <- "ID#3#akashi#x#%"
	send <- "@5#HP#1#7#%"
	send <- "PR#7#0#%"

	id := nextPacket(t, conn)
	if id.Header != "ID" || id.Player != NoPlayer || id.Seq == 0 {
		t.Fatalf("unmarked ID = %+v", id)
	}
	hp := nextPacket(t, conn)
	if hp.Header != "HP" || hp.Player != 5 || hp.Field(1) != "7" {
		t.Errorf("marked HP = %+v, want Player 5", hp)
	}
	pr := nextPacket(t, conn)
	if pr.Header != "PR" || pr.Player != NoPlayer {
		t.Errorf("unmarked PR = %+v, want NoPlayer", pr)
	}
	if id.Seq >= hp.Seq || hp.Seq >= pr.Seq {
		t.Errorf("Seq values (%d, %d, %d) must strictly increase on one socket", id.Seq, hp.Seq, pr.Seq)
	}
}

// TestSecondSocketHasItsOwnSeq pins that Seq is per socket, not a package-global counter.
func TestSecondSocketHasItsOwnSeq(t *testing.T) {
	connA, sendA, _ := playersServer(t)
	connB, sendB, _ := playersServer(t)
	sendA <- "ID#1#a#x#%"
	sendB <- "ID#2#b#x#%"
	nextPacket(t, connA)
	if p := nextPacket(t, connB); p.Seq != 1 {
		t.Errorf("second socket's first Seq = %d, want 1", p.Seq)
	}
}

// TestSendAsMarksOutgoing pins that Send writes unmarked and SendAs prepends the server player number, while a
// negative mark stays unmarked.
func TestSendAsMarksOutgoing(t *testing.T) {
	conn, _, got := playersServer(t)

	if err := conn.SendAs(5, NewPacket("CT", "name", "hi")); err != nil {
		t.Fatal(err)
	}
	expectFrame(t, got, "@5#CT#name#hi#%")
	if err := conn.Send(NewPacket("CT", "name", "hi")); err != nil {
		t.Fatal(err)
	}
	expectFrame(t, got, "CT#name#hi#%")
	if err := conn.SendAs(NoPlayer, NewPacket("CT", "name", "hi")); err != nil {
		t.Fatal(err)
	}
	expectFrame(t, got, "CT#name#hi#%")
}

// TestIncomingClosesOnClose pins the single queue's close signal after a deliberate Close.
func TestIncomingClosesOnClose(t *testing.T) {
	conn, send, _ := playersServer(t)
	send <- "ID#3#akashi#x#%"
	nextPacket(t, conn)
	conn.Close()
	select {
	case _, ok := <-conn.Incoming():
		if ok {
			t.Fatal("Incoming must be closed after the client closes the socket")
		}
	case <-time.After(playersTestWait):
		t.Fatal("Incoming never closed")
	}
}
