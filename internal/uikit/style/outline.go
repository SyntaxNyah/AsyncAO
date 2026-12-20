package style

import (
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/theme"
)

const (
	outlineThinWidth   = 1
	outlineMediumWidth = 3
	outlineThickWidth  = 5
)

func applyOutline(name string, values []Value, context *evalContext) {
	out := context.computed
	if name == "outline" {
		out.OutlineWidth = Length{Value: outlineMediumWidth, Unit: Px}
		out.OutlineStyle = BorderNone
		out.OutlineCurrentColor = true
		for index, value := range values {
			if length, ok := outlineKeywordWidth(value); ok {
				out.OutlineWidth = length
				continue
			}
			if length, ok := valueLength(value, context.node, context.fontSize); ok {
				out.OutlineWidth = length
				continue
			}
			if keyword(values[index:index+1], "currentcolor") {
				out.OutlineCurrentColor = true
				continue
			}
			if color, ok := valueColor(value, out); ok {
				out.OutlineColor = color
				out.OutlineCurrentColor = false
				continue
			}
			out.OutlineStyle = borderStyle(values[index : index+1])
		}
		return
	}
	switch name {
	case "outline-width":
		out.OutlineWidth = outlineWidth(values, context)
	case "outline-style":
		out.OutlineStyle = borderStyle(values)
	case "outline-color":
		if keyword(values, "currentcolor") {
			out.OutlineCurrentColor = true
			return
		}
		if color, ok := valueColor(values[0], out); len(values) == 1 && ok {
			out.OutlineColor = color
			out.OutlineCurrentColor = false
		}
	case "outline-offset":
		out.OutlineOffset = lengthValue(values, context)
	}
}

func outlineWidth(values []Value, context *evalContext) Length {
	if len(values) == 1 {
		if length, ok := outlineKeywordWidth(values[0]); ok {
			return length
		}
	}
	return lengthValue(values, context)
}

func outlineKeywordWidth(value Value) (Length, bool) {
	if value.Kind != ValueKeyword {
		return Length{}, false
	}
	switch {
	case strings.EqualFold(value.Text, "thin"):
		return Length{Value: outlineThinWidth, Unit: Px}, true
	case strings.EqualFold(value.Text, "medium"):
		return Length{Value: outlineMediumWidth, Unit: Px}, true
	case strings.EqualFold(value.Text, "thick"):
		return Length{Value: outlineThickWidth, Unit: Px}, true
	default:
		return Length{}, false
	}
}

func (c *valueCompiler) compileOutline(prop string, tokens []theme.Token) (int32, bool) {
	expr, ok := c.compile(tokens)
	if !ok {
		return noExpr, false
	}
	for index := 0; index < len(tokens); index++ {
		tok := tokens[index]
		if tok.Kind == theme.TokenFunction {
			name := strings.ToLower(strings.TrimSuffix(tok.Text, "("))
			if !outlineFunctionAllowed(prop, name) {
				c.error(tok.Pos, "unsupported function "+name+"() in "+prop)
				return noExpr, false
			}
			index = functionEnd(tokens, index) - 1
			continue
		}
		if tok.Kind == theme.TokenIdent && !outlineIdentAllowed(prop, tok.Text) {
			c.error(tok.Pos, "invalid "+prop+" value "+tok.Text)
			return noExpr, false
		}
	}
	return expr, true
}

func outlineFunctionAllowed(prop, name string) bool {
	if name == "var" {
		return true
	}
	switch name {
	case "calc", "min", "max", "clamp":
		return prop == "outline" || prop == "outline-width" || prop == "outline-offset"
	case "rgb", "rgba":
		return prop == "outline" || prop == "outline-color"
	default:
		return false
	}
}

func outlineIdentAllowed(prop, name string) bool {
	_, color := namedColor(name)
	current := strings.EqualFold(name, "currentcolor")
	width := outlineWidthName(name)
	style := outlineStyleName(name)
	switch prop {
	case "outline":
		return color || current || width || style
	case "outline-color":
		return color || current
	case "outline-width":
		return width
	case "outline-style":
		return style
	default:
		return false
	}
}

func outlineWidthName(name string) bool {
	return strings.EqualFold(name, "thin") || strings.EqualFold(name, "medium") || strings.EqualFold(name, "thick")
}

func outlineStyleName(name string) bool {
	switch {
	case strings.EqualFold(name, "none"), strings.EqualFold(name, "solid"),
		strings.EqualFold(name, "dashed"), strings.EqualFold(name, "dotted"), strings.EqualFold(name, "double"):
		return true
	default:
		return false
	}
}
