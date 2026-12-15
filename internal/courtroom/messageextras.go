package courtroom

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/SyntaxNyah/AsyncAO/internal/scene"
)

// The values of a MEX packet, which says how the character and the text of the next message look. docs/PROTOCOL.md has
// the format. Options and values we don't know are skipped.

const (
	extrasSeparator = ";"
	extrasColor     = "%02x%02x%02x"
	// pathPointDigits is how many hex digits a point of a drawn path takes, x before y.
	pathPointDigits = 2
	// effectParts are the start, the length and the name of a text effect.
	effectParts = 3
	hexBase     = 16
)

var lookFilters = map[scene.VariantEffect]string{
	scene.VariantGrayscale: "grayscale", scene.VariantInvert: "invert", scene.VariantSepia: "sepia", scene.VariantPosterize: "posterize",
	scene.VariantRedscale: "red", scene.VariantGreenscale: "green", scene.VariantBluescale: "blue", scene.VariantSolarize: "solarize",
	scene.VariantThreshold: "threshold", scene.VariantDuotone: "duotone", scene.VariantWarm: "warm", scene.VariantCool: "cool",
	scene.VariantNeon: "neon", scene.VariantInfrared: "infrared", scene.VariantPixelArt: "pixelart",
}

// Both run parallel to their constants; a drawn path and no motion have no name.
var (
	lookMotions  = [scene.MotionCount]string{"", "orbit", "bounce", "sway", "drift", "shake", "spiral", "pendulum"}
	lookGlitches = [scene.GlitchModeCount]string{"classic", "heavy", "torn", "static", "echo"}
)

// StyleLook writes the style as the look of a MEX, "" when it does nothing.
func StyleLook(s scene.SpriteStyle) string {
	if !s.Active() {
		return ""
	}
	var options []string
	add := func(isSet bool, option string) {
		if isSet {
			options = append(options, option)
		}
	}
	percent := func(name string, value uint8) {
		add(value != 0 && value != scene.PercentMax, name+"="+strconv.Itoa(int(value)))
	}
	add(s.Tint, "tint="+fmt.Sprintf(extrasColor, s.R, s.G, s.B))
	filter := lookFilters[s.Variant()]
	add(filter != "", "filter="+filter)
	add(s.PaintSplit >= 1 && s.PaintSplit <= maxPaintSplit,
		"split="+strconv.Itoa(int(s.PaintSplit))+"."+fmt.Sprintf(extrasColor, s.Paint2R, s.Paint2G, s.Paint2B))
	add(s.HueCycle, "rainbow")
	percent("opacity", s.Opacity)
	percent("brightness", s.Brightness)
	percent("scale", s.Scale)
	add(s.Rotation != 0, "rotate="+strconv.Itoa(int(math.Round(s.RotationDeg()))))
	add(s.FlipH, "mirror")
	add(s.Glow, "glow")
	add(s.Wobble, "wobble")
	add(s.Spin, "spin")
	add(s.DropShadow, "shadow")
	if outline := "outline"; s.OutlineR != 0 || s.OutlineG != 0 || s.OutlineB != 0 {
		add(s.Outline, outline+"="+fmt.Sprintf(extrasColor, s.OutlineR, s.OutlineG, s.OutlineB))
	} else {
		add(s.Outline, outline)
	}
	switch {
	case s.PathLen >= 2 && s.PathLen <= scene.MaxPathPoints:
		add(true, "path="+fmt.Sprintf("%02x", s.Path[:s.PathLen]))
	case s.Motion != scene.MotionNone && s.Motion < scene.MotionCount:
		add(true, "motion="+lookMotions[s.Motion])
	}
	if s.Glitch {
		glitch := "glitch=" + lookGlitches[min(s.GlitchMode, scene.GlitchModeCount-1)]
		ghosts := [...]uint8{s.GlitchAR, s.GlitchAG, s.GlitchAB, s.GlitchBR, s.GlitchBG, s.GlitchBB}
		if ghosts != [len(ghosts)]uint8{} {
			glitch += fmt.Sprintf("."+extrasColor+"."+extrasColor, ghosts[0], ghosts[1], ghosts[2], ghosts[3], ghosts[4], ghosts[5])
		}
		add(true, glitch)
	}
	return strings.Join(options, extrasSeparator)
}

