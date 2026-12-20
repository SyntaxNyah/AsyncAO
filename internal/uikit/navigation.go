package uikit

// Navigation owns the current screen and the one screen Back returns to.
type Navigation[S comparable] struct {
	current     S
	previous    S
	hasCurrent  bool
	hasPrevious bool
}

// NewNavigation returns a navigation state starting at initial.
func NewNavigation[S comparable](initial S) Navigation[S] {
	return Navigation[S]{current: initial, hasCurrent: true}
}

// Current returns the current screen, or the zero screen before the first Go.
func (n *Navigation[S]) Current() S { return n.current }

// Go moves to next, remembering the current screen; selecting the current screen changes nothing.
func (n *Navigation[S]) Go(next S) bool {
	if n.hasCurrent && n.current == next {
		return false
	}
	if n.hasCurrent {
		n.previous, n.hasPrevious = n.current, true
	}
	n.current, n.hasCurrent = next, true
	return true
}

// Back returns to the previous screen and consumes that history entry.
func (n *Navigation[S]) Back() bool {
	if !n.hasPrevious {
		return false
	}
	n.current = n.previous
	var zero S
	n.previous, n.hasPrevious = zero, false
	n.hasCurrent = true
	return true
}
