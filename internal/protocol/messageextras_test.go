package protocol

import (
	"strings"
	"testing"
	"time"
)

// The MEX goes out directly in front of its MS, in FantaCode also on a JSON connection.
func TestMEXGoesRightBeforeItsMessage(t *testing.T) {
	conn, _, got := playersServer(t)
	features := ParseFeatures([]string{FeatureCCCCIC, FeatureMessageExtras})
	msg := OutgoingMS{DeskMod: DeskShow, PreEmote: "-", CharName: "Phoenix", Emote: "normal", Message: "Hold it!",
		Side: "def", EmoteMod: EmoteModIdle, PairWith: UnpairedCharID, Look: "glow", TextEffects: "0.4.wave"}
	for _, json := range []bool{false, true} {
		conn.SetJSONMode(json)
		if err := conn.Send(msg.Packet(features)); err != nil {
			t.Fatal(err)
		}
		expectFrame(t, got, "MEX#glow#0.4.wave#%")
		select {
		case frame := <-got:
			if !strings.Contains(frame, "Hold it!") {
				t.Fatalf("after the MEX came %q", frame)
			}
		case <-time.After(playersTestWait):
			t.Fatal("no message after the MEX")
		}
	}
}

func TestNoMEXWhenNothingToSay(t *testing.T) {
	msg := OutgoingMS{Message: "Hi", Look: "glow"}
	if p := msg.Packet(ParseFeatures(nil)); p.before != nil {
		t.Error("a MEX for a server without it")
	}
	msg.Look = ""
	if p := msg.Packet(ParseFeatures([]string{FeatureMessageExtras})); p.before != nil {
		t.Error("a MEX with nothing in it")
	}
}
