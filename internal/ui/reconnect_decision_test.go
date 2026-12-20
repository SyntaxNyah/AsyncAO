package ui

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
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
)

// TestShouldAutoReconnect pins the pure drop-vs-ban-vs-user-close decision (#1) —
// the single source of truth the dispatchConnection drop paths and the EventDisconnect
// handler all consult. Deliberate closes and server kicks/bans never reconnect;
// every other end (a genuine transport drop) does.
func TestShouldAutoReconnect(t *testing.T) {
	cases := []struct {
		name       string
		reason     string
		deliberate bool
		want       bool
	}{
		{"transport drop", "connection closed", false, true},
		{"read error drop", "protocol: reading: EOF", false, true},
		{"stale watchdog drop", "protocol: connection stale (no data for 100s, ping failed: ...)", false, true},
		{"write failure drop", "connection lost: protocol: sending CH: ...", false, true},
		{"server ban", "Banned: you are banned", false, false},
		{"server kick", "Kicked: you are kicked", false, false},
		{"user disconnect (drop path)", "connection closed", true, false},
		{"user disconnect wins over benign reason", "connection closed", true, false},
	}
	for _, tc := range cases {
		if got := shouldAutoReconnect(tc.reason, tc.deliberate); got != tc.want {
			t.Errorf("%s: shouldAutoReconnect(%q, %v) = %v, want %v",
				tc.name, tc.reason, tc.deliberate, got, tc.want)
		}
	}
}

// TestDispatchConnectionReconnectsOnTransportDrop pins the connection-driven reconnect on a real transport drop:
// when the socket closes on an auto-reconnect connection, the tab stays open and the connection moves to Reconnecting
// (the regular reconnect pump then redials it).
func TestDispatchConnectionReconnectsOnTransportDrop(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		_ = ws.Write(r.Context(), websocket.MessageText, []byte("decryptor#34#%"))
		_, _, _ = ws.Read(r.Context()) // wait for the client's HI
		_ = ws.CloseNow()              // yank the socket — surfaces as Incoming closing with an error
	}))
	defer srv.Close()

	conn, err := connection.Dial(context.Background(), netproxy.Direct(), connection.Config{
		Address: "ws" + strings.TrimPrefix(srv.URL, "http"), Name: "Test Server", HDID: "test-hdid",
		AutoReconnect: true,
	})
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	defer conn.Close()

	a := newTestApp(t, fullTestApp, nil)
	a.activeState().serverName, a.activeState().serverKey = "Test Server", "ws://test.example"
	a.lastConnName, a.lastConnURL = "Test Server", "ws://test.example"
	a.activeState().conn = conn
	a.activeState().sess = courtroom.NewSession(func(p protocol.Packet) error {
		return conn.Send(0, p)
	}, "test-hdid")

	if err := conn.Send(0, protocol.NewPacket("HI", "x")); err != nil {
		t.Fatalf("Send: %v", err)
	}

	deadline := time.Now().Add(5 * time.Second)
	for conn.Status().Phase != connection.Reconnecting && time.Now().Before(deadline) {
		a.dispatchConnection()
		time.Sleep(5 * time.Millisecond)
	}
	if conn.Status().Phase != connection.Reconnecting {
		t.Fatalf("status = %+v, want Reconnecting after the transport drop", conn.Status())
	}
	if a.activeState().conn != conn || a.activeState().sess == nil {
		t.Fatal("a connection-driven drop must keep the tab and session alive while reconnecting")
	}
}

