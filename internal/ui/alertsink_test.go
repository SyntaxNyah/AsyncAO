package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/connection"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/netproxy"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/tabs"
)

// a callword alert names the server and the tab's character.
func TestCallwordAlertNamesServerAndCharacter(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.d.Audio = &render.Audio{} // disabled device
	a.Alert(tabs.AlertCallword, "CourtServer", "Phoenix", "objection")
	if !strings.Contains(a.toast.Line(time.Now()), "CourtServer") || !strings.Contains(a.toast.Line(time.Now()), "Phoenix") {
		t.Errorf("callword alert does not name the server and character: %q", a.toast.Line(time.Now()))
	}
	a.Alert(tabs.AlertMention, "CourtServer", "Edgeworth", "Maya")
	if !strings.Contains(a.toast.Line(time.Now()), "CourtServer") || !strings.Contains(a.toast.Line(time.Now()), "Edgeworth") {
		t.Errorf("mention alert does not name the server and character: %q", a.toast.Line(time.Now()))
	}
}

// a mod call on a connection with no active tab still plays its alert sound and window flash.
func TestBackgroundOnlyModcallFlashesAndAlerts(t *testing.T) {
	url := wsTestServer(t)
	conn, err := connection.Dial(t.Context(), netproxy.Direct(), connection.Config{Address: url, Name: "Shared", HDID: "h"})
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	t.Cleanup(conn.Close)
	a := newTestApp(t, fullTestApp, nil)
	a.d.Audio = &render.Audio{}
	bg := &courtTab{state: &sessionState{serverName: "Shared", serverKey: url, conn: conn,
		sess: courtroom.NewOfflineSession("Phoenix")}}
	a.tabs = []*courtTab{bg}
	a.activeTab = -1

	flashes := countFlashes(a)
	a.handleConnectionPacket(conn, protocol.NewPacket("ZZ", "[101] Maya called a mod"), []connection.PlayerID{0})

	if *flashes != 1 {
		t.Errorf("background-only modcall flash count = %d, want 1", *flashes)
	}
}
