package style

import (
	"strings"
	"unicode/utf8"

	"github.com/SyntaxNyah/AsyncAO/internal/theme"
)

type varState uint8

const (
	varUnresolved varState = iota
	varResolving
	varResolved
	varInvalid
)

type varEntry struct {
	name     string
	expr     int32
	variable int32
	values   []Value
	state    varState
	active   bool
	external bool
}

// Vars is the reusable custom-property and resolve storage for one node. Parent
// is the parent node's Vars, which provides inheritance without copying values.
// Its slices are reused by Resolve; Lookup results are valid until the next Resolve.
type Vars struct {
	Parent          *Vars
	entries         []varEntry
	fontDecls       []int32
	plainDecls      []int32
	motionDecls     []int32
	scratch         []Value
	parts           [][]Value
	indices         []int32
	external        bool
	storage         ValueScratch
	cacheGeneration uint64
	cacheValid      bool
}

// ValueScratch reuses rare value payloads during one style or motion pass.
type ValueScratch struct {
	calcs      []*Calc
	transforms []*TransformFunction
	mixes      []*TransformMix
}

// Reset releases this pass's values while retaining their storage.
func (s *ValueScratch) Reset() {
	s.calcs = s.calcs[:0]
	s.transforms = s.transforms[:0]
	s.mixes = s.mixes[:0]
}

func (s *ValueScratch) newCalc() *Calc {
	if len(s.calcs) < cap(s.calcs) {
		s.calcs = s.calcs[:len(s.calcs)+1]
	} else {
		s.calcs = append(s.calcs, new(Calc))
	}
	calc := s.calcs[len(s.calcs)-1]
	if calc == nil {
		calc = new(Calc)
		s.calcs[len(s.calcs)-1] = calc
	}
	*calc = Calc{}
	return calc
}

func (s *ValueScratch) newTransform() *TransformFunction {
	if len(s.transforms) < cap(s.transforms) {
		s.transforms = s.transforms[:len(s.transforms)+1]
	} else {
		s.transforms = append(s.transforms, new(TransformFunction))
	}
	transform := s.transforms[len(s.transforms)-1]
	if transform == nil {
		transform = new(TransformFunction)
		s.transforms[len(s.transforms)-1] = transform
	}
	*transform = TransformFunction{}
	return transform
}

func (s *ValueScratch) newTransformMix() *TransformMix {
	if len(s.mixes) < cap(s.mixes) {
		s.mixes = s.mixes[:len(s.mixes)+1]
	} else {
		s.mixes = append(s.mixes, new(TransformMix))
	}
	mix := s.mixes[len(s.mixes)-1]
	if mix == nil {
		mix = new(TransformMix)
		s.mixes[len(s.mixes)-1] = mix
	}
	*mix = TransformMix{}
	return mix
}

// SetResolved sets an external custom property and reports whether it changed.
func (v *Vars) SetResolved(name string, values []Value) bool {
	for index := range v.entries {
		entry := &v.entries[index]
		if entry.name != name {
			continue
		}
		if entry.external && entry.active && entry.state == varResolved && PropertyValuesEqual(entry.values, values) {
			return false
		}
		entry.values = append(entry.values[:0], values...)
		entry.state = varResolved
		entry.active = true
		entry.external = true
		v.external = true
		return true
	}
	v.entries = append(v.entries, varEntry{name: name, values: append([]Value(nil), values...), state: varResolved, active: true, external: true})
	v.external = true
	return true
}

// Lookup returns a custom property's computed values after var() substitution.
// The returned slice belongs to v and must not be changed.
func (v *Vars) Lookup(name string) ([]Value, bool) {
	if v == nil {
		return nil, false
	}
	for index := range v.entries {
		entry := &v.entries[index]
		if entry.active && entry.name == name && entry.state == varResolved {
			return entry.values, true
		}
	}
	return v.Parent.Lookup(name)
}

func (v *Vars) reset() {
	v.resetValues()
	for index := range v.entries {
		if !v.entries[index].external {
			v.entries[index].active = false
		}
	}
	v.fontDecls = v.fontDecls[:0]
	v.plainDecls = v.plainDecls[:0]
	v.motionDecls = v.motionDecls[:0]
	v.cacheValid = false
}

