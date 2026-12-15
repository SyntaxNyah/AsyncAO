package ui

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/connection"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/scene"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/tab"
)

// testTabApp builds a headless App with just enough wiring for the tab
// machinery (real prefs for callword checks; no SDL, no network).
//
// testing.TB so benchmarks can stage an App too — see newCaptureHarness.
func testTabApp(t testing.TB) *App {
	t.Helper()
	prefs, err := config.New(filepath.Join(t.TempDir(), "prefs.json"))
	if err != nil {
		t.Fatalf("prefs: %v", err)
	}
	a := withSession(&App{ctx: &Ctx{}, activeTab: -1})
	a.d.Prefs = prefs
	// Hotkeys are opt-in in production, but the test fixtures exercise the
	// dispatcher directly — enable them so those tests keep their old, on-by-default
	// behaviour without each one having to opt in.
	a.d.Prefs.Update(func(
		sn *config.
			Settings) {

		sn.
			HotkeysEnabled =

			true

	})
	a.resetSessionState()
	// Detailed transcript logging is ON by default, so any test that writes an IC
	// message opens a transcript writer goroutine (transcriptFor). Join it here so
	// the suite does not leak one goroutine per message-writing test. A test that
	// dials (connectWith) leaves a live protocol Conn — close it so its
	// read/deliver/keepalive loops and the peer's websocket/handler all stop.
	t.Cleanup(func() {
		// Close every connection the test opened: one socket can be carried by several tabs (added players), and
		// after a tab switch or a Disconnect the active state is not necessarily the one holding it.
		closed := map[*connection.Connection]bool{}
		closeConn := func(c *connection.Connection) {
			if c != nil && !closed[c] {
				closed[c] = true
				c.Close()
			}
		}
		closeConn(a.activeState().conn)
		for _, tab := range a.tabs {
			if tab != nil && tab.state != nil {
				closeConn(tab.state.conn)
			}
		}
		a.CloseTranscript()
		_ = prefs.Close()
	})
	return a
}

// TestMuteStateSurvivesResetSessionState pins the fix for the connect/
// disconnect mute trap: masterMuted/musicMuted/blipMuted live on sessionState,
// which resetSessionState rebuilds from scratch on every NewApp/Connect/
// Disconnect — a boot-only seed would look right at launch
// and then silently un-mute the instant the user connected. sfxMuted is the
// deliberate exception: it is session-only, so resetSessionState must NOT
// reseed it from prefs (an accidental Mute-SFX hotkey press must never survive
// a restart). This drives the REAL a.resetSessionState() (via testTabApp's
// constructor, then again explicitly) rather than poking the bool fields
// directly, and calls it a SECOND time specifically to catch a regression back
// to "seed once in NewApp".
func TestMuteStateSurvivesResetSessionState(t *testing.T) {
	a := testTabApp(t) // already ran resetSessionState() once, with mutes off in prefs
	if a.activeState().masterMuted || a.activeState().musicMuted || a.activeState().sfxMuted || a.activeState().blipMuted {
		t.Fatal("a fresh session must default unmuted")
	}
	a.d.Prefs.Update(func(
		sn *config.
			Settings) {

		sn.
			MasterVolMuted =

			true

	})

	a.d.Prefs.Update(func(sn *config.Settings) { sn.SFXVolMuted = true })
	// Simulates the seam every Connect/Disconnect actually calls.
	a.resetSessionState()
	if !a.activeState().masterMuted {
		t.Error("resetSessionState did not seed the persisted master mute")
	}
	if a.activeState().sfxMuted {
		t.Error("SFX mute must be session-only — never reseeded from prefs")
	}
	if a.activeState().musicMuted || a.activeState().blipMuted {
		t.Error("channels that were never muted must not come back muted")
	}
	// The regression this test exists for: reset a SECOND time (a park→Connect
	// or a Disconnect after this one) and confirm the mute survives again.
	a.resetSessionState()
	if !a.activeState().masterMuted {
		t.Error("master mute was wiped on a second session reset — the connect/disconnect trap")
	}
	if a.activeState().sfxMuted {
		t.Error("SFX mute must stay session-only across a second reset")
	}
}

// TestHotkeyConflictKeys pins the M7 conflict detector: distinct defaults never
// clash, but rebinding two actions onto the same key flags that key (the
// dispatch switch would otherwise silently drop the later action).
func TestHotkeyConflictKeys(t *testing.T) {
	a := testTabApp(t)
	if got := a.hotkeyConflictKeys(); len(got) != 0 {
		t.Fatalf("default hotkeys must not conflict, got %v", got)
	}
	a.d.Prefs.SetHotkey(hotkeyPosCycle, "z")
	a.d.Prefs.SetHotkey(hotkeyMusicStop, "z") // two actions, one key
	got := a.hotkeyConflictKeys()
	if !got["z"] || len(got) != 1 {
		t.Errorf("only 'z' should conflict after the double-bind, got %v", got)
	}
}

// TestFunColor pins the M61 message-colour modes + the extended colours (#98)
// + the free hex pick (v1.52.0): neither leaves text+colour alone, random
// swaps the colour, rainbow prefixes \cr and wins over random, an extended
// colour prepends \c<code> and reports the nearest-standard wire colour, a
// custom hex prepends \c#RRGGBB with the nearest wire index and beats ext,
// and a blank/space send is never decorated.
func TestFunColor(t *testing.T) {
	if txt, col := funColor("hi", 4, -1, -1, false, false, 7); txt != "hi" || col != 4 {
		t.Errorf("neither: got (%q,%d), want (hi,4)", txt, col)
	}
	if txt, col := funColor("hi", 4, -1, -1, false, true, 7); txt != "hi" || col != 7 {
		t.Errorf("random: got (%q,%d), want (hi,7)", txt, col)
	}
	if txt, col := funColor("hi", 4, -1, -1, true, true, 7); txt != "\\crhi" || col != 4 {
		t.Errorf("rainbow wins: got (%q,%d), want (\\crhi,4)", txt, col)
	}
	// Extended colour: exact colour rides as inline \c<code>; wire = nearest standard.
	e := render.ExtColorAt(0)
	if txt, col := funColor("hi", 2, 0, -1, false, false, 7); txt != "\\c"+string(e.Code)+"hi" || col != e.Wire {
		t.Errorf("ext: got (%q,%d), want (\\c%shi,%d)", txt, col, string(e.Code), e.Wire)
	}
	// ext = -1 is "none" even with a non-default base colour.
	if txt, col := funColor("hi", 2, -1, -1, false, false, 7); txt != "hi" || col != 2 {
		t.Errorf("ext none: got (%q,%d), want (hi,2)", txt, col)
	}
	// Custom hex: exact colour rides as \c#RRGGBB; the wire falls back to the
	// nearest standard palette index (pure green → Green, index 1) — and the
	// custom pick beats a set ext colour.
	if txt, col := funColor("hi", 4, 0, 0x00ff00, false, false, 7); txt != "\\c#00ff00hi" || col != render.NearestTextColorIndex(0, 255, 0) {
		t.Errorf("custom hex: got (%q,%d), want (\\c#00ff00hi,%d)", txt, col, render.NearestTextColorIndex(0, 255, 0))
	}
	if txt, _ := funColor(" ", 4, -1, 0x00ff00, true, true, 7); txt != " " {
		t.Error("a blank/space send must be left undecorated")
	}
}

// TestExtColorCodesConsistent pins the parser's gate set (courtroom.ExtColorCodes)
// to the render palette that owns the RGB (#98): every dropdown colour must be a
// gated letter the parser will render, and every gated letter must resolve to a
// colour. The cross-AsyncAO guarantee depends on both clients agreeing letter→
// colour, and these tables live in different packages, so this can't drift.
func TestExtColorCodesConsistent(t *testing.T) {
	if len(scene.ExtColorCodes) != render.ExtColorCount() {
		t.Fatalf("courtroom.ExtColorCodes has %d letters, render has %d ext colours — must match 1:1",
			len(scene.ExtColorCodes), render.ExtColorCount())
	}
	for i := 0; i < render.ExtColorCount(); i++ {
		e := render.ExtColorAt(i)
		if strings.IndexByte(scene.ExtColorCodes, e.Code) < 0 {
			t.Errorf("render ext colour %q (%c) is not parser-gated — it would never render", e.Name, e.Code)
		}
		if e.Wire < 0 || e.Wire >= render.TextColorCount {
			t.Errorf("ext colour %q wire fallback %d out of standard range 0..%d", e.Name, e.Wire, render.TextColorCount-1)
		}
	}
	for i := 0; i < len(scene.ExtColorCodes); i++ {
		if _, ok := render.ExtColorByCode(scene.ExtColorCodes[i]); !ok {
			t.Errorf("gated code %c has no render colour", scene.ExtColorCodes[i])
		}
	}
}

