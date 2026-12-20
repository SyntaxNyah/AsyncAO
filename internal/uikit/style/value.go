package style

import (
	"math"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/helper/parse"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
)

const (
	noExpr              = -1
	percentBase         = 100
	colorChannelMax     = 255
	alphaMax            = 255
	shortHexDigits      = 3
	longHexDigits       = 6
	alphaHexDigits      = 8
	defaultFontSize     = 16
	defaultWindowWidth  = 1280
	defaultWindowHeight = 720
	alphaChannel        = threeValues
)

// ValueKind identifies a computed custom-property value.
type ValueKind uint8

const (
	ValueInvalid ValueKind = iota
	ValueLength
	ValueColor
	ValueNumber
	ValueKeyword
	ValueString
	ValueURL
	ValueTime
	ValueAngle
	ValueTransform
	ValueGradient
	ValueShadow
	ValueAttr
	ValueTiming
)

// Value is one value in a custom property. Text holds keywords, strings, URLs and time units.
type Value struct {
	Kind      ValueKind
	Length    Length
	Color     Color
	Number    float32
	Text      string
	Transform *TransformFunction
	Gradient  *Gradient
	Shadow    *BoxShadow
	Timing    *TimingFunction
}

type exprKind uint8

const (
	exprLiteral exprKind = iota
	exprSequence
	exprVar
	exprCalc
	exprMin
	exprMax
	exprClamp
	exprTransform
)

type exprNode struct {
	kind        exprKind
	value       Value
	name        string
	op          CalcOp
	first, next int32
	variable    int32
	second      int32
	pos         theme.Pos
}

type valueCompiler struct {
	sheet     *Sheet
	probs     *[]theme.Problem
	mathDepth int
}

func (c *valueCompiler) compile(tokens []theme.Token) (int32, bool) {
	if len(tokens) == 0 {
		return noExpr, false
	}
	first := int32(noExpr)
	previous := int32(noExpr)
	count := 0
	for index := 0; index < len(tokens); {
		tok := tokens[index]
		end := index + 1
		var node int32
		var ok bool
		if tok.Kind == theme.TokenFunction {
			end = functionEnd(tokens, index)
			if end > len(tokens) {
				c.error(tok.Pos, "unclosed function "+tok.Text)
				return noExpr, false
			}
			node, ok = c.compileFunction(tokens[index:end])
		} else {
			node, ok = c.compileLiteral(tok)
		}
		if !ok {
			return noExpr, false
		}
		if first == noExpr {
			first = node
		} else {
			c.sheet.exprs[previous].next = node
		}
		previous = node
		count++
		index = end
	}
	if count == 1 {
		return first, true
	}
	sequence := c.newExpr(exprNode{kind: exprSequence, first: first, pos: tokens[0].Pos})
	return sequence, true
}

func (c *valueCompiler) compileFunction(tokens []theme.Token) (int32, bool) {
	open := tokens[0]
	name := strings.ToLower(strings.TrimSuffix(open.Text, "("))
	inside := tokens[1 : len(tokens)-1]
	switch name {
	case "var":
		return c.compileVar(open, inside)
	case "calc":
		return c.compileCalc(open, inside)
	case "min", "max":
		c.mathDepth++
		node, ok := c.compileMinMax(open, inside, name == "min")
		if ok {
			node, ok = c.validateMath(open, node, inside)
		}
		c.mathDepth--
		return node, ok
	case "clamp":
		c.mathDepth++
		node, ok := c.compileClamp(open, inside)
		if ok {
			node, ok = c.validateMath(open, node, inside)
		}
		c.mathDepth--
		return node, ok
	case "rgb", "rgba":
		color, ok := parseRGBColor(name, inside)
		if !ok {
			c.error(open.Pos, "invalid "+name+"() colour")
			return noExpr, false
		}
		return c.newExpr(exprNode{kind: exprLiteral, value: Value{Kind: ValueColor, Color: color}, pos: open.Pos}), true
	case "linear-gradient":
		return c.compileGradient(tokens, GradientLinear, false)
	case "repeating-linear-gradient":
		return c.compileGradient(tokens, GradientLinear, true)
	case "radial-gradient":
		return c.compileGradient(tokens, GradientRadial, false)
	case "repeating-radial-gradient":
		return c.compileGradient(tokens, GradientRadial, true)
	case "attr":
		return c.compileAttr(open, inside)
	case "counter", "counters":
		c.notice(open.Pos, name+"() in content is not supported")
		return c.newExpr(exprNode{kind: exprLiteral, value: Value{Kind: ValueInvalid}, pos: open.Pos}), true
	case "cubic-bezier":
		return c.compileCubicBezier(open, inside)
	case "steps":
		return c.compileSteps(open, inside)
	case "url":
		if len(inside) != 1 || inside[0].Kind != theme.TokenString && inside[0].Kind != theme.TokenIdent {
			c.error(open.Pos, "url() needs one string")
			return noExpr, false
		}
		text := inside[0].Text
		if inside[0].Kind == theme.TokenString {
			text = unquoteCSS(text)
		}
		return c.newExpr(exprNode{kind: exprLiteral, value: Value{Kind: ValueURL, Text: text}, pos: open.Pos}), true
	default:
		if _, ok := transformName(name); ok {
			return c.compileTransform(open, inside)
		}
		// Grid track functions stay as one compiled keyword; the track parser
		// resolves their var() terms before parsing each term.
		if containsVar(inside) && name != "repeat" && name != "minmax" {
			c.error(open.Pos, "var() inside "+name+"() is not supported")
			return noExpr, false
		}
		text := formatRawTokens(tokens)
		return c.newExpr(exprNode{kind: exprLiteral, value: Value{Kind: ValueKeyword, Text: text}, pos: open.Pos}), true
	}
}

