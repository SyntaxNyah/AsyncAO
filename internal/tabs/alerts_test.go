package tabs

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/tab"
)

const (
	testServer       = "Test Server"
	testCharacter    = "Phoenix"
	testWord         = "objection"
	testMention      = "Phoenix"
	testNotice       = "spam in the lobby"
	testNoticeSecond = "second"
	testClipFirst    = "Phoenix: Hold it!"
	testClipLine     = "Maya: Huh?"
	testClipNew      = "Edgeworth: Objection!"
)

type alertCall struct {
	kind      AlertKind
	server    string
	character string
	text      string
}

type clipCall struct {
	server    string
	character string
	notice    string
	clip      []string
}

type fakeAlertSink struct {
	alerts []alertCall
	clips  []clipCall
}

var _ AlertSink = (*fakeAlertSink)(nil)

func (s *fakeAlertSink) Alert(kind AlertKind, server, character, text string) {
	s.alerts = append(s.alerts, alertCall{kind: kind, server: server, character: character, text: text})
}

func (s *fakeAlertSink) SaveModcallClip(server, character, notice string, clip []string) {
	s.clips = append(s.clips, clipCall{server: server, character: character, notice: notice, clip: clip})
}

func TestDeliverAlertsNoAlerts(t *testing.T) {
	DeliverAlerts(nil, testServer, testCharacter, nil)
	DeliverAlerts(&fakeAlertSink{}, testServer, testCharacter, nil)

	var empty tab.Alerts
	sink := &fakeAlertSink{}
	DeliverAlerts(sink, testServer, testCharacter, &empty)
	if len(sink.alerts) != 0 || len(sink.clips) != 0 {
		t.Fatalf("empty alerts delivered %d alerts and %d clips, want none", len(sink.alerts), len(sink.clips))
	}
}

func TestDeliverAlertsCallword(t *testing.T) {
	t.Run("callword entry", func(t *testing.T) {
		var alerts tab.Alerts
		alerts.RecordCallword(tab.CallwordAlert{Word: testWord})
		sink := &fakeAlertSink{}
		DeliverAlerts(sink, testServer, testCharacter, &alerts)

		const wantCalls = 1
		if len(sink.alerts) != wantCalls || len(sink.clips) != 0 {
			t.Fatalf("delivered %d alerts and %d clips, want %d and 0", len(sink.alerts), len(sink.clips), wantCalls)
		}
		got := sink.alerts[0]
		want := alertCall{kind: AlertCallword, server: testServer, character: testCharacter, text: testWord}
		if got != want {
			t.Errorf("alert = %+v, want %+v", got, want)
		}
	})
	t.Run("own name mention", func(t *testing.T) {
		var alerts tab.Alerts
		alerts.RecordCallword(tab.CallwordAlert{Word: testMention, Mention: true})
		sink := &fakeAlertSink{}
		DeliverAlerts(sink, testServer, testCharacter, &alerts)

		const wantCalls = 1
		if len(sink.alerts) != wantCalls || len(sink.clips) != 0 {
			t.Fatalf("delivered %d alerts and %d clips, want %d and 0", len(sink.alerts), len(sink.clips), wantCalls)
		}
		got := sink.alerts[0]
		want := alertCall{kind: AlertMention, server: testServer, character: testCharacter, text: testMention}
		if got != want {
			t.Errorf("alert = %+v, want %+v", got, want)
		}
	})
}

func TestDeliverAlertsModcall(t *testing.T) {
	clip := []string{testClipFirst, testClipLine}
	t.Run("clip saved", func(t *testing.T) {
		var alerts tab.Alerts
		alerts.RecordModcall(tab.ModcallAlert{Notice: testNotice, SaveClip: true, Clip: clip})
		sink := &fakeAlertSink{}
		DeliverAlerts(sink, testServer, testCharacter, &alerts)

		const wantCalls = 1
		if len(sink.alerts) != wantCalls || len(sink.clips) != wantCalls {
			t.Fatalf("delivered %d alerts and %d clips, want %d each", len(sink.alerts), len(sink.clips), wantCalls)
		}
		if got, want := sink.alerts[0], (alertCall{kind: AlertModcall, server: testServer, character: testCharacter, text: testNotice}); got != want {
			t.Errorf("alert = %+v, want %+v", got, want)
		}
		gotClip := sink.clips[0]
		if gotClip.server != testServer || gotClip.character != testCharacter || gotClip.notice != testNotice {
			t.Errorf("clip call = %+v, want server %q character %q notice %q", gotClip, testServer, testCharacter, testNotice)
		}
		if len(gotClip.clip) != len(clip) {
			t.Fatalf("clip has %d lines, want %d", len(gotClip.clip), len(clip))
		}
		for i := range clip {
			if gotClip.clip[i] != clip[i] {
				t.Errorf("clip[%d] = %q, want %q", i, gotClip.clip[i], clip[i])
			}
		}
	})
	t.Run("clip not saved", func(t *testing.T) {
		var alerts tab.Alerts
		alerts.RecordModcall(tab.ModcallAlert{Notice: testNotice, SaveClip: false, Clip: clip})
		sink := &fakeAlertSink{}
		DeliverAlerts(sink, testServer, testCharacter, &alerts)

		const wantCalls = 1
		if len(sink.alerts) != wantCalls {
			t.Fatalf("delivered %d alerts, want %d", len(sink.alerts), wantCalls)
		}
		if len(sink.clips) != 0 {
			t.Errorf("delivered %d clip saves, want none when SaveClip is false", len(sink.clips))
		}
		if got, want := sink.alerts[0], (alertCall{kind: AlertModcall, server: testServer, character: testCharacter, text: testNotice}); got != want {
			t.Errorf("alert = %+v, want %+v", got, want)
		}
	})
}

