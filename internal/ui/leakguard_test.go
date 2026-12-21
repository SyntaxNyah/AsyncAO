package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/leaktest"
)

// leakAllowlist matches by function name and carries the reason a goroutine may legitimately still be alive (or
// winding down) after the suite.
var leakAllowlist = []string{
	"coder/websocket",    // peer timeout/read loops closing on a handshake that races the dump
	"wsTestServer.func1", // hijacked handler parked on r.Context().Done, closed by the harness conn.Close
	"TestDeliberateDisconnectDoesNotReconnect.func1",    // hijacked handler, same
	"TestDispatchConnectionSurfacesHalfDeadWrite.func1", // hijacked handler, same
	"TestDispatchConnectionSurvivesServerKick.func1",    // hijacked handler, same
	"hashicorp/golang-lru/v2/expirable",                 // expirable.LRU janitor: library has no Stop; production creates one Client
}

func TestMain(m *testing.M) { leaktest.Main(m, leakAllowlist...) }
