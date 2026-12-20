package theme

import "strings"

// Sheet is the parsed form of one CSS file.
type Sheet struct {
	Rules     []Rule
	FontFaces []FontFace
	Keyframes []Keyframes
	Media     []MediaBlock
	Supports  []MediaBlock
}

// Rule is one style rule and its declarations.
type Rule struct {
	Selectors []Selector
	Decls     []Decl
	Pos       Pos
}

// Decl is one property declaration. Value contains raw tokens for the style pass.
type Decl struct {
	Prop  string
	Value []Token
	Pos   Pos
}

// FontFace is one @font-face block.
type FontFace struct {
	Decls []Decl
	Pos   Pos
}

// MediaBlock is one @media block with its own rules.
type MediaBlock struct {
	Query string
	Rules []Rule
	Pos   Pos
}

// Keyframes is one named @keyframes block.
type Keyframes struct {
	Name   string
	Frames []KeyframeRule
	Pos    Pos
}

// KeyframeRule is one from/to/percentage selector and its declarations.
type KeyframeRule struct {
	Selectors []string
	Decls     []Decl
	Pos       Pos
}

// ReadCSS reads the theme CSS subset. Unknown properties and at-rules are errors.
func ReadCSS(file string, src []byte) (*Sheet, []Problem) {
	return readCSS(file, src, false)
}

// readCSS is also used by the package loader for user.css, where bad rules are
// notices and are skipped instead of refusing the whole theme.
func readCSS(file string, src []byte, userCSS bool) (*Sheet, []Problem) {
	sheet := &Sheet{}
	var probs problemCollector
	if len(src) > maxThemeFileBytes {
		probs.error(Pos{File: file, Line: 1, Col: 1}, "CSS file exceeds maxThemeFileBytes")
		return sheet, probs.list
	}
	tokens, end := lexCSS(file, src, &probs)
	p := cssParser{tokens: tokens, end: end, probs: &probs, userCSS: userCSS}
	p.parseSheet(sheet)
	return sheet, probs.list
}

type cssParser struct {
	tokens  []Token
	index   int
	end     Pos
	probs   *problemCollector
	userCSS bool
	rules   int
	nesting int
}

type declContext uint8

const (
	declStyle declContext = iota
	declFontFace
	declKeyframe
)

func (p *cssParser) report(pos Pos, msg string) {
	kind := ProblemError
	if p.userCSS {
		kind = ProblemNotice
	}
	p.probs.add(pos, kind, msg)
}

func (p *cssParser) notice(pos Pos, msg string) {
	p.probs.add(pos, ProblemNotice, msg)
}

func (p *cssParser) peek() Token {
	if p.index >= len(p.tokens) {
		return Token{Kind: TokenInvalid, Pos: p.end}
	}
	return p.tokens[p.index]
}

func (p *cssParser) take() Token {
	tok := p.peek()
	if p.index < len(p.tokens) {
		p.index++
	}
	return tok
}

func (p *cssParser) consume(text string) bool {
	if p.peek().Text != text {
		return false
	}
	p.take()
	return true
}

func (p *cssParser) parseSheet(sheet *Sheet) {
	for p.index < len(p.tokens) {
		if p.consume(";") {
			continue
		}
		if p.peek().Text == "}" {
			p.report(p.peek().Pos, "unmatched }")
			p.take()
			continue
		}
		if p.peek().Kind == TokenAt {
			p.parseAtRule(sheet, nil, 0)
			continue
		}
		p.appendRules(&sheet.Rules, p.parseStyleRule(nil, 0))
	}
}

func (p *cssParser) countRule(pos Pos) bool {
	if p.rules >= maxRules {
		p.report(pos, "CSS exceeds maxRules")
		return false
	}
	p.rules++
	return true
}

func (p *cssParser) appendRules(dst *[]Rule, rules []Rule) {
	for _, rule := range rules {
		if p.countRule(rule.Pos) {
			*dst = append(*dst, rule)
		}
	}
}

