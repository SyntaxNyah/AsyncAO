package theme

import "strings"

// Combinator is the relation between a selector part and the part before it.
type Combinator uint8

const (
	CombinatorNone Combinator = iota
	CombinatorDescendant
	CombinatorChild
	CombinatorNextSibling
	CombinatorSubsequentSibling
)

// AttrOperator is the comparison in an attribute selector.
type AttrOperator uint8

const (
	AttrExists AttrOperator = iota
	AttrEquals
	AttrIncludes
	AttrDashMatch
	AttrPrefix
	AttrSuffix
	AttrSubstring
)

// SelectorItemKind identifies one simple selector in a compound.
type SelectorItemKind uint8

const (
	SelectorItemTag SelectorItemKind = iota
	SelectorItemUniversal
	SelectorItemClass
	SelectorItemID
	SelectorItemAttr
	SelectorItemPseudo
	SelectorItemAmp
	SelectorItemPseudoElement
)

// SelectorItem is one tag, class, id, attribute, pseudo-class or nesting '&'.
// Value is the raw attribute value when HasValue is true.
type SelectorItem struct {
	Kind      SelectorItemKind
	Name      string
	Value     string
	HasValue  bool
	Operator  AttrOperator
	Flag      byte
	Arguments []Selector
	Nth       *NthSelector
	Pos       Pos
}

// NthSelector is the An+B micro-syntax and its optional of S selector list.
type NthSelector struct {
	A, B int32
	Of   []Selector
}

// SelectorPart is one compound selector. Combinator relates it to the previous part.
type SelectorPart struct {
	Combinator Combinator
	Items      []SelectorItem
	Pos        Pos
}

// Selector is a parsed complex selector, in left-to-right source order.
type Selector struct {
	Parts    []SelectorPart
	Relative Combinator
	Pos      Pos
}

func (p *cssParser) parseSelectorList(tokens []Token, allowAmp bool) ([]Selector, bool) {
	parts := splitSelectorList(tokens)
	if len(parts) == 0 {
		pos := p.end
		if len(tokens) > 0 {
			pos = tokens[0].Pos
		}
		p.report(pos, "empty selector")
		return nil, false
	}
	selectors := make([]Selector, 0, len(parts))
	valid := true
	for _, part := range parts {
		selector, ok := p.parseSelector(part, allowAmp)
		if !ok {
			valid = false
			continue
		}
		selectors = append(selectors, selector)
	}
	return selectors, valid && len(selectors) > 0
}

func splitSelectorList(tokens []Token) [][]Token {
	var out [][]Token
	start := 0
	parens, brackets := 0, 0
	for i, tok := range tokens {
		switch tok.Text {
		case "(":
			parens++
		case ")":
			if parens > 0 {
				parens--
			}
		case "[":
			brackets++
		case "]":
			if brackets > 0 {
				brackets--
			}
		case ",":
			if parens == 0 && brackets == 0 {
				if i > start {
					out = append(out, tokens[start:i])
				}
				start = i + 1
			}
		}
		if tok.Kind == TokenFunction {
			parens++
		}
	}
	if start < len(tokens) {
		out = append(out, tokens[start:])
	}
	return out
}

func (p *cssParser) parseSelector(tokens []Token, allowAmp bool) (Selector, bool) {
	if len(tokens) == 0 {
		return Selector{}, false
	}
	selector := Selector{Pos: tokens[0].Pos}
	index := 0
	part, ok := p.parseCompound(tokens, &index, allowAmp)
	if !ok {
		return Selector{}, false
	}
	selector.Parts = append(selector.Parts, part)
	for index < len(tokens) {
		relation := CombinatorNone
		if tokens[index].SpaceBefore {
			relation = CombinatorDescendant
		}
		switch tokens[index].Text {
		case ">":
			relation = CombinatorChild
		case "+":
			relation = CombinatorNextSibling
		case "~":
			relation = CombinatorSubsequentSibling
		}
		if relation == CombinatorChild || relation == CombinatorNextSibling || relation == CombinatorSubsequentSibling {
			index++
			if index >= len(tokens) {
				p.report(tokens[index-1].Pos, "selector ends after a combinator")
				return Selector{}, false
			}
		} else if relation == CombinatorNone {
			break
		}
		if !startsSelectorCompound(tokens[index]) {
			break
		}
		part, ok = p.parseCompound(tokens, &index, allowAmp)
		if !ok {
			return Selector{}, false
		}
		part.Combinator = relation
		selector.Parts = append(selector.Parts, part)
		if len(selector.Parts) > maxSelectorParts {
			p.report(tokens[index-1].Pos, "selector exceeds maxSelectorParts")
			return Selector{}, false
		}
	}
	if index != len(tokens) {
		p.report(tokens[index].Pos, "invalid selector near "+tokens[index].Text)
		return Selector{}, false
	}
	for partIndex := range selector.Parts {
		for _, item := range selector.Parts[partIndex].Items {
			if item.Kind == SelectorItemPseudoElement && partIndex != len(selector.Parts)-1 {
				p.notice(item.Pos, "pseudo-element is supported only at the end of a selector")
				return Selector{}, false
			}
		}
	}
	return selector, true
}

