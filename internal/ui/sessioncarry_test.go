package ui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/coder/websocket"

	"github.com/SyntaxNyah/AsyncAO/internal/tab"
)

// wsTestServer starts a minimal AO-shaped WebSocket server that accepts and
// then just holds the socket open (idle) until the test closes it. Good
// enough for a successful Dial — nothing here reads the courtroom-decryptor
// greeting, since these tests assert on connectWith's post-dial state, not
// on anything dispatchConnection would drain.
func wsTestServer(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer ws.CloseNow()
		// Drain until the client's close frame (or the request context) ends the
		// stream. Draining is what answers the client's graceful Close() handshake,
		// so a.activeState().conn.Close() in the full test App's cleanup returns at once instead of
		// waiting out the full close-handshake timeout (5s per dialled test).
		for {
			if _, _, err := ws.Read(r.Context()); err != nil {
				return
			}
		}
	}))
	t.Cleanup(srv.Close)
	return "ws" + strings.TrimPrefix(srv.URL, "http")
}

// seedCarryableLog stamps a's live session with distinctive, recognisable
// IC/OOC/area-log content so a test can tell "restored" from "started blank"
// at a glance.
func seedCarryableLog(a *App, tag string) {
	logs := a.logs()
	logs.SwitchAreaFrom("", "Basement")
	logs.AppendIC(tab.ICLine{Text: tag + "-area-line"})
	logs.SwitchAreaFrom("Basement", "")
	logs.AppendIC(tab.ICLine{Text: tag + "-ic-line", Color: 2})
	logs.MarkICRead()
	logs.AppendOOC(tab.OOCLine{Text: tag + "-ooc-line", Speaker: tag + "-mod"})
}

func logIsEmpty(a *App) bool {
	logs := a.logs()
	if len(logs.IC()) != 0 || len(logs.OOC()) != 0 {
		return false
	}
	logs.SwitchAreaFrom("", "Basement")
	empty := len(logs.IC()) == 0
	logs.SwitchAreaFrom("Basement", "")
	return empty && len(logs.IC()) == 0
}

// TestReconnectFromDialogRestoresLogOnSameServer pins the user-facing ask: a
// frozen session's Reconnect click, redialed to the SAME server, must bring
// the IC/OOC/area log back — not start blank like a fresh Join.
func TestReconnectFromDialogRestoresLogOnSameServer(t *testing.T) {
	a := froomApp(t)
	url := wsTestServer(t)
	a.activeState().serverName, a.activeState().serverKey = "Test Server", url
	a.lastConnName, a.lastConnURL = "Test Server", url
	seedCarryableLog(a, "before")

	a.handleInvoluntaryDrop("connection closed") // freezes: sess/room/logs all survive
	if !a.tabLayerOpen(disconnectDialogLayerID) {
		t.Fatal("test setup: expected the dialog to freeze open")
	}
	if a.activeScreen().disconnectDlg.url != url {
		t.Fatalf("test setup: dialog url = %q, want %q", a.activeScreen().disconnectDlg.url, url)
	}

	a.reconnectFromDisconnectDialog()
	awaitDial(t, a)

	if a.activeState().conn == nil {
		t.Fatal("the redial to a real, reachable server must have succeeded")
	}
	if a.Screen() != ScreenCourtroom {
		t.Fatalf("a successful redial keeps the frozen courtroom until the char is picked, got %v", a.Screen())
	}
	if ic := a.logs().IC(); len(ic) != 1 || ic[0].Text != "before-ic-line" {
		t.Errorf("IC log not restored, got %+v", ic)
	}
	if ooc := a.logs().OOC(); len(ooc) != 1 || ooc[0].Text != "before-ooc-line" || ooc[0].Speaker != "before-mod" {
		t.Errorf("OOC log not restored, got %+v", ooc)
	}
	a.logs().SwitchAreaFrom("", "Basement")
	if got := a.logs().IC(); len(got) != 1 || got[0].Text != "before-area-line" {
		t.Errorf("area log not restored, got %+v", got)
	}
}

