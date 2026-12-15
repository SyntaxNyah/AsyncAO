package tab

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/connection"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
)

const (
	testYear       = 2026
	testDay        = 2
	testHour       = 3
	testMinute     = 4
	testSecond     = 5
	testOtherChar  = 1
	testColor      = 2
	testSystemLogs = 4
	testFirstArea  = 1
	testServerID   = 0
	testPMUID      = 7
)

func testNow() time.Time {
	return time.Date(testYear, time.January, testDay, testHour, testMinute, testSecond, 0, time.UTC)
}

type fakeTranscript struct {
	ic  []protocol.ChatMessage
	ooc []string
}

func (f *fakeTranscript) WriteIC(m *protocol.ChatMessage) {
	if m != nil {
		f.ic = append(f.ic, *m)
	}
}

func (f *fakeTranscript) WriteOOC(line string) { f.ooc = append(f.ooc, line) }

type fakeMemory struct {
	background map[string]string
	origin     map[string]string
	visitAddr  string
	visitName  string
	visitAt    time.Time
}

func newFakeMemory() *fakeMemory {
	return &fakeMemory{background: map[string]string{}, origin: map[string]string{}}
}

func (f *fakeMemory) RememberServerBackground(address, background string) {
	f.background[address] = background
}

func (f *fakeMemory) RememberServerOrigin(address, origin string) {
	f.origin[address] = origin
}

func (f *fakeMemory) RememberServerVisit(address, name string, at time.Time) {
	f.visitAddr, f.visitName, f.visitAt = address, name, at
}

type sessionWire struct {
	packets []protocol.Packet
}

func (w *sessionWire) send(p protocol.Packet) error {
	w.packets = append(w.packets, p)
	return nil
}

// newTestTab builds a tab with a real session over a capturing wire and two known characters.
func newTestTab(rules AlertRules, tr Transcript, mem ServerMemory) (*Tab, *sessionWire) {
	wire := &sessionWire{}
	sess := courtroom.NewSession(wire.send, "hdid")
	sess.Chars = []courtroom.CharacterSlot{{Name: "Phoenix"}, {Name: "Edgeworth"}}
	sess.MyCharID = protocol.UnpairedCharID
	sess.PlayerID = testServerID
	tb := New(Deps{Transcript: tr, Memory: mem, Rules: rules, Now: testNow})
	tb.ID = 1
	tb.Name = "Server"
	tb.Address = "wss://srv.example"
	tb.Session = sess
	return tb, wire
}

func msPacket(charName, showname, text string, charID int, side string, color int) protocol.Packet {
	fields := make([]string, protocol.MSMaximum)
	for i := range fields {
		fields[i] = "0"
	}
	fields[protocol.MSCharName] = charName
	fields[protocol.MSShowname] = showname
	fields[protocol.MSEmote] = "normal"
	fields[protocol.MSMessage] = text
	fields[protocol.MSSide] = side
	fields[protocol.MSCharID] = strconv.Itoa(charID)
	fields[protocol.MSTextColor] = strconv.Itoa(color)
	return protocol.NewPacket("MS", fields...)
}

