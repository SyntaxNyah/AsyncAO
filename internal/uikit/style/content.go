package style

import (
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/theme"
)

func (c *valueCompiler) compileAttr(open theme.Token, inside []theme.Token) (int32, bool) {
	if len(inside) != 1 || inside[0].Kind != theme.TokenIdent {
		c.notice(open.Pos, "attr() supports one attribute name")
		return c.newExpr(exprNode{kind: exprLiteral, value: Value{Kind: ValueInvalid}, pos: open.Pos}), true
	}
	return c.newExpr(exprNode{kind: exprLiteral, value: Value{Kind: ValueAttr, Text: inside[0].Text}, pos: open.Pos}), true
}

func (c *valueCompiler) compileContent(tokens []theme.Token) (int32, bool) {
	for index := 0; index < len(tokens); {
		tok := tokens[index]
		end := index + 1
		valid := tok.Kind == theme.TokenString
		if tok.Kind == theme.TokenIdent {
			valid = strings.EqualFold(tok.Text, "none") || strings.EqualFold(tok.Text, "normal")
		}
		if tok.Kind == theme.TokenFunction {
			end = functionEnd(tokens, index)
			name := strings.ToLower(strings.TrimSuffix(tok.Text, "("))
			valid = name == "attr" || name == "counter" || name == "counters"
		}
		if !valid {
			c.notice(tok.Pos, "unsupported content value "+tok.Text)
			return c.newExpr(exprNode{kind: exprLiteral, value: Value{Kind: ValueInvalid}, pos: tok.Pos}), true
		}
		index = end
	}
	return c.compile(tokens)
}

func applyContent(values []Value, out *Computed) {
	for _, value := range values {
		if value.Kind != ValueString && value.Kind != ValueAttr && value.Kind != ValueKeyword {
			return
		}
	}
	out.Content = out.Content[:0]
	out.contentSet = false
	if len(values) == 1 && values[0].Kind == ValueKeyword {
		return
	}
	for _, value := range values {
		switch value.Kind {
		case ValueString:
			out.Content = append(out.Content, ContentItem{Text: value.Text})
		case ValueAttr:
			out.Content = append(out.Content, ContentItem{Attr: value.Text, IsAttr: true})
		default:
			return
		}
	}
	out.contentSet = true
}
