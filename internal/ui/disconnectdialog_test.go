package ui

import (
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/tab"
)

// froomApp builds a headless App parked in a courtroom: an offline session
// (Ready, no char picked so loadCharINI/music resume stay inert), a live room, a
// viewport for buildRoom, and the applied theme matched so a Disconnect() in-test
// is a no-op (no async theme reload). One live tab holds the session.
func froomApp(t *testing.T) *App {
	t.Helper()
	a := newTestApp(t, fullTestApp, nil)
	name, _ := a.d.Prefs.Load().Theme()
	a.themeAppliedName = name
	a.d.Viewport = render.NewViewport(nil, false)
	a.activeState().serverName, a.activeState().serverKey = "Test Server", "ws://test.example"
	a.lastConnName, a.lastConnURL = "Test Server", "ws://test.example"
	a.tabs = []*courtTab{{state: a.activeState()}}
	a.activeTab = 0
	a.activeState().sess = courtroom.NewOfflineSession("Phoenix")
	a.activeState().room = courtroom.NewCourtroom(courtroom.URLBuilder{}, nil, nil, a.activeState().sess, courtroom.NopAudio{})
	a.navigation.Go(ScreenCourtroom)
	return a
}

// TestFriendlyDisconnectReason pins the raw→friendly mapping table: the known
// causes get a friendly line (raw always preserved underneath), and an unknown
// reason keeps friendly == "" so it shows raw alone — never a guessed label. This
// mapping still feeds the background/parked-tab dialog (see openDisconnectDialog).
func TestFriendlyDisconnectReason(t *testing.T) {
	cases := []struct {
		name       string
		raw        string
		wantFriend bool // a friendly line is expected
	}{
		{"kick", "Kicked: spamming", true},
		{"ban", "Banned: evasion", true},
		{"network unreachable", "dial tcp: network is unreachable", true},
		{"no route", "connect: no route to host", true},
		{"timeout", "protocol: i/o timeout", true},
		{"deadline", "context deadline exceeded", true},
		{"eof close", "protocol: reading: EOF", true},
		{"server going away", "websocket: close 1001 (going away)", true},
		{"reset by peer", "read: connection reset by peer", true},
		{"plain connection closed", "connection closed", true},
		{"connection lost prefix", "connection lost: sending CH failed", true},
		// Deliberately unknown: no friendly guess, raw shown alone.
		{"unknown gibberish", "kwyjibo 0x5f", false},
		{"empty", "", false},
	}
	for _, tc := range cases {
		got := friendlyDisconnectReason(tc.raw)
		if got.raw != tc.raw {
			t.Errorf("%s: raw not preserved: got %q, want %q", tc.name, got.raw, tc.raw)
		}
		if (got.friendly != "") != tc.wantFriend {
			t.Errorf("%s: friendly=%q, wantFriend=%v", tc.name, got.friendly, tc.wantFriend)
		}
	}
}

// TestHandleInvoluntaryDropFreezesALiveCourtroom is the load-bearing table for the
// active-tab drop. A LIVE courtroom freezes under the dialog — logs and last frame
// stay readable, the reason is named, Reconnect is one click — which is the same end
// state a PARKED tab reaches via activateTab. Playtesters reported the two arms
// disagreeing: a background tab showed the box while the tab they were looking at
// was slammed to the server list.
//
// A live courtroom freezes under the dialog with the reason named and Reconnect one click away.
func TestHandleInvoluntaryDropFreezesALiveCourtroom(t *testing.T) {
	for _, tc := range []struct {
		name   string
		reason string
	}{
		{"transport drop", "connection closed"},
		{"kick", "Kicked: rude"},
		{"ban", "Banned: cheating"},
	} {
		a := froomApp(t)
		a.handleInvoluntaryDrop(tc.reason)

		if !a.tabLayerOpen(disconnectDialogLayerID) {
			t.Errorf("%s: a live courtroom must freeze under the dialog, not vanish", tc.name)
		}
		if a.Screen() != ScreenCourtroom {
			t.Errorf("%s: the courtroom must stay on screen, got %v", tc.name, a.Screen())
		}
		// The whole point: the session and room survive so the logs and the last
		// rendered frame are still there to read.
		if a.activeState().sess == nil || a.activeState().room == nil {
			t.Errorf("%s: sess/room were torn down — the logs and last frame are gone", tc.name)
		}
		if a.activeState().conn != nil {
			t.Errorf("%s: the conn must be nilled so the pump stops and the room freezes", tc.name)
		}
		if a.connErr != tc.reason {
			t.Errorf("%s: connErr=%q, want %q", tc.name, a.connErr, tc.reason)
		}
	}
}