func TestHandleICLogsTranscriptUnreadAndPos(t *testing.T) {
	tr := &fakeTranscript{}
	tb, _ := newTestTab(AlertRules{DetailedLog: true}, tr, nil)
	var out Alerts

	tb.Handle(msPacket("Phoenix", "", "Hello", 0, "def", testColor), true, &out)
	ic := tb.Logs.IC()
	if len(ic) != 1 || ic[0].Text != "Phoenix: Hello" || ic[0].Speaker != "Phoenix" || ic[0].Color != testColor {
		t.Fatalf("on-screen IC log = %+v, want Phoenix: Hello", ic)
	}
	if ic[0].Pos != "def" || !ic[0].Speech || ic[0].Stamp != "03:04" {
		t.Errorf("on-screen IC pos/speech/stamp = %q/%v/%q", ic[0].Pos, ic[0].Speech, ic[0].Stamp)
	}
	if tb.Logs.Unread() != 0 {
		t.Errorf("on-screen unread = %d, want 0", tb.Logs.Unread())
	}
	if len(tr.ic) != 1 || tr.ic[0].Message != "Hello" {
		t.Fatalf("transcript IC = %+v, want the message", tr.ic)
	}

	tb.Handle(msPacket("Edgeworth", "", "Hm.", testOtherChar, "wit", 0), false, &out)
	ic = tb.Logs.IC()
	if len(ic) != 2 || ic[1].Text != "Edgeworth: Hm." || ic[1].Pos != "wit" || ic[1].Speech {
		t.Fatalf("background IC log = %+v, want unspeaking Edgeworth line", ic)
	}
	if tb.Logs.Unread() != 1 {
		t.Errorf("background unread = %d, want 1", tb.Logs.Unread())
	}
	if len(tr.ic) != 2 {
		t.Errorf("transcript IC count = %d, want 2", len(tr.ic))
	}
}

func TestHandleOOCUnreadRuleAndTranscript(t *testing.T) {
	tr := &fakeTranscript{}
	tb, _ := newTestTab(AlertRules{DetailedLog: true}, tr, nil)
	var out Alerts

	tb.Handle(protocol.NewPacket("CT", "mod", "hi", "0"), true, &out)
	if ooc := tb.Logs.OOC(); len(ooc) != 1 || ooc[0].Text != "mod: hi" || ooc[0].Speaker != "mod" {
		t.Fatalf("on-screen OOC log = %+v", ooc)
	}
	if tb.Logs.Unread() != 0 {
		t.Errorf("on-screen OOC unread = %d, want 0", tb.Logs.Unread())
	}
	if len(tr.ooc) != 1 || tr.ooc[0] != "mod: hi" {
		t.Fatalf("OOC transcript = %q", tr.ooc)
	}

	tb.Handle(protocol.NewPacket("CT", "mod", "yo", "0"), false, &out)
	if tb.Logs.Unread() != 0 {
		t.Errorf("OOC unread with NotifyOnOOC off = %d, want 0", tb.Logs.Unread())
	}
	tb.Rules.NotifyOnOOC = true
	tb.Handle(protocol.NewPacket("CT", "mod", "hey", "0"), false, &out)
	if tb.Logs.Unread() != 1 {
		t.Errorf("OOC unread with NotifyOnOOC on = %d, want 1", tb.Logs.Unread())
	}
	if len(tb.Logs.OOC()) != 3 || len(tr.ooc) != 3 {
		t.Errorf("OOC logs = %d transcript = %d, want 3/3", len(tb.Logs.OOC()), len(tr.ooc))
	}
}

func TestHandleSystemLinesAndUnread(t *testing.T) {
	tr := &fakeTranscript{}
	tb, _ := newTestTab(AlertRules{DetailedLog: true}, tr, nil)
	tb.Session.Features = protocol.ParseFeatures([]string{protocol.FeatureAuthPacket})
	var out Alerts

	tb.Handle(protocol.NewPacket("BB", "Court starts at 8."), false, &out)
	tb.Handle(protocol.NewPacket("MU", "-1"), false, &out)
	tb.Handle(protocol.NewPacket("AUTH", "1"), false, &out)
	tb.Handle(protocol.NewPacket("CASEA", "Trial begins", "1", "0", "0", "0", "0"), false, &out)

	log := ""
	for _, ln := range tb.Logs.OOC() {
		log += ln.Text + "\n"
	}
	for _, want := range []string{
		"[SERVER] Court starts at 8.",
		"You have been muted",
		"CLIENT: Logged in as a moderator.",
		"[CASE] Trial begins",
	} {
		if !strings.Contains(log, want) {
			t.Errorf("OOC log lacks %q:\n%s", want, log)
		}
	}
	if tb.Logs.Unread() != testSystemLogs {
		t.Errorf("system-line unread = %d, want %d", tb.Logs.Unread(), testSystemLogs)
	}
	if len(tr.ooc) != testSystemLogs {
		t.Errorf("system transcript count = %d, want %d", len(tr.ooc), testSystemLogs)
	}
}

