package ui

// Keep-until-echo (the send race): tsuserver-family servers silently swallow an
// MS that lands inside another message's area-wide delay window
// (area.can_send_message → plain return, no OOC notice), so sending "at the
// same time" as someone else loses. AO2-Client survives it because
// handle_chatmessage clears the input only when the server echoes YOUR message
// back (CHAR_ID == m_cid) — these tests pin that parity in AsyncAO: a send
// snapshots the line as pending, and only the own-echo consumes it.
//
// Issue #56: AO2-Client's own-echo clears the box unconditionally, but a plain
// exact-match gate here discarded the pending snapshot on ANY mismatch — most
// commonly just typing the start of the next line during the round trip —
// and never cleared afterwards. noteOwnICEcho is prefix-aware: an unchanged
// box clears (matches AO2), a box that still starts with the sent line has
// only that prefix stripped (the continuation typed on top survives), and a
// genuinely different edit survives whole, same as before.

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/tab"
)

// TestSendICKeepsInputUntilEcho pins that a send never clears the box — it only
// snapshots the pending line — so a server-swallowed message costs a re-Enter,
// not a retype.
func TestSendICKeepsInputUntilEcho(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	var sent []protocol.Packet
	a.activeState().sess = courtroom.NewSession(func(p protocol.Packet) error { sent = append(sent, p); return nil }, "")
	a.activeState().sess.MyCharID = 7
	a.draftRef().IC = "gotcha — the clock was stopped"

	a.sendIC()

	if len(sent) != 1 || sent[0].Header != "MS" {
		t.Fatalf("want exactly one MS out, got %+v", sent)
	}
	if a.draftRef().IC != "gotcha — the clock was stopped" {
		t.Errorf("input must be KEPT until the echo, got %q", a.draftRef().IC)
	}
	if a.draftRef().ICPendingSent != a.draftRef().IC {
		t.Errorf("pending snapshot = %q, want the typed line", a.draftRef().ICPendingSent)
	}
}

// TestOwnEchoClearsUnchangedInput pins noteOwnICEcho: the echo consumes the
// pending line and the one-shot evidence present, clearing the box because it
// still holds exactly what was sent.
func TestOwnEchoClearsUnchangedInput(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.draftRef().IC, a.draftRef().ICPendingSent, a.draftRef().EvidencePresent = "same line", "same line", true

	a.noteOwnICEcho()

	if a.draftRef().IC != "" || a.draftRef().ICPendingSent != "" || a.draftRef().EvidencePresent {
		t.Errorf("own echo must clear box+pending+present, got input=%q pending=%q present=%v",
			a.draftRef().IC, a.draftRef().ICPendingSent, a.draftRef().EvidencePresent)
	}
}

// TestOwnEchoKeepsEditedInput pins the in-flight-typing guard: text edited
// between send and echo survives (AO2-Client wipes it; we only clear an
// UNCHANGED box), while the pending snapshot is still consumed.
func TestOwnEchoKeepsEditedInput(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.draftRef().IC, a.draftRef().ICPendingSent = "already retyping the next line", "the sent line"

	a.noteOwnICEcho()

	if a.draftRef().IC != "already retyping the next line" {
		t.Errorf("edited input must survive the echo, got %q", a.draftRef().IC)
	}
	if a.draftRef().ICPendingSent != "" {
		t.Errorf("pending must still be consumed, got %q", a.draftRef().ICPendingSent)
	}
}

// TestOwnEchoStripsAppendedContinuation pins the third outcome added for issue
// #56: the box holds the sent line PLUS more the user typed on top of it
// during the round trip (a prefix match, not an exact one). Only the sent
// portion is consumed; the continuation the user was already typing survives
// verbatim, so it is never lost and never has to be retyped.
func TestOwnEchoStripsAppendedContinuation(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.draftRef().IC, a.draftRef().ICPendingSent = "gotcha and here's more", "gotcha"

	a.noteOwnICEcho()

	if a.draftRef().IC != " and here's more" {
		t.Errorf("a continuation typed on top of the sent line must survive, got %q", a.draftRef().IC)
	}
	if a.draftRef().ICPendingSent != "" {
		t.Errorf("pending must still be consumed, got %q", a.draftRef().ICPendingSent)
	}
}

