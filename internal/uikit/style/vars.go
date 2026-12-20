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
	values   []Value
	state    varState
	active   bool
	external bool
}

// Vars is the reusable custom-property and resolve storage for one node. Parent
// is the parent node's Vars, which provides inheritance without copying values.
// Its slices are reused by Resolve; Lookup results are valid until the next Resolve.
type Vars struct {
	Parent  *Vars
	entries []varEntry
	matched []RuleID
	scratch []Value
	parts   [][]Value
	calcs   []*Calc
}

// SetResolved sets an external custom property, such as one supplied by a bound inline style.
func (v *Vars) SetResolved(name string, values []Value) {
	for index := range v.entries {
		entry := &v.entries[index]
		if entry.name != name {
			continue
		}
		entry.values = append(entry.values[:0], values...)
		entry.state = varResolved
		entry.active = true
		entry.external = true
		return
	}
	v.entries = append(v.entries, varEntry{name: name, values: append([]Value(nil), values...), state: varResolved, active: true, external: true})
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
	for index := range v.entries {
		if v.entries[index].external {
			continue
		}
		v.entries[index].active = false
		v.entries[index].state = varUnresolved
		v.entries[index].values = v.entries[index].values[:0]
	}
	v.matched = v.matched[:0]
	v.scratch = v.scratch[:0]
	v.parts = v.parts[:0]
	v.calcs = v.calcs[:0]
}

func (v *Vars) set(name string, expr int32) {
	for index := range v.entries {
		entry := &v.entries[index]
		if entry.name != name {
			continue
		}
		entry.expr = expr
		entry.state = varUnresolved
		entry.active = true
		entry.values = entry.values[:0]
		return
	}
	v.entries = append(v.entries, varEntry{name: name, expr: expr, state: varUnresolved, active: true})
}

func (v *Vars) newCalc() *Calc {
	if len(v.calcs) < cap(v.calcs) {
		v.calcs = v.calcs[:len(v.calcs)+1]
	} else {
		v.calcs = append(v.calcs, new(Calc))
	}
	calc := v.calcs[len(v.calcs)-1]
	*calc = Calc{}
	return calc
}

func (v *Vars) find(name string) *varEntry {
	for index := range v.entries {
		entry := &v.entries[index]
		if entry.active && entry.name == name {
			return entry
		}
	}
	if v.Parent != nil {
		return v.Parent.find(name)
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
		entry := c.vars.find(node.name)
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
		entry := c.vars.find(node.name)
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
