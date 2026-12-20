package theme

import "strings"

func (p *cssParser) parseSupports(sheet *Sheet, parent []Selector, depth int, at Token, prelude []Token, terminator Token) {
	if len(prelude) == 0 {
		p.report(at.Pos, "@supports needs a condition")
	}
	if terminator.Text != "{" {
		p.report(at.Pos, "@supports needs a block")
		if terminator.Text == ";" {
			p.take()
		}
		return
	}
	open := p.take()
	if depth >= maxRules {
		p.report(open.Pos, "CSS nesting exceeds maxRules")
		p.skipBlock(open.Pos)
		return
	}
	var rules []Rule
	closed := false
	for p.index < len(p.tokens) {
		if p.consume(";") {
			continue
		}
		if p.peek().Text == "}" {
			p.take()
			closed = true
			break
		}
		if p.peek().Kind == TokenAt {
			p.report(p.peek().Pos, "nested at-rule is not allowed in @supports")
			p.skipAtRule()
			continue
		}
		p.appendRules(&rules, p.parseStyleRule(parent, depth+1))
	}
	if !closed {
		p.report(open.Pos, "unclosed @supports block")
	}
	block := MediaBlock{Query: formatTokens(prelude), Rules: rules, Pos: at.Pos}
	if p.countRule(at.Pos) {
		sheet.Supports = append(sheet.Supports, block)
	}
}

// SupportsDeclaration lexes and validates one @supports declaration condition.
func SupportsDeclaration(prop, value string) ([]Token, bool) {
	prop = strings.ToLower(strings.TrimSpace(prop))
	var probs problemCollector
	tokens, end := lexCSS("supports", []byte(value), &probs)
	p := cssParser{tokens: tokens, end: end, probs: &probs}
	if !knownCSSProperty(prop) || !p.validDeclarationValue(prop, tokens) || len(probs.list) != 0 {
		return nil, false
	}
	return tokens, true
}
