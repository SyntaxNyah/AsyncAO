package style

import (
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/SyntaxNyah/AsyncAO/internal/helper/parse"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
)

const maxProblems = 200

type compiledDecl struct {
	name     string
	expr     int32
	variable int32
	pos      theme.Pos
	custom   bool
	font     bool
	motion   bool
	static   []Value
}

type sourceOrder struct {
	sheet    int
	line     int
	column   int
	sequence int
}

type compiledRule struct {
	selector      compiledSelector
	declFrom      int32
	declTo        int32
	order         sourceOrder
	scope         ScopeID
	scoped        bool
	media         *mediaQuery
	motion        bool
	states        State
	complexStates State
}

// Sheet is the compiled form of every rule that can apply in one screen.
type Sheet struct {
	rules             []compiledRule
	decls             []compiledDecl
	exprs             []exprNode
	index             map[selectorKey][]RuleID
	stateRules        map[State][]RuleID
	stateBranches     bool
	stateLayoutMask   State
	stateRelatives    State
	relativeSelectors bool
	textSelectors     bool
	reducedMotion     bool
	pseudoElements    bool
	keyframes         map[string]compiledKeyframes
	varIDs            map[string]int32
}

func (s *Sheet) variableID(name string) int32 {
	if id, ok := s.varIDs[name]; ok {
		return id
	}
	if s.varIDs == nil {
		s.varIDs = make(map[string]int32)
	}
	id := int32(len(s.varIDs) + 1)
	s.varIDs[name] = id
	return id
}

type compiledKeyframes struct {
	frames []compiledKeyframe
}

type compiledKeyframe struct {
	offset           float32
	declFrom, declTo int32
}

type selectorKey struct {
	kind theme.SelectorItemKind
	name string
}

// Compile compiles parsed sheets in their cascade order. Scopes assigns scoped
// style blocks; user.css is simply the last sheet in sheets.
func Compile(sheets []*theme.Sheet, scopes Scopes) (*Sheet, []theme.Problem) {
	compiled := &Sheet{}
	var problems []theme.Problem
	sequence := 0
	for sheetIndex, source := range sheets {
		if source == nil {
			continue
		}
		scope, scoped := sheetScope(source, scopes)
		for _, rule := range source.Rules {
			sequence = compiled.appendRule(rule, nil, sheetIndex, sequence, scope, scoped, &problems)
		}
		for _, media := range source.Media {
			query, ok := compileMedia(media.Query)
			if !ok {
				problems = appendProblem(problems, theme.Problem{Pos: media.Pos, Msg: "invalid @media query " + media.Query, Kind: theme.ProblemError})
				continue
			}
			if query.reducedMotion {
				compiled.reducedMotion = true
			}
			for _, rule := range media.Rules {
				sequence = compiled.appendRule(rule, &query, sheetIndex, sequence, scope, scoped, &problems)
			}
		}
		for _, supports := range source.Supports {
			matches, ok := compileSupports(supports.Query)
			if !ok {
				problems = appendProblem(problems, theme.Problem{Pos: supports.Pos, Msg: "invalid @supports condition " + supports.Query, Kind: theme.ProblemError})
				continue
			}
			if !matches {
				continue
			}
			for _, rule := range supports.Rules {
				sequence = compiled.appendRule(rule, nil, sheetIndex, sequence, scope, scoped, &problems)
			}
		}
		compiled.appendKeyframes(source.Keyframes, &problems)
	}
	sort.SliceStable(compiled.rules, func(a, b int) bool {
		left, right := compiled.rules[a], compiled.rules[b]
		if left.selector.specificity != right.selector.specificity {
			return lessSpecificity(left.selector.specificity, right.selector.specificity)
		}
		return lessSourceOrder(left.order, right.order)
	})
	compiled.index = make(map[selectorKey][]RuleID)
	compiled.stateRules = make(map[State][]RuleID)
	for index := range compiled.rules {
		id := RuleID(index)
		compiled.indexRule(id)
		for state := State(1); state != 0; state <<= 1 {
			if compiled.rules[index].states&state != 0 {
				compiled.stateRules[state] = append(compiled.stateRules[state], id)
			}
		}
	}
	if pos, name, ok := variableCycle(compiled, compiled.decls); ok {
		problems = appendProblem(problems, theme.Problem{Pos: pos, Msg: "custom property cycle involving " + name, Kind: theme.ProblemError})
	}
	return compiled, problems
}

