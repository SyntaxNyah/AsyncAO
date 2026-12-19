package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/tab"
)

// captureTabSession installs a recording session on a test App and returns its packet sink.
func captureTabSession(t *testing.T, a *App) *[]protocol.Packet {
	t.Helper()
	var sent []protocol.Packet
	a.activeState().sess = courtroom.NewSession(func(p protocol.Packet) error {
		sent = append(sent, p)
		return nil
	}, "")
	a.activeState().sess.Chars = []courtroom.CharacterSlot{{Name: "Phoenix"}, {Name: "Edgeworth"}}
	a.activeState().sess.MyCharID = 0
	return &sent
}

// TestSubmitOOCRoutesThroughTabSendOOC pins that the OOC composer sends through tab.Tab.SendOOC: the resolved fallback
// name goes on the wire, the draft's recall ring/box update through Draft.SendOOC, and a blank OOCName field is not
// polluted by the wire-only fallback.
func TestSubmitOOCRoutesThroughTabSendOOC(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	sent := captureTabSession(t, a)
	a.draftRef().OOC = "hello there"
	a.activeScreen().oocRecalling = true

	a.submitOOC()

	if len(*sent) != 1 || (*sent)[0].Header != "CT" {
		t.Fatalf("sent = %+v, want one CT", *sent)
	}
	if got := (*sent)[0].Field(1); got != "hello there" {
		t.Errorf("OOC body = %q, want hello there", got)
	}
	if a.draftRef().OOC != "" {
		t.Errorf("draft OOC after send = %q, want empty", a.draftRef().OOC)
	}
	if a.draftRef().OOCName != "" {
		t.Errorf("wire fallback OOC name leaked into the draft: %q", a.draftRef().OOCName)
	}
	if a.activeScreen().oocRecalling {
		t.Error("a successful OOC send must clear the recall walk")
	}
	if !a.draftRef().RecallOOC(true) || a.draftRef().OOC != "hello there" {
		t.Errorf("OOC recall after tab send = %q", a.draftRef().OOC)
	}
}

// TestSendICRoutesThroughTabSendIC pins that the IC composer's clean path builds the MS through tab.Tab.SendIC and
// copies the Draft state back (pending line kept until echo, one-shot arms cleared).
func TestSendICRoutesThroughTabSendIC(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	sent := captureTabSession(t, a)
	a.activeState().sess.Features = protocol.ParseFeatures([]string{protocol.FeatureCCCCIC})
	a.draftRef().IC = "hold it!"
	a.draftRef().Showname = "Nick"
	a.draftRef().ICSlide = true
	a.activeState().lastICSend = time.Time{}

	a.sendIC()

	if len(*sent) != 1 || (*sent)[0].Header != "MS" {
		t.Fatalf("sent = %+v, want one MS", *sent)
	}
	msg, err := protocol.ParseMS((*sent)[0].Fields, a.activeState().sess.Features, len(a.activeState().sess.Chars))
	if err != nil {
		t.Fatalf("ParseMS: %v", err)
	}
	if msg.Message != "hold it!" || msg.Showname != "Nick" {
		t.Errorf("MS = %q / showname %q, want hold it! / Nick", msg.Message, msg.Showname)
	}
	if a.draftRef().ICPendingSent != "hold it!" || a.draftRef().IC != "hold it!" {
		t.Errorf("draft pending/box = %q/%q, want kept until echo", a.draftRef().ICPendingSent, a.draftRef().IC)
	}
	if a.draftRef().ICSlide {
		t.Error("one-shot slide arm must clear via Draft.SendIC")
	}
}

// TestRequestMusicTrackRoutesThroughTabSendMusic pins that the music list sends MC through tab.Tab.SendMusic with the
// draft showname override and the resolved preference flags.
func TestRequestMusicTrackRoutesThroughTabSendMusic(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	sent := captureTabSession(t, a)
	a.activeState().sess.Features = protocol.ParseFeatures([]string{protocol.FeatureCCCCIC, protocol.FeatureEffects})
	a.d.Prefs.Update(func(sn *config.Settings) { sn.MusicFlagsVal = 3 })
	a.draftRef().Showname = "Nick"

	a.requestMusicTrack("trial.opus")

	if len(*sent) != 1 || (*sent)[0].Header != "MC" {
		t.Fatalf("sent = %+v, want one MC", *sent)
	}
	p := (*sent)[0]
	if p.Field(0) != "trial.opus" || p.Field(2) != "Nick" || p.Field(3) != "3" {
		t.Errorf("MC fields = %q, want track trial.opus / showname Nick / flags 3", p.Fields)
	}
}

