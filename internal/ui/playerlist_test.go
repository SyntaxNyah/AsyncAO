package ui

import (
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/tab"
)

// TestUIDLess pins that UIDs sort numerically (so "10" follows "2", not the
// lexical "10" < "2"), with a lexical fallback for the odd non-numeric id.
func TestUIDLess(t *testing.T) {
	if !uidLess("2", "10") {
		t.Error("uidLess(2,10) = false, want true (numeric)")
	}
	if uidLess("10", "2") {
		t.Error("uidLess(10,2) = true, want false")
	}
	if uidLess("x", "x") {
		t.Error("equal non-numeric must be false")
	}
}

// TestPlayerRosterOrder pins the three roster sorts: UID (numeric), Name
// (case-insensitive IC name), and Speaking (the current speaker floats up).
func TestPlayerRosterOrder(t *testing.T) {
	a := newTestApp(t, bareTestApp, nil)
	a.activeScreen().rosterLegacy = true // snapshot path: rosterView() == areaPlayers
	a.activeScreen().areaPlayers = []areaPlayer{
		{uid: "10", name: "zeta", showname: "Zed"},
		{uid: "2", name: "alpha"},
		{uid: "7", name: "mike", showname: "Mike"},
	}
	a.activeScreen().areaListAt = time.Now()

	a.activeScreen().playerSort = playerSortUID
	ord := a.playerRosterOrder("")
	if a.activeScreen().areaPlayers[ord[0]].uid != "2" || a.activeScreen().areaPlayers[ord[1]].uid != "7" || a.activeScreen().areaPlayers[ord[2]].uid != "10" {
		t.Errorf("UID order = [%s %s %s], want [2 7 10]",
			a.activeScreen().areaPlayers[ord[0]].uid, a.activeScreen().areaPlayers[ord[1]].uid, a.activeScreen().areaPlayers[ord[2]].uid)
	}

	a.activeScreen().playerSort = playerSortName
	ord = a.playerRosterOrder("")
	if a.activeScreen().areaPlayers[ord[0]].name != "alpha" || a.activeScreen().areaPlayers[ord[2]].showname != "Zed" {
		t.Errorf("Name order first=%q last=%q, want alpha…Zed",
			a.activeScreen().areaPlayers[ord[0]].name, a.activeScreen().areaPlayers[ord[2]].showname)
	}

	a.activeScreen().playerSort = playerSortSpeaking
	ord = a.playerRosterOrder("mike") // Mike's char name == the speaker
	if a.activeScreen().areaPlayers[ord[0]].name != "mike" {
		t.Errorf("Speaking order first=%q, want mike (the speaker)", a.activeScreen().areaPlayers[ord[0]].name)
	}
}

// TestPlayerRosterRowsGrouped pins the /gas grouped display: a header per area
// in parse order, that area's players under it (sorted by the active mode), and
// the player rows still index into areaPlayers (the icon-cache key).
func TestPlayerRosterRowsGrouped(t *testing.T) {
	a := newTestApp(t, bareTestApp, nil)
	a.activeScreen().rosterLegacy = true // snapshot path: rosterView() == areaPlayers
	a.activeScreen().areaPlayers = []areaPlayer{
		{uid: "0", name: "phoenix", area: "Lobby"},
		{uid: "5", name: "maya", area: "Lobby"},
		{uid: "3", name: "kanade", area: "Pizza Room 3"},
	}
	a.activeScreen().areaListAt = time.Now()
	a.activeScreen().playerSort = playerSortUID

	rows := a.playerRosterRows("") // [hdr Lobby(2)] [0] [5] [hdr Pizza(1)] [3]
	if len(rows) != 5 {
		t.Fatalf("rows = %d, want 5 (2 headers + 3 players)", len(rows))
	}
	if !rows[0].header || rows[0].area != "Lobby" || rows[0].count != 2 {
		t.Errorf("row0 = %+v, want Lobby header count 2", rows[0])
	}
	if rows[1].header || a.activeScreen().areaPlayers[rows[1].idx].uid != "0" {
		t.Errorf("row1 = %+v, want player uid 0", rows[1])
	}
	if !rows[3].header || rows[3].area != "Pizza Room 3" || rows[3].count != 1 {
		t.Errorf("row3 = %+v, want Pizza Room 3 header count 1", rows[3])
	}
	if rows[4].header || a.activeScreen().areaPlayers[rows[4].idx].uid != "3" {
		t.Errorf("row4 = %+v, want player uid 3", rows[4])
	}
}

