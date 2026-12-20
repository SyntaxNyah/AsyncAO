package ui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/connection"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/netproxy"
)

// uiMultiConnServer accepts one connection per scripted handler so a reconnect test can model a server restart.
func uiMultiConnServer(t *testing.T, handlers ...func(*websocket.Conn)) string {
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

func uiWriteFrame(ws *websocket.Conn, frame string) {
	_ = ws.Write(context.Background(), websocket.MessageText, []byte(frame))
}

func uiWriteFrames(ws *websocket.Conn, frames ...string) {
	for _, f := range frames {
		uiWriteFrame(ws, f)
	}
}

// pumpConnectionReconnect runs the UI's per-frame pump paths without SDL until done holds.
func pumpConnectionReconnect(t *testing.T, a *App, what string, done func() bool) {
	t.Helper()
	for deadline := time.Now().Add(addPlayerTestWait); !done(); time.Sleep(2 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("never happened: %s", what)
		}
		a.pollConnectionReconnects()
		a.dispatchConnection()
		a.dispatchBackgroundConnections()
		a.openAddedPlayers()
	}
}

func pumpConnectionOnce(a *App) {
	a.pollConnectionReconnects()
	a.dispatchConnection()
	a.dispatchBackgroundConnections()
	a.openAddedPlayers()
}

// TestConnectionStatusDrivesReconnectAndReplaysLoginOnce pins the UI side of status-driven reconnect: a transport drop
// leaves the tab alive in Reconnecting, the poll dials the same server when NextAt falls due, the first player gets a
// fresh Session, its logs survive, a reconnected line is logged, and login is replayed once despite duplicate DONE.
func TestConnectionStatusDrivesReconnectAndReplaysLoginOnce(t *testing.T) {
	dropFirst := make(chan struct{})
	frames := make(chan string, 64)
	first := func(ws *websocket.Conn) {
		uiWriteFrames(ws, "ID#3#Athena#x#%", "SC#Phoenix#%", "DONE#%")
		go func() {
			<-dropFirst
			_ = ws.CloseNow()
		}()
		for {
			if _, _, err := ws.Read(context.Background()); err != nil {
				return
			}
		}
	}
	second := func(ws *websocket.Conn) {
		uiWriteFrames(ws, "ID#3#Athena#x#%", "SC#Phoenix#%", "DONE#%", "DONE#%")
		for {
			_, data, err := ws.Read(context.Background())
			if err != nil {
				return
			}
			frames <- string(data)
		}
	}
	url := uiMultiConnServer(t, first, second)

	a := lobbyApp(t)
	a.d.Prefs.Update(func(sn *config.Settings) { sn.AutoReconnect = true; sn.AutoLoginToast = false })
	a.frameNow = time.Now()
	a.Connect("Rec", url)
	awaitDial(t, a)
	pumpConnectionReconnect(t, a, "joined", func() bool {
		return a.activeState().sess != nil && a.activeState().sess.Phase() == courtroom.PhaseReady
	})
	a.appendOOC(a.activeState(), "before-drop", "mod", false)
	// Credentials are configured after the first join so the initial auto-login cannot be mistaken for replay.
	a.d.Prefs.SetServerLogin(url, "user", "pass", true)

	close(dropFirst)
	pumpConnectionReconnect(t, a, "dropped to Reconnecting", func() bool {
		return a.activeState().conn != nil && a.activeState().conn.Status().Phase == connection.Reconnecting
	})
	if a.activeState().conn == nil || len(a.tabs) != 1 || a.tabs[0].dead {
		t.Fatal("a connection-driven disconnect must keep the tab alive while reconnecting")
	}
	if a.tabLayerOpen(disconnectDialogLayerID) {
		t.Error("the connection-driven reconnect path must not freeze under the disconnect dialog")
	}
	if label := a.tabChipLabel(0); !strings.HasSuffix(label, "(reconnecting)") {
		t.Errorf("reconnecting chip = %q, want the reconnecting state shown", label)
	}

	oldSess := a.activeState().sess
	a.frameNow = a.frameNow.Add(10 * time.Second)
	pumpConnectionReconnect(t, a, "reconnected and ready", func() bool {
		return a.activeState().conn.Status().Phase == connection.Live && a.activeState().sess != nil && a.activeState().sess != oldSess &&
			a.activeState().sess.Phase() == courtroom.PhaseReady
	})
	if !strings.Contains(strings.Join(oocTexts(a.logs()), "\n"), "before-drop") {
		t.Errorf("logs were lost across reconnect: %v", oocTexts(a.logs()))
	}
	if !strings.Contains(strings.Join(oocTexts(a.logs()), "\n"), "Reconnected to Rec.") {
		t.Errorf("reconnected line missing: %v", oocTexts(a.logs()))
	}

	logins := 0
	deadline := time.Now().Add(250 * time.Millisecond)
	for time.Now().Before(deadline) {
		pumpConnectionOnce(a)
		select {
		case frame := <-frames:
			if strings.Contains(frame, "/login") {
				logins++
			}
		default:
		}
		time.Sleep(2 * time.Millisecond)
	}
	if logins != 1 {
		t.Errorf("login replayed %d times after reconnect, want exactly 1", logins)
	}
}

