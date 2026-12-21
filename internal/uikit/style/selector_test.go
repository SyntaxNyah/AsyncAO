package style_test

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	testMediaWidth    = 540
	testMediaHeight   = 700
	testWideWidth     = 650
	testTemplateScope = 7
)

func TestStateAndStructuralPseudoClasses(t *testing.T) {
	sheet := mustCompile(t, `
button { color: #000; }
button:hover { color: #f00; }
button:active { color: #0f0; }
.list span { color: #00f; }
.list span:first-child { color: #ff0; }
.list span:last-child { color: #0ff; }
`)
	button := style.NodeInfo{Tag: "button", ID: "b", State: style.StateHover | style.StateActive}
	var buttonVars style.Vars
	if got := resolveTestNode(sheet, button, nil, &buttonVars).Color; got != (style.Color{G: 0xff, A: 0xff}) {
		t.Errorf("active button colour = %+v", got)
	}
	parent := style.NodeInfo{Tag: "div", Classes: []string{"list"}}
	first := style.NodeInfo{Tag: "span", ID: "s1", Parent: &parent}
	middle := style.NodeInfo{Tag: "span", ID: "s2", Parent: &parent}
	last := style.NodeInfo{Tag: "span", ID: "s3", Parent: &parent}
	first.Next, middle.Prev, middle.Next, last.Prev = &middle, &first, &last, &middle
	tests := []struct {
		node style.NodeInfo
		want style.Color
	}{
		{first, style.Color{R: 0xff, G: 0xff, A: 0xff}},
		{middle, style.Color{B: 0xff, A: 0xff}},
		{last, style.Color{G: 0xff, B: 0xff, A: 0xff}},
	}
	for _, test := range tests {
		var vars style.Vars
		if got := resolveTestNode(sheet, test.node, nil, &vars).Color; got != test.want {
			t.Errorf("%s colour = %+v, want %+v", test.node.ID, got, test.want)
		}
	}
}

func TestDynamicClassBinding(t *testing.T) {
	sheet := mustCompile(t, `.taken { color: red; }`)
	attrs := []theme.Attr{{Name: "class.taken", Value: "false"}}
	node := style.NodeInfo{Tag: "div", Attrs: attrs}
	var vars style.Vars
	if got := resolveTestNode(sheet, node, nil, &vars).Color; got != (style.Color{A: 0xff}) {
		t.Fatalf("false class binding matched: %+v", got)
	}
	attrs[0].Value = "true"
	node.Attrs = attrs
	if got := resolveTestNode(sheet, node, nil, &vars).Color; got != (style.Color{R: 0xff, A: 0xff}) {
		t.Fatalf("true class binding did not match: %+v", got)
	}
}

func TestDynamicClassBindingOnAncestor(t *testing.T) {
	sheet := mustCompile(t, `.roster { display: grid; } .list-view .roster { display: flex; }`)
	parent := style.NodeInfo{Tag: "div", Attrs: []theme.Attr{{Name: "class.list-view", Value: "false"}}}
	root := style.NodeInfo{Tag: "screen"}
	parent.Parent = &root
	node := style.NodeInfo{Tag: "div", Classes: []string{"roster"}, Parent: &parent}
	var vars style.Vars
	if got := resolveTestNode(sheet, node, nil, &vars).Display; got != style.DisplayGrid {
		t.Fatalf("false ancestor class binding matched: display %v", got)
	}
	parent.Attrs[0].Value = "true"
	if got := resolveTestNode(sheet, node, nil, &vars).Display; got != style.DisplayFlex {
		t.Fatalf("true ancestor class binding did not match: display %v", got)
	}
}

func TestTagCaseFoldWithSelectorIndex(t *testing.T) {
	asciiRule := mustCompile(t, `k { color: red; }`)
	nonASCIIRule := mustCompile(t, `K { color: blue; }`)
	var asciiVars, nonASCIIVars style.Vars
	if got := resolveTestNode(asciiRule, style.NodeInfo{Tag: "K"}, nil, &asciiVars).Color; got != (style.Color{R: 0xff, A: 0xff}) {
		t.Errorf("ASCII rule did not match non-ASCII fold: %+v", got)
	}
	if got := resolveTestNode(nonASCIIRule, style.NodeInfo{Tag: "k"}, nil, &nonASCIIVars).Color; got != (style.Color{B: 0xff, A: 0xff}) {
		t.Errorf("non-ASCII rule did not match ASCII fold: %+v", got)
	}
}

