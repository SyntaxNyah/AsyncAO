package ui

import (
	"image"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/scene"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// A live screen-effect overlay must hold the frame pacer up, and must let go when it
// ends. Since v1.55 nothing animates for free: a draw site that moved this frame has to
// SAY so (the census doctrine — count draw sites, never bare state), and an effect that
// never registers plays at whatever the idle knob says. The report was ~10 fps overlays.
//
// This drives the REAL draw site (App.renderViewportZoomed, the one call every stage
// layout goes through) rather than re-calling Viewport.AmbientAnimating itself, because
// a census test that re-implements the census proves nothing about the wiring. Only the
// one-line end-of-frame promotion (frameAnimChrome → drawnAnimChrome, App.Frame's defer)
// is done by hand, because Frame needs a whole screen.

// overlayPace uploads a 2-frame page and stages it as the scene's screen effect.
func overlayPace(t *testing.T, store *render.TextureStore, a *App, base string, delay time.Duration, loop bool) {
	t.Helper()
	dec := &assets.Decoded{
		Frames:   []*image.RGBA{image.NewRGBA(image.Rect(0, 0, 4, 4)), image.NewRGBA(image.Rect(0, 0, 4, 4))},
		Delays:   []time.Duration{delay, delay},
		Animated: true,
		Width:    4, Height: 4,
	}
	if err := store.Upload(base, dec); err != nil {
		t.Fatalf("upload %s: %v", base, err)
	}
	a.activeState().room.Scene.Overlay = scene.SceneOverlay{Base: base, Loop: loop, Gen: a.activeState().room.Scene.Overlay.Gen + 1}
	a.d.Viewport.Update(&a.activeState().room.Scene, 0) // bind the page (fresh frame: the full delay is due)
}

func TestALiveEffectOverlayHoldsTheFrameRate(t *testing.T) {
	ren, cleanup := newCaptureHarness(t)
	defer cleanup()
	store, err := render.NewTextureStoreBudget(ren, 0)
	if err != nil {
		t.Skipf("texture store unavailable: %v", err)
	}
	a := newTestApp(t, fullTestApp, nil)
	a.ctx.Ren = ren
	a.activeState().room = &courtroom.Courtroom{}
	a.d.Viewport = render.NewViewport(store, false)
	a.d.Prefs.Update(func(
		sn *config.
			Settings) {

		sn.
			FPSCapVal =

			60

	})

	a.d.Prefs.Update(func(
		sn *config.
			Settings) {

		sn.
			IdleFPSVal =

			10

	})

	// the reported setting: an idle floor of 10 fps
	a.lastInputAt = time.Now().Add(-time.Hour)
	a.lastMotionAt = a.lastInputAt
	vp := sdl.Rect{X: 0, Y: 0, W: 64, H: 48}

	// Baseline: an empty stage draws and censuses NOTHING (the zero-cost-closed half —
	// a census that reports on a still screen is the idle-CPU-burn bug).
	a.frameAnimChrome = false
	a.renderViewportZoomed(uikit.ID("TestALiveEffectOverlayHoldsTheFrameRate/renderViewportZoomed"), vp)
	if a.frameAnimChrome {
		t.Fatal("a static stage must not report animating")
	}

	// A live LOOPING effect on stage: the draw site reports it.
	overlayPace(t, store, a, "theme://fx-loop", 80*time.Millisecond, true)
	a.frameAnimChrome = false
	a.renderViewportZoomed(uikit.ID("TestALiveEffectOverlayHoldsTheFrameRate/renderViewportZoomed"), vp)
	if !a.frameAnimChrome {
		t.Fatal("a live screen-effect overlay must report animating from its draw site — " +
			"without it the effect plays at the idle rate (the ~10 fps report)")
	}

	// …and the pacer acts on it: no static skip, and the anim-chrome tier, not idle.
	a.drawnAnimChrome = a.frameAnimChrome // App.Frame's end-of-frame promotion
	drawn(a)
	expectFrame(t, a, true, time.Second/60, reasonAnimChrome)

	// The other direction — the release. A ONE-SHOT effect that has played out is a
	// still picture: it must stop holding frames, or an effect leaves the client at
	// full rate for as long as its last frame is displayed.
	overlayPace(t, store, a, "theme://fx-once", 20*time.Millisecond, false)
	for i := 0; i < 10; i++ { // run the clip past its end
		a.d.Viewport.Update(&a.activeState().room.Scene, 20*time.Millisecond)
	}
	a.frameAnimChrome = false
	a.renderViewportZoomed(uikit.ID("TestALiveEffectOverlayHoldsTheFrameRate/renderViewportZoomed"), vp)
	if a.frameAnimChrome {
		t.Error("a finished one-shot overlay must release the census — it is a still picture now")
	}

	// And clearing the effect entirely releases it too.
	a.activeState().room.Scene.Overlay = scene.SceneOverlay{Gen: a.activeState().room.Scene.Overlay.Gen}
	a.d.Viewport.Update(&a.activeState().room.Scene, 0)
	a.frameAnimChrome = false
	a.renderViewportZoomed(uikit.ID("TestALiveEffectOverlayHoldsTheFrameRate/renderViewportZoomed"), vp)
	if a.frameAnimChrome {
		t.Error("with no overlay on stage nothing may report animating")
	}
}

// TestAParkedLoopWakesForAnEffect covers the half a draw-site census structurally
// cannot: a loop asleep on its OS event wait takes no pass at all, so only the requests
// made before decide when a frame comes back.
// Both directions are pinned: the TRIGGER rings immediately (noteOverlayStart, the
// notifyPreanimStarted precedent), and a running clip's next frame is a scheduled wake
// instead of an idle-rate one.
func TestAParkedLoopWakesForAnEffect(t *testing.T) {
	ren, cleanup := newCaptureHarness(t)
	defer cleanup()
	store, err := render.NewTextureStoreBudget(ren, 0)
	if err != nil {
		t.Skipf("texture store unavailable: %v", err)
	}
	a := newTestApp(t, fullTestApp, nil)
	a.ctx.Ren = ren
	a.activeState().room = &courtroom.Courtroom{}
	a.d.Viewport = render.NewViewport(store, false)
	a.d.Prefs.Update(func(
		sn *config.
			Settings) {

		sn.
			IdleFPSVal =

			config.
				FPSOff

	})

	// idle renders OFF: only real deadlines wake
	a.lastInputAt = time.Now().Add(-time.Hour)
	a.lastMotionAt = a.lastInputAt

	// Static stage, no damage: the park is the Background-only housekeeping floor.
	drawn(a)
	if wait, _ := nextFrame(a, true); wait != notSoon {
		t.Fatal("a static stage with idle renders off must schedule NO redraw wake")
	}

	// An effect is TRIGGERED while nothing is drawing — exactly what happens when the
	// room advances from Background. The Gen bump must ring the doorbell.
	a.activeState().room.Scene.Overlay = scene.SceneOverlay{Base: "theme://fx-loop", Loop: true, Gen: 1}
	a.noteOverlayStart()
	if !isDue(a, true) {
		t.Error("an effect trigger seen from Background must mark damage, or the first frame waits " +
			"out a whole idle period (and forever at idle=off)")
	}
	drawn(a) // the frame it asked for

	// With the clip resident and bound, the parked loop must wake for its NEXT frame,
	// at the clip's own cadence — not at the idle knob, which is off here.
	overlayPace(t, store, a, "theme://fx-loop", 80*time.Millisecond, true)
	expectFrame(t, a, true, 80*time.Millisecond, reasonStage)
}
