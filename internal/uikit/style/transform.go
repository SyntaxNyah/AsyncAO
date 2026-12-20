package style

import (
	"math"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/theme"
)

const (
	transformMatrixValues = 6
	transformMaxArguments = 6
	angleFullTurn         = 360
	angleGradHalfTurn     = 200
	angleRadiansTurn      = 2 * math.Pi
)

// TransformKind identifies one CSS 2D transform function.
type TransformKind uint8

const (
	TransformTranslate TransformKind = iota
	TransformTranslateX
	TransformTranslateY
	TransformScale
	TransformScaleX
	TransformScaleY
	TransformRotate
	TransformSkew
	TransformSkewX
	TransformSkewY
	TransformMatrix
	TransformMatrixMix
)

// TransformFunction is one parsed CSS transform function. Lengths holds translate
// arguments and Numbers holds scale factors, angles in radians, or matrix values.
type TransformFunction struct {
	Kind     TransformKind
	Lengths  [2]Length
	Numbers  [transformMatrixValues]float32
	Mix      *TransformMix
	Progress float32
}

// TransformMix holds the two transform lists in a deferred matrix interpolation.
type TransformMix struct {
	From       []Value
	To         []Value
	SingleFrom *TransformFunction
	SingleTo   *TransformFunction
}

// Matrix is a 2D affine matrix in CSS matrix(a, b, c, d, e, f) order.
type Matrix struct {
	A, B, C, D, E, F float32
}

// IdentityMatrix returns the matrix that leaves points unchanged.
func IdentityMatrix() Matrix { return Matrix{A: 1, D: 1} }

// IsIdentity reports whether m leaves points unchanged.
func (m Matrix) IsIdentity() bool { return m == IdentityMatrix() }

// Multiply returns m followed by n in CSS's left-to-right composition order.
func (m Matrix) Multiply(n Matrix) Matrix {
	return Matrix{
		A: m.A*n.A + m.C*n.B,
		B: m.B*n.A + m.D*n.B,
		C: m.A*n.C + m.C*n.D,
		D: m.B*n.C + m.D*n.D,
		E: m.A*n.E + m.C*n.F + m.E,
		F: m.B*n.E + m.D*n.F + m.F,
	}
}

// Apply maps a point through m.
func (m Matrix) Apply(x, y float32) (float32, float32) {
	return m.A*x + m.C*y + m.E, m.B*x + m.D*y + m.F
}

// Invert returns the inverse of m and whether m is invertible.
func (m Matrix) Invert() (Matrix, bool) {
	determinant := m.A*m.D - m.B*m.C
	if determinant == 0 {
		return Matrix{}, false
	}
	return Matrix{
		A: m.D / determinant,
		B: -m.B / determinant,
		C: -m.C / determinant,
		D: m.A / determinant,
		E: (m.C*m.F - m.D*m.E) / determinant,
		F: (m.B*m.E - m.A*m.F) / determinant,
	}, true
}

type matrixParts struct {
	x, y           float32
	rotation       float32
	scaleX, scaleY float32
	skew           float32
}

func decomposeMatrix(matrix Matrix) (matrixParts, bool) {
	scaleX := float32(math.Hypot(float64(matrix.A), float64(matrix.B)))
	determinant := matrix.A*matrix.D - matrix.B*matrix.C
	if scaleX == 0 || determinant == 0 {
		return matrixParts{}, false
	}
	dot := matrix.A*matrix.C + matrix.B*matrix.D
	return matrixParts{
		x: matrix.E, y: matrix.F,
		rotation: float32(math.Atan2(float64(matrix.B), float64(matrix.A))),
		scaleX:   scaleX, scaleY: determinant / scaleX,
		skew: float32(math.Atan2(float64(dot), float64(determinant))),
	}, true
}

// InterpolateMatrices interpolates the translated, rotated, scaled and skewed
// parts of two invertible 2D matrices. Non-invertible matrices flip discretely.
func InterpolateMatrices(from, to Matrix, progress float32) Matrix {
	left, leftOK := decomposeMatrix(from)
	right, rightOK := decomposeMatrix(to)
	if !leftOK || !rightOK {
		if progress < discreteFlip {
			return from
		}
		return to
	}
	parts := matrixParts{
		x: lerp(left.x, right.x, progress), y: lerp(left.y, right.y, progress),
		rotation: lerp(left.rotation, right.rotation, progress),
		scaleX:   lerp(left.scaleX, right.scaleX, progress), scaleY: lerp(left.scaleY, right.scaleY, progress),
		skew: lerp(left.skew, right.skew, progress),
	}
	return Translation(parts.x, parts.y).Multiply(Rotation(parts.rotation)).
		Multiply(Skewing(parts.skew, 0)).Multiply(Scaling(parts.scaleX, parts.scaleY))
}

// Translation returns a matrix that moves points by x and y.
func Translation(x, y float32) Matrix { return Matrix{A: 1, D: 1, E: x, F: y} }

// Scaling returns a matrix that multiplies x and y by the given factors.
func Scaling(x, y float32) Matrix { return Matrix{A: x, D: y} }

