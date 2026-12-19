package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
)

// TestLogMusicChange pins the IC "has played a song" line (webAO/AO2 parity):
// the packet showname names the player, an absent showname falls back to the
// character, system/area changes (no valid charID) and area-name transfers log
// nothing, and ~stop reads as "has stopped the music".
func TestLogMusicChange(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.activeState().sess = courtroom.NewOfflineSession("Phoenix", "Maya")

	a.logMusicChange(a.activeState(), courtroom.Event{Kind: courtroom.EventMusic, Text: "Trial.opus", Int: 1, Name: "Mystic Maya"})
	ic := a.logs().IC()
	if len(ic) != 1 {
		t.Fatalf("IC log = %d, want 1 music line", len(ic))
	}
	if ic[0].Text != "Mystic Maya has played a song: Trial" {
		t.Errorf("music line = %q, want 'Mystic Maya has played a song: Trial'", ic[0].Text)
	}

	a.logMusicChange(a.activeState(), courtroom.Event{Kind: courtroom.EventMusic, Text: "Cross.opus", Int: 0}) // no showname → char name
	ic = a.logs().IC()
	if ic[1].Text != "Phoenix has played a song: Cross" {
		t.Errorf("fallback line = %q, want 'Phoenix has played a song: Cross'", ic[1].Text)
	}

	a.logMusicChange(a.activeState(), courtroom.Event{Kind: courtroom.EventMusic, Text: "Theme.opus", Int: -1})  // system: no charID
	a.logMusicChange(a.activeState(), courtroom.Event{Kind: courtroom.EventMusic, Text: "Pizza Room 3", Int: 1}) // area transfer
	if ic = a.logs().IC(); len(ic) != 2 {
		t.Errorf("system music + area transfer must not log, IC log = %d, want 2", len(ic))
	}

	a.logMusicChange(a.activeState(), courtroom.Event{Kind: courtroom.EventMusic, Text: "~stop.mp3", Int: 1})
	ic = a.logs().IC()
	if ic[2].Text != "Maya has stopped the music" {
		t.Errorf("stop line = %q, want 'Maya has stopped the music'", ic[2].Text)
	}
}