// TestReconnectAPRefusalEndsBackgroundAddedTab pins the AP-refusal side in the UI: a refused replay AP ends the waiting
// background added-player tab with the server's reason and the dead chip's ✕, while the first player stays live.
func TestReconnectAPRefusalEndsBackgroundAddedTab(t *testing.T) {
	dropFirst := make(chan struct{})
	first := func(ws *websocket.Conn) {
		uiWriteFrames(ws, "ID#3#akashi#%", "FL#several_players#%", "SC#Phoenix#Edgeworth#%", "DONE#%")
		go func() {
			<-dropFirst
			_ = ws.CloseNow()
		}()
		for {
			_, data, err := ws.Read(context.Background())
			if err != nil {
				return
			}
			if strings.HasSuffix(string(data), "AP#%") {
				uiWriteFrames(ws, "@3#AP#4#%", "@4#DONE#%")
			}
		}
	}
	second := func(ws *websocket.Conn) {
		uiWriteFrames(ws, "ID#3#akashi#%", "FL#several_players#%", "SC#Phoenix#Edgeworth#%", "DONE#%")
		for {
			_, data, err := ws.Read(context.Background())
			if err != nil {
				return
			}
			if strings.HasSuffix(string(data), "AP#%") {
				uiWriteFrame(ws, "AP#-1#server full#%")
			}
		}
	}
	url := uiMultiConnServer(t, first, second)

	a := lobbyApp(t)
	a.d.Prefs.Update(func(sn *config.Settings) { sn.AutoReconnect = true })
	a.frameNow = time.Now()
	a.Connect("Multi", url)
	awaitDial(t, a)
	pumpConnectionReconnect(t, a, "joined", func() bool {
		return a.activeState().sess != nil && a.activeState().sess.Phase() == courtroom.PhaseReady
	})
	a.requestAddPlayer()
	pumpConnectionReconnect(t, a, "second tab ready", func() bool {
		return len(a.tabs) == 2 && a.activeState().sess.PlayerID == 4 && a.activeState().sess.Phase() == courtroom.PhaseReady
	})
	a.activateTab(0)
	if a.activeTab != 0 || len(a.tabs) != 2 || a.tabs[1].dead {
		t.Fatal("setup: first player should be active and the added tab background and alive")
	}
	a.appendOOC(a.tabs[1].state, "keep-me", "mod", false)

	close(dropFirst)
	pumpConnectionReconnect(t, a, "reconnecting", func() bool {
		return a.activeState().conn != nil && a.activeState().conn.Status().Phase == connection.Reconnecting
	})
	a.frameNow = a.frameNow.Add(10 * time.Second)
	pumpConnectionReconnect(t, a, "refused added tab ended", func() bool {
		return a.activeState().conn.Status().Phase == connection.Live && a.tabs[1].dead && a.tabs[1].deadReason == "server full"
	})
	if a.tabs[1].state.conn != nil {
		t.Error("the refused added tab must detach from the shared connection")
	}
	if a.tabs[0].dead {
		t.Error("the first player's tab must stay alive when only the added player is refused")
	}
	bgLog := strings.Join(oocTexts(a.tabs[1].state.logsRef()), "\n")
	if !strings.Contains(bgLog, "keep-me") || !strings.Contains(bgLog, "server full") {
		t.Errorf("refused tab log = %q, want kept line and server reason", bgLog)
	}
	if label := a.tabChipLabel(1); !strings.HasSuffix(label, "✕") {
		t.Errorf("refused background chip = %q, want the dead ✕", label)
	}
}

