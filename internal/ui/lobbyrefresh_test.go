package ui

import (
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/network"
)

// TestLobbyAutoRefreshDue pins the pure cap decision: a zero stamp (no fetch
// ever started) is due immediately, a fetch inside the cap suppresses, and the
// cap boundary itself (>=) fires — opening the lobby after the interval must
// refresh at once, never wait out a timer.
func TestLobbyAutoRefreshDue(t *testing.T) {
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)
	if !lobbyAutoRefreshDue(time.Time{}, now) {
		t.Error("zero last (never fetched) must be due immediately")
	}
	if lobbyAutoRefreshDue(now.Add(-lobbyAutoRefreshMinInterval/2), now) {
		t.Error("a fetch inside the cap must suppress the auto-refresh")
	}
	if !lobbyAutoRefreshDue(now.Add(-lobbyAutoRefreshMinInterval), now) {
		t.Error("exactly the cap elapsed must fire (>= boundary — open-after-a-minute refreshes NOW)")
	}
	if !lobbyAutoRefreshDue(now.Add(-2*lobbyAutoRefreshMinInterval), now) {
		t.Error("well past the cap must fire")
	}
}

// TestLobbyEntryAutoRefresh pins the edge trigger end to end on a headless App:
// entering the lobby refreshes (stamping the cap), sitting on it never re-fires
// (edge, not polling), re-entry inside the cap suppresses, leaving never fires,
// and re-entry past the cap refreshes again. No request leaves the process: the
// staged master URL has no scheme, so the fetch goroutine fails at request
// build and only delivers an error through the (test-allocated) result channel.
func TestLobbyEntryAutoRefresh(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	base := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)
	a.frameNow = base // fake clock: a.wallNow() reads the frame snapshot (reconnect.go idiom)
	ensureTestAsyncResult(a, &a.lobbyResult)
	a.d.MasterURL = "://no-network" // missing scheme: http.NewRequestWithContext errors before any I/O

	// Entry edge with a cold (zero) stamp: fires immediately, arming the cap.
	a.navigation.Go(ScreenLobby)
	a.drawnScreen = ScreenCourtroom
	a.noteScreenTransition()
	if !a.lobbyFetching {
		t.Fatal("entering the lobby with no prior fetch must refresh immediately")
	}
	if !a.lastLobbyRefreshAt.Equal(base) {
		t.Errorf("RefreshServers must arm the cap stamp: got %v, want %v", a.lastLobbyRefreshAt, base)
	}
	waitTestAsyncResult(t, a.lobbyResult)
	a.lobbyFetching = false

	// Sitting on the lobby: however stale the stamp, no transition = no request
	// (the trigger is purely edge — there is no polling timer to fire).
	a.frameNow = base.Add(2 * lobbyAutoRefreshMinInterval)
	a.lastLobbyRefreshAt = time.Time{} // even maximally due…
	a.noteScreenTransition()
	if a.lobbyFetching {
		t.Error("no screen transition must never auto-refresh (edge-triggered, not polled)")
	}

	// Re-entry INSIDE the cap: suppressed — a manual refresh (or any fetch)
	// moments ago already armed the stamp.
	a.lastLobbyRefreshAt = a.frameNow.Add(-lobbyAutoRefreshMinInterval / 2)
	a.drawnScreen = ScreenSettings // last frame drew Settings → this frame is an entry edge
	a.noteScreenTransition()
	if a.lobbyFetching {
		t.Error("re-entering the lobby within the cap must not refetch")
	}

	// Leaving the lobby: never fires, regardless of staleness.
	a.lastLobbyRefreshAt = a.frameNow.Add(-2 * lobbyAutoRefreshMinInterval)
	a.navigation.Go(ScreenSettings) // drawnScreen settled on ScreenLobby above
	a.noteScreenTransition()
	if a.lobbyFetching {
		t.Error("a transition OUT of the lobby must not refetch")
	}

	// Re-entry PAST the cap: fires again and re-arms the stamp.
	a.navigation.Go(ScreenLobby)
	a.noteScreenTransition()
	if !a.lobbyFetching {
		t.Error("re-entering the lobby past the cap must refresh immediately")
	}
	if !a.lastLobbyRefreshAt.Equal(a.frameNow) {
		t.Errorf("the auto fetch must re-arm the cap stamp: got %v, want %v", a.lastLobbyRefreshAt, a.frameNow)
	}
	waitTestAsyncResult(t, a.lobbyResult)
}