func (c *valueCompiler) compileVar(open theme.Token, inside []theme.Token) (int32, bool) {
	name, fallbackTokens, hasFallback := cutTopLevel(inside, ",")
	if len(name) != 1 || name[0].Kind != theme.TokenIdent || !isCustomProperty(name[0].Text) || hasFallback && len(fallbackTokens) == 0 {
		c.error(open.Pos, "var() needs a custom property and an optional fallback")
		return noExpr, false
	}
	node := exprNode{kind: exprVar, name: name[0].Text, variable: c.sheet.variableID(name[0].Text), first: noExpr, pos: open.Pos}
	if hasFallback {
		fallback, ok := c.compile(fallbackTokens)
		if !ok {
			return noExpr, false
		}
		node.first = fallback
	}
	return c.newExpr(node), true
}

func (c *valueCompiler) compileCalc(open theme.Token, inside []theme.Token) (int32, bool) {
	c.mathDepth++
	defer func() { c.mathDepth-- }()
	parser := calcParser{compiler: c, tokens: inside, pos: open.Pos}
	node, ok := parser.parseSum()
	if !ok {
		return noExpr, false
	}
	if parser.index != len(inside) {
		c.error(inside[parser.index].Pos, "unexpected token in calc()")
		return noExpr, false
	}
	return c.validateMath(open, node, inside)
}

func (c *valueCompiler) validateMath(open theme.Token, node int32, inside []theme.Token) (int32, bool) {
	if containsVar(inside) {
		return node, true
	}
	var vars Vars
	var computed Computed
	context := evalContext{sheet: c.sheet, vars: &vars, computed: &computed, fontSize: defaultFontSize}
	length, ok := context.evalCalculation(node)
	if !ok {
		c.error(open.Pos, "invalid math function arithmetic")
		return noExpr, false
	}
	if c.mathDepth == 1 && length.Unit == UnitNumber {
		c.error(open.Pos, "number-only math functions are not supported")
		return noExpr, false
	}
	return node, true
}

func (c *valueCompiler) compileMinMax(open theme.Token, inside []theme.Token, min bool) (int32, bool) {
	parts := splitTopLevel(inside, ",")
	if len(parts) == 0 {
		c.error(open.Pos, open.Text+"needs at least one argument")
		return noExpr, false
	}
	kind := exprMax
	if min {
		kind = exprMin
	}
	return c.compileArguments(open, parts, kind)
}

func (c *valueCompiler) compileClamp(open theme.Token, inside []theme.Token) (int32, bool) {
	parts := splitTopLevel(inside, ",")
	if len(parts) != threeValues {
		c.error(open.Pos, "clamp() needs minimum, preferred and maximum")
		return noExpr, false
	}
	return c.compileArguments(open, parts, exprClamp)
}

