package style

import "github.com/SyntaxNyah/AsyncAO/internal/theme"

func selectorHasDynamicState(selector compiledSelector) bool {
	for _, part := range selector.parts {
		for _, item := range part.items {
			if item.kind == theme.SelectorItemPseudo {
				if _, ok := pseudoState(item.name); ok {
					return true
				}
			}
			if itemsHaveDynamicState(item) {
				return true
			}
		}
	}
	return false
}

func itemsHaveDynamicState(item compiledItem) bool {
	for index := range item.arguments {
		if selectorHasDynamicState(item.arguments[index]) {
			return true
		}
	}
	if item.nth != nil {
		for index := range item.nth.of {
			if selectorHasDynamicState(item.nth.of[index]) {
				return true
			}
		}
	}
	return false
}

func selectorHasRelative(selector compiledSelector) bool {
	return selectorHasPseudo(selector, "has")
}

func selectorHasPseudo(selector compiledSelector, name string) bool {
	for _, part := range selector.parts {
		for _, item := range part.items {
			if item.kind == theme.SelectorItemPseudo && item.name == name {
				return true
			}
			for index := range item.arguments {
				if selectorHasRelative(item.arguments[index]) {
					return true
				}
			}
			if item.nth != nil {
				for index := range item.nth.of {
					if selectorHasRelative(item.nth.of[index]) {
						return true
					}
				}
			}
		}
	}
	return false
}

// selectorStateMasks separates direct state tests from tests nested in a
// functional pseudo-class. Functional arguments can invert or redirect the
// subject, so their rules use before/after matching instead of a reverse walk.
func selectorStateMasks(selector compiledSelector) (states, complex State) {
	for _, part := range selector.parts {
		partStates, partComplex := partStateMasks(part)
		states |= partStates
		complex |= partComplex
	}
	return states, complex
}

func partStateMasks(part compiledPart) (states, complex State) {
	for _, item := range part.items {
		states, complex = itemStateMasks(item, states, complex)
	}
	return states, complex
}

func itemStateMasks(item compiledItem, states, complex State) (State, State) {
	if item.kind != theme.SelectorItemPseudo {
		return states, complex
	}
	if item.nth == nil && len(item.arguments) == 0 {
		if state, ok := pseudoState(item.name); ok {
			states |= state
			return states, complex
		}
	}
	for index := range item.arguments {
		nested, nestedComplex := selectorStateMasks(item.arguments[index])
		states |= nested
		complex |= nested | nestedComplex
	}
	if item.nth != nil {
		for index := range item.nth.of {
			nested, nestedComplex := selectorStateMasks(item.nth.of[index])
			states |= nested
			complex |= nested | nestedComplex
		}
	}
	return states, complex
}

// InvalidateStateRelatives yields relatives whose full selector match changes
// when changed enters or leaves state. The changed subject is marked by the
// input path itself. Direct combinators walk back from the changed node;
// functional selectors use a capped before/after tree walk.
func (s *Sheet) InvalidateStateRelatives(changed *NodeInfo, state State, yield func(*NodeInfo)) {
	if changed == nil || state == 0 || yield == nil || s.stateRelatives&state == 0 {
		return
	}
	root := changed
	for root.Parent != nil {
		root = root.Parent
	}
	for _, id := range s.stateRules[state] {
		rule := &s.rules[id]
		if rule.complexStates&state != 0 {
			remaining := maxSelectorWalk
			invalidateStateTree(rule, changed, root, state, &remaining, yield)
			continue
		}
		for partIndex := range rule.selector.parts {
			if partIndex == 0 {
				continue
			}
			if !partHasDirectState(rule.selector.parts[partIndex], state) ||
				!statePartMatches(rule, partIndex, changed) {
				continue
			}
			remaining := maxSelectorWalk
			invalidateStatePart(rule, changed, partIndex, changed, state, &remaining, yield)
		}
	}
}

func partHasDirectState(part compiledPart, state State) bool {
	for _, item := range part.items {
		if item.kind != theme.SelectorItemPseudo || item.nth != nil || len(item.arguments) != 0 {
			continue
		}
		if flag, ok := pseudoState(item.name); ok && flag == state {
			return true
		}
	}
	return false
}

func statePartMatches(rule *compiledRule, part int, node *NodeInfo) bool {
	if node == nil || rule.scoped && node.Scope != rule.scope && node.InlineScope != rule.scope {
		return false
	}
	return matchCompound(rule.selector.parts[part].items, *node, 0, matchStatic, rule.scope, rule.scoped)
}

func invalidateStatePart(rule *compiledRule, changed *NodeInfo, part int, node *NodeInfo, state State, remaining *int, yield func(*NodeInfo)) {
	if node == nil || *remaining <= 0 {
		return
	}
	*remaining--
	if part == 0 {
		yieldStateChange(rule, changed, node, state, yield)
		return
	}
	previous := part - 1
	relation := rule.selector.parts[previous].combinator
	switch relation {
	case theme.CombinatorChild:
		for child := node.FirstChild; child != nil; child = child.Next {
			if statePartMatches(rule, previous, child) {
				invalidateStatePart(rule, changed, previous, child, state, remaining, yield)
			}
		}
	case theme.CombinatorDescendant:
		invalidateStateDescendants(rule, changed, previous, node, state, remaining, yield)
	case theme.CombinatorNextSibling:
		if statePartMatches(rule, previous, node.Next) {
			invalidateStatePart(rule, changed, previous, node.Next, state, remaining, yield)
		}
	case theme.CombinatorSubsequentSibling:
		for sibling := node.Next; sibling != nil; sibling = sibling.Next {
			if statePartMatches(rule, previous, sibling) {
				invalidateStatePart(rule, changed, previous, sibling, state, remaining, yield)
			}
		}
	}
}

func invalidateStateDescendants(rule *compiledRule, changed *NodeInfo, part int, node *NodeInfo, state State, remaining *int, yield func(*NodeInfo)) {
	for child := node.FirstChild; child != nil && *remaining > 0; child = child.Next {
		if statePartMatches(rule, part, child) {
			invalidateStatePart(rule, changed, part, child, state, remaining, yield)
		}
		invalidateStateDescendants(rule, changed, part, child, state, remaining, yield)
	}
}

func invalidateStateTree(rule *compiledRule, changed, node *NodeInfo, state State, remaining *int, yield func(*NodeInfo)) {
	if node == nil || *remaining <= 0 {
		return
	}
	*remaining--
	yieldStateChange(rule, changed, node, state, yield)
	for child := node.FirstChild; child != nil; child = child.Next {
		invalidateStateTree(rule, changed, child, state, remaining, yield)
	}
}

func yieldStateChange(rule *compiledRule, changed, candidate *NodeInfo, state State, yield func(*NodeInfo)) {
	if candidate == changed {
		return
	}
	previous := changed.State
	before := stateRuleMatches(rule, changed, candidate)
	changed.State = previous ^ state
	after := stateRuleMatches(rule, changed, candidate)
	changed.State = previous
	if before != after {
		yield(candidate)
	}
}

func stateRuleMatches(rule *compiledRule, changed, candidate *NodeInfo) bool {
	state := candidate.State
	if candidate == changed {
		state = changed.State
	}
	return rule.media.matches(*candidate) && matchSelector(&rule.selector, candidate, state, matchFull, rule.scope, rule.scoped)
}
