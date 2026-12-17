package ui

import (
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// TestSpriteViewResetsAnimationAndScalingOnSourceChange pins the shared per-source clock and scaling state: a new base
// restarts the loop and clears the scaling cache; a new character on the same base clears scaling but keeps the loop.
func TestSpriteViewResetsAnimationAndScalingOnSourceChange(t *testing.T) {
	now := time.Unix(100, 0)
	env := spriteEnv{now: now}
	var v spriteView

	v.show(env, spriteSource{base: "characters/a/(a)normal"}, false)
	v.animFor, v.animAt = "characters/a/(a)normal", now
	v.scaling = previewScaling{base: "characters/a/(a)normal", char: "A", settled: true}
	if !v.scaling.settled {
		t.Fatal("fixture scaling state missing")
	}

	v.show(env, spriteSource{base: "characters/b/(a)normal"}, false)
	if v.animFor != "" || !v.animAt.IsZero() {
		t.Errorf("new base kept animation clock: for=%q at=%v", v.animFor, v.animAt)
	}
	if v.scaling.settled {
		t.Error("new base kept the previous character's scaling state")
	}

	v.animFor, v.animAt = "characters/b/(a)normal", now
	v.scaling = previewScaling{base: "characters/b/(a)normal", char: "A", settled: true}
	v.show(env, spriteSource{base: "characters/b/(a)normal", char: "B"}, false)
	if v.animFor != "characters/b/(a)normal" {
		t.Errorf("same base with a new character reset the animation clock: for=%q", v.animFor)
	}
	if v.scaling.settled {
		t.Error("new character on the same base kept the old scaling state")
	}
}

// TestSpriteStageRectMatchesHeightBoundFit pins the shared geometry the pair presenter moved onto: height-bound aspect
// fit, centring and percentage offsets.
func TestSpriteStageRectMatchesHeightBoundFit(t *testing.T) {
	stage := sdl.Rect{X: 100, Y: 50, W: 200, H: 150}
	got := spriteStageRect(stage, 256, 192, spriteLayout{offXPct: 25, offYPct: -50})
	want := sdl.Rect{X: 100 + (200-200)/2 + 50, Y: 50 - 75, W: 200, H: 150}
	if got != want {
		t.Errorf("spriteStageRect = %+v, want %+v", got, want)
	}
}