func (p *cssParser) parseStyleRule(parent []Selector, depth int) []Rule {
	start := p.peek().Pos
	prelude, terminator := p.readPrelude()
	if terminator.Text != "{" {
		p.report(start, "style rule needs a { block")
		if terminator.Text == ";" {
			p.take()
		}
		return nil
	}
	if len(prelude) == 0 {
		p.report(start, "style rule needs a selector")
		p.take()
		p.skipBlock(start)
		return nil
	}
	selectors, ok := p.parseSelectorList(prelude, len(parent) > 0)
	if ok && len(parent) > 0 {
		selectors, ok = p.combineSelectors(parent, selectors, prelude[0].Pos)
	}
	open := p.take()
	if depth >= maxRules {
		p.report(open.Pos, "CSS nesting exceeds maxRules")
		p.skipBlock(open.Pos)
		return nil
	}
	decls, nested, closed := p.parseBlock(selectors, depth+1, true, declStyle)
	if !closed {
		p.report(open.Pos, "unclosed style rule")
	}
	if !ok {
		return nil
	}
	var out []Rule
	if len(decls) > 0 {
		out = append(out, Rule{Selectors: selectors, Decls: decls, Pos: prelude[0].Pos})
	}
	out = append(out, nested...)
	return out
}

// parseBlock reads declarations and, when allowed, nested style rules.
func (p *cssParser) parseBlock(parent []Selector, depth int, allowNested bool, context declContext) ([]Decl, []Rule, bool) {
	var decls []Decl
	var nested []Rule
	for p.index < len(p.tokens) {
		if p.consume(";") {
			continue
		}
		if p.peek().Text == "}" {
			p.take()
			return decls, nested, true
		}
		if p.peek().Kind == TokenAt {
			p.report(p.peek().Pos, "at-rule is not allowed inside this block")
			p.skipAtRule()
			continue
		}
		if p.nextIsBlock() {
			if !allowNested {
				p.report(p.peek().Pos, "nested rule is not allowed here")
				p.skipNestedBlock()
				continue
			}
			nested = append(nested, p.parseStyleRule(parent, depth)...)
			continue
		}
		if decl, ok := p.parseDeclaration(context); ok {
			decls = append(decls, decl)
		}
	}
	return decls, nested, false
}

func (p *cssParser) nextIsBlock() bool {
	parens, brackets := 0, 0
	for i := p.index; i < len(p.tokens); i++ {
		tok := p.tokens[i]
		if tok.Kind == TokenFunction {
			parens++
			continue
		}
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
		case "{":
			return parens == 0 && brackets == 0
		case ";", "}":
			if parens == 0 && brackets == 0 {
				return false
			}
		}
	}
	return false
}

func (p *cssParser) parseDeclaration(context declContext) (Decl, bool) {
	propToken := p.take()
	if propToken.Kind != TokenIdent {
		p.report(propToken.Pos, "declaration needs a property name")
		p.skipDeclaration()
		return Decl{}, false
	}
	if !p.consume(":") {
		p.report(propToken.Pos, "declaration needs : after "+propToken.Text)
		p.skipDeclaration()
		return Decl{}, false
	}
	value := p.readValue()
	if pos := importantPos(value); pos.Line != 0 {
		p.report(pos, "!important is not allowed")
		return Decl{}, false
	}
	prop := propToken.Text
	if !strings.HasPrefix(prop, "--") {
		prop = strings.ToLower(prop)
	}
	known := knownCSSProperty(prop)
	if context == declFontFace {
		known = knownFontFaceProperty(prop)
	}
	if !known {
		if prop == "scrollbar" || strings.HasPrefix(prop, "scrollbar-") {
			p.notice(propToken.Pos, "unsupported scrollbar property "+prop)
			return Decl{}, false
		}
		p.report(propToken.Pos, "unknown CSS property "+prop)
		return Decl{}, false
	}
	if context == declKeyframe && !knownKeyframeProperty(prop) {
		p.report(propToken.Pos, "property cannot be animated: "+prop)
		return Decl{}, false
	}
	if !p.validDeclarationValue(prop, value) {
		return Decl{}, false
	}
	return Decl{Prop: prop, Value: value, Pos: propToken.Pos}, true
}

func importantPos(value []Token) Pos {
	for i, tok := range value {
		if tok.Text == "!" && i+1 < len(value) && strings.EqualFold(value[i+1].Text, "important") {
			return tok.Pos
		}
	}
	return Pos{}
}

