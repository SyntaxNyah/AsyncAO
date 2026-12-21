package ui

import (
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/scene"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

type paceEffect struct {
	delay  time.Duration
	sticky bool
}

func (e *paceEffect) DrawEffect(*sdl.Renderer, sdl.Rect)                             {}
func (e *paceEffect) EffectLayer() int32                                             { return render.EffectLayerOver }
func (e *paceEffect) EffectStopOnMessage() bool                                      { return e.sticky }
func (e *paceEffect) EffectNextDelay() (time.Duration, bool)                         { return e.delay, e.delay > 0 }
func (e *paceEffect) EffectUpdate(render.PresentedTime, sdl.Rect, *scene.Scene) bool { return false }
func (e *paceEffect) EffectClose()                                                   {}

func overlayPace(a *App, delay time.Duration, sticky bool) *paceEffect {
	a.d.Viewport.ClearEffects()
	doc := &paceEffect{delay: delay, sticky: sticky}
	a.d.Viewport.StartEffect(doc)
	return doc
}

func TestALiveEffectHoldsTheFrameRate(t *testing.T) {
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
	a.d.Prefs.Update(func(sn *config.Settings) { sn.FPSCapVal = 60; sn.IdleFPSVal = 10 })
	a.lastInputAt = time.Now().Add(-time.Hour)
	a.lastMotionAt = a.lastInputAt
	vp := sdl.Rect{W: 64, H: 48}

	a.frameAnimChrome = false
	a.renderViewportZoomed(uikit.ID("TestALiveEffectHoldsTheFrameRate/renderViewportZoomed"), vp)
	if a.frameAnimChrome {
		t.Fatal("a static stage must not report animating")
	}
	overlayPace(a, 80*time.Millisecond, true)
	a.frameAnimChrome = false
	a.renderViewportZoomed(uikit.ID("TestALiveEffectHoldsTheFrameRate/renderViewportZoomed"), vp)
	if !a.frameAnimChrome {
		t.Fatal("a live effect must report animating from its draw site")
	}
	a.drawnAnimChrome = a.frameAnimChrome
	drawn(a)
	expectFrame(t, a, true, time.Second/60, reasonAnimChrome)

	once := overlayPace(a, 20*time.Millisecond, false)
	once.delay = 0
	a.frameAnimChrome = false
	a.renderViewportZoomed(uikit.ID("TestALiveEffectHoldsTheFrameRate/renderViewportZoomed"), vp)
	if a.frameAnimChrome {
		t.Error("a finished one-shot effect must release the census")
	}
	a.d.Viewport.ClearEffects()
	a.frameAnimChrome = false
	a.renderViewportZoomed(uikit.ID("TestALiveEffectHoldsTheFrameRate/renderViewportZoomed"), vp)
	if a.frameAnimChrome {
		t.Error("with no effect on stage nothing may report animating")
	}
}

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
	a.d.Prefs.Update(func(sn *config.Settings) { sn.IdleFPSVal = config.FPSOff })
	a.lastInputAt = time.Now().Add(-time.Hour)
	a.lastMotionAt = a.lastInputAt

	drawn(a)
	if wait, _ := nextFrame(a, true); wait != notSoon {
		t.Fatal("a static stage with idle renders off must schedule NO redraw wake")
	}
	a.activeState().room.Scene.Effect = scene.SceneEffect{Name: "loop", Gen: 1}
	a.noteEffectStart()
	if !isDue(a, true) {
		t.Error("an effect trigger seen from Background must mark damage")
	}
	drawn(a)
	overlayPace(a, 80*time.Millisecond, true)
	expectFrame(t, a, true, 80*time.Millisecond, reasonStage)
}
