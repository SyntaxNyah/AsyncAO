package main

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

func TestStationaryMotionDoesNotDraw(t *testing.T) {
	motion := &sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION}
	if !isStationaryMotion(motion, true) {
		t.Error("motion that left the pointer in place should not draw")
	}
	if isStationaryMotion(motion, false) {
		t.Error("motion that moved the pointer should draw")
	}
	if isStationaryMotion(&sdl.KeyboardEvent{Type: sdl.KEYDOWN}, true) {
		t.Error("a key press should draw whatever the pointer did")
	}
}
