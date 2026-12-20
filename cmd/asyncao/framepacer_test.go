package main

import (
	"testing"
	"time"
)

const (
	framePacerTestRefresh = 10 * time.Millisecond
	framePacerTestSteps   = 4
	framePacerTestSlow    = 20 * time.Millisecond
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