// TestKickWithAutoReconnectOnDoesNotReconnect pins the UI negative: a server kick on an auto-reconnect connection is
// Ended{Kicked}, tears the tab down, and never starts a retry even when the clock advances.
func TestKickWithAutoReconnectOnDoesNotReconnect(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = ws.CloseNow() }()
		uiWriteFrame(ws, "KK#rude#%")
		for {
			if _, _, err := ws.Read(r.Context()); err != nil {
				return
			}
		}
	}))
	t.Cleanup(srv.Close)

	a := lobbyApp(t)
	a.d.Prefs.Update(func(sn *config.Settings) { sn.AutoReconnect = true })
	a.frameNow = time.Now()
	a.Connect("Kick", "ws"+strings.TrimPrefix(srv.URL, "http"))
	awaitDial(t, a)
	conn := a.activeState().conn
	pumpConnectionReconnect(t, a, "kicked", func() bool {
		return a.activeState().conn == nil && conn.Status().Phase == connection.Ended
	})
	st := conn.Status()
	if st.Reason != connection.Kicked || st.Text != "Kicked: rude" {
		t.Errorf("kick status = %+v, want Ended Kicked", st)
	}
	a.frameNow = a.frameNow.Add(time.Hour)
	for i := 0; i < 3; i++ {
		pumpConnectionOnce(a)
	}
	if len(a.reconnectDials) != 0 || a.dial != nil {
		t.Errorf("a kicked connection started a retry: dials=%d dial=%v", len(a.reconnectDials), a.dial != nil)
	}
	if conn.Status().Phase != connection.Ended {
		t.Errorf("status changed after poll: %+v", conn.Status())
	}
}

// TestReconnectKeepsTheActiveRoomThroughTheHandshake pins that an automatic reconnect leaves the frozen courtroom on
// screen while the fresh handshake runs instead of flashing character select.
func TestReconnectKeepsTheActiveRoomThroughTheHandshake(t *testing.T) {
	dropFirst := make(chan struct{})
	first := func(ws *websocket.Conn) {
		uiWriteFrames(ws, "ID#3#Athena#x#%", "SC#Phoenix#%", "DONE#%")
		go func() {
			<-dropFirst
			_ = ws.CloseNow()
		}()
		for {
			if _, _, err := ws.Read(context.Background()); err != nil {
				return
			}
		}
	}
	second := func(ws *websocket.Conn) {
		uiWriteFrames(ws, "ID#3#Athena#x#%", "SC#Phoenix#%", "DONE#%")
		for {
			if _, _, err := ws.Read(context.Background()); err != nil {
				return
			}
		}
	}
	url := uiMultiConnServer(t, first, second)

	a := lobbyApp(t)
	a.d.Prefs.Update(func(sn *config.Settings) { sn.AutoReconnect = true })
	a.frameNow = time.Now()
	a.Connect("Room", url)
	awaitDial(t, a)
	pumpConnectionReconnect(t, a, "joined", func() bool {
		return a.activeState().sess != nil && a.activeState().sess.Phase() == courtroom.PhaseReady
	})
	room := courtroom.NewCourtroom(courtroom.URLBuilder{}, nil, nil, a.activeState().sess, courtroom.NopAudio{})
	a.activeState().room = room
	a.navigation.Go(ScreenCourtroom)

	close(dropFirst)
	pumpConnectionReconnect(t, a, "reconnecting", func() bool {
		return a.activeState().conn != nil && a.activeState().conn.Status().Phase == connection.Reconnecting
	})
	a.frameNow = a.frameNow.Add(10 * time.Second)
	pumpConnectionReconnect(t, a, "reconnected and ready", func() bool {
		return a.activeState().conn.Status().Phase == connection.Live && a.activeState().sess.Phase() == courtroom.PhaseReady
	})
	if a.activeState().room != room {
		t.Fatal("the active room was dropped during the reconnect handshake")
	}
	if a.Screen() != ScreenCourtroom {
		t.Fatalf("screen = %v, want the frozen courtroom (not character select)", a.Screen())
	}
	if a.tabLayerOpen(disconnectDialogLayerID) {
		t.Error("an automatic reconnect must not open the disconnect dialog")
	}
}

