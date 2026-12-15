package ui

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/connection"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/netproxy"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
)

// sharedConnApp builds an App with two players on one connection: player 0 (background, bgChar) and player 1 (the
// active added player, activeChar). Packets are routed through handleConnectionPacket with the real recipient order.
func sharedConnApp(t *testing.T, bgChar, activeChar string) (*App, *connection.Connection) {
	t.Helper()
	url := wsTestServer(t)
	conn, err := connection.Dial(context.Background(), netproxy.Direct(), connection.Config{
		Address: url, Name: "Shared", HDID: "h",
	})
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	t.Cleanup(conn.Close)

	a := testTabApp(t)
	a.d.Audio = &render.Audio{} // disabled device: alert calls are safe no-ops
	a.activeState().conn = conn
	a.activeState().playerID = 1
	a.activeState().serverName, a.activeState().serverKey = "Shared", url
	bgSess := courtroom.NewOfflineSession(bgChar)
	bgSess.MyCharID = 0
	bgState := &sessionState{serverName: "Shared", serverKey: url, conn: conn, playerID: connection.FirstPlayerID, sess: bgSess}
	act := a.activeState()
	act.serverName, act.serverKey = "Shared", url
	act.conn = conn
	act.playerID = 1
	act.isAddedPlayer = true
	act.sess = courtroom.NewOfflineSession(activeChar)
	act.sess.MyCharID = 0
	a.activeState().sess = act.sess
	a.tabs = []*courtTab{{state: bgState}, {state: act}}
	a.activeTab = 1
	return a, conn
}

// icMS builds a minimal valid MS packet from charName with body text.
func icMS(charName, text string) protocol.Packet {
	fields := make([]string, protocol.MSMinimum)
	for i := range fields {
		fields[i] = "0"
	}
	fields[protocol.MSCharName] = charName
	fields[protocol.MSEmote] = "normal"
	fields[protocol.MSMessage] = text
	fields[protocol.MSSide] = "wit"
	fields[protocol.MSCharID] = "-1"
	return protocol.NewPacket("MS", fields...)
}

// captureModcallClips replaces the clip writer for one test and returns the write count.
func captureModcallClips(t *testing.T) *int {
	t.Helper()
	oldRoot, oldWrite := modcallClipRoot, writeModcallClip
	root := t.TempDir()
	modcallClipRoot = func() string { return root }
	count := 0
	writeModcallClip = func(_, _, _ string, _ []string) { count++ }
	t.Cleanup(func() {
		modcallClipRoot, writeModcallClip = oldRoot, oldWrite
	})
	return &count
}

// A modcall on a shared connection plays the active tab's sound/flash even though the background player is the first
// recipient and already took the once-per-packet toast/clip alert. Both tabs still log the call.
func TestSharedConnModcallAlertsActiveAndLogsEveryTab(t *testing.T) {
	a, conn := sharedConnApp(t, "Phoenix", "Edgeworth")
	writes := captureModcallClips(t)
	bg := a.tabs[0].state

	a.handleConnectionPacket(conn, protocol.NewPacket("ZZ", "[101] Maya called a mod"), []connection.PlayerID{0, 1})

	if *writes != 1 {
		t.Fatalf("modcall clip writes = %d, want exactly 1", *writes)
	}
	if a.ctx.flashCount != 1 {
		t.Errorf("active modcall flash count = %d, want 1 (background first must not silence the active alert)", a.ctx.flashCount)
	}
	if !strings.Contains(a.warnLine, "Modcall clip saved") {
		t.Errorf("modcall clip did not warn: %q", a.warnLine)
	}
	if !strings.Contains(strings.Join(oocTexts(a.logs()), "\n"), "[MOD CALL] [101] Maya called a mod") {
		t.Errorf("active tab log lacks the modcall: %v", oocTexts(a.logs()))
	}
	if !strings.Contains(strings.Join(oocTexts(bg.logsRef()), "\n"), "[MOD CALL] [101] Maya called a mod") {
		t.Errorf("background tab log lacks the modcall: %v", oocTexts(bg.logsRef()))
	}
}

