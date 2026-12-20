package ui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/connection"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
)

const (
	addPlayerTestWait = 5 * time.Second
	// stripW and stripH are the window the tab strip is laid out in.
	stripW, stripH = 1280, 720
)

// severalPlayersServer lets a client join at once and grants every AP, numbering the players 3, 4, 5 and so on.
func severalPlayersServer(t *testing.T, features string) (url string, got <-chan string) {
	t.Helper()
	const frames, firstAdded = 64, 4
	in := make(chan string, frames)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = ws.CloseNow() }()
		write := func(frame string) { _ = ws.Write(context.Background(), websocket.MessageText, []byte(frame)) }
		for _, frame := range []string{"ID#3#akashi#x#%", features, "SC#Phoenix#Edgeworth#%", "DONE#%"} {
			write(frame)
		}
		next := firstAdded
		for {
			_, data, err := ws.Read(context.Background())
			if err != nil {
				return
			}
			in <- string(data)
			if strings.HasSuffix(string(data), "AP#%") {
				id := string(rune('0' + next))
				next++
				write("@3#AP#" + id + "#%")
				write("@" + id + "#DONE#%")
			}
		}
	}))
	t.Cleanup(srv.Close)
	return "ws" + strings.TrimPrefix(srv.URL, "http"), in
}

// pumpUntil runs the packet part of frames until done holds.
func pumpUntil(t *testing.T, a *App, what string, done func() bool) {
	t.Helper()
	for deadline := time.Now().Add(addPlayerTestWait); !done(); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("never happened: %s", what)
		}
		a.dispatchConnection()
		a.dispatchBackgroundConnections()
		a.openAddedPlayers()
	}
}

func addPlayerChipShown(a *App) bool {
	_, add := a.tabBarRects(stripW, stripH)
	return a.addPlayerChipRect(add).W > 0
}

func joinSeveralPlayers(t *testing.T, features string) (*App, <-chan string) {
	t.Helper()
	url, got := severalPlayersServer(t, features)
	a := lobbyApp(t)
	a.Connect("Akashi", url)
	awaitDial(t, a)
	pumpUntil(t, a, "joined", func() bool { return a.activeState().sess.Phase() == courtroom.PhaseReady })
	return a, got
}

func awaitFrame(t *testing.T, got <-chan string, want string) {
	t.Helper()
	deadline := time.After(addPlayerTestWait)
	for {
		select {
		case frame := <-got:
			if frame == want {
				return
			}
		case <-deadline:
			t.Fatalf("the server never got %q", want)
		}
	}
}

func TestASecondPlayerGetsItsOwnTab(t *testing.T) {
	a, got := joinSeveralPlayers(t, "FL#several_players#%")
	if !a.canAddPlayer() || !addPlayerChipShown(a) {
		t.Fatal("the server offers more players, and the tab strip must show it")
	}
	a.requestAddPlayer()
	pumpUntil(t, a, "second tab ready", func() bool {
		return len(a.tabs) == 2 && a.activeState().sess.PlayerID == 4 && a.activeState().sess.Phase() == courtroom.PhaseReady
	})
	if a.Screen() != ScreenCharSelect || len(a.activeState().sess.Chars) != 2 || a.activeTab != 1 {
		t.Fatalf("screen %v, %d characters, tab %d", a.Screen(), len(a.activeState().sess.Chars), a.activeTab)
	}
	if label := a.tabChipLabel(1); label != "Akashi" {
		t.Errorf("chip before a character is picked = %q, want the server name", label)
	}
	a.activeState().sess.SendOOC("me", "hi")
	awaitFrame(t, got, "@4#CT#me#hi#%")

	// The first player's tab goes on by itself, and closing the second leaves it connected.
	a.activateTab(0)
	if !a.endsOtherPlayers(a.activeState().conn, a.activeState().playerID) {
		t.Error("closing the first player's tab ends the second, and the question must say so")
	}
	a.closeParkedTab(1)
	awaitFrame(t, got, "@4#RP#%")
	a.activeState().sess.SendOOC("me", "still here")
	awaitFrame(t, got, "CT#me#still here#%")
	if a.endsOtherPlayers(a.activeState().conn, a.activeState().playerID) {
		t.Error("no other player is left")
	}
}

// TestClosingTabNames pins the confirmation wording: closing the first player's tab names the added-player tabs
// that close with it, by character when picked and by player number before that; an added player closes alone.
func TestClosingTabNames(t *testing.T) {
	shared := &connection.Connection{}
	other := &connection.Connection{}
	first := &sessionState{serverName: "Srv", conn: shared, playerID: connection.FirstPlayerID,
		sess: courtroom.NewOfflineSession("Phoenix")}
	first.sess.MyCharID = 0
	added := &sessionState{serverName: "Srv", conn: shared, playerID: 1, isAddedPlayer: true,
		sess: courtroom.NewOfflineSession("Edgeworth")}
	added.sess.MyCharID = 0
	added.sess.PlayerID = 4
	unpicked := &sessionState{serverName: "Srv", conn: shared, playerID: 2, isAddedPlayer: true,
		sess: courtroom.NewOfflineSession("Mia")}
	unpicked.sess.PlayerID = 5
	elsewhere := &sessionState{serverName: "Elsewhere", conn: other, playerID: connection.FirstPlayerID,
		sess: courtroom.NewOfflineSession("Apollo")}
	elsewhere.sess.MyCharID = 0
	elsewhere.sess.PlayerID = 6

	a := newTestApp(t, fullTestApp, nil)
	a.tabs = []*courtTab{{state: first}, {state: added}, {state: unpicked}, {state: elsewhere}}
	names := a.closingTabNames(a.tabs[0])
	if len(names) != 2 || names[0] != "Edgeworth" || names[1] != "player 5" {
		t.Fatalf("closingTabNames(first) = %v, want [Edgeworth player 5]", names)
	}
	if got := a.closingTabNames(a.tabs[1]); got != nil {
		t.Fatalf("closingTabNames(added) = %v, want none", got)
	}
	if got := a.closingTabNames(a.tabs[3]); got != nil {
		t.Fatalf("closingTabNames(other server) = %v, want none", got)
	}
}

