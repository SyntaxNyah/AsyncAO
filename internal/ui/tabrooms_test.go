package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
)

// stageTwoTabs stages the courtroom harness as tab 0, in court, with a second tab beside it that has not entered
// the court.
func stageTwoTabs(t *testing.T) (*App, func()) {
	t.Helper()
	a, cleanup := stageFrameDrivenApp(t)
	a.tabs = []*courtTab{
		{state: a.activeState()},
		{state: &sessionState{serverName: "Second", serverKey: "wss://second", sess: courtroom.NewOfflineSession("Maya")}},
	}
	a.activeTab = 0
	return a, cleanup
}

func tabRoomLine(char string) *protocol.ChatMessage {
	return &protocol.ChatMessage{CharName: char, Emote: "normal", Side: "wit", Message: "said in the background",
		EmoteMod: protocol.EmoteModIdle}
}

// A tab switch keeps the room: the parked tab's room is hidden, gets what its server sends, and is the same room
// on screen again when the player comes back, with the latest message staged.
func TestABackgroundTabKeepsItsRoom(t *testing.T) {
	a, cleanup := stageTwoTabs(t)
	defer cleanup()
	room := a.activeState().room

	a.activateTab(1)
	if a.tabs[0].state.room != room || room.View() != courtroom.ViewHidden {
		t.Fatalf("the parked tab lost its room or left it on screen: same=%v view=%v",
			a.tabs[0].state.room == room, room.View())
	}
	deliverBehind(a, a.tabs[0], courtroom.Event{Kind: courtroom.EventMessage, Message: tabRoomLine("Edgeworth")})

	a.activateTab(0)
	if a.activeState().room != room {
		t.Fatal("coming back built a new room")
	}
	if room.View() != courtroom.ViewAudible || a.Screen() != ScreenCourtroom {
		t.Fatalf("back on the tab: view %v screen %v, want the audible courtroom", room.View(), a.Screen())
	}
	if room.Scene.Speaker.Name != "Edgeworth" {
		t.Errorf("the message that arrived in the background is not on stage: speaker %q", room.Scene.Speaker.Name)
	}
	driveFrames(a, 2)
}

// A background tab's room keeps its server's ignore list, not the active tab's.
func TestABackgroundRoomSkipsItsOwnIgnoredSpeakers(t *testing.T) {
	a, cleanup := stageTwoTabs(t)
	defer cleanup()
	a.activeState().serverKey = "wss://first"
	a.d.Prefs.SetServerIgnored("wss://first", []string{"Edgeworth"})
	room := a.activeState().room
	a.activateTab(1)
	deliverBehind(a, a.tabs[0], courtroom.Event{Kind: courtroom.EventMessage, Message: tabRoomLine("Edgeworth")})
	a.activateTab(0)
	if room.Scene.Speaker.Name == "Edgeworth" {
		t.Error("a speaker ignored on this tab's server reached its stage while it was in the background")
	}
}

// The pinned window shows its tab's own room, silent, and gives it back hidden when unpinned.
func TestThePinnedWindowUsesTheTabsOwnRoom(t *testing.T) {
	a, cleanup := stageTwoTabs(t)
	defer cleanup()
	room := a.activeState().room
	a.activateTab(1)

	a.pinToSplit(a.tabs[0])
	if a.splitRoom != room || room.View() != courtroom.ViewSilent {
		t.Fatalf("pinned: same room %v, view %v; want the tab's own room, silent", a.splitRoom == room, room.View())
	}
	deliverBehind(a, a.tabs[0], courtroom.Event{Kind: courtroom.EventMessage, Message: tabRoomLine("Edgeworth")})
	if !room.Scene.Speaker.Visible || room.Scene.Speaker.Name != "Edgeworth" {
		t.Error("a pinned room must stage what arrives at once, not keep it for later")
	}
	driveFrames(a, 2)

	a.pinToSplit(a.tabs[0]) // the same tab again unpins it
	if a.splitRoom != nil || room.View() != courtroom.ViewHidden || a.tabs[0].state.room != room {
		t.Fatalf("unpinned: split room %v, view %v; want the tab's room hidden and still the tab's", a.splitRoom, room.View())
	}
}

// Closing a background tab lets go of its room.
func TestClosingABackgroundTabDropsItsRoom(t *testing.T) {
	a, cleanup := stageTwoTabs(t)
	defer cleanup()
	parked := a.tabs[0]
	a.activateTab(1)
	a.closeParkedTab(0)
	if parked.state.room != nil {
		t.Error("a closed tab kept its room")
	}
}

// deliverBehind is what the background pump does with one event of a tab behind the screen.
func deliverBehind(a *App, t *courtTab, ev courtroom.Event) {
	if a.handleTabEvent(t.state, t, ev) {
		a.feedBackgroundRoom(t.state, ev)
	}
}