func TestDeliverAlertsAllKinds(t *testing.T) {
	var alerts tab.Alerts
	alerts.RecordCallword(tab.CallwordAlert{Word: testWord})
	alerts.RecordModcall(tab.ModcallAlert{Notice: testNotice, SaveClip: true, Clip: []string{testClipFirst}})
	sink := &fakeAlertSink{}
	DeliverAlerts(sink, testServer, testCharacter, &alerts)

	const wantAlerts = 2
	if len(sink.alerts) != wantAlerts || len(sink.clips) != 1 {
		t.Fatalf("delivered %d alerts and %d clips, want %d and 1", len(sink.alerts), len(sink.clips), wantAlerts)
	}
	want := []alertCall{
		{kind: AlertCallword, server: testServer, character: testCharacter, text: testWord},
		{kind: AlertModcall, server: testServer, character: testCharacter, text: testNotice},
	}
	for i := range want {
		if sink.alerts[i] != want[i] {
			t.Errorf("alert[%d] = %+v, want %+v", i, sink.alerts[i], want[i])
		}
	}
	if sink.clips[0].notice != testNotice || len(sink.clips[0].clip) != 1 || sink.clips[0].clip[0] != testClipFirst {
		t.Errorf("clip call = %+v, want notice %q and one %q line", sink.clips[0], testNotice, testClipFirst)
	}
}

func TestDeliverAlertsClipIsCopied(t *testing.T) {
	var alerts tab.Alerts
	alerts.RecordModcall(tab.ModcallAlert{Notice: testNotice, SaveClip: true, Clip: []string{testClipFirst}})
	sink := &fakeAlertSink{}
	DeliverAlerts(sink, testServer, testCharacter, &alerts)

	alerts.Clear()
	alerts.RecordModcall(tab.ModcallAlert{Notice: testNoticeSecond, SaveClip: true, Clip: []string{testClipNew}})
	DeliverAlerts(sink, testServer, testCharacter, &alerts)

	const wantClips = 2
	if len(sink.clips) != wantClips {
		t.Fatalf("delivered %d clips, want %d", len(sink.clips), wantClips)
	}
	if sink.clips[0].clip[0] != testClipFirst {
		t.Errorf("first clip line = %q, want %q unaffected by reused Alerts", sink.clips[0].clip[0], testClipFirst)
	}
	if sink.clips[1].clip[0] != testClipNew {
		t.Errorf("second clip line = %q, want %q", sink.clips[1].clip[0], testClipNew)
	}
}

func TestDeliverAlertsNoLeakAcrossReuse(t *testing.T) {
	var alerts tab.Alerts
	alerts.RecordCallword(tab.CallwordAlert{Word: testWord})
	alerts.RecordModcall(tab.ModcallAlert{Notice: testNotice, SaveClip: true, Clip: []string{testClipFirst}})
	sink := &fakeAlertSink{}
	DeliverAlerts(sink, testServer, testCharacter, &alerts)

	alerts.Clear()
	DeliverAlerts(sink, testServer, testCharacter, &alerts)
	if len(sink.alerts) != 2 || len(sink.clips) != 1 {
		t.Fatalf("after Clear delivered extra alerts: %d alerts, %d clips", len(sink.alerts), len(sink.clips))
	}

	alerts.RecordCallword(tab.CallwordAlert{Word: testWord})
	alerts.Clear()
	alerts.RecordCallword(tab.CallwordAlert{Word: testWord})
	DeliverAlerts(sink, testServer, testCharacter, &alerts)

	const wantAlerts = 3
	if len(sink.alerts) != wantAlerts || len(sink.clips) != 1 {
		t.Fatalf("after reuse delivered %d alerts and %d clips, want %d and 1", len(sink.alerts), len(sink.clips), wantAlerts)
	}
	got := sink.alerts[len(sink.alerts)-1]
	if want := (alertCall{kind: AlertCallword, server: testServer, character: testCharacter, text: testWord}); got != want {
		t.Errorf("reused alert = %+v, want %+v", got, want)
	}
}
