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
	kind     theme.SelectorItemKind
	name     string
	value    string
	hasValue bool
}

type compiledPart struct {
	combinator theme.Combinator
	items      []compiledItem
}

type compiledSelector struct {
	parts       []compiledPart // right to left
	specificity specificity
	pseudo      string
}

func compileSelector(selector theme.Selector) (compiledSelector, bool) {
	compiled := compiledSelector{parts: make([]compiledPart, len(selector.Parts))}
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
			value := item.Value
			if item.Kind == theme.SelectorItemAttr && item.HasValue {
				value = unquoteCSS(value)
			}
			compiled.parts[destination].items = append(compiled.parts[destination].items, compiledItem{
				kind: item.Kind, name: item.Name, value: value, hasValue: item.HasValue,
			})
			switch item.Kind {
			case theme.SelectorItemID:
				compiled.specificity.ids++
			case theme.SelectorItemClass, theme.SelectorItemAttr, theme.SelectorItemPseudo:
				compiled.specificity.classes++
			case theme.SelectorItemTag:
				compiled.specificity.tags++
			}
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
)

func matchSelector(selector *compiledSelector, n *NodeInfo, state State, mode selectorMatchMode, scope ScopeID, scoped bool) bool {
	if len(selector.parts) == 0 || n == nil || n.Pseudo != selector.pseudo {
		return false
	}
	return matchSelectorPart(selector, 0, n, state, mode, scope, scoped)
}

func matchSelectorPart(selector *compiledSelector, index int, n *NodeInfo, state State, mode selectorMatchMode, scope ScopeID, scoped bool) bool {
	if n == nil || scoped && n.Scope != scope && n.InlineScope != scope || !matchCompound(selector.parts[index].items, *n, state, mode) {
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
	}
	return false
}

func matchCompound(items []compiledItem, n NodeInfo, state State, mode selectorMatchMode) bool {
	for _, item := range items {
		if !matchItem(item, n, state, mode) {
			return false
		}
	}
	return true
}

func matchItem(item compiledItem, n NodeInfo, state State, mode selectorMatchMode) bool {
	if mode == matchDynamic {
		return matchDynamicItem(item, n, state)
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
		return dynamic || hasClass(n, item.name)
	case theme.SelectorItemAttr:
		if item.name == "server" || item.name == "area" {
			return true
		}
		value, ok := attribute(n, item.name)
		return ok && (!item.hasValue || value == item.value)
	case theme.SelectorItemPseudo:
		return matchStaticPseudo(item.name, n)
	}
	return false
}

func matchDynamicItem(item compiledItem, n NodeInfo, state State) bool {
	switch item.kind {
	case theme.SelectorItemClass:
		_, dynamic := dynamicClass(n, item.name)
		return !dynamic || classBinding(n, item.name)
	case theme.SelectorItemAttr:
		if item.name != "server" && item.name != "area" {
			return true
		}
		value, ok := attribute(n, item.name)
		return ok && (!item.hasValue || value == item.value)
	case theme.SelectorItemPseudo:
		flag, ok := pseudoState(item.name)
		return !ok || state&flag != 0
	default:
		return true
	}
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
