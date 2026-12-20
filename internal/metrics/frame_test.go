package metrics

import (
	"testing"
	"time"
)

const (
	frameTestSamples         = 4
	frameTestMedian          = 2
	frameTestNext            = 5
	frameTestExtra           = 2
	frameTestSubmitPhase     = 2
	frameTestPresentPhase    = 3
	frameTestCallsStep       = 10
	frameTestIters           = 1000
	frameTestPhaseDuration   = time.Millisecond
	frameTestMissedTotal     = 10
	frameTestFallbackTotal   = 2
	frameTestFallbackModulus = 2
	frameTestWorkP50         = 9 * frameTestPhaseDuration
	frameTestWorkP99         = 15 * frameTestPhaseDuration
)

func frameTestSample(i int) FrameSample {
	d := time.Duration(i) * frameTestPhaseDuration
	return FrameSample{InputUpdate: d, LayoutDraw: d + frameTestPhaseDuration,
		Submit: d + frameTestSubmitPhase*frameTestPhaseDuration, PresentWait: d + frameTestPresentPhase*frameTestPhaseDuration,
		MissedRefreshes: i, VSyncFallbacks: i % frameTestFallbackModulus, SDLCalls: uint64(i * frameTestCallsStep)}
}

func TestFrameStatsWindow(t *testing.T) {
	h := newFrameHistory()
	for i := 1; i <= frameTestSamples; i++ {
		h.record(frameTestSample(i))
	}
	end := h.sequence()
	got := h.stats(0, end)
	if got.Frames != frameTestSamples {
		t.Fatalf("Frames = %d, want %d", got.Frames, frameTestSamples)
	}
	if got.InputUpdate.P50 != frameTestMedian*frameTestPhaseDuration || got.InputUpdate.P99 != frameTestSamples*frameTestPhaseDuration {
		t.Errorf("input p50/p99 = %s/%s, want 2ms/4ms", got.InputUpdate.P50, got.InputUpdate.P99)
	}
	if got.SDLCalls.P50 != frameTestMedian*frameTestCallsStep || got.SDLCalls.P99 != frameTestSamples*frameTestCallsStep {
		t.Errorf("calls p50/p99 = %d/%d, want 20/40", got.SDLCalls.P50, got.SDLCalls.P99)
	}
	if got.MissedRefreshes != frameTestMissedTotal {
		t.Errorf("missed refreshes = %d, want %d", got.MissedRefreshes, frameTestMissedTotal)
	}
	if got.VSyncFallbacks != frameTestFallbackTotal {
		t.Errorf("vsync fallbacks = %d, want %d", got.VSyncFallbacks, frameTestFallbackTotal)
	}
	if got.Work.P50 != frameTestWorkP50 || got.Work.P99 != frameTestWorkP99 {
		t.Errorf("work p50/p99 = %s/%s, want %s/%s", got.Work.P50, got.Work.P99, frameTestWorkP50, frameTestWorkP99)
	}

	h.record(frameTestSample(frameTestNext))
	next := h.stats(end, h.sequence())
	if next.Frames != 1 || next.InputUpdate.P50 != frameTestNext*frameTestPhaseDuration {
		t.Errorf("next window = %+v, want only the fifth frame", next)
	}
	if next.MissedRefreshes != frameTestNext {
		t.Errorf("next window missed refreshes = %d, want %d", next.MissedRefreshes, frameTestNext)
	}
	if want := frameTestNext % frameTestFallbackModulus; next.VSyncFallbacks != want {
		t.Errorf("next window vsync fallbacks = %d, want %d", next.VSyncFallbacks, want)
	}
}

func TestFrameHistoryCap(t *testing.T) {
	h := newFrameHistory()
	for i := 0; i < frameHistoryCap+frameTestExtra; i++ {
		h.record(frameTestSample(i + 1))
	}
	got := h.stats(0, h.sequence())
	if got.Frames != frameHistoryCap {
		t.Fatalf("retained %d frames, want cap %d", got.Frames, frameHistoryCap)
	}
}

func TestFrameRecordZeroAllocs(t *testing.T) {
	h := newFrameHistory()
	s := frameTestSample(1)
	if allocs := testing.AllocsPerRun(frameTestIters, func() { h.record(s) }); allocs != 0 {
		t.Fatalf("RecordFrame allocated %.2f objects/op, want 0", allocs)
	}
}

func TestFrameStatsDuringRecord(t *testing.T) {
	h := newFrameHistory()
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < frameTestIters; i++ {
			h.record(frameTestSample(i + 1))
		}
	}()
	for i := 0; i < frameTestIters; i++ {
		end := h.sequence()
		got := h.stats(0, end)
		if got.Frames < 0 || got.Frames > frameHistoryCap {
			t.Fatalf("invalid frame count %d", got.Frames)
		}
	}
	<-done
}
