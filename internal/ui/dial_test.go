package ui

import (
	"github.com/SyntaxNyah/AsyncAO/internal/text/texttest"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/netproxy"
	"github.com/SyntaxNyah/AsyncAO/internal/network"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	uitab "github.com/SyntaxNyah/AsyncAO/internal/tab"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// awaitDial finishes the dial in progress, as a frame does once its result has arrived.
func awaitDial(t *testing.T, a *App) {
	t.Helper()
	d := a.dial
	if d == nil {
		t.Fatal("no dial in progress")
	}
	waitTestAsyncResult(t, d.res)
	a.pollDial()
}

// stalledServer answers no WebSocket handshake until the test ends.
func stalledServer(t *testing.T) string {
	t.Helper()
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(release) })
	return "ws" + strings.TrimPrefix(srv.URL, "http")
}

func lobbyApp(t *testing.T) *App {
	t.Helper()
	a := froomApp(t)
	a.Disconnect()
	return a
}

func TestConnectDoesNotWaitForTheServer(t *testing.T) {
	a := lobbyApp(t)
	a.Connect("Stalled", stalledServer(t))
	if a.dial == nil {
		t.Fatal("Connect must leave a dial in progress")
	}
	if a.activeState().conn != nil || a.activeState().sess != nil || a.Screen() != ScreenLobby {
		t.Fatalf("nothing may change until the dial finishes: conn=%v sess=%v screen=%v", a.activeState().conn, a.activeState().sess, a.Screen())
	}
	a.pollDial()
	if a.dial == nil {
		t.Fatal("a poll with no result must keep waiting")
	}
}

func TestDialResultOpensTheSession(t *testing.T) {
	a := lobbyApp(t)
	url := wsTestServer(t)
	a.Connect("Test Server", url)
	awaitDial(t, a)
	if a.activeState().conn == nil || a.activeState().sess == nil || a.Screen() != ScreenCharSelect || a.activeState().serverKey != url {
		t.Fatalf("conn=%v sess=%v screen=%v key=%q", a.activeState().conn, a.activeState().sess, a.Screen(), a.activeState().serverKey)
	}
	if a.dial != nil {
		t.Error("the finished dial must be cleared")
	}
}

func TestCancelDialLeavesTheLobbyAlone(t *testing.T) {
	a := lobbyApp(t)
	a.Connect("Stalled", stalledServer(t))
	a.cancelDial()
	a.pollDial()
	if a.dial != nil || a.activeState().conn != nil || a.Screen() != ScreenLobby || a.connErr != "" {
		t.Fatalf("dial=%v conn=%v screen=%v err=%q", a.dial, a.activeState().conn, a.Screen(), a.connErr)
	}
}

func TestDialingAnotherServerReplacesTheDial(t *testing.T) {
	a := lobbyApp(t)
	a.Connect("Stalled", stalledServer(t))
	url := wsTestServer(t)
	a.Connect("Test Server", url)
	awaitDial(t, a)
	if a.activeState().serverKey != url {
		t.Errorf("connected to %q, want the later choice %q", a.activeState().serverKey, url)
	}
}

func TestDialingTheSameServerKeepsTheDial(t *testing.T) {
	a := lobbyApp(t)
	url := stalledServer(t)
	a.Connect("Stalled", url)
	first := a.dial
	a.Connect("Stalled", url)
	if a.dial != first {
		t.Error("a second click must not restart the handshake")
	}
}

func TestTabRestoreDialsOneAtATime(t *testing.T) {
	a := lobbyApp(t)
	a.restoreQueue = []config.OpenTab{{Name: "A", URL: stalledServer(t)}, {Name: "B", URL: stalledServer(t)}}
	a.pumpTabRestore()
	first := a.dial
	a.pumpTabRestore()
	if a.dial != first || len(a.restoreQueue) != 1 {
		t.Errorf("the second tab must wait for the first: queue=%d", len(a.restoreQueue))
	}
}

