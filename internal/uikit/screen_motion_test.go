package uikit

import (
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

const (
	motionTestDuration        = 100 * time.Millisecond
	motionTestHalf            = 50 * time.Millisecond
	motionTestQuarterDuration = 25 * time.Millisecond
	motionTestPointer         = 5
	motionTestMidWidth        = 15
	motionTestShadowX         = 5
	motionTestChannel         = 128
	motionTestWarmupFrames    = 10
	motionTestAllocRuns       = 100
)

func (h *screenHarness) beginAt(now time.Time) {
	h.ctx.Frame.Begin(frameHarnessDt)
	h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(now))
}

func (h *screenHarness) hoverAt(now time.Time) {
	h.instance.HandleEvent(h.ctx, &sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: motionTestPointer, Y: motionTestPointer})
	h.beginAt(now)
}

func TestTransitionReachesTarget(t *testing.T) {
	h := newScreenHarness(t, `<screen name="about"><div id="x">A</div></screen>`, `
		#x { color: #000000; transition: color 100ms linear; }
		#x:hover { color: #ff0000; }
	`, nil, paintMeasurer{})
	origin := h.node("x")
	start := time.Unix(10, 0)
	h.hoverAt(start)
	if origin.computed.Color.R != 0 {
		t.Fatalf("transition start red = %d, want 0", origin.computed.Color.R)
	}
	if due, ok := h.instance.NextDue(start); !ok || !due.Equal(start) {
		t.Fatalf("active transition NextDue = %v, %v; want now", due, ok)
	}
	h.beginAt(start.Add(motionTestHalf))
	if origin.computed.Color.R < motionTestChannel-1 || origin.computed.Color.R > motionTestChannel+1 {
		t.Errorf("transition midpoint red = %d, want 128", origin.computed.Color.R)
	}
	h.beginAt(start.Add(motionTestDuration))
	if origin.computed.Color.R != 255 {
		t.Errorf("transition end red = %d, want 255", origin.computed.Color.R)
	}
	if due, ok := h.instance.NextDue(start.Add(motionTestDuration)); ok {
		t.Errorf("finished transition NextDue = %v, want none", due)
	}
}

func TestAnimationFillAndStaticAnimation(t *testing.T) {
	t.Run("fill", func(t *testing.T) {
		h := newScreenHarness(t, `<screen name="about"><div id="x">A</div></screen>`, `
			@keyframes fade { from { opacity: 1; } to { opacity: 0; } }
			#x { opacity: 1; animation: fade 100ms linear 0ms 1 normal both running; }
		`, nil, paintMeasurer{})
		origin := h.node("x")
		start := time.Unix(0, 0)
		h.beginAt(start.Add(motionTestHalf))
		if origin.computed.Opacity < 0.49 || origin.computed.Opacity > 0.51 {
			t.Errorf("animation midpoint opacity = %v, want 0.5", origin.computed.Opacity)
		}
		h.beginAt(start.Add(motionTestDuration))
		if origin.computed.Opacity != 0 {
			t.Errorf("animation fill opacity = %v, want 0", origin.computed.Opacity)
		}
		if due, ok := h.instance.NextDue(start.Add(motionTestDuration)); ok {
			t.Errorf("filled finite animation NextDue = %v, want none", due)
		}
	})
	t.Run("static", func(t *testing.T) {
		h := newScreenHarness(t, `<screen name="about"><div id="x">A</div></screen>`, `
			@keyframes same { from { opacity: 1; } to { opacity: 1; } }
			#x { opacity: 1; animation: same 100ms linear infinite; }
		`, nil, paintMeasurer{})
		if due, ok := h.instance.NextDue(time.Unix(0, 0)); ok {
			t.Errorf("unchanging animation NextDue = %v, want none", due)
		}
		h.beginAt(time.Unix(1, 0))
		if h.instance.paintNeeded {
			t.Error("unchanging animation requested a paint frame")
		}
	})
}

func TestLengthTransitionRelayoutsButShadowDoesNot(t *testing.T) {
	t.Run("length", func(t *testing.T) {
		h := newScreenHarness(t, `<screen name="about"><div id="x">A</div></screen>`, `
			#x { width: 10px; transition: width 100ms linear; }
			#x:hover { width: 20px; }
		`, nil, paintMeasurer{})
		origin := h.node("x")
		start := time.Unix(20, 0)
		h.hoverAt(start)
		revision := origin.layoutRevision
		h.beginAt(start.Add(motionTestHalf))
		if origin.computed.Width.Value != motionTestMidWidth {
			t.Errorf("midpoint width = %v, want 15", origin.computed.Width.Value)
		}
		if origin.layoutRevision == revision {
			t.Error("length transition did not invalidate layout")
		}
	})
	t.Run("shadow", func(t *testing.T) {
		h := newScreenHarness(t, `<screen name="about"><div id="x">A</div></screen>`, `
			#x { width: 20px; height: 20px; box-shadow: 0 0 0 #000000; transition: box-shadow 100ms linear; }
			#x:hover { box-shadow: 10px 0 0 #ffffff; }
		`, nil, paintMeasurer{})
		origin := h.node("x")
		start := time.Unix(30, 0)
		h.hoverAt(start)
		revision := origin.layoutRevision
		h.beginAt(start.Add(motionTestHalf))
		if len(origin.computed.Shadows) != 1 || origin.computed.Shadows[0].OffsetX.Value != motionTestShadowX {
			t.Errorf("midpoint shadow = %+v, want offset 5px", origin.computed.Shadows)
		}
		if origin.layoutRevision != revision {
			t.Error("box-shadow transition invalidated layout")
		}
		if got := h.instance.tree.Boxes[origin.box].Shadows[0].OffsetX; got != motionTestShadowX {
			t.Errorf("paint shadow offset = %v, want 5", got)
		}
	})
}