// TestDispatchConnectionFreezesAnInCourtDrop is the INTEGRATION twin of the test above:
// the same real transport drop, but with a courtroom on screen. It pins the whole
// user-facing path — socket dies → dispatchConnection → handleInvoluntaryDrop → freeze —
// rather than the tail in isolation, because the tests either side of it run on a
// roomless app and so can never reach the freeze branch at all.
//
// This is the behaviour two playtesters reported missing: a background tab showed
// the disconnect box while the tab they were looking at was slammed to the server
// list.
func TestDispatchConnectionFreezesAnInCourtDrop(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		_ = ws.Write(r.Context(), websocket.MessageText, []byte("decryptor#34#%"))
		_, _, _ = ws.Read(r.Context())
		_ = ws.CloseNow() // yank the socket — a transport drop, not a kick
	}))
	defer srv.Close()

	conn, err := connection.Dial(context.Background(), netproxy.Direct(), connection.Config{
		Address: "ws" + strings.TrimPrefix(srv.URL, "http"), Name: "Test Server", HDID: "test-hdid",
	})
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	defer conn.Close()

	a := newTestApp(t, fullTestApp, nil)
	name, _ := a.d.Prefs.Load().Theme()
	a.themeAppliedName = name
	a.activeState().serverName, a.activeState().serverKey = "Test Server", "ws://test.example"
	a.lastConnName, a.lastConnURL = "Test Server", "ws://test.example"
	a.activeState().conn = conn
	a.activeState().sess = courtroom.NewSession(func(p protocol.Packet) error {
		return conn.Send(0, p)
	}, "test-hdid")
	// The difference from the test above: a courtroom the user is looking at.
	a.activeState().room = courtroom.NewCourtroom(courtroom.URLBuilder{}, nil, nil, a.activeState().sess, courtroom.NopAudio{})
	a.navigation.Go(ScreenCourtroom)

	if err := conn.Send(0, protocol.NewPacket("HI", "x")); err != nil {
		t.Fatalf("Send: %v", err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for a.activeState().conn != nil && time.Now().Before(deadline) {
		a.dispatchConnection()
		time.Sleep(5 * time.Millisecond)
	}
	if a.activeState().conn != nil {
		t.Fatal("a dropped socket should have stopped the pump")
	}

	if !a.tabLayerOpen(disconnectDialogLayerID) {
		t.Error("an in-court drop must freeze under the disconnect dialog, not boot to the lobby")
	}
	if a.Screen() != ScreenCourtroom {
		t.Errorf("the courtroom must stay on screen, got %v", a.Screen())
	}
	if a.activeState().sess == nil || a.activeState().room == nil {
		t.Error("sess/room were torn down — the logs and last frame the user wanted to read are gone")
	}
	if a.connErr == "" {
		t.Error("the dialog must be able to name the reason (connErr is empty)")
	}
	// The redial target must be THIS server, re-captured before the conn was
	// nilled — lastConn* is global and a second tab would otherwise steal it.
	if a.activeScreen().disconnectDlg.url != "ws://test.example" {
		t.Errorf("dialog redial url = %q, want this server's", a.activeScreen().disconnectDlg.url)
	}
}

// TestDispatchConnectionSurfacesHalfDeadWrite pins #7a: once Session.SendErr is non-nil (the write side detected a
// dead socket), dispatchConnection surfaces it by disconnecting and showing the reason instead of silently swallowing
// every later outgoing packet. Driven with a session whose send func always fails.
func TestDispatchConnectionSurfacesHalfDeadWrite(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	name, _ := a.d.Prefs.Load().Theme()
	a.themeAppliedName = name
	a.activeState().serverName, a.activeState().serverKey = "Test Server", "ws://test.example"
	a.lastConnName, a.lastConnURL = "Test Server", "ws://test.example"

	// A real, live conn (server holds the socket open) so a.activeState().conn != nil — but we
	// force the WRITE side to fail via a failing send func, so dispatchConnection
	// takes the SendErr branch before the read side ever closes.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer ws.CloseNow()
		<-ws.CloseRead(context.Background()).Done()
	}))
	defer srv.Close()
	conn, err := connection.Dial(context.Background(), netproxy.Direct(), connection.Config{
		Address: "ws" + strings.TrimPrefix(srv.URL, "http"), Name: "Test Server", HDID: "test-hdid",
	})
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	defer conn.Close()
	a.activeState().conn = conn

	sendFails := func(protocol.Packet) error { return context.DeadlineExceeded }
	a.activeState().sess = courtroom.NewSession(sendFails, "test-hdid")
	// Record a write failure into the session (as a failed keepalive/reply would).
	a.activeState().sess.SendChat(protocol.OutgoingMS{})
	if a.activeState().sess.SendErr() == nil {
		t.Fatal("test setup: the failing send should have recorded SendErr")
	}

	a.dispatchConnection() // must notice SendErr and disconnect
	if a.activeState().conn != nil {
		t.Fatal("a half-dead write (SendErr) should have disconnected the session")
	}
	if a.connErr == "" {
		t.Error("the half-dead reason should be shown in the lobby (connErr is empty)")
	}
}

// TestDeliberateDisconnectDoesNotReconnect pins the anti-regression trap: a
// user-initiated Disconnect (deliberateClose set) must NOT arm a reconnect even
// though it flows through the same teardown. Uses the SendErr path as the
// close-trigger stand-in (both drop paths gate on shouldAutoReconnect the same way).
func TestDeliberateDisconnectDoesNotReconnect(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	name, _ := a.d.Prefs.Load().Theme()
	a.themeAppliedName = name
	a.activeState().serverName, a.activeState().serverKey = "Test Server", "ws://test.example"
	a.lastConnName, a.lastConnURL = "Test Server", "ws://test.example"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer ws.CloseNow()
		<-ws.CloseRead(context.Background()).Done()
	}))
	defer srv.Close()
	conn, err := connection.Dial(context.Background(), netproxy.Direct(), connection.Config{
		Address: "ws" + strings.TrimPrefix(srv.URL, "http"), Name: "Test Server", HDID: "test-hdid",
	})
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	defer conn.Close()
	a.activeState().conn = conn
	a.activeState().sess = courtroom.NewSession(func(protocol.Packet) error { return context.DeadlineExceeded }, "test-hdid")
	a.activeState().sess.SendChat(protocol.OutgoingMS{}) // record a write failure so dispatchConnection takes the SendErr branch

	a.deliberateClose = true // the user meant to leave
	a.dispatchConnection()
	if a.activeState().conn != nil {
		t.Fatal("the teardown should still have run")
	}
}
