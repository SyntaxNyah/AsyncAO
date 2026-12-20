// Package metrics implements the cold-load report and the 1 Hz runtime sampler for the debug HUD and --debug.
package metrics

import (
	"runtime/metrics"
	"sync/atomic"
	"time"
)

const (
	SampleInterval = 1 * time.Second

	heapBytesMetric  = "/memory/classes/heap/objects:bytes"
	totalBytesMetric = "/memory/classes/total:bytes"
	gcPausesMetric   = "/sched/pauses/total/gc:seconds"

	p99 = 0.99
)

// StatsSource pulls counters from the engine; any field may be nil.
type StatsSource struct {
	CacheHits   func() (hits, misses int64)
	NetRequests func() (requests, cached404s int64)
}

// Sample is one 1 Hz snapshot.
type Sample struct {
	When         time.Time
	HeapBytes    uint64
	TotalBytes   uint64
	GCPauseP99   time.Duration
	CacheHitRate float64 // 0..1; NaN-free (0 when no traffic)
	Probes       int64
	Cached404s   int64
	Frame        FrameStats
}

// Profiler runs the sampler goroutine and formats reports.
type Profiler struct {
	source StatsSource

	latest  atomic.Pointer[Sample]
	stop    chan struct{}
	done    chan struct{}
	started atomic.Bool

	frames    *frameHistory
	frameMark uint64 // sampler-thread-only: the last sequence included in a Sample.
}

// NewProfiler builds a profiler over the given sources.
func NewProfiler(source StatsSource) *Profiler {
	return &Profiler{
		source: source,
		stop:   make(chan struct{}),
		done:   make(chan struct{}),
		frames: newFrameHistory(),
	}
}

// Start launches the 1 Hz sampler goroutine (idempotent).
func (p *Profiler) Start() {
	if !p.started.CompareAndSwap(false, true) {
		return
	}
	go p.loop()
}

// Stop halts the sampler.
func (p *Profiler) Stop() {
	if !p.started.Load() {
		return
	}
	close(p.stop)
	<-p.done
}

// Latest returns the most recent sample (nil before the first tick).
func (p *Profiler) Latest() *Sample {
	return p.latest.Load()
}

// RecordFrame adds one drawn frame to the sampler window. It is called by the frame thread and allocates nothing.
func (p *Profiler) RecordFrame(s FrameSample) { p.frames.record(s) }

func (p *Profiler) loop() {
	defer close(p.done)
	ticker := time.NewTicker(SampleInterval)
	defer ticker.Stop()
	samples := runtimeSampleDescriptions()
	for {
		select {
		case <-p.stop:
			return
		case <-ticker.C:
			p.latest.Store(p.sample(samples))
		}
	}
}

func runtimeSampleDescriptions() []metrics.Sample {
	return []metrics.Sample{
		{Name: heapBytesMetric},
		{Name: totalBytesMetric},
		{Name: gcPausesMetric},
	}
}

func (p *Profiler) sample(samples []metrics.Sample) *Sample {
	metrics.Read(samples)
	s := &Sample{When: time.Now()}
	if samples[0].Value.Kind() == metrics.KindUint64 {
		s.HeapBytes = samples[0].Value.Uint64()
	}
	if samples[1].Value.Kind() == metrics.KindUint64 {
		s.TotalBytes = samples[1].Value.Uint64()
	}
	if samples[2].Value.Kind() == metrics.KindFloat64Histogram {
		s.GCPauseP99 = histogramQuantile(samples[2].Value.Float64Histogram(), p99)
	}
	if p.source.CacheHits != nil {
		hits, misses := p.source.CacheHits()
		if total := hits + misses; total > 0 {
			s.CacheHitRate = float64(hits) / float64(total)
		}
	}
	if p.source.NetRequests != nil {
		s.Probes, s.Cached404s = p.source.NetRequests()
	}
	end := p.frames.sequence()
	s.Frame = p.frames.stats(p.frameMark, end)
	p.frameMark = end
	return s
}

func histogramQuantile(h *metrics.Float64Histogram, q float64) time.Duration {
	if h == nil || len(h.Counts) == 0 {
		return 0
	}
	var total uint64
	for _, c := range h.Counts {
		total += c
	}
	if total == 0 {
		return 0
	}
	target := uint64(float64(total) * q)
	var cumulative uint64
	for i, c := range h.Counts {
		cumulative += c
		if cumulative >= target {
			// Bucket i spans Buckets[i]..Buckets[i+1] in seconds.
			upper := h.Buckets[i+1]
			return time.Duration(upper * float64(time.Second))
		}
	}
	return time.Duration(h.Buckets[len(h.Buckets)-1] * float64(time.Second))
}
