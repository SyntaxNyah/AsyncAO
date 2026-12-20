package uikit

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/SyntaxNyah/AsyncAO/internal/theme"
)

const (
	maxExprOps            = 64
	noField               = Field(-1)
	noExpressionNode      = int32(-1)
	decimalBase           = 10
	valueIntBits          = 64
	quotedPairLen         = 2
	logicalOperatorLength = 2
)

type valueRef struct {
	binding int
	field   Field
	row     uint32
}

type expressionPart struct {
	literal string
	ref     valueRef
	binding bool
}

type valueExpression struct {
	parts []expressionPart
}

type conditionKind uint8

const (
	conditionLiteral conditionKind = iota
	conditionRef
	conditionNot
	conditionAnd
	conditionOr
	conditionEqual
	conditionNotEqual
)

type conditionOp struct {
	kind        conditionKind
	literal     Value
	ref         valueRef
	left, right int32
}

type compiledCondition struct {
	ops  []conditionOp
	root int32
}

type actionArg struct {
	literal Value
	ref     valueRef
	binding bool
}

type actionBuiltin uint8

const (
	actionFeature actionBuiltin = iota
	actionScreen
)

type compiledAction struct {
	builtin actionBuiltin
	binding int
	args    []actionArg
}

type nodeAction struct {
	event  string
	action *compiledAction
}

type compileScope struct {
	parent *compileScope
	alias  string
	row    uint32
	list   int
}

func (c *screenCompiler) resolveRef(name string, scope *compileScope, pos theme.Pos) (valueRef, bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		c.error(pos, "empty binding name")
		return valueRef{}, false
	}
	first, fieldName, rowRef := strings.Cut(name, ".")
	for current := scope; current != nil; current = current.parent {
		if current.alias != first {
			continue
		}
		if !rowRef || fieldName == "" {
			c.error(pos, "row binding "+name+" needs a field")
			return valueRef{}, false
		}
		field, ok := c.bindings.fields[current.list][fieldName]
		if !ok {
			c.error(pos, "unknown row field "+name)
			return valueRef{}, false
		}
		return valueRef{binding: current.list, field: field, row: current.row}, true
	}
	index, ok := c.bindings.byName[name]
	if !ok {
		c.error(pos, "unknown binding "+name)
		return valueRef{}, false
	}
	switch c.bindings.list[index].kind {
	case bindingTextPointer, bindingBoolPointer, bindingIntPointer, bindingTextFunc:
		return valueRef{binding: index, field: noField}, true
	default:
		c.error(pos, "binding "+name+" is not a value")
		return valueRef{}, false
	}
}

func (c *screenCompiler) compileValueExpression(text string, scope *compileScope, pos theme.Pos) valueExpression {
	var expression valueExpression
	literalStart := 0
	flush := func(end int) {
		if end > literalStart {
			expression.parts = append(expression.parts, expressionPart{literal: text[literalStart:end]})
		}
	}
	for index := 0; index < len(text); {
		if index+1 < len(text) && (text[index:index+2] == "{{" || text[index:index+2] == "}}") {
			flush(index)
			expression.parts = append(expression.parts, expressionPart{literal: text[index : index+1]})
			index += 2
			literalStart = index
			continue
		}
		if text[index] != '{' {
			index++
			continue
		}
		end := strings.IndexByte(text[index+1:], '}')
		if end < 0 {
			c.error(pos, "unclosed binding in "+text)
			return expression
		}
		end += index + 1
		flush(index)
		ref, ok := c.resolveRef(text[index+1:end], scope, pos)
		if ok {
			expression.parts = append(expression.parts, expressionPart{ref: ref, binding: true})
		}
		index = end + 1
		literalStart = index
	}
	flush(len(text))
	return expression
}

func (c *screenCompiler) compileCondition(text string, scope *compileScope, pos theme.Pos) compiledCondition {
	parser := conditionParser{compiler: c, source: text, scope: scope, pos: pos, root: noExpressionNode}
	root := parser.parseOr()
	parser.space()
	if parser.index != len(parser.source) {
		c.error(pos, "unexpected text in condition "+text)
	}
	if len(parser.ops) == 0 {
		return compiledCondition{root: noExpressionNode}
	}
	return compiledCondition{ops: parser.ops, root: root}
}