// TestTabParkActivateRoundTrip pins the core invariant: parking moves the
// WHOLE session out (live state pristine afterwards), activating moves it
// back bit-for-bit (logs, seqs, identity).
func TestTabParkActivateRoundTrip(t *testing.T) {
	a := testTabApp(t)
	if !a.allocateTab() {
		t.Fatal("first allocate must succeed")
	}
	a.activeState().serverName = "Skrapegropen"
	a.activeState().serverKey = "wss://skra.example:2096"
	// A session must exist or activation treats the tab as dead.
	a.activeState().sess = courtroom.NewOfflineSession("Phoenix")
	a.draftRef().IC = "half-typed message"
	a.logs().AppendIC(tab.ICLine{Text: "Phoenix: hold it", Color: 2})
	icSeq := a.logs().ICSeq()
	a.logs().AppendOOC(tab.OOCLine{Text: "mod: welcome", Speaker: "mod"})
	// The three settings that used to LEAK across tabs (playtest reports): the
	// pair placement (was App-global), the iniswap override, and the /pos side.
	a.draftRef().PairOffX, a.draftRef().PairOffY, a.draftRef().Flip = 30, -20, true
	a.draftRef().Iniswap = "SwappedChar"
	a.draftRef().Side = "wit"
	a.logSelActive = true // a stale log-text highlight must not survive the switch

	a.parkActive()
	if a.activeTab != -1 || a.activeState().serverName != "" || len(a.logs().IC()) != 0 || a.draftRef().IC != "" {
		t.Fatalf("park must leave a pristine live session: name=%q log=%d input=%q",
			a.activeState().serverName, len(a.logs().IC()), a.draftRef().IC)
	}
	if a.activeScreen().spriteOv == nil || a.activeScreen().pairWith == 0 {
		t.Fatal("reset state must re-init maps and sentinels")
	}
	// Park must hand the live session a PRISTINE pair/iniswap/pos — not the parked
	// tab's values (that shared-live-field bleed was the bug). Pair placement reseeds
	// from prefs (default 0/0/false in this fresh test config).
	if a.draftRef().Iniswap != "" || a.draftRef().Side != "" || a.draftRef().PairOffX != 0 || a.draftRef().PairOffY != 0 || a.draftRef().Flip {
		t.Fatalf("park must reset per-session pair/iniswap/pos: ini=%q side=%q off=%d/%d flip=%v",
			a.draftRef().Iniswap, a.draftRef().Side, a.draftRef().PairOffX, a.draftRef().PairOffY, a.draftRef().Flip)
	}
	if a.logSelActive {
		t.Error("park must clear the log text selection (its anchors point into the old log)")
	}
	parked := a.tabs[0].state
	if parked.serverName != "Skrapegropen" || parked.logsRef().ICSeq() != icSeq || len(parked.logsRef().OOC()) != 1 {
		t.Fatalf("parked state lost data: %+v", parked.serverName)
	}

	a.activateTab(0)
	if a.activeTab != 0 || a.activeState().serverName != "Skrapegropen" || a.draftRef().IC != "half-typed message" {
		t.Fatalf("activate must restore the session: name=%q input=%q", a.activeState().serverName, a.draftRef().IC)
	}
	if ic := a.logs().IC(); a.logs().ICSeq() != icSeq || len(ic) != 1 || ic[0].Color != 2 {
		t.Fatal("activate must restore logs and seqs bit-for-bit")
	}
	// The previously-leaking settings come back with THIS tab's session.
	if a.draftRef().Iniswap != "SwappedChar" || a.draftRef().Side != "wit" || a.draftRef().PairOffX != 30 || a.draftRef().PairOffY != -20 || !a.draftRef().Flip {
		t.Fatalf("activate must restore per-session pair/iniswap/pos: ini=%q side=%q off=%d/%d flip=%v",
			a.draftRef().Iniswap, a.draftRef().Side, a.draftRef().PairOffX, a.draftRef().PairOffY, a.draftRef().Flip)
	}
	if a.tabs[0].state != a.activeState() {
		t.Fatal("the active tab must share the live state, not hold a copy of it")
	}
}

// TestSeedRoomSkipsAnIgnoredSpeaker pins the seed a new room gets from its session: the last IC message is staged
// when the room is shown, unless its speaker is ignored on that tab's server, exactly like the live #81 filter.
func TestSeedRoomSkipsAnIgnoredSpeaker(t *testing.T) {
	a := testTabApp(t)
	sess := courtroom.NewOfflineSession("Phoenix")
	sess.LastIC = &protocol.ChatMessage{CharName: "Phoenix", Emote: "normal", Message: "Hello!", EmoteMod: protocol.EmoteModIdle}
	const server = "wss://test.example/ws"
	shown := func() string {
		room := a.newRoom(courtroom.NewURLBuilder("https://cdn.example/"), sess, nil, nil)
		room.SetView(courtroom.ViewHidden)
		seedRoom(room, sess, server, a.ignoreSpeaker)
		room.SetView(courtroom.ViewSilent)
		if !room.Scene.Speaker.Visible {
			return ""
		}
		return room.Scene.Speaker.Name
	}
	if got := shown(); got != "Phoenix" {
		t.Fatalf("seeded room shows %q, want the session's last speaker", got)
	}
	a.d.Prefs.SetServerIgnored(server, []string{"Phoenix"})
	if got := shown(); got != "" {
		t.Fatalf("an ignored speaker was staged: %q", got)
	}
}

// TestTabSwitchNoLogCrossover pins the multi-tab log-crossover fix (playtest:
// switching tabs showed the OTHER server's IC/OOC lines with the wrong colours).
// The IC/OOC wrap+filter caches live on App and were keyed only by the per-session
// log seq — which starts at 0 in EVERY tab — so two tabs at the same seq collided
// on the shared cache and a switch served tab A's wrapped lines under tab B. The
// fix folds a per-view epoch (bumped on every session swap) into every log cache
// key. This test sets up two tabs whose logs carry DISTINCT lines at the SAME seq
// (the exact collision the bug needed), switches back and forth, and asserts each
// active tab's wrapped IC + OOC output contains ONLY its own lines both directions,
// plus that the epoch actually advanced across the switch (the fixed seam).
func TestTabSwitchNoLogCrossover(t *testing.T) {
	a := testTabApp(t)
	a.logPct, a.oocPct = DefaultScalePct, DefaultScalePct // nil-font 8 px/char path

	// Tab A: distinctive IC + OOC content at seq 1.
	if !a.allocateTab() {
		t.Fatal("allocate tab A")
	}
	a.activeState().serverName, a.activeState().serverKey = "Alpha", "wss://alpha:2096"
	a.activeState().sess = courtroom.NewOfflineSession("Apollo")
	a.logs().AppendIC(tab.ICLine{Text: "ALPHA-IC-only line", Color: 2})
	a.logs().AppendOOC(tab.OOCLine{Text: "ALPHA-OOC-only line", Speaker: "amod"})
	// Prime the caches under tab A.
	aICseen := a.icWrapped(800, false)
	aOOCseen := a.oocWrapped(800)
	if !rowsContain(aICseen, "ALPHA-IC-only") || !linesContain(aOOCseen, "ALPHA-OOC-only") {
		t.Fatalf("tab A must render its own lines, IC=%v OOC=%v", aICseen, aOOCseen)
	}
	epochA := a.logViewEpoch

	// Tab B: DIFFERENT content but the SAME seqs (1) — the collision the bug needed.
	a.parkActive()
	if !a.allocateTab() {
		t.Fatal("allocate tab B")
	}
	a.activeState().serverName, a.activeState().serverKey = "Beta", "wss://beta:2096"
	a.activeState().sess = courtroom.NewOfflineSession("Klavier")
	a.logs().AppendIC(tab.ICLine{Text: "BETA-IC-only line", Color: 4})
	a.logs().AppendOOC(tab.OOCLine{Text: "BETA-OOC-only line", Speaker: "bmod"})

	bIC := a.icWrapped(800, false)
	bOOC := a.oocWrapped(800)
	if rowsContain(bIC, "ALPHA-IC") || !rowsContain(bIC, "BETA-IC") {
		t.Fatalf("tab B IC crossover: got %v (must be only BETA)", bIC)
	}
	if linesContain(bOOC, "ALPHA-OOC") || !linesContain(bOOC, "BETA-OOC") {
		t.Fatalf("tab B OOC crossover: got %v (must be only BETA)", bOOC)
	}
	if a.logViewEpoch == epochA {
		t.Fatalf("the log-view epoch must advance across a switch (was %d)", epochA)
	}

	// Switch BACK to tab A (index 0) and assert its own lines return, not tab B's.
	a.activateTab(0)
	if a.activeState().serverName != "Alpha" {
		t.Fatalf("switch back must restore tab A, got %q", a.activeState().serverName)
	}
	aIC := a.icWrapped(800, false)
	aOOC := a.oocWrapped(800)
	if rowsContain(aIC, "BETA-IC") || !rowsContain(aIC, "ALPHA-IC") {
		t.Fatalf("tab A IC crossover on return: got %v (must be only ALPHA)", aIC)
	}
	if linesContain(aOOC, "BETA-OOC") || !linesContain(aOOC, "ALPHA-OOC") {
		t.Fatalf("tab A OOC crossover on return: got %v (must be only ALPHA)", aOOC)
	}
	// The colour rides the entry, so a crossover would also mis-tint: pin the source
	// entry's colour is tab A's (2), never tab B's (4).
	if ic := a.logs().IC(); len(ic) != 1 || ic[0].Color != 2 {
		t.Fatalf("tab A log colour must be its own (2), got %v", ic)
	}
}

