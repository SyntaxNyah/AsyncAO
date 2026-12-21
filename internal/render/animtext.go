package render

import (
	"math"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/text"
)

// Animated chat text: glyph runs moved and tinted per rune each frame, deterministic in the clock so replays match.

// Text effects; the wire codec and the renderer share these values.
const (
	EffectNone uint8 = iota
	EffectShake
	EffectWave
	EffectRainbow
	// Must stay in the same order and values as courtroom.TextEffect*; motion effects first, then colour.
	EffectBounce
	EffectSway
	EffectShiver
	EffectWobble
	EffectTremble
	EffectFloat
	EffectPulse
	EffectGradient
	EffectBlink
	EffectSparkle
)

// EffectSpan marks Len runes from Start, an index into the clean visible text; gaps are EffectNone.
type EffectSpan struct {
	Start  int
	Len    int
	Effect uint8
}

// EffectAnimates reports whether e changes on the clock; it must agree with Draw's switch.
func EffectAnimates(e uint8, reduceMotion bool) bool {
	if reduceMotion {
		return false
	}
	return e != EffectNone && e != EffectGradient
}

// FontResolver returns the face for rune r at clean index gi; ok is false when the base face draws it.
type FontResolver func(gi int, r rune) (face text.Style, ok bool)

// animSegment is one same-face stretch of one line: its run, where it starts in the line and on the shared baseline.
type animSegment struct {
	run   *text.Run
	x     int32
	yOff  int32 // ascent - face ascent: drop shorter faces to the shared baseline
	line  int32
	first int // global index of the segment's first rune
}

// AnimatedText is the per-rune layout of a message with at least one effect; Draw doesn't allocate.
type AnimatedText struct {
	sys      *text.System
	segments []animSegment
	effects  []uint8     // per rune
	colors   []sdl.Color // per rune
	lineH    int32
	lines    int32
	total    int
	// timeAnimated is precomputed so Animates is a field read per frame.
	timeAnimated bool
	// chainGen is the font-chain generation at layout; tiers load lazily, so older lines must re-raster.
	chainGen int
	// paintRune is Draw's per-rune paint, made once so a draw makes no closure; clock, reduceMotion and first are what it
	// reads for the segment being drawn.
	paintRune    func(local int) text.GlyphPaint
	clock        float64
	reduceMotion bool
	first        int
}

// ChainGen reports the font-chain generation, so the chatbox can rebuild a message once a lazily loaded tier lands.
func (at *AnimatedText) ChainGen() int { return at.chainGen }

// Animates reports whether a later clock draws differently; if so the draw must call NoteAnimating or effects freeze.
func (at *AnimatedText) Animates(reduceMotion bool) bool {
	return !reduceMotion && at.timeAnimated
}

// Effect tuning: small and gentle so the text stays readable.
const (
	shakeAmpPx     = 1.6
	shakeFreqHz    = 21.0
	shakeRunePhase = 1.7  // radians of rattle phase per rune
	shakeYFreqMul  = 1.37 // y rattles at an incommensurate multiple of x
	waveAmpPx      = 2.6
	waveSpeedHz    = 4.4
	waveRunePhase  = 0.55 // radians of wave phase per rune (the crest travels along the word)
	rainbowDegSec  = 95.0 // hue degrees per second
	rainbowDegRune = 16.0 // hue degrees per rune (a band sliding across the word)
	rainbowSat     = 0.85

	bounceAmpPx      = 3.0
	bounceFreqHz     = 3.0
	bounceRunePhase  = 0.6 // radians of hop phase per rune (the hop travels along the word)
	swayAmpPx        = 2.4
	swaySpeedHz      = 3.6
	swayRunePhase    = 0.5
	shiverAmpPx      = 1.2
	shiverFreqHz     = 30.0
	shiverRunePhase  = 2.4
	wobbleAmpPx      = 1.8
	wobbleSpeedHz    = 1.6
	wobbleRunePhase  = 0.9
	trembleAmpPx     = 1.1
	trembleFreqHz    = 27.0
	trembleRunePhase = 2.1
	floatAmpPx       = 2.0
	floatSpeedHz     = 0.9 // slow, synchronised (no per-rune phase)
	pulseFreqHz      = 2.2
	pulseRunePhase   = 0.35
	pulseFloor       = 0.60 // dimmest brightness factor (stays readable)
	gradientDegRune  = 26.0 // hue degrees per rune for the static colour band
	gradientSat      = 0.85
	blinkFreqHz      = 2.6
	blinkFloor       = 0.35 // off-phase brightness (dim, not black — still legible)
	sparkleFreqHz    = 1.3  // twinkle rate per glyph
	sparkleRunePhase = 1.7  // desync each glyph's twinkle
	sparkleSharp     = 6.0  // higher = briefer, sharper flashes
)

