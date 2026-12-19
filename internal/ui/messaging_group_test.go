package ui

import (
	"slices"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/tab"
)

// TestGroupStateMachine pins the role-sensitive transitions: invite sets owner +
// members, a group message implicitly adds its sender, only the OWNER can kick, and
// being kicked drops the group locally.
func TestGroupStateMachine(t *testing.T) {
	a := newTestApp(t, bareTestApp, nil)
	a.activeState().sess = &courtroom.Session{PlayerID: 7} // me = uid 7

	a.applyGroupInvite(100, "Squad", 3, "Owner")
	g := a.activeScreen().msgGroups[100]
	if g == nil || g.ownerUID != 3 || !g.hasMember(3) || !g.hasMember(7) {
		t.Fatalf("invite didn't set up the group: %+v", g)
	}

	a.applyGroupText(100, 5, "Bob", "hi all")
	if !g.hasMember(5) || len(g.lines) != 1 || g.lines[0].text != "hi all" {
		t.Errorf("group text not applied: %+v", g)
	}

	a.applyGroupKick(100, 5, 3) // a non-owner must not be able to kick
	if !g.hasMember(3) {
		t.Error("non-owner kick must be ignored")
	}

	a.applyGroupKick(100, 3, 5) // the owner kicks Bob
	if g.hasMember(5) {
		t.Error("owner kick should remove the member")
	}

	a.applyGroupKick(100, 3, 7) // the owner kicks ME → group dropped locally
	if _, ok := a.activeScreen().msgGroups[100]; ok {
		t.Error("being kicked should drop the group locally")
	}
}

// TestGroupTextUnknownIgnored: a group message for a group we never got an invite to
// is ignored (no phantom group created).
func TestGroupTextUnknownIgnored(t *testing.T) {
	a := newTestApp(t, bareTestApp, nil)
	a.activeState().sess = &courtroom.Session{PlayerID: 7}
	a.applyGroupText(999, 3, "X", "ghost")
	if len(a.activeScreen().msgGroups) != 0 {
		t.Error("group text for an unknown group must not create one")
	}
}

func TestTheChatListOffersTheOthersOfOurArea(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.activeState().room = &courtroom.Courtroom{}
	a.activeState().sess = &courtroom.Session{PlayerID: 7}
	a.activeState().curArea = "Lobby"
	a.logs().AppendPM("edgeworth", tab.PMLine{Text: "hi"})
	a.activeScreen().livePlayersOn = true
	a.activeScreen().liveRoster = []areaPlayer{
		{uid: "7", name: "Phoenix", area: "Lobby"}, // us
		{uid: "3", name: "Maya", area: "Lobby"},
		{uid: "4", name: "Edgeworth", area: "Lobby"}, // has a thread already
		{uid: "5", name: "Gumshoe", area: "Courtroom 1"},
		{uid: "6", area: "Lobby"}, // without a character
	}
	var got []string
	for _, e := range a.msgEntries() {
		got = append(got, e.label)
	}
	if want := []string{"edgeworth", "+ Maya"}; !slices.Equal(got, want) {
		t.Errorf("listed %v, want %v", got, want)
	}
}
