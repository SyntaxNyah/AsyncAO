package style

import (
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/theme"
)

const (
	maxSelectorWalk = 20000
	nthPositionOne  = 1
	attributeFlagI  = 'i'
)

type compiledNth struct {
	a, b int32
	of   []compiledSelector
}

func compileSelectorItem(item theme.SelectorItem) (compiledItem, specificity, bool) {
	compiled := compiledItem{
		kind: item.Kind, name: item.Name, value: item.Value, hasValue: item.HasValue,
		operator: item.Operator, flag: item.Flag,
	}
	if item.Kind == theme.SelectorItemAttr && item.HasValue {
		compiled.value = unquoteCSS(item.Value)
	}
	var spec specificity
	switch item.Kind {
	case theme.SelectorItemID:
		spec.ids = 1
	case theme.SelectorItemClass, theme.SelectorItemAttr:
		spec.classes = 1
	case theme.SelectorItemTag:
		spec.tags = 1
	case theme.SelectorItemPseudo:
		return compilePseudoItem(compiled, item)
	}
	return compiled, spec, true
}

func compilePseudoItem(compiled compiledItem, item theme.SelectorItem) (compiledItem, specificity, bool) {
	if item.Nth != nil {
		compiled.nth = &compiledNth{a: item.Nth.A, b: item.Nth.B}
		spec := specificity{classes: 1}
		tof := specificity{}
		for _, source := range item.Nth.Of {
			argument, ok := compileSelector(source)
			if !ok {
				return compiledItem{}, specificity{}, false
			}
			compiled.nth.of = append(compiled.nth.of, argument)
			if lessSpecificity(tof, argument.specificity) {
				tof = argument.specificity
			}
		}
		spec = addSpecificity(spec, tof)
		return compiled, spec, true
	}
	if len(item.Arguments) == 0 {
		return compiled, specificity{classes: 1}, true
	}
	compiled.arguments = make([]compiledSelector, 0, len(item.Arguments))
	var spec specificity
	for _, source := range item.Arguments {
		argument, ok := compileSelector(source)
		if !ok {
			return compiledItem{}, specificity{}, false
		}
		compiled.arguments = append(compiled.arguments, argument)
		if item.Name != "where" && lessSpecificity(spec, argument.specificity) {
			spec = argument.specificity
		}
	}
	return compiled, spec, true
}

func addSpecificity(a, b specificity) specificity {
	return specificity{ids: a.ids + b.ids, classes: a.classes + b.classes, tags: a.tags + b.tags}
}

func matchAttribute(item compiledItem, n NodeInfo, staticOnly bool) bool {
	dynamic := item.name == "server" || item.name == "area"
	if staticOnly && dynamic {
		return true
	}
	value, ok := attribute(n, item.name)
	if !ok {
		return false
	}
	if !item.hasValue {
		return true
	}
	expected := item.value
	fold := item.flag == attributeFlagI
	switch item.operator {
	case theme.AttrEquals:
		return attributeEqual(value, expected, fold)
	case theme.AttrIncludes:
		return attributeIncludes(value, expected, fold)
	case theme.AttrDashMatch:
		return attributeEqual(value, expected, fold) || len(value) > len(expected) && attributeEqual(value[:len(expected)], expected, fold) && value[len(expected)] == '-'
	case theme.AttrPrefix:
		return expected != "" && len(value) >= len(expected) && attributeEqual(value[:len(expected)], expected, fold)
	case theme.AttrSuffix:
		return expected != "" && len(value) >= len(expected) && attributeEqual(value[len(value)-len(expected):], expected, fold)
	case theme.AttrSubstring:
		return expected != "" && attributeContains(value, expected, fold)
	default:
		return false
	}
}

func attributeEqual(a, b string, fold bool) bool {
	if !fold {
		return a == b
	}
	if len(a) != len(b) {
		return false
	}
	for index := 0; index < len(a); index++ {
		if asciiLower(a[index]) != asciiLower(b[index]) {
			return false
		}
	}
	return true
}

func asciiLower(b byte) byte {
	if b >= 'A' && b <= 'Z' {
		return b + ('a' - 'A')
	}
	return b
}