func startsSelectorCompound(tok Token) bool {
	if tok.Kind == TokenIdent || tok.Kind == TokenHash {
		return true
	}
	if tok.Kind != TokenDelim {
		return false
	}
	switch tok.Text {
	case "&", "*", ".", "[", ":":
		return true
	default:
		return false
	}
}

func (p *cssParser) parseCompound(tokens []Token, index *int, allowAmp bool) (SelectorPart, bool) {
	part := SelectorPart{Pos: tokens[*index].Pos}
	for *index < len(tokens) {
		tok := tokens[*index]
		if len(part.Items) > 0 && tok.SpaceBefore {
			break
		}
		switch {
		case tok.Kind == TokenIdent:
			if len(part.Items) != 0 {
				return part, true
			}
			part.Items = append(part.Items, SelectorItem{Kind: SelectorItemTag, Name: strings.ToLower(tok.Text), Pos: tok.Pos})
			*index++
		case tok.Kind == TokenHash:
			name := strings.TrimPrefix(tok.Text, "#")
			if name == "" {
				p.report(tok.Pos, "empty id selector")
				return SelectorPart{}, false
			}
			part.Items = append(part.Items, SelectorItem{Kind: SelectorItemID, Name: name, Pos: tok.Pos})
			*index++
		case tok.Kind == TokenDelim && tok.Text == "*":
			if len(part.Items) != 0 {
				return part, true
			}
			part.Items = append(part.Items, SelectorItem{Kind: SelectorItemUniversal, Name: "*", Pos: tok.Pos})
			*index++
		case tok.Kind == TokenDelim && tok.Text == "&":
			if !allowAmp {
				p.report(tok.Pos, "& is allowed only in a nested rule")
				return SelectorPart{}, false
			}
			part.Items = append(part.Items, SelectorItem{Kind: SelectorItemAmp, Name: "&", Pos: tok.Pos})
			*index++
		case tok.Kind == TokenDelim && tok.Text == ".":
			*index++
			if *index >= len(tokens) || tokens[*index].Kind != TokenIdent {
				p.report(tok.Pos, "class selector needs a name")
				return SelectorPart{}, false
			}
			name := tokens[*index]
			part.Items = append(part.Items, SelectorItem{Kind: SelectorItemClass, Name: name.Text, Pos: name.Pos})
			*index++
		case tok.Kind == TokenDelim && tok.Text == "[":
			item, ok := p.parseSelectorAttr(tokens, index)
			if !ok {
				return SelectorPart{}, false
			}
			part.Items = append(part.Items, item)
		case tok.Kind == TokenDelim && tok.Text == ":":
			item, ok := p.parsePseudo(tokens, index)
			if !ok {
				return SelectorPart{}, false
			}
			part.Items = append(part.Items, item)
		default:
			if len(part.Items) == 0 {
				p.report(tok.Pos, "invalid selector near "+tok.Text)
				return SelectorPart{}, false
			}
			return part, true
		}
	}
	if len(part.Items) == 0 {
		p.report(tokens[*index].Pos, "empty compound selector")
		return SelectorPart{}, false
	}
	return part, true
}

func (p *cssParser) parseSelectorAttr(tokens []Token, index *int) (SelectorItem, bool) {
	return p.parseAttributeSelector(tokens, index)
}