// TestRefreshServersDedupKeepsCapStamp pins the stamp's placement BELOW the
// in-flight dedup gate: a coalesced RefreshServers call starts no fetch, so it
// must not push the cap out (only fetch STARTS arm it).
func TestRefreshServersDedupKeepsCapStamp(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.frameNow = time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)
	a.lobbyFetching = true // a fetch is already in flight
	armed := a.frameNow.Add(-lobbyAutoRefreshMinInterval / 2)
	a.lastLobbyRefreshAt = armed
	a.RefreshServers() // dedup'd: must be a pure no-op
	if !a.lastLobbyRefreshAt.Equal(armed) {
		t.Errorf("a dedup'd RefreshServers must not re-arm the cap: got %v, want %v", a.lastLobbyRefreshAt, armed)
	}
}

// TestLobbyEntryDrainsParkedFetch pins the parked-result drain at the lobby
// entry edge: leaving the lobby mid-fetch parks the result in the 1-buffer
// channel with lobbyFetching latched true (drawLobby, the only steady-state
// drain, no longer runs). A due re-entry must drain that parked result — apply
// it exactly once, clearing the latch — and then start a genuinely NEW fetch,
// not no-op against RefreshServers' dedup gate and show the stale list for the
// whole visit.
func TestLobbyEntryDrainsParkedFetch(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	base := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)
	a.frameNow = base
	ensureTestAsyncResult(a, &a.lobbyResult)
	a.d.MasterURL = "://no-network" // missing scheme: the fetch goroutine errors before any I/O

	// Stage "left the lobby mid-fetch": the latch is up and the completed
	// result sits parked, un-drained.
	a.lobbyFetching = true
	completeTestAsyncResult(t, a, &a.lobbyResult, lobbyFetch{entries: []network.ServerEntry{
		{IP: "a.example", WSPort: 1001, Name: "Alpha", Players: 3},
	}})

	// Re-entry past the cap: the edge must drain the parked result AND fire a
	// fresh fetch.
	a.lastLobbyRefreshAt = base.Add(-2 * lobbyAutoRefreshMinInterval)
	a.navigation.Go(ScreenLobby)
	a.drawnScreen = ScreenSettings
	a.noteScreenTransition()
	if len(a.masterEntries) != 1 || a.masterEntries[0].Name != "Alpha" {
		t.Errorf("the parked result must be applied on entry, got masterEntries=%v", a.masterEntries)
	}
	if !a.lobbyFetching {
		t.Fatal("a new fetch must start after the drain (the stale latch must not dedup it away)")
	}
	if !a.lastLobbyRefreshAt.Equal(base) {
		t.Errorf("the new fetch must re-arm the cap stamp (proof it passed the dedup gate): got %v, want %v", a.lastLobbyRefreshAt, base)
	}
	waitTestAsyncResult(t, a.lobbyResult) // reap the new (instantly failed) fetch so its goroutine is done
}

// The mark stays on its server when a new list puts it in another place, and goes with a server that is gone.
func TestNewListKeepsMark(t *testing.T) {
	a, cleanup := stageServerList(t)
	defer cleanup()
	ensureTestAsyncResult(a, &a.lobbyResult)
	beta := *serverEntry(t, a, "Beta")
	a.lobby.mark(serverID(&beta))
	marked := func() string {
		a.layOutServers(testListW, false)
		if row := a.lobby.row(a.lobby.sel); row != nil {
			return row.entry.Name
		}
		return ""
	}
	gamma := network.ServerEntry{IP: "c.example", WSPort: 1003, Name: "Gamma", Players: 20}
	completeTestAsyncResult(t, a, &a.lobbyResult, lobbyFetch{entries: []network.ServerEntry{gamma, beta}})
	a.pollLobbyFetch()
	if got := marked(); got != "Beta" {
		t.Errorf("%q is marked after a new list, want Beta", got)
	}
	completeTestAsyncResult(t, a, &a.lobbyResult, lobbyFetch{entries: []network.ServerEntry{gamma}})
	a.pollLobbyFetch()
	if got := marked(); got != "" {
		t.Errorf("%q is marked although Beta is gone", got)
	}
}