func TestHandleIgnoredSpeakerDropped(t *testing.T) {
	tr := &fakeTranscript{}
	tb, _ := newTestTab(AlertRules{DetailedLog: true, Ignored: []string{"Edgeworth"}}, tr, nil)
	var out Alerts

	tb.Handle(msPacket("Edgeworth", "", "Objection!", testOtherChar, "wit", 0), false, &out)
	tb.Handle(protocol.NewPacket("CT", "Edgeworth", "hi", "0"), false, &out)

	if len(tb.Logs.IC()) != 0 || len(tb.Logs.OOC()) != 0 || tb.Logs.Unread() != 0 {
		t.Fatalf("ignored player reached logs: ic %d ooc %d unread %d",
			len(tb.Logs.IC()), len(tb.Logs.OOC()), tb.Logs.Unread())
	}
	if len(tr.ic) != 0 || len(tr.ooc) != 0 || !out.Empty() {
		t.Errorf("ignored player reached transcript/alerts: ic %d ooc %d empty %v", len(tr.ic), len(tr.ooc), out.Empty())
	}
}

func TestHandleOwnEchoClearsDraftPending(t *testing.T) {
	tr := &fakeTranscript{}
	tb, _ := newTestTab(AlertRules{DetailedLog: true}, tr, nil)
	tb.Session.MyCharID = 0
	tb.Draft.IC = "hello there"
	tb.Draft.ICPendingSent = "hello"
	tb.Draft.EvidencePresent = true
	var out Alerts

	tb.Handle(msPacket("Phoenix", "", "hello", 0, "def", 0), true, &out)

	if tb.Draft.IC != " there" || tb.Draft.ICPendingSent != "" || tb.Draft.EvidencePresent {
		t.Fatalf("draft after echo = %q/%q/%v, want remainder and cleared pending/evidence",
			tb.Draft.IC, tb.Draft.ICPendingSent, tb.Draft.EvidencePresent)
	}
	if len(tb.Logs.IC()) != 1 || len(tr.ic) != 1 {
		t.Errorf("own echo was not logged: ic %d transcript %d", len(tb.Logs.IC()), len(tr.ic))
	}
}

func TestHandleCallwordsWrittenOnce(t *testing.T) {
	rules := AlertRules{
		DetailedLog:  true,
		MentionSelf:  true,
		Callwords:    []string{"objection"},
		CallwordsOOC: true,
		Showname:     "Nick",
	}
	t1, _ := newTestTab(rules, nil, nil)
	t1.Session.MyCharID = 0
	t2, _ := newTestTab(rules, nil, nil)
	t2.Session.MyCharID = 0
	var out Alerts
	p := msPacket("Maya", "", "objection now", testOtherChar, "wit", 0)

	t1.Handle(p, true, &out)
	t2.Handle(p, true, &out)
	if got, ok := out.Callword(); !ok || got.Word != "objection" || got.Mention {
		t.Fatalf("IC callword = %+v/%v, want objection once", got, ok)
	}

	var mention Alerts
	t1.Handle(protocol.NewPacket("CT", "Maya", "hello Phoenix", "0"), true, &mention)
	if got, ok := mention.Callword(); !ok || got.Word != "Phoenix" || !got.Mention {
		t.Fatalf("OOC mention = %+v/%v, want Phoenix mention", got, ok)
	}
	var area Alerts
	t1.Handle(protocol.NewPacket("CT", "Maya", "[1] Phoenix (players online)", "0"), true, &area)
	if !area.Empty() {
		t.Errorf("area list fired an alert: %+v", area)
	}
}

