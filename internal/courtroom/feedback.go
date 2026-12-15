package courtroom

import "github.com/SyntaxNyah/AsyncAO/internal/scene"

// Apply takes what drawing the room's scene reported.
func (c *Courtroom) Apply(fb scene.Feedback) {
	if fb.PreanimStarted {
		c.notifyPreanimStarted(fb.PreanimLength)
	}
	if fb.PreanimDone {
		c.notifyPreanimDone()
	}
	if fb.FrameChanged {
		c.notifyFrameShown(fb.FrameShown)
	}
}