func (s *Sheet) compileDeclarations(decls []theme.Decl, problems *[]theme.Problem, keyframe bool) (int32, int32, bool) {
	from := int32(len(s.decls))
	valid := true
	compiler := valueCompiler{sheet: s, probs: problems}
	for _, decl := range decls {
		if decl.Prop == "transform" && !validTransformDeclaration(decl.Value) {
			compiler.error(decl.Pos, "invalid transform declaration")
			valid = false
			continue
		}
		var expr int32
		var ok bool
		switch decl.Prop {
		case "box-shadow":
			expr, ok = compiler.compileBoxShadow(decl.Value)
		case "content":
			expr, ok = compiler.compileContent(decl.Value)
		case "outline", "outline-width", "outline-style", "outline-color", "outline-offset":
			expr, ok = compiler.compileOutline(decl.Prop, decl.Value)
		case "background", "background-image", "background-repeat", "background-size", "background-position":
			if len(splitTopLevel(decl.Value, ",")) > maxBackgroundLayers {
				compiler.notice(decl.Pos, "background supports at most maxBackgroundLayers layers")
				expr, ok = compiler.invalidValue(decl.Pos), true
			} else {
				expr, ok = compiler.compile(decl.Value)
			}
		default:
			expr, ok = compiler.compile(decl.Value)
		}
		if !ok {
			valid = false
			continue
		}
		custom := isCustomProperty(decl.Prop)
		var variable int32
		if custom {
			variable = s.variableID(decl.Prop)
		}
		static, staticOK := s.staticDeclarationValues(expr, nil)
		if !staticOK {
			static = nil
		} else if !validScrollbarDeclaration(decl.Prop, static) {
			compiler.notice(decl.Pos, "unsupported "+decl.Prop+" value")
		}
		compiler.validateInterpolation(decl, static, keyframe)
		s.decls = append(s.decls, compiledDecl{
			name: decl.Prop, expr: expr, variable: variable, pos: decl.Pos,
			custom: custom, font: isFontProperty(decl.Prop), motion: motionProperty(decl.Prop), static: static,
		})
	}
	return from, int32(len(s.decls)), valid
}

func (s *Sheet) staticDeclarationValues(expr int32, dst []Value) ([]Value, bool) {
	if expr == noExpr {
		return dst, true
	}
	node := &s.exprs[expr]
	switch node.kind {
	case exprLiteral:
		return append(dst, node.value), true
	case exprSequence:
		for child := node.first; child != noExpr; child = s.exprs[child].next {
			var ok bool
			dst, ok = s.staticDeclarationValues(child, dst)
			if !ok {
				return nil, false
			}
		}
		return dst, true
	default:
		return nil, false
	}
}

func (c *valueCompiler) validateInterpolation(decl theme.Decl, values []Value, keyframe bool) {
	if keyframe {
		c.validateMotionProperty(decl.Pos, decl.Prop)
		for _, value := range values {
			if value.Kind == ValueGradient {
				c.notice(decl.Pos, "gradient interpolation is not supported")
				break
			}
		}
		return
	}
	if values == nil {
		if decl.Prop == "transition" || decl.Prop == "transition-property" {
			c.notice(decl.Pos, "transition var() cannot be validated for interpolation")
		}
		return
	}
	switch decl.Prop {
	case "transition-property":
		for _, part := range splitValueLists(values) {
			if len(part) == 1 && part[0].Kind == ValueKeyword {
				c.validateMotionProperty(decl.Pos, part[0].Text)
			}
		}
	case "transition":
		for _, part := range splitValueLists(values) {
			c.validateMotionProperty(decl.Pos, parseTransition(part).Property)
		}
	}
}

func (c *valueCompiler) validateMotionProperty(pos theme.Pos, property string) {
	property = strings.ToLower(property)
	if property == "" || property == "none" {
		return
	}
	if unsupportedInterpolation(canonicalProperty(property)) {
		c.notice(pos, "interpolation for "+property+" is not supported")
	}
}

func unsupportedInterpolation(property string) bool {
	switch property {
	case "aspect-ratio", "border", "border-top", "border-right", "border-bottom", "border-left",
		"border-image", "border-image-slice", "border-image-width", "border-image-outset",
		"border-top-left-radius", "border-top-right-radius", "border-bottom-left-radius", "border-bottom-right-radius",
		"flex", "flex-basis", "gap", "grid-template-columns", "grid-template-rows", "grid-auto-rows", "grid-auto-columns",
		"font", "font-weight", "z-index":
		return true
	default:
		return false
	}
}

