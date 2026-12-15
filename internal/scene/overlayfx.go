package scene

import "time"

// Overlay layer, mirroring theme.OverlayLayer as a uint8 so internal/render need not import internal/theme.
const (
	// OverlayLayerChat is do_effect's else branch; zero so absent, "under" or "beho" land here (courtroom.cpp:3233).
	OverlayLayerChat uint8 = iota
	// OverlayLayerBehind stacks under the speaker sprite.
	OverlayLayerBehind
	// OverlayLayerCharacter stacks over the characters, under the desk.
	OverlayLayerCharacter
	// OverlayLayerOver raises the overlay inside the viewport.
	OverlayLayerOver
)

// SceneOverlay is the active overlay, precomputed once per trigger.
type SceneOverlay struct {
	// Base is the T1 key or URL ("" = no overlay); a cold base draws nothing until its page lands.
	Base string
	// Layer is the overlay's place in the stack (courtroom.cpp:3216-3237).
	Layer uint8
	// Loop wraps forever (cull is then inert, animationlayer.cpp:660-666); Cull hides a finished play-once clip.
	Loop, Cull, Stretch, Flip bool
	// OffsetX/Y are percent of the viewport, copied when the effect declares respect_offset (courtroom.cpp:3251-3267).
	OffsetX, OffsetY int
	// MaxFrameDelay clamps each frame's delay (animationlayer.cpp:281-286); 0 = no clamp.
	MaxFrameDelay time.Duration
	// Scaling is resolved against the user's mode at the draw site (ResolveScalingMode).
	Scaling ScalingMode
	// Gen bumps on every trigger so a repeated effect restarts: animState.reset only fires on a base change.
	Gen uint32
}

func (o SceneOverlay) Active() bool { return o.Base != "" }
