// Package tabs holds the tab set and the rules that decide which tab owns the one music channel.
package tabs

import (
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/tab"
)

// MaxTabs is the highest tab limit the settings allow; it bounds the music policy's per-tab tables.
const MaxTabs = 99

// Track is the song a tab's server asked the music channel to play: its full URL and the server's loop and effect
// flags. An empty URL is no track (~stop).
type Track struct {
	URL     string
	Loop    bool
	Effects int
}

// MusicAction is what the music channel should do after a decision.
type MusicAction uint8

const (
	// MusicNone leaves the channel alone.
	MusicNone MusicAction = iota
	// MusicPlay starts URL on the channel, replacing whatever it plays.
	MusicPlay
	// MusicStop silences the channel.
	MusicStop
)

// MusicPlan is the one music-channel change a decision asks for.
type MusicPlan struct {
	Action  MusicAction
	URL     string
	Loop    bool
	Effects int
	// Resume marks a track this tab paused earlier: ResumeSec is where it would be by now, so the channel continues
	// it instead of starting from the top.
	Resume    bool
	ResumeSec float64
}

// pausedTrack is a tab's own track when it went quiet: the position it stopped at and when.
type pausedTrack struct {
	track  Track
	posSec float64
	at     time.Time
}

// Music is the music-owner policy: at most one tab's track is heard, and the plan says what the channel does next.
// With AcrossTabs off the active tab is the owner; with it on the owner keeps the stream across tab switches and
// only the active tab can take ownership.
type Music struct {
	owner      *tab.Tab
	active     *tab.Tab
	acrossTabs bool
	tracks     map[*tab.Tab]Track
	paused     map[*tab.Tab]pausedTrack
}

// NewMusic returns a music policy with the "Music across tabs" setting at acrossTabs.
func NewMusic(acrossTabs bool) *Music {
	return &Music{acrossTabs: acrossTabs}
}

// Owner is the tab whose track is in the channel, or nil for silence.
func (m *Music) Owner() *tab.Tab { return m.owner }

// Active is the tab that was last made active.
func (m *Music) Active() *tab.Tab { return m.active }

// AcrossTabs reports whether the music keeper setting is on.
func (m *Music) AcrossTabs() bool { return m.acrossTabs }

// Stop clears the owner and paused positions when the client silences the channel itself (manual stop, disconnect,
// streaming off); the tabs' remembered tracks stay, so a later activation can play them again.
func (m *Music) Stop() {
	m.owner = nil
	clear(m.paused)
}

// Track returns a tab's current track.
func (m *Music) Track(t *tab.Tab) Track { return m.tracks[t] }

// ActiveTrack returns the active tab's track.
func (m *Music) ActiveTrack() Track { return m.tracks[m.active] }

// SetMusicAcrossTabs applies the setting at once (R22) and returns the plan. posSec is the channel's current
// position, recorded for the owner when turning the setting off pauses a background owner's track.
func (m *Music) SetMusicAcrossTabs(on bool, posSec float64, now time.Time) MusicPlan {
	if on == m.acrossTabs {
		return MusicPlan{}
	}
	m.acrossTabs = on
	if on {
		// On: the active tab becomes the owner when there is no owner.
		if m.owner == nil {
			return m.startActive(now)
		}
		return MusicPlan{}
	}
	// Off: if the owner is not the active tab, stop it and play the active tab's track.
	if m.owner != nil && m.owner != m.active {
		if tr := m.tracks[m.owner]; tr.URL != "" {
			m.pause(m.owner, tr, posSec, now)
		}
		m.owner = nil
		return m.startActive(now)
	}
	return MusicPlan{}
}

// Activate makes t the active tab. posSec is the channel's current position, recorded when the leaving tab's track
// is paused so a return resumes where it would be by now. Switching tabs changes the music only; nothing else.
func (m *Music) Activate(t *tab.Tab, posSec float64, now time.Time) MusicPlan {
	if t == m.active {
		return MusicPlan{}
	}
	old := m.active
	m.active = t
	if m.acrossTabs {
		// Only the active tab can take ownership, and only when there is no owner; otherwise the owner keeps playing.
		if m.owner == nil {
			return m.startActive(now)
		}
		return MusicPlan{}
	}
	var plan MusicPlan
	if old != nil && m.owner == old {
		if tr := m.tracks[old]; tr.URL != "" {
			m.pause(old, tr, posSec, now)
			plan = MusicPlan{Action: MusicStop}
		}
		m.owner = nil
	}
	if m.active == nil {
		return plan
	}
	if tr := m.tracks[m.active]; tr.URL != "" {
		m.owner = m.active
		return m.startTrack(m.active, tr, now)
	}
	return plan
}