func (c *valueCompiler) compileArguments(open theme.Token, parts [][]theme.Token, kind exprKind) (int32, bool) {
	first := int32(noExpr)
	previous := int32(noExpr)
	for _, part := range parts {
		node, ok := c.compile(part)
		if !ok {
			return noExpr, false
		}
		if first == noExpr {
			first = node
		} else {
			c.sheet.exprs[previous].next = node
		}
		previous = node
	}
	return c.newExpr(exprNode{kind: kind, first: first, pos: open.Pos}), true
}

func (c *valueCompiler) compileLiteral(tok theme.Token) (int32, bool) {
	value := Value{Kind: ValueKeyword, Text: tok.Text}
	switch tok.Kind {
	case theme.TokenNumber:
		number, unit, ok := parseNumberUnit(tok.Text)
		if !ok {
			c.error(tok.Pos, "invalid number "+tok.Text)
			return noExpr, false
		}
		if unit == "" {
			value = Value{Kind: ValueNumber, Number: number}
		} else if strings.EqualFold(unit, "ms") || strings.EqualFold(unit, "s") {
			value = Value{Kind: ValueTime, Number: number, Text: strings.ToLower(unit)}
		} else if angle, ok := angleNumber(number, unit); ok {
			value = Value{Kind: ValueAngle, Number: angle}
		} else {
			lengthUnit, ok := parseUnit(unit)
			if !ok {
				c.error(tok.Pos, "unknown unit in "+tok.Text)
				return noExpr, false
			}
			value = Value{Kind: ValueLength, Length: Length{Value: number, Unit: lengthUnit}}
		}
	case theme.TokenHash:
		color, ok := parseHexColor(tok.Text)
		if !ok {
			c.error(tok.Pos, "invalid colour "+tok.Text)
			return noExpr, false
		}
		value = Value{Kind: ValueColor, Color: color}
	case theme.TokenIdent:
		if color, ok := namedColor(tok.Text); ok {
			value = Value{Kind: ValueColor, Color: color}
		}
	case theme.TokenString:
		value = Value{Kind: ValueString, Text: unquoteCSS(tok.Text)}
	case theme.TokenDelim:
	default:
		c.error(tok.Pos, "invalid value token "+tok.Text)
		return noExpr, false
	}
	return c.newExpr(exprNode{kind: exprLiteral, value: value, pos: tok.Pos}), true
}

func (c *valueCompiler) newExpr(node exprNode) int32 {
	if node.kind == exprLiteral {
		node.first = noExpr
	}
	if node.next == 0 {
		node.next = noExpr
	}
	c.sheet.exprs = append(c.sheet.exprs, node)
	return int32(len(c.sheet.exprs) - 1)
}

func (c *valueCompiler) error(pos theme.Pos, msg string) {
	*c.probs = appendProblem(*c.probs, theme.Problem{Pos: pos, Msg: msg, Kind: theme.ProblemError})
}

func functionEnd(tokens []theme.Token, start int) int {
	depth := 1
	for index := start + 1; index < len(tokens); index++ {
		tok := tokens[index]
		if tok.Kind == theme.TokenFunction || tok.Text == "(" {
			depth++
			continue
		}
		if tok.Text != ")" {
			continue
		}
		depth--
		if depth == 0 {
			return index + 1
		}
	}
	return len(tokens) + 1
}

func cutTopLevel(tokens []theme.Token, separator string) (before, after []theme.Token, found bool) {
	depth := 0
	for index, tok := range tokens {
		if tok.Kind == theme.TokenFunction || tok.Text == "(" {
			depth++
			continue
		}
		if tok.Text == ")" {
			depth--
			continue
		}
		if depth == 0 && tok.Text == separator {
			return tokens[:index], tokens[index+1:], true
		}
	}
	return tokens, nil, false
}

func splitTopLevel(tokens []theme.Token, separator string) [][]theme.Token {
	var parts [][]theme.Token
	start := 0
	depth := 0
	for index := 0; index < len(tokens); index++ {
		tok := tokens[index]
		if tok.Kind == theme.TokenFunction || tok.Text == "(" {
			depth++
			continue
		}
		if tok.Text == ")" {
			depth--
			continue
		}
		if depth == 0 && tok.Text == separator {
			parts = append(parts, tokens[start:index])
			start = index + 1
		}
	}
	parts = append(parts, tokens[start:])
	return parts
}

func containsVar(tokens []theme.Token) bool {
	for _, tok := range tokens {
		if tok.Kind == theme.TokenFunction && strings.EqualFold(strings.TrimSuffix(tok.Text, "("), "var") {
			return true
		}
	}
	return false
}