// RasterizeAnimated lays text out as one run per same-face stretch of each line, indexed by global rune index; once per
// message.
func RasterizeAnimated(sys *text.System, base text.Style, str string, spans []EffectSpan, colors []sdl.Color, wrapW int32, resolve FontResolver, chainGen int) *AnimatedText {
	at := &AnimatedText{sys: sys, lineH: lineSpacing(sys, base), chainGen: chainGen}
	at.paintRune = at.paint
	runes := []rune(str)
	// Resolve each rune's face once, so wrap, pen and baseline follow the faces that cover it, as in emoji.go.
	faces := make([]text.Style, len(runes))
	for gi, r := range runes {
		faces[gi] = base
		if resolve != nil {
			if face, ok := resolve(gi, r); ok {
				faces[gi] = face
			}
		}
	}
	// A CJK or emoji face is taller, so one font's height would clip it; yOff drops each to the shared baseline.
	var ascent int32
	for i, f := range faces {
		if i > 0 && f == faces[i-1] {
			continue
		}
		at.lineH = max(at.lineH, lineSpacing(sys, f))
		ascent = max(ascent, faceAscent(sys, f))
	}
	at.effects = make([]uint8, len(runes))
	at.colors = make([]sdl.Color, len(runes))
	for gi := range runes {
		at.effects[gi] = effectAt(gi, spans)
		at.colors[gi] = colorAt(gi, colors)
		if EffectAnimates(at.effects[gi], false) {
			at.timeAnimated = true // rune-accurate: a span past the visible text can't hold frames
		}
	}
	for li, lr := range wrapMeasured(measureRunes(sys, faces, runes).width, runes, wrapW) {
		var runBase int32
		for gi := lr.start; gi < lr.end; {
			rj := gi + 1
			for rj < lr.end && faces[rj] == faces[gi] { // maximal same-face run
				rj++
			}
			if run := sys.Shape(string(runes[gi:rj]), faces[gi]); run != nil {
				at.segments = append(at.segments, animSegment{run: run, x: runBase, yOff: ascent - faceAscent(sys, faces[gi]), line: int32(li), first: gi})
				runBase += int32(run.Metrics().Width) // advance past the whole run
				at.lines = int32(li) + 1
			}
			gi = rj
		}
	}
	at.total = len(runes)
	return at
}

func effectAt(gi int, spans []EffectSpan) uint8 {
	for i := range spans {
		if gi >= spans[i].Start && gi < spans[i].Start+spans[i].Len {
			return spans[i].Effect
		}
	}
	return EffectNone
}

// colorAt returns gi's base colour: white when colors is empty, the last colour past the end.
func colorAt(gi int, colors []sdl.Color) sdl.Color {
	if len(colors) == 0 {
		return glyphWhite
	}
	if gi >= len(colors) {
		return colors[len(colors)-1]
	}
	return colors[gi]
}

// TotalRunes and Height mirror MessageRaster so the chatbox can size and reveal the same way.
func (at *AnimatedText) TotalRunes() int { return at.total }
func (at *AnimatedText) Height() int32 {
	if at.total == 0 {
		return 0
	}
	return at.lines * at.lineH
}

// Draw paints up to visibleRunes without allocating on a warm atlas; reduceMotion is the photosensitivity floor. An
// optional opacity multiplies every glyph's alpha and defaults to full opacity.
func (at *AnimatedText) Draw(ren *sdl.Renderer, clock time.Duration, visibleRunes int, ox, oy int32, reduceMotion bool, opacity ...float32) {
	value := float32(1)
	if len(opacity) != 0 {
		value = opacity[0]
	}
	at.draw(ren, clock, visibleRunes, ox, oy, reduceMotion, value)
}