// TrackChanged records the track t's server announced (an empty URL is ~stop) and returns the plan: the owner's
// change always plays or stops; a background tab's change plays only while that tab owns an audible stream.
func (m *Music) TrackChanged(t *tab.Tab, tr Track, now time.Time) MusicPlan {
	if tr.URL == "" {
		delete(m.tracks, t)
		delete(m.paused, t)
		if t != nil && t == m.owner {
			m.owner = nil
			return MusicPlan{Action: MusicStop}
		}
		return MusicPlan{}
	}
	m.storeTrack(t, tr)
	if t == m.owner {
		delete(m.paused, t)
		return playPlan(tr, false, 0)
	}
	delete(m.paused, t) // its old pause no longer matches the track it has now
	if t != m.active {
		return MusicPlan{} // a background tab's track never takes the music from the owner
	}
	// The active tab's own server starting a track takes the music (with across-tabs on, only the active tab can
	// take over from a background owner).
	m.owner = t
	return playPlan(tr, false, 0)
}

// Closed drops a tab that is closing (R31): when it owned the music, the channel stops and the active tab's own
// track starts if it has one (R21).
func (m *Music) Closed(t *tab.Tab, now time.Time) MusicPlan {
	delete(m.tracks, t)
	delete(m.paused, t)
	if m.active == t {
		m.active = nil
	}
	if m.owner != t {
		return MusicPlan{}
	}
	m.owner = nil
	return m.startActive(now)
}

// Disconnected drops a tab's track after a connection loss; the tab stays open, but its track is gone. An owner's
// loss stops the channel and starts the active tab's own track if it has one (R21).
func (m *Music) Disconnected(t *tab.Tab, now time.Time) MusicPlan {
	delete(m.tracks, t)
	delete(m.paused, t)
	if m.owner != t {
		return MusicPlan{}
	}
	m.owner = nil
	return m.startActive(now)
}

// startActive makes the active tab the owner and starts its track, stopping the channel when it has none.
func (m *Music) startActive(now time.Time) MusicPlan {
	if m.active == nil {
		return MusicPlan{Action: MusicStop}
	}
	tr := m.tracks[m.active]
	if tr.URL == "" {
		return MusicPlan{Action: MusicStop}
	}
	m.owner = m.active
	return m.startTrack(m.active, tr, now)
}

// startTrack plays t's track, resuming from where it was paused if it is the same track.
func (m *Music) startTrack(t *tab.Tab, tr Track, now time.Time) MusicPlan {
	p, ok := m.paused[t]
	if !ok || p.track.URL != tr.URL {
		delete(m.paused, t)
		return playPlan(tr, false, 0)
	}
	delete(m.paused, t)
	elapsed := now.Sub(p.at).Seconds()
	if elapsed < 0 {
		elapsed = 0
	}
	return playPlan(tr, true, p.posSec+elapsed)
}

func playPlan(tr Track, resume bool, resumeSec float64) MusicPlan {
	return MusicPlan{
		Action: MusicPlay, URL: tr.URL, Loop: tr.Loop, Effects: tr.Effects, Resume: resume, ResumeSec: resumeSec,
	}
}

func (m *Music) pause(t *tab.Tab, tr Track, posSec float64, now time.Time) {
	if m.paused == nil {
		m.paused = make(map[*tab.Tab]pausedTrack)
	}
	if _, exists := m.paused[t]; !exists && len(m.paused) >= MaxTabs {
		return
	}
	m.paused[t] = pausedTrack{track: tr, posSec: posSec, at: now}
}

func (m *Music) storeTrack(t *tab.Tab, tr Track) {
	if m.tracks == nil {
		m.tracks = make(map[*tab.Tab]Track)
	}
	if _, exists := m.tracks[t]; !exists && len(m.tracks) >= MaxTabs {
		return
	}
	m.tracks[t] = tr
}