// TestDeliberateLeavePathsNeverCarryTheLog pins the other half of the
// contract: every deliberate LEAVE — the Disconnect button and the dialog's
// Back to lobby — must keep today's clean-slate behavior. Neither takes the
// snapshotSessionCarry call, so a later reconnect to the very same server
// starts blank, exactly as before this feature existed.
func TestDeliberateLeavePathsNeverCarryTheLog(t *testing.T) {
	url := wsTestServer(t)

	t.Run("Disconnect button", func(t *testing.T) {
		a := froomApp(t)
		a.activeState().serverName, a.activeState().serverKey = "Test Server", url
		a.lastConnName, a.lastConnURL = "Test Server", url
		seedCarryableLog(a, "stale")

		a.Disconnect()
		a.Connect("Test Server", url)
		awaitDial(t, a)

		if a.activeState().conn == nil {
			t.Fatal("the redial to a real, reachable server must have succeeded")
		}
		if !logIsEmpty(a) {
			t.Errorf("a deliberate Disconnect must never carry a log, got IC=%v OOC=%v", a.logs().IC(), a.logs().OOC())
		}
	})

	t.Run("Back to lobby", func(t *testing.T) {
		a := froomApp(t)
		a.activeState().serverName, a.activeState().serverKey = "Test Server", url
		a.lastConnName, a.lastConnURL = "Test Server", url
		seedCarryableLog(a, "stale")
		a.handleInvoluntaryDrop("connection closed") // freeze first, as the real path requires
		if !a.tabLayerOpen(disconnectDialogLayerID) {
			t.Fatal("test setup: expected the dialog to freeze open")
		}

		a.closeDisconnectDialogToLobby()
		a.Connect("Test Server", url)
		awaitDial(t, a)

		if a.activeState().conn == nil {
			t.Fatal("the redial to a real, reachable server must have succeeded")
		}
		if !logIsEmpty(a) {
			t.Errorf("Back to lobby must never carry a log, got IC=%v OOC=%v", a.logs().IC(), a.logs().OOC())
		}
	})
}

// TestKickAndBanNeverCarryTheLog pins that a server kick/ban — which never
// auto-reconnects (shouldAutoReconnect) — also never snapshots a carry, so a
// LATER manual reconnect to the same server still starts blank: retrying
// after a kick/ban must look exactly like a fresh join, not a resume.
func TestKickAndBanNeverCarryTheLog(t *testing.T) {
	for _, reason := range []string{"Kicked: rude", "Banned: cheating"} {
		t.Run(reason, func(t *testing.T) {
			a := froomApp(t)
			url := wsTestServer(t)
			a.activeState().serverName, a.activeState().serverKey = "Test Server", url
			a.lastConnName, a.lastConnURL = "Test Server", url
			seedCarryableLog(a, "stale")
			a.activeState().room = nil // no courtroom to freeze — the plain-teardown branch

			a.handleInvoluntaryDrop(reason)
			if a.Screen() != ScreenLobby {
				t.Fatalf("test setup: expected the plain teardown to lobby, got %v", a.Screen())
			}

			a.Connect("Test Server", url)
			awaitDial(t, a)
			if a.activeState().conn == nil {
				t.Fatal("the redial to a real, reachable server must have succeeded")
			}
			if !logIsEmpty(a) {
				t.Errorf("%s must never carry a log, got IC=%v OOC=%v", reason, a.logs().IC(), a.logs().OOC())
			}
		})
	}
}

// TestReconnectCarriesLogAcrossAFailedThenSuccessfulDial pins the trickiest part of the one-shot carry: a transport
// drop with no courtroom to freeze snapshots the log so a manual Reconnect to the same server can restore it, and a
// FAILED first dial attempt must not burn that one-shot slot.
func TestReconnectCarriesLogAcrossAFailedThenSuccessfulDial(t *testing.T) {
	a := froomApp(t)
	goodURL := wsTestServer(t)
	badURL := "ws://127.0.0.1:1" // nothing listens here: an immediate refused-connection failure
	a.activeState().serverName, a.activeState().serverKey = "Test Server", goodURL
	a.lastConnName, a.lastConnURL = "Test Server", goodURL
	seedCarryableLog(a, "before")
	a.activeState().room = nil // roomless drop: takes handleInvoluntaryDrop's plain-teardown branch

	a.handleInvoluntaryDrop("connection closed")
	if a.Screen() != ScreenLobby {
		t.Fatalf("test setup: expected the plain teardown to lobby, got %v", a.Screen())
	}
	if !logIsEmpty(a) {
		t.Fatal("test setup: Disconnect must have wiped the live log before the retry")
	}
	if a.pendingSessionCarry == nil {
		t.Fatal("a roomless transport drop must snapshot a carry")
	}

	// First attempt: an unreachable address fails to dial. The pending carry must survive this.
	a.Connect("Test Server", badURL)
	awaitDial(t, a)
	if a.activeState().conn != nil {
		t.Fatal("test setup: the bad address must fail to dial")
	}
	if a.pendingSessionCarry == nil {
		t.Fatal("a failed dial attempt must NOT consume the pending carry")
	}

	// Second attempt: back to the real server. The carry must land now.
	a.Connect("Test Server", goodURL)
	awaitDial(t, a)

	if a.activeState().conn == nil {
		t.Fatal("the redial against a real, reachable server must have succeeded")
	}
	if ic := a.logs().IC(); len(ic) != 1 || ic[0].Text != "before-ic-line" {
		t.Errorf("IC log not restored on the successful redial, got %+v", ic)
	}
	if ooc := a.logs().OOC(); len(ooc) != 1 || ooc[0].Text != "before-ooc-line" {
		t.Errorf("OOC log not restored on the successful redial, got %+v", ooc)
	}
	if a.pendingSessionCarry != nil {
		t.Error("the carry must be consumed (one-shot) after a successful apply")
	}
}