// rowsContain reports whether any wrapped IC row's text contains sub.
func rowsContain(rows []icWrapLine, sub string) bool {
	for _, r := range rows {
		if strings.Contains(r.text, sub) {
			return true
		}
	}
	return false
}

// linesContain reports whether any wrapped OOC line contains sub.
func linesContain(lines []string, sub string) bool {
	for _, l := range lines {
		if strings.Contains(l, sub) {
			return true
		}
	}
	return false
}

// TestBuildRoomRebindsSceneryPerTab pins the session→scene half of the background
// leak fix: each tab's own background name maps to a DISTINCT scenery base — the
// value buildRoom re-stages into the room's Scene.BackgroundBase and then hands to
// the shared viewport via RebindScenery. The leak was that both tabs ended up on
// one background; the fix relies on each tab's base being its own. This asserts the
// base computation setBackground uses (URLBuilder.Background over the position's bg
// part) yields two different bases for two different backgrounds — headless, no
// Manager/SDL. The render-side hold that actually surfaced the bug (the shared
// viewport's sticky scenery gate) is pinned in render's
// TestRebindSceneryForcesNewBaseAcrossSwitch.
func TestBuildRoomRebindsSceneryPerTab(t *testing.T) {
	u := courtroom.URLBuilder{}
	// A fresh room starts at the default position.
	baseA := u.PositionScenery("gs4", "", nil).Background
	baseB := u.PositionScenery("prosecutorlobby", "", nil).Background
	if baseA == "" || baseB == "" {
		t.Fatalf("each background must map to a non-empty base, A=%q B=%q", baseA, baseB)
	}
	if baseA == baseB {
		t.Fatalf("two tabs on different backgrounds must map to DISTINCT bases, both = %q", baseA)
	}
}

// TestEnsureSFXChoices pins the IC-bar SFX picker list: "auto" first, then the
// character's DISTINCT emote sounds (char.ini [SoundN]); the AO silence values
// ("0"/"1"/empty) and duplicates are dropped, and an out-of-range pick clamps to auto.
func TestEnsureSFXChoices(t *testing.T) {
	a := testTabApp(t)
	a.draftRef().Iniswap = "TestChar" // activeCharName() → this, no session needed
	a.activeScreen().emotes = []courtroom.Emote{
		{Anim: "normal", SFXName: "0"},       // silence → skipped
		{Anim: "slam", SFXName: "deskslam"},  // sound
		{Anim: "point", SFXName: "deskslam"}, // duplicate → skipped
		{Anim: "gavel", SFXName: "gavel"},    // sound
		{Anim: "idle", SFXName: ""},          // silence → skipped
		{Anim: "shout", SFXName: "1"},        // silence → skipped
	}
	a.ensureSFXChoices()
	want := []string{sfxAutoLabel, "deskslam", "gavel"}
	if len(a.activeScreen().sfxChoices) != len(want) {
		t.Fatalf("choices = %v, want %v", a.activeScreen().sfxChoices, want)
	}
	for i, w := range want {
		if a.activeScreen().sfxChoices[i] != w {
			t.Errorf("choice %d = %q, want %q", i, a.activeScreen().sfxChoices[i], w)
		}
	}
	a.draftRef().SFXChoice, a.activeScreen().sfxChoicesForName = 5, "\x00stale" // out-of-range pick + a never-matching name forces a rebuild
	a.ensureSFXChoices()
	if a.draftRef().SFXChoice != 0 {
		t.Errorf("out-of-range pick must clamp to auto (0), got %d", a.draftRef().SFXChoice)
	}
}

// TestControlPinnedClientSwaps pins click-to-control: making the floating (pinned)
// server the live courtroom promotes it to the active tab and demotes the old primary
// into the float — the two trade places, both stay open.
func TestControlPinnedClientSwaps(t *testing.T) {
	a := testTabApp(t)
	if !a.allocateTab() {
		t.Fatal("allocate primary tab")
	}
	a.activeState().serverName, a.activeState().serverKey = "Primary", "wss://primary"
	a.activeState().sess = courtroom.NewOfflineSession("P")
	a.tabs = append(a.tabs, &courtTab{state: &sessionState{
		serverName: "Pinned", serverKey: "wss://pinned",
		sess: courtroom.NewOfflineSession("Q"),
	}})
	a.activeTab, a.tabDragFrom = 0, -1
	a.pinToSplit(a.tabs[1])
	if !a.splitActive() || a.splitTab != a.tabs[1] {
		t.Fatal("setup: tab 1 must be pinned as the float")
	}

	a.controlPinnedClient()

	if a.activeTab != 1 || a.activeState().serverName != "Pinned" {
		t.Fatalf("the pinned server must become the live primary: activeTab=%d name=%q", a.activeTab, a.activeState().serverName)
	}
	if !a.splitActive() || a.splitTab != a.tabs[0] {
		t.Fatal("the old primary must become the new float")
	}
}

// TestClientControlClick pins the gesture filter: a plain click in the client view
// requests a control swap, but a drag (cursor travel) does not (that's a pan).
func TestClientControlClick(t *testing.T) {
	a := testTabApp(t)
	c := a.ctx
	view := sdl.Rect{X: 0, Y: 0, W: 200, H: 200}

	a.pendingControlSwap, a.clientPanning = false, false
	c.clicked = true
	c.mouseX, c.mouseY, c.downX, c.downY = 50, 50, 50, 50 // released where pressed → a click
	a.clientControlClick(view)
	if !a.pendingControlSwap {
		t.Error("a click in the view must request control")
	}

	a.pendingControlSwap = false
	c.mouseX, c.mouseY, c.downX, c.downY = 150, 150, 50, 50 // travelled far → a drag, not a click
	a.clientControlClick(view)
	if a.pendingControlSwap {
		t.Error("a drag must not request control (it pans)")
	}
}

// TestClientViewSrcZoom pins the full-view zoom/pan source-rect math: zoom 1 shows the
// whole texture (fit), zooming in shows a centred window, and panning clamps so the
// window never leaves the texture.
func TestClientViewSrcZoom(t *testing.T) {
	a := testTabApp(t)
	a.clientTexW, a.clientTexH = 1000, 800
	a.clientZoom, a.clientPanX, a.clientPanY = 1, 0.5, 0.5
	if s := a.clientViewSrc(); s.X != 0 || s.Y != 0 || s.W != 1000 || s.H != 800 {
		t.Fatalf("zoom 1 must show the whole texture, got %+v", s)
	}
	a.clientZoom = 2 // centred: middle 500×400 at (250,200)
	if s := a.clientViewSrc(); s.W != 500 || s.H != 400 || s.X != 250 || s.Y != 200 {
		t.Fatalf("zoom 2 centred = 500x400 at (250,200), got %+v", s)
	}
	a.clientPanX, a.clientPanY = 0, 0 // pan past the corner → clamps to (0,0)
	a.clampClientPan()
	if s := a.clientViewSrc(); s.X != 0 || s.Y != 0 {
		t.Fatalf("pan to corner must clamp src to (0,0), got %+v", s)
	}
	a.clientPanX, a.clientPanY = 1, 1 // pan past the far corner → clamps to (tw-sw, th-sh)
	a.clampClientPan()
	if s := a.clientViewSrc(); s.X != 500 || s.Y != 400 {
		t.Fatalf("pan to far corner must clamp src to (500,400), got %+v", s)
	}
}

// TestClientZoomWheel pins wheel-zoom: scrolling up over the view zooms in and consumes
// the wheel; scrolling all the way out clamps back to the fit floor.
func TestClientZoomWheel(t *testing.T) {
	a := testTabApp(t)
	a.clientTexW, a.clientTexH = 1000, 800
	a.clientZoom, a.clientPanX, a.clientPanY = 1, 0.5, 0.5
	c := a.ctx
	view := sdl.Rect{X: 0, Y: 0, W: 400, H: 300}
	pressed := false
	c.mouseX, c.mouseY, c.wheelY = 200, 150, 1
	a.handleClientZoomPan(view, &pressed)
	if a.clientZoom <= 1 {
		t.Fatalf("wheel up must zoom in, got %v", a.clientZoom)
	}
	if c.wheelY != 0 {
		t.Error("zoom must consume the wheel so panels behind don't also scroll")
	}
	for i := 0; i < 50; i++ { // scroll all the way back out
		c.mouseX, c.mouseY, c.wheelY = 200, 150, -1
		a.handleClientZoomPan(view, &pressed)
	}
	if a.clientZoom != clientZoomMin {
		t.Fatalf("zoom out must clamp to the fit floor %v, got %v", clientZoomMin, a.clientZoom)
	}
}