// TestHandleInvoluntaryDropWithNoRoomGoesToLobby pins the other half of the fork. A deliberate close, or a drop with no
// courtroom to freeze (char-select, an already-torn-down session), keeps the plain teardown to the lobby.
func TestHandleInvoluntaryDropWithNoRoomGoesToLobby(t *testing.T) {
	cases := []struct {
		name       string
		reason     string
		deliberate bool
		roomless   bool
	}{
		{"deliberate close → lobby", "connection closed", true, false},
		{"roomless transport drop → lobby", "connection closed", false, true},
		{"roomless kick → lobby", "Kicked: rude", false, true},
	}
	for _, tc := range cases {
		a := froomApp(t)
		a.deliberateClose = tc.deliberate
		if tc.roomless {
			a.activeState().room = nil // char-select, or a session that never reached a courtroom
		}
		a.handleInvoluntaryDrop(tc.reason)

		if a.tabLayerOpen(disconnectDialogLayerID) {
			t.Errorf("%s: nothing to freeze, so no dialog", tc.name)
		}
		if a.Screen() != ScreenLobby {
			t.Errorf("%s: must land on the lobby, got %v", tc.name, a.Screen())
		}
		if a.connErr != tc.reason {
			t.Errorf("%s: the lobby must show the reason, connErr=%q want %q", tc.name, a.connErr, tc.reason)
		}
	}
}

// TestVoluntaryDisconnectGoesToLobby pins that the user's own Disconnect lands on the
// lobby with no dialog — a deliberate close is the plain teardown. Uses the SendErr
// drop path stand-in every deliberate caller shares (they all set deliberateClose).
func TestVoluntaryDisconnectGoesToLobby(t *testing.T) {
	a := froomApp(t)
	a.activeState().sess = courtroom.NewSession(func(protocol.Packet) error { return nil }, "")
	a.activeState().room = courtroom.NewCourtroom(courtroom.URLBuilder{}, nil, nil, a.activeState().sess, courtroom.NopAudio{})
	a.deliberateClose = true // the user chose to leave
	a.handleInvoluntaryDrop("connection closed")
	if a.tabLayerOpen(disconnectDialogLayerID) {
		t.Error("a deliberate close must NEVER open the dialog")
	}
	if a.Screen() != ScreenLobby {
		t.Errorf("a deliberate close lands on the lobby, got %v", a.Screen())
	}
}

// TestBackToLobbyLandsInPostDisconnectState pins the (background-tab) dialog's Back to lobby: it runs the real
// teardown, landing on the lobby with conn/sess/room gone and the dialog cleared (fence released).
func TestBackToLobbyLandsInPostDisconnectState(t *testing.T) {
	a := froomApp(t)
	a.openDisconnectDialog("Test Server", "ws://test.example", "connection closed", time.Time{})
	a.closeDisconnectDialogToLobby()

	if a.tabLayerOpen(disconnectDialogLayerID) {
		t.Error("Back to lobby must clear the dialog (release its fence)")
	}
	if a.Screen() != ScreenLobby {
		t.Errorf("Back to lobby must land on the lobby, got %v", a.Screen())
	}
	if a.activeState().sess != nil || a.activeState().room != nil || a.activeState().conn != nil {
		t.Error("Back to lobby runs the full teardown — session/room/conn must all be gone")
	}
}

// TestReconnectFromDialogRedials pins the dialog's Reconnect: it redials the SAME server captured in the dialog
// (not the global lastConn*) in place of that tab; a failed redial keeps the frozen tab and shows the dialog again.
func TestReconnectFromDialogRedials(t *testing.T) {
	a := froomApp(t)
	a.openDisconnectDialog("Test Server", "ws://test.example", "connection closed", time.Time{})
	// A DIFFERENT server later became the global lastConn* (a second tab): Reconnect
	// must still target the server captured in the dialog, not this one.
	a.lastConnName, a.lastConnURL = "Other", "ws://other.example"

	a.reconnectFromDisconnectDialog()
	awaitDial(t, a)

	if a.lastConnURL != "ws://test.example" {
		t.Errorf("Reconnect must redial the dialog's server, got lastConnURL=%q", a.lastConnURL)
	}
	if !a.tabLayerOpen(disconnectDialogLayerID) {
		t.Error("a failed redial must show the right dialog again with the reason")
	}
	if len(a.tabs) != 1 || a.activeTab != 0 {
		t.Fatalf("Reconnect must keep the same tab: tabs=%d active=%d", len(a.tabs), a.activeTab)
	}
	if a.Screen() != ScreenCourtroom {
		t.Errorf("a failed redial keeps the frozen courtroom, got %v", a.Screen())
	}
}

