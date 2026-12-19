package ui

import (
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/tabs"
)

// claimMusicOwner drives the music policy to make owner the current owner while active is the active tab.
func claimMusicOwner(a *App, owner, active *courtTab) {
	now := time.Now()
	m := a.syncTabSet().Music
	m.Activate(a.tabRefFor(owner), 0, now)
	m.TrackChanged(a.tabRefFor(owner), tabs.Track{URL: "http://music/owner.opus"}, now)
	if active != owner {
		m.Activate(a.tabRefFor(active), 0, now)
	}
}

// TestOwnerMusicInputs pins the owner tab's per-server (master, music) governing the one stream when it is a different
// tab with a profile; otherwise the active tab's levels apply. The owner is a tab, so a second tab on the same server
// is distinct.
func TestOwnerMusicInputs(t *testing.T) {
	const activeKey = "wss://active:2096"
	const ownerKey = "wss://owner:2096"

	a := newTestApp(t, fullTestApp, nil)
	a.d.Prefs.Update(func(sn *config.Settings) { sn.MusicAcrossTabs = true })
	a.activeState().serverKey = activeKey
	activeTab := &courtTab{state: &sessionState{serverKey: activeKey}}
	ownerTab := &courtTab{state: &sessionState{serverKey: ownerKey}}
	unprofiled := &courtTab{state: &sessionState{serverKey: "wss://unprofiled:2096"}}
	sameKey := &courtTab{state: &sessionState{serverKey: activeKey}}
	a.tabs = []*courtTab{activeTab, ownerTab, unprofiled, sameKey}
	a.activeTab = 0

	// No owner: active pass-through.
	if m, mu := a.ownerMusicInputs(100, 0); m != 100 || mu != 0 {
		t.Errorf("unset owner → active pass-through, got (%d,%d) want (100,0)", m, mu)
	}
	// Owner == active tab: still pass-through.
	claimMusicOwner(a, activeTab, activeTab)
	if m, mu := a.ownerMusicInputs(80, 55); m != 80 || mu != 55 {
		t.Errorf("owner==active → active pass-through, got (%d,%d) want (80,55)", m, mu)
	}
	// Distinct owner with a profile: its music level governs.
	a.d.Prefs.SetServerAudioVolumes(ownerKey, 100, 100, 70, 60)
	claimMusicOwner(a, ownerTab, activeTab)
	if m, mu := a.ownerMusicInputs(100, 0); mu != 100 || m != 100 {
		t.Errorf("distinct owner (music=100) must govern, got (%d,%d) want master=100 music=100", m, mu)
	}
	a.d.Prefs.SetServerAudioVolumes(ownerKey, 100, 0, 70, 60)
	if _, mu := a.ownerMusicInputs(100, 100); mu != 0 {
		t.Errorf("owner music=0 must silence the stream, got music=%d want 0", mu)
	}
	// Distinct owner without a profile falls back to the active tab.
	claimMusicOwner(a, unprofiled, activeTab)
	if m, mu := a.ownerMusicInputs(90, 44); m != 90 || mu != 44 {
		t.Errorf("unprofiled owner → active fallback, got (%d,%d) want (90,44)", m, mu)
	}
	// A second tab on the same server as the active tab is still a distinct owner.
	a.d.Prefs.SetServerAudioVolumes(activeKey, 100, 90, 70, 60)
	claimMusicOwner(a, sameKey, activeTab)
	if m, mu := a.ownerMusicInputs(100, 0); m != 100 || mu != 90 {
		t.Errorf("second tab on the same server must be a distinct owner, got (%d,%d) want (100,90)", m, mu)
	}
}

// TestOwnerClearedOnStop pins that the active tab's real track makes it the policy owner and a ~stop clears it.
func TestOwnerClearedOnStop(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.activeState().serverName, a.activeState().serverKey = "Srv", "wss://srv:2096"
	a.activeState().sess = courtroom.NewOfflineSession("Phoenix")
	active := &courtTab{state: a.activeState()}
	a.tabs = []*courtTab{active}
	a.activeTab = 0
	a.musicActivate(active)

	a.activeState().sess.MusicTrack = "Trial.opus"
	a.handleSessionEvents([]courtroom.Event{{Kind: courtroom.EventMusic, Text: "Trial.opus"}})
	if a.musicOwnerTab() != active {
		t.Errorf("a real track must stamp the active tab as owner, got %v", a.musicOwnerTab())
	}
	a.activeState().sess.MusicTrack = ""
	a.handleSessionEvents([]courtroom.Event{{Kind: courtroom.EventMusic, Text: "~stop.mp3"}})
	if a.musicOwnerTab() != nil {
		t.Errorf("a ~stop must clear the owner, got %v", a.musicOwnerTab())
	}
}