type conditionParser struct {
	compiler *screenCompiler
	source   string
	scope    *compileScope
	pos      theme.Pos
	ops      []conditionOp
	index    int
	root     int32
}

func (p *conditionParser) space() {
	for p.index < len(p.source) && unicode.IsSpace(rune(p.source[p.index])) {
		p.index++
	}
}

func (p *conditionParser) take(text string) bool {
	p.space()
	if !strings.HasPrefix(p.source[p.index:], text) {
		return false
	}
	p.index += len(text)
	return true
}

func (p *conditionParser) append(op conditionOp) int32 {
	if len(p.ops) >= maxExprOps {
		p.compiler.error(p.pos, "condition exceeds maxExprOps")
		return noExpressionNode
	}
	p.ops = append(p.ops, op)
	return int32(len(p.ops) - 1)
}

func (p *conditionParser) parseOr() int32 {
	left := p.parseAnd()
	for {
		p.space()
		if !strings.HasPrefix(p.source[p.index:], "||") {
			return left
		}
		p.index += logicalOperatorLength
		right := p.parseAnd()
		left = p.append(conditionOp{kind: conditionOr, left: left, right: right})
	}
}

func (p *conditionParser) parseAnd() int32 {
	left := p.parseComparison()
	for {
		p.space()
		if !strings.HasPrefix(p.source[p.index:], "&&") {
			return left
		}
		p.index += logicalOperatorLength
		right := p.parseComparison()
		left = p.append(conditionOp{kind: conditionAnd, left: left, right: right})
	}
}

func (p *conditionParser) parseComparison() int32 {
	left := p.parseUnary()
	p.space()
	kind := conditionEqual
	operator := "=="
	if strings.HasPrefix(p.source[p.index:], "!=") {
		kind = conditionNotEqual
		operator = "!="
	} else if !strings.HasPrefix(p.source[p.index:], "==") {
		return left
	}
	p.index += len(operator)
	right := p.parseUnary()
	return p.append(conditionOp{kind: kind, left: left, right: right})
}

func (p *conditionParser) parseUnary() int32 {
	if p.take("!") {
		return p.append(conditionOp{kind: conditionNot, left: p.parseUnary()})
	}
	return p.parsePrimary()
}

func (p *conditionParser) parsePrimary() int32 {
	p.space()
	if p.index >= len(p.source) {
		p.compiler.error(p.pos, "condition needs a value")
		return noExpressionNode
	}
	if p.take("(") {
		inside := p.parseOr()
		if !p.take(")") {
			p.compiler.error(p.pos, "unclosed parenthesis in condition")
		}
		return inside
	}
	if p.source[p.index] == '{' {
		end := strings.IndexByte(p.source[p.index+1:], '}')
		if end < 0 {
			p.compiler.error(p.pos, "unclosed binding in condition")
			return noExpressionNode
		}
		end += p.index + 1
		name := p.source[p.index+1 : end]
		p.index = end + 1
		ref, ok := p.compiler.resolveRef(name, p.scope, p.pos)
		if !ok {
			return noExpressionNode
		}
		return p.append(conditionOp{kind: conditionRef, ref: ref})
	}
	if p.source[p.index] == '\'' || p.source[p.index] == '"' {
		quote := p.source[p.index]
		end := p.index + 1
		for end < len(p.source) && p.source[end] != quote {
			end++
		}
		if end >= len(p.source) {
			p.compiler.error(p.pos, "unclosed string in condition")
			return noExpressionNode
		}
		literal := p.source[p.index+1 : end]
		p.index = end + 1
		return p.append(conditionOp{kind: conditionLiteral, literal: String(literal)})
	}
	start := p.index
	for p.index < len(p.source) {
		char := rune(p.source[p.index])
		if unicode.IsSpace(char) || strings.ContainsRune("!&|=()", char) {
			break
		}
		p.index++
	}
	word := p.source[start:p.index]
	if word == "" {
		p.compiler.error(p.pos, "condition needs a value")
		return noExpressionNode
	}
	switch word {
	case "true":
		return p.append(conditionOp{kind: conditionLiteral, literal: Bool(true)})
	case "false":
		return p.append(conditionOp{kind: conditionLiteral, literal: Bool(false)})
	}
	if integer, err := strconv.ParseInt(word, decimalBase, valueIntBits); err == nil {
		return p.append(conditionOp{kind: conditionLiteral, literal: Int(integer)})
	}
	ref, ok := p.compiler.resolveRef(word, p.scope, p.pos)
	if !ok {
		return noExpressionNode
	}
	return p.append(conditionOp{kind: conditionRef, ref: ref})
}

