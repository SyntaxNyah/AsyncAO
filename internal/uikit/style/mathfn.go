package style

import "github.com/SyntaxNyah/AsyncAO/internal/theme"

type calcParser struct {
	compiler *valueCompiler
	tokens   []theme.Token
	index    int
	pos      theme.Pos
}

func (p *calcParser) parseSum() (int32, bool) {
	left, ok := p.parseProduct()
	if !ok {
		return noExpr, false
	}
	for p.index < len(p.tokens) {
		tok := p.tokens[p.index]
		op := CalcAdd
		if tok.Text == "-" {
			op = CalcSubtract
		} else if tok.Text != "+" {
			break
		}
		p.index++
		right, ok := p.parseProduct()
		if !ok {
			return noExpr, false
		}
		left = p.binary(op, left, right, tok.Pos)
	}
	return left, true
}

func (p *calcParser) parseProduct() (int32, bool) {
	left, ok := p.parsePrimary()
	if !ok {
		return noExpr, false
	}
	for p.index < len(p.tokens) {
		tok := p.tokens[p.index]
		op := CalcMultiply
		if tok.Text == "/" {
			op = CalcDivide
		} else if tok.Text != "*" {
			break
		}
		p.index++
		right, ok := p.parsePrimary()
		if !ok {
			return noExpr, false
		}
		left = p.binary(op, left, right, tok.Pos)
	}
	return left, true
}

func (p *calcParser) parsePrimary() (int32, bool) {
	if p.index >= len(p.tokens) {
		p.compiler.error(p.pos, "calc() ends after an operator")
		return noExpr, false
	}
	tok := p.tokens[p.index]
	if tok.Text == "+" || tok.Text == "-" {
		p.index++
		operand, ok := p.parsePrimary()
		if !ok || tok.Text == "+" {
			return operand, ok
		}
		zero := p.compiler.newExpr(exprNode{kind: exprLiteral, value: Value{Kind: ValueNumber}, pos: tok.Pos})
		return p.binary(CalcSubtract, zero, operand, tok.Pos), true
	}
	if tok.Kind == theme.TokenFunction {
		end := functionEnd(p.tokens, p.index)
		if end > len(p.tokens) {
			p.compiler.error(tok.Pos, "unclosed function in calc()")
			return noExpr, false
		}
		node, ok := p.compiler.compileFunction(p.tokens[p.index:end])
		p.index = end
		return node, ok
	}
	if tok.Text == "(" {
		end := functionEnd(p.tokens, p.index)
		if end > len(p.tokens) {
			p.compiler.error(tok.Pos, "unclosed parenthesis in calc()")
			return noExpr, false
		}
		nested := calcParser{compiler: p.compiler, tokens: p.tokens[p.index+1 : end-1], pos: tok.Pos}
		node, ok := nested.parseSum()
		if ok && nested.index != len(nested.tokens) {
			p.compiler.error(nested.tokens[nested.index].Pos, "unexpected token in calc() parenthesis")
			ok = false
		}
		p.index = end
		return node, ok
	}
	if tok.Kind != theme.TokenNumber {
		p.compiler.error(tok.Pos, "calc() term must be a number, length or function")
		return noExpr, false
	}
	node, ok := p.compiler.compileLiteral(tok)
	p.index++
	return node, ok
}

func (p *calcParser) binary(op CalcOp, left, right int32, pos theme.Pos) int32 {
	return p.compiler.newExpr(exprNode{kind: exprCalc, op: op, first: left, second: right, pos: pos})
}

func (c *evalContext) evalCalculation(index int32) (Length, bool) {
	node := &c.sheet.exprs[index]
	switch node.kind {
	case exprCalc:
		left, ok := c.evalCalcOperand(node.first)
		if !ok {
			return Length{}, false
		}
		right, ok := c.evalCalcOperand(node.second)
		if !ok {
			return Length{}, false
		}
		return foldCalculation(node.op, left, right, nil, c.vars)
	case exprMin, exprMax:
		op := CalcMin
		if node.kind == exprMax {
			op = CalcMax
		}
		child := node.first
		result, ok := c.evalCalcOperand(child)
		if !ok {
			return Length{}, false
		}
		for child = c.sheet.exprs[child].next; child != noExpr; child = c.sheet.exprs[child].next {
			next, ok := c.evalCalcOperand(child)
			if !ok {
				return Length{}, false
			}
			result, ok = foldCalculation(op, result, next, nil, c.vars)
			if !ok {
				return Length{}, false
			}
		}
		return result, true
	case exprClamp:
		minimum, ok := c.evalCalcOperand(node.first)
		if !ok {
			return Length{}, false
		}
		preferredIndex := c.sheet.exprs[node.first].next
		preferred, ok := c.evalCalcOperand(preferredIndex)
		if !ok {
			return Length{}, false
		}
		maximumIndex := c.sheet.exprs[preferredIndex].next
		maximum, ok := c.evalCalcOperand(maximumIndex)
		if !ok {
			return Length{}, false
		}
		return foldCalculation(CalcClamp, minimum, preferred, &maximum, c.vars)
	default:
		return c.evalCalcOperand(index)
	}
}

func (c *evalContext) evalCalcOperand(index int32) (Length, bool) {
	if index == noExpr {
		return Length{}, false
	}
	node := &c.sheet.exprs[index]
	switch node.kind {
	case exprCalc, exprMin, exprMax, exprClamp:
		return c.evalCalculation(index)
	case exprSequence:
		if node.first == noExpr || c.sheet.exprs[node.first].next != noExpr {
			return Length{}, false
		}
		return c.evalCalcOperand(node.first)
	}
	value, ok := c.evalSingle(index)
	if !ok {
		return Length{}, false
	}
	if value.Kind == ValueNumber {
		return Length{Value: value.Number, Unit: UnitNumber}, true
	}
	return valueLength(value, c.node, c.fontSize)
}