func (v *Vars) resetValues() {
	for index := range v.entries {
		if v.entries[index].external {
			continue
		}
		v.entries[index].state = varUnresolved
		v.entries[index].values = v.entries[index].values[:0]
	}
	v.scratch = v.scratch[:0]
	v.parts = v.parts[:0]
	v.storage.Reset()
}

func (v *Vars) set(name string, variable int32, expr int32) {
	for index := range v.entries {
		entry := &v.entries[index]
		if entry.name != name {
			continue
		}
		entry.expr = expr
		entry.variable = variable
		entry.state = varUnresolved
		entry.active = true
		entry.values = entry.values[:0]
		v.index(variable, index)
		return
	}
	v.entries = append(v.entries, varEntry{name: name, expr: expr, variable: variable, state: varUnresolved, active: true})
	v.index(variable, len(v.entries)-1)
}

func (v *Vars) newCalc() *Calc {
	return v.storage.newCalc()
}

func (v *Vars) index(variable int32, entry int) {
	if variable == 0 {
		return
	}
	index := int(variable - 1)
	for len(v.indices) <= index {
		v.indices = append(v.indices, -1)
	}
	v.indices[index] = int32(entry)
}

func (v *Vars) find(name string, variable int32) *varEntry {
	for current := v; current != nil; current = current.Parent {
		if variable != 0 && int(variable) <= len(current.indices) {
			index := current.indices[variable-1]
			if index >= 0 {
				entry := &current.entries[index]
				if entry.active {
					return entry
				}
			}
		}
		if current.external {
			for index := range current.entries {
				entry := &current.entries[index]
				if entry.active && entry.variable == 0 && entry.name == name {
					return entry
				}
			}
		}
	}
	return nil
}

type evalContext struct {
	sheet    *Sheet
	vars     *Vars
	node     NodeInfo
	computed *Computed
	motion   *MotionStyle
	fontSize float32
}

func (c *evalContext) eval(index int32, dst *[]Value) bool {
	if index == noExpr {
		return true
	}
	node := &c.sheet.exprs[index]
	switch node.kind {
	case exprLiteral:
		*dst = append(*dst, node.value)
		return true
	case exprSequence:
		for child := node.first; child != noExpr; child = c.sheet.exprs[child].next {
			if !c.eval(child, dst) {
				return false
			}
		}
		return true
	case exprVar:
		entry := c.vars.find(node.name, node.variable)
		if entry != nil {
			values, ok := c.resolveEntry(entry)
			if ok {
				*dst = append(*dst, values...)
				return true
			}
		}
		return c.eval(node.first, dst)
	case exprCalc, exprMin, exprMax, exprClamp, exprTransform:
		value, ok := c.evalSingle(index)
		if ok {
			*dst = append(*dst, value)
		}
		return ok
	}
	return false
}

func (c *evalContext) evalSingle(index int32) (Value, bool) {
	if index == noExpr {
		return Value{}, false
	}
	node := &c.sheet.exprs[index]
	switch node.kind {
	case exprLiteral:
		return node.value, true
	case exprTransform:
		return c.evalTransform(index)
	case exprSequence:
		if node.first == noExpr || c.sheet.exprs[node.first].next != noExpr {
			return Value{}, false
		}
		return c.evalSingle(node.first)
	case exprVar:
		entry := c.vars.find(node.name, node.variable)
		if entry != nil {
			values, ok := c.resolveEntry(entry)
			if ok && len(values) == 1 {
				return values[0], true
			}
			if ok && len(values) != 0 {
				return Value{}, false
			}
		}
		return c.evalSingle(node.first)
	case exprCalc:
		left, ok := c.evalLength(node.first)
		if !ok {
			return Value{}, false
		}
		right, ok := c.evalLength(c.sheet.exprs[node.first].next)
		if !ok {
			return Value{}, false
		}
		length := foldCalculation(node.op, left, right, nil, c.vars)
		return Value{Kind: ValueLength, Length: length}, true
	case exprMin, exprMax:
		op := CalcMin
		if node.kind == exprMax {
			op = CalcMax
		}
		child := node.first
		result, ok := c.evalLength(child)
		if !ok {
			return Value{}, false
		}
		for child = c.sheet.exprs[child].next; child != noExpr; child = c.sheet.exprs[child].next {
			next, ok := c.evalLength(child)
			if !ok {
				return Value{}, false
			}
			result = foldCalculation(op, result, next, nil, c.vars)
		}
		return Value{Kind: ValueLength, Length: result}, true
	case exprClamp:
		minimum, ok := c.evalLength(node.first)
		if !ok {
			return Value{}, false
		}
		preferredIndex := c.sheet.exprs[node.first].next
		preferred, ok := c.evalLength(preferredIndex)
		if !ok {
			return Value{}, false
		}
		maximum, ok := c.evalLength(c.sheet.exprs[preferredIndex].next)
		if !ok {
			return Value{}, false
		}
		length := foldCalculation(CalcClamp, minimum, preferred, &maximum, c.vars)
		return Value{Kind: ValueLength, Length: length}, true
	}
	return Value{}, false
}

