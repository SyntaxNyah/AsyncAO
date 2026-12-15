package ui

import (
	"testing"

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

	a := testTabApp(t)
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