// TestPlayerRosterRowsAreaSort pins the Rooms button: the /gas area GROUPS reorder
// by mode — default keeps the server's /gas (parse) order, A→Z sorts by name, and
// "Most" puts the fullest room first. Flipping the mode between calls also proves
// the grouped-rows memo invalidates on playerAreaSort (else the cached order leaks).
func TestPlayerRosterRowsAreaSort(t *testing.T) {
	a := newTestApp(t, bareTestApp, nil)
	a.activeScreen().rosterLegacy = true // snapshot path: rosterView() == areaPlayers
	// /gas parse order: Courtroom 2 (3 players), Basement (1), Courtroom 1 (2).
	a.activeScreen().areaPlayers = []areaPlayer{
		{uid: "0", name: "a", area: "Courtroom 2"},
		{uid: "1", name: "b", area: "Courtroom 2"},
		{uid: "2", name: "c", area: "Courtroom 2"},
		{uid: "3", name: "d", area: "Basement"},
		{uid: "4", name: "e", area: "Courtroom 1"},
		{uid: "5", name: "f", area: "Courtroom 1"},
	}
	a.activeScreen().areaListAt = time.Now()
	a.activeScreen().playerSort = playerSortUID

	headerAreas := func() []string {
		var out []string
		for _, rw := range a.playerRosterRows("") {
			if rw.header {
				out = append(out, rw.area)
			}
		}
		return out
	}

	a.activeScreen().playerAreaSort = areaSortGas
	if got := headerAreas(); !equalStrings(got, []string{"Courtroom 2", "Basement", "Courtroom 1"}) {
		t.Errorf("/gas order = %v, want [Courtroom 2 Basement Courtroom 1]", got)
	}
	a.activeScreen().playerAreaSort = areaSortName
	if got := headerAreas(); !equalStrings(got, []string{"Basement", "Courtroom 1", "Courtroom 2"}) {
		t.Errorf("A→Z order = %v, want [Basement Courtroom 1 Courtroom 2]", got)
	}
	a.activeScreen().playerAreaSort = areaSortPop
	if got := headerAreas(); !equalStrings(got, []string{"Courtroom 2", "Courtroom 1", "Basement"}) {
		t.Errorf("most-populated = %v, want [Courtroom 2(3) Courtroom 1(2) Basement(1)]", got)
	}
}

// TestPlayerRosterRowsLiveUsesGasOrder pins the bug fix: on the LIVE (PR/PU)
// roster — which is UID-ordered — the grouped area headers must NOT follow the
// lowest-UID player's area. They follow OUR area first, then the server's /gas
// order (from the areaPlayers snapshot). Reproduces the report: UID 0 (Marty) in
// "Pizza Room 1" must not sit above the "Lobby" we're standing in.
func TestPlayerRosterRowsLiveUsesGasOrder(t *testing.T) {
	a := newTestApp(t, bareTestApp, nil)
	a.activeScreen().livePlayersOn = true // rosterView() == liveRoster (UID order)
	a.activeScreen().liveRoster = []areaPlayer{
		{uid: "0", name: "marty", area: "Pizza Room 1"}, // lowest UID, different area
		{uid: "1", name: "miles", area: "Lobby"},
		{uid: "2", name: "pam", area: "Movie Studio 1"},
	}
	a.activeScreen().liveRosterAt = time.Now()
	// The /gas snapshot (areaPlayers) lists areas in the server's own order.
	a.activeScreen().areaPlayers = []areaPlayer{
		{uid: "1", area: "Lobby"},
		{uid: "2", area: "Movie Studio 1"},
		{uid: "0", area: "Pizza Room 1"},
	}
	a.activeScreen().areaListAt = time.Now()
	a.activeState().curArea = "Lobby" // sess is nil here, so myAreaName falls back to curArea
	a.activeScreen().playerSort = playerSortUID
	a.activeScreen().playerAreaSort = areaSortGas

	var headers []string
	for _, rw := range a.playerRosterRows("") {
		if rw.header {
			headers = append(headers, rw.area)
		}
	}
	if !equalStrings(headers, []string{"Lobby", "Movie Studio 1", "Pizza Room 1"}) {
		t.Errorf("default order = %v, want [Lobby, Movie Studio 1, Pizza Room 1] (our area + /gas order, NOT the UID-first-seen Pizza Room 1)", headers)
	}
}

