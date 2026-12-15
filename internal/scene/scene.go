package scene

import (
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/theme"
)

// How long the full-screen effects last; the scene counts them down.
const (
	// RealizationFlashDuration approximates do_flash's one-shot animation on stock themes.
	RealizationFlashDuration = 250 * time.Millisecond
	// ScreenshakeDuration approximates do_screenshake's elastic UI wobble.
	ScreenshakeDuration = 350 * time.Millisecond
)

// SlideScene is a pan across a panorama from the last position to the message's, with the last speaker and pair held
// where they stood (courtroom.cpp:3007-3155); the stage eases from origin From to To over Total, and every character
// is paused, as AO2 pauses them.
type SlideScene struct {
	Active      bool
	From, To    int
	Left, Total time.Duration
	Previous    SpriteLayer
	// PreviousPair is the last message's pair, drawn when PreviousPaired, in front of Previous unless PreviousInFront.
	PreviousPair    SpriteLayer
	PreviousPaired  bool
	PreviousInFront bool
}

// SpriteLayer describes one character layer; bases are extension-less URL bases.
type SpriteLayer struct {
	// Name is the character folder, the key client-side position overrides attach to.
	Name        string
	IdleBase    string
	TalkBase    string
	PreanimBase string
	// Active selects which base renders right now.
	Active string
	// PlayOnce means this is the speaker's preanimation, nothing else: drawSprite exempts such layers from the
	// missing-sprite placeholder, so setting it elsewhere would suppress a wanted one.
	PlayOnce bool
	Flip     bool
	// OffsetX/Y are percent of viewport dimensions (-100..100).
	OffsetX, OffsetY int
	// Side is a group member's position, for their own bench; speaker and pair inherit scene.Position.
	Side    string
	Visible bool
	// Style is the transmitted look: the speaker's from this message, a partner's recalled by char id.
	Style SpriteStyle
	// Scaling is this layer's filter, per AO2's per-sprite model; ScalingAuto is settled by the geometry rule.
	Scaling ScalingMode
}

// Scene is the renderer's whole input: plain data, mutated only by Courtroom on the game thread.
type Scene struct {
	Position       string
	BackgroundBase string
	// BackgroundAlts are the background's other names in AO2's order, so a repair asks for the same names.
	BackgroundAlts []string
	DeskBase       string
	ShowDesk       bool
	// SceneryStretch and SceneryScaling are the background design.ini's stretch and scaling; SceneryPanorama says the
	// position sits on a panorama at x SceneryOrigin. They place the background and desk as set_scene does.
	SceneryStretch  bool
	SceneryScaling  ScalingMode
	SceneryPanorama bool
	SceneryOrigin   int
	Slide           SlideScene

	Speaker SpriteLayer
	Pair    SpriteLayer
	// Group holds the extra group-pair members, drawn behind speaker and pair in roster z-order.
	Group          []SpriteLayer
	PairActive     bool
	SpeakerInFront bool

	ShoutBase string // active shout bubble base ("" = none)
	// ShoutFallbackBase is the misc/default bubble for characters with no custom art, as AO2 falls back.
	ShoutFallbackBase string
	ShoutCustom       bool
	// SpeedlinesChain is the zoom overlay candidates, most specific first; the renderer draws the first resident one.
	SpeedlinesChain []string
	// SpeedlinesSide is the zoom side, "" only when not zooming; it maps to the bundled fallback.
	SpeedlinesSide string

	// MusicTrack is the playing track (raw MC text; "" = nothing, stopped or an area transfer).
	MusicTrack string

	// Chat box state.
	ShownameText string
	MessageText  string // full text (markup stripped); VisibleRunes gates the reveal
	VisibleRunes int
	TextColor    int
	// ChatSkinBase is the speaker's chatbox art (char.ini chat=<misc>), "" for the normal box.
	ChatSkinBase string
	// ChatSkinMsgColor and ChatSkinNameColor come from chat_config.ini c0 and courtroom_fonts.ini; false means theme.
	ChatSkinMsgColor  theme.RGB
	ChatSkinMsgHas    bool
	ChatSkinNameColor theme.RGB
	ChatSkinNameHas   bool
	// MessageStyles colors runs of MessageText. MessageRaw keys the raster cache: colors can differ over equal text.
	MessageStyles []StyleRun
	MessageRaw    string
	// MessageEffects tags rune spans of MessageText with an animated effect; empty keeps the plain raster fast path.
	MessageEffects []TextEffectSpan
	// Centered centre-aligns the text (webAO's "~~" prefix, stripped from display).
	Centered bool
	// IsBlankPost marks empty or whitespace text; the UI hides the chatbox. Set in begin() so the box never flashes.
	IsBlankPost bool

	// Full-viewport effects: Update counts these down and the renderer reads the remainders.
	FlashLeft time.Duration
	ShakeLeft time.Duration

	// Overlay is the active effects.ini overlay; fireOverlay sets it, three sites clear it, not message end (canon).
	Overlay SceneOverlay
}
