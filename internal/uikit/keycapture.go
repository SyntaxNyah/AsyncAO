package uikit

// KeyCaptureResult is the completion or cancellation delivered for an armed capture target.
type KeyCaptureResult struct {
	Target    string
	Chord     Chord
	Completed bool
	Cancelled bool
}

// KeyCapture owns the one armed key-binding target.
type KeyCapture struct {
	target string
	armed  bool
}

// Arm makes target the capture recipient; an empty target disarms the capture.
func (c *KeyCapture) Arm(target string) {
	c.target = target
	c.armed = target != ""
}

// Armed reports whether a target is waiting for a chord.
func (c *KeyCapture) Armed() bool { return c.armed }

// Target returns the armed target, or "" when no capture is armed.
func (c *KeyCapture) Target() string {
	if !c.armed {
		return ""
	}
	return c.target
}

// Cancel disarms the capture without consuming input.
func (c *KeyCapture) Cancel() { c.target, c.armed = "", false }

// HandleInput consumes the captured chord, or Escape to cancel only the capture, before layers see input.
// The returned result identifies the armed target so the App can deliver the completion or cancellation.
func (c *KeyCapture) HandleInput(in *Input) KeyCaptureResult {
	if !c.armed {
		return KeyCaptureResult{}
	}
	if in.Esc() {
		target := c.target
		in.TakeEsc()
		c.Cancel()
		return KeyCaptureResult{Target: target, Cancelled: true}
	}
	snapshot := in.captureChord
	if !snapshot.valid {
		return KeyCaptureResult{}
	}
	target := c.target
	in.consumeSnapshot(snapshot)
	c.Cancel()
	return KeyCaptureResult{Target: target, Chord: snapshot.chord, Completed: true}
}
