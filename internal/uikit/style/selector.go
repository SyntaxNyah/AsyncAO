package style

import (
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/theme"
)

const classPrefix = "class."

type specificity struct {
	ids     int32
	classes int32
	tags    int32
}

type compiledItem struct {
	kind      theme.SelectorItemKind
	name      string
	value     string
	hasValue  bool
	operator  theme.AttrOperator
	flag      byte
	arguments []compiledSelector
	nth       *compiledNth
}

type compiledPart struct {
	combinator theme.Combinator
	items      []compiledItem
}

type compiledSelector struct {
	parts       []compiledPart // right to left
	specificity specificity
	pseudo      string
	relative    theme.Combinator
}

func compileSelector(selector theme.Selector) (compiledSelector, bool) {
	compiled := compiledSelector{parts: make([]compiledPart, len(selector.Parts)), relative: selector.Relative}
	for sourceIndex := range selector.Parts {
		part := selector.Parts[sourceIndex]
		destination := len(selector.Parts) - 1 - sourceIndex
		compiled.parts[destination].combinator = part.Combinator
		compiled.parts[destination].items = make([]compiledItem, 0, len(part.Items))
		for _, item := range part.Items {
			if item.Kind == theme.SelectorItemAmp {
				return compiledSelector{}, false
			}
			if item.Kind == theme.SelectorItemPseudoElement {
				compiled.pseudo = item.Name
				if item.Name != "before" && item.Name != "after" {
					compiled.pseudo = "unsupported-" + item.Name
				}
				compiled.specificity.tags++
				continue
			}
			compiledItem, itemSpecificity, ok := compileSelectorItem(item)
			if !ok {
				return compiledSelector{}, false
			}
			compiled.parts[destination].items = append(compiled.parts[destination].items, compiledItem)
			compiled.specificity = addSpecificity(compiled.specificity, itemSpecificity)
		}
	}
	return compiled, true
}

func lessSpecificity(a, b specificity) bool {
	if a.ids != b.ids {
		return a.ids < b.ids
	}
	if a.classes != b.classes {
		return a.classes < b.classes
	}
	return a.tags < b.tags
}

type selectorMatchMode uint8

const (
	matchStatic selectorMatchMode = iota
	matchDynamic
	matchFull
)

func matchSelector(selector *compiledSelector, n *NodeInfo, state State, mode selectorMatchMode, scope ScopeID, scoped bool) bool {
	if len(selector.parts) == 0 || n == nil || n.Pseudo != selector.pseudo {
		return false
	}
	return matchSelectorPart(selector, 0, n, state, mode, scope, scoped)
}

func matchSelectorPart(selector *compiledSelector, index int, n *NodeInfo, state State, mode selectorMatchMode, scope ScopeID, scoped bool) bool {
	if n == nil || scoped && n.Scope != scope && n.InlineScope != scope || !matchCompound(selector.parts[index].items, *n, state, mode, scope, scoped) {
		return false
	}
	if index == len(selector.parts)-1 {
		return true
	}
	relation := selector.parts[index].combinator
	next := index + 1
	switch relation {
	case theme.CombinatorChild:
		parent := n.Parent
		if parent == nil {
			return false
		}
		return matchSelectorPart(selector, next, parent, parent.State, mode, scope, scoped)
	case theme.CombinatorDescendant:
		for ancestor := n.Parent; ancestor != nil; ancestor = ancestor.Parent {
			if matchSelectorPart(selector, next, ancestor, ancestor.State, mode, scope, scoped) {
				return true
			}
		}
	case theme.CombinatorNextSibling:
		return n.Prev != nil && matchSelectorPart(selector, next, n.Prev, n.Prev.State, mode, scope, scoped)
	case theme.CombinatorSubsequentSibling:
		for sibling := n.Prev; sibling != nil; sibling = sibling.Prev {
			if matchSelectorPart(selector, next, sibling, sibling.State, mode, scope, scoped) {
				return true
			}
		}
	}
	return false
}

