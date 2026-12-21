package ui

import (
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/tabs"
)

// musicPolicy is the tab set's music-owner policy.
func (a *App) musicPolicy() *tabs.Music { return a.syncTabSet().Music }

// musicOwnerTab is the tab whose track owns the one music channel, or nil.
func (a *App) musicOwnerTab() *courtTab {
	return a.courtTabForRef(a.musicPolicy().Owner())
}

// musicPos is the live music channel's position in seconds (0 with no device or track).
func (a *App) musicPos() float64 {
	if a.d.Audio == nil {
		return 0
	}
	pos, _ := a.d.Audio.MusicPosition()
	return pos
}

// musicApply applies one music plan to the one music channel.
func (a *App) musicApply(plan tabs.MusicPlan) {
	if a.d.Audio == nil || plan.Action == tabs.MusicNone {
		return
	}
	switch plan.Action {
	case tabs.MusicStop:
		a.d.Audio.StopMusic()
	case tabs.MusicPlay:
		seek := 0.0
		if plan.Resume {
			seek = plan.ResumeSec
		}
		a.d.Audio.PlayMusicAt(plan.URL, plan.Loop, plan.Effects, seek) // AssetType: Music
	}
	a.applyAudioVolumes()
}

// musicActivate makes t the active tab in the music policy and applies its plan.
func (a *App) musicActivate(t *courtTab) {
	plan := a.musicPolicy().Activate(a.tabRefFor(t), a.musicPos(), a.wallNow())
	a.musicApply(plan)
}

// musicTrackForEvent classifies a server MC event into the policy's Track; ok=false means it was not a song change
// (an area-name transfer) and the policy must be left alone.
func musicTrackForEvent(s *sessionState, ev courtroom.Event) (tr tabs.Track, ok bool) {
	if _, _, isSong := courtroom.MusicAction(ev.Text); !isSong {
		return tabs.Track{}, false
	}
	if s == nil || s.sess == nil || s.sess.MusicTrack == "" {
		return tabs.Track{}, true
	}
	return tabs.Track{
		URL: s.urls.MusicURL(s.sess.MusicTrack), Loop: ev.Loop, Effects: ev.MusicEffects,
	}, true
}