func TestHandleModcallClipAndAlertOnce(t *testing.T) {
	rules := AlertRules{DetailedLog: true, AutoClipModcall: true}
	tr1 := &fakeTranscript{}
	t1, _ := newTestTab(rules, tr1, nil)
	t1.Logs.AppendIC(ICLine{Text: "first line"})
	tr2 := &fakeTranscript{}
	t2, _ := newTestTab(rules, tr2, nil)
	t2.Logs.AppendIC(ICLine{Text: "second line"})
	var out Alerts
	p := protocol.NewPacket("ZZ", "[101] Maya called a mod")

	t1.Handle(p, false, &out)
	t2.Handle(p, false, &out)

	if len(t1.Logs.OOC()) != 1 || !strings.Contains(t1.Logs.OOC()[0].Text, "[MOD CALL] [101] Maya called a mod") {
		t.Errorf("tab 1 OOC log = %+v", t1.Logs.OOC())
	}
	if len(t2.Logs.OOC()) != 1 || len(tr2.ooc) != 1 {
		t.Errorf("tab 2 did not log the mod call: ooc %d transcript %d", len(t2.Logs.OOC()), len(tr2.ooc))
	}
	if t1.Logs.Unread() != 1 || t2.Logs.Unread() != 1 {
		t.Errorf("background modcall unread = %d/%d, want 1/1", t1.Logs.Unread(), t2.Logs.Unread())
	}
	got, ok := out.Modcall()
	if !ok || got.Notice != "[101] Maya called a mod" || !got.SaveClip {
		t.Fatalf("modcall alert = %+v/%v, want notice and SaveClip", got, ok)
	}
	if !slices.Equal(got.Clip, []string{"first line"}) {
		t.Errorf("modcall clip = %v, want the first tab's IC context", got.Clip)
	}

	var noClip Alerts
	t3, _ := newTestTab(AlertRules{AutoClipModcall: false}, nil, nil)
	t3.Handle(p, true, &noClip)
	if got, ok := noClip.Modcall(); !ok || got.SaveClip {
		t.Errorf("modcall with AutoClipModcall off = %+v/%v, want SaveClip false", got, ok)
	}
}

func TestHandleIncomingPMThreads(t *testing.T) {
	tb, _ := newTestTab(AlertRules{}, nil, nil)
	var out Alerts

	tb.Handle(protocol.NewPacket("CT", "[PM] [UID 7] Maya", "hi there", "0"), true, &out)
	pms := tb.Logs.PM("maya")
	if len(pms) != 1 || pms[0].FromMe || pms[0].Text != "hi there" {
		t.Fatalf("PM thread after attributor = %+v", pms)
	}
	tb.Handle(protocol.NewPacket("CT", "Mod", "PM from Maya: second", "0"), true, &out)
	pms = tb.Logs.PM("maya")
	if len(pms) != 2 || pms[1].Text != "second" {
		t.Fatalf("PM thread after PM-from line = %+v", pms)
	}
	if len(tb.Logs.OOC()) != 2 {
		t.Errorf("OOC log has %d lines, want the PM lines kept too", len(tb.Logs.OOC()))
	}
}

func TestHandleMusicLog(t *testing.T) {
	tb, _ := newTestTab(AlertRules{ShowSongURL: true}, nil, nil)
	var out Alerts

	tb.Handle(protocol.NewPacket("MC", "trial.opus", "1", "DJ"), false, &out)
	ic := tb.Logs.IC()
	if len(ic) != 1 || !strings.Contains(ic[0].Text, "DJ has played a song: trial.opus") {
		t.Fatalf("music log = %+v, want the played-song line", ic)
	}
	if tb.Logs.Unread() != 0 {
		t.Errorf("music log unread = %d, want 0", tb.Logs.Unread())
	}
}

