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
