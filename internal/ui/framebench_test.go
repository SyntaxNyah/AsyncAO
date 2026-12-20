package ui

import (
	"runtime"
	"testing"
	"time"
)

const benchBackgroundStep = 16 * time.Millisecond

// BenchmarkFrameIdle is a whole settled frame, every poll and drain included.
func BenchmarkFrameIdle(b *testing.B) {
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