func TestHandlePositionAreaStatusAndPrompts(t *testing.T) {
	tr := &fakeTranscript{}
	tb, _ := newTestTab(AlertRules{DetailedLog: true, PerAreaScroll: true}, tr, nil)
	tb.Prompts.Load("alice", "secret", true)
	tb.Prompts.Show()
	tb.Area = "Lobby"
	tb.Logs.AppendIC(ICLine{Text: "lobby line"})
	var out Alerts

	tb.Handle(protocol.NewPacket("FA", "Lobby", "Court"), true, &out)
	tb.Handle(protocol.NewPacket("PU", "0", "3", strconv.Itoa(testFirstArea)), true, &out)
	if tb.Area != "Court" || tb.Logs.Area() != "Court" || len(tb.Logs.IC()) != 0 {
		t.Fatalf("entering Court = area %q/log %q/ic %d", tb.Area, tb.Logs.Area(), len(tb.Logs.IC()))
	}
	tb.Handle(protocol.NewPacket("PU", "0", "3", "0"), true, &out)
	if tb.Area != "Lobby" || tb.Logs.Area() != "Lobby" {
		t.Fatalf("returning to Lobby = area %q/log %q", tb.Area, tb.Logs.Area())
	}
	if ic := tb.Logs.IC(); len(ic) != 1 || ic[0].Text != "lobby line" {
		t.Fatalf("Lobby IC log restored = %+v", ic)
	}

	tb.Handle(protocol.NewPacket("SP", "def"), true, &out)
	if tb.Draft.Side != "def" {
		t.Errorf("position = %q, want def", tb.Draft.Side)
	}

	conn := &connection.Connection{}
	conn.MarkDropped("lost")
	tb.Conn = conn
	tb.Handle(protocol.NewPacket("SP", "def"), true, &out)
	if tb.Status.Phase != connection.Ended || tb.Status.Reason != connection.Dropped || tb.Status.Text != "lost" {
		t.Errorf("status = %+v, want Ended/Dropped/lost", tb.Status)
	}

	if !tb.Prompts.Shown() || tb.Prompts.User() != "alice" || tb.Prompts.Pass() != "secret" || !tb.Prompts.AutoLogin() {
		t.Error("background packets changed the tab's prompt state")
	}
}

func TestHandleMemoryAndReconnectReady(t *testing.T) {
	mem := newFakeMemory()
	tr := &fakeTranscript{}
	tb, wire := newTestTab(AlertRules{DetailedLog: true}, tr, mem)
	tb.Session.AssetURL = "https://assets.example"
	var out Alerts

	tb.Handle(protocol.NewPacket("BN", "bg.png"), true, &out)
	if mem.background[tb.Address] != "bg.png" {
		t.Errorf("remembered background = %q, want bg.png", mem.background[tb.Address])
	}

	tb.ReconnectPending = true
	tb.Draft.Char = "Edgeworth"
	tb.Handle(protocol.NewPacket("DONE"), false, &out)

	if tb.ReconnectPending {
		t.Error("ready handshake left ReconnectPending set")
	}
	if len(tb.Logs.OOC()) != 1 || tb.Logs.OOC()[0].Text != "Reconnected to Server." {
		t.Fatalf("reconnected line = %+v", tb.Logs.OOC())
	}
	if tb.Logs.Unread() != 1 || len(tr.ooc) != 1 {
		t.Errorf("reconnected background unread/transcript = %d/%d, want 1/1", tb.Logs.Unread(), len(tr.ooc))
	}
	if mem.origin[tb.Address] != "https://assets.example" || mem.visitAddr != tb.Address ||
		mem.visitName != "Server" || !mem.visitAt.Equal(testNow()) {
		t.Errorf("memory after ready = origin %q visit %q/%q/%v", mem.origin[tb.Address], mem.visitAddr, mem.visitName, mem.visitAt)
	}
	if len(wire.packets) != 1 || wire.packets[0].Header != "CC" || !slices.Contains(wire.packets[0].Fields, "1") {
		t.Fatalf("reconnect character pick = %+v, want CC for Edgeworth", wire.packets)
	}
}