// AO2's guard silences only the modcall sound/flash; the shared connection's auto-clip must still fire once.
func TestSharedConnModcallGuardStillClipsOnce(t *testing.T) {
	a, conn := sharedConnApp(t, "Phoenix", "Edgeworth")
	writes := captureModcallClips(t)
	a.activeState().modcallGuard = true
	bg := a.tabs[0].state

	a.handleConnectionPacket(conn, protocol.NewPacket("ZZ", "[102] Guarded mod call"), []connection.PlayerID{0, 1})

	if *writes != 1 {
		t.Errorf("guarded modcall clip writes = %d, want 1", *writes)
	}
	if a.ctx.flashCount != 0 {
		t.Errorf("modcallGuard must silence the alert flash, got %d", a.ctx.flashCount)
	}
	if !strings.Contains(strings.Join(oocTexts(a.logs()), "\n"), "[MOD CALL] [102] Guarded mod call") ||
		!strings.Contains(strings.Join(oocTexts(bg.logsRef()), "\n"), "[MOD CALL] [102] Guarded mod call") {
		t.Error("both tabs must still log the guarded modcall")
	}
}

// An OOC mention of the active added player's character must alert even though the background first player's name
// does not match; the background player must not consume the connection's alert gate.
func TestSharedConnCallwordReachesActivePlayerMention(t *testing.T) {
	a, conn := sharedConnApp(t, "Phoenix", "Edgeworth")
	a.d.Prefs.Update(func(sn *config.Settings) {
		sn.MentionSelf = true
		sn.CallwordsOOC = true
	})
	bg := a.tabs[0].state

	a.handleConnectionPacket(conn, protocol.NewPacket("CT", "Mod", "Hello Edgeworth", "0"), []connection.PlayerID{0, 1})

	if !strings.Contains(a.warnLine, "Mentioned by name: Edgeworth") {
		t.Errorf("active added player's mention alert lost: warnLine=%q", a.warnLine)
	}
	if a.ctx.flashCount != 1 {
		t.Errorf("mention alert flash count = %d, want 1", a.ctx.flashCount)
	}
	if len(a.logs().OOC()) == 0 || len(bg.logsRef().OOC()) == 0 {
		t.Fatalf("OOC must still log on both tabs: active=%v bg=%v", oocTexts(a.logs()), oocTexts(bg.logsRef()))
	}
}

// When one packet mentions both players, the callword/mention alert fires only once (the first matching tab wins) and
// still logs on every tab.
func TestSharedConnCallwordMentionFiresOnce(t *testing.T) {
	a, conn := sharedConnApp(t, "Phoenix", "Edgeworth")
	a.d.Prefs.Update(func(sn *config.Settings) {
		sn.MentionSelf = true
		sn.CallwordsOOC = true
	})
	bg := a.tabs[0].state

	a.handleConnectionPacket(conn, protocol.NewPacket("CT", "Mod", "Phoenix and Edgeworth", "0"), []connection.PlayerID{0, 1})

	if a.ctx.flashCount != 1 {
		t.Errorf("mention alert fired %d times, want once", a.ctx.flashCount)
	}
	if !strings.Contains(a.warnLine, "Phoenix") || strings.Contains(a.warnLine, "Edgeworth") {
		t.Errorf("mention alert must be the first matching tab's once: %q", a.warnLine)
	}
	if len(a.logs().OOC()) == 0 || len(bg.logsRef().OOC()) == 0 {
		t.Fatalf("OOC must still log on both tabs: active=%v bg=%v", oocTexts(a.logs()), oocTexts(bg.logsRef()))
	}
}

// controllableMultiServer is the several-players server with a channel the test can use to push frames (kick/ban).
func controllableMultiServer(t *testing.T) (url string, got <-chan string, send chan<- string) {
	t.Helper()
	in := make(chan string, 64)
	out := make(chan string, 64)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = ws.CloseNow() }()
		ctx := r.Context()
		go func() {
			for {
				select {
				case frame := <-out:
					if err := ws.Write(ctx, websocket.MessageText, []byte(frame)); err != nil {
						return
					}
				case <-ctx.Done():
					return
				}
			}
		}()
		for _, frame := range []string{"ID#3#akashi#x#%", "FL#several_players#%", "SC#Phoenix#Edgeworth#%", "DONE#%"} {
			out <- frame
		}
		next := 4
		for {
			_, data, err := ws.Read(ctx)
			if err != nil {
				close(in)
				return
			}
			in <- string(data)
			if strings.HasSuffix(string(data), "AP#%") {
				id := string(rune('0' + next))
				next++
				out <- "@3#AP#" + id + "#%"
				out <- "@" + id + "#DONE#%"
			}
		}
	}))
	t.Cleanup(srv.Close)
	return "ws" + strings.TrimPrefix(srv.URL, "http"), in, out
}

