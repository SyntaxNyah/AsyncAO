package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/connection"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
)

const tabEventsServer = "wss://behind.example"

// behindTab is a tab behind the screen on tabEventsServer, with a session that knows two characters.
func behindTab(t *testing.T) (*App, *courtTab) {
	t.Helper()
	a := newTestApp(t, fullTestApp, nil)
	sess := courtroom.NewOfflineSession("Phoenix", "Edgeworth")
	tab := &courtTab{state: &sessionState{serverName: "Behind", serverKey: tabEventsServer, sess: sess}}
	a.tabs = append(a.tabs, tab)
	return a, tab
}

// A player ignored on a tab's server is ignored there whether the tab is on screen or not.
func TestATabBehindTheScreenIgnoresItsIgnoredPlayers(t *testing.T) {
	a, tab := behindTab(t)
	a.d.Prefs.SetServerIgnored(tabEventsServer, []string{"Edgeworth"})
	msg := &protocol.ChatMessage{CharName: "Edgeworth", Message: "Objection!"}
	if a.handleTabEvent(tab.state, tab, courtroom.Event{Kind: courtroom.EventMessage, Message: msg}) {
		t.Error("an ignored speaker's message went on to the room")
	}
	a.handleTabEvent(tab.state, tab, courtroom.Event{Kind: courtroom.EventOOC, Name: "Edgeworth", Text: "hi"})
	if len(tab.state.logsRef().IC()) != 0 || len(tab.state.logsRef().OOC()) != 0 || tab.unread != 0 {
		t.Fatalf("an ignored player reached a tab behind the screen: ic %d ooc %d unread %d",
			len(tab.state.logsRef().IC()), len(tab.state.logsRef().OOC()), tab.unread)
	}
}

// Server notices, mutes and logins are logged by a tab behind the screen too. They count as unread only when
// the player opted into OOC notifications.
func TestATabBehindTheScreenLogsServerLines(t *testing.T) {
	a, tab := behindTab(t)
	a.handleTabEvent(tab.state, tab, courtroom.Event{Kind: courtroom.EventNotice, Text: "Court starts at 8."})
	a.handleTabEvent(tab.state, tab, courtroom.Event{Kind: courtroom.EventMuted, Int: 1})
	a.handleTabEvent(tab.state, tab, courtroom.Event{Kind: courtroom.EventAuth, Int: 1})
	log := strings.Join(oocTexts(tab.state.logsRef()), "\n")
	for _, want := range []string{"[SERVER] Court starts at 8.", "You have been muted", "Logged in as a moderator"} {
		if !strings.Contains(log, want) {
			t.Errorf("the OOC log behind the screen lacks %q:\n%s", want, log)
		}
	}
	if tab.unread != 0 {
		t.Errorf("server lines counted unread with NotifyOnOOC off: %d", tab.unread)
	}
	a.d.Prefs.Update(func(sn *config.Settings) { sn.NotifyOnOOC = true })
	a.handleTabEvent(tab.state, tab, courtroom.Event{Kind: courtroom.EventNotice, Text: "second notice"})
	if tab.unread != 1 {
		t.Errorf("with NotifyOnOOC on a server line must count unread: %d", tab.unread)
	}
}

// A song played on a tab behind the screen is logged in its IC log, as on the tab in front.
func TestATabBehindTheScreenLogsSongs(t *testing.T) {
	a, tab := behindTab(t)
	a.handleTabEvent(tab.state, tab, courtroom.Event{Kind: courtroom.EventMusic, Text: "trial.opus", Int: 1, Name: "DJ"})
	if ic := tab.state.logsRef().IC(); len(ic) != 1 || !strings.Contains(ic[0].Text, "DJ has played a song") {
		t.Fatalf("the song was not logged behind the screen: %+v", ic)
	}
}

// A message behind the screen feeds the tab's roster caches, so its player list is right when it comes back.
func TestATabBehindTheScreenKeepsItsRosterNames(t *testing.T) {
	a, tab := behindTab(t)
	msg := &protocol.ChatMessage{CharName: "Edgeworth", Showname: "Miles", Message: "Hm."}
	a.handleTabEvent(tab.state, tab, courtroom.Event{Kind: courtroom.EventMessage, Message: msg})
	if got := a.screenForTabState(tab.state, tab).shownameFor["edgeworth"]; got != "Miles" {
		t.Errorf("the showname cache behind the screen = %q, want Miles", got)
	}
	if tab.unread != 1 {
		t.Errorf("unread = %d, want 1", tab.unread)
	}
}

// A background disconnect must detach the tab's conn so the dead tab is reapable and doesn't count against the cap.
func TestBackgroundDisconnectDetachesConnection(t *testing.T) {
	a, tab := behindTab(t)
	conn := &connection.Connection{}
	tab.state.conn = conn
	a.handleTabEvent(tab.state, tab, courtroom.Event{Kind: courtroom.EventDisconnect, Text: "Kicked: afk"})
	if !tab.dead || tab.deadReason != "Kicked: afk" {
		t.Fatalf("dead=%v reason=%q", tab.dead, tab.deadReason)
	}
	if tab.state.conn != nil {
		t.Error("a background disconnect must clear the tab's conn reference")
	}
}

