package render

import (
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/scene"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

const testEffectDelay = 40 * time.Millisecond

type fakeEffect struct {
	sticky   bool
	finishes bool
	delay    time.Duration
	closed   int
}

func (f *fakeEffect) DrawEffect(*sdl.Renderer, sdl.Rect)     {}
func (f *fakeEffect) EffectLayer() int32                     { return EffectLayerOver }
func (f *fakeEffect) EffectStopOnMessage() bool              { return f.sticky }
func (f *fakeEffect) EffectNextDelay() (time.Duration, bool) { return f.delay, f.delay > 0 }
func (f *fakeEffect) EffectUpdate(PresentedTime, sdl.Rect, *scene.Scene) bool {
	return f.finishes
}
func (f *fakeEffect) EffectClose() { f.closed++ }

func TestViewportOwnsRunningEffects(t *testing.T) {
	v := NewViewport(nil, false)
	docs := make([]*fakeEffect, MaxRunningEffects+1)
	for i := range docs {
		docs[i] = &fakeEffect{}
		if got, want := v.StartEffect(docs[i]), i < MaxRunningEffects; got != want {
			t.Fatalf("StartEffect #%d = %v, want %v", i, got, want)
		}
	}
	if !v.StartEffect(docs[0]) || v.RunningEffects() != MaxRunningEffects {
		t.Errorf("starting a running document again must keep one entry, running = %d", v.RunningEffects())
	}
	if docs[MaxRunningEffects].closed != 0 {
		t.Error("a document the cap refused must stay with the caller")
	}
	v.StopEffect(docs[0])
	v.StopEffect(docs[0])
	if docs[0].closed != 1 || v.RunningEffects() != MaxRunningEffects-1 {
		t.Errorf("stop closed %d times, running = %d", docs[0].closed, v.RunningEffects())
	}
	v.ClearEffects()
	if v.RunningEffects() != 0 {
		t.Errorf("running after clear = %d", v.RunningEffects())
	}
	for i, doc := range docs[1:MaxRunningEffects] {
		if doc.closed != 1 {
			t.Errorf("document %d closed %d times after clear", i+1, doc.closed)
		}
	}
}

func TestViewportStopsMessageAndFinishedEffects(t *testing.T) {
	v := NewViewport(nil, false)
	sticky := &fakeEffect{sticky: true}
	timed := &fakeEffect{}
	done := &fakeEffect{finishes: true, sticky: true}
	for _, doc := range []*fakeEffect{sticky, timed, done} {
		v.StartEffect(doc)
	}
	v.UpdateEffects(PresentedTime(time.Now()), sdl.Rect{}, &scene.Scene{})
	if done.closed != 1 || v.RunningEffects() != 2 {
		t.Fatalf("finished closed %d times, running = %d, want 1 and 2", done.closed, v.RunningEffects())
	}
	v.StopMessageEffects()
	if sticky.closed != 1 || timed.closed != 0 || v.RunningEffects() != 1 {
		t.Errorf("message stop: sticky closed %d, timed closed %d, running %d", sticky.closed, timed.closed, v.RunningEffects())
	}
}

func TestViewportReportsEffectDueTime(t *testing.T) {
	v := NewViewport(nil, false)
	if _, ok := v.effectNextDelay(); ok {
		t.Fatal("no effects must report no due time")
	}
	slow := &fakeEffect{delay: 2 * testEffectDelay}
	fast := &fakeEffect{delay: testEffectDelay}
	v.StartEffect(slow)
	v.StartEffect(fast)
	if delay, ok := v.effectNextDelay(); !ok || delay != testEffectDelay {
		t.Fatalf("due = %v, %v, want %v", delay, ok, testEffectDelay)
	}
	v.StopEffect(fast)
	if delay, _ := v.effectNextDelay(); delay != 2*testEffectDelay {
		t.Errorf("after stopping the earlier effect due = %v, want %v", delay, 2*testEffectDelay)
	}
}