func (p *cssParser) validDeclarationValue(prop string, value []Token) bool {
	if len(value) == 0 {
		p.report(p.peek().Pos, "empty value for "+prop)
		return false
	}
	if len(value) == 1 && value[0].Kind == TokenIdent {
		tok := value[0]
		switch prop {
		case "display":
			switch strings.ToLower(tok.Text) {
			case "block", "flex", "grid", "none", "inline":
				return true
			default:
				p.report(tok.Pos, "unsupported display value "+tok.Text)
				return false
			}
		case "box-sizing":
			if !strings.EqualFold(tok.Text, "border-box") {
				p.report(tok.Pos, "box-sizing is always border-box")
				return false
			}
		case "position":
			switch strings.ToLower(tok.Text) {
			case "static", "absolute", "sticky":
				return true
			default:
				p.report(tok.Pos, "unsupported position value "+tok.Text)
				return false
			}
		case "scrollbar-width":
			switch strings.ToLower(tok.Text) {
			case "auto", "thin", "none":
				return true
			default:
				p.notice(tok.Pos, "unsupported scrollbar-width value "+tok.Text)
				return false
			}
		case "scrollbar-gutter":
			switch strings.ToLower(tok.Text) {
			case "auto", "stable":
				return true
			default:
				p.notice(tok.Pos, "unsupported scrollbar-gutter value "+tok.Text)
				return false
			}
		case "scroll-behavior":
			switch strings.ToLower(tok.Text) {
			case "auto", "smooth":
				return true
			default:
				p.notice(tok.Pos, "unsupported scroll-behavior value "+tok.Text)
				return false
			}
		}
	}
	return true
}

func (p *cssParser) readPrelude() ([]Token, Token) {
	var out []Token
	parens, brackets := 0, 0
	for p.index < len(p.tokens) {
		tok := p.peek()
		if tok.Kind == TokenFunction {
			parens++
			out = append(out, p.take())
			continue
		}
		if parens == 0 && brackets == 0 && (tok.Text == "{" || tok.Text == "}" || tok.Text == ";") {
			return out, tok
		}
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
		}
		out = append(out, p.take())
	}
	return out, Token{Kind: TokenInvalid, Pos: p.end}
}

func (p *cssParser) readValue() []Token {
	var out []Token
	parens, brackets := 0, 0
	for p.index < len(p.tokens) {
		tok := p.peek()
		if tok.Kind == TokenFunction {
			parens++
			out = append(out, p.take())
			continue
		}
		if parens == 0 && brackets == 0 && (tok.Text == ";" || tok.Text == "}") {
			if tok.Text == ";" {
				p.take()
			}
			return out
		}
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
		}
		out = append(out, p.take())
	}
	return out
}

func (p *cssParser) skipDeclaration() {
	for p.index < len(p.tokens) {
		tok := p.take()
		if tok.Text == ";" || tok.Text == "}" {
			if tok.Text == "}" {
				p.index--
			}
			return
		}
	}
}

func (p *cssParser) skipNestedBlock() {
	prelude, terminator := p.readPrelude()
	_ = prelude
	if terminator.Text == "{" {
		open := p.take()
		p.skipBlock(open.Pos)
	}
}

func (p *cssParser) skipBlock(pos Pos) {
	// The caller has consumed the opening brace.
	depth := 1
	for p.index < len(p.tokens) && depth > 0 {
		tok := p.take()
		switch tok.Text {
		case "{":
			depth++
		case "}":
			depth--
		}
	}
	if depth != 0 {
		p.report(pos, "unclosed block")
	}
}

func (p *cssParser) skipAtRule() {
	_, terminator := p.readPrelude()
	switch terminator.Text {
	case "{":
		open := p.take()
		p.skipBlock(open.Pos)
	case ";":
		p.take()
	}
}

func (p *cssParser) parseAtRule(sheet *Sheet, parent []Selector, depth int) {
	at := p.take()
	name := strings.ToLower(strings.TrimPrefix(at.Text, "@"))
	prelude, terminator := p.readPrelude()
	if len(parent) > 0 && name != "media" {
		p.report(at.Pos, "at-rule @"+name+" is not allowed inside a style rule")
		if terminator.Text == "{" {
			open := p.take()
			p.skipBlock(open.Pos)
		} else if terminator.Text == ";" {
			p.take()
		}
		return
	}
	switch name {
	case "media":
		p.parseMedia(sheet, parent, depth, at, prelude, terminator)
	case "supports":
		p.parseSupports(sheet, parent, depth, at, prelude, terminator)
	case "font-face":
		p.parseFontFace(sheet, at, prelude, terminator, depth)
	case "keyframes":
		p.parseKeyframes(sheet, at, prelude, terminator, depth)
	default:
		p.report(at.Pos, "unknown at-rule @"+name)
		if terminator.Text == "{" {
			open := p.take()
			p.skipBlock(open.Pos)
		} else if terminator.Text == ";" {
			p.take()
		}
	}
}

