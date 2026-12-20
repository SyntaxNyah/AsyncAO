package ui

import (
	"runtime"
	"testing"
	"time"
)

const benchBackgroundStep = 16 * time.Millisecond

// BenchmarkFrameIdle is a settled main-loop pass with nothing due: input advances, Background runs, and no draw starts.
func BenchmarkFrameIdle(b *testing.B) {
	a, cleanup := stageFrameDrivenApp(b)
	defer cleanup()
	settleFrameBenchmark(b, a)
	a.toast.Clear()
	a.RequestFrames(time.Now(), true)
	if pending := a.Scheduler.Pending(); pending != 0 {
		b.Fatalf("the settled fixture still asks for frames: %b", pending)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		now := time.Now()
		a.BeginToolFrames(frameHarnessDt)
		a.ctx.Frame.Begin(frameHarnessDt)
		if a.Scheduler.Due(now) != 0 {
			a.Frame(frameHarnessDt, frameHarnessW, frameHarnessH)
		} else {
			a.Background(frameHarnessDt)
		}
		a.DrawToolWindows()
		a.RequestFrames(now, true)
	}
}

// BenchmarkFrameIdleDrawn is the old whole-draw measurement, kept to price a frame that is actually due.
func BenchmarkFrameIdleDrawn(b *testing.B) {
	a, cleanup := stageFrameDrivenApp(b)
	defer cleanup()
	settleFrameBenchmark(b, a)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		driveFrame(a)
	}
}

// settleFrameBenchmark waits for the font index and stops the test saver before allocation measurement.
func settleFrameBenchmark(t testing.TB, a *App) {
	t.Helper()
	a.d.FontDatabase.Families() // Wait for the index on the setup goroutine, never on a measured frame.
	const quietFramesNeeded = 2
	quiet := 0
	for range frameHarnessApplyFrames {
		driveFrame(a)
		if a.fallbackFontRes.Busy() || a.cjkFontRes.Busy() || a.emojiFontRes.Busy() || a.fontWorkPending() {
			quiet = 0
			runtime.Gosched()
			continue
		}
		quiet++
		if quiet < quietFramesNeeded {
			continue
		}
		if err := a.d.Prefs.Close(); err != nil {
			t.Fatalf("close test preferences: %v", err)
		}
		return
	}
	t.Fatalf("font work did not settle in %d frames", frameHarnessApplyFrames)
}

// BenchmarkBackgroundIdle is the part of the loop that runs without drawing.
func BenchmarkBackgroundIdle(b *testing.B) {
	a, cleanup := stageFrameDrivenApp(b)
	defer cleanup()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a.Background(benchBackgroundStep)
	}
}
