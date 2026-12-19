package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
)

// TestTabChipShowsCharacterAndArea pins the chip text: every tab's chip shows the server name followed by the character and
// the area when known, including added players (no "player N" suffix).
func TestTabChipShowsCharacterAndArea(t *testing.T) {
	activeState := &sessionState{serverName: "Srv", curArea: "Lobby", sess: courtroom.NewOfflineSession("Phoenix")}
	activeState.sess.MyCharID = 0
	bgState := &sessionState{serverName: "Srv", curArea: "Court", sess: courtroom.NewOfflineSession("Edgeworth")}
	bgState.sess.MyCharID = 0
	bgState.sess.PlayerID = 4
	bgState.isAddedPlayer = true

	a := newTestApp(t, fullTestApp, nil)
	a.tabs = []*courtTab{{state: activeState}, {state: bgState}, {state: bgState}}
	a.activeTab = 0
	a.tabs[0].state = activeState

	if got := a.tabChipLabel(0); got != "Srv · Phoenix · Lobby" {
		t.Errorf("active chip = %q, want server, character and area", got)
	}
	if got := a.tabChipLabel(1); got != "Srv · Edgeworth · Court" {
		t.Errorf("added-player chip = %q, want server, character and area", got)
	}
	a.tabs[1].unread = 2
	if got := a.tabChipLabel(1); got != "Srv · Edgeworth · Court (2)" {
		t.Errorf("unread chip = %q, want the count after the area", got)
	}
	a.tabs[2].dead = true
	if got := a.tabChipLabel(2); got != "Srv · Edgeworth · Court ✕" {
		t.Errorf("dead chip = %q, want the dead mark", got)
	}
}

// TestTabChipClipsEachPart pins that long server, character and area names are each clipped.
func TestTabChipClipsEachPart(t *testing.T) {
	got := buildTabChipLabel(tabChipKey{
		name: "VeryLongServerName",
		char: "VeryLongCharacterName",
		area: "VeryLongAreaName",
	})
	want := "VeryLongServer… · VeryLongCharac… · VeryLongAreaNa…"
	if got != want {
		t.Fatalf("label = %q, want %q", got, want)
	}
}

// TestTabChipReconnecting pins that a tab whose connection is reconnecting says so on its chip, active or background.
func TestTabChipReconnecting(t *testing.T) {
	if got := buildTabChipLabel(tabChipKey{name: "Srv", active: true, reconnecting: true}); got != "Srv (reconnecting)" {
		t.Errorf("active reconnecting chip = %q", got)
	}
	if got := buildTabChipLabel(tabChipKey{name: "Srv", char: "Phoenix", reconnecting: true, unread: 3}); got != "Srv · Phoenix (reconnecting)" {
		t.Errorf("background reconnecting chip = %q, want the reconnecting state over unread", got)
	}
}

// TestTabChipHidesDisabledSegments pins that each segment switch drops only its own part of the label, and that the
// status marks keep working when every segment is off.
func TestTabChipHidesDisabledSegments(t *testing.T) {
	base := tabChipKey{name: "Srv", char: "Phoenix", area: "Lobby", active: true}
	cases := []struct {
		name string
		hide tabLabelHide
		want string
	}{
		{"all shown", tabLabelHide{}, "Srv · Phoenix · Lobby"},
		{"character off", tabLabelHide{character: true}, "Srv · Lobby"},
		{"area off", tabLabelHide{area: true}, "Srv · Phoenix"},
		{"server off", tabLabelHide{server: true}, "Phoenix · Lobby"},
		{"all off", tabLabelHide{server: true, character: true, area: true}, "tab"},
	}
	for _, tc := range cases {
		key := base
		key.format.hide = tc.hide
		if got := buildTabChipLabel(key); got != tc.want {
			t.Errorf("%s: label = %q, want %q", tc.name, got, tc.want)
		}
	}
	dead := base
	dead.active, dead.dead = false, true
	dead.format.hide = tabLabelHide{server: true, character: true, area: true}
	if got := buildTabChipLabel(dead); got != "tab ✕" {
		t.Errorf("all segments off with a dead tab = %q, want the dead mark kept", got)
	}
	unread := base
	unread.active, unread.unread = false, 2
	unread.format.hide = tabLabelHide{server: true, area: true}
	if got := buildTabChipLabel(unread); got != "Phoenix (2)" {
		t.Errorf("character-only background tab = %q, want the unread count kept", got)
	}
}

