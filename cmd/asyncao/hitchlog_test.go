package main

import (
	"strings"
	"testing"
	"time"
)

const (
	hitchTestUnit           = time.Millisecond
	hitchTestRefresh        = 10 * hitchTestUnit
	hitchTestExactThreshold = 15 * hitchTestUnit
	hitchTestSlowFrame      = 16 * hitchTestUnit
	hitchTestCount          = 7
	hitchTestBytes          = 8
	hitchTestGCCount        = 2
	hitchTestGCPause        = 3 * hitchTestUnit
	hitchTestExtraWrites    = 2
	hitchTestIterations     = 100
)

func TestHitchLoggerLogsSlowFrameWithFakeClock(t *testing.T) {
	now := time.Unix(0, 0)
	var lines []string
	logger := newHitchLogger(hitchTestRefresh, func() time.Time { return now }, func(line string) {
		lines = append(lines, line)
	}, func() gcSnapshot {
		return gcSnapshot{count: hitchTestGCCount, duration: hitchTestGCPause}
	})
	logger.record(hitchFrame{total: hitchTestExactThreshold})
	logger.record(hitchFrame{
		total: hitchTestSlowFrame, inputUpdate: hitchTestUnit, layoutDraw: hitchTestUnit,
		submit: hitchTestUnit, present: hitchTestUnit, sdlCalls: hitchTestCount,
		texturesCreated: hitchTestCount, texturesUpdated: hitchTestCount, uploadedBytes: hitchTestBytes,
		rasterResults: hitchTestCount, textRasterResults: hitchTestCount, effectRasterResults: hitchTestCount,
		effectQueue: hitchTestCount, textQueue: hitchTestCount, screen: "about",
	})
	if len(lines) != 1 {
		t.Fatalf("lines = %d, want one slow-frame line: %v", len(lines), lines)
	}
	for _, want := range []string{
		"total=16ms", "input+update=1ms", "layout/draw=1ms", "submit=1ms", "present=1ms",
		"sdl-calls=7", "textures-created=7", "textures-updated=7", "uploaded-bytes=8",
		"raster-results=7", "text-raster-results=7", "effect-raster-results=7",
		"effect-queue=7", "text-queue=7", "gc-pauses=2", "gc-pause-total=3ms", "screen=about",
	} {
		if !strings.Contains(lines[0], want) {
			t.Errorf("line %q does not contain %q", lines[0], want)
		}
	}
}

func TestHitchLoggerRateLimitsWithFakeClock(t *testing.T) {
	now := time.Unix(0, 0)
	writes := 0
	logger := newHitchLogger(hitchTestRefresh, func() time.Time { return now }, func(string) { writes++ }, func() gcSnapshot { return gcSnapshot{} })
	for index := 0; index < hitchLogMaxPerSecond+hitchTestExtraWrites; index++ {
		logger.record(hitchFrame{total: hitchTestSlowFrame})
	}
	if writes != hitchLogMaxPerSecond {
		t.Fatalf("writes in one second = %d, want cap %d", writes, hitchLogMaxPerSecond)
	}
	now = now.Add(hitchLogWindow)
	logger.record(hitchFrame{total: hitchTestSlowFrame})
	if writes != hitchLogMaxPerSecond+1 {
		t.Fatalf("writes after the next second = %d, want %d", writes, hitchLogMaxPerSecond+1)
	}
}

func TestHitchLoggerFastFrameDoesNotAllocate(t *testing.T) {
	logger := newHitchLogger(hitchTestRefresh, func() time.Time { return time.Time{} }, func(string) {
		t.Error("fast frame was logged")
	}, func() gcSnapshot { return gcSnapshot{} })
	frame := hitchFrame{total: hitchTestRefresh}
	if allocs := testing.AllocsPerRun(hitchTestIterations, func() { logger.record(frame) }); allocs != 0 {
		t.Fatalf("fast frame allocated %.2f objects/op, want 0", allocs)
	}
}

func TestRuntimeGCMeterDeltaDoesNotAllocate(t *testing.T) {
	meter := newRuntimeGCMeter()
	meter.delta()
	if allocs := testing.AllocsPerRun(hitchTestIterations, func() { _ = meter.delta() }); allocs != 0 {
		t.Fatalf("GC metric read allocated %.2f objects/op, want 0", allocs)
	}
}