func TestTransformMotionInterpolatesFromIdentity(t *testing.T) {
	t.Run("transition", func(t *testing.T) {
		h := newScreenHarness(t, `<screen name="about"><div id="x">A</div></screen>`, `
			#x { transition: transform 100ms linear; }
			#x:hover { transform: translate(10px); }
		`, nil, paintMeasurer{})
		origin := h.node("x")
		start := time.Unix(50, 0)
		h.hoverAt(start)
		revision := origin.layoutRevision
		h.beginAt(start.Add(motionTestHalf))
		if len(origin.computed.Transform) != 1 || origin.computed.Transform[0].Lengths[0].Value != motionTestShadowX {
			t.Errorf("midpoint transform = %+v, want translate(5px)", origin.computed.Transform)
		}
		if origin.layoutRevision != revision {
			t.Error("transform transition invalidated layout")
		}
	})
	t.Run("keyframes", func(t *testing.T) {
		h := newScreenHarness(t, `<screen name="about"><div id="x">A</div></screen>`, `
			@keyframes slide { from { transform: none; } to { transform: translate(10px); } }
			#x { animation: slide 100ms linear both; }
		`, nil, paintMeasurer{})
		h.beginAt(time.Unix(0, 0).Add(motionTestHalf))
		transform := h.node("x").computed.Transform
		if len(transform) != 1 || transform[0].Lengths[0].Value != motionTestShadowX {
			t.Errorf("keyframe midpoint transform = %+v, want translate(5px)", transform)
		}
	})
}

func TestAnimationDelayAndFillMode(t *testing.T) {
	h := newScreenHarness(t, `<screen name="about"><div id="x">A</div></screen>`, `
		@keyframes fade { 0% { opacity: 1; } 100% { opacity: 0; } }
		#x { opacity: 1; animation: fade 100ms linear 50ms 2 alternate both; }
	`, nil, paintMeasurer{})
	origin := h.node("x")
	start := time.Unix(0, 0)
	h.beginAt(start.Add(motionTestQuarterDuration))
	if origin.computed.Opacity != 1 {
		t.Errorf("backwards fill opacity = %v, want 1", origin.computed.Opacity)
	}
	h.beginAt(start.Add(motionTestHalf + motionTestDuration))
	if origin.computed.Opacity != 0 {
		t.Errorf("first iteration end opacity = %v, want 0", origin.computed.Opacity)
	}
	h.beginAt(start.Add(motionTestHalf + motionTestDuration + motionTestHalf))
	if opacity := origin.computed.Opacity; opacity < 0.49 || opacity > 0.51 {
		t.Errorf("alternate midpoint opacity = %v, want 0.5", opacity)
	}
	h.beginAt(start.Add(motionTestHalf + motionTestDuration + motionTestDuration))
	if origin.computed.Opacity != 1 {
		t.Errorf("alternate final opacity = %v, want 1", origin.computed.Opacity)
	}
	if due, ok := h.instance.NextDue(start.Add(motionTestHalf + motionTestDuration + motionTestDuration)); ok {
		t.Errorf("finished alternating animation NextDue = %v, want none", due)
	}
}

func TestMotionWarmFramesDoNotAllocate(t *testing.T) {
	tests := []struct{ name, css string }{
		{"opacity", `@keyframes fade { from { opacity: 1; } to { opacity: 0; } } #x { animation: fade 100ms linear infinite alternate; }`},
		{"shadow", `@keyframes shadow { from { box-shadow: 0 0 0 #000000; } to { box-shadow: 10px 0 0 #ffffff; } } #x { width: 20px; height: 20px; animation: shadow 100ms linear infinite alternate; }`},
		{"mixed length", `@keyframes grow { from { width: 10px; } to { width: 50%; } } #x { animation: grow 100ms linear infinite alternate; }`},
		{"matrix transform", `@keyframes morph { from { transform: translate(10px, 20px); } to { transform: scale(2, 3); } } #x { width: 200px; height: 100px; animation: morph 100ms linear infinite alternate; }`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h := newScreenHarness(t, `<screen name="about"><div id="x">A</div></screen>`, test.css, nil, paintMeasurer{})
			now := time.Unix(0, 0)
			for range motionTestWarmupFrames {
				now = now.Add(time.Millisecond)
				h.beginAt(now)
			}
			if allocs := testing.AllocsPerRun(motionTestAllocRuns, func() {
				now = now.Add(time.Millisecond)
				h.beginAt(now)
			}); allocs != 0 {
				t.Errorf("warm motion frames allocated %v times per call", allocs)
			}
		})
	}
}

func TestAnimationPauseResume(t *testing.T) {
	h := newScreenHarness(t, `<screen name="about"><div id="x">A</div></screen>`, `
		@keyframes fade { from { opacity: 1; } to { opacity: 0; } }
		#x { width: 20px; height: 20px; background: #ffffff; opacity: 1; animation: fade 100ms linear paused; }
		#x:hover { animation-play-state: running; }
	`, nil, paintMeasurer{})
	start := time.Unix(40, 0)
	if due, ok := h.instance.NextDue(start); ok {
		t.Fatalf("paused animation NextDue = %v, want none", due)
	}
	h.hoverAt(start)
	if due, ok := h.instance.NextDue(start); !ok || !due.Equal(start) {
		t.Fatalf("resumed animation NextDue = %v, %v; want now", due, ok)
	}
	h.beginAt(start.Add(motionTestHalf))
	if opacity := h.node("x").computed.Opacity; opacity < 0.49 || opacity > 0.51 {
		t.Errorf("resumed midpoint opacity = %v, want 0.5", opacity)
	}
}
