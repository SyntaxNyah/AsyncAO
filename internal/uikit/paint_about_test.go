package uikit

import (
	"strings"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

type aboutPaintNode struct {
	source     *theme.Node
	info       style.NodeInfo
	computed   style.Computed
	vars       style.Vars
	candidates []style.RuleID
	children   []*aboutPaintNode
	box        int32
}

type aboutPaintFixture struct {
	tree  layout.Tree
	nodes []PaintNode
	bySrc map[*theme.Node]*aboutPaintNode
	pkg   *theme.Package
}

func buildAboutPaintFixture(t *testing.T) *aboutPaintFixture {
	t.Helper()
	pkg, err := theme.LoadDefaultPackage()
	if err != nil {
		t.Fatalf("load default theme: %v", err)
	}
	screen := findAboutPaintScreen(pkg.Layout)
	if screen == nil {
		t.Fatal("default theme has no About screen")
	}
	screen = expandAboutPaintModules(screen, pkg)
	sheet, problems := style.Compile(pkg.Sheets, style.Scopes{})
	if len(problems) != 0 {
		t.Fatalf("compile default theme: %v", problems)
	}
	fixture := &aboutPaintFixture{bySrc: make(map[*theme.Node]*aboutPaintNode), pkg: pkg}
	root := fixture.addNode(screen, nil, nil, true)
	fixture.resolve(root, nil, sheet)
	fixture.buildBox(root)
	layout.Layout(&fixture.tree, layout.Rect{W: harnessW, H: harnessH}, paintMeasurer{}, nil)
	return fixture
}

func findAboutPaintScreen(node *theme.Node) *theme.Node {
	if node.Tag == "screen" && aboutPaintAttr(node, "name") == "about" {
		return node
	}
	for _, kid := range node.Kids {
		if found := findAboutPaintScreen(kid); found != nil {
			return found
		}
	}
	return nil
}

func expandAboutPaintModules(node *theme.Node, pkg *theme.Package) *theme.Node {
	clone := *node
	clone.Kids = nil
	for _, kid := range node.Kids {
		if kid.Tag == "module" {
			module := pkg.Modules[aboutPaintAttr(kid, "src")]
			if module == nil {
				continue
			}
			for _, moduleKid := range module.Kids {
				clone.Kids = append(clone.Kids, expandAboutPaintModules(moduleKid, pkg))
			}
			continue
		}
		clone.Kids = append(clone.Kids, expandAboutPaintModules(kid, pkg))
	}
	return &clone
}

func aboutPaintAttr(node *theme.Node, name string) string {
	for _, attr := range node.Attrs {
		if attr.Name == name {
			return attr.Value
		}
	}
	return ""
}

func (f *aboutPaintFixture) addNode(source *theme.Node, parent, previous *aboutPaintNode, root bool) *aboutPaintNode {
	n := &aboutPaintNode{source: source, box: -1}
	n.info = style.NodeInfo{
		Tag: source.Tag, Attrs: source.Attrs, Parent: aboutPaintParent(parent), Prev: aboutPaintParent(previous),
		Root: root, WindowWidth: harnessW, WindowHeight: harnessH, RootFontSize: paintTestFontSize,
	}
	for _, attr := range source.Attrs {
		switch attr.Name {
		case "id":
			n.info.ID = attr.Value
		case "class":
			n.info.Classes = strings.Fields(attr.Value)
		}
	}
	f.bySrc[source] = n
	var prev *aboutPaintNode
	for _, kid := range source.Kids {
		if kid.Tag == "" {
			continue
		}
		child := f.addNode(kid, n, prev, false)
		if prev != nil {
			prev.info.Next = &child.info
		}
		prev = child
		n.children = append(n.children, child)
	}
	return n
}

func aboutPaintParent(n *aboutPaintNode) *style.NodeInfo {
	if n == nil {
		return nil
	}
	return &n.info
}

func (f *aboutPaintFixture) resolve(n, parent *aboutPaintNode, sheet *style.Sheet) {
	var parentComputed *style.Computed
	if parent != nil {
		parentComputed = &parent.computed
		n.vars.Parent = &parent.vars
	}
	n.candidates = sheet.Candidates(n.info, n.candidates[:0])
	sheet.Resolve(n.candidates, n.info, n.info.State, parentComputed, &n.vars, &n.computed)
	for _, child := range n.children {
		f.resolve(child, n, sheet)
	}
}

func (f *aboutPaintFixture) buildBox(n *aboutPaintNode) int32 {
	index := int32(len(f.tree.Boxes))
	n.box = index
	f.tree.Boxes = append(f.tree.Boxes, layout.Box{Style: &n.computed})
	f.nodes = append(f.nodes, PaintNode{})
	switch n.source.Tag {
	case "img":
		f.nodes[index].Image = ThemeImageKey(f.pkg.Name, aboutPaintAttr(n.source, "src"))
	case "mascot":
		f.nodes[index].Element = paintAboutElement
	}
	if aboutPaintParagraph(n.source) {
		text, spans := f.flattenParagraph(n)
		f.tree.Boxes[index].Text = text
		f.tree.Boxes[index].Spans = spans
		return index
	}
	for _, child := range n.children {
		kid := f.buildBox(child)
		f.tree.Boxes[index].Kids = append(f.tree.Boxes[index].Kids, kid)
	}
	return index
}

func paintAboutElement(*Ctx, sdl.Rect) {}

func aboutPaintParagraph(node *theme.Node) bool {
	for _, kid := range node.Kids {
		if kid.Tag != "" && kid.Tag != "span" {
			return false
		}
		if kid.Tag == "span" && !aboutPaintParagraph(kid) {
			return false
		}
	}
	return true
}

func (f *aboutPaintFixture) flattenParagraph(root *aboutPaintNode) (string, []layout.TextSpan) {
	var text strings.Builder
	var spans []layout.TextSpan
	appendText := func(value string, owner *aboutPaintNode) {
		if value == "" {
			return
		}
		start := int32(text.Len())
		text.WriteString(value)
		end := int32(text.Len())
		if len(spans) > 0 && spans[len(spans)-1].End == start && spans[len(spans)-1].Style == &owner.computed {
			spans[len(spans)-1].End = end
			return
		}
		spans = append(spans, layout.TextSpan{Start: start, End: end, Style: &owner.computed})
	}
	var walk func(*theme.Node, *aboutPaintNode)
	walk = func(source *theme.Node, owner *aboutPaintNode) {
		for _, kid := range source.Kids {
			if kid.Tag == "" {
				appendText(kid.Text, owner)
				continue
			}
			walk(kid, f.bySrc[kid])
		}
	}
	walk(root.source, root)
	return text.String(), spans
}