func (p *cssParser) parsePseudo(tokens []Token, index *int) (SelectorItem, bool) {
	colon := tokens[*index]
	*index++
	double := *index < len(tokens) && tokens[*index].Text == ":"
	if double {
		*index++
	}
	if !double && *index < len(tokens) && tokens[*index].Kind == TokenFunction {
		return p.parseFunctionalPseudo(tokens, index, colon.Pos)
	}
	if *index >= len(tokens) || tokens[*index].Kind != TokenIdent {
		p.report(colon.Pos, "pseudo-class needs a name")
		return SelectorItem{}, false
	}
	name := tokens[*index]
	*index++
	lower := strings.ToLower(name.Text)
	if double || lower == "before" || lower == "after" {
		if lower != "before" && lower != "after" {
			p.notice(name.Pos, "unsupported pseudo-element ::"+lower)
		}
		return SelectorItem{Kind: SelectorItemPseudoElement, Name: lower, Pos: colon.Pos}, true
	}
	if !knownPseudoClass(lower) {
		p.report(name.Pos, "unknown pseudo-class :"+name.Text)
		return SelectorItem{}, false
	}
	return SelectorItem{Kind: SelectorItemPseudo, Name: lower, Pos: colon.Pos}, true
}

func knownPseudoClass(name string) bool {
	switch name {
	case "first-child", "last-child", "only-child", "first-of-type", "last-of-type", "only-of-type", "empty",
		"hover", "active", "focus", "checked", "disabled", "open", "root":
		return true
	default:
		return false
	}
}

func (p *cssParser) combineSelectors(parents, nested []Selector, pos Pos) ([]Selector, bool) {
	if len(parents) == 0 || len(nested) == 0 {
		return nil, false
	}
	if len(parents) > maxRules/len(nested) {
		p.report(pos, "nested selector expansion exceeds maxRules")
		return nil, false
	}
	out := make([]Selector, 0, len(parents)*len(nested))
	for _, parent := range parents {
		for _, child := range nested {
			combined, ok := p.combineSelector(parent, child)
			if !ok {
				return nil, false
			}
			out = append(out, combined)
		}
	}
	return out, true
}

func (p *cssParser) combineSelector(parent, child Selector) (Selector, bool) {
	if len(child.Parts) == 0 || len(child.Parts[0].Items) == 0 || child.Parts[0].Items[0].Kind != SelectorItemAmp {
		p.report(child.Pos, "nested selector must start with &")
		return Selector{}, false
	}
	for partIndex := range child.Parts {
		part := &child.Parts[partIndex]
		for i, item := range part.Items {
			if item.Kind == SelectorItemAmp && (partIndex != 0 || i != 0) {
				p.report(item.Pos, "& must be the first item of a nested selector")
				return Selector{}, false
			}
		}
	}
	out := cloneSelector(parent)
	first := child.Parts[0]
	if len(first.Items) > 1 {
		if len(out.Parts) == 0 {
			p.report(child.Pos, "nested selector has no parent compound")
			return Selector{}, false
		}
		last := &out.Parts[len(out.Parts)-1]
		last.Items = append(last.Items, cloneItems(first.Items[1:])...)
	}
	for _, part := range child.Parts[1:] {
		part.Items = cloneItems(part.Items)
		out.Parts = append(out.Parts, part)
	}
	out.Pos = child.Pos
	if len(out.Parts) > maxSelectorParts {
		p.report(child.Pos, "selector exceeds maxSelectorParts")
		return Selector{}, false
	}
	return out, true
}

func cloneSelector(selector Selector) Selector {
	out := Selector{Pos: selector.Pos, Relative: selector.Relative, Parts: make([]SelectorPart, len(selector.Parts))}
	for i, part := range selector.Parts {
		out.Parts[i] = part
		out.Parts[i].Items = cloneItems(part.Items)
	}
	return out
}

func cloneItems(items []SelectorItem) []SelectorItem {
	out := make([]SelectorItem, len(items))
	for index, item := range items {
		out[index] = item
		out[index].Arguments = cloneSelectors(item.Arguments)
		if item.Nth != nil {
			nth := *item.Nth
			nth.Of = cloneSelectors(nth.Of)
			out[index].Nth = &nth
		}
	}
	return out
}

func cloneSelectors(selectors []Selector) []Selector {
	out := make([]Selector, len(selectors))
	for index, selector := range selectors {
		out[index] = cloneSelector(selector)
	}
	return out
}