func formatRawTokens(tokens []theme.Token) string {
	var out strings.Builder
	for _, tok := range tokens {
		if tok.SpaceBefore && out.Len() > 0 {
			out.WriteByte(' ')
		}
		out.WriteString(tok.Text)
	}
	return out.String()
}

func parseNumberUnit(text string) (float32, string, bool) {
	index := 0
	if index < len(text) && (text[index] == '+' || text[index] == '-') {
		index++
	}
	for index < len(text) && text[index] >= '0' && text[index] <= '9' {
		index++
	}
	if index < len(text) && text[index] == '.' {
		index++
		for index < len(text) && text[index] >= '0' && text[index] <= '9' {
			index++
		}
	}
	if index < len(text) && (text[index] == 'e' || text[index] == 'E') {
		end := index + 1
		if end < len(text) && (text[end] == '+' || text[end] == '-') {
			end++
		}
		digits := end
		for end < len(text) && text[end] >= '0' && text[end] <= '9' {
			end++
		}
		if end > digits {
			index = end
		}
	}
	number, ok := parse.Float32(text[:index])
	return number, text[index:], ok
}

func parseUnit(unit string) (Unit, bool) {
	switch strings.ToLower(unit) {
	case "%":
		return Percent, true
	case "px":
		return Px, true
	case "em":
		return Em, true
	case "rem":
		return Rem, true
	case "vw":
		return Vw, true
	case "vh":
		return Vh, true
	case "vmin":
		return Vmin, true
	case "vmax":
		return Vmax, true
	case "ch":
		return Ch, true
	case "ex":
		return Ex, true
	case "cqw":
		return Cqw, true
	case "cqh":
		return Cqh, true
	case "fr":
		return Fr, true
	default:
		return Px, false
	}
}

func parseHexColor(text string) (Color, bool) {
	const pairWidth = 2
	digits := strings.TrimPrefix(text, "#")
	if len(digits) == shortHexDigits {
		var expanded [longHexDigits]byte
		for index := 0; index < shortHexDigits; index++ {
			expanded[index*pairWidth] = digits[index]
			expanded[index*pairWidth+1] = digits[index]
		}
		digits = string(expanded[:])
	}
	if len(digits) != longHexDigits && len(digits) != alphaHexDigits {
		return Color{}, false
	}
	rgba, ok := parse.HexColor(digits)
	return Color{R: rgba.R, G: rgba.G, B: rgba.B, A: rgba.A}, ok
}

func parseRGBColor(name string, tokens []theme.Token) (Color, bool) {
	const blueChannel = 2
	parts := splitTopLevel(tokens, ",")
	want := threeValues
	if name == "rgba" {
		want = fourValues
	}
	if len(parts) != want {
		return Color{}, false
	}
	var channels [fourValues]float32
	channels[alphaChannel] = alphaMax
	for index, part := range parts {
		if len(part) != 1 || part[0].Kind != theme.TokenNumber {
			return Color{}, false
		}
		number, unit, ok := parseNumberUnit(part[0].Text)
		if !ok {
			return Color{}, false
		}
		if index < threeValues {
			if unit == "%" {
				number *= colorChannelMax / percentBase
			} else if unit != "" {
				return Color{}, false
			}
			channels[index] = number
			continue
		}
		if unit == "%" {
			number /= percentBase
		} else if unit != "" {
			return Color{}, false
		}
		channels[index] = number * alphaMax
	}
	return Color{
		R: colorByte(channels[0]),
		G: colorByte(channels[1]),
		B: colorByte(channels[blueChannel]),
		A: colorByte(channels[alphaChannel]),
	}, true
}

func colorByte(value float32) uint8 {
	if value <= 0 {
		return 0
	}
	if value >= colorChannelMax {
		return colorChannelMax
	}
	return uint8(math.Round(float64(value)))
}

func unquoteCSS(text string) string {
	const quotedPairLen = 2
	if len(text) < quotedPairLen {
		return text
	}
	quote := text[0]
	if (quote != '\'' && quote != '"') || text[len(text)-1] != quote {
		return text
	}
	text = text[1 : len(text)-1]
	if !strings.Contains(text, "\\") {
		return text
	}
	var out strings.Builder
	escaped := false
	for _, r := range text {
		if escaped {
			out.WriteRune(r)
			escaped = false
			continue
		}
		if r == '\\' {
			escaped = true
			continue
		}
		out.WriteRune(r)
	}
	if escaped {
		out.WriteByte('\\')
	}
	return out.String()
}

