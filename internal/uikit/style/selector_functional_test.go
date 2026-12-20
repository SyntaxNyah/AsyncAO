package style_test

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const functionalTestRuns = 100

type selectorFixture struct {
	root   style.NodeInfo
	first  style.NodeInfo
	second style.NodeInfo
	third  style.NodeInfo
}

func newSelectorFixture() *selectorFixture {
	f := &selectorFixture{
		root:   style.NodeInfo{Tag: "div", ID: "root"},
		first:  style.NodeInfo{Tag: "span", ID: "first", Classes: []string{"item"}, Attrs: []theme.Attr{{Name: "data-x", Value: "Hello world-test"}, {Name: "lang", Value: "en-US"}}},
		second: style.NodeInfo{Tag: "span", ID: "second", Classes: []string{"item", "skip"}},
		third:  style.NodeInfo{Tag: "div", ID: "third", Classes: []string{"item"}},
	}
	f.root.FirstChild = &f.first
	f.first.Parent, f.first.Next = &f.root, &f.second
	f.second.Parent, f.second.Prev, f.second.Next = &f.root, &f.first, &f.third
	f.third.Parent, f.third.Prev = &f.root, &f.second
	return f
}

func resolveSelectorNode(sheet *style.Sheet, node style.NodeInfo) style.Computed {
	var vars style.Vars
	var computed style.Computed
	sheet.Resolve(sheet.Candidates(node, nil), node, node.State, nil, &vars, &computed)
	return computed
}

func TestFunctionalSelectors(t *testing.T) {
	f := newSelectorFixture()
	tests := []struct {
		css  string
		node *style.NodeInfo
		want bool
	}{
		{`span:not(.skip) { color: red; }`, &f.first, true},
		{`span:not(.skip) { color: red; }`, &f.second, false},
		{`span:is(.skip, #first) { color: red; }`, &f.first, true},
		{`span:is(.skip, #first) { color: red; }`, &f.second, true},
		{`#root:has(> .skip) { color: red; }`, &f.root, true},
		{`#root:has(> #third) { color: red; }`, &f.root, true},
		{`#first:has(+ .skip) { color: red; }`, &f.first, true},
		{`#first:has(~ #third) { color: red; }`, &f.first, true},
		{`#third:has(+ .skip) { color: red; }`, &f.third, false},
		{`span:nth-child(2) { color: red; }`, &f.second, true},
		{`span:nth-last-child(2) { color: red; }`, &f.second, true},
		{`span:nth-of-type(2) { color: red; }`, &f.second, true},
		{`span:nth-last-of-type(1) { color: red; }`, &f.second, true},
		{`span:nth-child(2n+1) { color: red; }`, &f.first, true},
		{`span:nth-child(2n+1) { color: red; }`, &f.second, false},
		{`span:nth-child(odd) { color: red; }`, &f.first, true},
		{`span:nth-child(even) { color: red; }`, &f.second, true},
		{`span:nth-child(1 of .skip) { color: red; }`, &f.second, true},
		{`span:nth-child(1 of .skip) { color: red; }`, &f.first, false},
		{`span:only-child { color: red; }`, &f.first, false},
		{`div:first-of-type { color: red; }`, &f.third, true},
		{`span:last-of-type { color: red; }`, &f.second, true},
		{`div:only-of-type { color: red; }`, &f.third, true},
		{`#third:empty { color: red; }`, &f.third, true},
		{`#root:empty { color: red; }`, &f.root, false},
	}
	for _, test := range tests {
		sheet := mustCompile(t, test.css)
		got := resolveSelectorNode(sheet, *test.node).Color.R != 0
		if got != test.want {
			t.Errorf("%s on %s matched %v, want %v", test.css, test.node.ID, got, test.want)
		}
	}
	f.first.HasText = true
	sheet := mustCompile(t, `#first:empty { color: red; }`)
	if got := resolveSelectorNode(sheet, f.first).Color.R; got != 0 {
		t.Fatalf(":empty matched a node with text: %+v", got)
	}
}

func TestAttributeSelectorOperatorsAndFlags(t *testing.T) {
	f := newSelectorFixture()
	tests := []struct {
		selector string
		want     bool
	}{
		{`[data-x="Hello world-test"]`, true},
		{`[data-x~="world-test"]`, true},
		{`[data-x~="world"]`, false},
		{`[data-x~="Hello"]`, true},
		{`[lang|="en"]`, true},
		{`[data-x|="Hello"]`, false},
		{`[data-x^="Hello"]`, true},
		{`[data-x$="-test"]`, true},
		{`[data-x*="world"]`, true},
		{`[data-x^="hello" i]`, true},
		{`[data-x^="hello" s]`, false},
		{`[data-x*="WORLD" i]`, true},
		{`[data-x^=""]`, false},
	}
	for _, test := range tests {
		sheet := mustCompile(t, `span`+test.selector+` { color: red; }`)
		got := resolveSelectorNode(sheet, f.first).Color.R != 0
		if got != test.want {
			t.Errorf("%s matched %v, want %v", test.selector, got, test.want)
		}
	}
}

func TestFunctionalSelectorSpecificity(t *testing.T) {
	f := newSelectorFixture()
	where := mustCompile(t, `:where(#root) { color: red; } div { color: blue; }`)
	if got := resolveSelectorNode(where, f.root).Color; got != (style.Color{B: 0xff, A: 0xff}) {
		t.Fatalf(":where specificity = %+v, want tag rule blue", got)
	}
	root := f.root
	root.Classes = []string{"item"}
	is := mustCompile(t, `.item { color: blue; } :is(.item, #root) { color: red; }`)
	if got := resolveSelectorNode(is, root).Color; got != (style.Color{R: 0xff, A: 0xff}) {
		t.Fatalf(":is did not use its most specific argument: %+v", got)
	}
	nth := mustCompile(t, `#root.item.extra { color: blue; } :nth-child(1 of #root, .item) { color: red; }`)
	rootOnly := style.NodeInfo{Tag: "div", ID: "root", Classes: []string{"item", "extra"}}
	if got := resolveSelectorNode(nth, rootOnly).Color; got != (style.Color{B: 0xff, A: 0xff}) {
		t.Fatalf("nth-child of S specificity = %+v, want more specific base rule blue", got)
	}
}

func TestHasUsesCurrentDescendantStateWithoutAllocations(t *testing.T) {
	f := newSelectorFixture()
	sheet := mustCompile(t, `#root:has(.skip:hover) { color: red; }`)
	if !sheet.HasRelativeSelectors() || !sheet.HasAncestorStateSelectors() {
		t.Fatal("relative dynamic selector did not register for invalidation")
	}
	candidates := sheet.Candidates(f.root, nil)
	var vars style.Vars
	var computed style.Computed
	resolve := func() {
		sheet.Resolve(candidates, f.root, 0, nil, &vars, &computed)
	}
	resolve()
	if computed.Color.R != 0 {
		t.Fatal(":has matched before descendant hover")
	}
	f.second.State = style.StateHover
	resolve()
	if computed.Color.R != 0xff {
		t.Fatalf(":has did not match descendant hover: %+v", computed.Color)
	}
	if allocs := testing.AllocsPerRun(functionalTestRuns, resolve); allocs != 0 {
		t.Fatalf("warm relative resolve allocated %v times", allocs)
	}
}
