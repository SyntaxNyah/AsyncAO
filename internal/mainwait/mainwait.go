// Package mainwait measures the waits the main thread makes on other goroutines.
//
// The main thread never waits: it tries a send or receive and comes back next frame. The few waits that are meant,
// such as the bounded first-frame prepare, run through Meter.Wait so that one that overruns its bound is recorded.
package mainwait

import (
	"sync"
	"time"
)

// Threshold is how far a wait may pass its bound before it is recorded.
const Threshold = time.Millisecond

// Record is one wait that overran: where it was made and how long it took.
type Record struct {
	Site   string
	Waited time.Duration
}

// Meter records the overruns of the waits made through it.
type Meter struct {
	mu         sync.Mutex
	total      uint64
	worst      Record
	frameCount int
	frameWorst Record
}

// New returns an empty Meter.
func New() *Meter { return &Meter{} }

// Wait runs wait, a blocking call at the named site that is allowed to take up to bound (0 for none), and records it
// when it took longer than bound plus Threshold.
func (m *Meter) Wait(site string, bound time.Duration, wait func()) {
	started := time.Now()
	wait()
	waited := time.Since(started)
	if waited <= bound+Threshold {
		return
	}
	rec := Record{Site: site, Waited: waited}
	m.mu.Lock()
	m.total++
	m.frameCount++
	if waited > m.worst.Waited {
		m.worst = rec
	}
	if waited > m.frameWorst.Waited {
		m.frameWorst = rec
	}
	m.mu.Unlock()
}

// Totals is how many overruns there have been and the longest of them.
func (m *Meter) Totals() (count uint64, worst Record) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.total, m.worst
}

// EndFrame returns the overruns since the last call and the longest of them, and starts the next frame's count.
func (m *Meter) EndFrame() (count int, worst Record) {
	m.mu.Lock()
	defer m.mu.Unlock()
	count, worst = m.frameCount, m.frameWorst
	m.frameCount, m.frameWorst = 0, Record{}
	return count, worst
}
