package main

import (
	"fmt"
	"runtime"
	runtimeMetrics "runtime/metrics"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/mainwait"
	"github.com/SyntaxNyah/AsyncAO/internal/metrics"
)

const (
	hitchThresholdNumerator   = 3
	hitchThresholdDenominator = 2
	hitchLogMaxPerSecond      = 4
	hitchLogWindow            = time.Second

	gcCountMetric = "/sched/pauses/total/gc:seconds"
	gcTimeMetric  = "/cpu/classes/gc/pause:cpu-seconds"
)

const (
	gcCountSample = iota
	gcTimeSample
	gcMetricCount
)

// gcSnapshot is the cumulative GC pause count and wall-clock pause time.
type gcSnapshot struct {
	count    uint64
	duration time.Duration
}

// hitchFrame contains the work and queue state belonging to one presented frame.
type hitchFrame struct {
	total               time.Duration
	inputUpdate         time.Duration
	layoutDraw          time.Duration
	submit              time.Duration
	present             time.Duration
	presentP50          time.Duration
	presentP99          time.Duration
	missedRefreshes     int
	vsyncFallbacks      int
	drawn               bool
	steps               metrics.FrameSteps
	sdlCalls            uint64
	texturesCreated     uint64
	texturesUpdated     uint64
	uploadedBytes       uint64
	rasterResults       uint64
	textRasterResults   uint64
	effectRasterResults uint64
	effectQueue         int
	textQueue           int
	mainWaits           int
	worstWait           mainwait.Record
	screen              string
}

// hitchLogger rate-limits slow-frame lines; its GC source is sampled on every frame.
type hitchLogger struct {
	refresh      time.Duration
	now          func() time.Time
	write        func(string)
	gc           func() gcSnapshot
	windowStart  time.Time
	windowWrites int
}

func newHitchLogger(refresh time.Duration, now func() time.Time, write func(string), gc func() gcSnapshot) *hitchLogger {
	return &hitchLogger{refresh: refresh, now: now, write: write, gc: gc}
}

func (l *hitchLogger) record(frame hitchFrame) {
	var gc gcSnapshot
	if l.gc != nil {
		gc = l.gc()
	}
	if l.refresh <= 0 || frame.total <= l.refresh*hitchThresholdNumerator/hitchThresholdDenominator {
		return
	}
	now := time.Now()
	if l.now != nil {
		now = l.now()
	}
	if l.windowStart.IsZero() || now.Before(l.windowStart) || now.Sub(l.windowStart) >= hitchLogWindow {
		l.windowStart = now
		l.windowWrites = 0
	}
	if l.windowWrites >= hitchLogMaxPerSecond || l.write == nil {
		return
	}
	l.windowWrites++
	step, _ := frame.steps.Worst()
	l.write(fmt.Sprintf("hitch: total=%s input+update=%s layout/draw=%s submit=%s present=%s present-p50=%s present-p99=%s missed-refreshes=%d vsync-fallbacks=%d drawn=%t step=%s screen-compile=%s screen-build=%s restyle=%s layout=%s draw-list=%s prepare=%s paint=%s image-paint=%s text-upload=%s effect-upload=%s asset-upload=%s sdl-calls=%d textures-created=%d textures-updated=%d uploaded-bytes=%d raster-results=%d text-raster-results=%d effect-raster-results=%d effect-queue=%d text-queue=%d gc-pauses=%d gc-pause-total=%s main-waits=%d worst-wait=%s/%s screen=%s",
		frame.total, frame.inputUpdate, frame.layoutDraw, frame.submit, frame.present, frame.presentP50, frame.presentP99,
		frame.missedRefreshes, frame.vsyncFallbacks, frame.drawn, step, frame.steps.ScreenCompile, frame.steps.ScreenBuild, frame.steps.Restyle,
		frame.steps.Layout, frame.steps.DrawList, frame.steps.Prepare, frame.steps.Paint, frame.steps.ImagePaint, frame.steps.TextUpload,
		frame.steps.EffectUpload, frame.steps.AssetUpload, frame.sdlCalls, frame.texturesCreated, frame.texturesUpdated,
		frame.uploadedBytes, frame.rasterResults, frame.textRasterResults, frame.effectRasterResults, frame.effectQueue,
		frame.textQueue, gc.count, gc.duration, frame.mainWaits, frame.worstWait.Site, frame.worstWait.Waited, frame.screen))
}

// runtimeGCMeter reuses its metric samples so reading GC pauses does not allocate per frame.
type runtimeGCMeter struct {
	samples  [gcMetricCount]runtimeMetrics.Sample
	previous gcSnapshot
}

func newRuntimeGCMeter() *runtimeGCMeter {
	meter := &runtimeGCMeter{}
	meter.samples[gcCountSample].Name = gcCountMetric
	meter.samples[gcTimeSample].Name = gcTimeMetric
	meter.previous = meter.read()
	return meter
}

func (m *runtimeGCMeter) read() gcSnapshot {
	runtimeMetrics.Read(m.samples[:])
	var current gcSnapshot
	if m.samples[gcCountSample].Value.Kind() == runtimeMetrics.KindFloat64Histogram {
		histogram := m.samples[gcCountSample].Value.Float64Histogram()
		for _, count := range histogram.Counts {
			current.count += count
		}
	}
	if m.samples[gcTimeSample].Value.Kind() == runtimeMetrics.KindFloat64 {
		// This CPU metric is GOMAXPROCS-scaled; divide it back to pause wall time.
		seconds := m.samples[gcTimeSample].Value.Float64()
		current.duration = time.Duration(seconds * float64(time.Second) / float64(runtime.GOMAXPROCS(0)))
	}
	return current
}

func (m *runtimeGCMeter) delta() gcSnapshot {
	current := m.read()
	var delta gcSnapshot
	if current.count >= m.previous.count {
		delta.count = current.count - m.previous.count
	}
	if current.duration >= m.previous.duration {
		delta.duration = current.duration - m.previous.duration
	}
	m.previous = current
	return delta
}