// TestOwnEchoStripsAppendedContinuation_EmptyPending pins the boundary case of
// the same rule: an empty pending snapshot (nothing was ever sent this round,
// or a prior echo already consumed it) is a prefix of everything, but
// stripping a zero-length prefix must leave the draft untouched rather than
// being special-cased into an unconditional clear (a plausible slip: reading
// "nothing pending" as "a blankpost was sent, so clear anyway").
func TestOwnEchoStripsAppendedContinuation_EmptyPending(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.draftRef().IC, a.draftRef().ICPendingSent = "fresh draft", ""

	a.noteOwnICEcho()

	if a.draftRef().IC != "fresh draft" {
		t.Errorf("an empty pending snapshot must not touch the draft, got %q", a.draftRef().IC)
	}
}

// TestActiveTabOwnEchoStripsAppendedContinuation drives the SAME fix through
// the active tab's real wiring (handleSessionEvents' EventMessage branch in
// app.go) instead of calling noteOwnICEcho directly, so a future call site
// that stops routing through it — or diverges in what it passes — breaks this
// test instead of silently reverting to the old exact-match behavior.
func TestActiveTabOwnEchoStripsAppendedContinuation(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.activeState().sess = courtroom.NewOfflineSession("Phoenix")
	a.activeState().sess.MyCharID = 0
	a.draftRef().IC, a.draftRef().ICPendingSent = "gotcha and here's more", "gotcha"

	own := &protocol.ChatMessage{CharID: 0, CharName: "Phoenix", Message: "gotcha"}
	a.handleSessionEvents([]courtroom.Event{{Kind: courtroom.EventMessage, Message: own}})

	if a.draftRef().IC != " and here's more" {
		t.Errorf("active-tab own echo must strip only the sent prefix, got %q", a.draftRef().IC)
	}
	if a.draftRef().ICPendingSent != "" {
		t.Errorf("pending must still be consumed, got %q", a.draftRef().ICPendingSent)
	}
}

// TestBackgroundEchoStripsAppendedContinuation is
// TestActiveTabOwnEchoStripsAppendedContinuation's parked-tab counterpart: it
// drives routeBackgroundEvent, the OTHER real call site, proving the same
// prefix-strip lands for a background/pinned tab too — the dossier's claim
// that a single shared method covers both tabs, pinned rather than assumed.
func TestBackgroundEchoStripsAppendedContinuation(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	sess := courtroom.NewOfflineSession("Phoenix")
	sess.MyCharID = 0
	ct := &courtTab{state: &sessionState{
		sess:  sess,
		draft: &tab.Draft{IC: "gotcha and here's more", ICPendingSent: "gotcha"},
	}}
	a.tabs = append(a.tabs, ct)

	own := &protocol.ChatMessage{CharID: 0, CharName: "Phoenix", Message: "gotcha"}
	a.handleTabEvent(ct.state, ct, courtroom.Event{Kind: courtroom.EventMessage, Message: own})

	if ct.state.draftRef().IC != " and here's more" {
		t.Errorf("parked-tab own echo must strip only the sent prefix, got %q", ct.state.draftRef().IC)
	}
	if ct.state.draftRef().ICPendingSent != "" {
		t.Errorf("pending must still be consumed, got %q", ct.state.draftRef().ICPendingSent)
	}
}

// TestBackgroundEchoClearsParkedInput pins the parked/pinned-tab wiring:
// routeBackgroundEvent clears a tab's pending line only on ITS OWN char id —
// a foreign speaker (the race winner) must never touch it.
func TestBackgroundEchoClearsParkedInput(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	sess := courtroom.NewOfflineSession("Phoenix")
	sess.MyCharID = 0
	ct := &courtTab{state: &sessionState{
		sess:  sess,
		draft: &tab.Draft{IC: "parked line", ICPendingSent: "parked line"},
	}}
	a.tabs = append(a.tabs, ct)

	foreign := &protocol.ChatMessage{CharID: 3, CharName: "Edgeworth", Message: "hold it"}
	a.handleTabEvent(ct.state, ct, courtroom.Event{Kind: courtroom.EventMessage, Message: foreign})
	if ct.state.draftRef().IC != "parked line" || ct.state.draftRef().ICPendingSent != "parked line" {
		t.Fatalf("a foreign message must not clear the parked input, got input=%q pending=%q",
			ct.state.draftRef().IC, ct.state.draftRef().ICPendingSent)
	}

	own := &protocol.ChatMessage{CharID: 0, CharName: "Phoenix", Message: "parked line"}
	a.handleTabEvent(ct.state, ct, courtroom.Event{Kind: courtroom.EventMessage, Message: own})
	if ct.state.draftRef().IC != "" || ct.state.draftRef().ICPendingSent != "" {
		t.Errorf("own echo must clear the parked input, got input=%q pending=%q",
			ct.state.draftRef().IC, ct.state.draftRef().ICPendingSent)
	}
}