func matchCompound(items []compiledItem, n NodeInfo, state State, mode selectorMatchMode, scope ScopeID, scoped bool) bool {
	for _, item := range items {
		if !matchItem(item, n, state, mode, scope, scoped) {
			return false
		}
	}
	return true
}

func matchItem(item compiledItem, n NodeInfo, state State, mode selectorMatchMode, scope ScopeID, scoped bool) bool {
	if mode == matchDynamic {
		return matchDynamicItem(item, n, state, scope, scoped)
	}
	switch item.kind {
	case theme.SelectorItemUniversal:
		return true
	case theme.SelectorItemTag:
		return strings.EqualFold(n.Tag, item.name)
	case theme.SelectorItemID:
		return n.ID == item.name
	case theme.SelectorItemClass:
		_, dynamic := dynamicClass(n, item.name)
		if mode == matchFull {
			return hasClass(n, item.name) || dynamic && classBinding(n, item.name)
		}
		return dynamic || hasClass(n, item.name)
	case theme.SelectorItemAttr:
		return matchAttribute(item, n, mode == matchStatic)
	case theme.SelectorItemPseudo:
		return matchPseudoItem(item, n, state, mode, scope, scoped)
	}
	return false
}

func matchDynamicItem(item compiledItem, n NodeInfo, state State, scope ScopeID, scoped bool) bool {
	switch item.kind {
	case theme.SelectorItemClass:
		_, dynamic := dynamicClass(n, item.name)
		return !dynamic || classBinding(n, item.name)
	case theme.SelectorItemAttr:
		if item.name != "server" && item.name != "area" {
			return true
		}
		return matchAttribute(item, n, false)
	case theme.SelectorItemPseudo:
		if item.nth == nil && len(item.arguments) == 0 {
			if _, ok := pseudoState(item.name); !ok {
				return true
			}
		}
		return matchPseudoItem(item, n, state, matchDynamic, scope, scoped)
	default:
		return true
	}
}

func matchPseudo(name string, n NodeInfo, state State, mode selectorMatchMode) bool {
	if flag, ok := pseudoState(name); ok {
		return mode == matchStatic || state&flag != 0
	}
	return matchStaticPseudo(name, n)
}

func matchStaticPseudo(name string, n NodeInfo) bool {
	if _, ok := pseudoState(name); ok {
		return true
	}
	switch name {
	case "first-child":
		return n.Prev == nil
	case "last-child":
		return n.Next == nil
	case "root":
		return n.Root
	}
	return false
}

func pseudoState(name string) (State, bool) {
	switch name {
	case "hover":
		return StateHover, true
	case "active":
		return StateActive, true
	case "focus":
		return StateFocus, true
	case "checked":
		return StateChecked, true
	case "disabled":
		return StateDisabled, true
	case "open":
		return StateOpen, true
	default:
		return 0, false
	}
}

func hasClass(n NodeInfo, name string) bool {
	for _, class := range n.Classes {
		if class == name {
			return true
		}
	}
	return false
}

func dynamicClass(n NodeInfo, name string) (string, bool) {
	for _, attr := range n.Attrs {
		if len(attr.Name) > len(classPrefix) && strings.HasPrefix(attr.Name, classPrefix) && attr.Name[len(classPrefix):] == name {
			return attr.Value, true
		}
	}
	return "", false
}

func classBinding(n NodeInfo, name string) bool {
	value, ok := dynamicClass(n, name)
	if !ok {
		return false
	}
	switch {
	case value == "", strings.EqualFold(value, "false"), value == "0", strings.EqualFold(value, "no"), strings.EqualFold(value, "off"):
		return false
	default:
		return true
	}
}

func attribute(n NodeInfo, name string) (string, bool) {
	for _, attr := range n.Attrs {
		if attr.Name == name {
			return attr.Value, true
		}
	}
	return "", false
}