// TestPlayerRosterRowsFlat pins that a single-area roster (/ga) yields no
// headers — just the flat sorted player rows.
func TestPlayerRosterRowsFlat(t *testing.T) {
	a := newTestApp(t, bareTestApp, nil)
	a.activeScreen().rosterLegacy = true // snapshot path: rosterView() == areaPlayers
	a.activeScreen().areaPlayers = []areaPlayer{
		{uid: "5", name: "maya", area: "Lobby"},
		{uid: "0", name: "phoenix", area: "Lobby"},
	}
	a.activeScreen().areaListAt = time.Now()
	a.activeScreen().playerSort = playerSortUID
	rows := a.playerRosterRows("")
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want 2 (no headers for one area)", len(rows))
	}
	for _, rw := range rows {
		if rw.header {
			t.Fatal("a single-area roster must have no group headers")
		}
	}
	if a.activeScreen().areaPlayers[rows[0].idx].uid != "0" { // UID sort
		t.Errorf("first row uid = %q, want 0", a.activeScreen().areaPlayers[rows[0].idx].uid)
	}
}

// TestRosterNameOOCFallback pins the display-name chain: showname, else the OOC
// name (an iniswapper with no showname), else the character.
func TestRosterNameOOCFallback(t *testing.T) {
	cases := []struct {
		p    areaPlayer
		want string
	}{
		{areaPlayer{name: "phoenix", showname: "Nick", ooc: "wright"}, "Nick"},
		{areaPlayer{name: "phoenix", ooc: "wright"}, "wright"}, // no showname → OOC
		{areaPlayer{name: "phoenix"}, "phoenix"},               // neither → character
	}
	for _, tc := range cases {
		if got := rosterName(&tc.p); got != tc.want {
			t.Errorf("rosterName(%+v) = %q, want %q", tc.p, got, tc.want)
		}
	}
}

// TestCMNameSet pins that the CM marker source excludes ""/FREE and splits a
// multi-CM list into individual names.
func TestCMNameSet(t *testing.T) {
	a := newTestApp(t, bareTestApp, nil)
	a.activeState().sess = &courtroom.Session{AreaInfo: []courtroom.AreaInfo{
		{CM: "FREE"},
		{CM: "Phoenix, Edgeworth"},
		{CM: ""},
	}}
	set := a.cmNameSet()
	if !set["phoenix"] || !set["edgeworth"] {
		t.Errorf("cmNameSet = %v, want phoenix+edgeworth", set)
	}
	if set["free"] {
		t.Error("FREE must not be a CM name")
	}
}

