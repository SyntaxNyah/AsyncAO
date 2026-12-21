package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
)

// TestMacroQueuePacing pins the engine: lines send in order on the
// macroLineDelay cadence (prompt-style flows need the gap), never early,
// and the queue is bounded.
func TestMacroQueuePacing(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.activeState().sess = courtroom.NewOfflineSession() // swallows sends
	t0 := time.Now()
	a.frameNow = t0

	a.queueOOCLines([]string{"/login", "user pass", "/tsundere 1"})
	if len(a.activeState().oocQueue) != 3 {
		t.Fatalf("queued %d lines, want 3", len(a.activeState().oocQueue))
	}

	a.processOOCQueue() // t0: only the first line is due
	if len(a.activeState().oocQueue) != 2 {
		t.Fatalf("at t0 exactly one line must send, %d left", len(a.activeState().oocQueue))
	}
	a.frameNow = t0.Add(macroLineDelay)
	a.processOOCQueue() // still inside oocSendMinGap — nothing may leave yet
	if len(a.activeState().oocQueue) != 2 {
		t.Fatalf("a send inside oocSendMinGap must be held back, %d left", len(a.activeState().oocQueue))
	}
	a.frameNow = t0.Add(oocSendMinGap)
	a.processOOCQueue()
	if len(a.activeState().oocQueue) != 1 {
		t.Fatalf("at t0+oocSendMinGap the second line must send, %d left", len(a.activeState().oocQueue))
	}
	a.frameNow = t0.Add(2 * oocSendMinGap)
	a.processOOCQueue()
	if len(a.activeState().oocQueue) != 0 {
		t.Fatalf("the last line must send one gap later, %d left", len(a.activeState().oocQueue))
	}

	// Bound: spamming can't grow past macroQueueCap.
	var many []string
	for i := 0; i < macroQueueCap+10; i++ {
		many = append(many, "/spam")
	}
	a.queueOOCLines(many)
	if len(a.activeState().oocQueue) > macroQueueCap {
		t.Fatalf("queue exceeded cap: %d > %d", len(a.activeState().oocQueue), macroQueueCap)
	}
}

// TestOOCQueueNeverBursts pins the minimized-disconnect fix.
//
// The live-roster poll used to queue a /gas OOC command every 3 seconds.
// Its producer ran in App.Background (which DOES run while the window is
// minimized); the drain used to run only in Frame (which does NOT). So the
// queue filled for the whole occlusion and then flushed every due entry in one
// pass on the first restored frame. That timed producer is now DELETED outright
// (liveroster.go, 2026-08-08) — this pins the drain-side half, which still guards
// every remaining producer: macros, auto-login, and the manual roster fetches.
// Servers count OOC per IP — Nyathena kicks
// at 4/s (and at message_rate_limit ≈ 1.4/s) via KickForRateLimit, which closes
// the socket synchronously while its explanation is still queued, so the client
// saw a bare close with no reason.
//
// However long the drain is stalled, a single call must release at most ONE
// line, and clearing a backlog must take one oocSendMinGap per line.
func TestOOCQueueNeverBursts(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.activeState().sess = courtroom.NewOfflineSession() // swallows sends
	t0 := time.Now()
	a.frameNow = t0

	const backlog = 8
	var lines []string
	for i := 0; i < backlog; i++ {
		lines = append(lines, "/gas")
	}
	a.queueOOCLines(lines)
	if len(a.activeState().oocQueue) != backlog {
		t.Fatalf("queued %d, want %d", len(a.activeState().oocQueue), backlog)
	}

	// The pathological frame: the drain was stalled for minutes, so every entry
	// is long past due. Exactly one line may leave.
	a.frameNow = t0.Add(5 * time.Minute)
	a.processOOCQueue()
	if got := backlog - len(a.activeState().oocQueue); got != 1 {
		t.Fatalf("a stalled drain released %d lines in one pass, want 1 (this is the flood-kick bug)", got)
	}

	// And the backlog clears at one line per gap, never faster.
	for i := 1; i < backlog; i++ {
		a.frameNow = t0.Add(5*time.Minute + time.Duration(i)*oocSendMinGap)
		a.processOOCQueue()
		if want := backlog - i - 1; len(a.activeState().oocQueue) != want {
			t.Fatalf("after %d gaps: %d queued, want %d", i, len(a.activeState().oocQueue), want)
		}
	}
}

