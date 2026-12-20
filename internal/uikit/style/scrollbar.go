package style

import "strings"

func validScrollbarDeclaration(name string, values []Value) bool {
	switch name {
	case "scrollbar-width":
		return len(values) == 1 && values[0].Kind == ValueKeyword && (keyword(values, "auto") || keyword(values, "thin") || keyword(values, "none"))
	case "scrollbar-gutter":
		return len(values) == 1 && values[0].Kind == ValueKeyword && (keyword(values, "auto") || keyword(values, "stable"))
	case "scroll-behavior":
		return len(values) == 1 && values[0].Kind == ValueKeyword && (keyword(values, "auto") || keyword(values, "smooth"))
	case "scrollbar-color":
		if len(values) == 1 && keyword(values, "auto") {
			return true
		}
		if len(values) < 1 || len(values) > twoValues {
			return false
		}
		for _, value := range values {
			if value.Kind == ValueColor {
				continue
			}
			if value.Kind != ValueKeyword || !strings.EqualFold(value.Text, "currentcolor") {
				return false
			}
		}
		return true
	default:
		return true
	}
}
