package courtroom

import (
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/scene"
)

const viewTestStep = 10 * time.Millisecond

func viewTestLine(char, text string) *protocol.ChatMessage {
	return &protocol.ChatMessage{CharName: char, Emote: "normal", Side: "wit", Message: text, EmoteMod: protocol.EmoteModIdle}
}

// A hidden room stages nothing and plays nothing while hidden, and shows the latest message settled when it comes
// back: the speaker at rest, the whole text, no sound replayed.
func TestHiddenRoomShowsTheLatestMessageSettledWhenShown(t *testing.T) {
	room, _, _, audio := newCourtroomRig(t)
	room.SetView(ViewHidden)
	room.HandleEvent(Event{Kind: EventMessage, Message: viewTestLine("Phoenix", "first")})
	room.HandleEvent(Event{Kind: EventMessage, Message: viewTestLine("Edgeworth", "second line")})
	room.Update(viewTestStep)
	if room.Scene.Speaker.Visible || room.QueueLen() != 0 || len(audio.blips) != 0 {
		t.Fatalf("a hidden room staged or played something: visible=%v queue=%d blips=%d",
			room.Scene.Speaker.Visible, room.QueueLen(), len(audio.blips))
	}

	room.SetView(ViewAudible)
	if room.Scene.Speaker.Name != "Edgeworth" || room.Phase() != PhaseIdle {
		t.Fatalf("shown again: speaker %q phase %v, want Edgeworth at rest", room.Scene.Speaker.Name, room.Phase())
	}
	if got := room.Scene.VisibleRunes; got != len([]rune("second line")) {
		t.Errorf("shown again with %d letters of the text, want all of it", got)
	}
	if len(audio.blips) != 0 || len(audio.shouts) != 0 {
		t.Errorf("showing the room replayed sound: blips %d shouts %d", len(audio.blips), len(audio.shouts))
	}
}

// Hiding a room in the middle of a message finishes it and stops its sounds; nothing it had queued plays later.
func TestHidingARoomFinishesItsMessage(t *testing.T) {
	room, _, _, audio := newCourtroomRig(t)
	room.HandleEvent(Event{Kind: EventMessage, Message: viewTestLine("Phoenix", "a long line still being typed out")})
	room.HandleEvent(Event{Kind: EventMessage, Message: viewTestLine("Maya", "queued behind it")})
	room.Update(viewTestStep)

	room.SetView(ViewHidden)
	if room.Phase() != PhaseIdle || room.QueueLen() != 0 {
		t.Fatalf("hidden mid-message: phase %v queue %d, want at rest with nothing queued", room.Phase(), room.QueueLen())
	}
	for _, b := range audio.blips {
		if !b.isStopped {
			t.Error("hiding the room left blips playing")
		}
	}
	before := len(audio.blips)
	room.Update(time.Second)
	room.SetView(ViewAudible)
	room.Update(time.Second)
	if len(audio.blips) != before {
		t.Error("the message queued before hiding played after the room came back")
	}
}

// A silent room runs messages in full and makes no sound; turning it audible gives the sounds back.
func TestSilentRoomPlaysNoSound(t *testing.T) {
	room, _, _, audio := newCourtroomRig(t)
	room.SetView(ViewSilent)
	room.HandleEvent(Event{Kind: EventMessage, Message: viewTestLine("Phoenix", "typed in silence")})
	room.Update(viewTestStep)
	if !room.Scene.Speaker.Visible {
		t.Fatal("a silent room must still stage the message")
	}
	room.HandleEvent(Event{Kind: EventMusic, Text: "trial.opus"})
	if len(audio.blips) != 0 || len(audio.music) != 0 {
		t.Fatalf("a silent room made sound: blips %d music %d", len(audio.blips), len(audio.music))
	}
	if room.Scene.MusicTrack != "trial.opus" {
		t.Errorf("a silent room must still record the track, got %q", room.Scene.MusicTrack)
	}
	room.SetView(ViewAudible)
	room.HandleEvent(Event{Kind: EventMusic, Text: "cross.opus"})
	if len(audio.music) != 1 {
		t.Errorf("an audible room must play music again, got %d calls", len(audio.music))
	}
}

// A wiping background that arrives while hidden clears the message that came before it.
func TestHiddenWipeClearsTheEarlierMessage(t *testing.T) {
	room, _, _, _ := newCourtroomRig(t)
	room.SetView(ViewHidden)
	room.HandleEvent(Event{Kind: EventMessage, Message: viewTestLine("Phoenix", "before the wipe")})
	room.HandleEvent(Event{Kind: EventBackground, Text: "gs4", Name: "wit", Wipe: true})
	room.HandleEvent(Event{Kind: EventBackground, Text: "gs4"}) // a later plain change keeps the wipe owed
	room.SetView(ViewAudible)
	if room.Scene.Speaker.Visible {
		t.Error("the message from before the wipe came back on stage")
	}
}

// What the drawing reports reaches the room through Apply: a finished preanim moves the message on to talking.
func TestApplyFinishesThePreanim(t *testing.T) {
	room, sess, _, _ := newCourtroomRig(t)
	setupReadySession(t, sess)
	fields := []string{
		"1", "intro", "Phoenix", "normal", "Take that!", "def", "0",
		"1", // EMOTE_MOD preanim
		"0", "0", "0", "0", "0", "0", "0",
		"", "-1", "", "", "0", "0", "0",
		"0",
	}
	msg, err := protocol.ParseMS(fields, sess.Features, 0)
	if err != nil {
		t.Fatal(err)
	}
	room.HandleEvent(Event{Kind: EventMessage, Message: msg})
	if room.Phase() != PhasePreanim {
		t.Fatalf("phase = %v, want preanim", room.Phase())
	}
	room.Apply(scene.Feedback{})
	room.Update(time.Millisecond)
	if room.Phase() != PhasePreanim {
		t.Fatal("empty feedback ended the preanim")
	}
	room.Apply(scene.Feedback{PreanimDone: true})
	room.Update(time.Millisecond)
	if room.Phase() != PhaseTalking {
		t.Errorf("phase after a finished preanim = %v, want talking", room.Phase())
	}
}
