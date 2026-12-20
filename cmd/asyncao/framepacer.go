package main

import "time"

const (
	defaultRefreshHz         = 60
	defaultFrameInterval     = time.Second / defaultRefreshHz
	frameIntervalSmoothOld   = 3
	frameIntervalSmoothNew   = 1
	frameIntervalSmoothTotal = frameIntervalSmoothOld + frameIntervalSmoothNew
)

// framePacer separates the real scheduling clock from the animation clock. Presented intervals drive animation when
// vsync is active; the display interval is the fallback when it is not.
type framePacer struct {
	now            func() time.Time
	vsync          func() bool
	refresh        time.Duration
	lastPresent    time.Time
	presented      time.Duration
	presentedValid bool
	animation      time.Time
}

func newFramePacer(refresh time.Duration, vsync func() bool, now func() time.Time) *framePacer {
	if refresh <= 0 {
		refresh = defaultFrameInterval
	}
	if now == nil {
		now = time.Now
	}
	if vsync == nil {
		vsync = func() bool { return false }
	}
	return &framePacer{now: now, vsync: vsync, refresh: refresh, presented: refresh}
}

// Delta is the amount one presented frame advances animations.
func (p *framePacer) Delta() time.Duration {
	if p.vsync() && p.presented > 0 {
		return p.presented
	}
	return p.refresh
}

// Now is the smoothed animation timestamp supplied to the UI.
func (p *framePacer) Now() time.Time {
	if p.animation.IsZero() {
		p.animation = p.now()
	}
	return p.animation
}

// Presented records a completed present and advances the animation clock by one refresh step.
func (p *framePacer) Presented() {
	now := p.now()
	if !p.lastPresent.IsZero() {
		measured := now.Sub(p.lastPresent)
		if measured > maxFrameDelta {
			measured = maxFrameDelta
		}
		if measured > 0 {
			p.presented = (p.presented*frameIntervalSmoothOld + measured*frameIntervalSmoothNew) / frameIntervalSmoothTotal
			p.presentedValid = true
		}
	}
	p.lastPresent = now
	p.animation = p.Now().Add(p.Delta())
}

// PresentedInterval is the smoothed measured interval for the diagnostics overlay.
func (p *framePacer) PresentedInterval() time.Duration {
	if !p.presentedValid {
		return 0
	}
	return p.presented
}

// RefreshRate is the display rate used by the fallback timer and the overlay.
func (p *framePacer) RefreshRate() float64 { return float64(time.Second) / float64(p.refresh) }

// ShouldSleep reports whether the precise timer is needed instead of a blocking vsync Present.
func (p *framePacer) ShouldSleep(active bool) bool { return !active || !p.vsync() }

// countMissedRefreshes counts whole display intervals Present waited beyond the first one.
func countMissedRefreshes(wait, refresh time.Duration) int {
	if refresh <= 0 || wait <= refresh {
		return 0
	}
	return int((wait - 1) / refresh)
}