// TestCurAreaPlayers pins the live ARUP count lookup: matched by area name,
// area-0 fallback on a fresh join, and ok=false when the server hasn't reported
// the count (-1).
func TestCurAreaPlayers(t *testing.T) {
	a := newTestApp(t, bareTestApp, nil)
	a.activeState().sess = &courtroom.Session{
		Areas:    []string{"Lobby", "Courtroom"},
		AreaInfo: []courtroom.AreaInfo{{Players: 5}, {Players: 2}},
	}
	a.activeState().curArea = "Courtroom"
	if n, ok := a.curAreaPlayers(); !ok || n != 2 {
		t.Errorf("Courtroom = %d,%v, want 2,true", n, ok)
	}
	a.activeState().curArea = "" // fresh join → assume the spawn area (index 0)
	if n, ok := a.curAreaPlayers(); !ok || n != 5 {
		t.Errorf("fresh join = %d,%v, want 5,true (area 0)", n, ok)
	}
	a.activeState().sess.AreaInfo[0].Players = -1 // server hasn't reported it
	if _, ok := a.curAreaPlayers(); ok {
		t.Error("Players=-1 must give ok=false")
	}
}

// TestJumpToAreaSelectsAndSends pins the consolidated jump path: it moves the
// optimistic local selection (curArea) AND sends the MC area transfer, so every
// jump entry point (header click, cards, chips, auto-follow) updates the
// current-area highlight — the reported "click to jump doesn't select" bug.
// Per-area scrollback is OFF here (the default), so switchAreaScrollback no-ops
// and exactly one MC packet goes out.
func TestJumpToAreaSelectsAndSends(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	var sent []protocol.Packet
	a.activeState().sess = courtroom.NewSession(func(p protocol.Packet) error { sent = append(sent, p); return nil }, "")

	a.jumpToArea("Courtroom 2")

	if a.activeState().curArea != "Courtroom 2" {
		t.Errorf("jump must set the optimistic selection, curArea = %q", a.activeState().curArea)
	}
	if len(sent) != 1 || sent[0].Header != "MC" {
		t.Fatalf("want exactly one MC transfer out, got %+v", sent)
	}
	if sent[0].Field(0) != "Courtroom 2" {
		t.Errorf("MC must carry the target area, field0 = %q", sent[0].Field(0))
	}
}

// TestJumpToAreaDrivesScrollback pins that jumpToArea runs switchAreaScrollback
// BEFORE curArea moves: the outgoing area's log is keyed on the OLD curArea, so
// jumping away saves it under the previous name and jumping back restores it.
// If the order were reversed, the save would land under the new area and the
// old log would be lost.
func TestJumpToAreaDrivesScrollback(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.d.Prefs.Update(func(
		sn *config.
			Settings) {

		sn.
			PerAreaScroll =

			true

	})

	a.activeState().sess = courtroom.NewSession(func(protocol.Packet) error { return nil }, "")
	a.activeState().curArea = "C1"
	a.logs().AppendIC(tab.ICLine{Text: "c1 line"})

	a.jumpToArea("C2") // saves "c1 line" under the OLD curArea (C1), loads empty C2
	if ic := a.logs().IC(); len(ic) != 0 {
		t.Fatalf("entering a fresh area must start empty, got %d", len(ic))
	}
	if a.activeState().curArea != "C2" {
		t.Fatalf("jump must advance curArea, got %q", a.activeState().curArea)
	}

	a.jumpToArea("C1") // back to C1 → its saved line returns
	if ic := a.logs().IC(); len(ic) != 1 || ic[0].Text != "c1 line" {
		t.Fatalf("returning to an area must restore its log, got %v", ic)
	}
}

// TestJumpToAreaGuards pins the early-return: a nil session or an empty area
// name leaves the selection and the IC log untouched (no half-applied jump).
func TestJumpToAreaGuards(t *testing.T) {
	// nil session: nothing to transfer to.
	a := newTestApp(t, fullTestApp, nil)
	a.d.Prefs.Update(func(
		sn *config.
			Settings) {

		sn.
			PerAreaScroll =

			true

	})

	a.activeState().curArea = "orig"
	a.logs().AppendIC(tab.ICLine{Text: "keep me"})
	a.jumpToArea("Elsewhere")
	if ic := a.logs().IC(); a.activeState().curArea != "orig" || len(ic) != 1 || ic[0].Text != "keep me" {
		t.Errorf("nil sess must no-op, got curArea=%q log=%v", a.activeState().curArea, ic)
	}

	// Live session but empty area name (the guard's other half).
	a.activeState().sess = courtroom.NewSession(func(protocol.Packet) error { return nil }, "")
	a.jumpToArea("")
	if ic := a.logs().IC(); a.activeState().curArea != "orig" || len(ic) != 1 || ic[0].Text != "keep me" {
		t.Errorf("empty area must no-op, got curArea=%q log=%v", a.activeState().curArea, ic)
	}
}

