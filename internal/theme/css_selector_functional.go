package theme

import (
	"strconv"
	"strings"
	"unicode"
)

const (
	nthOddStep     = 2
	nthIntBits     = 32
	nthDecimalBase = 10
	attributeIS    = 'i'
	attributeSS    = 's'
	functionOpen   = 1
)

func (p *cssParser) parseFunctionalPseudo(tokens []Token, index *int, colon Pos) (SelectorItem, bool) {
	open := tokens[*index]
	name := strings.ToLower(strings.TrimSuffix(open.Text, "("))
	end := selectorFunctionEnd(tokens, *index)
	if end > len(tokens) {
		p.report(open.Pos, "unclosed :"+name+"() selector")
		return SelectorItem{}, false
	}
	if p.nesting >= maxSelectorNesting {
		p.report(open.Pos, "selector nesting exceeds maxSelectorNesting")
		return SelectorItem{}, false
	}
	p.nesting++
	defer func() { p.nesting-- }()
	inside := tokens[*index+functionOpen : end-1]
	*index = end
	item := SelectorItem{Kind: SelectorItemPseudo, Name: name, Pos: colon}
	switch name {
	case "not", "is", "where":
		arguments, ok := p.parseSelectorList(inside, false)
		if !ok {
			return SelectorItem{}, false
		}
		item.Arguments = arguments
	case "has":
		arguments, ok := p.parseRelativeSelectorList(inside)
		if !ok {
			return SelectorItem{}, false
		}
		item.Arguments = arguments
	case "nth-child", "nth-last-child", "nth-of-type", "nth-last-of-type":
		nth, ok := p.parseNthSelector(inside)
		if !ok {
			return SelectorItem{}, false
		}
		item.Nth = nth
	default:
		p.report(open.Pos, "unsupported functional pseudo-class :"+name+"()")
		return SelectorItem{}, false
	}
	return item, true
}

func selectorFunctionEnd(tokens []Token, start int) int {
	depth := functionOpen
	for index := start + 1; index < len(tokens); index++ {
		tok := tokens[index]
		if tok.Kind == TokenFunction || tok.Text == "(" {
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

func (p *cssParser) parseRelativeSelectorList(tokens []Token) ([]Selector, bool) {
	parts := splitSelectorList(tokens)
	if len(parts) == 0 {
		p.report(p.end, ":has() needs a relative selector")
		return nil, false
	}
	selectors := make([]Selector, 0, len(parts))
	valid := true
	for _, part := range parts {
		relative := CombinatorDescendant
		if len(part) > 0 {
			switch part[0].Text {
			case ">":
				relative = CombinatorChild
				part = part[1:]
			case "+":
				relative = CombinatorNextSibling
				part = part[1:]
			case "~":
				relative = CombinatorSubsequentSibling
				part = part[1:]
			}
		}
		selector, ok := p.parseSelector(part, false)
		if !ok {
			valid = false
			continue
		}
		selector.Relative = relative
		selectors = append(selectors, selector)
	}
	return selectors, valid && len(selectors) > 0
}

func (p *cssParser) parseNthSelector(tokens []Token) (*NthSelector, bool) {
	nthTokens := tokens
	var of []Selector
	for index := 0; index < len(tokens); index++ {
		tok := tokens[index]
		if tok.Kind == TokenFunction || tok.Text == "(" {
			index = selectorFunctionEnd(tokens, index) - 1
			continue
		}
		if tok.Kind == TokenIdent && strings.EqualFold(tok.Text, "of") {
			nthTokens = tokens[:index]
			arguments, ok := p.parseSelectorList(tokens[index+1:], false)
			if !ok {
				return nil, false
			}
			of = arguments
			break
		}
	}
	text := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, formatTokens(nthTokens))
	nth := &NthSelector{Of: of}
	if strings.EqualFold(text, "odd") {
		nth.A, nth.B = nthOddStep, 1
		return nth, true
	}
	if strings.EqualFold(text, "even") {
		nth.A = nthOddStep
		return nth, true
	}
	nAt := strings.IndexAny(text, "nN")
	if nAt < 0 {
		value, err := strconv.ParseInt(text, nthDecimalBase, nthIntBits)
		if err != nil {
			p.report(p.end, "invalid An+B micro-syntax "+text)
			return nil, false
		}
		nth.B = int32(value)
		return nth, true
	}
	coefficient := text[:nAt]
	switch coefficient {
	case "", "+":
		nth.A = 1
	case "-":
		nth.A = -1
	default:
		value, err := strconv.ParseInt(coefficient, nthDecimalBase, nthIntBits)
		if err != nil {
			p.report(p.end, "invalid An+B coefficient "+coefficient)
			return nil, false
		}
		nth.A = int32(value)
	}
	if remainder := text[nAt+1:]; remainder != "" {
		value, err := strconv.ParseInt(remainder, nthDecimalBase, nthIntBits)
		if err != nil {
			p.report(p.end, "invalid An+B offset "+remainder)
			return nil, false
		}
		nth.B = int32(value)
	}
	return nth, true
}

func (p *cssParser) parseAttributeSelector(tokens []Token, index *int) (SelectorItem, bool) {
	open := tokens[*index]
	*index++
	if *index >= len(tokens) || tokens[*index].Kind != TokenIdent {
		p.report(open.Pos, "attribute selector needs a name")
		return SelectorItem{}, false
	}
	name := tokens[*index]
	item := SelectorItem{Kind: SelectorItemAttr, Name: name.Text, Pos: open.Pos}
	*index++
	if *index < len(tokens) && tokens[*index].Text != "]" {
		operator, ok := attributeOperator(tokens[*index].Text)
		if !ok {
			p.report(tokens[*index].Pos, "unknown attribute operator "+tokens[*index].Text)
			return SelectorItem{}, false
		}
		item.Operator = operator
		*index++
		if operator != AttrExists && tokens[*index-1].Text != "=" {
			if *index >= len(tokens) || tokens[*index].Text != "=" {
				p.report(name.Pos, "attribute operator needs =")
				return SelectorItem{}, false
			}
			*index++
		}
		if *index >= len(tokens) {
			p.report(name.Pos, "attribute selector needs a value")
			return SelectorItem{}, false
		}
		value := tokens[*index]
		if value.Kind != TokenIdent && value.Kind != TokenString && value.Kind != TokenNumber && value.Kind != TokenHash {
			p.report(value.Pos, "invalid attribute selector value")
			return SelectorItem{}, false
		}
		item.Value = value.Text
		item.HasValue = true
		*index++
		if *index < len(tokens) && tokens[*index].Kind == TokenIdent {
			flag := strings.ToLower(tokens[*index].Text)
			if len(flag) != 1 || flag[0] != attributeIS && flag[0] != attributeSS {
				p.report(tokens[*index].Pos, "attribute selector flag must be i or s")
				return SelectorItem{}, false
			}
			item.Flag = flag[0]
			*index++
		}
	}
	if *index >= len(tokens) || tokens[*index].Text != "]" {
		p.report(open.Pos, "unclosed attribute selector")
		return SelectorItem{}, false
	}
	*index++
	return item, true
}

func attributeOperator(text string) (AttrOperator, bool) {
	switch text {
	case "=":
		return AttrEquals, true
	case "~":
		return AttrIncludes, true
	case "|":
		return AttrDashMatch, true
	case "^":
		return AttrPrefix, true
	case "$":
		return AttrSuffix, true
	case "*":
		return AttrSubstring, true
	default:
		return AttrExists, false
	}
}
