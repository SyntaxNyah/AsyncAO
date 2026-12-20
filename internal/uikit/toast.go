package uikit

import "time"

// toastShowDuration is how long a transient toast stays up.
const toastShowDuration = 12 * time.Second

// Toast is the one transient message, replaced by each new Show.
type Toast struct {
	line string
	at   time.Time
}

// Show replaces the current line and stamps its arrival.
func (t *Toast) Show(line string, at time.Time) {
	t.line, t.at = line, at
}

// Clear removes the current line.
func (t *Toast) Clear() {
	t.line, t.at = "", time.Time{}
}

// Line returns the current line at now, or empty when no toast is active.
func (t *Toast) Line(now time.Time) string {
	if t.line == "" || now.Sub(t.at) >= toastShowDuration {
		return ""
	}
	return t.line
}
