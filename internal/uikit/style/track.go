package style

import "strings"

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
	text = strings.TrimSpace(text)
	if inside, ok := trackFunction(text, "minmax"); ok {
		parts := splitTrackArguments(inside)
		if len(parts) != twoValues {
			return Track{}, false
		}
		minimum, ok := parseTrackTerm(parts[0], context)
		if !ok {
			return Track{}, false
		}
		maximum, ok := parseTrackTerm(parts[1], context)
		if !ok {
			return Track{}, false
		}
		return Track{Min: minimum.Min, Max: maximum.Max, Count: 1}, true
	}
	if inside, ok := trackFunction(text, "repeat"); ok {
		parts := splitTrackArguments(inside)
		if len(parts) != twoValues {
			return Track{}, false
		}
		track, ok := parseTrackTerm(parts[1], context)
		if !ok {
			return Track{}, false
		}
		count := strings.TrimSpace(parts[0])
		switch count {
		case "auto-fill":
			track.Repeat = RepeatAutoFill
		case "auto-fit":
			track.Repeat = RepeatAutoFit
		default:
			number, unit, ok := parseNumberUnit(count)
			if !ok || unit != "" || number < 1 {
				return Track{}, false
			}
			track.Repeat = RepeatCount
			track.Count = int32(number)
		}
		return track, true
	}
	return parseTrackTerm(text, context)
}

func parseTrackTerm(text string, context *evalContext) (Track, bool) {
	text = strings.TrimSpace(text)
	switch text {
	case "auto":
		return simpleTrack(Length{Unit: Auto}), true
	case "min-content":
		return simpleTrack(Length{Unit: MinContent}), true
	case "max-content":
		return simpleTrack(Length{Unit: MaxContent}), true
	}
	if strings.HasPrefix(text, "minmax(") || strings.HasPrefix(text, "repeat(") {
		return parseTrack(text, context)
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

func trackFunction(text, name string) (string, bool) {
	prefix := name + "("
	if !strings.HasPrefix(text, prefix) || !strings.HasSuffix(text, ")") {
		return "", false
	}
	return text[len(prefix) : len(text)-1], true
}

func splitTrackArguments(text string) []string {
	var parts []string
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
				parts = append(parts, strings.TrimSpace(text[start:index]))
				start = index + 1
			}
		}
	}
	parts = append(parts, strings.TrimSpace(text[start:]))
	return parts
}