// ParseLook reads the look of a MEX.
func ParseLook(look string) scene.SpriteStyle {
	var s scene.SpriteStyle
	for look != "" {
		var option string
		option, look, _ = strings.Cut(look, extrasSeparator)
		name, value, _ := strings.Cut(option, "=")
		setStyleLook(&s, name, value)
	}
	return s
}

func setStyleLook(s *scene.SpriteStyle, name, value string) {
	switch name {
	case "tint":
		s.R, s.G, s.B, s.Tint = lookColor(value)
	case "filter":
		for filter, known := range lookFilters {
			if known == value {
				setStyleFilter(s, filter)
			}
		}
	case "split":
		row, color, _ := strings.Cut(value, ".")
		if r, g, b, ok := lookColor(color); ok {
			s.PaintSplit, s.Paint2R, s.Paint2G, s.Paint2B = lookNumber(row, 1, maxPaintSplit), r, g, b
		}
	case "rainbow":
		s.HueCycle = true
	case "opacity":
		s.Opacity = lookNumber(value, scene.MinVisibleOpacity, scene.PercentMax)
	case "brightness":
		s.Brightness = lookNumber(value, scene.MinStyleBrightness, scene.MaxStyleBrightness)
	case "scale":
		s.Scale = lookNumber(value, scene.MinStyleScale, scene.MaxStyleScale)
	case "rotate":
		if degrees, err := strconv.Atoi(value); err == nil {
			degrees = min(max(degrees, 0), scene.DegreesPerTurn-1)
			s.Rotation = uint8(int(math.Round(float64(degrees)*scene.RotationSteps/scene.DegreesPerTurn)) % scene.RotationSteps)
		}
	case "mirror":
		s.FlipH = true
	case "glow":
		s.Glow = true
	case "wobble":
		s.Wobble = true
	case "spin":
		s.Spin = true
	case "shadow":
		s.DropShadow = true
	case "outline":
		s.Outline = true
		s.OutlineR, s.OutlineG, s.OutlineB, _ = lookColor(value)
	case "motion":
		if at := slices.Index(lookMotions[:], value); at > 0 {
			s.Motion = uint8(at)
		}
	case "path":
		setStylePath(s, value)
	case "glitch":
		setStyleGlitch(s, value)
	}
}

func setStyleFilter(s *scene.SpriteStyle, filter scene.VariantEffect) {
	switch filter {
	case scene.VariantGrayscale:
		s.Grayscale = true
	case scene.VariantInvert:
		s.Invert = true
	case scene.VariantSepia:
		s.Sepia = true
	case scene.VariantPosterize:
		s.Posterize = true
	default:
		s.Restyle = uint8(filter)
	}
}

func setStylePath(s *scene.SpriteStyle, points string) {
	n := len(points) / pathPointDigits
	if len(points)%pathPointDigits != 0 || n < 2 || n > scene.MaxPathPoints {
		return
	}
	var path [scene.MaxPathPoints]uint8
	for i := range n {
		point, err := strconv.ParseUint(points[i*pathPointDigits:(i+1)*pathPointDigits], hexBase, 8)
		if err != nil {
			return
		}
		path[i] = uint8(point)
	}
	s.Path, s.PathLen = path, uint8(n)
}

func setStyleGlitch(s *scene.SpriteStyle, value string) {
	s.Glitch = true
	mode, colors, _ := strings.Cut(value, ".")
	if at := slices.Index(lookGlitches[:], mode); at > 0 {
		s.GlitchMode = uint8(at)
	}
	first, second, _ := strings.Cut(colors, ".")
	s.GlitchAR, s.GlitchAG, s.GlitchAB, _ = lookColor(first)
	s.GlitchBR, s.GlitchBG, s.GlitchBB, _ = lookColor(second)
}

func lookColor(hex string) (r, g, b uint8, ok bool) {
	const digits = 6
	rgb, err := strconv.ParseUint(hex, hexBase, 32)
	if err != nil || len(hex) != digits {
		return 0, 0, 0, false
	}
	return uint8(rgb >> 16), uint8(rgb >> 8), uint8(rgb), true //nolint:mnd // red, green and blue bytes
}