// The "+" button opens another tab, also on a server that has one. Without it, joining goes to the open tab.
func TestThePlusButtonJoinsTheSameServerAgain(t *testing.T) {
	a := lobbyApp(t)
	url := wsTestServer(t)
	a.joinServer("Test Server", url)
	awaitDial(t, a)
	if len(a.tabs) != 1 || a.activeTab != 0 {
		t.Fatalf("%d tabs, active %d", len(a.tabs), a.activeTab)
	}
	browse := func(at sdl.Rect) {
		clickAt(a.ctx, at.X+tabChipGapX, at.Y+at.H/2)
		a.handleTabBar(testListW, testListH)
	}
	tabs, _ := a.tabBarRects(testListW, testListH)
	browse(tabs[0]) // a look at the list from the open tab
	a.joinServer("Test Server", url)
	if a.dial != nil || a.activeTab != 0 {
		t.Fatalf("joining from the list must go to the open tab (active %d)", a.activeTab)
	}

	_, plus := a.tabBarRects(testListW, testListH)
	browse(plus)
	a.joinServer("Test Server", url)
	awaitDial(t, a)
	if len(a.tabs) != 2 || a.activeTab != 1 || a.tabKey(0) != url || a.tabKey(1) != url {
		t.Errorf("%d tabs, active %d, want a second one on the same server", len(a.tabs), a.activeTab)
	}
	defer a.closeParkedTab(0)
	if a.lobby.isForNewTab {
		t.Error("the next look at the list must go to open tabs again")
	}
}

// restoring a remembered tab asks the server for its added players again with AP after the first player is back.
func TestRestoreAsksAddedPlayersAgain(t *testing.T) {
	url, got := severalPlayersServer(t, "FL#several_players#%")
	a := lobbyApp(t)
	a.restoreQueue = []config.OpenTab{{Name: "Akashi", URL: url, AddedPlayers: 2}}
	a.pumpTabRestore()
	awaitDial(t, a)

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		a.dispatchConnection()
		a.dispatchBackgroundConnections()
		if len(a.tabs) == 3 && a.activeState().sess != nil && a.activeState().sess.Phase() == courtroom.PhaseReady {
			break
		}
		time.Sleep(time.Millisecond)
	}
	// At least the first player's restored tab and the two re-asked added players must exist.
	if len(a.tabs) != 3 {
		t.Fatalf("restored tabs = %d, want 1 first player + 2 added players", len(a.tabs))
	}
	frames := 0
	for {
		select {
		case f := <-got:
			if strings.HasSuffix(f, "AP#%") {
				frames++
			}
			continue
		default:
		}
		break
	}
	if frames < 2 {
		t.Errorf("server saw %d AP requests, want 2 for the restored added players", frames)
	}
}

// Explicit Back to lobby must land on the lobby with the active tab closed and consume the deliberate-close intent,
// even when other tabs stay open (the return-to-previous rule does not apply to that explicit choice).
func TestDisconnectGoesToLobbyAndConsumesIntent(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	first := &courtTab{state: &sessionState{serverName: "Srv", serverKey: "ws://srv.example"}}
	second := &courtTab{state: &sessionState{serverName: "Srv", serverKey: "ws://srv.example"}}
	a.tabs = []*courtTab{first, second}
	a.activeTab = 1
	// A previous tab is in the return history: an explicit Back to lobby still lands on the lobby.
	a.tabHistory = []*courtTab{first}
	a.deliberateClose = true

	a.disconnectToLobby()

	if a.Screen() != ScreenLobby || len(a.tabs) != 1 || a.activeTab != -1 {
		t.Fatalf("explicit Disconnect: screen=%v tabs=%d active=%d, want lobby with the other tab left open", a.Screen(), len(a.tabs), a.activeTab)
	}
	if a.deliberateClose {
		t.Error("deliberateClose must be consumed by the teardown it applies to")
	}
}