func attributeIncludes(value, expected string, fold bool) bool {
	for len(value) > 0 {
		value = strings.TrimLeft(value, " \t\r\n\f")
		if value == "" {
			return false
		}
		end := strings.IndexAny(value, " \t\r\n\f")
		if end < 0 {
			end = len(value)
		}
		if attributeEqual(value[:end], expected, fold) {
			return true
		}
		value = value[end:]
	}
	return false
}

func attributeContains(value, expected string, fold bool) bool {
	if !fold {
		return strings.Contains(value, expected)
	}
	for index := 0; index+len(expected) <= len(value); index++ {
		if attributeEqual(value[index:index+len(expected)], expected, true) {
			return true
		}
	}
	return false
}

func matchPseudoItem(item compiledItem, n NodeInfo, state State, mode selectorMatchMode, scope ScopeID, scoped bool) bool {
	if item.nth != nil {
		return matchNth(item, &n, state, mode, scope, scoped)
	}
	switch item.name {
	case "not", "is", "where":
		if mode == matchStatic {
			return true
		}
		matched := false
		for index := range item.arguments {
			if matchSelector(&item.arguments[index], &n, state, matchFull, scope, scoped) {
				matched = true
				break
			}
		}
		if item.name == "not" {
			return !matched
		}
		return matched
	case "has":
		return mode == matchStatic || matchHas(item.arguments, &n, scope, scoped)
	default:
		return matchPseudo(item.name, n, state, mode) || matchStructuralPseudo(item.name, &n)
	}
}

func matchStructuralPseudo(name string, n *NodeInfo) bool {
	switch name {
	case "only-child":
		return n.Prev == nil && n.Next == nil
	case "first-of-type":
		return siblingTypeIndex(n, false, true) == nthPositionOne
	case "last-of-type":
		return siblingTypeIndex(n, true, true) == nthPositionOne
	case "only-of-type":
		return siblingTypeIndex(n, false, true) == nthPositionOne && siblingTypeIndex(n, true, true) == nthPositionOne
	case "empty":
		return n.FirstChild == nil && !n.HasText
	default:
		return false
	}
}

func matchNth(item compiledItem, n *NodeInfo, state State, mode selectorMatchMode, scope ScopeID, scoped bool) bool {
	if mode == matchStatic && len(item.nth.of) > 0 {
		return true
	}
	fromEnd := item.name == "nth-last-child" || item.name == "nth-last-of-type"
	ofType := item.name == "nth-of-type" || item.name == "nth-last-of-type"
	if len(item.nth.of) > 0 && !matchAnySelector(item.nth.of, n, state, scope, scoped) {
		return false
	}
	position := siblingPosition(n, fromEnd, ofType, item.nth.of, scope, scoped)
	difference := position - item.nth.b
	if item.nth.a == 0 {
		return position == item.nth.b
	}
	if item.nth.a > 0 && difference < 0 || item.nth.a < 0 && difference > 0 {
		return false
	}
	return difference%item.nth.a == 0
}

func matchAnySelector(selectors []compiledSelector, n *NodeInfo, state State, scope ScopeID, scoped bool) bool {
	for index := range selectors {
		if matchSelector(&selectors[index], n, state, matchFull, scope, scoped) {
			return true
		}
	}
	return false
}

func siblingPosition(n *NodeInfo, fromEnd, ofType bool, of []compiledSelector, scope ScopeID, scoped bool) int32 {
	position := int32(nthPositionOne)
	for sibling := siblingNext(n, fromEnd); sibling != nil; sibling = siblingNext(sibling, fromEnd) {
		if ofType && !strings.EqualFold(sibling.Tag, n.Tag) {
			continue
		}
		if len(of) > 0 && !matchAnySelector(of, sibling, sibling.State, scope, scoped) {
			continue
		}
		position++
	}
	return position
}

func siblingNext(n *NodeInfo, fromEnd bool) *NodeInfo {
	if fromEnd {
		return n.Next
	}
	return n.Prev
}

func siblingTypeIndex(n *NodeInfo, fromEnd, ofType bool) int32 {
	return siblingPosition(n, fromEnd, ofType, nil, 0, false)
}

