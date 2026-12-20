package courtroom

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
)

func TestRealizationFieldOnlyWithoutEffect(t *testing.T) {
	room := &Courtroom{ScreenEffects: true}
	room.fireMessageEffects(&protocol.ChatMessage{Effects: "other", Realization: true})
	if room.Scene.Effect.Name != "other" || room.Scene.Effect.Realization {
		t.Errorf("realization field overrode the named effect: %+v", room.Scene.Effect)
	}
	room.fireMessageEffects(&protocol.ChatMessage{Realization: true})
	if room.Scene.Effect.Name != OverlayRealizationEffect || !room.Scene.Effect.Realization {
		t.Errorf("empty effects field did not start realization: %+v", room.Scene.Effect)
	}
}

func TestRealizationFromChatSkinFolder(t *testing.T) {
	room := &Courtroom{ScreenEffects: true}
	room.Chars = charFake{skin: func(string) string { return "chat" }}
	room.Assets = assetFake{effects: func(string) string { return "fx" }}
	room.fireMessageEffects(&protocol.ChatMessage{CharName: "Phoenix", Realization: true})
	if room.Scene.Effect.Folder != "chat" {
		t.Errorf("realization folder = %q, want chat skin", room.Scene.Effect.Folder)
	}
	room.fireMessageEffects(&protocol.ChatMessage{CharName: "Phoenix", Effects: "realization"})
	if room.Scene.Effect.Folder != "fx" {
		t.Errorf("named effect folder = %q, want char.ini effects", room.Scene.Effect.Folder)
	}
}

func TestBackslashFAndFrameRealization(t *testing.T) {
	room := &Courtroom{ScreenEffects: true}
	room.Chars = charFake{skin: func(string) string { return "chat" }}
	room.current = &protocol.ChatMessage{CharName: "Phoenix"}
	room.fireInlineEffect(EffectMark{Kind: EffectFlash})
	if room.Scene.Effect.Name != OverlayRealizationEffect || room.Scene.Effect.Folder != "chat" {
		t.Errorf("inline realization = %+v", room.Scene.Effect)
	}
	gen := room.Scene.Effect.Gen
	room.fireFrameTrigger(frameTrigger{kind: frameEffectRealize})
	if room.Scene.Effect.Gen != gen+1 || room.Scene.Effect.Name != OverlayRealizationEffect {
		t.Errorf("frame realization = %+v, want a new trigger", room.Scene.Effect)
	}
}

func TestInlineRealizationNeed(t *testing.T) {
	room, _, _, _ := newCourtroomRig(t)
	room.SequentialWait = true
	needs := room.messageNeeds(&protocol.ChatMessage{CharName: "Phoenix", Message: `\f`})
	found := false
	for _, need := range needs {
		if need.gate == gateOverlay && need.base == OverlayRealizationEffect {
			found = true
		}
	}
	if !found {
		t.Error("inline realization did not join the message's needs")
	}
	needs = room.messageNeeds(&protocol.ChatMessage{CharName: "Phoenix", Message: `\\f`})
	for _, need := range needs {
		if need.gate == gateOverlay && need.base == OverlayRealizationEffect {
			t.Error("an escaped backslash was read as an inline realization")
		}
	}
}

func TestMissingEffectReleasesMessage(t *testing.T) {
	room := &Courtroom{}
	room.Assets = assetFake{overlay: func(name, folder string) (EffectResolved, bool) {
		return EffectResolved{}, false
	}}
	if !room.needSettled(messageNeed{base: "missing", gate: gateOverlay}) {
		t.Error("a missing effect held the message")
	}
}