// liveApp builds a full headless App with a real software renderer, texture store and network client, so a live
// connection can create real rooms (the live-test-only fixture; the regular unit fixtures stay store-less).
func liveApp(t *testing.T) *App {
	t.Helper()
	ren, cleanup := newCaptureHarness(t)
	a := newTestApp(t, fullTestApp, nil)
	ctx, err := uikit.NewCtx(ren, nil, texttest.New(t))
	if err != nil {
		cleanup()
		t.Skipf("Ctx unavailable: %v", err)
	}
	a.ctx = ctx
	store, err := render.NewTextureStoreBudget(ren, 0)
	if err != nil {
		cleanup()
		t.Skipf("texture store unavailable: %v", err)
	}
	a.d.Store = store
	a.d.Viewport = render.NewViewport(store, false)
	ensureTestAsyncResult(a, &a.activeScreen().charINIres)
	client := network.NewClientNotFoundTTL(0, netproxy.Direct())
	addAssets(t, a, client)
	a.d.Client = client
	t.Cleanup(func() {
		store.Purge()
		cleanup()
	})
	return a
}

// TestLiveAkashiHeadless drives the headless client against a real Akashi server (set AKASHI_WS_URL to run, e.g.
// ws://127.0.0.1:27116): connect, handshake, character select, OOC and IC send, and the server echo landing in the
// tab's logs. Skipped in normal test runs.
func TestLiveAkashiHeadless(t *testing.T) {
	url := os.Getenv("AKASHI_WS_URL")
	if url == "" {
		t.Skip("set AKASHI_WS_URL to run against a live Akashi server")
	}
	a := liveApp(t)
	a.Connect("Akashi", url)
	awaitDial(t, a)
	if a.activeState().conn == nil {
		t.Fatalf("connect: no connection attached (connErr=%q)", a.connErr)
	}

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		a.dispatchConnection()
		if s := a.activeState().sess; s != nil && s.Phase() == courtroom.PhaseReady {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if s := a.activeState().sess; s == nil || s.Phase() != courtroom.PhaseReady {
		t.Fatalf("handshake did not reach ready: %+v", a.activeState().sess)
	}
	if len(a.activeState().sess.Chars) == 0 {
		t.Fatal("real server sent no character list")
	}

	a.pickCharacter(0)
	deadline = time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		a.dispatchConnection()
		a.pollCharINI()
		if a.Screen() == ScreenCourtroom && a.activeState().room != nil {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if a.Screen() != ScreenCourtroom || a.activeState().room == nil {
		t.Fatalf("character pick did not enter the courtroom: screen=%v", a.Screen())
	}

	// OOC through the tab's own send builder, then wait for the server echo in the tab's OOC log.
	tb, commit := a.tabForSendState(a.activeState())
	if tb == nil {
		t.Fatal("no tab model for the active session")
	}
	tb.Draft.OOCName = "Headless"
	tb.Draft.OOC = "live-ooc-line"
	if !tb.SendOOC() {
		t.Fatal("SendOOC returned false")
	}
	// IC with the default idle emote.
	tb.Draft.IC = "live-ic-line"
	tb.Draft.ICPreanim = true
	if !tb.SendIC(uitab.SendICOptions{Emote: courtroom.Emote{Anim: "normal", Preanim: "-", DeskMod: protocol.DeskShow}}) {
		t.Fatal("SendIC returned false")
	}
	commit()

	deadline = time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		a.dispatchConnection()
		a.pollCharINI()
		logs := a.activeState().logsRef()
		if strings.Contains(strings.Join(oocTexts(logs), "\n"), "live-ooc-line") &&
			strings.Contains(strings.Join(icTexts(logs), "\n"), "live-ic-line") {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("server echo did not land in the logs: ooc=%v ic=%v", oocTexts(a.activeState().logsRef()), icTexts(a.activeState().logsRef()))
}