func (at *AnimatedText) draw(ren *sdl.Renderer, clock time.Duration, visibleRunes int, ox, oy int32, reduceMotion bool, opacity float32) {
	if opacity <= 0 {
		return
	}
	if opacity > 1 {
		opacity = 1
	}
	at.clock, at.reduceMotion = clock.Seconds(), reduceMotion
	paint := text.Paint{Alpha: opacity, PerRune: at.paintRune}
	for i := range at.segments {
		seg := &at.segments[i]
		if seg.first >= visibleRunes {
			break
		}
		at.first = seg.first
		paint.Limit = 0
		if show := visibleRunes - seg.first; show < seg.run.Runes() {
			paint.Limit = show
		}
		at.sys.Draw(ren, seg.run, ox+seg.x, oy+seg.line*at.lineH+seg.yOff, paint)
	}
}

// paint is the offset and colour of the rune with segment-local index local, from its effect and the clock.
func (at *AnimatedText) paint(local int) text.GlyphPaint {
	i := at.first + local
	t, reduceMotion := at.clock, at.reduceMotion
	base := at.colors[i]
	dx, dy := int32(0), int32(0)
	col := base
	switch at.effects[i] {
	case EffectShake:
		if !reduceMotion {
			dx, dy = shakeOffset(t, i)
		}
	case EffectWave:
		if !reduceMotion {
			dy = waveOffset(t, i)
		}
	case EffectRainbow:
		if reduceMotion {
			col = hsvToRGB(math.Mod(float64(i)*rainbowDegRune, degreesPerTurn), rainbowSat, 1) // static band, no flashing
		} else {
			col = rainbowColor(t, i)
		}
	case EffectBounce:
		if !reduceMotion {
			dy = bounceOffset(t, i)
		}
	case EffectSway:
		if !reduceMotion {
			dx = swayOffset(t, i)
		}
	case EffectShiver:
		if !reduceMotion {
			dx = shiverOffset(t, i)
		}
	case EffectWobble:
		if !reduceMotion {
			dx, dy = wobbleGlyphOffset(t, i)
		}
	case EffectTremble:
		if !reduceMotion {
			dy = trembleOffset(t, i)
		}
	case EffectFloat:
		if !reduceMotion {
			dy = floatOffset(t)
		}
	case EffectPulse:
		if !reduceMotion {
			col = pulseColor(base, t, i)
		}
	case EffectGradient:
		col = gradientColor(i) // static band — identical under reduceMotion
	case EffectBlink:
		if !reduceMotion {
			col = scaleColor(base, blinkFactor(t))
		}
	case EffectSparkle:
		if !reduceMotion {
			col = sparkleColor(base, t, i)
		}
	}
	return text.GlyphPaint{DX: dx, DY: dy, Color: col, Base: base, Alpha: 1}
}

// shakeOffset is a deterministic jitter; incommensurate x and y frequencies read as a rattle, not a sway.
func shakeOffset(t float64, idx int) (int32, int32) {
	p := t*shakeFreqHz*2*math.Pi + float64(idx)*shakeRunePhase
	return int32(math.Round(math.Sin(p) * shakeAmpPx)),
		int32(math.Round(math.Cos(p*shakeYFreqMul) * shakeAmpPx))
}

func waveOffset(t float64, idx int) int32 {
	p := t*waveSpeedHz*2*math.Pi + float64(idx)*waveRunePhase
	return int32(math.Round(math.Sin(p) * waveAmpPx))
}

func rainbowColor(t float64, idx int) sdl.Color {
	return hsvToRGB(math.Mod(t*rainbowDegSec+float64(idx)*rainbowDegRune, degreesPerTurn), rainbowSat, 1)
}

// Hue landmarks bounding the six 60-degree sectors of hsvToRGB.
const (
	hueSector  = 60
	hueYellow  = hueSector
	hueGreen   = 2 * hueSector
	hueCyan    = 3 * hueSector
	hueBlue    = 4 * hueSector
	hueMagenta = 5 * hueSector

	degreesPerTurn = 360
)