func (c *evalContext) evalLength(index int32) (Length, bool) {
	value, ok := c.evalSingle(index)
	if !ok {
		return Length{}, false
	}
	return valueLength(value, c.node, c.fontSize)
}

func (c *evalContext) resolveEntry(entry *varEntry) ([]Value, bool) {
	if entry.state == varResolved {
		return entry.values, true
	}
	if entry.state == varResolving || entry.state == varInvalid {
		return nil, false
	}
	entry.state = varResolving
	entry.values = entry.values[:0]
	if !c.eval(entry.expr, &entry.values) {
		entry.state = varInvalid
		return nil, false
	}
	entry.state = varResolved
	return entry.values, true
}

func (c *evalContext) resolveVars() {
	for index := range c.vars.entries {
		entry := &c.vars.entries[index]
		if entry.active {
			c.resolveEntry(entry)
		}
	}
}

func collectVarNames(sheet *Sheet, expr int32, dst map[string]struct{}) {
	if expr == noExpr {
		return
	}
	node := &sheet.exprs[expr]
	if node.kind == exprVar {
		dst[node.name] = struct{}{}
	}
	if node.kind == exprLiteral {
		if node.value.Kind == ValueKeyword {
			collectRawVarNames(node.value.Text, dst)
		}
		return
	}
	for child := node.first; child != noExpr; child = sheet.exprs[child].next {
		collectVarNames(sheet, child, dst)
	}
}

func collectRawVarNames(text string, dst map[string]struct{}) {
	const prefix = "var("
	for offset := 0; offset < len(text); {
		relative := strings.Index(text[offset:], prefix)
		if relative < 0 {
			return
		}
		at := offset + relative
		if at > 0 && rawVarNameByte(text[at-1]) {
			offset = at + len(prefix)
			continue
		}
		start := at + len(prefix)
		end := rawVarEnd(text, start)
		if end < 0 {
			return
		}
		name, fallback, hasFallback := cutTrackFallback(text[start:end])
		name = strings.TrimSpace(name)
		if isCustomProperty(name) {
			dst[name] = struct{}{}
		}
		if hasFallback {
			collectRawVarNames(fallback, dst)
		}
		offset = end + 1
	}
}

func rawVarEnd(text string, start int) int {
	depth := 1
	for index := start; index < len(text); index++ {
		switch text[index] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return index
			}
		}
	}
	return noExpr
}

func rawVarNameByte(b byte) bool {
	return b == '-' || b == '_' || b >= utf8.RuneSelf || b >= '0' && b <= '9' ||
		b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

func variableCycle(sheet *Sheet, decls []compiledDecl) (theme.Pos, string, bool) {
	edges := make(map[string][]string)
	positions := make(map[string]theme.Pos)
	for _, decl := range decls {
		if !isCustomProperty(decl.name) {
			continue
		}
		refs := make(map[string]struct{})
		collectVarNames(sheet, decl.expr, refs)
		for ref := range refs {
			edges[decl.name] = append(edges[decl.name], ref)
		}
		positions[decl.name] = decl.pos
	}
	const (
		visitNew = iota
		visitOpen
		visitDone
	)
	states := make(map[string]int)
	var visit func(string) (string, bool)
	visit = func(name string) (string, bool) {
		switch states[name] {
		case visitOpen:
			return name, true
		case visitDone:
			return "", false
		}
		states[name] = visitOpen
		for _, ref := range edges[name] {
			if cycle, ok := visit(ref); ok {
				return cycle, true
			}
		}
		states[name] = visitDone
		return "", false
	}
	for name := range edges {
		if cycle, ok := visit(name); ok {
			return positions[name], cycle, true
		}
	}
	return theme.Pos{}, "", false
}
