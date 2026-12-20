package metrics

import (
	"math"
	"runtime"
	"slices"
	"sync/atomic"
	"time"
)

const (
	// frameHistoryCap bounds the samples retained between sampler ticks. At a high frame rate the oldest samples in a
	// tick are dropped rather than letting the history grow without limit.
	frameHistoryCap = 256
	p50             = 0.50
)

// FrameSample is the time spent in one presented frame's phases and the renderer calls it made.
type FrameSample struct {
	InputUpdate     time.Duration
	LayoutDraw      time.Duration
	Submit          time.Duration
	PresentWait     time.Duration
	MissedRefreshes int
	SDLCalls        uint64
}

// TimingStats summarizes one duration over the sampler window.
type TimingStats struct {
	P50 time.Duration
	P99 time.Duration
}

// CallStats summarizes one call count over the sampler window.
type CallStats struct {
	P50 uint64
	P99 uint64
}

// FrameStats summarizes the presented frames in one sampler window.
type FrameStats struct {
	Frames          int
	InputUpdate     TimingStats
	LayoutDraw      TimingStats
	Submit          TimingStats
	PresentWait     TimingStats
	MissedRefreshes int
	SDLCalls        CallStats
}

// frameSlot is a seqlock around atomics: the race detector sees every field access, while the frame thread never takes
// a lock or allocates. sequence identifies the ring generation so a reader can detect an evicted sample.
type frameSlot struct {
	write           atomic.Uint64
	sequence        atomic.Uint64
	inputUpdate     atomic.Int64
	layoutDraw      atomic.Int64
	submit          atomic.Int64
	presentWait     atomic.Int64
	missedRefreshes atomic.Int64
	calls           atomic.Uint64
}

// frameHistory is written by the one frame thread and read by the sampler. Record must not be called concurrently.
type frameHistory struct {
	slots [frameHistoryCap]frameSlot
	next  atomic.Uint64
}

func newFrameHistory() *frameHistory { return &frameHistory{} }

func (h *frameHistory) record(s FrameSample) {
	sequence := h.next.Add(1)
	slot := &h.slots[(sequence-1)%frameHistoryCap]
	slot.write.Add(1) // odd while the sample is being replaced.
	slot.sequence.Store(sequence)
	slot.inputUpdate.Store(int64(s.InputUpdate))
	slot.layoutDraw.Store(int64(s.LayoutDraw))
	slot.submit.Store(int64(s.Submit))
	slot.presentWait.Store(int64(s.PresentWait))
	slot.missedRefreshes.Store(int64(s.MissedRefreshes))
	slot.calls.Store(s.SDLCalls)
	slot.write.Add(1) // even once the whole sample is visible.
}

func (h *frameHistory) sequence() uint64 { return h.next.Load() }

// stats returns the samples in (since, end]. The caller fixes end before reading so frames arriving during the sample
// belong to the next window, not to both windows.
func (h *frameHistory) stats(since, end uint64) FrameStats {
	if end <= since {
		return FrameStats{}
	}
	start := since + 1
	if count := end - start + 1; count > frameHistoryCap {
		start = end - frameHistoryCap + 1
	}

	var inputUpdate, layoutDraw, submit, presentWait [frameHistoryCap]int64
	var calls [frameHistoryCap]uint64
	n := 0
	missedRefreshes := 0
	for sequence := start; sequence <= end; sequence++ {
		slot := &h.slots[(sequence-1)%frameHistoryCap]
		read := false
		for !read {
			before := slot.write.Load()
			if before&1 != 0 {
				runtime.Gosched()
				continue
			}
			if slot.sequence.Load() != sequence {
				break // The cap evicted this sample while the sampler was reading.
			}
			s := FrameSample{
				InputUpdate:     time.Duration(slot.inputUpdate.Load()),
				LayoutDraw:      time.Duration(slot.layoutDraw.Load()),
				Submit:          time.Duration(slot.submit.Load()),
				PresentWait:     time.Duration(slot.presentWait.Load()),
				MissedRefreshes: int(slot.missedRefreshes.Load()),
				SDLCalls:        slot.calls.Load(),
			}
			after := slot.write.Load()
			if before != after || after&1 != 0 || slot.sequence.Load() != sequence {
				continue
			}
			inputUpdate[n] = int64(s.InputUpdate)
			layoutDraw[n] = int64(s.LayoutDraw)
			submit[n] = int64(s.Submit)
			presentWait[n] = int64(s.PresentWait)
			missedRefreshes += s.MissedRefreshes
			calls[n] = s.SDLCalls
			n++
			read = true
		}
		if sequence == ^uint64(0) {
			break // Avoid wrapping the loop after the last representable sequence.
		}
	}

	return FrameStats{
		Frames:          n,
		InputUpdate:     timingStats(inputUpdate[:n]),
		LayoutDraw:      timingStats(layoutDraw[:n]),
		Submit:          timingStats(submit[:n]),
		PresentWait:     timingStats(presentWait[:n]),
		MissedRefreshes: missedRefreshes,
		SDLCalls:        callStats(calls[:n]),
	}
}

func timingStats(values []int64) TimingStats {
	if len(values) == 0 {
		return TimingStats{}
	}
	slices.Sort(values)
	return TimingStats{
		P50: time.Duration(values[percentileIndex(len(values), p50)]),
		P99: time.Duration(values[percentileIndex(len(values), p99)]),
	}
}

func callStats(values []uint64) CallStats {
	if len(values) == 0 {
		return CallStats{}
	}
	slices.Sort(values)
	return CallStats{
		P50: values[percentileIndex(len(values), p50)],
		P99: values[percentileIndex(len(values), p99)],
	}
}

// percentileIndex uses the nearest-rank definition, so p50 of 1,2,3,4 is 2 and p99 is 4.
func percentileIndex(n int, q float64) int {
	index := int(math.Ceil(q*float64(n))) - 1
	return max(0, min(index, n-1))
}