func (c *screenCompiler) compileAction(text string, scope *compileScope, pos theme.Pos) *compiledAction {
	text = strings.TrimSpace(text)
	open := strings.IndexByte(text, '(')
	name := text
	inside := ""
	if open >= 0 {
		if open == 0 || !strings.HasSuffix(text, ")") {
			c.error(pos, "action must be name(arguments): "+text)
			return nil
		}
		name = strings.TrimSpace(text[:open])
		inside = strings.TrimSpace(text[open+1 : len(text)-1])
	}
	args := splitActionArgs(inside)
	if name == "screen" {
		if len(args) != 1 {
			c.error(pos, "screen() needs one argument")
			return nil
		}
		arg, ok := c.compileActionArg(args[0], scope, pos)
		if !ok {
			return nil
		}
		return &compiledAction{builtin: actionScreen, args: []actionArg{arg}}
	}
	index, ok := c.bindings.byName[name]
	if !ok || c.bindings.list[index].kind != bindingAction {
		c.error(pos, "unknown action "+name)
		return nil
	}
	binding := &c.bindings.list[index]
	if len(args) != binding.params {
		c.error(pos, "action "+name+" has the wrong argument count")
		return nil
	}
	action := &compiledAction{binding: index, args: make([]actionArg, 0, len(args))}
	for _, source := range args {
		arg, ok := c.compileActionArg(source, scope, pos)
		if !ok {
			return nil
		}
		action.args = append(action.args, arg)
	}
	return action
}

func splitActionArgs(source string) []string {
	if strings.TrimSpace(source) == "" {
		return nil
	}
	var args []string
	start, depth := 0, 0
	var quote byte
	for index := 0; index < len(source); index++ {
		char := source[index]
		if quote != 0 {
			if char == quote && (index == 0 || source[index-1] != '\\') {
				quote = 0
			}
			continue
		}
		if char == '\'' || char == '"' {
			quote = char
			continue
		}
		switch char {
		case '{', '(':
			depth++
		case '}', ')':
			depth--
		case ',':
			if depth == 0 {
				args = append(args, strings.TrimSpace(source[start:index]))
				start = index + 1
			}
		}
	}
	return append(args, strings.TrimSpace(source[start:]))
}

func (c *screenCompiler) compileActionArg(source string, scope *compileScope, pos theme.Pos) (actionArg, bool) {
	source = strings.TrimSpace(source)
	if source == "" {
		c.error(pos, "empty action argument")
		return actionArg{}, false
	}
	if strings.HasPrefix(source, "{") && strings.HasSuffix(source, "}") {
		ref, ok := c.resolveRef(source[1:len(source)-1], scope, pos)
		return actionArg{ref: ref, binding: true}, ok
	}
	if source[0] == '\'' || source[0] == '"' {
		if len(source) < quotedPairLen || source[len(source)-1] != source[0] {
			c.error(pos, "unclosed string action argument")
			return actionArg{}, false
		}
	}
	return actionArg{literal: literalValue(source)}, true
}

func literalValue(source string) Value {
	source = strings.TrimSpace(source)
	if len(source) >= quotedPairLen && (source[0] == '\'' || source[0] == '"') && source[len(source)-1] == source[0] {
		return String(source[1 : len(source)-1])
	}
	if integer, err := strconv.ParseInt(source, decimalBase, valueIntBits); err == nil {
		return Int(integer)
	}
	switch source {
	case "true":
		return Bool(true)
	case "false":
		return Bool(false)
	default:
		return String(source)
	}
}