// TestTabChipOrderAndDelimiter pins the saved segment order and delimiter, including an empty delimiter and a hidden
// segment skipped in the middle of reordered parts.
func TestTabChipOrderAndDelimiter(t *testing.T) {
	base := tabChipKey{name: "Srv", char: "Phoenix", area: "Lobby", active: true}
	cases := []struct {
		name   string
		format tabLabelFormat
		want   string
	}{
		{"custom delimiter", tabLabelFormat{order: config.DefaultTabLabelOrder, delimiter: " | ", set: true}, "Srv | Phoenix | Lobby"},
		{"reordered", tabLabelFormat{order: "area,server,character", delimiter: config.DefaultTabLabelDelimiter, set: true}, "Lobby · Srv · Phoenix"},
		{"empty delimiter", tabLabelFormat{order: config.DefaultTabLabelOrder, delimiter: "", set: true}, "SrvPhoenixLobby"},
		{"reordered with hidden character", tabLabelFormat{order: "area,character,server", delimiter: "-", hide: tabLabelHide{character: true}, set: true}, "Lobby-Srv"},
		{"invalid order falls back to the rest in default order", tabLabelFormat{order: "bogus,area", delimiter: "|", set: true}, "Lobby|Srv|Phoenix"},
	}
	for _, tc := range cases {
		key := base
		key.format = tc.format
		if got := buildTabChipLabel(key); got != tc.want {
			t.Errorf("%s: label = %q, want %q", tc.name, got, tc.want)
		}
	}
	dead := base
	dead.active, dead.dead = false, true
	dead.format = tabLabelFormat{order: "area,server,character", delimiter: " | ", set: true}
	if got := buildTabChipLabel(dead); got != "Lobby | Srv | Phoenix ✕" {
		t.Errorf("reordered dead tab = %q, want the dead mark after the last segment", got)
	}
}

// TestTabChipLabelFollowsSegmentSettings pins that open tabs pick up a changed segment switch: the memoized label
// rebuilds on its own, with no tab recreated or status change.
func TestTabChipLabelFollowsSegmentSettings(t *testing.T) {
	activeState := &sessionState{serverName: "Srv", curArea: "Lobby", sess: courtroom.NewOfflineSession("Phoenix")}
	activeState.sess.MyCharID = 0
	bgState := &sessionState{serverName: "Other", curArea: "Court", sess: courtroom.NewOfflineSession("Edgeworth")}
	bgState.sess.MyCharID = 0

	a := newTestApp(t, fullTestApp, nil)
	a.tabs = []*courtTab{{state: activeState}, {state: bgState}}
	a.activeTab = 0
	a.tabs[0].state = activeState

	if got := a.tabChipLabel(0); got != "Srv · Phoenix · Lobby" {
		t.Fatalf("default active chip = %q, want every segment", got)
	}
	if got := a.tabChipLabel(1); got != "Other · Edgeworth · Court" {
		t.Fatalf("default background chip = %q, want every segment", got)
	}

	a.d.Prefs.Update(func(sn *config.Settings) { sn.TabLabelArea = false })
	if got := a.tabChipLabel(0); got != "Srv · Phoenix" {
		t.Errorf("active chip after turning Area off = %q, want Srv · Phoenix", got)
	}
	if got := a.tabChipLabel(1); got != "Other · Edgeworth" {
		t.Errorf("background chip after turning Area off = %q, want Other · Edgeworth", got)
	}

	a.d.Prefs.Update(func(sn *config.Settings) { sn.TabLabelCharacter = false })
	if got := a.tabChipLabel(0); got != "Srv" {
		t.Errorf("active chip after turning Character off = %q, want Srv", got)
	}

	a.d.Prefs.Update(func(sn *config.Settings) { sn.TabLabelServer = false })
	if got := a.tabChipLabel(0); got != "tab" {
		t.Errorf("active chip with every segment off = %q, want the fallback label", got)
	}

	a.d.Prefs.Update(func(sn *config.Settings) { sn.TabLabelArea = true })
	if got := a.tabChipLabel(0); got != "Lobby" {
		t.Errorf("active chip with only Area on = %q, want Lobby", got)
	}
}

// TestTabChipLabelFollowsOrderAndDelimiter pins that open tabs rebuild their labels when the saved order or delimiter
// changes.
func TestTabChipLabelFollowsOrderAndDelimiter(t *testing.T) {
	activeState := &sessionState{serverName: "Srv", curArea: "Lobby", sess: courtroom.NewOfflineSession("Phoenix")}
	activeState.sess.MyCharID = 0
	bgState := &sessionState{serverName: "Other", curArea: "Court", sess: courtroom.NewOfflineSession("Edgeworth")}
	bgState.sess.MyCharID = 0

	a := newTestApp(t, fullTestApp, nil)
	a.tabs = []*courtTab{{state: activeState}, {state: bgState}}
	a.activeTab = 0
	a.tabs[0].state = activeState
	if got := a.tabChipLabel(0); got != "Srv · Phoenix · Lobby" {
		t.Fatalf("default active chip = %q", got)
	}

	a.d.Prefs.Update(func(sn *config.Settings) {
		sn.TabLabelOrder = "area,character,server"
		sn.TabLabelDelimiter = " | "
	})
	if got := a.tabChipLabel(0); got != "Lobby | Phoenix | Srv" {
		t.Errorf("reordered active chip = %q, want Lobby | Phoenix | Srv", got)
	}
	if got := a.tabChipLabel(1); got != "Court | Edgeworth | Other" {
		t.Errorf("reordered background chip = %q, want Court | Edgeworth | Other", got)
	}

	a.d.Prefs.Update(func(sn *config.Settings) { sn.TabLabelDelimiter = "" })
	if got := a.tabChipLabel(0); got != "LobbyPhoenixSrv" {
		t.Errorf("blank-delimiter active chip = %q, want LobbyPhoenixSrv", got)
	}
}
