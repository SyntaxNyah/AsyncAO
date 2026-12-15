package tabs

import (
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/tab"
)

const (
	songA        = "https://cdn.example/music/a.opus"
	songB        = "https://cdn.example/music/b.opus"
	songC        = "https://cdn.example/music/c.opus"
	startPosSec  = 30.0
	elapsedSec   = 12
	musicEffects = 3
)

func testTabs(n int) []*tab.Tab {
	tabs := make([]*tab.Tab, n)
	for i := range tabs {
		tabs[i] = &tab.Tab{ID: tab.ID(i)}
	}
	return tabs
}

func mustAction(t *testing.T, got MusicPlan, want MusicAction) {
	t.Helper()
	if got.Action != want {
		t.Fatalf("action = %v, want %v (plan %+v)", got.Action, want, got)
	}
}

func mustPlay(t *testing.T, got MusicPlan, url string, resume bool) {
	t.Helper()
	if got.Action != MusicPlay || got.URL != url || got.Resume != resume {
		t.Fatalf("plan = %+v, want play %q resume=%v", got, url, resume)
	}
}

// Across tabs off: the active tab's track plays; leaving pauses and stops it, and returning resumes where it would be
// by now (R19). A track that changed while the tab was in the background starts from the top.
func TestMusicAcrossTabsOffResumesTheSameTrack(t *testing.T) {
	m := NewMusic(false)
	both := testTabs(2)
	a, b := both[0], both[1]
	base := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

	mustAction(t, m.Activate(a, 0, base), MusicNone)
	plan := m.TrackChanged(a, Track{URL: songA, Loop: true, Effects: musicEffects}, base)
	mustPlay(t, plan, songA, false)
	if !plan.Loop || plan.Effects != musicEffects {
		t.Fatalf("loop/effects lost: %+v", plan)
	}
	if m.Owner() != a {
		t.Fatalf("owner = %v, want the active tab", m.Owner())
	}

	plan = m.Activate(b, startPosSec, base.Add(time.Second))
	mustAction(t, plan, MusicStop)
	if m.Owner() != nil {
		t.Fatalf("owner after parking should be nil, got %v", m.Owner())
	}

	// b gets its own track; a's track must not return while b is active.
	mustPlay(t, m.TrackChanged(b, Track{URL: songB}, base.Add(2*time.Second)), songB, false)
	plan = m.Activate(a, 0, base.Add((elapsedSec+1)*time.Second))
	mustPlay(t, plan, songA, true)
	if plan.ResumeSec != startPosSec+elapsedSec {
		t.Fatalf("resume position = %v, want %v", plan.ResumeSec, startPosSec+elapsedSec)
	}

	// Changing a's track while it is parked makes the return start the new track from the top.
	plan = m.Activate(b, startPosSec, base.Add(20*time.Second))
	mustPlay(t, plan, songB, true)
	mustAction(t, m.TrackChanged(a, Track{URL: songC}, base.Add(21*time.Second)), MusicNone)
	plan = m.Activate(a, 0, base.Add(22*time.Second))
	mustPlay(t, plan, songC, false)
}

// A silent tab leaves the channel alone when it becomes active, and a tab with a track starts it.
func TestMusicAcrossTabsOffSilentAndTrackedTabs(t *testing.T) {
	m := NewMusic(false)
	both := testTabs(2)
	a, b := both[0], both[1]
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

	mustAction(t, m.Activate(a, 0, now), MusicNone)
	mustAction(t, m.TrackChanged(b, Track{URL: songB}, now), MusicNone) // b is not active: bookkeeping only
	mustPlay(t, m.Activate(b, 0, now), songB, false)
	if m.Owner() != b {
		t.Fatalf("owner = %v, want b", m.Owner())
	}
	mustAction(t, m.Activate(a, startPosSec, now.Add(time.Second)), MusicStop)
	if m.Owner() != nil {
		t.Fatalf("owner = %v, want nil", m.Owner())
	}
}

// Across tabs on: the owner keeps the stream across switches; a background tab cannot take it over, while the owner
// follows its own track changes from behind (R20, J2).
func TestMusicAcrossTabsOnOwnerKeepsTheStream(t *testing.T) {
	m := NewMusic(true)
	three := testTabs(3)
	a, b, c := three[0], three[1], three[2]
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

	mustAction(t, m.Activate(a, 0, now), MusicStop)
	mustPlay(t, m.TrackChanged(a, Track{URL: songA}, now), songA, false)

	// Switching to b changes nothing; a stays the owner from the background.
	mustAction(t, m.Activate(b, startPosSec, now.Add(time.Second)), MusicNone)
	if m.Owner() != a {
		t.Fatalf("owner = %v, want a to keep the stream", m.Owner())
	}
	// The owner's own server changes track from the background: the stream follows.
	mustPlay(t, m.TrackChanged(a, Track{URL: songC}, now.Add(2*time.Second)), songC, false)
	// A background non-owner (a second tab on the same server) cannot take over.
	mustAction(t, m.TrackChanged(c, Track{URL: songB}, now.Add(3*time.Second)), MusicNone)
	if m.Owner() != a {
		t.Fatalf("background non-owner took the music: owner = %v", m.Owner())
	}
	// The active tab's own server starting a track takes the music (R20: only the active tab can take over).
	mustPlay(t, m.TrackChanged(b, Track{URL: songB}, now.Add(4*time.Second)), songB, false)
	if m.Owner() != b {
		t.Fatalf("active tab did not take over the music: owner = %v", m.Owner())
	}
	// The former owner is now a background non-owner: its changes are bookkeeping only.
	mustAction(t, m.TrackChanged(a, Track{URL: songC}, now.Add(5*time.Second)), MusicNone)
	if m.Owner() != b {
		t.Fatalf("background tab took the music back: owner = %v", m.Owner())
	}
}