func hsvToRGB(h, s, v float64) sdl.Color {
	c := v * s
	x := c * (1 - math.Abs(math.Mod(h/hueSector, 2)-1))
	m := v - c
	var r, g, b float64
	switch {
	case h < hueYellow:
		r, g, b = c, x, 0
	case h < hueGreen:
		r, g, b = x, c, 0
	case h < hueCyan:
		r, g, b = 0, c, x
	case h < hueBlue:
		r, g, b = 0, x, c
	case h < hueMagenta:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return sdl.Color{R: uint8((r + m) * math.MaxUint8), G: uint8((g + m) * math.MaxUint8), B: uint8((b + m) * math.MaxUint8), A: math.MaxUint8}
}

// bounceOffset lifts glyph idx up from the baseline in a hopping sequence.
func bounceOffset(t float64, idx int) int32 {
	p := t*bounceFreqHz*2*math.Pi - float64(idx)*bounceRunePhase
	return -int32(math.Round(math.Abs(math.Sin(p)) * bounceAmpPx))
}

func swayOffset(t float64, idx int) int32 {
	p := t*swaySpeedHz*2*math.Pi + float64(idx)*swayRunePhase
	return int32(math.Round(math.Sin(p) * swayAmpPx))
}

func shiverOffset(t float64, idx int) int32 {
	p := t*shiverFreqHz*2*math.Pi + float64(idx)*shiverRunePhase
	return int32(math.Round(math.Sin(p) * shiverAmpPx))
}

// wobbleGlyphOffset drifts a glyph in a slow circle, phase-shifted per rune.
func wobbleGlyphOffset(t float64, idx int) (int32, int32) {
	p := t*wobbleSpeedHz*2*math.Pi + float64(idx)*wobbleRunePhase
	return int32(math.Round(math.Cos(p) * wobbleAmpPx)), int32(math.Round(math.Sin(p) * wobbleAmpPx))
}

func trembleOffset(t float64, idx int) int32 {
	p := t*trembleFreqHz*2*math.Pi + float64(idx)*trembleRunePhase
	return int32(math.Round(math.Sin(p) * trembleAmpPx))
}

// floatOffset is a slow vertical drift, the same for every glyph.
func floatOffset(t float64) int32 {
	return int32(math.Round(math.Sin(t*floatSpeedHz*2*math.Pi) * floatAmpPx))
}

func scaleColor(base sdl.Color, k float64) sdl.Color {
	return sdl.Color{R: uint8(float64(base.R) * k), G: uint8(float64(base.G) * k), B: uint8(float64(base.B) * k), A: base.A}
}

// pulseColor shimmers brightness along the word, floored to stay readable.
func pulseColor(base sdl.Color, t float64, idx int) sdl.Color {
	k := pulseFloor + (1-pulseFloor)*(1+math.Sin(t*pulseFreqHz*2*math.Pi-float64(idx)*pulseRunePhase))/2
	return scaleColor(base, k)
}

// blinkFactor is a squared sine, so more time is spent bright.
func blinkFactor(t float64) float64 {
	s := math.Sin(t * blinkFreqHz * 2 * math.Pi)
	return blinkFloor + (1-blinkFloor)*s*s
}

// gradientColor is a static per-rune hue band, identical under ReduceMotion.
func gradientColor(idx int) sdl.Color {
	return hsvToRGB(math.Mod(float64(idx)*gradientDegRune, degreesPerTurn), gradientSat, 1)
}

// sparkleColor briefly flashes a glyph toward white on its own phase.
func sparkleColor(base sdl.Color, t float64, idx int) sdl.Color {
	s := (1 + math.Sin(t*sparkleFreqHz*2*math.Pi+float64(idx)*sparkleRunePhase)) / 2
	f := math.Pow(s, sparkleSharp) // sharp, brief peaks
	return sdl.Color{
		R: uint8(float64(base.R) + (math.MaxUint8-float64(base.R))*f),
		G: uint8(float64(base.G) + (math.MaxUint8-float64(base.G))*f),
		B: uint8(float64(base.B) + (math.MaxUint8-float64(base.B))*f),
		A: base.A,
	}
}