func matchHas(arguments []compiledSelector, anchor *NodeInfo, scope ScopeID, scoped bool) bool {
	anchor = canonicalNode(anchor)
	for index := range arguments {
		remaining := maxSelectorWalk
		selector := &arguments[index]
		switch selector.relative {
		case theme.CombinatorNextSibling:
			if matchRelativeTree(selector, anchor.Next, anchor, &remaining, scope, scoped) {
				return true
			}
		case theme.CombinatorSubsequentSibling:
			for sibling := anchor.Next; sibling != nil; sibling = sibling.Next {
				if matchRelativeTree(selector, sibling, anchor, &remaining, scope, scoped) {
					return true
				}
			}
		default:
			for child := anchor.FirstChild; child != nil; child = child.Next {
				if matchRelativeTree(selector, child, anchor, &remaining, scope, scoped) {
					return true
				}
			}
		}
	}
	return false
}

func matchRelativeTree(selector *compiledSelector, root, anchor *NodeInfo, remaining *int, scope ScopeID, scoped bool) bool {
	if root == nil || *remaining <= 0 {
		return false
	}
	*remaining = *remaining - 1
	if matchRelativeSelector(selector, root, anchor, scope, scoped) {
		return true
	}
	for child := root.FirstChild; child != nil; child = child.Next {
		if matchRelativeTree(selector, child, anchor, remaining, scope, scoped) {
			return true
		}
	}
	return false
}

func matchRelativeSelector(selector *compiledSelector, subject, anchor *NodeInfo, scope ScopeID, scoped bool) bool {
	if len(selector.parts) == 0 || subject.Pseudo != selector.pseudo {
		return false
	}
	return matchRelativePart(selector, 0, subject, anchor, subject.State, scope, scoped)
}

func matchRelativePart(selector *compiledSelector, index int, n, anchor *NodeInfo, state State, scope ScopeID, scoped bool) bool {
	if n == nil || scoped && n.Scope != scope && n.InlineScope != scope || !matchCompound(selector.parts[index].items, *n, state, matchFull, scope, scoped) {
		return false
	}
	if index == len(selector.parts)-1 {
		return relativeAnchorMatches(selector.relative, n, anchor)
	}
	next := index + 1
	switch selector.parts[index].combinator {
	case theme.CombinatorChild:
		if n.Parent == nil {
			return false
		}
		return matchRelativePart(selector, next, n.Parent, anchor, n.Parent.State, scope, scoped)
	case theme.CombinatorDescendant:
		for parent := n.Parent; parent != nil; parent = parent.Parent {
			if matchRelativePart(selector, next, parent, anchor, parent.State, scope, scoped) {
				return true
			}
		}
	case theme.CombinatorNextSibling:
		return n.Prev != nil && matchRelativePart(selector, next, n.Prev, anchor, n.Prev.State, scope, scoped)
	case theme.CombinatorSubsequentSibling:
		for sibling := n.Prev; sibling != nil; sibling = sibling.Prev {
			if matchRelativePart(selector, next, sibling, anchor, sibling.State, scope, scoped) {
				return true
			}
		}
	}
	return false
}

func canonicalNode(n *NodeInfo) *NodeInfo {
	if n.FirstChild != nil && n.FirstChild.Parent != nil {
		return n.FirstChild.Parent
	}
	if n.Next != nil && n.Next.Prev != nil {
		return n.Next.Prev
	}
	if n.Prev != nil && n.Prev.Next != nil {
		return n.Prev.Next
	}
	return n
}

func relativeAnchorMatches(relative theme.Combinator, n, anchor *NodeInfo) bool {
	switch relative {
	case theme.CombinatorChild:
		return n.Parent == anchor
	case theme.CombinatorNextSibling:
		return anchor.Next == n
	case theme.CombinatorSubsequentSibling:
		for sibling := anchor.Next; sibling != nil; sibling = sibling.Next {
			if sibling == n {
				return true
			}
		}
		return false
	default:
		for parent := n.Parent; parent != nil; parent = parent.Parent {
			if parent == anchor {
				return true
			}
		}
		return false
	}
}