// TestFetchRosterDoesNotStackDuplicates pins the other half of the same bug: a
// stalled drain must not let repeated fetches pile identical /gas commands into the
// queue, or clearing the backlog re-creates the burst. The 3-second automatic poll
// this was written against is deleted; the de-dup still matters, because a person
// can hammer the Players panel's refresh.
func TestFetchRosterDoesNotStackDuplicates(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.activeState().sess = courtroom.NewOfflineSession()
	t0 := time.Now()
	a.frameNow = t0

	a.fetchRoster()
	if len(a.activeState().oocQueue) != 1 {
		t.Fatalf("first fetch queued %d, want 1", len(a.activeState().oocQueue))
	}
	// Press repeatedly with the drain stalled — the queue must not grow.
	const pressGap = time.Second
	for i := 1; i <= 20; i++ {
		a.frameNow = t0.Add(time.Duration(i) * pressGap)
		a.fetchRoster()
	}
	if len(a.activeState().oocQueue) != 1 {
		t.Fatalf("stalled drain stacked %d /gas commands, want 1", len(a.activeState().oocQueue))
	}
}

// TestOOCNameFallback pins the AsyncAO<1-200> identity: sticky within a
// run, in range, and overridden by a real name.
func TestOOCNameFallback(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	first := a.oocNameOrDefault()
	if !strings.HasPrefix(first, "AsyncAO") {
		t.Fatalf("fallback = %q, want AsyncAO<n>", first)
	}
	if first != a.oocNameOrDefault() {
		t.Fatal("fallback must be sticky within one run")
	}
	n := strings.TrimPrefix(first, "AsyncAO")
	if len(n) == 0 || len(n) > 3 {
		t.Fatalf("fallback suffix %q out of the 1-200 range shape", n)
	}
	a.draftRef().OOCName = "Nyah"
	if got := a.oocNameOrDefault(); got != "Nyah" {
		t.Fatalf("a set name must win, got %q", got)
	}
}

// TestInLoginGrace pins the post-login callword grace: off before any login,
// on inside the window (so the server's name-echoing login replies don't
// self-ping), and off again once it expires.
func TestInLoginGrace(t *testing.T) {
	a := newTestApp(t, bareTestApp, nil)
	base := time.Now()
	a.frameNow = base
	if a.inLoginGrace() {
		t.Error("no login yet (zero loginAt) must not be in grace")
	}
	a.activeState().loginAt = base
	a.frameNow = base.Add(2 * time.Second)
	if !a.inLoginGrace() {
		t.Error("2s after login must be within the grace window")
	}
	a.frameNow = base.Add(loginCallwordGrace + time.Second)
	if a.inLoginGrace() {
		t.Error("past the window must not be in grace")
	}
}

// TestLoginLines pins the two wire shapes: Akashi's two-step prompt flow
// vs the one-line form everyone else (and unknown servers) uses.
func TestLoginLines(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.activeState().sess = courtroom.NewOfflineSession()

	a.activeState().sess.Software = "Akashi 1.8"
	got := a.loginLines("admin", "hunter2")
	if len(got) != 2 || got[0] != "/login" || got[1] != "admin hunter2" {
		t.Fatalf("akashi flow = %v", got)
	}

	// KFO has no usernames: password only.
	a.activeState().sess.Software = "KFO-Server"
	got = a.loginLines("admin", "hunter2")
	if len(got) != 1 || got[0] != "/login hunter2" {
		t.Fatalf("kfo flow = %v, want password-only", got)
	}

	for _, soft := range []string{"Nyathena", "Athena", "Whisker", ""} {
		a.activeState().sess.Software = soft
		got = a.loginLines("admin", "hunter2")
		if len(got) != 1 || got[0] != "/login admin hunter2" {
			t.Fatalf("%q flow = %v, want one-line", soft, got)
		}
	}
}

