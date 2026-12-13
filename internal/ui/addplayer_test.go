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
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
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
		a.pumpConnection()
		a.pumpBackgroundTabs()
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
	pumpUntil(t, a, "joined", func() bool { return a.sess.Phase() == courtroom.PhaseReady })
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
		return len(a.tabs) == 2 && a.sess.PlayerID == 4 && a.sess.Phase() == courtroom.PhaseReady
	})
	if a.screen != ScreenCharSelect || len(a.sess.Chars) != 2 || a.activeTab != 1 {
		t.Fatalf("screen %v, %d characters, tab %d", a.screen, len(a.sess.Chars), a.activeTab)
	}
	if label := a.tabChipLabel(1); label != "Akashi · player 4" {
		t.Errorf("chip = %q", label)
	}
	a.sess.SendOOC("me", "hi")
	awaitFrame(t, got, "@4#CT#me#hi#%")

	// The first player's tab goes on by itself, and closing the second leaves it connected.
	a.activateTab(0)
	if !a.endsOtherPlayers(a.conn) {
		t.Error("closing the first player's tab ends the second, and the question must say so")
	}
	a.closeParkedTab(1)
	awaitFrame(t, got, "@4#RP#%")
	a.sess.SendOOC("me", "still here")
	awaitFrame(t, got, "CT#me#still here#%")
	if a.endsOtherPlayers(a.conn) {
		t.Error("no other player is left")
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
	if a.warnLine == "" || len(a.tabs) != 2 {
		t.Errorf("expected only a warning, got %q and %d tabs", a.warnLine, len(a.tabs))
	}
	a.activateTab(0)
	a.requestAddPlayer()
	pumpUntil(t, a, "third tab", func() bool { return len(a.tabs) == 3 })
	if a.serverName != "Akashi" || a.tabName(1) != "Other" || a.tabs[1].dead {
		t.Errorf("tabs: %q %q, dead %v", a.serverName, a.tabName(1), a.tabs[1].dead)
	}
	// Closing the first player ends the added one, with a reason, and leaves the other server alone.
	a.activateTab(1)
	a.closeParkedTab(0)
	last := a.tabs[1]
	pumpUntil(t, a, "added player's tab ended", func() bool { return last.dead })
	if reason := friendlyDisconnectReason(last.deadReason); !strings.Contains(reason.friendly, "first player") {
		t.Errorf("reason = %+v", reason)
	}
	if a.conn == nil || a.serverName != "Other" {
		t.Error("the other server must stay connected")
	}
}

func TestASecondPlayerNeedsRoomForATab(t *testing.T) {
	a, _ := joinSeveralPlayers(t, "FL#several_players#%")
	a.d.Prefs.Update(func(s *config.Settings) { s.MultiTabCap = 1 })
	for !a.tabsFull() { // the limit has a minimum
		a.tabs = append(a.tabs, &courtTab{})
	}
	a.requestAddPlayer()
	if a.warnLine == "" {
		t.Error("expected a warning")
	}
}

func TestTabTakesACommandHint(t *testing.T) {
	a, _ := joinSeveralPlayers(t, "FL#command_packets#%")
	a.sess.Commands = []courtroom.Command{{Name: "area_lock"}, {Name: "ban"}}
	c := a.ctx
	c.focusID, a.oocInput = "oocmsg", "/ar"
	a.cmdHints.panel = sdl.Rect{W: 1, H: 1} // drawn last frame
	c.tabPressed = true
	a.handleCommandHints()
	if a.oocInput != "/area_lock " || c.tabPressed {
		t.Errorf("line %q, tab still pressed %v", a.oocInput, c.tabPressed)
	}
	// Nothing to take: Tab goes on to the next field as always.
	a.oocInput, c.tabPressed = "hello", true
	a.handleCommandHints()
	if a.oocInput != "hello" || !c.tabPressed {
		t.Errorf("line %q, tab %v", a.oocInput, c.tabPressed)
	}
}