// markConnectionTabsEnded still clears conn on a tab already marked dead by the EventDisconnect path, and keeps the
// reason that path latched.
func TestMarkConnectionTabsEndedClearsAlreadyDeadTabConn(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	conn := &connection.Connection{}
	tabs := []*courtTab{
		{state: &sessionState{serverName: "Dead", conn: conn}, dead: true, deadReason: "Kicked: afk"},
		{state: a.activeState()},
	}
	a.tabs = tabs
	a.activeTab = 1
	a.markConnectionTabsEnded(conn, "connection closed")
	if tabs[0].state.conn != nil {
		t.Error("markConnectionTabsEnded must clear conn on an already-dead tab")
	}
	if tabs[0].deadReason != "Kicked: afk" {
		t.Errorf("original reason overwritten: %q", tabs[0].deadReason)
	}
}

// a background tab counts IC messages from OTHER players; its own echoed message must not bump unread.
func TestOwnICMessageDoesNotCountUnreadOnABackgroundTab(t *testing.T) {
	a, tab := behindTab(t)
	tab.state.sess.MyCharID = 0 // Phoenix
	msg := &protocol.ChatMessage{CharID: 0, CharName: "Phoenix", Message: "my own line"}
	a.handleTabEvent(tab.state, tab, courtroom.Event{Kind: courtroom.EventMessage, Message: msg})
	if len(tab.state.logsRef().IC()) != 1 {
		t.Fatalf("IC log entries = %d, want 1", len(tab.state.logsRef().IC()))
	}
	if tab.unread != 0 {
		t.Errorf("own IC echo counted unread: unread = %d, want 0", tab.unread)
	}
	other := &protocol.ChatMessage{CharID: 1, CharName: "Edgeworth", Message: "hello"}
	a.handleTabEvent(tab.state, tab, courtroom.Event{Kind: courtroom.EventMessage, Message: other})
	if tab.unread != 1 {
		t.Errorf("other player's IC message did not count unread: unread = %d, want 1", tab.unread)
	}
}

// OOC-log lines (server notices, mutes, logins) count unread only when "Notify on OOC" is on.
func TestServerLinesOnlyCountUnreadWithNotifyOnOOC(t *testing.T) {
	a, tab := behindTab(t)
	a.handleTabEvent(tab.state, tab, courtroom.Event{Kind: courtroom.EventNotice, Text: "notice"})
	a.handleTabEvent(tab.state, tab, courtroom.Event{Kind: courtroom.EventMuted, Int: 1})
	a.handleTabEvent(tab.state, tab, courtroom.Event{Kind: courtroom.EventAuth, Int: 1})
	if tab.unread != 0 {
		t.Errorf("server lines counted unread with NotifyOnOOC off: %d", tab.unread)
	}
	a.d.Prefs.Update(func(sn *config.Settings) { sn.NotifyOnOOC = true })
	a.handleTabEvent(tab.state, tab, courtroom.Event{Kind: courtroom.EventNotice, Text: "notice 2"})
	if tab.unread != 1 {
		t.Errorf("with NotifyOnOOC on the notice line must count: unread = %d, want 1", tab.unread)
	}
}

// the pinned tab counts as background except that it is on screen, so it counts no unread messages.
func TestPinnedTabCountsNoUnread(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	active := &courtTab{state: a.activeState()}
	pinned := &courtTab{state: &sessionState{serverName: "Pinned", serverKey: "ws://pinned",
		sess: courtroom.NewOfflineSession("Phoenix", "Edgeworth")}}
	pinned.state.sess.MyCharID = 0
	a.tabs = []*courtTab{active, pinned}
	a.activeTab = 0
	a.splitTab = pinned
	a.d.Prefs.Update(func(sn *config.Settings) { sn.NotifyOnOOC = true })

	a.handleTabEvent(pinned.state, pinned, courtroom.Event{Kind: courtroom.EventMessage,
		Message: &protocol.ChatMessage{CharID: 1, CharName: "Edgeworth", Message: "pin"}})
	a.handleTabEvent(pinned.state, pinned, courtroom.Event{Kind: courtroom.EventOOC, Name: "Edgeworth", Text: "ooc"})
	if pinned.unread != 0 {
		t.Errorf("pinned tab counted unread = %d, want 0", pinned.unread)
	}
}