// Rotation returns a matrix that rotates points by radians around the origin.
func Rotation(radians float32) Matrix {
	sin, cos := float32(math.Sin(float64(radians))), float32(math.Cos(float64(radians)))
	return Matrix{A: cos, B: sin, C: -sin, D: cos}
}

// Skewing returns a matrix with tangent angles around the x and y axes.
func Skewing(x, y float32) Matrix {
	return Matrix{A: 1, B: float32(math.Tan(float64(y))), C: float32(math.Tan(float64(x))), D: 1}
}

func transformName(name string) (TransformKind, bool) {
	switch name {
	case "translate":
		return TransformTranslate, true
	case "translatex":
		return TransformTranslateX, true
	case "translatey":
		return TransformTranslateY, true
	case "scale":
		return TransformScale, true
	case "scalex":
		return TransformScaleX, true
	case "scaley":
		return TransformScaleY, true
	case "rotate":
		return TransformRotate, true
	case "skew":
		return TransformSkew, true
	case "skewx":
		return TransformSkewX, true
	case "skewy":
		return TransformSkewY, true
	case "matrix":
		return TransformMatrix, true
	default:
		return 0, false
	}
}

func validTransformArgCount(kind TransformKind, count int) bool {
	switch kind {
	case TransformTranslate, TransformScale, TransformSkew:
		return count == oneValue || count == twoValues
	case TransformTranslateX, TransformTranslateY, TransformScaleX, TransformScaleY,
		TransformRotate, TransformSkewX, TransformSkewY:
		return count == oneValue
	case TransformMatrix:
		return count == transformMatrixValues
	default:
		return false
	}
}

func (c *valueCompiler) compileTransform(open theme.Token, inside []theme.Token) (int32, bool) {
	name := strings.ToLower(strings.TrimSuffix(open.Text, "("))
	kind, ok := transformName(name)
	if !ok {
		c.error(open.Pos, "unknown transform function "+name)
		return noExpr, false
	}
	parts := transformArguments(inside)
	if !validTransformArgCount(kind, len(parts)) {
		c.error(open.Pos, "wrong argument count for "+name+"()")
		return noExpr, false
	}
	first, previous := int32(noExpr), int32(noExpr)
	for _, part := range parts {
		expr, ok := c.compile(part)
		if !ok {
			return noExpr, false
		}
		wrapper := c.newExpr(exprNode{kind: exprSequence, first: expr, pos: part[0].Pos})
		if first == noExpr {
			first = wrapper
		} else {
			c.sheet.exprs[previous].next = wrapper
		}
		previous = wrapper
	}
	return c.newExpr(exprNode{kind: exprTransform, name: name, first: first, pos: open.Pos}), true
}

func transformArguments(tokens []theme.Token) [][]theme.Token {
	if _, _, comma := cutTopLevel(tokens, ","); comma {
		return splitTopLevel(tokens, ",")
	}
	var parts [][]theme.Token
	start, depth := 0, 0
	for index, token := range tokens {
		if index > start && depth == 0 && token.SpaceBefore {
			parts = append(parts, tokens[start:index])
			start = index
		}
		if token.Kind == theme.TokenFunction || token.Text == "(" {
			depth++
			continue
		}
		if token.Text == ")" {
			depth--
		}
	}
	return append(parts, tokens[start:])
}

func (c *evalContext) evalTransform(index int32) (Value, bool) {
	node := &c.sheet.exprs[index]
	kind, ok := transformName(node.name)
	if !ok {
		return Value{}, false
	}
	var storage [transformMaxArguments]Value
	arguments := storage[:0]
	for child := node.first; child != noExpr; child = c.sheet.exprs[child].next {
		value, ok := c.evalTransformArgument(child)
		if !ok {
			return Value{}, false
		}
		arguments = append(arguments, value)
	}
	if !validTransformArgCount(kind, len(arguments)) {
		return Value{}, false
	}
	function := c.vars.storage.newTransform()
	*function = TransformFunction{Kind: kind}
	switch kind {
	case TransformTranslate, TransformTranslateX, TransformTranslateY:
		for index, argument := range arguments {
			length, ok := valueLength(argument, c.node, c.fontSize)
			if !ok {
				return Value{}, false
			}
			function.Lengths[index] = length
		}
	case TransformScale, TransformScaleX, TransformScaleY:
		for index, argument := range arguments {
			if argument.Kind != ValueNumber {
				return Value{}, false
			}
			function.Numbers[index] = argument.Number
		}
		if len(arguments) == 1 && kind == TransformScale {
			function.Numbers[1] = function.Numbers[0]
		}
	case TransformRotate, TransformSkew, TransformSkewX, TransformSkewY:
		for index, argument := range arguments {
			angle, ok := transformAngle(argument)
			if !ok {
				return Value{}, false
			}
			function.Numbers[index] = angle
		}
	case TransformMatrix:
		for index, argument := range arguments {
			if argument.Kind != ValueNumber {
				return Value{}, false
			}
			function.Numbers[index] = argument.Number
		}
	}
	return Value{Kind: ValueTransform, Transform: function}, true
}

