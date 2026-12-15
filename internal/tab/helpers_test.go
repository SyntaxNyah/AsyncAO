package tab

import (
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
)

const (
	testYear     = 2026
	testDay      = 2
	testHour     = 3
	testMinute   = 4
	testSecond   = 5
	testServerID = 0
)

func testNow() time.Time {
	return time.Date(testYear, time.January, testDay, testHour, testMinute, testSecond, 0, time.UTC)
}

// sessionWire captures the packets a test session sends.
type sessionWire struct {
	packets []protocol.Packet
}

func (w *sessionWire) send(p protocol.Packet) error {
	w.packets = append(w.packets, p)
	return nil
}

func newTestTab(rules AlertRules, tr Transcript) (*Tab, *sessionWire) {
	wire := &sessionWire{}
	sess := courtroom.NewSession(wire.send, "hdid")
	sess.Chars = []courtroom.CharacterSlot{{Name: "Phoenix"}, {Name: "Edgeworth"}}
	sess.MyCharID = protocol.UnpairedCharID
	sess.PlayerID = testServerID
	tb := New(Deps{Transcript: tr, Rules: rules, Now: testNow})
	tb.ID = 1
	tb.Name = "Server"
	tb.Address = "wss://srv.example"
	tb.Session = sess
	return tb, wire
}