// TestEscClosesDisconnectDialogToLobby pins Escape's Back to lobby action.
func TestEscClosesDisconnectDialogToLobby(t *testing.T) {
	a := froomApp(t)
	a.ctx = drawnCtx(t, nil)
	a.openDisconnectDialog("Test Server", "ws://test.example", "connection closed", time.Time{})

	driveDrawEscape(a.ctx, func() { a.drawDisconnectDialog(frameHarnessW, frameHarnessH) })
	if a.tabLayerOpen(disconnectDialogLayerID) {
		t.Error("Esc must clear the dialog")
	}
	if a.Screen() != ScreenLobby {
		t.Errorf("Esc == Back to lobby: must land on the lobby, got %v", a.Screen())
	}
}

func TestDialogCloseAlwaysReleasesLayer(t *testing.T) {
	closers := map[string]func(a *App){
		"back to lobby": (*App).closeDisconnectDialogToLobby,
		"esc": func(a *App) {
			driveDrawEscape(a.ctx, func() { a.drawDisconnectDialog(frameHarnessW, frameHarnessH) })
		},
		"disconnect": (*App).Disconnect,
	}
	const w, h = int32(1280), int32(720)
	for name, close := range closers {
		a := froomApp(t)
		a.ctx = drawnCtx(t, nil)
		a.openDisconnectDialog("Test Server", "ws://test.example", "connection closed", time.Time{})
		a.ctx.Frame.BeginDraw()
		if !a.beginTabLayer(disconnectDialogLayerID, sdl.Rect{W: w, H: h}) {
			t.Fatal("the disconnect dialog did not open")
		}
		a.ctx.Layers.End()
		close(a)
		if a.tabLayerOpen(disconnectDialogLayerID) {
			t.Errorf("%s: the dialog must be closed", name)
		}
		a.ctx.Frame.BeginDraw()
		a.ctx.Frame.BeginDraw()
		pointAt(a.ctx, 1, 1)
		if a.ctx.Layers.ModalOpen() || !a.ctx.Input.Hovering(sdl.Rect{W: w, H: h}) {
			t.Errorf("%s: the closed dialog's layer still blocks the pointer", name)
		}
	}
}

// TestParkedTabDeathArmsWithoutActiveModal pins the parked-tab rule: a BACKGROUND
// tab's connection dying must mark the tab dead and LATCH its reason, but must NOT
// pop the dialog over whatever ACTIVE tab the user is looking at.
func TestParkedTabDeathArmsWithoutActiveModal(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	bg := &courtTab{state: &sessionState{serverName: "Background", serverKey: "ws://bg"}, inCourt: true}
	a.tabs = []*courtTab{bg, {state: a.activeState()}}
	a.activeTab = 1
	a.handleTabEvent(bg.state, bg, courtroom.Event{Kind: courtroom.EventDisconnect, Text: "Kicked: afk"})
	if !bg.dead {
		t.Error("a background kick must mark the tab dead")
	}
	if bg.deadReason != "Kicked: afk" {
		t.Errorf("the reason must latch on the tab, got %q", bg.deadReason)
	}
	if a.tabLayerOpen(disconnectDialogLayerID) {
		t.Error("a PARKED tab's death must NOT open a modal over the active tab")
	}
}

// TestActivateDeadInCourtTabOpensDialog pins the other half of the parked rule:
// switching TO a tab that died in court surfaces the dialog over its restored
// courtroom (reason from the latch), rather than silently booting to the lobby.
func TestActivateDeadInCourtTabOpensDialog(t *testing.T) {
	a := froomApp(t) // active tab 0 is a live courtroom
	dead := &courtTab{
		state:   &sessionState{serverName: "Dropped", serverKey: "ws://dropped"},
		dead:    true,
		inCourt: true,
	}
	dead.state.sess = courtroom.NewOfflineSession("Edgeworth")
	dead.deadReason = "Banned: naughty"
	a.tabs = append(a.tabs, dead) // index 1

	a.activateTab(1)

	if !a.tabLayerOpen(disconnectDialogLayerID) {
		t.Fatal("activating a dead-in-court tab must open the disconnect dialog")
	}
	if a.Screen() != ScreenCourtroom {
		t.Errorf("the dialog sits over the tab's restored courtroom, screen=%v", a.Screen())
	}
	if a.activeScreen().disconnectDlg.reason.raw != "Banned: naughty" {
		t.Errorf("the dialog must show the latched reason, got %q", a.activeScreen().disconnectDlg.reason.raw)
	}
	if a.tabs[a.activeTab].dead {
		t.Error("the dead flag must be consumed — the dialog now owns this drop")
	}
}