// TestRenderFullClientTextureRestores is a headless smoke test of the full-theme
// view's swap/restore plumbing — the path with the most ways to SILENTLY corrupt the
// primary (half-restored sessionState/room/viewport, render target left bound, scale
// not reset). The pinned tab's swapped-in session is nil, so the inner drawCourtroom
// hits its sess==nil early-return (no fonts/room/theme harness needed); the test then
// asserts every piece of primary state — and the renderer — was restored.
func TestRenderFullClientTextureRestores(t *testing.T) {
	ren, cleanup := newCaptureHarness(t)
	defer cleanup()
	a := testTabApp(t)
	a.ctx.Ren = ren
	a.uiScalePct = 100
	// Distinctive primary state that must survive the pinned pass untouched.
	a.activeState().serverName = "PrimaryServer"
	a.screen = ScreenCourtroom
	primaryVP := render.NewStageView(nil, false)
	a.d.Viewport = primaryVP
	a.mainPane = paneForStage(primaryVP)
	// A pinned client whose swapped-in session is nil → the inner drawCourtroom
	// early-returns (and sets a.screen=lobby, which the snapshot must undo).
	a.splitPane = paneForStage(render.NewStageView(nil, false))
	a.splitRoom = courtroom.NewCourtroom(courtroom.URLBuilder{}, nil, nil, nil, courtroom.NopAudio{})
	a.splitTab = &courtTab{state: &sessionState{serverName: "PinnedServer"}} // sess stays nil

	a.renderFullClientTexture(640, 480)

	if a.activeState().serverName != "PrimaryServer" {
		t.Errorf("primary sessionState not restored: serverName=%q", a.activeState().serverName)
	}
	if a.d.Viewport != primaryVP {
		t.Error("primary viewport (a.d.Viewport) not restored")
	}
	if a.screen != ScreenCourtroom {
		t.Errorf("primary screen not restored: got %v (the pinned pass set it to lobby)", a.screen)
	}
	if a.activeState().room != nil {
		t.Error("primary room not restored (must stay nil here, not the splitRoom)")
	}
	if a.pinnedPass {
		t.Error("pinnedPass left set — primary polls would stay suppressed")
	}
	if a.ctx.Ren.GetRenderTarget() != nil {
		t.Error("render target left bound to the texture — the screen would render into it")
	}
	if a.clientTex == nil {
		t.Error("clientTex should have been created")
	}
}

// BenchmarkClientInputSnapshot pins that the per-frame glue the full-theme view adds
// AROUND the second drawCourtroom render — snapshotting, neutralizing, then restoring
// the Ctx input so the view-only pass handles nothing — is allocation-free. The second
// render itself is the inherent, opt-in ~2× cost of a live second client; this proves
// we add no per-frame GARBAGE on top of it (the avoidable sin). The default/compact
// path never runs any of this (gated on clientFull && splitActive).
func BenchmarkClientInputSnapshot(b *testing.B) {
	a := withSession(&App{ctx: &Ctx{}})
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		in := a.snapshotInput()
		a.restoreInput(in)
	}
}

// TestTabTearOffToSplit pins the pass-4 gesture: dragging a BACKGROUND chip below
// the strip enters tear-off mode (suspending reorder), and releasing there pins
// that tab as the split's right pane — while the ACTIVE tab can never tear off
// (it is the left pane already). handleTabDrag takes the chip rects directly, so
// the gesture drives without the font-dependent tabBarRects.
func TestTabTearOffToSplit(t *testing.T) {
	a := testTabApp(t)
	c := a.ctx
	a.tabs = []*courtTab{
		{state: a.activeState()}, // index 0: the active (left) tab — its live session lives in a.activeState()
		{state: &sessionState{serverName: "Pinned", sess: courtroom.NewOfflineSession("X")}},
	}
	a.activeTab = 0
	a.tabDragFrom = -1 // NewApp seeds this idle sentinel; the raw test App needs it too
	rects := []sdl.Rect{{X: 0, Y: 0, W: 60, H: tabBarH}, {X: 64, Y: 0, W: 60, H: tabBarH}}

	// Press on the background chip's body (index 1), inside the strip.
	c.mouseDown, c.mouseX, c.mouseY = true, 80, 10
	a.handleTabDrag(rects, true)
	// Pull it down past the threshold: promotes to a drag and enters tear-off.
	c.mouseX, c.mouseY = 80, tabTearOffY+20
	if a.handleTabDrag(rects, false) {
		t.Fatal("an in-progress drag must not report completion")
	}
	if !a.tabTearingOff() {
		t.Fatal("a background chip dragged below the strip must be in tear-off mode")
	}
	// Release below the strip → the background tab pins to the split's right pane.
	c.mouseDown = false
	if !a.handleTabDrag(rects, false) {
		t.Fatal("releasing a drag must report completion so the click is swallowed")
	}
	if a.splitTab != a.tabs[1] || !a.splitActive() {
		t.Fatalf("tear-off release must pop the background tab out as a floating client")
	}
	if !a.clientWin.placed {
		t.Error("tear-off drop must place the floating client window at the cursor")
	}

	// Re-tearing the ALREADY-pinned tab repositions its window instead of toggling
	// it closed (the drop guard): drag tab 1 again and drop elsewhere — it stays up.
	c.mouseDown, c.mouseX, c.mouseY = true, 80, 10
	a.handleTabDrag(rects, true)
	c.mouseX, c.mouseY = 300, tabTearOffY+40
	a.handleTabDrag(rects, false)
	c.mouseDown = false
	a.handleTabDrag(rects, false)
	if !a.splitActive() || a.splitTab != a.tabs[1] {
		t.Fatal("re-dropping the pinned tab must reposition its window, not close it")
	}

	// The active tab can't tear off: a drag on it below the strip never enters
	// tear-off mode and never creates a split.
	a.clearSplit()
	c.mouseDown, c.mouseX, c.mouseY = true, 20, 10
	a.handleTabDrag(rects, true) // arm on index 0 (the active tab)
	c.mouseX, c.mouseY = 20, tabTearOffY+20
	a.handleTabDrag(rects, false)
	if a.tabTearingOff() {
		t.Error("the active tab must never enter tear-off mode")
	}
	c.mouseDown = false
	a.handleTabDrag(rects, false)
	if a.splitActive() {
		t.Error("dragging the active tab below the strip must not create a split")
	}
}

// TestSendICSplitTargetsPinnedSession pins the dual-input invariant (pass 2c):
// typing into the right pane sends on the PINNED server (its conn, its char id)
// via a momentary sessionState swap, marks the PINNED input pending (keep-until-
// echo), and leaves the primary session bit-for-bit untouched. The swap reuses
// the unmodified sendIC, so a regression that forgets to restore the primary —
// or that sends on the wrong conn/identity — fails here.
func TestSendICSplitTargetsPinnedSession(t *testing.T) {
	a := testTabApp(t)
	// Primary (left) session: a distinct identity that must survive the send.
	a.activeState().serverName = "PrimaryServer"
	a.draftRef().IC = "primary draft"
	a.activeState().sess = courtroom.NewOfflineSession("Phoenix")
	a.activeState().sess.MyCharID = 1

	// Pinned (right) session on a send-capturing conn, with a distinctive char id
	// (4242) so "the pinned identity was used" is unambiguous against MS's many
	// small numeric fields.
	var sent []protocol.Packet
	pinnedSess := courtroom.NewSession(func(p protocol.Packet) error { sent = append(sent, p); return nil }, "")
	pinnedSess.MyCharID = 4242
	pin := &courtTab{state: &sessionState{
		serverName: "PinnedServer",
		sess:       pinnedSess,
		draft:      &tab.Draft{Side: "wit", IC: "hello from the right pane"},
	}}
	a.tabs = append(a.tabs, pin)
	a.splitTab = pin
	a.ctx.focusID = "ic-split"

	a.sendICSplit()

	// 1. Exactly one MS went out, and on the PINNED conn (the primary's send is a
	//    no-op, so capturing it here proves the routing).
	if len(sent) != 1 || sent[0].Header != "MS" {
		t.Fatalf("want one MS on the pinned conn, got %d packets: %+v", len(sent), sent)
	}
	if !slices.Contains(sent[0].Fields, "hello from the right pane") {
		t.Errorf("the pinned input must ride the wire, fields=%v", sent[0].Fields)
	}
	if !slices.Contains(sent[0].Fields, "4242") {
		t.Errorf("the message must carry the PINNED char id 4242 (swap fed the right identity), fields=%v", sent[0].Fields)
	}
	// 2. The pinned input is KEPT until the pinned server echoes it back
	//    (keep-until-echo: a send the server swallows must not cost the typed
	//    line) — the send only snapshots it as pending, in the PINNED state.
	if pin.state.draftRef().IC != "hello from the right pane" {
		t.Errorf("pinned input must be kept until the echo, got %q", pin.state.draftRef().IC)
	}
	if pin.state.draftRef().ICPendingSent != "hello from the right pane" {
		t.Errorf("pinned pending snapshot = %q, want the sent line", pin.state.draftRef().ICPendingSent)
	}
	if a.draftRef().ICPendingSent != "" {
		t.Errorf("the PRIMARY session must not inherit the pinned pending, got %q", a.draftRef().ICPendingSent)
	}
	// 3. The primary session is fully restored — name and its own draft intact.
	if a.activeState().serverName != "PrimaryServer" || a.draftRef().IC != "primary draft" {
		t.Errorf("primary must be untouched: name=%q input=%q", a.activeState().serverName, a.draftRef().IC)
	}
	if a.activeState().sess.MyCharID != 1 {
		t.Errorf("primary session pointer must be restored (MyCharID 1), got %d", a.activeState().sess.MyCharID)
	}
	// 4. Focus stays in the right pane so you can keep typing there.
	if a.ctx.focusNext != "ic-split" {
		t.Errorf("focus must stay on the split field, focusNext=%q", a.ctx.focusNext)
	}
}

