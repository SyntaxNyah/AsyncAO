package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/metrics"
)

const (
	perfHUDTestFrames    = 8
	perfHUDTestCallsStep = 7
	perfHUDTestTimeout   = 3 * time.Second
	perfHUDTestPoll      = 10 * time.Millisecond
)

func TestPresentedFrameStats(t *testing.T) {
	const (
		sampleCount = 4
		wantP50     = 2
		refreshHz   = 144
	)
	var app App
	for index := 1; index <= sampleCount; index++ {
		app.NotePresentedFrame(time.Duration(index)*time.Millisecond, refreshHz)
	}
	p50, p99 := app.presentedFrameStats()
	if p50 != wantP50 || p99 != sampleCount {
		t.Fatalf("presented percentiles = %v/%v, want %d/%d", p50, p99, wantP50, sampleCount)
	}
	if app.refreshRate != refreshHz {
		t.Fatalf("refresh rate = %v, want %d", app.refreshRate, refreshHz)
	}
}

func TestPerfHUDFrameValuesAfterSamples(t *testing.T) {
	p := metrics.NewProfiler(metrics.StatsSource{})
	for i := 1; i <= perfHUDTestFrames; i++ {
		d := time.Duration(i) * time.Millisecond
		p.RecordFrame(metrics.FrameSample{InputUpdate: d, LayoutDraw: d, Submit: d, PresentWait: d,
			SDLCalls: uint64(i * perfHUDTestCallsStep)})
	}
	p.Start()
	defer p.Stop()

	deadline := time.Now().Add(perfHUDTestTimeout)
	for {
		if s := p.Latest(); s != nil && s.Frame.Frames > 0 {
			if s.Frame.Frames != perfHUDTestFrames {
				t.Fatalf("sampled %d frames, want %d", s.Frame.Frames, perfHUDTestFrames)
			}
			if s.Frame.InputUpdate.P50 <= 0 || s.Frame.InputUpdate.P99 < s.Frame.InputUpdate.P50 {
				t.Errorf("implausible input timings: %+v", s.Frame.InputUpdate)
			}
			if s.Frame.SDLCalls.P50 == 0 || s.Frame.SDLCalls.P99 < s.Frame.SDLCalls.P50 {
				t.Errorf("implausible SDL call timings: %+v", s.Frame.SDLCalls)
			}
			lines := frameTimingLines(s)
			for _, line := range lines {
				if line == "" {
					t.Error("overlay returned an empty frame-timing line")
				}
			}
			text := strings.Join(lines[:], "\n")
			for _, want := range []string{"input+update", "layout/draw", "SDL submit", "present wait", "SDL calls/frame", "missed refreshes", "vsync fallbacks"} {
				if !strings.Contains(text, want) {
					t.Errorf("overlay %q does not contain %q", text, want)
				}
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("profiler did not publish a frame sample")
		}
		time.Sleep(perfHUDTestPoll)
	}
}
