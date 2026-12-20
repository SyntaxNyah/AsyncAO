package style

import (
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/theme"
)

const (
	maxBoxShadows      = 64
	boxShadowLengths   = 4
	boxShadowBlurIndex = 2
)

func (c *valueCompiler) compileBoxShadow(tokens []theme.Token) (int32, bool) {
	if len(tokens) == 1 && tokens[0].Kind == theme.TokenIdent && strings.EqualFold(tokens[0].Text, "none") {
		return c.compile(tokens)
	}
	if containsVar(tokens) {
		return c.compile(tokens)
	}
	parts := splitTopLevel(tokens, ",")
	if len(parts) == 0 || len(parts) > maxBoxShadows {
		c.notice(tokens[0].Pos, "box-shadow supports at most maxBoxShadows shadows")
		return c.invalidValue(tokens[0].Pos), true
	}
	first := int32(noExpr)
	previous := int32(noExpr)
	for _, part := range parts {
		values, ok := c.staticValues(part)
		if !ok {
			c.notice(part[0].Pos, "unsupported box-shadow value; calc() in a static shadow is not supported")
			return c.invalidValue(part[0].Pos), true
		}
		shadow := &BoxShadow{CurrentColor: true}
		lengths := make([]Length, 0, boxShadowLengths)
		colorSet := false
		for _, value := range values {
			if value.Kind == ValueKeyword && strings.EqualFold(value.Text, "inset") {
				shadow.Inset = true
				continue
			}
			if value.Kind == ValueKeyword && strings.EqualFold(value.Text, "currentcolor") {
				if colorSet {
					c.notice(part[0].Pos, "box-shadow has more than one colour")
					return c.invalidValue(part[0].Pos), true
				}
				shadow.CurrentColor = true
				colorSet = true
				continue
			}
			if value.Kind == ValueColor {
				if colorSet {
					c.notice(part[0].Pos, "box-shadow has more than one colour")
					return c.invalidValue(part[0].Pos), true
				}
				shadow.Color = value.Color
				shadow.CurrentColor = false
				colorSet = true
				continue
			}
			length, ok := rawShadowLength(value)
			if !ok || len(lengths) == boxShadowLengths {
				c.notice(part[0].Pos, "box-shadow needs two to four lengths, one colour and optional inset")
				return c.invalidValue(part[0].Pos), true
			}
			lengths = append(lengths, length)
		}
		if len(lengths) < 2 {
			c.notice(part[0].Pos, "box-shadow needs at least horizontal and vertical offsets")
			return c.invalidValue(part[0].Pos), true
		}
		if len(lengths) > boxShadowBlurIndex && lengths[boxShadowBlurIndex].Value < 0 {
			c.notice(part[0].Pos, "box-shadow blur cannot be negative")
			return c.invalidValue(part[0].Pos), true
		}
		shadow.OffsetX, shadow.OffsetY = lengths[0], lengths[1]
		if len(lengths) >= boxShadowBlurIndex+1 {
			shadow.Blur = lengths[boxShadowBlurIndex]
		}
		if len(lengths) == boxShadowLengths {
			shadow.Spread = lengths[boxShadowLengths-1]
		}
		node := c.newExpr(exprNode{kind: exprLiteral, value: Value{Kind: ValueShadow, Shadow: shadow}, pos: part[0].Pos})
		if first == noExpr {
			first = node
		} else {
			expression := c.sheet.exprs[previous]
			expression.next = node
			c.sheet.exprs[previous] = expression
		}
		previous = node
	}
	if first != previous {
		return c.newExpr(exprNode{kind: exprSequence, first: first, pos: tokens[0].Pos}), true
	}
	return first, true
}

func (c *valueCompiler) invalidValue(pos theme.Pos) int32 {
	return c.newExpr(exprNode{kind: exprLiteral, value: Value{Kind: ValueInvalid}, pos: pos})
}