// TestSendModCallRoutesThroughTabSendModCall pins that the Call Mod panel path sends ZZ and logs the client line
// through tab.Tab.SendModCall (once, committed back into the session's OOC log).
func TestSendModCallRoutesThroughTabSendModCall(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	sent := captureTabSession(t, a)

	a.sendModCall("  spam  ")

	if len(*sent) != 1 || (*sent)[0].Header != "ZZ" {
		t.Fatalf("sent = %+v, want one ZZ", *sent)
	}
	log := strings.Join(oocTexts(a.logs()), "\n")
	if strings.Count(log, "CLIENT: Moderator called.") != 1 {
		t.Errorf("modcall log count/value wrong: %q", log)
	}
}

// TestSendDirectMessageRoutesThroughTabSendPM pins that a one-to-one DM sends through tab.Tab.SendPM and mirrors its
// clean text into the partner's PM thread.
func TestSendDirectMessageRoutesThroughTabSendPM(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	sent := captureTabSession(t, a)

	a.sendDirectMessage("Phoenix", "hello")

	if len(*sent) != 1 || (*sent)[0].Header != "CT" {
		t.Fatalf("sent = %+v, want one CT", *sent)
	}
	if got := (*sent)[0].Field(1); !strings.HasPrefix(got, "/pm Phoenix hello") {
		t.Errorf("PM body = %q, want /pm Phoenix hello…", got)
	}
	pms := a.logs().PM("phoenix")
	if len(pms) != 1 || !pms[0].FromMe || pms[0].Text != "hello" {
		t.Errorf("PM thread = %+v, want one outgoing hello", pms)
	}
	if a.draftRef().OOCName != "" {
		t.Errorf("wire fallback OOC name leaked into the draft: %q", a.draftRef().OOCName)
	}
}

// TestTabEventAdapterSharesTheTabsState pins that the UI event adapter works on the tab's own Logs/Draft (the model's
// pointers) without copying or swapping the session's pointers.
func TestTabEventAdapterSharesTheTabsState(t *testing.T) {
	a, ct := behindTab(t)
	ct.state.draft = &tab.Draft{IC: "line", ICPendingSent: "line"}
	ct.state.sess.MyCharID = 0
	ref := a.tabRefFor(ct)
	ct.bind()
	if ct.state.logs != ref.Logs || ct.state.draft != ref.Draft || ct.state.prompts != ref.Prompts {
		t.Fatal("a parked tab's state must point at its model's Logs, Draft and Prompts")
	}

	a.handleTabEvent(ct.state, ct, courtroom.Event{Kind: courtroom.EventSetPos, Text: "def"})
	if got := ct.state.draftRef().Side; got != "def" {
		t.Errorf("Draft.Side = %q, want def via the tab adapter", got)
	}
	own := &protocol.ChatMessage{CharID: 0, CharName: "Phoenix", Message: "line"}
	a.handleTabEvent(ct.state, ct, courtroom.Event{Kind: courtroom.EventMessage, Message: own})
	if ct.state.draftRef().ICPendingSent != "" || ct.state.draftRef().IC != "" {
		t.Errorf("own echo not applied through tab draft: pending=%q ic=%q",
			ct.state.draftRef().ICPendingSent, ct.state.draftRef().IC)
	}
	if len(ct.state.logsRef().IC()) != 1 || !strings.Contains(ct.state.logsRef().IC()[0].Text, "Phoenix: line") {
		t.Errorf("IC log after adapter = %+v", ct.state.logsRef().IC())
	}
	if ct.state.logs != ref.Logs || ct.state.draft != ref.Draft {
		t.Error("the event handler must not swap the session's state pointers")
	}
}

// TestRoutePacketTabSideHandledOnce pins that dispatching a packet to a background tab logs its message exactly once
// and preserves the room-feed return value without double-applying tab-side handling.
func TestRoutePacketTabSideHandledOnce(t *testing.T) {
	a, ct := behindTab(t)
	ct.state.sess = courtroom.NewOfflineSession("Phoenix", "Edgeworth")
	ct.state.sess.MyCharID = 0
	var alerts tab.Alerts
	p := protocol.NewPacket("CT", "Mod", "hello there", "0")

	a.routePacket(ct.state, ct, p, &alerts)

	if n := len(ct.state.logsRef().OOC()); n != 1 {
		t.Fatalf("background OOC log count = %d, want exactly 1: %+v", n, ct.state.logsRef().OOC())
	}
	if got := ct.state.logsRef().OOC()[0].Text; got != "Mod: hello there" {
		t.Errorf("logged OOC = %q, want Mod: hello there", got)
	}
}