// TestAutoLoginFiresOnce pins the auto-login hotfix: EventReady rides the DONE
// packet, which some servers re-send mid-session (the WAP/Akashi fork, area
// changes) — the saved login used to re-queue on every one and spam OOC. A
// per-session latch caps it at ONE attempt ("try once and stop"). Every family,
// including stock Akashi and the WAP / witches-akashi-party fork, auto-logs in
// once on join.
func TestAutoLoginFiresOnce(t *testing.T) {
	newApp := func(software string) *App {
		a := newTestApp(t, fullTestApp, nil)
		a.activeState().sess = courtroom.NewOfflineSession()
		a.activeState().sess.Software = software
		a.frameNow = time.Now()
		a.activeState().serverKey = "ws://login.test"
		a.d.Prefs.SetServerLogin(a.activeState().serverKey, "admin", "hunter2", true) // AutoLogin ON
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				AutoLoginToast =

				false

		})

		// no OS toast side effect in the test
		return a
	}

	// Every family — stock Akashi and the WAP fork ("WAP-Akashi" / the canonical
	// "witches-akashi-party") included — auto-logs in exactly ONCE, however many
	// times EventReady (DONE) re-fires.
	for _, sw := range []string{"Athena", "Akashi 1.8", "KFO-Server", "WAP-Akashi", "witches-akashi-party"} {
		a := newApp(sw)
		a.autoLoginOnReady()
		n := len(a.activeState().oocQueue)
		if n == 0 {
			t.Fatalf("%s: auto-login must queue the login flow once, got 0", sw)
		}
		a.autoLoginOnReady() // a re-sent DONE
		a.autoLoginOnReady() // …and another
		if len(a.activeState().oocQueue) != n {
			t.Fatalf("%s: auto-login must fire once: queue grew %d → %d on repeat DONE", sw, n, len(a.activeState().oocQueue))
		}
	}
}

// TestMacroSanitize pins the config caps: counts, line counts, line
// length, key normalization, empty drops.
func TestMacroSanitize(t *testing.T) {
	p, _ := newTestMacroPrefs(t)
	long := strings.Repeat("x", config.MacroLineMax+50)
	p.SetMacros([]config.MacroSpec{
		{Name: " Login ", Key: " A ", Lines: []string{" /login ", "", long}},
		{Name: "", Lines: []string{"dropped: no name"}},
		{Name: "empty", Lines: nil},
	})
	got := p.Load().Macros()
	if len(got) != 1 {
		t.Fatalf("sanitize kept %d macros, want 1", len(got))
	}
	m := got[0]
	if m.Name != "Login" || m.Key != "a" || len(m.Lines) != 2 {
		t.Fatalf("sanitized macro = %+v", m)
	}
	if len(m.Lines[1]) != config.MacroLineMax {
		t.Fatalf("line length %d, want capped at %d", len(m.Lines[1]), config.MacroLineMax)
	}
}

func newTestMacroPrefs(t *testing.T) (*config.AssetPreferences, string) {
	t.Helper()
	a := newTestApp(t, fullTestApp, nil)
	return a.d.Prefs, ""
}

// a post-login callword grace window belongs to the tab that logged in; another tab's alerts are not muted.
func TestLoginGraceIsPerTab(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	first := &courtTab{state: &sessionState{serverName: "A", serverKey: "ws://a", sess: courtroom.NewOfflineSession("Phoenix")}}
	second := &courtTab{state: &sessionState{serverName: "B", serverKey: "ws://b", sess: courtroom.NewOfflineSession("Maya")}}
	a.tabs = []*courtTab{first, second}
	a.activeTab = 0

	a.tabs[1].state.loginAt = a.wallNow()
	a.activeTab = 0
	if a.inLoginGrace() {
		t.Error("tab B's login grace muted tab A's callwords")
	}
	a.activeTab = 1
	if !a.inLoginGrace() {
		t.Error("tab B lost its login grace after the tab switch")
	}
}