// TestResetSessionStatePairIsSessionOnly pins that pair placement neither
// persists nor leaks: a fresh session always starts centered/unflipped
// (playtest: offsets survived client restarts unexpectedly), and
// one tab's live placement never seeds another's.
func TestResetSessionStatePairIsSessionOnly(t *testing.T) {
	a := testTabApp(t)
	a.draftRef().PairOffX, a.draftRef().PairOffY, a.draftRef().Flip = 15, 25, true // a live tab's placement
	a.resetSessionState()                                                          // new tab / disconnect / park path
	if a.draftRef().PairOffX != 0 || a.draftRef().PairOffY != 0 || a.draftRef().Flip {
		t.Errorf("fresh session pair = %d/%d/%v, want 0/0/false (session-only)", a.draftRef().PairOffX, a.draftRef().PairOffY, a.draftRef().Flip)
	}
}

// TestOOCNamePerTab pins the tab isolation (playtest): a name typed in one
// tab stays in that tab — a fresh session seeds from the SAVED default, the
// typed name never rewrites that default, and the parked tab keeps its own.
func TestOOCNamePerTab(t *testing.T) {
	a := testTabApp(t)
	a.d.Prefs.Update(func(sn *config.Settings) { sn.OOCName = "DefaultName" })
	// The connect flow: park → allocate → fresh session (connectWith order).
	a.parkActive()
	if !a.allocateTab() {
		t.Fatal("allocateTab must succeed")
	}
	a.resetSessionState()
	if a.draftRef().OOCName != "DefaultName" {
		t.Fatalf("fresh tab must seed the saved default, got %q", a.draftRef().OOCName)
	}
	a.draftRef().OOCName = "TabOnlyName" // typed into the courtroom field (tab-local)
	a.parkActive()
	if !a.allocateTab() {
		t.Fatal("second allocateTab must succeed")
	}
	a.resetSessionState()
	if a.draftRef().OOCName != "DefaultName" {
		t.Errorf("a new tab must NOT inherit another tab's typed name, got %q", a.draftRef().OOCName)
	}
	if got := a.d.Prefs.Load().OOCName; got != "DefaultName" {
		t.Errorf("typing in the courtroom field must not rewrite the saved default, got %q", got)
	}
	if got := a.tabs[0].state.draftRef().OOCName; got != "TabOnlyName" {
		t.Errorf("the parked tab must keep its own typed name, got %q", got)
	}
}

// TestResetSessionStateSeedsPlayerSort pins that a fresh session seeds the
// Players-tab sorts from prefs, clamped to the valid mode range.
func TestResetSessionStateSeedsPlayerSort(t *testing.T) {
	a := testTabApp(t)
	a.d.Prefs.Update(func(sn *config.Settings) { sn.PlayerListSort = playerSortName })
	a.d.Prefs.Update(func(sn *config.Settings) { sn.PlayerListAreaSort = areaSortPop })
	a.resetSessionState()
	if a.activeScreen().playerSort != playerSortName || a.activeScreen().playerAreaSort != areaSortPop {
		t.Errorf("seed = %d/%d, want %d/%d", a.activeScreen().playerSort, a.activeScreen().playerAreaSort, playerSortName, areaSortPop)
	}
	a.d.Prefs.Update(func(sn *config.Settings) { sn.PlayerListSort = 99 }) // a stale/out-of-range value clamps to 0
	a.resetSessionState()
	if a.activeScreen().playerSort != 0 {
		t.Errorf("out-of-range sort must clamp to 0, got %d", a.activeScreen().playerSort)
	}
}

// TestTabCap pins the bound: config.DefaultMultiTabCap sessions, the next connect
// refuses with a visible reason and leaves the active session untouched.
func TestTabCap(t *testing.T) {
	a := testTabApp(t)
	for i := 0; i < config.DefaultMultiTabCap; i++ {
		if !a.allocateTab() {
			t.Fatalf("allocate %d must succeed", i)
		}
		a.activeState().serverName = "srv"
		a.parkActive()
	}
	if a.allocateTab() {
		t.Fatalf("allocate beyond the multi-tab cap=%d must refuse", config.DefaultMultiTabCap)
	}
	if a.connErr == "" {
		t.Fatal("the refusal must explain itself on connErr")
	}
}

// TestTabBackgroundRouting pins what parked tabs accumulate: chat into
// their own logs with caps and unread counts; disconnects mark dead; and
// the dead slot reaps on the next allocate.
func TestTabBackgroundRouting(t *testing.T) {
	a := testTabApp(t)
	if !a.allocateTab() {
		t.Fatal("allocate")
	}
	a.activeState().serverName = "bg"
	a.activeState().serverKey = "wss://bg.example"
	a.parkActive()

	tab := a.tabs[0]
	// OOC by default LOGS but does NOT bump the unread badge: server auto-messages
	// (hourly reminders, etc.) shouldn't light up a "(1)" when nobody chatted.
	a.handleTabEvent(tab.state, tab, courtroom.Event{Kind: courtroom.EventOOC, Name: "mod", Text: "hi"})
	if len(tab.state.logsRef().OOC()) != 1 || tab.unread != 0 {
		t.Fatalf("OOC must log but not badge by default: unread=%d ooc=%d", tab.unread, len(tab.state.logsRef().OOC()))
	}
	// IC chat always bumps the badge.
	msg := &protocol.ChatMessage{Message: "objection!", TextColor: 2}
	a.handleTabEvent(tab.state, tab, courtroom.Event{Kind: courtroom.EventMessage, Message: msg})
	if tab.unread != 1 || len(tab.state.logsRef().IC()) != 1 {
		t.Fatalf("IC chat must badge: unread=%d ic=%d", tab.unread, len(tab.state.logsRef().IC()))
	}
	// With the opt-in pref ON, OOC counts toward the badge too.
	a.d.Prefs.Update(func(
		sn *config.
			Settings) {

		sn.
			NotifyOnOOC =

			true

	})

	a.handleTabEvent(tab.state, tab, courtroom.Event{Kind: courtroom.EventOOC, Name: "mod", Text: "yo"})
	if tab.unread != 2 {
		t.Fatalf("with NotifyOnOOC on, OOC must badge: unread=%d", tab.unread)
	}
	if tab.state.logsRef().ICSeq() == 0 || tab.state.logsRef().OOCSeq() == 0 {
		t.Fatal("background appends must bump the cache-key seqs")
	}

	a.handleTabEvent(tab.state, tab, courtroom.Event{Kind: courtroom.EventDisconnect, Text: "kicked"})
	if !tab.dead {
		t.Fatal("disconnect must mark the tab dead")
	}
	// Dead tabs reap on allocate: the slot frees up.
	if !a.allocateTab() {
		t.Fatal("allocate must reap the dead tab and succeed")
	}
	if len(a.tabs) != 1 {
		t.Fatalf("dead tab must be gone, have %d tabs", len(a.tabs))
	}
}