// TestReconnectToADifferentServerNeverCarriesTheLog is the encapsulation
// test for the carry seam: it drives the REAL production path end to end
// (handleInvoluntaryDrop captures a carry for server A; a normal Connect to
// a DIFFERENT server B follows) rather than re-implementing the key
// comparison — proving applySessionCarryIfPending's URL match, reached only
// from connectWith, is what actually gates every restoration. It also pins
// that the stale carry is discarded on the mismatch, not merely skipped: a
// LATER reconnect back to A must not resurrect it either.
func TestReconnectToADifferentServerNeverCarriesTheLog(t *testing.T) {
	a := froomApp(t)
	urlA := wsTestServer(t)
	urlB := wsTestServer(t)
	a.activeState().serverName, a.activeState().serverKey = "Server A", urlA
	a.lastConnName, a.lastConnURL = "Server A", urlA
	seedCarryableLog(a, "server-a")
	a.activeState().room = nil // roomless drop: takes the plain-teardown+carry branch

	a.handleInvoluntaryDrop("connection closed")
	if a.pendingSessionCarry == nil {
		t.Fatal("test setup: expected server A's drop to snapshot a carry")
	}

	// The user joins a DIFFERENT server; A's stale carry must not follow them onto B.
	a.Connect("Server B", urlB)
	awaitDial(t, a)
	if a.activeState().conn == nil {
		t.Fatal("the join to server B must have succeeded")
	}
	if !logIsEmpty(a) {
		t.Errorf("server B's fresh session must start blank, not carry A's log, got IC=%v OOC=%v", a.logs().IC(), a.logs().OOC())
	}
	if a.pendingSessionCarry != nil {
		t.Error("the mismatched carry must be discarded (one-shot), not left pending")
	}

	// Prove it can't resurface later either: leave B, rejoin A. If the carry
	// had merely been "skipped" instead of discarded, this redial would wake
	// it back up under the wrong session entirely.
	a.Disconnect()
	a.Connect("Server A", urlA)
	awaitDial(t, a)
	if a.activeState().conn == nil {
		t.Fatal("the rejoin to server A must have succeeded")
	}
	if !logIsEmpty(a) {
		t.Errorf("A's discarded carry must not resurface on a later rejoin, got IC=%v OOC=%v", a.logs().IC(), a.logs().OOC())
	}
}

// TestSessionCarryDoesNotLeakIntoAParkedTab pins the multi-tab isolation
// rule: the carry is a single App-level slot, but it must only ever touch
// the ACTIVE session being redialed — a DIFFERENT, backgrounded tab's own
// parked log must be untouched by another tab's drop-and-reconnect.
func TestSessionCarryDoesNotLeakIntoAParkedTab(t *testing.T) {
	a := froomApp(t) // tab 0: active, in court
	urlA := wsTestServer(t)
	a.activeState().serverName, a.activeState().serverKey = "Server A", urlA
	a.lastConnName, a.lastConnURL = "Server A", urlA
	seedCarryableLog(a, "server-a")

	// Tab 1: a different, parked server with its OWN distinct log.
	parked := &courtTab{state: &sessionState{
		serverName: "Server B",
		serverKey:  "ws://parked.example",
	}}
	ref := a.tabRefFor(parked)
	parked.bind()
	ref.Logs.AppendIC(tab.ICLine{Text: "server-b-ic-line"})
	ref.Logs.AppendOOC(tab.OOCLine{Text: "server-b-ooc-line"})
	a.tabs = append(a.tabs, parked)

	a.handleInvoluntaryDrop("connection closed") // freezes tab 0 in place
	if !a.tabLayerOpen(disconnectDialogLayerID) {
		t.Fatal("test setup: expected the dialog to freeze open")
	}
	a.reconnectFromDisconnectDialog()
	awaitDial(t, a)

	if a.activeState().conn == nil {
		t.Fatal("the redial to a real, reachable server must have succeeded")
	}
	if ic := a.logs().IC(); len(ic) != 1 || ic[0].Text != "server-a-ic-line" {
		t.Errorf("tab A's own log must be restored, got %+v", ic)
	}
	// The parked tab must be byte-for-byte what it was — never overwritten by
	// tab A's carry, and never itself donated into tab A's restored session.
	if ic := parked.state.logsRef().IC(); len(ic) != 1 || ic[0].Text != "server-b-ic-line" {
		t.Errorf("parked tab B's log was disturbed, got %+v", ic)
	}
	if ooc := parked.state.logsRef().OOC(); len(ooc) != 1 || ooc[0].Text != "server-b-ooc-line" {
		t.Errorf("parked tab B's OOC log was disturbed, got %+v", ooc)
	}
}
