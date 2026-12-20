package uikit

import (
	"strconv"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

func (c *screenCompiler) compileInlineStyle(node *screenNode, attr theme.Attr, element *elementNodeSpec, lexical *compileScope) ([]inlineVar, style.ScopeID) {
	scope := c.newScope()
	var vars []inlineVar
	var source strings.Builder
	for index := 0; index < len(attr.Value); {
		if index+1 < len(attr.Value) && (attr.Value[index:index+2] == "{{" || attr.Value[index:index+2] == "}}") {
			source.WriteByte(attr.Value[index])
			index += 2
			continue
		}
		if attr.Value[index] != '{' {
			source.WriteByte(attr.Value[index])
			index++
			continue
		}
		end := strings.IndexByte(attr.Value[index+1:], '}')
		if end < 0 {
			c.error(attr.Pos, "unclosed binding in inline style")
			break
		}
		end += index + 1
		ref, ok := c.resolveRef(attr.Value[index+1:end], lexical, attr.Pos)
		if ok {
			name := inlineScopePrefix + strconv.FormatInt(int64(node.index), decimalBase) + "-" + strconv.Itoa(len(vars))
			vars = append(vars, inlineVar{name: name, expression: valueExpression{parts: []expressionPart{{ref: ref, binding: true}}}})
			source.WriteString("var(" + name + ")")
		}
		index = end + 1
	}
	sheet, problems := theme.ReadCSS(attr.Pos.File, []byte("* { "+source.String()+" }"))
	for _, problem := range problems {
		problem.Pos = attr.Pos
		c.addProblems([]theme.Problem{problem})
	}
	for ruleIndex := range sheet.Rules {
		rule := &sheet.Rules[ruleIndex]
		rule.Pos = attr.Pos
		for declIndex := range rule.Decls {
			decl := &rule.Decls[declIndex]
			decl.Pos = attr.Pos
			if !strings.HasPrefix(decl.Prop, "--") {
				c.error(attr.Pos, "style= may set custom properties only")
				continue
			}
			if element != nil && !elementHasProp(element.spec, decl.Prop) {
				c.error(attr.Pos, "undeclared custom property "+decl.Prop+" on <"+node.tag+">")
			}
		}
	}
	c.sheets = append(c.sheets, sheet)
	c.scopes = append(c.scopes, style.SheetScope{Sheet: sheet, Scope: scope})
	return vars, scope
}

func elementHasProp(spec GoElementSpec, name string) bool {
	for _, prop := range spec.Props {
		if prop.Name == name {
			return true
		}
	}
	return false
}
