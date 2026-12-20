package platform

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const (
	testStage FrameReason = iota
	testDamage
	testClock
)

const (
	frame60  = time.Second / 60
	testMost = 500 * time.Millisecond
)

// frameRig runs a loop like the client's on a made-up clock.
type frameRig struct {
	FrameScheduler
	now    time.Time
	frames int
}

func newFrameRig() *frameRig { return &frameRig{now: time.Now()} }

// run passes d in the loop's own sleeps. each runs where the client asks for its frames, and passes counts the passes.
func (r *frameRig) run(d time.Duration, each func()) (passes int) {
	end := r.now.Add(d)
	for r.now.Before(end) {
		passes++
		if r.Due(r.now) != 0 {
			r.Begin(r.now)
			r.frames++
		}
		each()
		wait := min(r.Sleep(r.now, testMost), end.Sub(r.now))
		r.Woke()
		r.now = r.now.Add(max(wait, time.Microsecond))
	}
	return passes
}

func TestNothingAskedDrawsNothing(t *testing.T) {
	r := newFrameRig()
	passes := r.run(time.Minute, func() {})
	if r.frames != 0 {
		t.Errorf("%d frames in an idle minute, want none", r.frames)
	}
	if want := int(time.Minute / testMost); passes != want {
		t.Errorf("%d passes in an idle minute, want %d", passes, want)
	}
}

func TestInvalidateDrawsOnce(t *testing.T) {
	r := newFrameRig()
	r.Invalidate(testDamage)
	r.run(time.Second, func() {})
	if r.frames != 1 {
		t.Errorf("%d frames for one change, want 1", r.frames)
	}
}

func TestAChangeWhileDrawingGetsItsOwnFrame(t *testing.T) {
	r := newFrameRig()
	r.Invalidate(testDamage)
	r.Begin(r.now)
	r.Invalidate(testDamage)
	if r.Due(r.now) != FrameReasonsOf(testDamage) {
		t.Error("a change made during a frame was lost")
	}
}

func TestTheCapHoldsBackConstantRequests(t *testing.T) {
	r := newFrameRig()
	r.SetLimit(time.Second/5, false)
	r.run(10*time.Second, func() { r.Invalidate(testDamage) })
	if r.frames != 50 {
		t.Errorf("%d frames in 10 s at a cap of 5 a second, want 50", r.frames)
	}
}

func TestMinGapHoldsWithNoCap(t *testing.T) {
	r := newFrameRig()
	r.MinGap = time.Second / 50
	r.SetLimit(0, false)
	r.run(time.Second, func() { r.Invalidate(testDamage) })
	if r.frames != 50 {
		t.Errorf("%d frames in a second, want 50", r.frames)
	}
}

func TestPausedReportsTheFrameCapPause(t *testing.T) {
	var s FrameScheduler
	if s.Paused() {
		t.Fatal("a new scheduler is paused")
	}
	s.SetLimit(0, true)
	if !s.Paused() {
		t.Fatal("the cap pause was not reported")
	}
	s.SetLimit(0, false)
	if s.Paused() {
		t.Fatal("the scheduler stayed paused after the cap resumed")
	}
}

// An animation asks for the time of its next picture, so it runs at its own speed and the loop sleeps in between.
func TestAnAnimationRunsAtItsOwnSpeed(t *testing.T) {
	r := newFrameRig()
	const each = 80 * time.Millisecond
	start := r.now
	passes := r.run(8*time.Second, func() {
		shown := r.now.Sub(start) / each
		r.Request(testStage, start.Add((shown+1)*each))
	})
	if r.frames < 99 || r.frames > 100 {
		t.Errorf("%d frames for 100 pictures", r.frames)
	}
	if passes > 2*r.frames+2 {
		t.Errorf("%d passes for %d frames: the loop did not sleep", passes, r.frames)
	}
}

