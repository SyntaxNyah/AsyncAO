package platform

import (
	"math"
	"math/bits"
	"sync/atomic"
	"time"
)

// MaxFrameReasons is how many reasons a client can number, one bit each in FrameReasons.
const MaxFrameReasons = 32

// FrameReason is something that needs a frame. The client numbers its own from 0 to MaxFrameReasons-1.
type FrameReason uint8

// FrameReasons is a set of them.
type FrameReasons uint32

// FrameReasonsOf returns the set of the given reasons.
func FrameReasonsOf(reasons ...FrameReason) FrameReasons {
	var set FrameReasons
	for _, r := range reasons {
		set |= 1 << r
	}
	return set
}

// First returns the lowest-numbered reason of a set that is not empty.
func (s FrameReasons) First() FrameReason { return FrameReason(bits.TrailingZeros32(uint32(s))) }

// FrameScheduler decides when the main loop draws and how long it may sleep. Whatever needs a frame says why and from
// when; the user's frame cap then says how soon that can be. Nothing asked means nothing drawn. Request and Invalidate
// are safe from any goroutine, the rest belongs to the main thread. The zero value is ready.
type FrameScheduler struct {
	// Wake ends the main loop's sleep from any goroutine; nil when nothing sleeps. Set before use.
	Wake func()
	// MinGap is a least time between two frames whatever SetLimit says. Set before use.
	MinGap time.Duration

	// at holds the time each reason needs its frame, as ticks; 0 is no request.
	at [MaxFrameReasons]atomic.Int64
	// sleepsUntil is the time the main loop sleeps until, as ticks; 0 while it runs.
	sleepsUntil atomic.Int64
	gap         time.Duration
	isPaused    bool
	last        time.Time
}

// ticksBase makes ticks count on the monotonic clock, which a clock change does not move.
var ticksBase = time.Now()

// ticks is t as nanoseconds, at least 1 since 0 stands for no time.
func ticks(t time.Time) int64 { return max(int64(t.Sub(ticksBase)), 1) }

// Request asks for a frame at the given time, replacing the reason's earlier request; the zero time drops it. So each
// reason has one owner.
func (s *FrameScheduler) Request(reason FrameReason, at time.Time) {
	if at.IsZero() {
		s.at[reason].Store(0)
		return
	}
	s.request(reason, ticks(at))
}

// Invalidate asks for a frame as soon as the cap allows, as what is on screen is out of date.
func (s *FrameScheduler) Invalidate(reason FrameReason) { s.request(reason, 1) }

func (s *FrameScheduler) request(reason FrameReason, at int64) {
	s.at[reason].Store(at)
	if at < s.sleepsUntil.Load() && s.Wake != nil {
		s.Wake()
	}
}

// SetLimit sets the least time between two frames, 0 for none. While paused no frame is due; requests wait.
func (s *FrameScheduler) SetLimit(gap time.Duration, isPaused bool) {
	s.gap, s.isPaused = max(gap, s.MinGap), isPaused
}

// Due returns the reasons to draw now, none if no frame is needed or allowed yet.
func (s *FrameScheduler) Due(now time.Time) FrameReasons {
	if s.isPaused || s.UntilAllowed(now) > 0 {
		return 0
	}
	return s.requestedBy(ticks(now))
}

// Pending returns every reason with a request, whatever its time.
func (s *FrameScheduler) Pending() FrameReasons { return s.requestedBy(math.MaxInt64) }

// Paused reports whether the frame cap currently forbids every frame.
func (s *FrameScheduler) Paused() bool { return s.isPaused }

func (s *FrameScheduler) requestedBy(limit int64) FrameReasons {
	var set FrameReasons
	for i := range s.at {
		if at := s.at[i].Load(); at != 0 && at <= limit {
			set |= 1 << i
		}
	}
	return set
}

// Begin marks a frame starting. Requests whose time has come are done with; later ones stay, and so does one made
// while the frame draws.
func (s *FrameScheduler) Begin(now time.Time) {
	s.last = now
	limit := ticks(now)
	for i := range s.at {
		if at := s.at[i].Load(); at != 0 && at <= limit {
			s.at[i].CompareAndSwap(at, 0)
		}
	}
}

// UntilAllowed is how long the cap still forbids a frame, 0 when it does not.
func (s *FrameScheduler) UntilAllowed(now time.Time) time.Duration {
	if s.last.IsZero() {
		return 0
	}
	return max(s.gap-now.Sub(s.last), 0)
}

// Sleep returns how long the main loop may sleep, at most most, and from here on a request that is due sooner wakes
// it. Call Woke after the sleep.
func (s *FrameScheduler) Sleep(now time.Time, most time.Duration) time.Duration {
	if s.isPaused {
		return most
	}
	// Before the requests are read, so one made meanwhile is either read here or wakes the loop.
	s.sleepsUntil.Store(math.MaxInt64)
	wait := most
	if at, ok := s.soonest(); ok {
		wait = min(most, max(time.Duration(at-ticks(now)), s.UntilAllowed(now), 0))
	}
	s.sleepsUntil.Store(ticks(now.Add(wait)))
	return wait
}

// Woke ends what Sleep started.
func (s *FrameScheduler) Woke() { s.sleepsUntil.Store(0) }

// Next returns the reasons of the soonest request.
func (s *FrameScheduler) Next() FrameReasons {
	at, ok := s.soonest()
	if !ok {
		return 0
	}
	return s.requestedBy(at)
}

func (s *FrameScheduler) soonest() (int64, bool) {
	first := int64(math.MaxInt64)
	for i := range s.at {
		if at := s.at[i].Load(); at != 0 {
			first = min(first, at)
		}
	}
	return first, first != math.MaxInt64
}