// scrollFollowTestApp builds a grouped roster with a known geometry for the
// scroll-into-view math: at playerPct=100 a player row is playerRowH (44) and a
// header is playerHeaderH (26). Rows come out as
//
//	row0 hdr Lobby         top=0   h=26
//	row1 player (phoenix)  top=26  h=44
//	row2 player (maya)     top=70  h=44
//	row3 hdr Pizza Room 3  top=114 h=26
//	row4 player (kanade)   top=140 h=44
//
// so "Lobby" is the above-the-viewport header (top 0) and "Pizza Room 3" the
// below-it header (top 114) — the two nudge directions.
func scrollFollowTestApp(t testing.TB) *App {
	a := newTestApp(t, bareTestApp, nil)
	a.activeScreen().rosterLegacy = true // snapshot path: rosterView() == areaPlayers
	a.playerPct = 100                    // zero value would make player rows 0-high and collapse the geometry
	a.activeScreen().areaPlayers = []areaPlayer{
		{uid: "0", name: "phoenix", area: "Lobby"},
		{uid: "5", name: "maya", area: "Lobby"},
		{uid: "3", name: "kanade", area: "Pizza Room 3"},
	}
	a.activeScreen().areaListAt = time.Now()
	a.activeScreen().playerSort = playerSortUID
	return a
}

// TestScrollAreaIntoView pins the nudge math: a header below the viewport pulls
// the scroll down just enough to reveal it (top+headerH-viewH), one above pulls up
// to its top, an already-visible header is left alone, the scroll never goes
// negative, and an unknown/absent area is a clean no-op.
func TestScrollAreaIntoView(t *testing.T) {
	const (
		lobbyTop = int32(0)   // header rows: Lobby at content-space top 0
		pizzaTop = int32(114) // Pizza Room 3 header at top 114
	)
	cases := []struct {
		name    string
		area    string
		start   int32
		viewH   int32
		want    int32
		wantMsg string
	}{
		{
			name: "below viewport pulls down to reveal", area: "Pizza Room 3",
			start: 0, viewH: 100,
			// pizzaTop(114)+headerH(26) - viewH(100) = 40
			want: pizzaTop + playerHeaderH - 100, wantMsg: "scroll to bottom-align the header",
		},
		{
			name: "above viewport pulls up to its top", area: "Lobby",
			start: 60, viewH: 100,
			want: lobbyTop, wantMsg: "scroll up to the header's top",
		},
		{
			name: "already fully visible is unchanged", area: "Pizza Room 3",
			start: 50, viewH: 200, // header 114..140 fits inside 50..250
			want: 50, wantMsg: "no nudge when it already fits",
		},
		{
			name: "clamp keeps scroll non-negative", area: "Lobby",
			start: -30, viewH: 100, // Lobby top 0 < scroll(-30)? no (0 > -30) → below branch would push down; clamp still ≥0
			want: 0, wantMsg: "scroll clamps at 0",
		},
		{
			name: "unknown area is a no-op", area: "Nowhere",
			start: 77, viewH: 100,
			want: 77, wantMsg: "leave the scroll alone for a missing header",
		},
		{
			name: "empty area is a no-op", area: "",
			start: 77, viewH: 100,
			want: 77, wantMsg: "empty target leaves the scroll alone",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := scrollFollowTestApp(t)
			rows := a.playerRosterRows("")
			a.activeScreen().playerScroll = tc.start
			a.scrollAreaIntoView(tc.area, rows, tc.viewH)
			if a.activeScreen().playerScroll != tc.want {
				t.Errorf("%s: playerScroll = %d, want %d", tc.wantMsg, a.activeScreen().playerScroll, tc.want)
			}
		})
	}
}