// TestReconnectAPRefusalOnActiveAddedTabLeavesDeadChip pins the AP refusal for the active added-player tab: the refusal does
// not close the tab to the lobby; it stays as a dead chip with its reason and the client lands on the first player's
// tab.
func TestReconnectAPRefusalOnActiveAddedTabLeavesDeadChip(t *testing.T) {
	dropFirst := make(chan struct{})
	first := func(ws *websocket.Conn) {
		uiWriteFrames(ws, "ID#3#akashi#%", "FL#several_players#%", "SC#Phoenix#Edgeworth#%", "DONE#%")
		go func() {
			<-dropFirst
			_ = ws.CloseNow()
		}()
		for {
			_, data, err := ws.Read(context.Background())
			if err != nil {
				return
			}
			if strings.HasSuffix(string(data), "AP#%") {
				uiWriteFrames(ws, "@3#AP#4#%", "@4#DONE#%")
			}
		}
	}
	second := func(ws *websocket.Conn) {
		uiWriteFrames(ws, "ID#3#akashi#%", "FL#several_players#%", "SC#Phoenix#Edgeworth#%", "DONE#%")
		for {
			_, data, err := ws.Read(context.Background())
			if err != nil {
				return
			}
			if strings.HasSuffix(string(data), "AP#%") {
				uiWriteFrame(ws, "AP#-1#server full#%")
			}
		}
	}
	url := uiMultiConnServer(t, first, second)

	a := lobbyApp(t)
	a.d.Prefs.Update(func(sn *config.Settings) { sn.AutoReconnect = true })
	a.frameNow = time.Now()
	a.Connect("Multi", url)
	awaitDial(t, a)
	pumpConnectionReconnect(t, a, "joined", func() bool {
		return a.activeState().sess != nil && a.activeState().sess.Phase() == courtroom.PhaseReady
	})
	a.requestAddPlayer()
	pumpConnectionReconnect(t, a, "second tab active", func() bool {
		return len(a.tabs) == 2 && a.activeTab == 1 && a.activeState().sess.PlayerID == 4 && a.activeState().sess.Phase() == courtroom.PhaseReady
	})
	a.appendOOC(a.tabs[1].state, "keep-me", "mod", false)

	close(dropFirst)
	pumpConnectionReconnect(t, a, "reconnecting", func() bool {
		return a.activeState().conn != nil && a.activeState().conn.Status().Phase == connection.Reconnecting
	})
	a.frameNow = a.frameNow.Add(10 * time.Second)
	pumpConnectionReconnect(t, a, "refused active tab left as dead chip", func() bool {
		return a.activeState().conn != nil && a.activeState().conn.Status().Phase == connection.Live && a.tabs[1].dead &&
			a.tabs[1].deadReason == "server full" && a.activeTab == 0
	})
	if a.tabs[0].dead {
		t.Error("the first player's tab must stay alive when only the added player is refused")
	}
	if a.tabs[1].state.conn != nil {
		t.Error("the refused added tab must detach from the shared connection")
	}
	log := strings.Join(oocTexts(a.tabs[1].state.logsRef()), "\n")
	if !strings.Contains(log, "keep-me") || !strings.Contains(log, "server full") {
		t.Errorf("refused tab log = %q, want kept line and server reason", log)
	}
	if label := a.tabChipLabel(1); !strings.HasSuffix(label, "✕") {
		t.Errorf("refused chip = %q, want the dead ✕", label)
	}
}

// a drop on the pinned tab closes the pane and tells the player which server and why, even while the
// connection is only reconnecting (auto-reconnect on).
func TestPinnedDropWhileReconnectingClosesPane(t *testing.T) {
	url := wsTestServer(t)
	conn, err := connection.Dial(context.Background(), netproxy.Direct(), connection.Config{
		Address: url, Name: "PinnedSrv", HDID: "h", AutoReconnect: true,
	})
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	t.Cleanup(conn.Close)

	a := newTestApp(t, fullTestApp, nil)
	pinned := &courtTab{state: &sessionState{serverName: "PinnedSrv", serverKey: url, conn: conn,
		sess: courtroom.NewOfflineSession("Phoenix")}}
	a.tabs = []*courtTab{{state: a.activeState()}, pinned}
	a.activeTab = 0
	a.splitTab = pinned

	conn.MarkDropped("lost link")
	a.pollConnectionReconnects()

	if a.splitTab != nil {
		t.Error("pinned pane stayed open after its server dropped")
	}
	if !strings.Contains(a.toast.Line(time.Now()), "PinnedSrv") || !strings.Contains(a.toast.Line(time.Now()), "lost link") {
		t.Errorf("pinned drop warning = %q, want server and reason", a.toast.Line(time.Now()))
	}
}

// the auto-retry picking the connection back up closes the frozen drop dialog and keeps the tab.
func TestAutoReconnectClearsTheDropDialog(t *testing.T) {
	a := froomApp(t)
	conn, err := connection.Dial(context.Background(), netproxy.Direct(), connection.Config{
		Address: wsTestServer(t), Name: "Test Server", HDID: "h", AutoReconnect: true,
	})
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	t.Cleanup(conn.Close)
	a.activeState().conn = conn
	a.activeState().sess = courtroom.NewSession(a.senderFor(conn, connection.FirstPlayerID), "h")
	a.autoDropConn = conn
	a.openDisconnectDialog("Test Server", conn.Name(), "connection lost", time.Time{})

	a.onConnectionReconnected(conn)

	if a.tabLayerOpen(disconnectDialogLayerID) {
		t.Error("the drop dialog must close once the auto-retry reconnected")
	}
	if len(a.tabs) != 1 || a.activeTab != 0 || a.activeState().conn != conn {
		t.Errorf("auto-reconnect must keep the same tab and connection: tabs=%d active=%d", len(a.tabs), a.activeTab)
	}
}