func absoluteLength(length Length, n NodeInfo, fontSize float32) Length {
	if length.Calc != nil {
		return length
	}
	windowWidth, windowHeight := n.WindowWidth, n.WindowHeight
	if windowWidth <= 0 {
		windowWidth = defaultWindowWidth
	}
	if windowHeight <= 0 {
		windowHeight = defaultWindowHeight
	}
	rootSize := n.RootFontSize
	if rootSize <= 0 {
		rootSize = defaultFontSize
	}
	switch length.Unit {
	case Em:
		length.Value *= fontSize
		length.Unit = Px
	case Rem:
		length.Value *= rootSize
		length.Unit = Px
	case Vw, Cqw:
		length.Value *= windowWidth / percentBase
		length.Unit = Px
	case Vh, Cqh:
		length.Value *= windowHeight / percentBase
		length.Unit = Px
	case Vmin:
		length.Value *= min(windowWidth, windowHeight) / percentBase
		length.Unit = Px
	case Vmax:
		length.Value *= max(windowWidth, windowHeight) / percentBase
		length.Unit = Px
	}
	return length
}

func valueLength(value Value, n NodeInfo, fontSize float32) (Length, bool) {
	switch value.Kind {
	case ValueLength:
		if value.Length.Unit == UnitNumber {
			return Length{}, false
		}
		return absoluteLength(value.Length, n, fontSize), true
	case ValueNumber:
		if value.Number == 0 {
			return Length{Unit: Px}, true
		}
	case ValueKeyword:
		if strings.EqualFold(value.Text, "auto") {
			return Length{Unit: Auto}, true
		}
	}
	return Length{}, false
}

func foldCalculation(op CalcOp, left, right Length, third *Length, vars *Vars) (Length, bool) {
	if !validCalculation(op, left, right, third) {
		return Length{}, false
	}
	mixed := left.Calc != nil || right.Calc != nil
	if op != CalcMultiply && op != CalcDivide {
		mixed = mixed || left.Unit != right.Unit
	}
	if third != nil {
		mixed = mixed || third.Calc != nil || third.Unit != left.Unit
	}
	result := left
	if op == CalcMultiply && left.Unit == UnitNumber && right.Unit != UnitNumber {
		result = right
	}
	if mixed {
		calc := vars.newCalc()
		*calc = Calc{Op: op, Left: left, Right: right}
		if third != nil {
			calc.Third = *third
		}
		result.Calc = calc
		return result, true
	}
	switch op {
	case CalcAdd:
		result.Value = left.Value + right.Value
	case CalcSubtract:
		result.Value = left.Value - right.Value
	case CalcMin:
		result.Value = min(left.Value, right.Value)
	case CalcMax:
		result.Value = max(left.Value, right.Value)
	case CalcClamp:
		result.Value = max(left.Value, min(right.Value, third.Value))
	case CalcMultiply:
		result.Value = left.Value * right.Value
	case CalcDivide:
		result.Value = left.Value / right.Value
	}
	return result, true
}

func validCalculation(op CalcOp, left, right Length, third *Length) bool {
	leftNumber, rightNumber := left.Unit == UnitNumber, right.Unit == UnitNumber
	switch op {
	case CalcMultiply:
		return validCalculationLength(left) && validCalculationLength(right) && (leftNumber || rightNumber)
	case CalcDivide:
		return rightNumber && validCalculationLength(left) && validCalculationLength(right) && (right.Calc != nil || right.Value != 0)
	case CalcAdd, CalcSubtract, CalcMin, CalcMax, CalcClamp:
		if leftNumber || rightNumber {
			if !leftNumber || !rightNumber || !validCalculationLength(left) || !validCalculationLength(right) {
				return false
			}
		} else if !validCalculationLength(left) || !validCalculationLength(right) {
			return false
		}
		if third != nil {
			thirdNumber := third.Unit == UnitNumber
			return thirdNumber == leftNumber && validCalculationLength(*third)
		}
		return true
	default:
		return false
	}
}

func validCalculationLength(length Length) bool {
	return length.Unit != Auto && length.Unit != MinContent && length.Unit != MaxContent
}