func (s *Sheet) appendKeyframes(sources []theme.Keyframes, problems *[]theme.Problem) {
	if len(sources) == 0 {
		return
	}
	if s.keyframes == nil {
		s.keyframes = make(map[string]compiledKeyframes)
	}
	for _, source := range sources {
		compiled := compiledKeyframes{}
		for _, frame := range source.Frames {
			from, to, valid := s.compileDeclarations(frame.Decls, problems, true)
			if !valid || from == to {
				continue
			}
			for _, selector := range frame.Selectors {
				offset, ok := keyframeOffset(selector)
				if !ok {
					*problems = appendProblem(*problems, theme.Problem{Pos: frame.Pos, Msg: "invalid keyframe offset " + selector, Kind: theme.ProblemError})
					continue
				}
				compiled.frames = append(compiled.frames, compiledKeyframe{offset: offset, declFrom: from, declTo: to})
			}
		}
		sort.SliceStable(compiled.frames, func(a, b int) bool { return compiled.frames[a].offset < compiled.frames[b].offset })
		if len(compiled.frames) > maxAnimationFrames {
			*problems = appendProblem(*problems, theme.Problem{Pos: source.Pos, Msg: "animation exceeds maxAnimationFrames", Kind: theme.ProblemNotice})
			compiled.frames = compiled.frames[:maxAnimationFrames]
		}
		s.keyframes[source.Name] = compiled
	}
}

func keyframeOffset(selector string) (float32, bool) {
	switch strings.ToLower(selector) {
	case "from":
		return 0, true
	case "to":
		return 1, true
	}
	value, ok := parse.Float32(strings.TrimSuffix(selector, "%"))
	return value / percentBase, ok && value >= 0 && value <= percentBase
}

func (s *Sheet) appendRule(rule theme.Rule, media *mediaQuery, sheetIndex, sequence int, scope ScopeID, scoped bool, problems *[]theme.Problem) int {
	from, to, valid := s.compileDeclarations(rule.Decls, problems, false)
	sequence++
	if !valid || from == to {
		return sequence
	}
	ruleMotion := false
	for index := from; index < to; index++ {
		ruleMotion = ruleMotion || s.decls[index].motion
	}
	for _, selector := range rule.Selectors {
		compiledSelector, ok := compileSelector(selector)
		if !ok {
			*problems = appendProblem(*problems, theme.Problem{Pos: selector.Pos, Msg: "unexpanded nesting selector", Kind: theme.ProblemError})
			continue
		}
		if compiledSelector.pseudo == "before" || compiledSelector.pseudo == "after" {
			s.pseudoElements = true
		}
		states, complexStates := selectorStateMasks(compiledSelector)
		if states != 0 && !directPaintDeclarations(s.decls[from:to]) {
			s.stateLayoutMask |= states
		}
		if hasAncestorState(compiledSelector) {
			s.stateBranches = true
		}
		if hasAncestorState(compiledSelector) || complexStates != 0 {
			s.stateRelatives |= states
		}
		if selectorHasRelative(compiledSelector) {
			s.relativeSelectors = true
		}
		if selectorHasPseudo(compiledSelector, "empty") {
			s.textSelectors = true
		}
		s.rules = append(s.rules, compiledRule{
			selector: compiledSelector,
			declFrom: from,
			declTo:   to,
			order: sourceOrder{
				sheet: sheetIndex, line: rule.Pos.Line, column: rule.Pos.Col, sequence: sequence,
			},
			scope:         scope,
			scoped:        scoped,
			media:         media,
			motion:        ruleMotion,
			states:        states,
			complexStates: complexStates,
		})
	}
	return sequence
}

func directPaintDeclarations(decls []compiledDecl) bool {
	for _, decl := range decls {
		if !directPaintProperty(decl.name) {
			return false
		}
	}
	return true
}

func directPaintProperty(name string) bool {
	switch name {
	case "border-color", "border-top-color", "border-right-color", "border-bottom-color", "border-left-color",
		"border-style", "border-top-style", "border-right-style", "border-bottom-style", "border-left-style",
		"border-radius", "border-top-left-radius", "border-top-right-radius", "border-bottom-right-radius", "border-bottom-left-radius",
		"background", "background-color", "background-image", "background-repeat", "background-size", "background-position", "box-shadow",
		"border-image", "border-image-source", "border-image-slice", "border-image-repeat",
		"opacity", "color", "caret-color", "accent-color", "object-fit", "object-position", "image-rendering",
		"text-shadow", "translate", "scale", "transform", "transform-origin",
		"outline", "outline-width", "outline-style", "outline-color", "outline-offset":
		return true
	}
	return false
}