// TestCollectOpenTabs pins the restore-on-launch snapshot (M7): the live active
// tab comes from the session fields, parked tabs from their stored state, in
// order, and dead / blank-URL / duplicate-URL slots are skipped.
func TestCollectOpenTabs(t *testing.T) {
	a := withSession(&App{activeTab: 1})
	a.activeState().serverName = "Active"
	a.activeState().serverKey = "wss://active:2096"
	a.tabs = []*courtTab{
		{state: &sessionState{serverName: "Parked", serverKey: "wss://parked:2096"}},
		{state: a.activeState()}, // index 1 = the active tab (its session lives in a.activeState())
		{state: &sessionState{serverName: "Dead", serverKey: "wss://dead:2096"}, dead: true},
		{state: &sessionState{serverName: "NoURL"}},                               // blank URL → skipped
		{state: &sessionState{serverName: "Dup", serverKey: "wss://active:2096"}}, // dup of active
	}
	got := a.collectOpenTabs()
	want := []config.OpenTab{
		{Name: "Parked", URL: "wss://parked:2096"},
		{Name: "Active", URL: "wss://active:2096"},
	}
	if len(got) != len(want) {
		t.Fatalf("collected %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("tab %d = %v, want %v", i, got[i], want[i])
		}
	}
}

// TestPerAreaScrollback pins the opt-in per-area IC log swap: leaving an area
// saves its log, entering a fresh one starts empty, and returning restores it.
// With the toggle OFF (default) switching areas never touches the log.
func TestPerAreaScrollback(t *testing.T) {
	a := testTabApp(t)
	a.d.Prefs.Update(func(
		sn *config.
			Settings) {

		sn.
			PerAreaScroll =

			true

	})

	a.logs().AppendIC(tab.ICLine{Text: "lobby line"}) // default area (curArea "")

	a.switchAreaScrollback("C1")
	if ic := a.logs().IC(); len(ic) != 0 {
		t.Fatalf("entering a fresh area must start empty, got %d", len(ic))
	}
	a.activeState().curArea = "C1"
	a.logs().AppendIC(tab.ICLine{Text: "c1 line"})

	a.switchAreaScrollback("C2")
	if ic := a.logs().IC(); len(ic) != 0 {
		t.Fatalf("second fresh area must start empty, got %d", len(ic))
	}
	a.activeState().curArea = "C2"

	a.switchAreaScrollback("C1") // back to C1 → its line returns
	if ic := a.logs().IC(); len(ic) != 1 || ic[0].Text != "c1 line" {
		t.Fatalf("returning to an area must restore its log, got %v", ic)
	}
	a.activeState().curArea = "C1"

	a.switchAreaScrollback("") // back to the default area
	if ic := a.logs().IC(); len(ic) != 1 || ic[0].Text != "lobby line" {
		t.Fatalf("default area log lost: %v", ic)
	}

	// OFF (default): switching areas must not touch the log.
	b := testTabApp(t)
	b.logs().AppendIC(tab.ICLine{Text: "x"})
	b.switchAreaScrollback("Other")
	if len(b.logs().IC()) != 1 {
		t.Error("with per-area scrollback off, switching areas must leave the log alone")
	}
}

// TestLoweredCacheMemo pins the per-frame query memo.
func TestLoweredCacheMemo(t *testing.T) {
	var l loweredCache
	if got := l.get("  Phoenix "); got != "phoenix" {
		t.Fatalf("get = %q", got)
	}
	first := l.get("  Phoenix ")
	second := l.get("  Phoenix ")
	if first != second || second != "phoenix" {
		t.Fatal("repeat gets must return the memoized value")
	}
	if got := l.get("EDGEWORTH"); got != "edgeworth" {
		t.Fatalf("changed src must re-lower, got %q", got)
	}
}

// TestRequestCloseTabConfirms pins the §3.2 tab-close gate: a manual ✕ on a LIVE
// background tab with Instant-disconnect OFF opens the confirm and closes NOTHING
// until "Yes" (confirmPendingCloseTab); with it ON it closes at once; a DEAD tab
// always closes at once (nothing live to lose). The active tab has no ✕, so the
// gate guards against being asked to close it anyway.
func TestRequestCloseTabConfirms(t *testing.T) {
	// Instant OFF, a live background tab: the ✕ opens the confirm, tab survives.
	a := testTabApp(t)
	a.tabs = []*courtTab{
		{state: a.activeState()},                 // index 0: the active (left) tab — live session in a.activeState()
		{state: &sessionState{serverName: "Bg"}}, // index 1: live background tab (dead == false)
	}
	a.activeTab = 0
	a.requestCloseTab(1)
	if a.pendingCloseTab != a.tabs[1] {
		t.Fatalf("Instant OFF must stash the pending target, got %v", a.pendingCloseTab)
	}
	if len(a.tabs) != 2 {
		t.Fatalf("the tab must NOT close before confirm, have %d tabs", len(a.tabs))
	}
	// "Yes" closes it and clears the pending state.
	a.confirmPendingCloseTab()
	if a.pendingCloseTab != nil {
		t.Error("confirm must clear the pending target")
	}
	if len(a.tabs) != 1 {
		t.Fatalf("confirm must close the tab, have %d tabs", len(a.tabs))
	}
	// A manually-closed BACKGROUND tab must never affect the active tab's connection.
	if a.dial != nil || len(a.reconnectDials) != 0 {
		t.Error("closing a background tab must not start an active-session reconnect")
	}
	if a.deliberateClose {
		t.Error("closing a background tab must not flip the active session's deliberateClose flag")
	}

	// Instant ON: the ✕ closes immediately, no modal.
	b := testTabApp(t)
	b.tabs = []*courtTab{{state: b.activeState()}, {state: &sessionState{serverName: "Bg"}}}
	b.activeTab = 0
	b.d.Prefs.Update(func(
		sn *config.
			Settings) {

		sn.
			InstantDisconnect =

			true

	})

	b.requestCloseTab(1)
	if b.pendingCloseTab != nil {
		t.Error("Instant ON must not open a confirm")
	}
	if len(b.tabs) != 1 {
		t.Fatalf("Instant ON must close immediately, have %d tabs", len(b.tabs))
	}

	// A DEAD tab always closes immediately, even with Instant OFF.
	d := testTabApp(t)
	d.tabs = []*courtTab{{state: d.activeState()}, {state: &sessionState{serverName: "Bg"}, dead: true}}
	d.activeTab = 0
	d.requestCloseTab(1)
	if d.pendingCloseTab != nil {
		t.Error("a dead tab must not open a confirm (nothing live to lose)")
	}
	if len(d.tabs) != 1 {
		t.Fatalf("a dead tab must close immediately, have %d tabs", len(d.tabs))
	}
}

// TestConfirmPendingCloseTabByPointer pins the pointer-target invariant (the
// reason the pending close is a *courtTab, not an index): if tabs reorder between
// the ✕-click and the confirm, "Yes" must still close the SAME tab it was opened
// for, not whatever now sits at the old index. Close another tab in between, then
// confirm, and assert the right tab died and activeTab bookkeeping stayed correct.
func TestConfirmPendingCloseTabByPointer(t *testing.T) {
	a := testTabApp(t)
	keep := &courtTab{state: &sessionState{serverName: "Keep"}}
	target := &courtTab{state: &sessionState{serverName: "Target"}}
	other := &courtTab{state: &sessionState{serverName: "Other"}}
	a.tabs = []*courtTab{{state: a.activeState()}, keep, target, other} // index 0 active
	a.activeTab = 0

	a.requestCloseTab(2) // arm a close on `target` (index 2 at click time)
	if a.pendingCloseTab != target {
		t.Fatalf("pending target must be the pointer at index 2, got %v", a.pendingCloseTab)
	}
	// The strip reorders under the open modal: `keep` moves to the end. `target`
	// is now at a DIFFERENT index than when the ✕ was clicked.
	a.moveTab(1, 3)
	if a.tabs[2] == target {
		t.Fatal("setup: the reorder must move target off index 2 for this test to mean anything")
	}
	a.confirmPendingCloseTab()
	// The right tab (target) is gone; keep and other survive.
	for _, tab := range a.tabs {
		if tab == target {
			t.Fatal("confirm must close the ORIGINAL target tab, not whatever's at the stale index")
		}
	}
	if !slices.Contains(a.tabs, keep) || !slices.Contains(a.tabs, other) {
		t.Error("confirm must not close the wrong (reordered) tabs")
	}
	if a.activeTab != 0 || a.tabs[0].state.serverName != "" {
		t.Errorf("the active tab bookkeeping must survive the reorder+close, activeTab=%d", a.activeTab)
	}
}

