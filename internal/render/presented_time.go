package render

import "time"

// PresentedTime is a moment on the clock of presented frames. Everything that computes a visual position from time takes
// it, and network and scheduling deadlines stay on time.Time, so the two cannot be mixed by accident.
type PresentedTime time.Time

// Time is the moment as a time.Time, for the arithmetic inside an animation.
func (p PresentedTime) Time() time.Time { return time.Time(p) }

// Sub is the time from q to p.
func (p PresentedTime) Sub(q PresentedTime) time.Duration { return time.Time(p).Sub(time.Time(q)) }

// IsZero reports whether the moment was never set.
func (p PresentedTime) IsZero() bool { return time.Time(p).IsZero() }
