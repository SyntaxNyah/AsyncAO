package scene

import "time"

// Feedback is what drawing a scene reports back to the room that made it. The drawing returns it instead of calling
// into a room, so it holds no pointer to one, and the report always goes to the room whose scene was drawn.
type Feedback struct {
	// PreanimStarted is set once when a multi-frame one-shot animation begins, PreanimLength being its length, so the
	// fallback timeout doesn't cut it short.
	PreanimStarted bool
	PreanimLength  time.Duration
	// PreanimDone is set when the one-shot animation has played its last frame.
	PreanimDone bool
	// FrameChanged is set when the speaker shows a new source frame, FrameShown, for the networked frame effects
	// (AO2-Client FRAME_* fields).
	FrameChanged bool
	FrameShown   int
}
