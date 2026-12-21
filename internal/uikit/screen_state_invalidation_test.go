package uikit

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	aboutStateBenchmarkTargets = 2
	stateAllocRuns             = 100
	stateWarmRuns              = 4
	stateAlternate             = 2
	stateColorFull             = 0xff
)

type aboutStateBenchmarkFixture struct {
	fixture  *aboutPaintFixture
	ctx      *Ctx
	viewport layout.Rect
	events   [aboutStateBenchmarkTargets]sdl.MouseMotionEvent
	nodes    [aboutStateBenchmarkTargets]*instanceNode
}

func newAboutStateBenchmarkFixture(b testing.TB) *aboutStateBenchmarkFixture {
	b.Helper()
	fixture := buildBenchAboutPaintFixture(b)
	ctx := NewBareCtx(nil, nil)
	viewport := layout.Rect{W: float32(benchAboutScrollWindowW) / benchAboutScrollScale, H: float32(benchAboutScrollWindowH) / benchAboutScrollScale}
	fixture.instance.BeginFrame(ctx, viewport, render.PresentedTime(time.Unix(0, 0)))
	if !fixture.instance.SetScroll(benchAboutScrollID, layout.Point{Y: benchAboutScrollHoverOffset}) {
		b.Fatal("About scroll area missing")
	}
	fixture.instance.BeginFrame(ctx, viewport, render.PresentedTime(time.Unix(0, 0)))
	result := &aboutStateBenchmarkFixture{fixture: fixture, ctx: ctx, viewport: viewport}
	var parents [aboutStateBenchmarkTargets]*instanceNode
	count := 0
	for _, node := range fixture.instance.nodes {
		if node.template.tag != "button" {
			continue
		}
		rect := fixture.instance.nodeRect(node)
		point := sdl.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}
		if fixture.instance.hitNode(layout.Point{X: float32(point.X), Y: float32(point.Y)}) != node {
			continue
		}
		if count == 1 && node.parent == parents[0] {
			continue
		}
		parents[count] = node.parent
		result.nodes[count] = node
		result.events[count] = sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: point.X, Y: point.Y}
		count++
		if count == len(result.events) {
			break
		}
	}
	if count != len(result.events) {
		b.Fatalf("found %d real-size hover targets", count)
	}
	return result
}

func BenchmarkAboutHoverRealSize(b *testing.B) {
	fixture := newAboutStateBenchmarkFixture(b)
	for index := 0; index < benchAboutScrollWarmSteps; index++ {
		fixture.fixture.instance.HandleEvent(fixture.ctx, &fixture.events[index%len(fixture.events)])
		fixture.fixture.instance.BeginFrame(fixture.ctx, fixture.viewport, render.PresentedTime(time.Unix(0, 0)))
	}
	b.ReportAllocs()
	b.ResetTimer()
	for index := 0; index < b.N; index++ {
		fixture.fixture.instance.HandleEvent(fixture.ctx, &fixture.events[index%len(fixture.events)])
		fixture.fixture.instance.BeginFrame(fixture.ctx, fixture.viewport, render.PresentedTime(time.Unix(0, 0)))
	}
}

func BenchmarkAboutFocusRealSize(b *testing.B) {
	fixture := newAboutStateBenchmarkFixture(b)
	for index := 0; index < benchAboutScrollWarmSteps; index++ {
		fixture.fixture.instance.setFocus(fixture.ctx, fixture.nodes[index%len(fixture.nodes)])
		fixture.fixture.instance.BeginFrame(fixture.ctx, fixture.viewport, render.PresentedTime(time.Unix(0, 0)))
	}
	b.ReportAllocs()
	b.ResetTimer()
	for index := 0; index < b.N; index++ {
		fixture.fixture.instance.setFocus(fixture.ctx, fixture.nodes[index%len(fixture.nodes)])
		fixture.fixture.instance.BeginFrame(fixture.ctx, fixture.viewport, render.PresentedTime(time.Unix(0, 0)))
	}
}

