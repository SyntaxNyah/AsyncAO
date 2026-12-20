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

// TestPinnedPaneDeathSurfacesWarning pins the pinned-pane recovery: when the PINNED
// float pane's server dies in the background, the pane vanishes (clearSplit) but its
// death must be ANNOUNCED — the server name + close reason on the warn line — so a
// torn-out server's disappearance is never silent. The parked-death latch behavior
// (tab marked dead, reason latched, no modal over the active tab) is unchanged.
func TestPinnedPaneDeathSurfacesWarning(t *testing.T) {
	// A minimal AO server that accepts the websocket then immediately closes it, so
	// the parked tab's Incoming() channel closes and dispatchBackgroundConnections hits its
	// dead (!ok) branch — the socket-close death, not a kick.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		_ = ws.Close(websocket.StatusNormalClosure, "server going away")
	}))
	defer srv.Close()

	conn, err := connection.Dial(context.Background(), netproxy.Direct(), connection.Config{
		Address: "ws" + strings.TrimPrefix(srv.URL, "http"), Name: "PinnedServer", HDID: "test-hdid",
	})
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	defer conn.Close()

	a := newTestApp(t, fullTestApp, nil)
	// A background tab pinned as the float pane, on the live-then-closing conn.
	pinned := &courtTab{state: &sessionState{
		serverName: "PinnedServer",
		serverKey:  "ws://pinned",
		conn:       conn,
		sess:       courtroom.NewSession(func(protocol.Packet) error { return nil }, ""),
	}}
	a.tabs = []*courtTab{pinned, {state: a.activeState()}}
	a.activeTab = 1 // the user is looking at a DIFFERENT tab
	a.splitTab = pinned

	// Drain until the closed socket is observed and the tab dies. The first passes
	// may see an empty queue before the close frame arrives.
	deadline := time.Now().Add(5 * time.Second)
	for !pinned.dead && time.Now().Before(deadline) {
		a.dispatchBackgroundConnections()
		time.Sleep(2 * time.Millisecond)
	}

	if !pinned.dead {
		t.Fatal("the pinned tab's closed socket should have marked it dead")
	}
	if pinned.deadReason == "" {
		t.Error("the death reason must latch on the tab (existing parked-death behavior)")
	}
	if a.splitTab != nil {
		t.Error("the pinned pane must be cleared when its server dies (existing behavior)")
	}
	if a.tabLayerOpen(disconnectDialogLayerID) {
		t.Error("a parked pinned-tab death must NOT pop a modal over the active tab (unchanged)")
	}
	// The vanished pane's death is announced with the server name.
	if !strings.Contains(a.toast.Line(time.Now()), "PinnedServer") {
		t.Errorf("the pinned-pane death must surface a warning naming the server, got toast=%q", a.toast.Line(time.Now()))
	}
}