// a background tab logs the "presented evidence" line and keeps the evidence popup for its return.
func TestBackgroundTabLogsPresentedEvidenceAndShowsItOnReturn(t *testing.T) {
	a, cleanup := stageTwoTabs(t)
	defer cleanup()
	a.activateTab(1) // tab 0 is in court, now hidden behind tab 1
	tab0 := a.tabs[0]
	tab0.state.sess.Evidence = []courtroom.EvidenceItem{{Name: "Gun", Image: "gun.png"}}
	msg := &protocol.ChatMessage{CharID: 1, CharName: "Edgeworth", Message: "Take this!", EvidenceID: 1}
	deliverBehind(a, tab0, courtroom.Event{Kind: courtroom.EventMessage, Message: msg})

	found := false
	for _, l := range tab0.state.logsRef().IC() {
		if strings.Contains(l.Text, "Edgeworth presented evidence: Gun") {
			found = true
		}
	}
	if !found {
		t.Errorf("background tab's IC log lacks the presented-evidence line: %+v", tab0.state.logsRef().IC())
	}
	a.activateTab(0)
	scr := a.activeScreen()
	if scr.evShowImg != "gun.png" {
		t.Errorf("returning tab did not show the evidence popup: evShowImg = %q", scr.evShowImg)
	}
}

// a WT/CE banner arriving while the tab is in the background is shown when the tab returns.
func TestBackgroundWTCEIsShownOnReturn(t *testing.T) {
	a, cleanup := stageTwoTabs(t)
	defer cleanup()
	a.activateTab(1)
	tab0 := a.tabs[0]
	deliverBehind(a, tab0, courtroom.Event{Kind: courtroom.EventWTCE, Text: "testimony1"})
	if got := a.activeScreen().wtceName; got != "" {
		t.Fatalf("setup: the active tab's screen took the background banner (%q)", got)
	}
	a.activateTab(0)
	if got := a.activeScreen().wtceName; got != "witnesstestimony" {
		t.Errorf("background WTCE not shown on return: wtceName = %q, want witnesstestimony", got)
	}
}

// a pinned tab is on screen: its WT/CE banner shows on its own screen at once, not on the active tab.
func TestPinnedWTCEStaysOnThePinnedScreen(t *testing.T) {
	a, cleanup := stageTwoTabs(t)
	defer cleanup()
	a.activateTab(1)
	pinned := a.tabs[0]
	a.pinToSplit(pinned)
	deliverBehind(a, pinned, courtroom.Event{Kind: courtroom.EventWTCE, Text: "testimony2"})
	if got := a.tabScreen(pinned).wtceName; got != "crossexamination" {
		t.Errorf("pinned tab screen wtceName = %q, want crossexamination", got)
	}
	if got := a.activeScreen().wtceName; got != "" {
		t.Errorf("active tab screen took the pinned banner: %q", got)
	}
}

// a DM received by a background tab is filed in that tab's own DM thread and its OOC log.
func TestBackgroundPMReachesItsTabsThread(t *testing.T) {
	a, bg := behindTab(t)
	a.handleTabEvent(bg.state, bg, courtroom.Event{Kind: courtroom.EventOOC, Name: "[PM] [UID 7] Maya", Text: "hello dm"})
	thread := bg.state.logsRef().PM("maya")
	if len(thread) != 1 || thread[0].Text != "hello dm" {
		t.Fatalf("background DM thread = %+v, want one hello dm", thread)
	}
	if len(a.logs().PM("maya")) != 0 {
		t.Error("the active tab's DM thread took the background tab's DM")
	}
}

// a group invite received by a background tab belongs to that tab's own screen, not the active tab's.
func TestBackgroundGroupInviteStaysOnItsTab(t *testing.T) {
	a, bg := behindTab(t)
	marker := courtroom.WireMessage{Kind: courtroom.MsgInvite, GroupID: 99, GroupName: "Squad"}.EncodeMarker()
	a.handleTabEvent(bg.state, bg, courtroom.Event{Kind: courtroom.EventOOC, Name: "[PM] [UID 7] Maya",
		Text: "[AsyncAO group invite: Squad]" + marker})
	if got := len(a.screenForTabState(bg.state, bg).pendingInvites); got != 1 {
		t.Fatalf("background tab pending invites = %d, want 1", got)
	}
	if got := len(a.activeScreen().pendingInvites); got != 0 {
		t.Errorf("active tab took the background tab's group invite (%d)", got)
	}
}

// a background tab parses /getarea replies and keeps its own echo-suppressed burst out of its OOC log,
// just like the tab in front.
func TestBackgroundAreaEchoIsSuppressed(t *testing.T) {
	a, bg := behindTab(t)
	scr := a.screenForTabState(bg.state, bg)
	scr.suppressAreaEchoUntil = a.wallNow().Add(time.Minute)
	a.handleTabEvent(bg.state, bg, courtroom.Event{Kind: courtroom.EventOOC, Name: "Mod",
		Text: "Court (players online)"})
	if n := len(bg.state.logsRef().OOC()); n != 0 {
		t.Errorf("suppressed /gas burst logged %d lines on the background tab, want 0", n)
	}
}