// lookNumber brings a number into its range; 0, which means not set, when it is none.
func lookNumber(text string, least, most int) uint8 {
	number, err := strconv.Atoi(text)
	if err != nil {
		return 0
	}
	return uint8(min(max(number, least), most))
}

// WriteTextEffects writes spans over the text of an MS as the text effects of a MEX. They don't count spaces at the
// start, as servers may take those away.
func WriteTextEffects(text string, spans []scene.TextEffectSpan) string {
	spaces := leadingSpaces(text)
	var effects []string
	for _, span := range spans {
		start, end := max(span.Start-spaces, 0), span.Start+span.Len-spaces
		if name := effectName(span.Effect); name != "" && end > start && len(effects) < maxEffectSpans {
			effects = append(effects, strconv.Itoa(start)+"."+strconv.Itoa(end-start)+"."+name)
		}
	}
	return strings.Join(effects, extrasSeparator)
}

// ReadTextEffects reads the text effects of a MEX as spans over the text of its MS.
func ReadTextEffects(effects, text string) []scene.TextEffectSpan {
	if effects == "" {
		return nil
	}
	spaces, size := leadingSpaces(text), utf8.RuneCountInString(text)
	var spans []scene.TextEffectSpan
	for effects != "" && len(spans) < maxEffectSpans {
		var effect string
		effect, effects, _ = strings.Cut(effects, extrasSeparator)
		parts := strings.SplitN(effect, ".", effectParts)
		if len(parts) != effectParts {
			continue
		}
		start, startErr := strconv.Atoi(parts[0])
		length, lengthErr := strconv.Atoi(parts[1])
		id, known := effectTags[parts[2]]
		if startErr != nil || lengthErr != nil || !known || start < 0 || length <= 0 || start >= size-spaces {
			continue
		}
		start += spaces
		spans = append(spans, scene.TextEffectSpan{Start: start, Len: min(length, size-start), Effect: id})
	}
	return spans
}

func leadingSpaces(text string) int {
	return utf8.RuneCountInString(text) - utf8.RuneCountInString(strings.TrimLeftFunc(text, unicode.IsSpace))
}

func effectName(effect uint8) string {
	for name, id := range effectTags {
		if id == effect {
			return name
		}
	}
	return ""
}

// DisplaySpans turns spans over the text of an MS into spans over what shows of it, without color codes and other markup.
func DisplaySpans(text string, spans []scene.TextEffectSpan) []scene.TextEffectSpan {
	if len(spans) == 0 {
		return nil
	}
	runes := []rune(text)
	shown := func(at int) int {
		return utf8.RuneCountInString(StripChatMarkup(string(runes[:min(at, len(runes))])))
	}
	display := make([]scene.TextEffectSpan, 0, len(spans))
	for _, span := range spans {
		start, end := shown(span.Start), shown(span.Start+span.Len)
		if end > start {
			display = append(display, scene.TextEffectSpan{Start: start, Len: end - start, Effect: span.Effect})
		}
	}
	return display
}

// SentSpans turns spans over what shows of a text into spans over the text itself, color codes and other markup
// included, as a MEX counts them.
func SentSpans(text string, display []scene.TextEffectSpan) []scene.TextEffectSpan {
	if len(display) == 0 {
		return nil
	}
	runes := []rune(text)
	// shown[i] is how much of the text up to rune i shows.
	shown := make([]int, len(runes)+1)
	for i := range runes {
		shown[i+1] = utf8.RuneCountInString(StripChatMarkup(string(runes[:i+1])))
	}
	sent := make([]scene.TextEffectSpan, 0, len(display))
	for _, span := range display {
		start := sort.Search(len(runes), func(i int) bool { return shown[i+1] > span.Start })
		end := sort.SearchInts(shown, span.Start+span.Len)
		if end > start {
			sent = append(sent, scene.TextEffectSpan{Start: start, Len: end - start, Effect: span.Effect})
		}
	}
	return sent
}
