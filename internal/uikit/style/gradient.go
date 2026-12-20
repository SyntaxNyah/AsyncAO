package style

import (
	"math"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/theme"
)

const (
	maxGradientStops      = 32
	gradientCenterPercent = 50
)

func (c *valueCompiler) compileGradient(tokens []theme.Token, kind GradientKind, repeating bool) (int32, bool) {
	open := tokens[0]
	inside := tokens[1 : len(tokens)-1]
	invalid := func(message string) (int32, bool) {
		c.notice(open.Pos, message)
		return c.newExpr(exprNode{kind: exprLiteral, value: Value{Kind: ValueInvalid}, pos: open.Pos}), true
	}
	if containsVar(inside) {
		return invalid("var() inside a gradient is not supported")
	}
	parts := splitTopLevel(inside, ",")
	if len(parts) < 2 {
		return invalid("gradient needs at least two colour stops")
	}
	gradient := &Gradient{
		Key: formatRawTokens(tokens), Kind: kind, Repeating: repeating,
		Angle: math.Pi, Shape: GradientEllipse, Size: GradientFarthestCorner,
		Position: [2]Length{{Value: gradientCenterPercent, Unit: Percent}, {Value: gradientCenterPercent, Unit: Percent}},
	}
	first, ok := c.staticValues(parts[0])
	if !ok {
		return invalid("unsupported value in gradient")
	}
	stopStart := 0
	if !gradientColor(first) {
		stopStart = 1
		if kind == GradientLinear {
			if !parseLinearPrefix(first, gradient) {
				return invalid("unsupported linear-gradient direction")
			}
		} else if !parseRadialPrefix(first, gradient) {
			return invalid("unsupported radial-gradient shape, size or position")
		}
	}
	if len(parts)-stopStart < 2 || len(parts)-stopStart > maxGradientStops {
		return invalid("gradient needs between two and maxGradientStops colour stops")
	}
	for _, part := range parts[stopStart:] {
		values, ok := c.staticValues(part)
		if !ok || len(values) == 0 {
			return invalid("unsupported gradient colour stop")
		}
		var stop GradientStop
		colorAt := -1
		for index, value := range values {
			if value.Kind == ValueColor {
				colorAt = index
				stop.Color = value.Color
				break
			}
			if value.Kind == ValueKeyword && strings.EqualFold(value.Text, "currentcolor") {
				return invalid("currentcolor in a gradient stop is not supported")
			}
		}
		if colorAt != 0 {
			return invalid("gradient colour stop needs its colour first")
		}
		if len(values) > 2 {
			return invalid("gradient colour stop supports one position")
		}
		if len(values) == 2 {
			position := values[1]
			switch {
			case position.Kind == ValueLength && position.Length.Unit == Percent:
				stop.Position = position.Length.Value / percentBase
				stop.Percent = true
				stop.HasPosition = true
			case position.Kind == ValueLength && position.Length.Unit == Px:
				stop.Position = position.Length.Value
				stop.HasPosition = true
			case position.Kind == ValueNumber && position.Number == 0:
				stop.HasPosition = true
			default:
				return invalid("gradient stop positions support percentages and px")
			}
		}
		gradient.Stops = append(gradient.Stops, stop)
	}
	return c.newExpr(exprNode{kind: exprLiteral, value: Value{Kind: ValueGradient, Gradient: gradient}, pos: open.Pos}), true
}

func (c *valueCompiler) staticValues(tokens []theme.Token) ([]Value, bool) {
	values := make([]Value, 0, len(tokens))
	for index := 0; index < len(tokens); {
		tok := tokens[index]
		end := index + 1
		var node int32
		var ok bool
		if tok.Kind == theme.TokenFunction {
			end = functionEnd(tokens, index)
			if end > len(tokens) {
				return nil, false
			}
			name := strings.ToLower(strings.TrimSuffix(tok.Text, "("))
			if name != "rgb" && name != "rgba" {
				return nil, false
			}
			node, ok = c.compileFunction(tokens[index:end])
		} else {
			node, ok = c.compileLiteral(tok)
		}
		if !ok || c.sheet.exprs[node].kind != exprLiteral {
			return nil, false
		}
		values = append(values, c.sheet.exprs[node].value)
		index = end
	}
	return values, true
}

func gradientColor(values []Value) bool {
	for _, value := range values {
		if value.Kind == ValueColor {
			return true
		}
	}
	return false
}

