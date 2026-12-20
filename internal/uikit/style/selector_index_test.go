package style_test

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

func TestSelectorIndexPreservesCompoundMatches(t *testing.T) {
	sheet := mustCompile(t, `div.list span.child { color: red; }`)
	parent := style.NodeInfo{Tag: "DIV", Classes: []string{"list"}}
	child := style.NodeInfo{Tag: "span", Classes: []string{"child"}, Parent: &parent}
	var vars style.Vars
	if got := resolveTestNode(sheet, child, nil, &vars).Color; got != (style.Color{R: 0xff, A: 0xff}) {
		t.Fatalf("index hid a matching ancestor: %+v", got)
	}
	parent.Classes = []string{"other"}
	vars = style.Vars{}
	if got := resolveTestNode(sheet, child, nil, &vars).Color; got != (style.Color{A: 0xff}) {
		t.Fatalf("index kept a non-matching ancestor: %+v", got)
	}
}