// TestConfirmPendingCloseTabDropsStale pins the stale-pointer guard: if the target
// tab is already GONE from a.tabs (reaped / torn-off / closed another way) by the
// time the user hits "Yes", the confirm silently drops the close instead of acting
// on a dangling pointer — no panic, no wrong tab closed.
func TestConfirmPendingCloseTabDropsStale(t *testing.T) {
	a := testTabApp(t)
	gone := &courtTab{state: &sessionState{serverName: "Gone"}}
	survivor := &courtTab{state: &sessionState{serverName: "Survivor"}}
	a.tabs = []*courtTab{{state: a.activeState()}, survivor}
	a.activeTab = 0
	a.pendingCloseTab = gone // a pointer no longer in a.tabs

	a.confirmPendingCloseTab()
	if a.pendingCloseTab != nil {
		t.Error("confirm must clear the pending target even when it's stale")
	}
	if len(a.tabs) != 2 || !slices.Contains(a.tabs, survivor) {
		t.Fatalf("a stale target must drop the close, not touch live tabs, have %d tabs", len(a.tabs))
	}
}

// TestConfirmPendingCloseTabRunsClearSplit pins the torntabs concern: a
// confirm-deferred close of the PINNED split tab still runs clearSplit (closeParkedTab
// tears the split down before closing) — the pointer target survives the pin, and
// the split is gone afterward with the right tab removed.
func TestConfirmPendingCloseTabRunsClearSplit(t *testing.T) {
	a := testTabApp(t)
	pinned := &courtTab{state: &sessionState{
		serverName: "Pinned",
		sess:       courtroom.NewOfflineSession("X"),
	}}
	a.tabs = []*courtTab{{state: a.activeState()}, pinned}
	a.activeTab = 0
	a.pinToSplit(pinned)
	if a.splitTab != pinned || !a.splitActive() {
		t.Fatal("setup: the pinned tab must be the active split")
	}

	a.requestCloseTab(1) // Instant OFF (default) → deferred confirm
	if a.pendingCloseTab != pinned {
		t.Fatalf("pending target must be the pinned tab, got %v", a.pendingCloseTab)
	}
	a.confirmPendingCloseTab()
	if a.splitTab != nil || a.splitActive() {
		t.Error("closing the pinned tab must clearSplit (splitTab left set)")
	}
	if slices.Contains(a.tabs, pinned) {
		t.Fatal("the pinned tab must be closed after confirm")
	}
}

// TestMoveTab pins the drag-reorder slice math: tabs land in the right order
// and activeTab keeps pointing at whatever session was active across the move
// (the two-step remove-then-insert index shift). Slots are identified by
// pointer, mirroring how the live strip carries each parked session.
func TestMoveTab(t *testing.T) {
	cases := []struct {
		name             string
		from, to, active int
		wantOrder        []int // positions expressed as original indices
		wantActive       int
	}{
		{"forward, active follows", 0, 2, 2, []int{1, 2, 0, 3}, 1},
		{"forward, moved is active", 0, 2, 0, []int{1, 2, 0, 3}, 2},
		{"forward, active past range", 1, 2, 3, []int{0, 2, 1, 3}, 3},
		{"backward to front", 3, 0, 1, []int{3, 0, 1, 2}, 2},
		{"no-op", 2, 2, 1, []int{0, 1, 2, 3}, 1},
		{"to end, lobby (no active)", 0, 3, -1, []int{1, 2, 3, 0}, -1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			orig := []*courtTab{{}, {}, {}, {}}
			a := withSession(&App{tabs: append([]*courtTab(nil), orig...), activeTab: tc.active})
			a.moveTab(tc.from, tc.to)
			if a.activeTab != tc.wantActive {
				t.Errorf("activeTab = %d, want %d", a.activeTab, tc.wantActive)
			}
			if len(a.tabs) != len(orig) {
				t.Fatalf("len = %d, want %d", len(a.tabs), len(orig))
			}
			for pos, want := range tc.wantOrder {
				if a.tabs[pos] != orig[want] {
					t.Errorf("position %d holds the wrong tab (want original index %d)", pos, want)
				}
			}
		})
	}
}

// TestRederiveMessageDuckClearsStale pins the message-duck re-derivation shared by
// Frame and Background (the fix for "minimized music stays quiet after the message
// clears"): with the phase back at Idle, a stale musicDucked=true (left over from a
// message that finished while minimized) must flip to false so music returns to full
// volume — the derivation is the ONLY thing that lifts it, and before the fix it ran
// only in Frame, so a minimized tab stayed ducked until restore.
func TestRederiveMessageDuckClearsStale(t *testing.T) {
	a := testTabApp(t)
	a.d.Prefs.Update(func(
		sn *config.
			Settings) {

		sn.
			MusicDuckingOn =

			true

	})

	// ducking enabled, so the phase is what decides
	a.activeState().room = courtroom.NewCourtroom(courtroom.URLBuilder{}, nil, nil, nil, courtroom.NopAudio{})
	// A message finished (phase is Idle) but the duck flag is stale-true.
	a.activeScreen().musicDucked = true
	a.rederiveMessageDuck()
	if a.activeScreen().musicDucked {
		t.Error("an Idle phase must lift the message duck (music back to full), even with ducking enabled")
	}
}

// TestParkClearsMessageDuckBeforeVolumes pins the fix for "parked 35% into a room-less
// tab": parkActive must clear the ACTIVE room's message duck BEFORE it composes volumes,
// or (with MusicAcrossTabs ON, keeping the cross-tab stream audible) the mixer is left
// stuck at 35% with nothing on stage. The flag must be false after park regardless of
// whether a message was mid-flight when the switch happened.
func TestParkClearsMessageDuckBeforeVolumes(t *testing.T) {
	a := testTabApp(t)
	a.d.Prefs.Update(func(
		sn *config.
			Settings) {

		sn.
			MusicAcrossTabs =

			true

	})

	// the precondition: cross-tab stream stays audible
	if !a.allocateTab() {
		t.Fatal("allocate")
	}
	a.activeState().serverName, a.activeState().serverKey = "Srv", "wss://srv:2096"
	a.activeState().sess = courtroom.NewOfflineSession("Phoenix")
	a.activeScreen().musicDucked = true // a message was on stage when the user switched away

	a.parkActive()

	if a.activeScreen().musicDucked {
		t.Error("parkActive must clear the message duck before composing volumes (else the mixer sticks at 35%)")
	}
}

// TestTabPromptStateIsPerTab pins the bridge: each tab keeps its own login dialog input across switches, and a fresh
// session reset restores the closed, empty defaults without touching the other tab.
func TestTabPromptStateIsPerTab(t *testing.T) {
	const (
		firstUser  = "first"
		firstPass  = "one"
		secondUser = "second"
		secondPass = "two"
	)
	a := testTabApp(t)
	if !a.allocateTab() {
		t.Fatal("allocate first tab")
	}
	a.activeState().serverKey = "wss://first.example"
	a.activeState().sess = courtroom.NewOfflineSession()
	a.prompts().Load(firstUser, firstPass, true)
	a.prompts().Show()
	a.parkActive()

	if !a.allocateTab() {
		t.Fatal("allocate second tab")
	}
	a.activeState().sess = courtroom.NewOfflineSession()
	second := a.prompts()
	if second.Shown() || second.User() != "" || second.Pass() != "" || second.AutoLogin() {
		t.Fatalf("a fresh session must start with a closed, empty login dialog: shown=%v user=%q pass=%q auto=%v",
			second.Shown(), second.User(), second.Pass(), second.AutoLogin())
	}
	second.SetUser(secondUser)
	second.SetPass(secondPass)
	second.Show()

	a.activateTab(0)
	first := a.prompts()
	if !first.Shown() || first.User() != firstUser || first.Pass() != firstPass || !first.AutoLogin() {
		t.Fatalf("first tab lost its login dialog state: shown=%v user=%q pass=%q auto=%v",
			first.Shown(), first.User(), first.Pass(), first.AutoLogin())
	}
	a.activateTab(1)
	second = a.prompts()
	if !second.Shown() || second.User() != secondUser || second.Pass() != secondPass || second.AutoLogin() {
		t.Fatalf("second tab lost its login dialog state: shown=%v user=%q pass=%q auto=%v",
			second.Shown(), second.User(), second.Pass(), second.AutoLogin())
	}

	a.resetSessionState()
	if p := a.prompts(); p.Shown() || p.User() != "" || p.Pass() != "" || p.AutoLogin() {
		t.Fatalf("a fresh reset must restore login dialog defaults: shown=%v user=%q pass=%q auto=%v",
			p.Shown(), p.User(), p.Pass(), p.AutoLogin())
	}
	a.activateTab(0)
	if p := a.prompts(); !p.Shown() || p.User() != firstUser || p.Pass() != firstPass || !p.AutoLogin() {
		t.Fatalf("resetting one tab must not clear the other tab's prompts: shown=%v user=%q pass=%q auto=%v",
			p.Shown(), p.User(), p.Pass(), p.AutoLogin())
	}
}