func BenchmarkAboutActiveRealSize(b *testing.B) {
	fixture := newAboutStateBenchmarkFixture(b)
	node := fixture.nodes[0]
	for index := 0; index < benchAboutScrollWarmSteps; index++ {
		fixture.fixture.instance.setActive(node, index%stateAlternate == 0)
		fixture.fixture.instance.BeginFrame(fixture.ctx, fixture.viewport, render.PresentedTime(time.Unix(0, 0)))
	}
	b.ReportAllocs()
	b.ResetTimer()
	for index := 0; index < b.N; index++ {
		fixture.fixture.instance.setActive(node, index%stateAlternate == 0)
		fixture.fixture.instance.BeginFrame(fixture.ctx, fixture.viewport, render.PresentedTime(time.Unix(0, 0)))
	}
}

const aboutClassBenchmarkNodes = 600

func newStateClassHarness(b testing.TB, markup, css string) *screenHarness {
	b.Helper()
	h := &screenHarness{}
	registry, err := NewBindings([]Binding{BoolValue("flag", &h.flag)})
	if err != nil {
		b.Fatalf("NewBindings: %v", err)
	}
	document, problems := theme.ReadMarkup("fixture.html", []byte(markup))
	if len(problems) != 0 {
		b.Fatalf("ReadMarkup: %v", problems)
	}
	sheet, problems := theme.ReadCSS("fixture.css", []byte(css))
	if len(problems) != 0 {
		b.Fatalf("ReadCSS: %v", problems)
	}
	pkg := &theme.Package{Name: "fixture", Layout: document, Sheets: []*theme.Sheet{sheet}, Modules: map[string]*theme.Node{}}
	template, problems := CompileScreen(pkg, "about", registry)
	if len(problems) != 0 {
		b.Fatalf("CompileScreen: %v", problems)
	}
	h.instance = NewScreenInstance(template, registry, nil, paintMeasurer{})
	h.ctx = NewBareCtx(nil, nil)
	h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
	return h
}

func BenchmarkAboutBoundClassRealSize(b *testing.B) {
	markup := `<screen name="about"><div id="bound" class="card" class.active="flag"></div>` +
		strings.Repeat(`<div class="card"></div>`, aboutClassBenchmarkNodes) + `</screen>`
	h := newStateClassHarness(b, markup, `.card { width: 100px; height: 40px; background: #ffffff; } .card.active { background: #ff0000; }`)
	viewport := layout.Rect{W: float32(benchAboutScrollWindowW) / benchAboutScrollScale, H: float32(benchAboutScrollWindowH) / benchAboutScrollScale}
	h.instance.BeginFrame(h.ctx, viewport, render.PresentedTime(time.Unix(0, 0)))
	for index := 0; index < benchAboutScrollWarmSteps; index++ {
		h.flag = index%stateAlternate == 0
		h.instance.BeginFrame(h.ctx, viewport, render.PresentedTime(time.Unix(0, 0)))
	}
	b.ReportAllocs()
	b.ResetTimer()
	for index := 0; index < b.N; index++ {
		h.flag = index%stateAlternate == 0
		h.instance.BeginFrame(h.ctx, viewport, render.PresentedTime(time.Unix(0, 0)))
	}
}

func TestBoundClassPaintChangeSkipsLayout(t *testing.T) {
	h := newStateClassHarness(t, `<screen name="about"><div id="bound" class="card" class.active="flag"></div></screen>`,
		`.card { width: 100px; height: 40px; background: #ffffff; } .card.active { background: #ff0000; }`)
	node := h.node("bound")
	before := h.instance.tree.Boxes[node.box].Revision
	h.flag = true
	h.begin()
	if got := h.instance.tree.Boxes[node.box].Revision; got != before {
		t.Fatalf("paint-only class changed layout revision from %d to %d", before, got)
	}
	want := style.Color{R: stateColorFull, A: stateColorFull}
	if got := node.computed.Background.Color; got != want {
		t.Fatalf("active class color = %+v, want %+v", got, want)
	}
}

