package style_test

import (
	"strings"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	testRootFontSize = 16
	testWindowWidth  = 1280
	testWindowHeight = 720
	testAllocRuns    = 1000
)

func readTestSheet(t *testing.T, file, source string) (*theme.Sheet, []theme.Problem) {
	t.Helper()
	sheet, problems := theme.ReadCSS(file, []byte(source))
	return sheet, problems
}

func compileTestSheets(t *testing.T, sources ...string) (*style.Sheet, []*theme.Sheet, []theme.Problem) {
	t.Helper()
	sheets := make([]*theme.Sheet, len(sources))
	var problems []theme.Problem
	for index, source := range sources {
		sheet, readProblems := readTestSheet(t, "test.css", source)
		sheets[index] = sheet
		problems = append(problems, readProblems...)
	}
	compiled, compileProblems := style.Compile(sheets, style.Scopes{})
	problems = append(problems, compileProblems...)
	return compiled, sheets, problems
}

func mustCompile(t *testing.T, sources ...string) *style.Sheet {
	t.Helper()
	compiled, _, problems := compileTestSheets(t, sources...)
	if len(problems) != 0 {
		t.Fatalf("Compile() problems: %v", problems)
	}
	return compiled
}

func resolveTestNode(sheet *style.Sheet, node style.NodeInfo, parent *style.Computed, vars *style.Vars) style.Computed {
	candidates := sheet.Candidates(node, nil)
	var out style.Computed
	sheet.Resolve(candidates, node, node.State, parent, vars, &out)
	return out
}

func TestCascadeSpecificityThenSheetAndSourceOrder(t *testing.T) {
	sheet := mustCompile(t, `
div { color: red; }
.a { color: green; }
.a.b { color: blue; }
#x { color: #123456; }
.c { color: #000; }
span { color: #fff; }
.k { color: red; }
`, `.a.b { color: yellow; } .k { color: green; }`)
	tests := []struct {
		name string
		node style.NodeInfo
		want style.Color
	}{
		{"id beats classes", style.NodeInfo{Tag: "div", ID: "x", Classes: []string{"a", "b"}}, style.Color{R: 0x12, G: 0x34, B: 0x56, A: 0xff}},
		{"class beats later tag", style.NodeInfo{Tag: "span", Classes: []string{"c"}}, style.Color{A: 0xff}},
		{"later sheet wins at equal specificity", style.NodeInfo{Tag: "div", Classes: []string{"k"}}, style.Color{G: 0x80, A: 0xff}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var vars style.Vars
			got := resolveTestNode(sheet, test.node, nil, &vars)
			if got.Color != test.want {
				t.Fatalf("color = %+v, want %+v", got.Color, test.want)
			}
		})
	}
}

func TestCascadeInheritanceAndEm(t *testing.T) {
	sheet := mustCompile(t, `.parent { color: #111111; font-size: 20px; width: 50px; } .child { padding-left: 2em; }`)
	parentNode := style.NodeInfo{Tag: "div", Classes: []string{"parent"}}
	var parentVars style.Vars
	parent := resolveTestNode(sheet, parentNode, nil, &parentVars)
	childNode := style.NodeInfo{Tag: "span", Classes: []string{"child"}, Parent: &parentNode}
	childVars := style.Vars{Parent: &parentVars}
	child := resolveTestNode(sheet, childNode, &parent, &childVars)
	if child.Color != (style.Color{R: 0x11, G: 0x11, B: 0x11, A: 0xff}) {
		t.Errorf("inherited color = %+v", child.Color)
	}
	if child.Font.Size != testFontSize {
		t.Errorf("inherited font size = %v, want %v", child.Font.Size, testFontSize)
	}
	if child.Width.Unit != style.Auto {
		t.Errorf("box width was inherited: %+v", child.Width)
	}
	if got := child.Padding[testLeftSide]; got.Unit != style.Px || got.Value != testEmPadding {
		t.Errorf("padding-left = %+v, want %vpx", got, testEmPadding)
	}
}

func TestVarCycleIsAnError(t *testing.T) {
	_, _, problems := compileTestSheets(t, `:root { --a: var(--b); --b: var(--a); } .a { color: var(--a); }`)
	if len(problems) == 0 || !strings.Contains(problems[len(problems)-1].Msg, "cycle") {
		t.Fatalf("Compile() problems = %v, want a variable cycle", problems)
	}
}