// closing the active tab shows the tab that was active before it, when one is still open.
func TestClosingActiveTabReturnsToPreviousTab(t *testing.T) {
	a := froomApp(t)
	second := &courtTab{state: &sessionState{serverName: "Second", serverKey: "ws://second",
		sess: courtroom.NewOfflineSession("Maya")}}
	a.tabs = append(a.tabs, second)
	a.activateTab(1)
	if a.activeTab != 1 {
		t.Fatalf("setup: active tab = %d, want 1", a.activeTab)
	}

	a.Disconnect()

	if a.activeTab != 0 || len(a.tabs) != 1 {
		t.Fatalf("after closing the active tab: active=%d tabs=%d, want the previous tab (0) and one tab", a.activeTab, len(a.tabs))
	}
	if a.activeState().serverName != "Test Server" {
		t.Errorf("returned tab server = %q, want Test Server", a.activeState().serverName)
	}
}

// opening a dead pre-court tab keeps the tab (and its logs) and shows the latched reason in the disconnect
// dialog instead of tearing it down and losing the logs.
func TestDeadPreCourtTabKeepsLogsAndShowsReason(t *testing.T) {
	a := froomApp(t)
	deadState := &sessionState{serverName: "Dropped", serverKey: "ws://dropped",
		sess: courtroom.NewOfflineSession("Edgeworth")}
	deadState.logsRef().AppendIC(tab.ICLine{Text: "Edgeworth: kept line"})
	dead := &courtTab{state: deadState, dead: true, deadReason: "Banned: naughty"}
	a.tabs = append(a.tabs, dead)

	a.activateTab(1)

	if len(a.tabs) != 2 || a.activeTab != 1 {
		t.Fatalf("dead pre-court tab was torn down: tabs=%d active=%d, want it kept", len(a.tabs), a.activeTab)
	}
	if !a.activeScreen().disconnectDlg.open {
		t.Fatal("opening a dead pre-court tab must show its reason (disconnect dialog)")
	}
	if got := a.activeScreen().disconnectDlg.reason.raw; got != "Banned: naughty" {
		t.Errorf("dialog reason = %q, want the latched reason", got)
	}
	if len(a.tabs[1].state.logsRef().IC()) == 0 {
		t.Error("the dead tab's logs were lost")
	}
}

// a dead tab with no session at all is kept with the latched reason on the lobby rather than silently closed.
func TestDeadTabWithNoSessionKeepsReason(t *testing.T) {
	a := froomApp(t)
	dead := &courtTab{state: &sessionState{serverName: "Dropped", serverKey: "ws://dropped"},
		dead: true, deadReason: "Kicked: afk"}
	a.tabs = append(a.tabs, dead)

	a.activateTab(1)

	if len(a.tabs) != 2 || a.activeTab != 1 {
		t.Fatalf("session-less dead tab was closed: tabs=%d active=%d", len(a.tabs), a.activeTab)
	}
	if !strings.Contains(a.connErr, "Kicked: afk") {
		t.Errorf("latched reason not shown: connErr = %q", a.connErr)
	}
}

// collectOpenTabs remembers how many added-player tabs belong to a first-player tab and keeps them (not as
// duplicate-URL entries).
func TestCollectOpenTabsRemembersAddedPlayers(t *testing.T) {
	a := testTabApp(t)
	conn := &connection.Connection{}
	first := &courtTab{state: &sessionState{serverName: "Srv", serverKey: "wss://srv:2096", conn: conn, playerID: connection.FirstPlayerID}}
	added1 := &courtTab{state: &sessionState{serverName: "Srv", serverKey: "wss://srv:2096", conn: conn, playerID: 1}}
	added2 := &courtTab{state: &sessionState{serverName: "Srv", serverKey: "wss://srv:2096", conn: conn, playerID: 2}}
	a.tabs = []*courtTab{first, added1, added2}
	a.activeTab = 0

	got := a.collectOpenTabs()
	if len(got) != 1 {
		t.Fatalf("collected %d entries, want 1 with added players: %+v", len(got), got)
	}
	if got[0].AddedPlayers != 2 {
		t.Errorf("remembered added players = %d, want 2", got[0].AddedPlayers)
	}
	if got[0].Name != "Srv" || got[0].URL != "wss://srv:2096" {
		t.Errorf("first player entry = %+v", got[0])
	}
}

// drawing the tab strip allocates no memory.
func TestTabBarRectsDoNotAllocate(t *testing.T) {
	a, cleanup := stageTwoTabs(t)
	defer cleanup()
	a.tabBarRects(1200, 700) // warm the layout caches once
	n := testing.AllocsPerRun(20, func() {
		_, _ = a.tabBarRects(1200, 700)
	})
	if n != 0 {
		t.Errorf("tabBarRects allocates %.1f objects per call, want 0", n)
	}
}

// closing the active tab drops it from the return history.
func TestCloseActiveTabPrunesHistory(t *testing.T) {
	a := froomApp(t)
	second := &courtTab{state: &sessionState{serverName: "Second", serverKey: "ws://second",
		sess: courtroom.NewOfflineSession("Maya")}}
	a.tabs = append(a.tabs, second)
	a.activateTab(1)
	a.Disconnect()
	for _, t2 := range a.tabHistory {
		if t2 == second {
			t.Error("closed active tab stayed in the return history")
		}
	}
}

// allocateTab must never make the new tab share the previous active tab's session state.
func TestAllocateTabDoesNotShareStateWithTheActiveTab(t *testing.T) {
	a := testTabApp(t)
	old := &courtTab{state: &sessionState{serverName: "Srv", serverKey: "ws://srv.example"}}
	a.tabs = []*courtTab{old}
	a.activeTab = 0
	oldState := old.state
	oldLen := len(a.tabs)

	if !a.allocateTab() {
		t.Fatal("allocateTab refused")
	}
	if len(a.tabs) != oldLen+1 {
		t.Fatalf("tabs = %d, want %d", len(a.tabs), oldLen+1)
	}
	newTab := a.tabs[a.activeTab]
	if newTab.state == oldState {
		t.Fatal("new tab shares the previous active tab's session state")
	}
	if old.state == nil {
		// The old tab must keep its own state, never nil it out.
		t.Fatal("old tab lost its state")
	}
}

// The return history skips dead tabs, tabs without a session and tabs no longer open; a live tab is returned once
// and not again.
func TestTakePreviousActiveTabSkipsDeadAndClosed(t *testing.T) {
	a := testTabApp(t)
	live := &courtTab{state: &sessionState{sess: courtroom.NewOfflineSession("Phoenix")}}
	dead := &courtTab{dead: true, state: &sessionState{}}
	gone := &courtTab{state: &sessionState{}}
	a.tabs = []*courtTab{live, dead}
	a.tabHistory = []*courtTab{live, dead, gone} // newest last

	if got := a.takePreviousActiveTab(); got != 0 {
		t.Fatalf("return target = %d, want the live tab at index 0", got)
	}
	if got := a.takePreviousActiveTab(); got != -1 {
		t.Fatalf("second take = %d, want -1 after the live tab was consumed", got)
	}
}

// Closing a tab removes it from the return history so a later close can never return to it.
func TestClosingTabPrunesTabHistory(t *testing.T) {
	a := testTabApp(t)
	keep := &courtTab{state: &sessionState{serverName: "Keep"}}
	gone := &courtTab{state: &sessionState{serverName: "Gone"}}
	a.tabs = []*courtTab{gone, keep}
	a.activeTab = 1
	a.tabHistory = []*courtTab{gone}

	a.closeParkedTab(0)

	if len(a.tabHistory) != 0 {
		t.Fatalf("tabHistory still holds a closed tab: %d entries", len(a.tabHistory))
	}
}

// The pinned pass must read and write the PINNED tab's view state, never the active tab's.
func TestPinnedSendUsesPinnedTabsEmotes(t *testing.T) {
	a := testTabApp(t)
	a.activeState().sess = courtroom.NewOfflineSession("Phoenix")
	a.activeState().sess.MyCharID = 1
	a.activeScreen().emotes = []courtroom.Emote{{Anim: "ACTIVE_EMOTE", Preanim: "-"}}

	var sent []protocol.Packet
	pinnedSess := courtroom.NewSession(func(p protocol.Packet) error { sent = append(sent, p); return nil }, "")
	pinnedSess.MyCharID = 4242
	pin := &courtTab{state: &sessionState{sess: pinnedSess, draft: &tab.Draft{Side: "wit", IC: "hello"}}}
	a.tabs = append(a.tabs, pin)
	a.splitTab = pin
	a.tabScreen(pin).emotes = []courtroom.Emote{{Anim: "PINNED_EMOTE", Preanim: "-"}}

	a.sendICSplit()

	if len(sent) != 1 {
		t.Fatalf("want one MS on the pinned conn, got %d", len(sent))
	}
	if !slices.Contains(sent[0].Fields, "PINNED_EMOTE") {
		t.Errorf("pinned pane sent with the active tab's emote: fields=%v", sent[0].Fields)
	}
}
