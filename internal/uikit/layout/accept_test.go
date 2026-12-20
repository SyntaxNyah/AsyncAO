package layout_test

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"testing/fstest"
	"unicode/utf8"

	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	testFontSize                = 16
	testWindowWidth             = 1280
	testWindowHeight            = 720
	testCharAdvance             = 0.5
	testLineHeight              = 1.25
	testRectTolerance           = 0.01
	testExpectedCases           = 13
	testExpectedSkinCases       = 7
	testExpectedLegacySkinCases = 3
	testTabWindow               = "100x50"
	testTabMarkup               = `<screen name="about"><div class="n">a	b</div><div class="w">a	b</div></screen>`
	testTabCSS                  = `.n { width: 16px; white-space: normal; } .w { width: 16px; white-space: nowrap; }`
	testTabWant                 = `.n lines: a | b
.w lines: a b`
)

type acceptCase struct {
	meta  map[string]string
	files map[string]string
	want  string
}

type acceptNode struct {
	source     *theme.Node
	info       style.NodeInfo
	computed   style.Computed
	vars       style.Vars
	candidates []style.RuleID
	children   []*acceptNode
	box        int32
	hidden     bool
}

type acceptFixture struct {
	tree  layout.Tree
	nodes []*acceptNode
	bySrc map[*theme.Node]*acceptNode
}

func readAcceptCases(t *testing.T) []acceptCase {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join("testdata", "accept"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []acceptCase
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".txt" {
			continue
		}
		data, err := os.ReadFile(filepath.Join("testdata", "accept", entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		cases = append(cases, parseAcceptCase(string(data)))
	}
	return cases
}

func parseAcceptCase(src string) acceptCase {
	c := acceptCase{meta: make(map[string]string), files: make(map[string]string)}
	var section string
	var lines []string
	flush := func() {
		for len(lines) > 0 && lines[len(lines)-1] == "" {
			lines = lines[:len(lines)-1]
		}
		text := strings.Join(lines, "\n")
		switch section {
		case "case":
			for _, line := range lines {
				key, value, ok := strings.Cut(line, ":")
				if ok {
					c.meta[strings.TrimSpace(key)] = strings.TrimSpace(value)
				}
			}
		case "want":
			c.want = text
		default:
			if section != "" {
				c.files[section] = text
			}
		}
		lines = nil
	}
	for _, line := range strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(line, "-- ") && strings.HasSuffix(line, " --") {
			flush()
			section = strings.TrimSuffix(strings.TrimPrefix(line, "-- "), " --")
			continue
		}
		lines = append(lines, line)
	}
	flush()
	return c
}

func TestAcceptLayout(t *testing.T) {
	ran := 0
	for _, c := range readAcceptCases(t) {
		if read := c.meta["read"]; read != "" && read != "theme" {
			continue
		}
		ran++
		t.Run(c.meta["name"], func(t *testing.T) { runAcceptCase(t, c) })
	}
	if ran != testExpectedCases {
		t.Fatalf("ran %d phase 1 layout cases, want %d", ran, testExpectedCases)
	}
}

func TestAcceptSkin(t *testing.T) {
	ran := 0
	for _, c := range readAcceptCases(t) {
		if c.meta["read"] != "skin" {
			continue
		}
		ran++
		t.Run(c.meta["name"], func(t *testing.T) { runAcceptCase(t, c) })
	}
	if ran != testExpectedSkinCases {
		t.Fatalf("ran %d skin cases, want %d", ran, testExpectedSkinCases)
	}
}

func TestAcceptLegacySkin(t *testing.T) {
	ran := 0
	for _, c := range readAcceptCases(t) {
		if c.meta["read"] != "legacyskin" {
			continue
		}
		ran++
		t.Run(c.meta["name"], func(t *testing.T) { runAcceptCase(t, c) })
	}
	if ran != testExpectedLegacySkinCases {
		t.Fatalf("ran %d legacy skin cases, want %d", ran, testExpectedLegacySkinCases)
	}
}

func TestFlexFreezesAtMin(t *testing.T) { runAcceptFile(t, "flex-shrink-freezes-at-min.txt") }

func TestPercentOfAutoHeightIsAuto(t *testing.T) { runAcceptFile(t, "percent-of-auto-height.txt") }

func TestTabsCollapseInNormalAndNowrap(t *testing.T) {
	runAcceptCase(t, acceptCase{
		meta:  map[string]string{"name": "tabs collapse", "window": testTabWindow},
		files: map[string]string{"layout.html": testTabMarkup, "style.css": testTabCSS},
		want:  testTabWant,
	})
}

func runAcceptFile(t *testing.T, name string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "accept", name))
	if err != nil {
		t.Fatal(err)
	}
	runAcceptCase(t, parseAcceptCase(string(data)))
}

