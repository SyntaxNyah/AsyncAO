package uikit

import (
	"strings"
	"testing"
	"time"
)

const (
	motionTestHiddenAt         = 60 * time.Millisecond
	motionTestHiddenLater      = 200 * time.Millisecond
	motionTestResumeAt         = 250 * time.Millisecond
	motionTestResumeStep       = 10 * time.Millisecond
	motionTestOpacityMid       = 0.5
	motionTestOpacityTolerance = 0.01
)

func TestNoAnimationNoWake(t *testing.T) {
	h := newScreenHarness(t, `<screen name="about"><div id="x">A</div></screen>`, `#x { opacity: 1; }`, nil, paintMeasurer{})
	if due, ok := h.instance.NextDue(time.Unix(0, 0)); ok {
		t.Fatalf("idle screen NextDue = %v, want no wake", due)
	}
}

func TestInfiniteAnimationPausesWhenHidden(t *testing.T) {
	h := newScreenHarness(t, `<screen name="about"><div id="x" if="!flag">A</div></screen>`, `
		@keyframes fade { from { opacity: 1; } to { opacity: 0; } }
		#x { opacity: 1; animation: fade 100ms linear infinite; }
	`, nil, paintMeasurer{})
	start := time.Unix(0, 0)
	h.beginAt(start.Add(motionTestHalf))
	origin := h.node("x")
	if opacity := origin.computed.Opacity; opacity < motionTestOpacityMid-motionTestOpacityTolerance || opacity > motionTestOpacityMid+motionTestOpacityTolerance {
		t.Fatalf("visible midpoint opacity = %v, want 0.5", opacity)
	}
	h.flag = true
	hiddenAt := start.Add(motionTestHiddenAt)
	h.beginAt(hiddenAt)
	hiddenOpacity := origin.computed.Opacity
	h.beginAt(start.Add(motionTestHiddenLater))
	if origin.computed.Opacity != hiddenOpacity {
		t.Errorf("hidden animation moved from %v to %v", hiddenOpacity, origin.computed.Opacity)
	}
	if due, ok := h.instance.NextDue(start.Add(motionTestHiddenLater)); ok {
		t.Errorf("hidden infinite animation NextDue = %v, want none", due)
	}
	h.flag = false
	resumeAt := start.Add(motionTestResumeAt)
	h.beginAt(resumeAt)
	if origin.computed.Opacity != hiddenOpacity {
		t.Errorf("resume jumped from %v to %v", hiddenOpacity, origin.computed.Opacity)
	}
	h.beginAt(resumeAt.Add(motionTestResumeStep))
	if opacity := origin.computed.Opacity; opacity >= hiddenOpacity {
		t.Errorf("resumed animation did not advance: opacity = %v, hidden %v", opacity, hiddenOpacity)
	}
}

func TestRunningAnimationsCap(t *testing.T) {
	markup := `<screen name="about">` + strings.Repeat(`<div class="x"></div>`, maxRunningAnimations) + `<div id="target" class.active="{flag}">A</div></screen>`
	h := newScreenHarness(t, markup, `
		@keyframes fade { from { opacity: 1; } to { opacity: 0; } }
		.x { animation: fade 100ms linear infinite; }
		#target { opacity: 1; transition: opacity 100ms linear; }
		#target.active { opacity: 0; }
	`, nil, paintMeasurer{})
	if h.instance.motionSlots != maxRunningAnimations {
		t.Fatalf("motion slots = %d, want cap %d", h.instance.motionSlots, maxRunningAnimations)
	}
	h.flag = true
	h.beginAt(time.Unix(1, 0))
	if opacity := h.node("target").computed.Opacity; opacity != 0 {
		t.Errorf("capped transition opacity = %v, want its end value 0", opacity)
	}
	if !h.instance.motionCapNotified {
		t.Error("the cap did not report its notice")
	}
	active := 0
	for _, node := range h.instance.motionNodes {
		if node.motion == nil {
			continue
		}
		for _, animation := range node.motion.animations {
			if animation.active {
				active++
			}
		}
	}
	if active > maxRunningAnimations {
		t.Errorf("active animations = %d, cap %d", active, maxRunningAnimations)
	}
}

func TestFinishedTweenFreesSlot(t *testing.T) {
	h := newScreenHarness(t, `<screen name="about"><div id="x" class.active="{flag}">A</div></screen>`, `
		@keyframes fade { from { opacity: 1; } to { opacity: 0; } }
		#x { opacity: 0; animation: fade 100ms linear 1 normal both; transition: opacity 100ms linear; }
		#x.active { opacity: 1; animation-name: none; }
	`, nil, paintMeasurer{})
	start := time.Unix(0, 0)
	end := start.Add(motionTestDuration)
	h.beginAt(end)
	if h.instance.motionSlots != 0 {
		t.Fatalf("finished animation still holds %d slots", h.instance.motionSlots)
	}
	h.flag = true
	transitionStart := end.Add(time.Millisecond)
	h.beginAt(transitionStart)
	h.beginAt(transitionStart.Add(motionTestHalf))
	if opacity := h.node("x").computed.Opacity; opacity < motionTestOpacityMid-motionTestOpacityTolerance || opacity > motionTestOpacityMid+motionTestOpacityTolerance {
		t.Errorf("new transition after a freed slot opacity = %v, want 0.5", opacity)
	}
	if h.instance.motionSlots != 1 {
		t.Errorf("new transition holds %d slots, want 1", h.instance.motionSlots)
	}
}
