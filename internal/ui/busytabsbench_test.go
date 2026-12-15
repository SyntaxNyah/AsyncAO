package ui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/SyntaxNyah/AsyncAO/internal/connection"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/netproxy"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
)

// Step 3b requirement 55: one active tab and five background tabs, each server sending 20 IC messages a second.
const (
	busyTabs = 5
	// busyTabMessagesPerSecond is the rate each background server sends at.
	busyTabMessagesPerSecond = 20
	// busyFramesPerSecond is the frame rate the rate is spread over, so every busyFramesPerMessage frames each
	// background server sends one message.
	busyFramesPerSecond  = 60
	busyFramesPerMessage = busyFramesPerSecond / busyTabMessagesPerSecond
	// busyServerQueue holds the sends a server has not written yet.
	busyServerQueue = 1024
	busyMessage     = "MS#1#-#Phoenix#normal#Hold it, the witness is lying!#def#0#0#0#0#0#0#0#0#0#%"
	busySettle      = 8
	busyDialWait    = 5 * time.Second
)

// busyServer joins a client at once and writes one IC message each time send is signalled.
func busyServer(tb testing.TB) (url string, send chan<- struct{}) {
	tb.Helper()
	next := make(chan struct{}, busyServerQueue)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = ws.CloseNow() }()
		// The client's own packets are read and dropped; a failed read means it closed, and ends the handler.
		ctx, cancel := context.WithCancel(r.Context())
		defer cancel()
		go func() {
			defer cancel()
			for {
				if _, _, err := ws.Read(ctx); err != nil {
					return
				}
			}
		}()
		for _, frame := range []string{"ID#1#akashi#x#%", "SC#Phoenix#Edgeworth#%", "DONE#%"} {
			if ws.Write(ctx, websocket.MessageText, []byte(frame)) != nil {
				return
			}
		}
		for {
			select {
			case <-next:
				if ws.Write(ctx, websocket.MessageText, []byte(busyMessage)) != nil {
					return
				}
			case <-ctx.Done():
				return
			}
		}
	}))
	tb.Cleanup(srv.Close)
	return "ws" + strings.TrimPrefix(srv.URL, "http"), next
}

// addBusyBackgroundTabs parks n connected tabs beside the staged one and returns their servers' send signals.
func addBusyBackgroundTabs(tb testing.TB, a *App, n int) []chan<- struct{} {
	tb.Helper()
	sends := make([]chan<- struct{}, 0, n)
	for i := 0; i < n; i++ {
		url, send := busyServer(tb)
		ctx, cancel := context.WithTimeout(context.Background(), busyDialWait)
		conn, err := connection.Dial(ctx, netproxy.Direct(), connection.Config{Address: url, Name: "busy", HDID: "bench-hdid"})
		cancel()
		if err != nil {
			tb.Fatalf("dial: %v", err)
		}
		tb.Cleanup(conn.Close)
		s := &sessionState{conn: conn, sess: courtroom.NewSession(func(p protocol.Packet) error { return conn.Send(0, p) }, "bench-hdid"), serverName: "busy", serverKey: url}
		a.tabs = append(a.tabs, &courtTab{state: s})
		sends = append(sends, send)
	}
	return sends
}

// BenchmarkFrameBusyBackgroundTabs is BenchmarkFrameIdle with five background tabs receiving IC messages at 20 a
// second each; requirement 55 compares the two.
func BenchmarkFrameBusyBackgroundTabs(b *testing.B) {
	a, cleanup := stageFrameDrivenApp(b)
	defer cleanup()
	sends := addBusyBackgroundTabs(b, a, busyTabs)
	driveFrames(a, busySettle)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if i%busyFramesPerMessage == 0 {
			for _, send := range sends {
				select {
				case send <- struct{}{}:
				default: // the server is behind; the frame still runs
				}
			}
		}
		driveFrame(a)
	}
	b.StopTimer()
	unread := 0
	for _, t := range a.tabs {
		unread += t.unread
	}
	if b.N > busyFramesPerMessage && unread == 0 {
		b.Fatal("no background message arrived: the benchmark measured idle tabs")
	}
}

const (
	// busyMemoryTabs and busyMemoryMinutes are requirement 57's six tabs over half an hour, fed at full speed.
	busyMemoryTabs    = 6
	busyMemoryMinutes = 30
	busyBytesPerMiB   = 1 << 20
)

// BenchmarkTabSwitch is requirement 56 without the screen: switching among three tabs, each switch followed by
// the frame that shows the tab.
func BenchmarkTabSwitch(b *testing.B) {
	const switchTabs = 3
	a, cleanup := stageFrameDrivenApp(b)
	defer cleanup()
	addBusyBackgroundTabs(b, a, switchTabs)
	driveFrames(a, busySettle)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a.activateTab(i % switchTabs)
		driveFrame(a)
	}
}

// BenchmarkBusyTabsMemory is requirement 57 without the screen: the heap in use after six tabs have each logged
// half an hour of IC messages at 20 a second. Graphics memory needs the real client and is measured there.
func BenchmarkBusyTabsMemory(b *testing.B) {
	for i := 0; i < b.N; i++ {
		a := testTabApp(b)
		for t := 0; t < busyMemoryTabs; t++ {
			a.tabs = append(a.tabs, &courtTab{state: &sessionState{serverName: "busy", serverKey: "ws://busy.example"}})
		}
		msg := &protocol.ChatMessage{CharName: "Phoenix", Message: "Hold it, the witness is lying!"}
		perTab := busyMemoryMinutes * int(time.Minute/time.Second) * busyTabMessagesPerSecond
		for n := 0; n < perTab; n++ {
			for _, t := range a.tabs {
				a.handleTabEvent(t.state, t, courtroom.Event{Kind: courtroom.EventMessage, Message: msg})
			}
		}
		var ms runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&ms)
		b.ReportMetric(float64(ms.HeapInuse)/busyBytesPerMiB, "heap-MiB")
		runtime.KeepAlive(a)
	}
}