type hoverInvalidationCase struct {
	name   string
	markup string
	css    string
	target string
	wantID string
	hover  style.Color
	away   style.Color
}

func TestHoverInvalidationMatchesFullRestyle(t *testing.T) {
	red := style.Color{R: stateColorFull, A: stateColorFull}
	blue := style.Color{B: stateColorFull, A: stateColorFull}
	cases := []hoverInvalidationCase{
		{
			name: "descendant", target: "parent", wantID: "child", hover: red, away: blue,
			markup: `<screen name="about"><div id="parent"><div id="child"></div></div></screen>`,
			css:    `#parent { width: 100px; height: 100px; background: #ffffff; } #child { width: 20px; height: 20px; background: #0000ff; } #parent:hover #child { background: #ff0000; }`,
		},
		{
			name: "sibling", target: "first", wantID: "second", hover: red, away: blue,
			markup: `<screen name="about"><div id="first"></div><div id="second"></div></screen>`,
			css:    `#first, #second { width: 100px; height: 40px; } #first { background: #ffffff; } #second { background: #0000ff; } #first:hover + #second { background: #ff0000; }`,
		},
		{
			name: "has", target: "child", wantID: "parent", hover: red, away: blue,
			markup: `<screen name="about"><div id="parent"><div id="child"></div></div></screen>`,
			css:    `#parent { width: 100px; height: 100px; background: #0000ff; } #child { width: 20px; height: 20px; background: #ffffff; } #parent:has(#child:hover) { background: #ff0000; }`,
		},
		{
			name: "not", target: "target", wantID: "target", hover: blue, away: red,
			markup: `<screen name="about"><div id="target"></div></screen>`,
			css:    `#target { width: 100px; height: 40px; background: #ff0000; } #target:not(:hover) { background: #ff0000; } #target:hover { background: #0000ff; }`,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			incremental := newScreenHarness(t, testCase.markup, testCase.css, nil, paintMeasurer{})
			fresh := newScreenHarness(t, testCase.markup, testCase.css, nil, paintMeasurer{})
			target := incremental.node(testCase.target)
			if target == nil {
				t.Fatal("hover target missing")
			}
			rect := incremental.instance.nodeRect(target)
			motion := sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}
			incremental.instance.HandleEvent(incremental.ctx, &motion)
			fresh.instance.HandleEvent(fresh.ctx, &motion)
			incremental.begin()
			fullRestyleFrame(fresh)
			assertSameScreenState(t, incremental, fresh)
			if got := incremental.node(testCase.wantID).computed.Background.Color; got != testCase.hover {
				t.Fatalf("hover color = %+v, want %+v", got, testCase.hover)
			}
			away := sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: -1, Y: -1}
			incremental.instance.HandleEvent(incremental.ctx, &away)
			fresh.instance.HandleEvent(fresh.ctx, &away)
			incremental.begin()
			fullRestyleFrame(fresh)
			assertSameScreenState(t, incremental, fresh)
			if got := incremental.node(testCase.wantID).computed.Background.Color; got != testCase.away {
				t.Fatalf("away color = %+v, want %+v", got, testCase.away)
			}
		})
	}
}

func fullRestyleFrame(h *screenHarness) {
	for _, node := range h.instance.nodes {
		node.dirty = true
		node.childDirty = true
		node.layoutDirty = true
	}
	h.instance.layoutNeeded = true
	h.instance.paintNeeded = true
	h.begin()
}

func assertSameScreenState(t *testing.T, got, want *screenHarness) {
	t.Helper()
	if len(got.instance.nodes) != len(want.instance.nodes) {
		t.Fatalf("node count = %d, fresh = %d", len(got.instance.nodes), len(want.instance.nodes))
	}
	for index, node := range got.instance.nodes {
		other := want.instance.nodes[index]
		if !reflect.DeepEqual(node.computed, other.computed) || node.info.State != other.info.State {
			t.Errorf("node %q computed/state differs from full restyle", node.template.id)
		}
	}
	if !reflect.DeepEqual(got.instance.draw.Ops, want.instance.draw.Ops) {
		t.Error("draw ops differ from full restyle")
	}
}