// Turning "Music across tabs" on or off applies the rules at once (R22).
func TestMusicAcrossTabsToggle(t *testing.T) {
	both := testTabs(2)
	a, b := both[0], both[1]
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

	// Off -> on with the active tab owning: the stream stays as it is.
	m := NewMusic(false)
	mustAction(t, m.Activate(a, 0, now), MusicNone)
	mustPlay(t, m.TrackChanged(a, Track{URL: songA}, now), songA, false)
	mustAction(t, m.SetMusicAcrossTabs(true, 0, now), MusicNone)
	if m.Owner() != a || !m.AcrossTabs() {
		t.Fatalf("owner = %v across=%v, want a on", m.Owner(), m.AcrossTabs())
	}

	// On -> off while the owner is a background tab: b records its track while it is still a background non-owner,
	// then becomes active without taking the music; turning across-tabs off stops a and plays b's own track.
	mustAction(t, m.TrackChanged(b, Track{URL: songB}, now.Add(time.Second)), MusicNone)
	mustAction(t, m.Activate(b, 0, now.Add(time.Second)), MusicNone)
	if m.Owner() != a {
		t.Fatalf("owner = %v, want a", m.Owner())
	}
	plan := m.SetMusicAcrossTabs(false, startPosSec, now.Add(2*time.Second))
	mustPlay(t, plan, songB, false)
	if m.Owner() != b {
		t.Fatalf("owner after turning across-tabs off = %v, want active tab b", m.Owner())
	}
	// Turning the setting to the value it already has changes nothing.
	mustAction(t, m.SetMusicAcrossTabs(false, 0, now), MusicNone)

	// The paused background owner resumes where it would be by now when it becomes active.
	plan = m.Activate(a, startPosSec, now.Add((elapsedSec+2)*time.Second))
	mustPlay(t, plan, songA, true)
	if plan.ResumeSec != startPosSec+elapsedSec {
		t.Fatalf("resume position = %v, want %v", plan.ResumeSec, startPosSec+elapsedSec)
	}
}

// Closing or disconnecting the owner stops its track and starts the active tab's own track if it has one (R21, R31).
func TestMusicOwnerClosedOrDisconnected(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	both := testTabs(2)
	a, b := both[0], both[1]

	m := NewMusic(true)
	mustAction(t, m.Activate(a, 0, now), MusicStop)
	mustPlay(t, m.TrackChanged(a, Track{URL: songA}, now), songA, false)
	mustAction(t, m.TrackChanged(b, Track{URL: songB}, now.Add(time.Second)), MusicNone) // b is a background non-owner
	mustAction(t, m.Activate(b, 0, now.Add(time.Second)), MusicNone)

	plan := m.Closed(a, now.Add(2*time.Second))
	mustPlay(t, plan, songB, false)
	if m.Owner() != b {
		t.Fatalf("owner after owner closed = %v, want active tab b", m.Owner())
	}

	// Disconnecting the owner with no track on the active tab stops the channel.
	m2 := NewMusic(true)
	only := testTabs(1)[0]
	mustAction(t, m2.Activate(only, 0, now), MusicStop)
	mustPlay(t, m2.TrackChanged(only, Track{URL: songA}, now), songA, false)
	mustAction(t, m2.Disconnected(only, now), MusicStop)
	if m2.Owner() != nil {
		t.Fatalf("owner after disconnect = %v, want nil", m2.Owner())
	}

	// Closing a non-owner leaves the stream alone.
	m3 := NewMusic(true)
	three := testTabs(3)
	mustAction(t, m3.Activate(three[0], 0, now), MusicStop)
	mustPlay(t, m3.TrackChanged(three[0], Track{URL: songA}, now), songA, false)
	mustAction(t, m3.Closed(three[2], now.Add(time.Second)), MusicNone)
	if m3.Owner() != three[0] {
		t.Fatalf("owner = %v, want the first tab", m3.Owner())
	}
}

// ~stop from the owner's server clears the owner and silences the channel; a non-owner's ~stop changes nothing.
func TestMusicStopClearsOnlyTheOwner(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	both := testTabs(2)
	a, b := both[0], both[1]

	m := NewMusic(true)
	mustAction(t, m.Activate(a, 0, now), MusicStop)
	mustPlay(t, m.TrackChanged(a, Track{URL: songA}, now), songA, false)
	mustAction(t, m.TrackChanged(b, Track{URL: songB}, now.Add(time.Second)), MusicNone) // b is a background non-owner
	mustAction(t, m.Activate(b, 0, now.Add(time.Second)), MusicNone)

	// b's ~stop is not the owner's: nothing changes.
	mustAction(t, m.TrackChanged(b, Track{}, now.Add(2*time.Second)), MusicNone)
	if m.Owner() != a {
		t.Fatalf("non-owner stop cleared the owner: %v", m.Owner())
	}
	// The owner's ~stop clears the owner and stops the channel.
	mustAction(t, m.TrackChanged(a, Track{}, now.Add(3*time.Second)), MusicStop)
	if m.Owner() != nil {
		t.Fatalf("owner after ~stop = %v, want nil", m.Owner())
	}
	// b's track was cleared by its own ~stop, so becoming active plays nothing.
	mustAction(t, m.Activate(a, 0, now.Add(4*time.Second)), MusicStop)
}