func hasAncestorState(selector compiledSelector) bool {
	if selectorHasRelative(selector) && selectorHasDynamicState(selector) {
		return true
	}
	for index := 1; index < len(selector.parts); index++ {
		for _, item := range selector.parts[index].items {
			if item.kind != theme.SelectorItemPseudo {
				continue
			}
			if _, ok := pseudoState(item.name); ok || itemsHaveDynamicState(item) {
				return true
			}
		}
	}
	return false
}

// HasAncestorStateSelectors reports whether a selector reads dynamic state from an ancestor.
func (s *Sheet) HasAncestorStateSelectors() bool { return s.stateBranches }

// HasPseudoElements reports whether the sheet can generate before or after content.
func (s *Sheet) HasPseudoElements() bool { return s.pseudoElements }

// HasRelativeSelectors reports whether rule matching reads descendants or siblings.
func (s *Sheet) HasRelativeSelectors() bool { return s.relativeSelectors }

// HasTextSelectors reports whether rule matching reads direct text content.
func (s *Sheet) HasTextSelectors() bool { return s.textSelectors }

// HasReducedMotionQueries reports whether candidates depend on the motion setting.
func (s *Sheet) HasReducedMotionQueries() bool { return s.reducedMotion }

// StateChangesLayoutFor reports whether rules depending on state can change layout.
func (s *Sheet) StateChangesLayoutFor(state State) bool { return s.stateLayoutMask&state != 0 }

// CandidatesHaveMotion reports whether any candidate rule declares motion.
func (s *Sheet) CandidatesHaveMotion(candidates []RuleID) bool {
	for _, id := range candidates {
		if id >= 0 && int(id) < len(s.rules) && s.rules[id].motion {
			return true
		}
	}
	return false
}

// ResolveMotion resolves only motion declarations after the normal cascade resolved vars.
func (s *Sheet) ResolveMotion(node NodeInfo, computed *Computed, vars *Vars, out *MotionStyle) {
	out.Transitions = out.Transitions[:0]
	out.Animations = out.Animations[:0]
	if vars == nil {
		return
	}
	context := evalContext{sheet: s, vars: vars, node: node, computed: computed, motion: out, fontSize: computed.Font.Size}
	for _, index := range vars.motionDecls {
		s.applyDecl(&s.decls[index], &context)
	}
}

func sheetScope(source *theme.Sheet, scopes Scopes) (ScopeID, bool) {
	for _, assignment := range scopes.Sheets {
		if assignment.Sheet == source {
			return assignment.Scope, true
		}
	}
	return 0, false
}

func lessSourceOrder(a, b sourceOrder) bool {
	if a.sheet != b.sheet {
		return a.sheet < b.sheet
	}
	if a.line != b.line {
		return a.line < b.line
	}
	if a.column != b.column {
		return a.column < b.column
	}
	return a.sequence < b.sequence
}

func appendProblem(problems []theme.Problem, problem theme.Problem) []theme.Problem {
	if len(problems) >= maxProblems {
		return problems
	}
	return append(problems, problem)
}

// Candidates lists the rules whose static parts match n, in cascade order.
// The caller keeps the returned slice and passes it to Resolve. Recompute it
// when static structure, scope, or the window size changes.
func (s *Sheet) Candidates(n NodeInfo, dst []RuleID) []RuleID {
	dst = dst[:0]
	appendKey := func(key selectorKey) {
		dst = append(dst, s.index[key]...)
	}
	if n.Tag != "" {
		if key, ok := selectorTagKey(n.Tag); ok {
			appendKey(key)
		} else {
			for index := range s.rules {
				dst = append(dst, RuleID(index))
			}
		}
	}
	if n.ID != "" {
		appendKey(selectorKey{kind: theme.SelectorItemID, name: n.ID})
	}
	for _, class := range n.Classes {
		appendKey(selectorKey{kind: theme.SelectorItemClass, name: class})
	}
	for _, attr := range n.Attrs {
		if len(attr.Name) > len(classPrefix) && strings.HasPrefix(attr.Name, classPrefix) {
			appendKey(selectorKey{kind: theme.SelectorItemClass, name: attr.Name[len(classPrefix):]})
		}
	}
	appendKey(selectorKey{kind: theme.SelectorItemUniversal})
	slices.Sort(dst)
	unique := dst[:0]
	for _, id := range dst {
		if len(unique) == 0 || unique[len(unique)-1] != id {
			unique = append(unique, id)
		}
	}
	dst = unique[:0]
	for _, id := range unique {
		rule := &s.rules[id]
		if !rule.media.matches(n) {
			continue
		}
		if matchSelector(&rule.selector, &n, 0, matchStatic, rule.scope, rule.scoped) {
			dst = append(dst, id)
		}
	}
	return dst
}