func runAcceptCase(t *testing.T, c acceptCase) {
	t.Helper()
	fixture := buildAcceptFixture(t, c)
	sizeKey := "window"
	if c.meta["read"] == "skin" || c.meta["read"] == "legacyskin" {
		sizeKey = "viewport"
	}
	width, height := acceptSize(t, c, sizeKey)
	layout.Layout(&fixture.tree, layout.Rect{W: width, H: height}, testMeasurer{}, nil)
	checkAcceptWant(t, &fixture, c.want)
}

func acceptSize(t *testing.T, c acceptCase, key string) (float32, float32) {
	t.Helper()
	width, height := float32(testWindowWidth), float32(testWindowHeight)
	if size := c.meta[key]; size != "" {
		if _, err := fmt.Sscanf(size, "%fx%f", &width, &height); err != nil {
			t.Fatalf("%s %q: %v", key, size, err)
		}
	}
	return width, height
}

func buildAcceptFixture(t *testing.T, c acceptCase) acceptFixture {
	t.Helper()
	if c.meta["read"] == "skin" || c.meta["read"] == "legacyskin" {
		return buildSkinAcceptFixture(t, c)
	}
	markup, problems := theme.ReadMarkup("layout.html", []byte(c.files["layout.html"]))
	checkNoProblems(t, problems)
	screen := findAcceptScreen(markup)
	if screen == nil {
		t.Fatal("acceptance case has no screen")
	}
	var names []string
	for name := range c.files {
		if filepath.Ext(name) == ".css" {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	sheets := make([]*theme.Sheet, 0, len(names))
	for _, name := range names {
		sheet, problems := theme.ReadCSS(name, []byte(c.files[name]))
		checkNoProblems(t, problems)
		sheets = append(sheets, sheet)
	}
	compiled, problems := style.Compile(sheets, style.Scopes{})
	checkNoProblems(t, problems)
	width, height := acceptSize(t, c, "window")
	fixture := acceptFixture{bySrc: make(map[*theme.Node]*acceptNode)}
	root := fixture.addNode(screen, nil, nil, true, width, height)
	fixture.resolve(root, nil, compiled)
	fixture.buildBox(root, false)
	return fixture
}

func buildSkinAcceptFixture(t *testing.T, c acceptCase) acceptFixture {
	t.Helper()
	files := make(fstest.MapFS, len(c.files))
	for name, data := range c.files {
		files[name] = &fstest.MapFile{Data: []byte(data)}
	}
	var skin *theme.Skin
	var problems []theme.Problem
	if c.meta["read"] == "legacyskin" {
		skin, problems = theme.ReadLegacySkin(files)
	} else {
		skin, problems = theme.ReadSkin(files)
	}
	checkNoProblems(t, problems)
	if skin.Root == nil {
		t.Fatal("skin has no chatbox root")
	}
	setAcceptAttr(skin.Root, "side", c.meta["side"])
	classes := strings.TrimSpace(skinAttributeForTest(skin.Root, "class") + " " + c.meta["classes"])
	if c.meta["showname"] == "" {
		classes = strings.TrimSpace(classes + " no-showname")
	}
	setAcceptAttr(skin.Root, "class", classes)
	fillAcceptText(skin.Root, "showname", c.meta["showname"])
	fillAcceptText(skin.Root, "message", c.meta["message"])
	compiled, problems := style.Compile(skin.Sheets, style.Scopes{})
	checkNoProblems(t, problems)
	width, height := acceptSize(t, c, "viewport")
	fixture := acceptFixture{bySrc: make(map[*theme.Node]*acceptNode)}
	root := fixture.addNode(skin.Root, nil, nil, true, width, height)
	fixture.resolve(root, nil, compiled)
	fixture.buildBox(root, false)
	return fixture
}

func skinAttributeForTest(node *theme.Node, name string) string {
	for _, attr := range node.Attrs {
		if attr.Name == name {
			return attr.Value
		}
	}
	return ""
}

func setAcceptAttr(node *theme.Node, name, value string) {
	if value == "" {
		return
	}
	for index := range node.Attrs {
		if node.Attrs[index].Name == name {
			node.Attrs[index].Value = value
			return
		}
	}
	node.Attrs = append(node.Attrs, theme.Attr{Name: name, Value: value, Pos: node.Pos})
}

func fillAcceptText(root *theme.Node, tag, text string) {
	if root.Tag == tag {
		root.Kids = []*theme.Node{{Text: text, Pos: root.Pos}}
		return
	}
	for _, child := range root.Kids {
		fillAcceptText(child, tag, text)
	}
}

func checkNoProblems(t *testing.T, problems []theme.Problem) {
	t.Helper()
	if len(problems) != 0 {
		t.Fatalf("unexpected problems: %v", problems)
	}
}

func findAcceptScreen(node *theme.Node) *theme.Node {
	if node.Tag == "screen" {
		return node
	}
	for _, kid := range node.Kids {
		if found := findAcceptScreen(kid); found != nil {
			return found
		}
	}
	return nil
}

func (f *acceptFixture) addNode(source *theme.Node, parent *acceptNode, previous *acceptNode, root bool, width, height float32) *acceptNode {
	n := &acceptNode{source: source, box: -1}
	n.info = style.NodeInfo{
		Tag: source.Tag, Attrs: source.Attrs, Parent: parentInfo(parent), Prev: parentInfo(previous),
		Root: root, WindowWidth: width, WindowHeight: height, RootFontSize: testRootFontSize,
	}
	for _, attr := range source.Attrs {
		switch attr.Name {
		case "id":
			n.info.ID = attr.Value
		case "class":
			n.info.Classes = strings.Fields(attr.Value)
		}
	}
	f.nodes = append(f.nodes, n)
	f.bySrc[source] = n
	var prev *acceptNode
	for _, kid := range source.Kids {
		if kid.Tag == "" {
			continue
		}
		child := f.addNode(kid, n, prev, false, width, height)
		if prev != nil {
			prev.info.Next = &child.info
		}
		prev = child
		n.children = append(n.children, child)
	}
	return n
}

func parentInfo(n *acceptNode) *style.NodeInfo {
	if n == nil {
		return nil
	}
	return &n.info
}

const testRootFontSize = testFontSize

func (f *acceptFixture) resolve(n *acceptNode, parent *acceptNode, sheet *style.Sheet) {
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

func (f *acceptFixture) buildBox(n *acceptNode, parentHidden bool) int32 {
	index := int32(len(f.tree.Boxes))
	n.hidden = parentHidden || n.computed.Display == style.DisplayNone
	n.box = index
	f.tree.Boxes = append(f.tree.Boxes, layout.Box{Style: &n.computed})
	if acceptParagraph(n.source) {
		text, spans := f.flattenParagraph(n)
		f.tree.Boxes[index].Text = text
		f.tree.Boxes[index].Spans = spans
		return index
	}
	for _, child := range n.children {
		kid := f.buildBox(child, n.hidden)
		f.tree.Boxes[index].Kids = append(f.tree.Boxes[index].Kids, kid)
	}
	return index
}

func acceptParagraph(n *theme.Node) bool {
	for _, kid := range n.Kids {
		if kid.Tag != "" && kid.Tag != "span" {
			return false
		}
		if kid.Tag == "span" && !acceptParagraph(kid) {
			return false
		}
	}
	return true
}

func (f *acceptFixture) flattenParagraph(root *acceptNode) (string, []layout.TextSpan) {
	var text strings.Builder
	var spans []layout.TextSpan
	appendText := func(value string, owner *acceptNode) {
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
	var walk func(*theme.Node, *acceptNode)
	walk = func(source *theme.Node, owner *acceptNode) {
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

func checkAcceptWant(t *testing.T, f *acceptFixture, want string) {
	t.Helper()
	for _, line := range strings.Split(want, "\n") {
		if line == "" {
			continue
		}
		if selector, expected, ok := strings.Cut(line, " lines: "); ok {
			n := f.matchOne(t, selector)
			box := f.boxForWant(t, n, selector)
			wantLines := strings.Split(expected, " | ")
			if len(box.Lines) != len(wantLines) {
				t.Fatalf("%s has %d lines, want %d", selector, len(box.Lines), len(wantLines))
			}
			for index, wantLine := range wantLines {
				got := box.Lines[index].Text
				if box.Lines[index].Ellipsis {
					got += "…"
				}
				if got != wantLine {
					t.Errorf("%s line %d = %q, want %q", selector, index, got, wantLine)
				}
			}
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[1] == "absent" {
			n := f.matchOptional(t, fields[0])
			if n != nil && n.box >= 0 && !n.hidden {
				t.Errorf("%s was laid out, want absent", fields[0])
			}
			continue
		}
		if len(fields) != 3 {
			t.Fatalf("bad want line %q", line)
		}
		n := f.matchOne(t, fields[0])
		box := f.boxForWant(t, n, fields[0])
		var x, y, w, h float32
		if _, err := fmt.Sscanf(fields[1], "%f,%f", &x, &y); err != nil {
			t.Fatal(err)
		}
		if _, err := fmt.Sscanf(fields[2], "%fx%f", &w, &h); err != nil {
			t.Fatal(err)
		}
		wantRect := layout.Rect{X: x, Y: y, W: w, H: h}
		if !nearRect(box.Out, wantRect) {
			t.Errorf("%s rect = %+v, want %+v", fields[0], box.Out, wantRect)
		}
	}
}

func (f *acceptFixture) boxForWant(t *testing.T, n *acceptNode, selector string) *layout.Box {
	t.Helper()
	if n.box < 0 || n.hidden {
		t.Fatalf("%s is absent", selector)
	}
	return &f.tree.Boxes[n.box]
}

func (f *acceptFixture) matchOne(t *testing.T, selector string) *acceptNode {
	t.Helper()
	match := f.matchOptional(t, selector)
	if match == nil {
		t.Fatalf("selector %q matches no element", selector)
	}
	return match
}

func (f *acceptFixture) matchOptional(t *testing.T, selector string) *acceptNode {
	t.Helper()
	parsed, problems := theme.ReadCSS("want.css", []byte(selector+" { width: 1px; }"))
	checkNoProblems(t, problems)
	compiled, problems := style.Compile([]*theme.Sheet{parsed}, style.Scopes{})
	checkNoProblems(t, problems)
	var match *acceptNode
	for _, n := range f.nodes {
		if len(compiled.Candidates(n.info, nil)) == 0 {
			continue
		}
		if match != nil {
			t.Fatalf("selector %q matches more than one element", selector)
		}
		match = n
	}
	return match
}

func nearRect(a, b layout.Rect) bool {
	return near(a.X, b.X) && near(a.Y, b.Y) && near(a.W, b.W) && near(a.H, b.H)
}

func near(a, b float32) bool {
	difference := a - b
	if difference < 0 {
		difference = -difference
	}
	return difference <= testRectTolerance
}

type testMeasurer struct{}

func (testMeasurer) Measure(font style.FontKey, text string, _ float32) (float32, float32) {
	return testTextWidth(font, text), testMeasurer{}.LineHeight(font)
}

func (testMeasurer) MinContent(font style.FontKey, text string) float32 {
	widest := float32(0)
	for _, word := range strings.Fields(text) {
		widest = max(widest, testTextWidth(font, word))
	}
	return widest
}

func (testMeasurer) LineHeight(font style.FontKey) float32 { return font.Size * testLineHeight }

func testTextWidth(font style.FontKey, text string) float32 {
	count := 0
	for len(text) > 0 {
		_, size := utf8.DecodeRuneInString(text)
		count++
		text = text[size:]
	}
	return float32(count) * testCharAdvance * font.Size
}