func (c *evalContext) evalTransformArgument(index int32) (Value, bool) {
	if index == noExpr {
		return Value{}, false
	}
	node := &c.sheet.exprs[index]
	switch node.kind {
	case exprLiteral:
		return node.value, true
	case exprSequence:
		value := Value{}
		count := 0
		for child := node.first; child != noExpr; child = c.sheet.exprs[child].next {
			childValue, ok := c.evalTransformArgument(child)
			if !ok {
				return Value{}, false
			}
			value = childValue
			count++
			if count > 1 {
				return Value{}, false
			}
		}
		return value, count == 1
	case exprVar:
		entry := c.vars.find(node.name, node.variable)
		if entry != nil {
			values, ok := c.resolveEntry(entry)
			if ok {
				if len(values) != 1 {
					return Value{}, false
				}
				return values[0], true
			}
		}
		return c.evalTransformArgument(node.first)
	case exprCalc, exprMin, exprMax, exprClamp, exprTransform:
		return c.evalSingle(index)
	}
	return Value{}, false
}

func transformAngle(value Value) (float32, bool) {
	if value.Kind == ValueAngle {
		return value.Number, true
	}
	if value.Kind == ValueNumber && value.Number == 0 {
		return 0, true
	}
	return 0, false
}

func angleNumber(number float32, unit string) (float32, bool) {
	switch strings.ToLower(unit) {
	case "deg":
		return number * angleRadiansTurn / angleFullTurn, true
	case "grad":
		return number * math.Pi / angleGradHalfTurn, true
	case "rad":
		return number, true
	case "turn":
		return number * angleRadiansTurn, true
	default:
		return 0, false
	}
}

// ParseValue parses one bound custom-property value using CSS value syntax.
func ParseValue(text string) (Value, bool) {
	text = strings.TrimSpace(text)
	if text == "" {
		return Value{}, false
	}
	if color, ok := parseHexColor(text); ok {
		return Value{Kind: ValueColor, Color: color}, true
	}
	if color, ok := namedColor(text); ok {
		return Value{Kind: ValueColor, Color: color}, true
	}
	number, unit, ok := parseNumberUnit(text)
	if !ok {
		return Value{Kind: ValueKeyword, Text: text}, true
	}
	if unit == "" {
		return Value{Kind: ValueNumber, Number: number}, true
	}
	if angle, ok := angleNumber(number, unit); ok {
		return Value{Kind: ValueAngle, Number: angle}, true
	}
	lengthUnit, ok := parseUnit(unit)
	if !ok {
		return Value{Kind: ValueKeyword, Text: text}, true
	}
	return Value{Kind: ValueLength, Length: Length{Value: number, Unit: lengthUnit}}, true
}

func appendTransforms(dst []TransformFunction, values []Value) []TransformFunction {
	for _, value := range values {
		if value.Kind == ValueTransform && value.Transform != nil {
			dst = append(dst, *value.Transform)
		}
	}
	return dst
}

func applyTransformOrigin(values []Value, context *evalContext, out *Computed) {
	if len(values) == 0 || len(values) > twoValues {
		return
	}
	first, firstOK := transformOriginValue(values[0], context)
	second, secondOK := transformOriginValue(values[len(values)-1], context)
	if len(values) == oneValue {
		second = Length{Value: defaultObjectPositionPct, Unit: Percent}
		if values[0].Kind == ValueKeyword && (strings.EqualFold(values[0].Text, "top") || strings.EqualFold(values[0].Text, "bottom")) {
			first = Length{Value: defaultObjectPositionPct, Unit: Percent}
			second, secondOK = transformOriginValue(values[0], context)
		}
	}
	if len(values) == twoValues && values[0].Kind == ValueKeyword && values[1].Kind == ValueKeyword {
		if strings.EqualFold(values[0].Text, "top") || strings.EqualFold(values[0].Text, "bottom") {
			first, second = second, first
		}
	}
	if firstOK && secondOK {
		out.TransformOrigin = [2]Length{first, second}
	}
}

func transformOriginValue(value Value, context *evalContext) (Length, bool) {
	if value.Kind == ValueKeyword {
		switch strings.ToLower(value.Text) {
		case "left", "top":
			return Length{Unit: Percent}, true
		case "right", "bottom":
			return Length{Value: percentBase, Unit: Percent}, true
		case "center":
			return Length{Value: defaultObjectPositionPct, Unit: Percent}, true
		}
	}
	length, ok := valueLength(value, context.node, context.fontSize)
	return length, ok
}

func validTransformDeclaration(tokens []theme.Token) bool {
	if len(tokens) == oneValue && tokens[0].Kind == theme.TokenIdent && strings.EqualFold(tokens[0].Text, "none") {
		return true
	}
	for index := 0; index < len(tokens); index++ {
		token := tokens[index]
		if token.Kind != theme.TokenFunction {
			return false
		}
		name := strings.ToLower(strings.TrimSuffix(token.Text, "("))
		if name == "var" {
			index = functionEnd(tokens, index) - 1
			continue
		}
		if _, ok := transformName(name); !ok {
			return false
		}
		index = functionEnd(tokens, index) - 1
	}
	return len(tokens) > 0
}
