package style

import "strings"

const (
	mediaRangeTerms  = 3
	mediaChainTerms  = 5
	mediaFeatureAt   = 2
	mediaValueLast   = 4
	mediaValueFirst  = 0
	mediaOperatorAt  = 1
	mediaSecondOpAt  = 3
	mediaConditionAt = 2
)

func parseMediaQuery(query string) (mediaQuery, bool) {
	parts := strings.Split(strings.ToLower(strings.TrimSpace(query)), " and ")
	compiled := mediaQuery{conditions: make([]mediaCondition, 0, len(parts))}
	for _, part := range parts {
		conditions, ok := parseMediaCondition(strings.TrimSpace(part))
		if !ok {
			return mediaQuery{}, false
		}
		for _, condition := range conditions {
			compiled.reducedMotion = compiled.reducedMotion || condition.kind == mediaReducedMotion
			compiled.conditions = append(compiled.conditions, condition)
		}
	}
	return compiled, len(compiled.conditions) > 0
}

func parseMediaCondition(part string) ([]mediaCondition, bool) {
	part = strings.TrimSpace(part)
	part = strings.TrimPrefix(part, "(")
	part = strings.TrimSuffix(part, ")")
	if strings.Contains(part, ":") {
		condition, ok := parseLegacyMedia(part)
		return []mediaCondition{condition}, ok
	}
	fields := strings.Fields(part)
	switch len(fields) {
	case mediaRangeTerms:
		left, operator, right := fields[mediaValueFirst], fields[mediaOperatorAt], fields[mediaConditionAt]
		comparison, ok := mediaComparisonFor(operator)
		if !ok {
			return nil, false
		}
		if kind, ok := mediaFeatureKind(left); ok {
			condition := mediaCondition{kind: kind, comparison: comparison}
			if !setMediaValue(&condition, right) {
				return nil, false
			}
			return []mediaCondition{condition}, true
		}
		kind, ok := mediaFeatureKind(right)
		if !ok {
			return nil, false
		}
		condition := mediaCondition{kind: kind, comparison: reverseMediaComparison(comparison)}
		if !setMediaValue(&condition, left) {
			return nil, false
		}
		return []mediaCondition{condition}, true
	case mediaChainTerms:
		kind, ok := mediaFeatureKind(fields[mediaFeatureAt])
		if !ok {
			return nil, false
		}
		first, ok := mediaComparisonFor(fields[mediaOperatorAt])
		if !ok {
			return nil, false
		}
		second, ok := mediaComparisonFor(fields[mediaSecondOpAt])
		if !ok {
			return nil, false
		}
		lower := mediaCondition{kind: kind, comparison: reverseMediaComparison(first)}
		upper := mediaCondition{kind: kind, comparison: second}
		if !setMediaValue(&lower, fields[mediaValueFirst]) || !setMediaValue(&upper, fields[mediaValueLast]) {
			return nil, false
		}
		return []mediaCondition{lower, upper}, true
	default:
		return nil, false
	}
}

func parseLegacyMedia(part string) (mediaCondition, bool) {
	name, value, ok := strings.Cut(part, ":")
	if !ok {
		return mediaCondition{}, false
	}
	name = strings.TrimSpace(name)
	value = strings.TrimSpace(value)
	condition := mediaCondition{comparison: mediaExact}
	if strings.HasPrefix(name, "min-") {
		condition.comparison = mediaMin
		name = strings.TrimPrefix(name, "min-")
	} else if strings.HasPrefix(name, "max-") {
		condition.comparison = mediaMax
		name = strings.TrimPrefix(name, "max-")
	}
	switch name {
	case "width", "height", "aspect-ratio":
		condition.kind, _ = mediaFeatureKind(name)
		if !setMediaValue(&condition, value) {
			return mediaCondition{}, false
		}
		return condition, true
	case "orientation":
		if condition.comparison != mediaExact || value != "portrait" && value != "landscape" {
			return mediaCondition{}, false
		}
		condition.kind = mediaOrientation
		condition.keyword = value
		return condition, true
	case "prefers-reduced-motion":
		if condition.comparison != mediaExact {
			return mediaCondition{}, false
		}
		switch value {
		case "reduce":
			condition.reduced = true
		case "no-preference":
			condition.reduced = false
		default:
			return mediaCondition{}, false
		}
		condition.kind = mediaReducedMotion
		return condition, true
	default:
		return mediaCondition{}, false
	}
}

func mediaFeatureKind(name string) (mediaKind, bool) {
	switch name {
	case "width":
		return mediaWidth, true
	case "height":
		return mediaHeight, true
	case "aspect-ratio":
		return mediaAspectRatio, true
	default:
		return mediaWidth, false
	}
}

func setMediaValue(condition *mediaCondition, text string) bool {
	text = strings.TrimSpace(text)
	if condition.kind == mediaAspectRatio {
		ratio, ok := parseRatio(text)
		condition.ratio = ratio
		return ok
	}
	number, unit, ok := parseNumberUnit(text)
	if !ok {
		return false
	}
	lengthUnit, ok := parseUnit(unit)
	if !ok || unit == "" || lengthUnit == Percent || lengthUnit == Fr || lengthUnit == Auto || lengthUnit == UnitNumber || lengthUnit == Ch || lengthUnit == Ex {
		return false
	}
	condition.value = Length{Value: number, Unit: lengthUnit}
	return true
}

func mediaComparisonFor(operator string) (mediaComparison, bool) {
	switch operator {
	case "=":
		return mediaExact, true
	case "<":
		return mediaLess, true
	case ">":
		return mediaGreater, true
	case "<=":
		return mediaLessEqual, true
	case ">=":
		return mediaGreaterEqual, true
	default:
		return mediaExact, false
	}
}

func reverseMediaComparison(comparison mediaComparison) mediaComparison {
	switch comparison {
	case mediaLess:
		return mediaGreater
	case mediaGreater:
		return mediaLess
	case mediaLessEqual:
		return mediaGreaterEqual
	case mediaGreaterEqual:
		return mediaLessEqual
	default:
		return comparison
	}
}