func TestASecondPlayerKeepsOtherServersApart(t *testing.T) {
	a, _ := joinSeveralPlayers(t, "FL#several_players#%")
	other := wsTestServer(t)
	a.parkActive()
	a.Connect("Other", other)
	awaitDial(t, a)
	if a.canAddPlayer() || addPlayerChipShown(a) {
		t.Error("the other server offers nothing of the kind")
	}
	a.requestAddPlayer()
	if a.toast.Line(time.Now()) == "" || len(a.tabs) != 2 {
		t.Errorf("expected only a warning, got %q and %d tabs", a.toast.Line(time.Now()), len(a.tabs))
	}
	a.activateTab(0)
	a.requestAddPlayer()
	pumpUntil(t, a, "third tab", func() bool { return len(a.tabs) == 3 })
	if a.activeState().serverName != "Akashi" || a.tabName(1) != "Other" || a.tabs[1].dead {
		t.Errorf("tabs: %q %q, dead %v", a.activeState().serverName, a.tabName(1), a.tabs[1].dead)
	}
	// Closing the first player ends the added one, with a reason, and leaves the other server alone.
	a.activateTab(1)
	a.closeParkedTab(0)
	last := a.tabs[1]
	pumpUntil(t, a, "added player's tab ended", func() bool { return last.dead })
	if reason := friendlyDisconnectReason(last.deadReason); !strings.Contains(reason.friendly, "first player") {
		t.Errorf("reason = %+v", reason)
	}
	if a.activeState().conn == nil || a.activeState().serverName != "Other" {
		t.Error("the other server must stay connected")
	}
}

func TestASecondPlayerNeedsRoomForATab(t *testing.T) {
	a, _ := joinSeveralPlayers(t, "FL#several_players#%")
	a.d.Prefs.Update(func(s *config.Settings) { s.MultiTabCap = 1 })
	for !a.tabsFull() { // the limit has a minimum
		a.tabs = append(a.tabs, &courtTab{state: &sessionState{}})
	}
	a.requestAddPlayer()
	if a.toast.Line(time.Now()) == "" {
		t.Error("expected a warning")
	}
}

// Disconnecting an added player's active tab detaches only that player; the shared connection and its first
// player stay live.
func TestDisconnectAddedPlayerLeavesSharedConnectionAlive(t *testing.T) {
	a, got := joinSeveralPlayers(t, "FL#several_players#%")
	a.requestAddPlayer()
	pumpUntil(t, a, "second player tab ready", func() bool {
		return len(a.tabs) == 2 && a.activeTab == 1 && a.activeState().playerID == 1 && a.activeState().sess.PlayerID == 4
	})
	conn := a.activeState().conn
	firstTab := a.tabs[0]

	a.Disconnect()

	awaitFrame(t, got, "@4#RP#%")
	if st := conn.Status(); st.Phase != connection.Live {
		t.Fatalf("disconnecting an added player ended the shared connection: %+v", st)
	}
	if _, ok := conn.Player(1); ok {
		t.Error("the added player must be removed from the connection")
	}
	if p, ok := conn.Player(connection.FirstPlayerID); !ok || p.Number != 3 {
		t.Errorf("first player after remove = %+v ok=%v, want number 3", p, ok)
	}
	if len(a.tabs) != 1 || a.tabs[0] != firstTab || firstTab.dead {
		t.Fatalf("first player's tab changed or died: %d tabs, dead=%v", len(a.tabs), firstTab.dead)
	}
	// closing the active added-player tab returns to the first player's tab, which still talks over the same
	// live socket.
	if a.activeTab != 0 || a.activeState().conn != conn || a.activeState().playerID != connection.FirstPlayerID {
		t.Fatalf("after closing the added-player tab: active=%d conn=%p player=%d", a.activeTab, a.activeState().conn, a.activeState().playerID)
	}
	a.activeState().sess.SendOOC("me", "still here")
	awaitFrame(t, got, "CT#me#still here#%")
}

// Freezing an added player under the disconnect dialog must not close the shared socket either.
func TestFreezeAddedPlayerDoesNotCloseSharedConnection(t *testing.T) {
	a, got := joinSeveralPlayers(t, "FL#several_players#%")
	a.requestAddPlayer()
	pumpUntil(t, a, "second player tab ready", func() bool {
		return len(a.tabs) == 2 && a.activeTab == 1 && a.activeState().playerID == 1
	})
	conn := a.activeState().conn
	t.Cleanup(conn.Close)

	a.freezeSessionUnderDialog("connection closed")

	awaitFrame(t, got, "@4#RP#%")
	if st := conn.Status(); st.Phase != connection.Live {
		t.Fatalf("freezing an added player closed the shared connection: %+v", st)
	}
	if _, ok := conn.Player(1); ok {
		t.Error("the frozen added player must be removed from the connection")
	}
	if _, ok := conn.Player(connection.FirstPlayerID); !ok {
		t.Error("the first player must stay on the shared connection")
	}
	if a.activeState().conn != nil || !a.tabLayerOpen(disconnectDialogLayerID) {
		t.Errorf("freeze state: conn=%v dialog=%v", a.activeState().conn != nil, a.tabLayerOpen(disconnectDialogLayerID))
	}
}