func parseLinearPrefix(values []Value, gradient *Gradient) bool {
	if len(values) == 1 && (values[0].Kind == ValueAngle || values[0].Kind == ValueNumber && values[0].Number == 0) {
		gradient.Angle = values[0].Number
		return true
	}
	index := 0
	if len(values) > 0 && values[0].Kind == ValueKeyword && strings.EqualFold(values[0].Text, "to") {
		index++
	}
	if index == len(values) {
		return false
	}
	for ; index < len(values); index++ {
		value := values[index]
		if value.Kind != ValueKeyword {
			return false
		}
		switch strings.ToLower(value.Text) {
		case "left":
			gradient.Direction[0] = -1
		case "right":
			gradient.Direction[0] = 1
		case "top":
			gradient.Direction[1] = -1
		case "bottom":
			gradient.Direction[1] = 1
		default:
			return false
		}
	}
	gradient.Corner = gradient.Direction[0] != 0 && gradient.Direction[1] != 0
	return gradient.Direction != [2]float32{}
}

func parseRadialPrefix(values []Value, gradient *Gradient) bool {
	index := 0
	for index < len(values) && values[index].Kind == ValueKeyword {
		switch strings.ToLower(values[index].Text) {
		case "circle":
			gradient.Shape = GradientCircle
		case "ellipse":
			gradient.Shape = GradientEllipse
		case "closest-side":
			gradient.Size = GradientClosestSide
		case "closest-corner":
			gradient.Size = GradientClosestCorner
		case "farthest-side":
			gradient.Size = GradientFarthestSide
		case "farthest-corner":
			gradient.Size = GradientFarthestCorner
		case "at":
			index++
			return parseGradientPosition(values[index:], &gradient.Position)
		default:
			return false
		}
		index++
	}
	return index == len(values)
}

func parseGradientPosition(values []Value, destination *[2]Length) bool {
	if len(values) == 0 || len(values) > twoValues {
		return false
	}
	center := Length{Value: gradientCenterPercent, Unit: Percent}
	*destination = [2]Length{center, center}
	if len(values) == 1 {
		return assignGradientPosition(values[0], values[0], destination, true)
	}
	return assignGradientPosition(values[0], values[1], destination, false)
}

const (
	gradientCenterAxis = -1
	gradientLengthAxis = -2
)

func assignGradientPosition(first, second Value, destination *[2]Length, single bool) bool {
	firstAxis, firstLength, ok := gradientPositionPart(first)
	if !ok {
		return false
	}
	if single {
		switch firstAxis {
		case 0:
			destination[0] = firstLength
		case 1:
			destination[1] = firstLength
		case gradientCenterAxis:
			return first.Kind == ValueKeyword && strings.EqualFold(first.Text, "center")
		case gradientLengthAxis:
			destination[0] = firstLength
		default:
			return false
		}
		return true
	}
	secondAxis, secondLength, ok := gradientPositionPart(second)
	if !ok {
		return false
	}
	if firstAxis == gradientLengthAxis && secondAxis == gradientLengthAxis {
		destination[0], destination[1] = firstLength, secondLength
		return true
	}
	if firstAxis == 0 && secondAxis == 1 || firstAxis == 1 && secondAxis == 0 {
		destination[firstAxis], destination[secondAxis] = firstLength, secondLength
		return true
	}
	if firstAxis == 0 && (secondAxis == 1 || secondAxis == gradientCenterAxis || secondAxis == gradientLengthAxis) {
		destination[0], destination[1] = firstLength, secondLength
		return secondAxis != gradientCenterAxis || strings.EqualFold(second.Text, "center")
	}
	if firstAxis == 1 && (secondAxis == 0 || secondAxis == gradientCenterAxis || secondAxis == gradientLengthAxis) {
		destination[1], destination[0] = firstLength, secondLength
		return secondAxis != gradientCenterAxis || strings.EqualFold(second.Text, "center")
	}
	if firstAxis == gradientCenterAxis && secondAxis == gradientCenterAxis {
		return strings.EqualFold(first.Text, "center") && strings.EqualFold(second.Text, "center")
	}
	if firstAxis == gradientCenterAxis && (secondAxis == 0 || secondAxis == 1) {
		destination[secondAxis] = secondLength
		return strings.EqualFold(first.Text, "center")
	}
	return false
}

func gradientPositionPart(value Value) (int, Length, bool) {
	if value.Kind == ValueLength && (value.Length.Unit == Px || value.Length.Unit == Percent) {
		return gradientLengthAxis, value.Length, true
	}
	if value.Kind != ValueKeyword {
		return 0, Length{}, false
	}
	switch strings.ToLower(value.Text) {
	case "left", "top":
		axis := 0
		if strings.EqualFold(value.Text, "top") {
			axis = 1
		}
		return axis, Length{Unit: Percent}, true
	case "right", "bottom":
		axis := 0
		if strings.EqualFold(value.Text, "bottom") {
			axis = 1
		}
		return axis, Length{Value: percentBase, Unit: Percent}, true
	case "center":
		return gradientCenterAxis, Length{Value: gradientCenterPercent, Unit: Percent}, true
	default:
		return 0, Length{}, false
	}
}

func (c *valueCompiler) notice(pos theme.Pos, message string) {
	*c.probs = appendProblem(*c.probs, theme.Problem{Pos: pos, Msg: message, Kind: theme.ProblemNotice})
}