// TestTabBarInertUnderDialog pins the state-safety guard: while the (background-tab)
// dialog is up, handleTabBar must NOT act on a chip click — otherwise activating
// another tab would park a frozen session into a zombie slot while the dialog stayed
// up over the wrong server. The active tab must be unchanged after a simulated click.
func TestTabBarInertUnderDialog(t *testing.T) {
	a := froomApp(t)
	a.tabs = append(a.tabs, &courtTab{state: &sessionState{serverName: "Other", serverKey: "ws://other"}})
	a.openDisconnectDialog("Test Server", "ws://test.example", "connection closed", time.Time{})
	before := a.activeTab
	press(a.ctx) // a press this frame, as a chip click would present
	a.handleTabBar(1000, 40)
	if a.activeTab != before {
		t.Errorf("the strip must be inert under the dialog (active tab changed %d→%d)", before, a.activeTab)
	}
	if !a.tabLayerOpen(disconnectDialogLayerID) {
		t.Error("the dialog must still be up (the click must not have resolved it)")
	}
}

// the dialog's explicit "Back to lobby" still lands in the lobby even when another tab is open.
func TestBackToLobbyStaysInLobby(t *testing.T) {
	a := froomApp(t)
	other := &courtTab{state: &sessionState{serverName: "Other", serverKey: "ws://other",
		sess: courtroom.NewOfflineSession("Maya")}}
	a.tabs = append(a.tabs, other)
	a.activateTab(1)
	a.openDisconnectDialog("Second", "ws://second", "connection closed", time.Time{})

	a.closeDisconnectDialogToLobby()

	if a.Screen() != ScreenLobby || a.activeTab != -1 {
		t.Fatalf("Back to lobby: screen=%v active=%d, want lobby with no active tab", a.Screen(), a.activeTab)
	}
	if len(a.tabs) != 1 || a.tabs[0].state.serverName != "Test Server" {
		t.Fatalf("Back to lobby must close only the active tab: %d tabs", len(a.tabs))
	}
}

// the dialog's Reconnect reconnects the SAME tab, preserving logs, draft, position and choices, without
// opening a new tab or losing the old state.
func TestDialogReconnectKeepsTheSameTab(t *testing.T) {
	url := wsTestServer(t)
	a := froomApp(t)
	a.activeState().serverName, a.activeState().serverKey = "Test Server", url
	a.draftRef().IC = "typed but unsent"
	a.draftRef().Side = "def"
	a.logs().AppendIC(tab.ICLine{Text: "Test: kept line"})
	a.activeState().sess = courtroom.NewSession(func(protocol.Packet) error { return nil }, "h")
	a.activeState().room = courtroom.NewCourtroom(courtroom.URLBuilder{}, nil, nil, a.activeState().sess, courtroom.NopAudio{})
	tabCount := len(a.tabs)

	a.openDisconnectDialog("Test Server", url, "connection closed", time.Time{})
	a.reconnectFromDisconnectDialog()
	awaitDial(t, a)

	if len(a.tabs) != tabCount || a.activeTab != 0 {
		t.Fatalf("manual reconnect opened a new tab: tabs %d→%d active=%d", tabCount, len(a.tabs), a.activeTab)
	}
	if a.activeState().conn == nil {
		t.Fatal("manual reconnect did not attach the new connection to the tab")
	}
	if a.draftRef().IC != "typed but unsent" || a.draftRef().Side != "def" {
		t.Errorf("draft lost across manual reconnect: IC=%q side=%q", a.draftRef().IC, a.draftRef().Side)
	}
	if len(a.logs().IC()) != 1 || a.logs().IC()[0].Text != "Test: kept line" {
		t.Errorf("logs lost across manual reconnect: %+v", a.logs().IC())
	}
	if !a.activeState().reconnectPending {
		t.Error("manual reconnect must arm the reconnectPending ready path (reconnected line, char re-pick)")
	}
}
