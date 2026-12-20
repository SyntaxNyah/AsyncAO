package uikit

import (
	"strings"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

func TestKeyCaptureCompletesToArmedTargetAndConsumesChord(t *testing.T) {
	c := NewBareCtx(nil, nil)
	var capture KeyCapture
	capture.Arm("action")
	c.Frame.Begin(0)
	sendChordKey(c, sdl.K_z, sdl.KMOD_CTRL|sdl.KMOD_SHIFT)
	result := capture.HandleInput(c.Input)
	if !result.Completed || result.Cancelled || result.Target != "action" {
		t.Fatalf("capture result = %+v, want completion for action", result)
	}
	if !strings.EqualFold(result.Chord.Key, "z") || !result.Chord.Ctrl || !result.Chord.Shift {
		t.Fatalf("captured chord = %+v, want Ctrl+Shift+Z", result.Chord)
	}
	if capture.Armed() || capture.Target() != "" {
		t.Fatal("completed capture is still armed")
	}
	if _, ok := c.Input.TakeChord(); ok {
		t.Fatal("captured chord remained available for dispatch")
	}
	if result := capture.HandleInput(c.Input); result.Completed || result.Cancelled {
		t.Fatalf("disarmed capture delivered another result: %+v", result)
	}
}

func TestKeyCaptureEscapeCancelsOnlyCapture(t *testing.T) {
	c := NewBareCtx(nil, nil)
	var capture KeyCapture
	capture.Arm("action")
	c.Frame.Begin(0)
	sendChordKey(c, sdl.K_ESCAPE, 0)
	result := capture.HandleInput(c.Input)
	if !result.Cancelled || result.Completed || result.Target != "action" {
		t.Fatalf("Escape result = %+v, want cancellation for action", result)
	}
	if c.Input.Esc() {
		t.Fatal("Escape remained pending after capture cancelled it")
	}
	if capture.Armed() {
		t.Fatal("Escape left capture armed")
	}

	c.Frame.Begin(0)
	sendChordKey(c, sdl.K_ESCAPE, 0)
	if result := capture.HandleInput(c.Input); result.Cancelled || result.Completed {
		t.Fatalf("disarmed capture consumed Escape: %+v", result)
	}
	if !c.Input.Esc() {
		t.Fatal("disarmed capture took Escape away from layers")
	}
}

func TestKeyCaptureIgnoresAltGr(t *testing.T) {
	c := NewBareCtx(nil, nil)
	var capture KeyCapture
	capture.Arm("action")
	c.Frame.Begin(0)
	sendChordKey(c, sdl.K_m, sdl.KMOD_CTRL|sdl.KMOD_ALT)
	if result := capture.HandleInput(c.Input); result.Completed || result.Cancelled {
		t.Fatalf("AltGr completed capture: %+v", result)
	}
	if !capture.Armed() {
		t.Fatal("AltGr disarmed capture")
	}
}