func TestVarCycleInsideRepeatIsAnError(t *testing.T) {
	_, _, problems := compileTestSheets(t, `:root {
		--a: repeat(auto-fill, minmax(var(--b), 1fr));
		--b: var(--a);
	}`)
	if len(problems) == 0 || !strings.Contains(problems[len(problems)-1].Msg, "cycle") {
		t.Fatalf("Compile() problems = %v, want a variable cycle inside repeat()", problems)
	}
}

func TestUserCSSOverridesThemeVariable(t *testing.T) {
	sheet := mustCompile(t,
		`:root { --accent: #ff0000; }`,
		`.a { color: var(--accent); background: var(--missing, #00ff00); } .b { color: var(--side, var(--accent)); }`,
		`:root { --accent: #0000ff; }`,
	)
	rootNode := style.NodeInfo{Tag: "html", Root: true, RootFontSize: testRootFontSize}
	var rootVars style.Vars
	root := resolveTestNode(sheet, rootNode, nil, &rootVars)
	for _, class := range []string{"a", "b"} {
		node := style.NodeInfo{Tag: "div", Classes: []string{class}, Parent: &rootNode}
		vars := style.Vars{Parent: &rootVars}
		got := resolveTestNode(sheet, node, &root, &vars)
		if got.Color != (style.Color{B: 0xff, A: 0xff}) {
			t.Errorf(".%s color = %+v, want user.css blue", class, got.Color)
		}
		if class == "a" && got.Background.Color != (style.Color{G: 0xff, A: 0xff}) {
			t.Errorf("fallback background = %+v, want green", got.Background.Color)
		}
	}
}

func TestVarInsideRepeatTrack(t *testing.T) {
	sheet := mustCompile(t, `:root {
		--card-min: 280px;
		--columns: repeat(auto-fill, minmax(var(--card-min), 1fr));
	}
	.a { grid-template-columns: var(--columns); }`)
	node := style.NodeInfo{Tag: "div", Classes: []string{"a"}, Root: true, RootFontSize: testRootFontSize}
	var vars style.Vars
	got := resolveTestNode(sheet, node, nil, &vars)
	if len(got.Grid.Columns) != 1 {
		t.Fatalf("grid columns = %+v, want one repeated track", got.Grid.Columns)
	}
	track := got.Grid.Columns[0]
	if track.Repeat != style.RepeatAutoFill || track.Min != (style.Length{Value: 280, Unit: style.Px}) ||
		track.Max != (style.Length{Value: 1, Unit: style.Fr}) {
		t.Errorf("resolved track = %+v, want auto-fill minmax(280px, 1fr)", track)
	}
}

func TestResolveRepeatedVarTrackAllocs(t *testing.T) {
	sheet := mustCompile(t, `:root {
		--card-min: 280px;
		--columns: repeat(auto-fill, minmax(var(--card-min), 1fr));
	}
	.a { grid-template-columns: var(--columns); }`)
	node := style.NodeInfo{Tag: "div", Classes: []string{"a"}, Root: true, RootFontSize: testRootFontSize}
	candidates := sheet.Candidates(node, nil)
	var vars style.Vars
	var out style.Computed
	sheet.Resolve(candidates, node, 0, nil, &vars, &out)
	if allocs := testing.AllocsPerRun(testAllocRuns, func() {
		sheet.Resolve(candidates, node, 0, nil, &vars, &out)
	}); allocs != 0 {
		t.Fatalf("Resolve with var() in repeat() allocated %v times per call", allocs)
	}
}

func TestResolveAllocs(t *testing.T) {
	sheet := mustCompile(t, `:root {
		--accent: #ff0000; --size: 10px; --ratio: 16 / 9; --area: 1 / 1;
	}
.a {
		color: var(--accent); padding-left: calc(var(--size) + 2em);
		width: clamp(5px, 50%, 100px); aspect-ratio: var(--ratio);
		grid-area: var(--area); grid-template-columns: var(--size) 1fr;
	}`)
	node := style.NodeInfo{Tag: "div", Classes: []string{"a"}, Root: true, RootFontSize: testRootFontSize, WindowWidth: testWindowWidth, WindowHeight: testWindowHeight}
	candidates := sheet.Candidates(node, nil)
	var vars style.Vars
	var out style.Computed
	sheet.Resolve(candidates, node, 0, nil, &vars, &out)
	allocs := testing.AllocsPerRun(testAllocRuns, func() {
		sheet.Resolve(candidates, node, 0, nil, &vars, &out)
	})
	if allocs != 0 {
		t.Fatalf("Resolve allocated %v times per call after warmup", allocs)
	}
}