// A background kick/ban on a shared connection detaches every shared tab's conn and lets allocateTab reap them
// instead of counting the dead tabs against the cap.
func TestBackgroundKickOnSharedConnClearsConnAndReapsTabs(t *testing.T) {
	for _, tc := range []struct {
		name, frame, wantReason string
	}{
		{"kick", "KK#afk#%", "Kicked: afk"},
		{"ban", "KB#ban#%", "Banned: ban"},
		{"destruct", "BD#gone#%", "Banned: gone"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			url, _, send := controllableMultiServer(t)
			a := lobbyApp(t)
			a.Connect("Multi", url)
			awaitDial(t, a)
			pumpUntil(t, a, "joined", func() bool {
				return a.activeState().sess != nil && a.activeState().sess.Phase() == courtroom.PhaseReady
			})
			a.requestAddPlayer()
			pumpUntil(t, a, "second player tab", func() bool {
				return len(a.tabs) == 2 && a.activeTab == 1 && a.activeState().sess.PlayerID == 4 && a.activeState().sess.Phase() == courtroom.PhaseReady
			})
			shared := a.tabs[0].state.conn
			if shared == nil || a.tabs[1].state.conn != shared {
				t.Fatal("setup: both players must share one connection")
			}
			// Move to another server so both shared players are background tabs when the kick lands.
			a.parkActive()
			a.Connect("Other", wsTestServer(t))
			awaitDial(t, a)
			if len(a.tabs) != 3 || a.activeTab != 2 {
				t.Fatalf("setup: tabs=%d active=%d", len(a.tabs), a.activeTab)
			}
			a.d.Prefs.Update(func(sn *config.Settings) { sn.MultiTabCap = 2 })

			send <- tc.frame
			deadline := time.Now().Add(addPlayerTestWait)
			for !(a.tabs[0].dead && a.tabs[1].dead) {
				if time.Now().After(deadline) {
					t.Fatalf("background players never died: dead=%v/%v", a.tabs[0].dead, a.tabs[1].dead)
				}
				a.dispatchBackgroundConnections()
				time.Sleep(2 * time.Millisecond)
			}
			for i := 0; i < 2; i++ {
				tab := a.tabs[i]
				if tab.deadReason != tc.wantReason {
					t.Errorf("tab %d deadReason = %q, want %q", i, tab.deadReason, tc.wantReason)
				}
				if tab.state.conn != nil {
					t.Errorf("dead tab %d kept its connection reference", i)
				}
			}
			if a.tabs[2].dead || a.tabs[2].state.conn == nil {
				t.Error("the other server's active tab must stay alive")
			}
			if a.tabsFull() {
				t.Fatal("dead tabs with nil conn must not count against the tab cap")
			}
			if !a.allocateTab() {
				t.Fatal("allocateTab must reap the dead shared tabs and succeed")
			}
			if len(a.tabs) != 2 {
				t.Fatalf("tabs after reap = %d, want 2 (other server + new tab)", len(a.tabs))
			}
		})
	}
}

// A kick while the added player is active tears that tab down to the lobby, leaves the background first player
// latched dead without its conn reference, and closes the ended socket.
func TestActiveAddedKickDetachesBackgroundFirstPlayer(t *testing.T) {
	url, _, send := controllableMultiServer(t)
	a := lobbyApp(t)
	a.Connect("Multi", url)
	awaitDial(t, a)
	pumpUntil(t, a, "joined", func() bool {
		return a.activeState().sess != nil && a.activeState().sess.Phase() == courtroom.PhaseReady
	})
	a.requestAddPlayer()
	pumpUntil(t, a, "second player tab", func() bool {
		return len(a.tabs) == 2 && a.activeTab == 1 && a.activeState().sess.PlayerID == 4 && a.activeState().sess.Phase() == courtroom.PhaseReady
	})
	shared := a.activeState().conn

	send <- "KK#afk#%"
	deadline := time.Now().Add(addPlayerTestWait)
	for a.activeState().conn != nil {
		if time.Now().After(deadline) {
			t.Fatal("active added player never disconnected on kick")
		}
		a.dispatchConnection()
		time.Sleep(2 * time.Millisecond)
	}
	if st := shared.Status(); st.Phase != connection.Ended || st.Reason != connection.Kicked {
		t.Fatalf("shared conn status = %+v, want Ended/Kicked", st)
	}
	if len(a.tabs) != 1 {
		t.Fatalf("tabs after active added kick = %d, want only the first player's", len(a.tabs))
	}
	bg := a.tabs[0]
	if !bg.dead || bg.deadReason != "Kicked: afk" {
		t.Errorf("background first player dead=%v reason=%q", bg.dead, bg.deadReason)
	}
	if bg.state.conn != nil {
		t.Error("background first player kept its conn reference after the shared connection was kicked")
	}
}

