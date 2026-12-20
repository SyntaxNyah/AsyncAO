package style

import "strings"

const maxTrackVarDepth = 32

func appendTracks(dst []Track, values []Value, context *evalContext) []Track {
	for _, value := range values {
		switch value.Kind {
		case ValueLength:
			dst = append(dst, simpleTrack(value.Length))
		case ValueNumber:
			if value.Number == 0 {
				dst = append(dst, simpleTrack(Length{Unit: Px}))
			}
		case ValueKeyword:
			if track, ok := parseTrack(value.Text, context); ok {
				dst = append(dst, track)
			}
		}
	}
	return dst
}

func simpleTrack(length Length) Track {
	track := Track{Min: length, Max: length, Count: 1}
	if length.Unit == Fr {
		track.Min = Length{Unit: Auto}
	}
	return track
}

func parseTrack(text string, context *evalContext) (Track, bool) {
	return parseTrackDepth(text, context, 0)
}

func parseTrackDepth(text string, context *evalContext, depth int) (Track, bool) {
	text = strings.TrimSpace(text)
	if inside, ok := trackFunction(text, "minmax"); ok {
		parts, count := splitTrackArguments(inside)
		if count != twoValues {
			return Track{}, false
		}
		minimum, ok := parseTrackTerm(parts[0], context, depth)
		if !ok {
			return Track{}, false
		}
		maximum, ok := parseTrackTerm(parts[1], context, depth)
		if !ok {
			return Track{}, false
		}
		return Track{Min: minimum.Min, Max: maximum.Max, Count: 1}, true
	}
	if inside, ok := trackFunction(text, "repeat"); ok {
		parts, count := splitTrackArguments(inside)
		if count != twoValues {
			return Track{}, false
		}
		track, ok := parseTrackTerm(parts[1], context, depth)
		if !ok {
			return Track{}, false
		}
		repetition := strings.TrimSpace(parts[0])
		switch repetition {
		case "auto-fill":
			track.Repeat = RepeatAutoFill
		case "auto-fit":
			track.Repeat = RepeatAutoFit
		default:
			number, ok := trackCountNumber(repetition, context, depth)
			if !ok {
				return Track{}, false
			}
			track.Repeat = RepeatCount
			track.Count = int32(number)
		}
		return track, true
	}
	return parseTrackTerm(text, context, depth)
}

func parseTrackTerm(text string, context *evalContext, depth int) (Track, bool) {
	text = strings.TrimSpace(text)
	if _, ok := trackFunction(text, "var"); ok {
		values, fallback, ok := resolveTrackVar(text, context, depth)
		if !ok {
			return Track{}, false
		}
		if fallback != "" {
			return parseTrackDepth(fallback, context, depth+1)
		}
		if len(values) != 1 {
			return Track{}, false
		}
		return parseTrackValue(values[0], context, depth+1)
	}
	switch text {
	case "auto":
		return simpleTrack(Length{Unit: Auto}), true
	case "min-content":
		return simpleTrack(Length{Unit: MinContent}), true
	case "max-content":
		return simpleTrack(Length{Unit: MaxContent}), true
	}
	if strings.HasPrefix(text, "minmax(") || strings.HasPrefix(text, "repeat(") {
		return parseTrackDepth(text, context, depth)
	}
	number, unit, ok := parseNumberUnit(text)
	if !ok {
		return Track{}, false
	}
	if unit == "" {
		if number != 0 {
			return Track{}, false
		}
		return simpleTrack(Length{Unit: Px}), true
	}
	lengthUnit, ok := parseUnit(unit)
	if !ok {
		return Track{}, false
	}
	length := absoluteLength(Length{Value: number, Unit: lengthUnit}, context.node, context.fontSize)
	return simpleTrack(length), true
}

func parseTrackValue(value Value, context *evalContext, depth int) (Track, bool) {
	if value.Kind == ValueKeyword {
		return parseTrackDepth(value.Text, context, depth)
	}
	length, ok := valueLength(value, context.node, context.fontSize)
	if !ok {
		return Track{}, false
	}
	return simpleTrack(length), true
}

func trackCountNumber(text string, context *evalContext, depth int) (float32, bool) {
	if _, ok := trackFunction(text, "var"); ok {
		values, fallback, ok := resolveTrackVar(text, context, depth)
		if !ok {
			return 0, false
		}
		if fallback != "" {
			return trackCountNumber(fallback, context, depth+1)
		}
		if len(values) != 1 || values[0].Kind != ValueNumber || values[0].Number < 1 {
			return 0, false
		}
		return values[0].Number, true
	}
	number, unit, ok := parseNumberUnit(text)
	return number, ok && unit == "" && number >= 1
}

func resolveTrackVar(text string, context *evalContext, depth int) ([]Value, string, bool) {
	inside, ok := trackFunction(text, "var")
	if !ok || depth >= maxTrackVarDepth {
		return nil, "", false
	}
	name, fallback, hasFallback := cutTrackFallback(inside)
	name = strings.TrimSpace(name)
	if !isCustomProperty(name) {
		return nil, "", false
	}
	if values, found := context.vars.Lookup(name); found {
		return values, "", true
	}
	fallback = strings.TrimSpace(fallback)
	if hasFallback && fallback != "" {
		return nil, fallback, true
	}
	return nil, "", false
}

func cutTrackFallback(text string) (string, string, bool) {
	depth := 0
	for index, r := range text {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				return text[:index], text[index+1:], true
			}
		}
	}
	return text, "", false
}

func trackFunction(text, name string) (string, bool) {
	prefix := name + "("
	if !strings.HasPrefix(text, prefix) || !strings.HasSuffix(text, ")") {
		return "", false
	}
	return text[len(prefix) : len(text)-1], true
}

func splitTrackArguments(text string) ([twoValues]string, int) {
	var parts [twoValues]string
	count := 0
	start := 0
	depth := 0
	for index, r := range text {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				if count < len(parts) {
					parts[count] = strings.TrimSpace(text[start:index])
				}
				count++
				start = index + 1
			}
		}
	}
	if count < len(parts) {
		parts[count] = strings.TrimSpace(text[start:])
	}
	count++
	return parts, count
}