func TestStateChangesWarmAllocs(t *testing.T) {
	h := newStateClassHarness(t, `<screen name="about"><button id="one">One</button><button id="two">Two</button><div id="bound" class="card" class.active="flag"></div></screen>`, `
		button, .card { width: 100px; height: 40px; background: #ffffff; }
		button:hover { background: #ff0000; }
		button:focus { color: #ff0000; }
		button:active { background: #0000ff; }
		.card.active { background: #ff0000; }
	`)
	one, two := h.node("one"), h.node("two")
	oneRect, twoRect := h.instance.nodeRect(one), h.instance.nodeRect(two)
	events := [...]sdl.MouseMotionEvent{
		{Type: sdl.MOUSEMOTION, X: oneRect.X + oneRect.W/2, Y: oneRect.Y + oneRect.H/2},
		{Type: sdl.MOUSEMOTION, X: twoRect.X + twoRect.W/2, Y: twoRect.Y + twoRect.H/2},
	}
	t.Run("hover", func(t *testing.T) {
		run := func(index int) {
			h.instance.HandleEvent(h.ctx, &events[index%len(events)])
			h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
		}
		for index := 0; index < stateWarmRuns; index++ {
			run(index)
		}
		index := 0
		if allocs := testing.AllocsPerRun(stateAllocRuns, func() { run(index); index++ }); allocs != 0 {
			t.Fatalf("hover allocated %v times", allocs)
		}
	})
	t.Run("focus", func(t *testing.T) {
		run := func(index int) {
			node := one
			if index%stateAlternate != 0 {
				node = two
			}
			h.instance.setFocus(h.ctx, node)
			h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
		}
		for index := 0; index < stateWarmRuns; index++ {
			run(index)
		}
		index := 0
		if allocs := testing.AllocsPerRun(stateAllocRuns, func() { run(index); index++ }); allocs != 0 {
			t.Fatalf("focus allocated %v times", allocs)
		}
	})
	t.Run("active", func(t *testing.T) {
		run := func(index int) {
			h.instance.setActive(one, index%stateAlternate == 0)
			h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
		}
		for index := 0; index < stateWarmRuns; index++ {
			run(index)
		}
		index := 0
		if allocs := testing.AllocsPerRun(stateAllocRuns, func() { run(index); index++ }); allocs != 0 {
			t.Fatalf("active allocated %v times", allocs)
		}
	})
	t.Run("class", func(t *testing.T) {
		run := func(index int) {
			h.flag = index%stateAlternate == 0
			h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
		}
		for index := 0; index < stateWarmRuns; index++ {
			run(index)
		}
		index := 0
		if allocs := testing.AllocsPerRun(stateAllocRuns, func() { run(index); index++ }); allocs != 0 {
			t.Fatalf("class allocated %v times", allocs)
		}
	})
}

func TestAboutHoverInvalidationIsLocal(t *testing.T) {
	fixture := buildBenchAboutPaintFixture(t)
	var target *instanceNode
	for _, node := range fixture.instance.nodes {
		if node.template.tag == "button" {
			target = node
			break
		}
	}
	if target == nil {
		t.Fatal("About benchmark has no button")
	}
	count := 0
	fixture.instance.template.sheet.InvalidateStateRelatives(&target.info, style.StateHover, func(*style.NodeInfo) { count++ })
	t.Logf("nodes=%d dependents=%d ancestorState=%v relative=%v text=%v layout=%v", len(fixture.instance.nodes), count, fixture.instance.template.sheet.HasAncestorStateSelectors(), fixture.instance.template.sheet.HasRelativeSelectors(), fixture.instance.template.sheet.HasTextSelectors(), fixture.instance.template.sheet.StateChangesLayoutFor(style.StateHover))
	if count == len(fixture.instance.nodes) {
		t.Fatal("hover invalidation covered the whole About tree")
	}
}