func (s *Sheet) indexRule(id RuleID) {
	rule := &s.rules[id]
	if len(rule.selector.parts) == 0 {
		return
	}
	var classKey, tagKey selectorKey
	hasClass, hasTag := false, false
	for _, item := range rule.selector.parts[0].items {
		switch item.kind {
		case theme.SelectorItemID:
			key := selectorKey{kind: item.kind, name: item.name}
			s.index[key] = append(s.index[key], id)
			return
		case theme.SelectorItemClass:
			if !hasClass {
				classKey = selectorKey{kind: item.kind, name: item.name}
				hasClass = true
			}
		case theme.SelectorItemTag:
			key, ok := selectorTagKey(item.name)
			if ok && !hasTag {
				tagKey = key
				hasTag = true
			}
		}
	}
	key := selectorKey{kind: theme.SelectorItemUniversal}
	if hasClass {
		key = classKey
	} else if hasTag {
		key = tagKey
	}
	s.index[key] = append(s.index[key], id)
}

func selectorTagKey(name string) (selectorKey, bool) {
	lower := name
	lowered := false
	for index := 0; index < len(name); index++ {
		if name[index] >= utf8.RuneSelf {
			return selectorKey{}, false
		}
		if name[index] >= 'A' && name[index] <= 'Z' && !lowered {
			lower = strings.ToLower(name)
			lowered = true
		}
	}
	return selectorKey{kind: theme.SelectorItemTag, name: lower}, true
}

func (r *compiledRule) dynamicMatch(n *NodeInfo, state State) bool {
	return r.media.matches(*n) && matchSelector(&r.selector, n, state, matchDynamic, r.scope, r.scoped)
}

func (m *mediaQuery) matches(n NodeInfo) bool {
	if m == nil {
		return true
	}
	for _, condition := range m.conditions {
		if !condition.matches(n) {
			return false
		}
	}
	return true
}

type mediaQuery struct {
	conditions    []mediaCondition
	reducedMotion bool
}

type mediaKind uint8

const (
	mediaWidth mediaKind = iota
	mediaHeight
	mediaAspectRatio
	mediaOrientation
	mediaReducedMotion
)

type mediaComparison uint8

const (
	mediaExact mediaComparison = iota
	mediaMin
	mediaMax
	mediaLess
	mediaGreater
	mediaLessEqual
	mediaGreaterEqual
)

type mediaCondition struct {
	kind       mediaKind
	comparison mediaComparison
	value      Length
	ratio      float32
	keyword    string
	reduced    bool
}

func compileMedia(query string) (mediaQuery, bool) {
	return parseMediaQuery(query)
}

func parseRatio(text string) (float32, bool) {
	left, right, found := strings.Cut(text, "/")
	if !found {
		value, ok := parse.Float32(text)
		return value, ok && value > 0
	}
	numerator, okLeft := parse.Float32(strings.TrimSpace(left))
	denominator, okRight := parse.Float32(strings.TrimSpace(right))
	return numerator / denominator, okLeft && okRight && denominator > 0 && numerator > 0
}

func (c mediaCondition) matches(n NodeInfo) bool {
	windowWidth, windowHeight := n.WindowWidth, n.WindowHeight
	if windowWidth <= 0 {
		windowWidth = defaultWindowWidth
	}
	if windowHeight <= 0 {
		windowHeight = defaultWindowHeight
	}
	if c.kind == mediaReducedMotion {
		return n.ReducedMotion == c.reduced
	}
	if c.kind == mediaOrientation {
		portrait := windowHeight >= windowWidth
		return portrait == (c.keyword == "portrait")
	}
	actual := windowWidth
	if c.kind == mediaHeight {
		actual = windowHeight
	}
	if c.kind == mediaAspectRatio {
		actual = windowWidth / windowHeight
		return compareMedia(actual, c.ratio, c.comparison)
	}
	expected := absoluteLength(c.value, n, defaultFontSize).Value
	return compareMedia(actual, expected, c.comparison)
}

func compareMedia(actual, expected float32, comparison mediaComparison) bool {
	switch comparison {
	case mediaMax, mediaLessEqual:
		return actual <= expected
	case mediaLess:
		return actual < expected
	case mediaGreater:
		return actual > expected
	case mediaGreaterEqual, mediaMin:
		return actual >= expected
	default:
		return actual == expected
	}
}
