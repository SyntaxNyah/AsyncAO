package courtroom

import (
	"testing"
	"time"
)

const soundClockText = "hello there, your honour"

func typingRoom(t *testing.T) (*Courtroom, *audioRecorder) {
	t.Helper()
	room, _, _, audio := newCourtroomRig(t)
	room.HandleEvent(Event{Kind: EventMessage, Message: waitMsg("Phoenix", "normal", soundClockText)})
	if room.Phase() != PhaseTalking {
		t.Fatalf("phase %v, want it typing", room.Phase())
	}
	return room, audio
}

// All blips are handed over when typing begins, so nothing the frames do afterwards can move them.
func TestTheBlipsAreHandedOverOnceWhenTypingBegins(t *testing.T) {
	room, audio := typingRoom(t)
	if len(audio.blips) != 1 {
		t.Fatalf("handed over %d times, want once", len(audio.blips))
	}
	planned := len(audio.blips[0].at)
	for !room.Typewriter.Done() {
		room.Update(frame60)
	}
	if len(audio.blips) != 1 || planned == 0 || audio.blips[0].isStopped {
		t.Errorf("%d hand-overs, %d blips, stopped %v; want one untouched", len(audio.blips), planned, audio.blips[0].isStopped)
	}
}

func TestWhatEndsAMessageStopsItsBlips(t *testing.T) {
	for name, end := range map[string]func(*Courtroom){
		"a background change": func(c *Courtroom) { c.wipeStage() },
		"a skip":              func(c *Courtroom) { c.SkipToIdle() },
		"silence":             func(c *Courtroom) { c.Silence() },
	} {
		room, audio := typingRoom(t)
		end(room)
		if !audio.blips[0].isStopped {
			t.Errorf("%s: the blips go on", name)
		}
	}
}

// A room that stood still goes on with the blips that are left, counted from where its text is.
func TestASilencedRoomGoesOnWhereItsTextIs(t *testing.T) {
	const typed = 100 * time.Millisecond
	room, audio := typingRoom(t)
	room.Update(typed)
	room.Silence()
	want := room.Typewriter.AppendBlips(nil)
	room.Update(0)
	if len(audio.blips) != 2 {
		t.Fatalf("%d hand-overs, want a second one", len(audio.blips))
	}
	if got := audio.blips[1].at; len(got) != len(want) || got[0] != want[0] {
		t.Errorf("handed over %v, want %v", got, want)
	}
}

func TestThePhaseEndIsKnownWhereItIsAMatterOfTime(t *testing.T) {
	room, _ := typingRoom(t)
	if _, ok := room.UntilPhaseEnd(); ok {
		t.Error("typing ends with its last character, not with a timer")
	}
	for !room.Typewriter.Done() {
		room.Update(frame60)
	}
	left, ok := room.UntilPhaseEnd()
	if !ok || left != room.TextStay {
		t.Fatalf("linger has %v to go (%v), want %v", left, ok, room.TextStay)
	}
	room.Update(left)
	if room.Phase() != PhaseIdle {
		t.Errorf("phase %v after exactly that long, want it over", room.Phase())
	}
}