func (p *cssParser) parseMedia(sheet *Sheet, parent []Selector, depth int, at Token, prelude []Token, terminator Token) {
	if terminator.Text != "{" {
		p.report(at.Pos, "@media needs a block")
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
			p.report(p.peek().Pos, "nested at-rule is not allowed in @media")
			p.skipAtRule()
			continue
		}
		p.appendRules(&rules, p.parseStyleRule(parent, depth+1))
	}
	if !closed {
		p.report(open.Pos, "unclosed @media block")
	}
	media := MediaBlock{Query: formatTokens(prelude), Rules: rules, Pos: at.Pos}
	if p.countRule(at.Pos) {
		sheet.Media = append(sheet.Media, media)
	}
}

func (p *cssParser) parseFontFace(sheet *Sheet, at Token, prelude []Token, terminator Token, depth int) {
	if len(prelude) != 0 {
		p.report(prelude[0].Pos, "@font-face takes no prelude")
	}
	if terminator.Text != "{" {
		p.report(at.Pos, "@font-face needs a block")
		return
	}
	open := p.take()
	decls, _, closed := p.parseBlock(nil, depth+1, false, declFontFace)
	if !closed {
		p.report(open.Pos, "unclosed @font-face block")
	}
	if p.countRule(at.Pos) {
		sheet.FontFaces = append(sheet.FontFaces, FontFace{Decls: decls, Pos: at.Pos})
	}
}

func (p *cssParser) parseKeyframes(sheet *Sheet, at Token, prelude []Token, terminator Token, depth int) {
	if len(prelude) != 1 || prelude[0].Kind != TokenIdent {
		p.report(at.Pos, "@keyframes needs one name")
	}
	if terminator.Text != "{" {
		p.report(at.Pos, "@keyframes needs a block")
		return
	}
	open := p.take()
	keyframes := Keyframes{Pos: at.Pos}
	if len(prelude) == 1 {
		keyframes.Name = prelude[0].Text
	}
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
		framePrelude, frameTerminator := p.readPrelude()
		if frameTerminator.Text != "{" {
			p.report(at.Pos, "keyframe needs a block")
			break
		}
		selectors, ok := p.keyframeSelectors(framePrelude)
		frameOpen := p.take()
		decls, _, frameClosed := p.parseBlock(nil, depth+1, false, declKeyframe)
		if !frameClosed {
			p.report(frameOpen.Pos, "unclosed keyframe block")
		}
		if ok && len(decls) > 0 && p.countRule(framePrelude[0].Pos) {
			keyframes.Frames = append(keyframes.Frames, KeyframeRule{Selectors: selectors, Decls: decls, Pos: framePrelude[0].Pos})
		}
	}
	if !closed {
		p.report(open.Pos, "unclosed @keyframes block")
	}
	if p.countRule(at.Pos) {
		sheet.Keyframes = append(sheet.Keyframes, keyframes)
	}
}

func (p *cssParser) keyframeSelectors(tokens []Token) ([]string, bool) {
	parts := splitSelectorList(tokens)
	if len(parts) == 0 {
		p.report(p.peek().Pos, "keyframe needs from, to or a percentage")
		return nil, false
	}
	out := make([]string, 0, len(parts))
	valid := true
	for _, part := range parts {
		if len(part) != 1 {
			p.report(part[0].Pos, "invalid keyframe selector")
			valid = false
			continue
		}
		tok := part[0]
		if tok.Kind == TokenIdent && (strings.EqualFold(tok.Text, "from") || strings.EqualFold(tok.Text, "to")) ||
			tok.Kind == TokenNumber && strings.HasSuffix(tok.Text, "%") {
			out = append(out, tok.Text)
			continue
		}
		p.report(tok.Pos, "invalid keyframe selector "+tok.Text)
		valid = false
	}
	return out, valid
}