func TestServerAndAreaSelectors(t *testing.T) {
	sheet := mustCompile(t, `.side { color: #000; }
screen[server="Night Court RP"][area="3"] .side { color: #f00; }
screen[area="4"] .side { color: #0f0; }`)
	screen := style.NodeInfo{Tag: "screen", Attrs: []theme.Attr{{Name: "server", Value: "Night Court RP"}, {Name: "area", Value: "3"}}}
	node := style.NodeInfo{Tag: "div", Classes: []string{"side"}, Parent: &screen}
	var vars style.Vars
	if got := resolveTestNode(sheet, node, nil, &vars).Color; got != (style.Color{R: 0xff, A: 0xff}) {
		t.Fatalf("server/area colour = %+v", got)
	}
	screen.Attrs[1].Value = "4"
	if got := resolveTestNode(sheet, node, nil, &vars).Color; got != (style.Color{G: 0xff, A: 0xff}) {
		t.Fatalf("changed area colour = %+v", got)
	}
}

func TestChildCombinator(t *testing.T) {
	sheet := mustCompile(t, `.list > span { color: red; }`)
	list := style.NodeInfo{Tag: "div", Classes: []string{"list"}}
	wrapper := style.NodeInfo{Tag: "div", Parent: &list}
	direct := style.NodeInfo{Tag: "span", Parent: &list}
	nested := style.NodeInfo{Tag: "span", Parent: &wrapper}
	var directVars, nestedVars style.Vars
	if got := resolveTestNode(sheet, direct, nil, &directVars).Color; got != (style.Color{R: 0xff, A: 0xff}) {
		t.Errorf("direct child did not match: %+v", got)
	}
	if got := resolveTestNode(sheet, nested, nil, &nestedVars).Color; got != (style.Color{A: 0xff}) {
		t.Errorf("nested child matched >: %+v", got)
	}
}

func TestTemplateScopedSheet(t *testing.T) {
	base, baseProblems := readTestSheet(t, "base.css", `.title { color: #00ff00; }`)
	scoped, scopedProblems := readTestSheet(t, "panel.html", `.title { color: #ff0000; }`)
	if len(baseProblems) != 0 || len(scopedProblems) != 0 {
		t.Fatalf("ReadCSS problems: %v %v", baseProblems, scopedProblems)
	}
	sheet, problems := style.Compile([]*theme.Sheet{base, scoped}, style.Scopes{Sheets: []style.SheetScope{{Sheet: scoped, Scope: testTemplateScope}}})
	if len(problems) != 0 {
		t.Fatalf("Compile problems: %v", problems)
	}
	inside := style.NodeInfo{Tag: "span", Classes: []string{"title"}, Scope: testTemplateScope}
	outside := style.NodeInfo{Tag: "span", Classes: []string{"title"}, Parent: &inside}
	var insideVars, outsideVars style.Vars
	if got := resolveTestNode(sheet, inside, nil, &insideVars).Color; got != (style.Color{R: 0xff, A: 0xff}) {
		t.Errorf("template instance colour = %+v", got)
	}
	if got := resolveTestNode(sheet, outside, nil, &outsideVars).Color; got != (style.Color{G: 0xff, A: 0xff}) {
		t.Errorf("slotted content colour = %+v, want module green", got)
	}
}

func TestMediaQueries(t *testing.T) {
	sheet := mustCompile(t, `@media (max-width: 560px) { .a { display: none; } }
@media (min-width: 600px) { .b { display: none; } }`)
	nodeA := style.NodeInfo{Tag: "div", Classes: []string{"a"}, WindowWidth: testMediaWidth, WindowHeight: testMediaHeight}
	nodeB := style.NodeInfo{Tag: "div", Classes: []string{"b"}, WindowWidth: testMediaWidth, WindowHeight: testMediaHeight}
	var varsA, varsB style.Vars
	if got := resolveTestNode(sheet, nodeA, nil, &varsA).Display; got != style.DisplayNone {
		t.Errorf("max-width display = %v", got)
	}
	if got := resolveTestNode(sheet, nodeB, nil, &varsB).Display; got != style.DisplayBlock {
		t.Errorf("min-width display = %v", got)
	}
	nodeA.WindowWidth, nodeB.WindowWidth = testWideWidth, testWideWidth
	if got := resolveTestNode(sheet, nodeA, nil, &varsA).Display; got != style.DisplayBlock {
		t.Errorf("resized max-width display = %v", got)
	}
	if got := resolveTestNode(sheet, nodeB, nil, &varsB).Display; got != style.DisplayNone {
		t.Errorf("resized min-width display = %v", got)
	}
}