// TestBackgroundMusicEventFollowsPolicy pins that a background tab's track change only reaches the channel while that
// tab owns it under Music across tabs, and a second tab on the same server does not count as the owner.
func TestBackgroundMusicEventFollowsPolicy(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.d.Audio = &render.Audio{}
	a.d.Prefs.Update(func(sn *config.Settings) { sn.MusicAcrossTabs = true })
	mk := func(track string) *courtTab {
		s := &sessionState{serverName: "BG", serverKey: "wss://bg:2096", urls: courtroom.NewURLBuilder("https://cdn.example/base/")}
		s.sess = courtroom.NewOfflineSession("Phoenix")
		s.sess.MusicTrack = track
		return &courtTab{state: s}
	}
	active := mk("")
	owner := mk("Battle.opus")
	sameServer := mk("Other.opus")
	a.tabs = []*courtTab{active, owner, sameServer}
	a.activeTab = 0
	claimMusicOwner(a, owner, active)

	a.handleTabEvent(owner.state, owner, courtroom.Event{Kind: courtroom.EventMusic, Text: "Battle.opus", Loop: true})
	if a.musicOwnerTab() != owner {
		t.Fatalf("the owning background tab must keep the stream, owner = %v", a.musicOwnerTab())
	}
	if tr := a.syncTabSet().Music.Track(a.tabRefFor(owner)); tr.URL != owner.state.urls.MusicURL("Battle.opus") {
		t.Errorf("owner track = %q", tr.URL)
	}
	a.handleTabEvent(sameServer.state, sameServer, courtroom.Event{Kind: courtroom.EventMusic, Text: "Other.opus", Loop: true})
	if a.musicOwnerTab() != owner {
		t.Fatalf("background non-owner took the stream, owner = %v", a.musicOwnerTab())
	}
	owner.state.sess.MusicTrack = ""
	a.handleTabEvent(owner.state, owner, courtroom.Event{Kind: courtroom.EventMusic, Text: "~stop.mp3"})
	if a.musicOwnerTab() != nil {
		t.Errorf("owner ~stop must clear ownership, got %v", a.musicOwnerTab())
	}
}

// TestMusicSettingsDrivePolicy pins that the cross-tab toggle updates the music policy and streaming-off clears the
// owner.
func TestMusicSettingsDrivePolicy(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.d.Audio = &render.Audio{}
	a.d.Prefs.Update(func(sn *config.Settings) { sn.MusicAcrossTabs = false })
	a.activeState().serverName, a.activeState().serverKey = "Srv", "wss://srv:2096"
	a.activeState().sess = courtroom.NewOfflineSession("Phoenix")
	active := &courtTab{state: a.activeState()}
	a.tabs = []*courtTab{active}
	a.activeTab = 0
	a.musicActivate(active)
	a.activeState().sess.MusicTrack = "Trial.opus"
	a.handleSessionEvents([]courtroom.Event{{Kind: courtroom.EventMusic, Text: "Trial.opus"}})
	if a.musicOwnerTab() != active {
		t.Fatal("setup: active tab should own the stream")
	}

	a.applyMusicAcrossTabs(true)
	if !a.musicPolicy().AcrossTabs() {
		t.Error("enabling Music across tabs must update the policy")
	}
	a.applyMusicAcrossTabs(false)
	if a.musicPolicy().AcrossTabs() {
		t.Error("disabling Music across tabs must update the policy")
	}

	a.applyMusicStreaming(false)
	if a.musicOwnerTab() != nil {
		t.Errorf("streaming off must clear the music owner, got %v", a.musicOwnerTab())
	}
}

// TestRouteBackgroundEventMusicPreservesLatch pins that a background EventMusic only changes music state and leaves
// the deadReason kick/ban latch untouched.
func TestRouteBackgroundEventMusicPreservesLatch(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.d.Audio = &render.Audio{}
	a.d.Prefs.Update(func(sn *config.Settings) { sn.MusicAcrossTabs = true })
	tab := &courtTab{state: &sessionState{serverName: "BG", serverKey: "wss://bg:2096", urls: courtroom.NewURLBuilder("https://cdn.example/base/")}}
	tab.state.sess = courtroom.NewOfflineSession("Phoenix")
	tab.state.sess.MusicTrack = "Song.opus"
	a.tabs = []*courtTab{tab}
	a.activeTab = -1

	a.handleTabEvent(tab.state, tab, courtroom.Event{Kind: courtroom.EventMusic, Text: "Song.opus", Loop: true})
	if tab.dead || tab.deadReason != "" {
		t.Errorf("EventMusic must not touch the dead latch, got dead=%v reason=%q", tab.dead, tab.deadReason)
	}
	a.handleTabEvent(tab.state, tab, courtroom.Event{Kind: courtroom.EventDisconnect, Text: "Kicked: spam"})
	if !tab.dead || tab.deadReason != "Kicked: spam" {
		t.Errorf("EventDisconnect must still latch dead+reason, got dead=%v reason=%q", tab.dead, tab.deadReason)
	}
}