// TestScrollAreaIntoViewFlatRoster pins that a flat /ga roster (no area headers)
// is a no-op: there's no header to scroll to, so the follow leaves the scroll put.
func TestScrollAreaIntoViewFlatRoster(t *testing.T) {
	a := newTestApp(t, bareTestApp, nil)
	a.activeScreen().rosterLegacy = true
	a.playerPct = 100
	a.activeScreen().areaPlayers = []areaPlayer{ // single area → flat rows, no headers
		{uid: "0", name: "phoenix", area: "Lobby"},
		{uid: "1", name: "maya", area: "Lobby"},
	}
	a.activeScreen().areaListAt = time.Now()
	rows := a.playerRosterRows("")
	a.activeScreen().playerScroll = 42
	a.scrollAreaIntoView("Lobby", rows, 100)
	if a.activeScreen().playerScroll != 42 {
		t.Errorf("flat roster must not scroll (no headers), playerScroll = %d, want 42", a.activeScreen().playerScroll)
	}
}

// TestApplyAreaJumpFollowLifecycle pins the latch: while armed and before the
// deadline it nudges the target header into view; once the deadline passes it
// disarms (both fields cleared) and leaves the scroll alone; disarmed it's a
// no-op. Uses frameNow to drive a.wallNow() deterministically.
func TestApplyAreaJumpFollowLifecycle(t *testing.T) {
	base := time.Unix(1_000, 0)

	t.Run("armed and live nudges", func(t *testing.T) {
		a := scrollFollowTestApp(t)
		a.frameNow = base
		rows := a.playerRosterRows("")
		a.activeScreen().areaJumpFollow = "Pizza Room 3"
		a.activeScreen().areaJumpFollowUntil = base.Add(time.Second) // still in the window
		a.activeScreen().playerScroll = 0
		a.applyAreaJumpFollow(rows, 100)
		if want := int32(114) + playerHeaderH - 100; a.activeScreen().playerScroll != want {
			t.Errorf("armed+live must nudge, playerScroll = %d, want %d", a.activeScreen().playerScroll, want)
		}
		if a.activeScreen().areaJumpFollow != "Pizza Room 3" {
			t.Errorf("still-live latch must stay armed, got %q", a.activeScreen().areaJumpFollow)
		}
	})

	t.Run("past deadline disarms and holds scroll", func(t *testing.T) {
		a := scrollFollowTestApp(t)
		a.frameNow = base
		rows := a.playerRosterRows("")
		a.activeScreen().areaJumpFollow = "Pizza Room 3"
		a.activeScreen().areaJumpFollowUntil = base // now is NOT before the deadline → expired
		a.activeScreen().playerScroll = 5
		a.applyAreaJumpFollow(rows, 100)
		if a.activeScreen().playerScroll != 5 {
			t.Errorf("expired latch must not move the scroll, playerScroll = %d, want 5", a.activeScreen().playerScroll)
		}
		if a.activeScreen().areaJumpFollow != "" || !a.activeScreen().areaJumpFollowUntil.IsZero() {
			t.Errorf("expiry must clear the latch, got %q / %v", a.activeScreen().areaJumpFollow, a.activeScreen().areaJumpFollowUntil)
		}
	})

	t.Run("disarmed is a no-op", func(t *testing.T) {
		a := scrollFollowTestApp(t)
		a.frameNow = base
		rows := a.playerRosterRows("")
		a.activeScreen().areaJumpFollow = "" // disarmed
		a.activeScreen().playerScroll = 9
		a.applyAreaJumpFollow(rows, 100)
		if a.activeScreen().playerScroll != 9 {
			t.Errorf("disarmed latch must be a no-op, playerScroll = %d, want 9", a.activeScreen().playerScroll)
		}
	})
}

