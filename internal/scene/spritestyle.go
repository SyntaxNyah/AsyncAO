package scene

import "math"

// SpriteStyle is a speaker's transmitted sprite look, carried invisibly in message text; AO2 and webAO don't show it.
type SpriteStyle struct {
	Tint    bool  // multiply the sprite by (R,G,B) — recolour
	R, G, B uint8 // the multiply colour (only meaningful when Tint)
	// Opacity is a percent 1..100 (0 = unset = opaque), floored so a received style can't make a sprite invisible.
	Opacity  uint8
	Glow     bool // additive blend (neon glow)
	Wobble   bool // gentle continuous sway (viewer ReduceMotion can suppress it)
	Spin     bool // slow continuous rotation (viewer ReduceMotion can suppress it)
	HueCycle bool // transmitted rainbow: cycle the tint hue over time
	FlipH    bool // mirror horizontally
	// Invert and Grayscale are per-pixel (SetColorMod can't do them), so the renderer caches a variant texture.
	Invert    bool // negate RGB (keep alpha)
	Grayscale bool // luma-weighted desaturate (keep alpha)
	Sepia     bool // #34 luma → warm brown-tone (keep alpha) — another per-pixel variant
	Posterize bool // #34 quantise each channel to 4 levels (poster / cel-shaded look)
	// Restyle is 0 or a VariantEffect from firstRestyle; it overrides the Invert/Grayscale/Sepia/Posterize bools.
	Restyle uint8
	// Motion is a looping path enum (3 bits at the top of flags2); the viewer's ReduceMotion drops it.
	Motion uint8
	// Path is a drawn loop of 4-bit X/Y bytes on a 16x16 grid centred at 8,8; overrides Motion. ReduceMotion drops it.
	// Fixed array with zeroed unused entries keeps SpriteStyle comparable with ==.
	Path    [MaxPathPoints]uint8
	PathLen uint8
	// Brightness and Scale are percents (0 = 100%); Rotation is a tilt in Rotation*360/256 degrees.
	Brightness uint8
	Scale      uint8
	Rotation   uint8
	// Outline and DropShadow ride a second flags byte only when set, so older clients reading 9 bytes get the rest.
	Outline    bool // a silhouette border around the sprite (white by default, or OutlineR/G/B)
	DropShadow bool // a soft dark silhouette offset down-right
	Glitch     bool // #13 chromatic-aberration + occasional jolt (a digital glitch look)
	// OutlineR/G/B colour the outline; 0,0,0 means white, so pure black isn't available. Others draw white.
	OutlineR, OutlineG, OutlineB uint8
	// PaintSplit (0 = off, else split row as percent from top) paints R/G/B above, Paint2R/G/B below; needs hue paint.
	// Rides the tail; older clients draw one colour.
	PaintSplit                uint8
	Paint2R, Paint2G, Paint2B uint8
	// GlitchMode picks the look; GlitchA/B recolour the ghosts (zero = classic). Older clients draw the classic glitch.
	GlitchMode                   uint8
	GlitchAR, GlitchAG, GlitchAB uint8
	GlitchBR, GlitchBG, GlitchBB uint8
}

// Glitch looks; an unknown value from a newer client decodes as Classic.
const (
	GlitchClassic   uint8 = iota // chromatic fringe + an occasional horizontal jolt (#13's original)
	GlitchHeavy                  // wider fringe, faster shimmer, harder + more frequent jolts
	GlitchTorn                   // horizontal slice tearing during the jolt windows
	GlitchStatic                 // signal loss: fringe jitters on both axes + the sprite flickers
	GlitchEcho                   // trailing ghosts: doubled fringe distance + a faint far echo
	GlitchModeCount              // MUST stay last (UI cycle + decode bound)
)

// Sprite-motion paths: a 3-bit enum, so up to 8 named movements.
const (
	MotionNone     uint8 = iota // no movement (default)
	MotionOrbit                 // circle around the spot
	MotionBounce                // bob up and down
	MotionSway                  // side to side
	MotionDrift                 // a slow figure-8 roam
	MotionShake                 // fast small jitter (vibrate)
	MotionSpiral                // orbit with a pulsing radius (spirals in/out)
	MotionPendulum              // pendulum swing, side to side with a lift at the ends
	MotionCount                 // number of motions, for cycling (fills the 3-bit enum, 0..7)
)

// maxPathPoints stays modest because webAO blips on the run; a path needs 2 points. Length-prefixed, so it can grow.
const MaxPathPoints = 16

