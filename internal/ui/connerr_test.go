package ui

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/netproxy"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
)

// TestFriendlyConnError pins #9: raw dial errors map to plain guidance, a wss:// TLS
// failure suggests ws://, and an unrecognised error falls back to the raw text.
func TestFriendlyConnError(t *testing.T) {
	cases := []struct {
		name, url, errText, wantContains string
	}{
		{"dns", "wss://x", "dial tcp: lookup x: no such host", "Couldn't find"},
		{"refused", "ws://x", "dial tcp 1.2.3.4:80: connect: connection refused", "refused"},
		{"timeout", "ws://x", "context deadline exceeded", "Timed out"},
		{"cert", "wss://x", "x509: certificate has expired", "certificate"},
		{"tls-on-wss", "wss://x", "tls: handshake failure", "try ws://"},
		{"not-websocket", "ws://x", "websocket: bad handshake", "WebSocket"},
		{"unknown", "ws://x", "something totally unexplained here", "Couldn't connect: something totally unexplained here"},
	}
	for _, tc := range cases {
		got := friendlyConnError(tc.url, errors.New(tc.errText))
		if !strings.Contains(got, tc.wantContains) {
			t.Errorf("%s: friendlyConnError(%q) = %q, want it to contain %q", tc.name, tc.errText, got, tc.wantContains)
		}
		if strings.HasPrefix(got, "dial tcp") || got == tc.errText {
			t.Errorf("%s: returned the raw error verbatim: %q", tc.name, got)
		}
	}
}

// TestFriendlyConnErrorNamesTheProxy pins the ORDER of the switch, which is the
// whole reason the proxy cases sit at the top of it.
//
// The websocket library wraps every dial failure with its own name, so a proxy
// error arrives carrying the word "websocket" and lands in the "not a WebSocket
// server" arm — telling the user to blame a server that is working perfectly,
// and sending them to look at the one thing that is not wrong. That is worse
// than an unhelpful message: it is a confident wrong answer.
func TestFriendlyConnErrorNamesTheProxy(t *testing.T) {
	// The shape the error really arrives in: our dial wrapper, then the
	// library's, then the transport's, then ours at the bottom.
	wrapped := fmt.Errorf("protocol: dialing wss://x: failed to WebSocket dial: Get %q: %w",
		"https://x", netproxy.ErrBadProxyAddress)
	got := friendlyConnError("wss://x", wrapped)
	if !strings.Contains(got, "proxy") {
		t.Errorf("a bad-address failure reported %q — it must name the proxy", got)
	}
	if strings.Contains(got, "WebSocket connection") {
		t.Errorf("a proxy failure was blamed on the server: %q", got)
	}
	if !strings.Contains(got, "Power user") {
		t.Errorf("the message must say where the fix is, got %q", got)
	}

	// A proxy that is configured and simply unreachable — Go's own wording.
	got = friendlyConnError("wss://x", errors.New(`failed to WebSocket dial: Get "https://x": proxyconnect tcp: dial tcp 10.0.0.1:8080: connect: connection refused`))
	if !strings.Contains(got, "proxy") {
		t.Errorf("a proxyconnect failure reported %q — it must name the proxy", got)
	}
	// ...and specifically must NOT be read as the server refusing us, which is
	// the arm it would otherwise fall into on the word "refused".
	if strings.Contains(got, "server may be offline") {
		t.Errorf("an unreachable PROXY was reported as an offline server: %q", got)
	}

	// The ordinary cases must still be untouched by the new arms — "proxy" is a
	// broad substring and the risk runs both ways.
	if got := friendlyConnError("ws://x", errors.New("websocket: bad handshake")); !strings.Contains(got, "WebSocket") {
		t.Errorf("a genuine handshake failure now reports %q", got)
	}
}

// TestFriendlyConnErrorDoesNotBlameTheServerForADroppedHandshake pins the other
// half of the classifier's contract: a transport failure before any HTTP response
// (EOF, reset, canceled, garbage from a middlebox) is not a legacy/non-WebSocket
// server. coder/websocket wraps every dial failure with "failed to WebSocket dial",
// so without explicit arms these all reached the "not a WebSocket (AO2 2.11) server"
// arm and told the user to blame a working server.
func TestFriendlyConnErrorDoesNotBlameTheServerForADroppedHandshake(t *testing.T) {
	cases := []struct {
		name, errText, wantContains string
	}{
		{"eof", `failed to WebSocket dial: failed to send handshake request: Get "https://x": EOF`, "closed during"},
		{"unexpected eof", `failed to WebSocket dial: failed to send handshake request: Get "https://x": unexpected EOF`, "closed during"},
		{"windows reset", `failed to WebSocket dial: failed to send handshake request: Get "https://x": read tcp 10.0.0.2:5000->1.2.3.4:443: wsarecv: An existing connection was forcibly closed by the remote host.`, "reset during"},
		{"connection reset", `failed to WebSocket dial: failed to send handshake request: Get "https://x": read tcp 10.0.0.2:5000->1.2.3.4:443: connection reset by peer`, "reset during"},
		{"canceled", `protocol: dialing wss://x: failed to WebSocket dial: failed to send handshake request: Get "https://x": context canceled`, "canceled"},
		{"malformed response", `failed to WebSocket dial: failed to send handshake request: Get "https://x": malformed HTTP response "\x00\x00\x00"`, "not with a WebSocket handshake"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := friendlyConnError("wss://x", errors.New(tc.errText))
			if !strings.Contains(got, tc.wantContains) {
				t.Errorf("friendlyConnError(%q) = %q, want it to contain %q", tc.errText, got, tc.wantContains)
			}
			for _, bad := range []string{"not a WebSocket", "legacy", "AO2 2.11"} {
				if strings.Contains(got, bad) {
					t.Errorf("a dropped handshake was blamed on the server (%q): %q", bad, got)
				}
			}
		})
	}

	// A real EOF reached through errors.Is must not depend on the error text alone.
	wrappedEOF := fmt.Errorf("protocol: dialing wss://x: failed to WebSocket dial: %w", io.EOF)
	if got := friendlyConnError("wss://x", wrappedEOF); !strings.Contains(got, "closed during") {
		t.Errorf("a wrapped io.EOF reported %q, want the dropped-handshake guidance", got)
	}
}

// TestFriendlyConnErrorInvalidHandshakeAfter101 pins the DialError status 101 case:
// the server answered 101 but the response failed WebSocket validation (e.g. a
// middlebox rewrote headers). That is not "the server refused your connection
// (101 Switching Protocols)".
func TestFriendlyConnErrorInvalidHandshakeAfter101(t *testing.T) {
	err := &protocol.DialError{
		URL:        "wss://x",
		StatusCode: http.StatusSwitchingProtocols,
		Status:     "101 Switching Protocols",
		Err:        errors.New(`WebSocket protocol violation: Connection header "" does not contain Upgrade`),
	}
	got := friendlyConnError("wss://x", err)
	if !strings.Contains(got, "handshake was invalid") {
		t.Errorf("a protocol violation after 101 reported %q, want an invalid-handshake message", got)
	}
	if strings.Contains(got, "101 Switching Protocols") || strings.Contains(got, "refused your connection") {
		t.Errorf("a protocol violation after 101 was reported as a refusal: %q", got)
	}
}