// After a long stop a late request is one frame, not one for every time that passed.
func TestNoBurstAfterAStop(t *testing.T) {
	r := newFrameRig()
	r.Request(testStage, r.now.Add(frame60))
	r.now = r.now.Add(time.Hour)
	r.run(time.Second, func() {})
	if r.frames != 1 {
		t.Errorf("%d frames after a stop, want 1", r.frames)
	}
}

func TestPausedDrawsNothingAndForgetsNothing(t *testing.T) {
	r := newFrameRig()
	r.SetLimit(0, true)
	r.Invalidate(testDamage)
	passes := r.run(10*time.Second, func() {})
	if r.frames != 0 {
		t.Errorf("%d frames while paused", r.frames)
	}
	if want := int(10 * time.Second / testMost); passes != want {
		t.Errorf("%d passes while paused, want %d: a waiting request must not keep the loop awake", passes, want)
	}
	r.SetLimit(0, false)
	if r.Due(r.now) == 0 {
		t.Error("the change made while paused was lost")
	}
}

func TestBeginKeepsLaterRequests(t *testing.T) {
	r := newFrameRig()
	r.Invalidate(testDamage)
	r.Request(testClock, r.now.Add(time.Second))
	r.Begin(r.now)
	if got := r.Pending(); got != FrameReasonsOf(testClock) {
		t.Errorf("pending after a frame = %b, want the clock's", got)
	}
	r.Request(testClock, time.Time{})
	if got := r.Pending(); got != 0 {
		t.Errorf("pending = %b after the request was dropped", got)
	}
}

func TestFirstIsTheLowestReason(t *testing.T) {
	if got := FrameReasonsOf(testClock, testDamage).First(); got != testDamage {
		t.Errorf("first = %d, want %d", got, testDamage)
	}
}

func TestOnlyASoonerRequestWakesTheLoop(t *testing.T) {
	woken := 0
	s := FrameScheduler{Wake: func() { woken++ }}
	now := time.Now()
	s.Invalidate(testDamage)
	if woken != 0 {
		t.Error("woke a loop that was not asleep")
	}
	s.Begin(now)
	s.Sleep(now, testMost)
	s.Request(testClock, now.Add(time.Minute))
	if woken != 0 {
		t.Error("woke the loop for a frame it would have been awake for")
	}
	s.Invalidate(testDamage)
	if woken != 1 {
		t.Errorf("woken %d times for a change while asleep, want 1", woken)
	}
	s.Woke()
	s.Invalidate(testDamage)
	if woken != 1 {
		t.Error("woke a loop that was already awake")
	}
}

// A request made at any moment from another goroutine is seen by Sleep or wakes it.
func TestNoRequestIsMissed(t *testing.T) {
	const changes = 2000
	wake := make(chan struct{}, 1)
	s := FrameScheduler{Wake: func() {
		select {
		case wake <- struct{}{}:
		default:
		}
	}}
	var made, drawn atomic.Int64
	var producer sync.WaitGroup
	producer.Go(func() {
		for range changes {
			seen := drawn.Load()
			made.Add(1)
			s.Invalidate(testDamage)
			for drawn.Load() == seen {
				time.Sleep(time.Microsecond)
			}
		}
	})
	for made.Load() < changes || drawn.Load() < made.Load() {
		now := time.Now()
		if s.Due(now) != 0 {
			s.Begin(now)
			drawn.Store(made.Load())
			continue
		}
		if wait := s.Sleep(now, time.Minute); wait > 0 {
			select {
			case <-wake:
			case <-time.After(wait):
				t.Fatal("slept through a request")
			}
		}
		s.Woke()
	}
	producer.Wait()
}

func TestSchedulingAllocatesNothing(t *testing.T) {
	r := newFrameRig()
	if got := testing.AllocsPerRun(100, func() {
		r.Invalidate(testDamage)
		r.Request(testClock, r.now.Add(time.Second))
		_ = r.Due(r.now)
		r.Begin(r.now)
		r.Sleep(r.now, testMost)
		r.Woke()
	}); got != 0 {
		t.Errorf("%.0f allocations a pass, want 0", got)
	}
}