// TestJumpToAreaArmsFollow pins that jumping arms the scroll-follow latch with the
// target area and a deadline one window out — the state the per-frame nudge reads.
// Driven through jumpToArea (with a live session, or the guard returns early) so the
// arming site, not just the field, is covered.
func TestJumpToAreaArmsFollow(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	base := time.Unix(2_000, 0)
	a.frameNow = base
	a.activeState().sess = courtroom.NewSession(func(protocol.Packet) error { return nil }, "")

	a.jumpToArea("Courtroom 2")

	if a.activeScreen().areaJumpFollow != "Courtroom 2" {
		t.Errorf("jump must arm the follow with the target, got %q", a.activeScreen().areaJumpFollow)
	}
	if want := base.Add(areaJumpFollowWindow); !a.activeScreen().areaJumpFollowUntil.Equal(want) {
		t.Errorf("follow deadline = %v, want now+window %v", a.activeScreen().areaJumpFollowUntil, want)
	}
}

// TestAreaIDByName pins the room-id lookup: a name resolves to its index in the server's area list (0 = the
// first room), and an unknown/empty name or a session-less App resolves nothing rather than guessing room 0.
func TestAreaIDByName(t *testing.T) {
	a := newTestApp(t, bareTestApp, nil)
	if _, ok := a.areaIDByName("Lobby"); ok {
		t.Error("nil session must not resolve an area id")
	}
	a.activeState().sess = &courtroom.Session{Areas: []string{"Lobby", "Courtroom 2"}}
	if id, ok := a.areaIDByName("Lobby"); !ok || id != 0 {
		t.Errorf("Lobby = %d,%v, want 0,true (the first room is ID 0)", id, ok)
	}
	if id, ok := a.areaIDByName("Courtroom 2"); !ok || id != 1 {
		t.Errorf("Courtroom 2 = %d,%v, want 1,true", id, ok)
	}
	if _, ok := a.areaIDByName("Nowhere"); ok {
		t.Error("an unknown area name must not resolve")
	}
	if _, ok := a.areaIDByName(""); ok {
		t.Error("a nameless block must not resolve")
	}
}

// TestAreaHeaderText pins the grouped header's label: name, room id when known, player count.
func TestAreaHeaderText(t *testing.T) {
	cases := []struct {
		name   string
		areaID int
		count  int
		want   string
	}{
		{"Lobby", 0, 3, "Lobby  ·  ID 0  ·  3 player(s)"},
		{"Basement", 4, 1, "Basement  ·  ID 4  ·  1 player(s)"},
		{"Lobby", noAreaID, 2, "Lobby  ·  2 player(s)"}, // unresolved id: no fake ID 0
		{"", noAreaID, 1, "(unnamed area)  ·  1 player(s)"},
	}
	for _, tc := range cases {
		if got := areaHeaderText(tc.name, tc.areaID, tc.count); got != tc.want {
			t.Errorf("areaHeaderText(%q, %d, %d) = %q, want %q", tc.name, tc.areaID, tc.count, got, tc.want)
		}
	}
}

// TestRoomIdentity pins the shared name+id formatter the header and the flat strip both use.
func TestRoomIdentity(t *testing.T) {
	cases := []struct {
		name  string
		id    int
		hasID bool
		want  string
	}{
		{"Lobby", 0, true, "Lobby  ·  ID 0"},
		{"", 2, true, "ID 2"},
		{"Lobby", 0, false, "Lobby"},
		{"", 0, false, ""},
	}
	for _, tc := range cases {
		if got := roomIdentity(tc.name, tc.id, tc.hasID); got != tc.want {
			t.Errorf("roomIdentity(%q, %d, %v) = %q, want %q", tc.name, tc.id, tc.hasID, got, tc.want)
		}
	}
}
