package main

import (
	"testing"
	"time"
)

const (
	framePacerTestRefresh = 10 * time.Millisecond
	framePacerTestSteps   = 4
	framePacerTestSlow    = 20 * time.Millisecond
	framePacerTestWork    = 500 * time.Microsecond
	framePacerTestFrames  = 8
)

func TestFramePacerUsesPresentedRefreshSteps(t *testing.T) {
	now := time.Unix(0, 0)
	vsync := true
	pacer := newFramePacer(framePacerTestRefresh, func() bool { return vsync }, func() time.Time { return now })
	start := pacer.Now()
	for step := 1; step <= framePacerTestSteps; step++ {
		now = now.Add(framePacerTestRefresh)
		pacer.Presented()
		want := start.Add(time.Duration(step) * framePacerTestRefresh)
		if got := pacer.Now(); !got.Equal(want) {
			t.Fatalf("step %d animation time = %v, want %v", step, got, want)
		}
		if got := pacer.Delta(); got != framePacerTestRefresh {
			t.Fatalf("step %d delta = %v, want %v", step, got, framePacerTestRefresh)
		}
	}
}

func TestFramePacerFallsBackToDisplayInterval(t *testing.T) {
	now := time.Unix(0, 0)
	pacer := newFramePacer(framePacerTestRefresh, func() bool { return false }, func() time.Time { return now })
	now = now.Add(framePacerTestSlow)
	pacer.Presented()
	if got := pacer.Delta(); got != framePacerTestRefresh {
		t.Fatalf("fallback delta = %v, want display interval %v", got, framePacerTestRefresh)
	}
}

func TestFramePacerActiveVSyncWaitsAtMostOneRefresh(t *testing.T) {
	for _, hz := range [...]int{60, 144, 180, 240} {
		refresh := time.Second / time.Duration(hz)
		start := time.Unix(0, 0)
		now := start
		pacer := newFramePacer(refresh, func() bool { return true }, func() time.Time { return now })
		for frame := 0; frame < framePacerTestFrames; frame++ {
			// Work starts immediately after the previous Present returned.
			now = now.Add(framePacerTestWork)
			wait := refresh - now.Sub(start)%refresh
			now = now.Add(wait) // fake vsync: Present returns at the next refresh boundary.
			if wait <= 0 || wait > refresh {
				t.Errorf("%d Hz frame %d waited %s, refresh %s", hz, frame, wait, refresh)
				break
			}
			pacer.Presented()
			slept := false
			if pacer.ShouldSleep(true) {
				slept = true
				now = now.Add(refresh)
			}
			if slept {
				t.Errorf("%d Hz frame %d slept before the next vsync wait", hz, frame)
				break
			}
		}
	}
}

func TestFramePacerSleepKeepsIdleAndTimerFallback(t *testing.T) {
	for _, test := range []struct {
		name   string
		vsync  bool
		active bool
		want   bool
	}{
		{name: "idle with vsync", vsync: true, want: true},
		{name: "active without vsync", active: true, want: true},
		{name: "active with vsync", vsync: true, active: true, want: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			now := time.Unix(0, 0)
			pacer := newFramePacer(framePacerTestRefresh, func() bool { return test.vsync }, func() time.Time { return now })
			got := time.Duration(0)
			if pacer.ShouldSleep(test.active) {
				got = framePacerTestRefresh
			}
			if (got > 0) != test.want {
				t.Fatalf("sleep = %v, want sleep %t", got, test.want)
			}
		})
	}
}

func TestCountMissedRefreshes(t *testing.T) {
	const refresh = 10 * time.Millisecond
	for _, test := range []struct {
		wait time.Duration
		want int
	}{
		{wait: refresh, want: 0},
		{wait: refresh + time.Millisecond, want: 1},
		{wait: refresh + refresh, want: 1},
		{wait: refresh + refresh + time.Millisecond, want: 2},
	} {
		if got := countMissedRefreshes(test.wait, refresh); got != test.want {
			t.Errorf("wait %s: missed %d, want %d", test.wait, got, test.want)
		}
	}
}