func applyBoxShadow(values []Value, context *evalContext, out *Computed) {
	out.Shadows = out.Shadows[:0]
	if keyword(values, "none") {
		return
	}
	if len(values) > 0 && values[0].Kind == ValueShadow {
		for _, value := range values {
			if value.Kind != ValueShadow || len(out.Shadows) == maxBoxShadows {
				out.Shadows = out.Shadows[:0]
				return
			}
			out.Shadows = append(out.Shadows, resolveBoxShadow(*value.Shadow, context))
		}
		return
	}
	for _, part := range context.vars.splitValues(values) {
		if len(out.Shadows) == maxBoxShadows {
			out.Shadows = out.Shadows[:0]
			return
		}
		shadow, ok := parseBoxShadowValues(part, context)
		if !ok {
			out.Shadows = out.Shadows[:0]
			return
		}
		out.Shadows = append(out.Shadows, shadow)
	}
}

func resolveBoxShadow(shadow BoxShadow, context *evalContext) BoxShadow {
	shadow.OffsetX = absoluteLength(shadow.OffsetX, context.node, context.fontSize)
	shadow.OffsetY = absoluteLength(shadow.OffsetY, context.node, context.fontSize)
	shadow.Blur = absoluteLength(shadow.Blur, context.node, context.fontSize)
	shadow.Spread = absoluteLength(shadow.Spread, context.node, context.fontSize)
	if shadow.CurrentColor {
		shadow.Color = context.computed.Color
	}
	return shadow
}

func rawShadowLength(value Value) (Length, bool) {
	if value.Kind == ValueLength && validShadowLengthUnit(value.Length.Unit) {
		return value.Length, true
	}
	if value.Kind == ValueNumber && value.Number == 0 {
		return Length{Unit: Px}, true
	}
	return Length{}, false
}

func validShadowLengthUnit(unit Unit) bool {
	switch unit {
	case Px, Em, Rem, Vw, Vh, Cqw, Cqh:
		return true
	default:
		return false
	}
}

func parseBoxShadowValues(values []Value, context *evalContext) (BoxShadow, bool) {
	shadow := BoxShadow{CurrentColor: true}
	lengths := make([]Length, 0, boxShadowLengths)
	colorSet := false
	for _, value := range values {
		if value.Kind == ValueKeyword && strings.EqualFold(value.Text, "inset") {
			shadow.Inset = true
			continue
		}
		if color, ok := valueColor(value, context.computed); ok {
			if colorSet {
				return BoxShadow{}, false
			}
			shadow.Color = color
			shadow.CurrentColor = false
			colorSet = true
			continue
		}
		length, ok := valueLength(value, context.node, context.fontSize)
		if !ok || length.Calc == nil && !validShadowLengthUnit(length.Unit) || len(lengths) == boxShadowLengths {
			return BoxShadow{}, false
		}
		lengths = append(lengths, length)
	}
	if len(lengths) < 2 {
		return BoxShadow{}, false
	}
	if len(lengths) > boxShadowBlurIndex && lengths[boxShadowBlurIndex].Calc == nil && lengths[boxShadowBlurIndex].Value < 0 {
		return BoxShadow{}, false
	}
	shadow.OffsetX, shadow.OffsetY = lengths[0], lengths[1]
	if len(lengths) >= boxShadowBlurIndex+1 {
		shadow.Blur = lengths[boxShadowBlurIndex]
	}
	if len(lengths) == boxShadowLengths {
		shadow.Spread = lengths[boxShadowLengths-1]
	}
	if shadow.CurrentColor {
		shadow.Color = context.computed.Color
	}
	return shadow, true
}

func (v *Vars) splitValues(values []Value) [][]Value {
	v.parts = v.parts[:0]
	start := 0
	for index, value := range values {
		if value.Kind != ValueKeyword || value.Text != "," {
			continue
		}
		v.parts = append(v.parts, values[start:index])
		start = index + 1
	}
	v.parts = append(v.parts, values[start:])
	return v.parts
}
