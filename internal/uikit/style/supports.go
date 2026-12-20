package style

import (
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/theme"
)

const supportsPairLen = 2

func compileSupports(query string) (bool, bool) {
	return evalSupports(strings.ToLower(strings.TrimSpace(query)))
}

func evalSupports(query string) (bool, bool) {
	query = strings.TrimSpace(query)
	if strings.HasPrefix(query, "not ") {
		matches, ok := evalSupports(strings.TrimSpace(strings.TrimPrefix(query, "not ")))
		return !matches, ok
	}
	if parts, found := splitSupportsBoolean(query, " or "); found {
		matched := false
		for _, part := range parts {
			matches, ok := evalSupports(part)
			if !ok {
				return false, false
			}
			matched = matched || matches
		}
		return matched, true
	}
	if parts, found := splitSupportsBoolean(query, " and "); found {
		matched := true
		for _, part := range parts {
			matches, ok := evalSupports(part)
			if !ok {
				return false, false
			}
			matched = matched && matches
		}
		return matched, true
	}
	inner, ok := supportsOuterParentheses(query)
	if !ok {
		return false, false
	}
	if strings.Contains(inner, ":") {
		return evalSupportsDeclaration(inner)
	}
	return evalSupports(inner)
}

func evalSupportsDeclaration(declaration string) (bool, bool) {
	prop, value, ok := strings.Cut(declaration, ":")
	if !ok || strings.TrimSpace(value) == "" {
		return false, false
	}
	tokens, ok := theme.SupportsDeclaration(prop, value)
	if !ok {
		return false, true
	}
	compiled := &Sheet{}
	var problems []theme.Problem
	compiler := valueCompiler{sheet: compiled, probs: &problems}
	prop = strings.ToLower(strings.TrimSpace(prop))
	switch prop {
	case "outline", "outline-width", "outline-style", "outline-color", "outline-offset":
		_, ok = compiler.compileOutline(prop, tokens)
	default:
		_, ok = compiler.compile(tokens)
	}
	return ok && len(problems) == 0, true
}

func splitSupportsBoolean(query, operator string) ([]string, bool) {
	depth := 0
	start := 0
	var parts []string
	for index := 0; index < len(query); index++ {
		switch query[index] {
		case '(':
			depth++
		case ')':
			depth--
		}
		if depth == 0 && strings.HasPrefix(query[index:], operator) {
			parts = append(parts, query[start:index])
			start = index + len(operator)
			index = start - 1
		}
	}
	if len(parts) == 0 {
		return nil, false
	}
	parts = append(parts, query[start:])
	return parts, true
}

func supportsOuterParentheses(query string) (string, bool) {
	if len(query) < supportsPairLen || query[0] != '(' || query[len(query)-1] != ')' {
		return "", false
	}
	depth := 0
	for index := 0; index < len(query); index++ {
		switch query[index] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 && index != len(query)-1 {
				return "", false
			}
		}
		if depth < 0 {
			return "", false
		}
	}
	if depth != 0 {
		return "", false
	}
	return strings.TrimSpace(query[1 : len(query)-1]), true
}