// a background tab's transport drop writes the reason into its OOC log.
func TestBackgroundTransportDropWritesReasonToOOCLog(t *testing.T) {
	a, tab := behindTab(t)
	conn := &connection.Connection{}
	tab.state.conn = conn
	a.markConnectionTabsEnded(conn, "connection closed")
	log := strings.Join(oocTexts(tab.state.logsRef()), "\n")
	if !strings.Contains(log, "connection closed") && !strings.Contains(log, "disconnected") {
		t.Errorf("background transport drop wrote no reason to the OOC log: %q", log)
	}
}

// an active-tab drop with automatic reconnect on still shows the player why, over the frozen courtroom, while
// the connection retries by itself; the dialog closes when the retry lands.
func TestActiveDropWithAutoReconnectFreezesUnderDialog(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		_ = ws.Close(websocket.StatusNormalClosure, "server going away")
	}))
	t.Cleanup(srv.Close)
	url := "ws" + strings.TrimPrefix(srv.URL, "http")

	conn, err := connection.Dial(context.Background(), netproxy.Direct(), connection.Config{
		Address: url, Name: "Test Server", HDID: "h", AutoReconnect: true,
	})
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	t.Cleanup(conn.Close)

	a := froomApp(t)
	a.d.Viewport = render.NewStageView(nil, false)
	a.activeState().serverName, a.activeState().serverKey = "Test Server", url
	a.activeState().conn = conn
	a.activeState().sess = courtroom.NewSession(a.senderFor(conn, connection.FirstPlayerID), "h")
	a.activeState().room = courtroom.NewCourtroom(courtroom.URLBuilder{}, nil, nil, a.activeState().sess, courtroom.NopAudio{})
	a.screen = ScreenCourtroom
	a.tabs = []*courtTab{{state: a.activeState()}}
	a.activeTab = 0

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		a.dispatchActiveConnection()
		if conn.Status().Phase == connection.Reconnecting {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if conn.Status().Phase != connection.Reconnecting {
		t.Fatalf("setup: connection phase = %v, want Reconnecting", conn.Status().Phase)
	}
	if !a.activeScreen().disconnectDlg.open {
		t.Error("an active drop with auto-reconnect on must show the reason over the frozen courtroom")
	}
	if a.screen != ScreenCourtroom || a.activeState().room == nil || a.activeState().sess == nil {
		t.Error("the courtroom must stay frozen under the dialog")
	}
	if !conn.AutoReconnects() || a.activeState().conn != conn {
		t.Error("the connection and tab must stay armed for the automatic retry")
	}
}

// background players sharing the active tab's connection get a fixed number of packets per frame too; the rest
// are deferred and handled on later frames, while the active tab keeps handling everything.
func TestActiveConnectionBudgetsBackgroundPlayers(t *testing.T) {
	const frames = 150
	conn := &connection.Connection{}
	a := testTabApp(t)
	bgState := &sessionState{serverName: "Shared", serverKey: "ws://shared", conn: conn,
		playerID: connection.FirstPlayerID, sess: courtroom.NewOfflineSession("Phoenix")}
	act := &sessionState{serverName: "Shared", serverKey: "ws://shared", conn: conn, playerID: 1,
		sess: courtroom.NewOfflineSession("Edgeworth")}
	a.tabs = []*courtTab{{state: bgState}, {state: act}}
	a.activeTab = 1
	a.resetPacketWork(conn)

	for i := range frames {
		p := protocol.NewPacket("CT", "Mod", fmt.Sprintf("msg%d", i), "0")
		if !a.handleConnectionPacket(conn, p, []connection.PlayerID{0, 1}) {
			t.Fatalf("packet %d declined while the backlog still has room", i)
		}
	}
	if got := len(act.logsRef().OOC()); got != frames {
		t.Fatalf("active tab handled %d packets, want all %d", got, frames)
	}
	bg := len(bgState.logsRef().OOC())
	if bg > connectionDispatchBudget {
		t.Errorf("background player handled %d packets in one frame, want at most %d", bg, connectionDispatchBudget)
	}
	if bg == 0 {
		t.Error("background player handled no packets at all")
	}

	// The next frame drains deferred packets within the budget.
	a.resetPacketWork(conn)
	a.drainDeferredForConnection(conn)
	if got := len(bgState.logsRef().OOC()); got <= bg || got > 2*connectionDispatchBudget {
		t.Errorf("next frame background count = %d, want more than %d and at most %d", got, bg, 2*connectionDispatchBudget)
	}
}
