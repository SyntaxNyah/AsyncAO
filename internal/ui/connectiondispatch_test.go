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
	a.conn = conn
	a.playerID = 1
	a.serverName, a.serverKey = "Shared", url
	bgSess := courtroom.NewOfflineSession(bgChar)
	bgSess.MyCharID = 0
	bgState := &sessionState{serverName: "Shared", serverKey: url, conn: conn, playerID: connection.FirstPlayerID, sess: bgSess}
	act := a.sessionState
	act.serverName, act.serverKey = "Shared", url
	act.conn = conn
	act.playerID = 1
	act.isAddedPlayer = true
	act.sess = courtroom.NewOfflineSession(activeChar)
	act.sess.MyCharID = 0
	a.sess = act.sess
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
	if !strings.Contains(strings.Join(a.oocLog, "\n"), "[MOD CALL] [101] Maya called a mod") {
		t.Errorf("active tab log lacks the modcall: %v", a.oocLog)
	}
	if !strings.Contains(strings.Join(bg.oocLog, "\n"), "[MOD CALL] [101] Maya called a mod") {
		t.Errorf("background tab log lacks the modcall: %v", bg.oocLog)
	}
}

// AO2's guard silences only the modcall sound/flash; the shared connection's auto-clip must still fire once.
func TestSharedConnModcallGuardStillClipsOnce(t *testing.T) {
	a, conn := sharedConnApp(t, "Phoenix", "Edgeworth")
	writes := captureModcallClips(t)
	a.modcallGuard = true
	bg := a.tabs[0].state

	a.handleConnectionPacket(conn, protocol.NewPacket("ZZ", "[102] Guarded mod call"), []connection.PlayerID{0, 1})

	if *writes != 1 {
		t.Errorf("guarded modcall clip writes = %d, want 1", *writes)
	}
	if a.ctx.flashCount != 0 {
		t.Errorf("modcallGuard must silence the alert flash, got %d", a.ctx.flashCount)
	}
	if !strings.Contains(strings.Join(a.oocLog, "\n"), "[MOD CALL] [102] Guarded mod call") ||
		!strings.Contains(strings.Join(bg.oocLog, "\n"), "[MOD CALL] [102] Guarded mod call") {
		t.Error("both tabs must still log the guarded modcall")
	}
}

// A friend message fires the friend alert once per packet on a shared connection, while both tabs log the message.
func TestSharedConnFriendAlertFiresOnceAndLogsBoth(t *testing.T) {
	a, conn := sharedConnApp(t, "Phoenix", "Edgeworth")
	a.d.Prefs.SetServerFriends(a.serverKey, []string{"Miles"})
	a.d.Prefs.Update(func(sn *config.Settings) { sn.FriendNotify = true })
	bg := a.tabs[0].state

	a.handleConnectionPacket(conn, icMS("Miles", "Hm."), []connection.PlayerID{0, 1})

	if a.ctx.flashCount != 1 {
		t.Errorf("friend alert flash count = %d, want 1", a.ctx.flashCount)
	}
	if !strings.Contains(a.warnLine, "Miles just spoke") {
		t.Errorf("friend alert missing: %q", a.warnLine)
	}
	if len(a.icLog) != 1 || !strings.Contains(a.icLog[0].text, "Hm.") {
		t.Errorf("active tab IC log = %+v, want the friend's message", a.icLog)
	}
	if len(bg.icLog) != 1 || !strings.Contains(bg.icLog[0].text, "Hm.") {
		t.Errorf("background tab IC log = %+v, want the friend's message", bg.icLog)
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
	if len(a.oocLog) == 0 || len(bg.oocLog) == 0 {
		t.Fatalf("OOC must still log on both tabs: active=%v bg=%v", a.oocLog, bg.oocLog)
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
	if len(a.oocLog) == 0 || len(bg.oocLog) == 0 {
		t.Fatalf("OOC must still log on both tabs: active=%v bg=%v", a.oocLog, bg.oocLog)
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
			pumpUntil(t, a, "joined", func() bool { return a.sess != nil && a.sess.Phase() == courtroom.PhaseReady })
			a.requestAddPlayer()
			pumpUntil(t, a, "second player tab", func() bool {
				return len(a.tabs) == 2 && a.activeTab == 1 && a.sess.PlayerID == 4 && a.sess.Phase() == courtroom.PhaseReady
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
	pumpUntil(t, a, "joined", func() bool { return a.sess != nil && a.sess.Phase() == courtroom.PhaseReady })
	a.requestAddPlayer()
	pumpUntil(t, a, "second player tab", func() bool {
		return len(a.tabs) == 2 && a.activeTab == 1 && a.sess.PlayerID == 4 && a.sess.Phase() == courtroom.PhaseReady
	})
	shared := a.conn

	send <- "KK#afk#%"
	deadline := time.Now().Add(addPlayerTestWait)
	for a.conn != nil {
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