// minVisibleOpacity stops anyone posting a nearly invisible sprite at others; clamped at render time.
const MinVisibleOpacity = 25

// Style field bounds (percent ranges; 0 means unset).
const (
	MinStyleBrightness = 20
	MaxStyleBrightness = 200
	MinStyleScale      = 50
	MaxStyleScale      = 150
)

// Active reports whether the style does anything, so the encoder skips it and the blit is unchanged.
func (s SpriteStyle) Active() bool {
	return s.Tint || s.Glow || s.Wobble || s.Spin || s.HueCycle || s.FlipH ||
		s.Invert || s.Grayscale || s.Sepia || s.Posterize || s.Restyle != 0 || s.Motion != 0 || s.PathLen >= 2 || s.Outline || s.DropShadow || s.Glitch ||
		(s.Opacity != 0 && s.Opacity != 100) ||
		(s.Brightness != 0 && s.Brightness != 100) ||
		(s.Scale != 0 && s.Scale != 100) ||
		s.Rotation != 0
}

// VariantEffect is the per-pixel transform the renderer caches a texture for; Invert wins if both are set.
type VariantEffect uint8

const (
	VariantNone VariantEffect = iota
	VariantInvert
	VariantGrayscale
	VariantSepia     // #34: luma → warm brown tone
	VariantPosterize // #34: quantise channels (poster look)
	// VariantSilhouette fills pixels white, tinted behind the sprite for outline and shadow; never from Variant().
	VariantSilhouette
	// Extra looks picked one at a time via SpriteStyle.Restyle; older AsyncAO clients draw the plain sprite.
	VariantRedscale // 6 — monochrome red (luma in the red channel)
	VariantGreenscale
	VariantBluescale
	VariantSolarize  // invert channels above mid — a psychedelic tone-flip
	VariantThreshold // 1-bit black & white
	VariantDuotone   // luma mapped across a fixed two-colour ramp
	VariantWarm      // push warm (more red, less blue)
	VariantCool      // push cool (more blue, less red)
	VariantNeon      // hard contrast punch (vivid)
	VariantInfrared  // false-colour channel rotate
	VariantPixelArt  // #77 mosaic (block-average) + palette quantise → an anime pixel-art look
	VariantCount     // MUST stay last (UI + decode bound)
)

// firstRestyle starts the extra-restyle range; only firstRestyle..VariantCount-1 travel on the wire.
const FirstRestyle = VariantRedscale

// Variant returns the per-pixel variant needed; Restyle wins over the classic bools.
func (s SpriteStyle) Variant() VariantEffect {
	if s.Restyle >= uint8(FirstRestyle) && s.Restyle < uint8(VariantCount) {
		return VariantEffect(s.Restyle)
	}
	switch {
	case s.Invert:
		return VariantInvert
	case s.Grayscale:
		return VariantGrayscale
	case s.Sepia:
		return VariantSepia
	case s.Posterize:
		return VariantPosterize
	default:
		return VariantNone
	}
}

// AlphaMod resolves Opacity to 0..255, treating 0 as opaque and flooring at minVisibleOpacity.
func (s SpriteStyle) AlphaMod() uint8 {
	if s.Opacity == 0 || s.Opacity >= PercentMax {
		return math.MaxUint8
	}
	pct := s.Opacity
	if pct < MinVisibleOpacity {
		pct = MinVisibleOpacity
	}
	return uint8(int(pct) * math.MaxUint8 / PercentMax)
}

// BrightnessPct and ScalePct resolve 0-as-unset and clamp; RotationDeg maps the tilt byte to degrees.
func (s SpriteStyle) BrightnessPct() int {
	return resolvePct(s.Brightness, MinStyleBrightness, MaxStyleBrightness)
}

func (s SpriteStyle) ScalePct() int { return resolvePct(s.Scale, MinStyleScale, MaxStyleScale) }

func (s SpriteStyle) RotationDeg() float64 {
	return float64(int(s.Rotation)) * DegreesPerTurn / RotationSteps
}

func resolvePct(v uint8, lo, hi int) int {
	if v == 0 {
		return PercentMax
	}
	if int(v) < lo {
		return lo
	}
	if int(v) > hi {
		return hi
	}
	return int(v)
}

const (
	PercentMax     = 100 // a style percentage at its neutral value
	RotationSteps  = 256 // the tilt byte covers one full turn
	DegreesPerTurn = 360
)
