package uikit

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	screenTestWidth            = 320
	screenTestHeight           = 240
	screenTestScrollH          = 100
	screenTestRowH             = 40
	screenTestRowW             = 200
	screenTestRowCount         = 6
	screenTestWheelCount       = 20
	screenTestIdleFrames       = 5
	screenTestAllocRuns        = 100
	screenTestElementW         = 40
	screenTestElementH         = 30
	screenTestSecondRow        = 1
	screenTestExpectedID       = 2
	screenTestMaxProblems      = 3
	screenTestPointer          = 10
	screenTestTitleCount       = 2
	screenTestDueSeconds       = 10
	screenTestChangedFontScale = 2
)

const (
	screenRowID Field = iota
	screenRowLabel
)

type screenTestRow struct {
	id    int64
	label string
}

type screenTestRows struct {
	rows    []screenTestRow
	version uint64
}

func (r *screenTestRows) Len() int        { return len(r.rows) }
func (r *screenTestRows) Version() uint64 { return r.version }
func (r *screenTestRows) Value(row int, field Field) Value {
	if row < 0 || row >= len(r.rows) {
		return Value{}
	}
	switch field {
	case screenRowID:
		return Int(r.rows[row].id)
	case screenRowLabel:
		return String(r.rows[row].label)
	default:
		return Value{}
	}
}

type screenHarness struct {
	ctx         *Ctx
	instance    *ScreenInstance
	rows        *screenTestRows
	text        string
	flag        bool
	navigated   string
	actionArgs  []Value
	actionCalls int
	outerCalls  int
}

const screenTestMarkup = `<screen name="about">
<div id="scroll" on-click="outer()">
<repeat model="rows" as="row"><button class="row" on-click="pick({row.id})">{row.label}</button></repeat>
</div>
<span id="bound">{label}</span>
<button id="back" on-click="screen(back)">Back</button>
</screen>`

const screenTestCSS = `
#scroll { width: 320px; height: 100px; overflow: scroll; display: flex; flex-direction: column; }
.row { width: 200px; height: 40px; flex-shrink: 0; background: #ffffff; }
#back { width: 100px; height: 40px; background: #ffffff; }
`

func newScreenHarness(t *testing.T, markup, css string, extra []Binding, measurer layout.TextMeasurer) *screenHarness {
	t.Helper()
	h := &screenHarness{text: "red", rows: &screenTestRows{version: 1}}
	for index := 0; index < screenTestRowCount; index++ {
		h.rows.rows = append(h.rows.rows, screenTestRow{id: int64(index + 1), label: "row " + strconv.Itoa(index+1)})
	}
	bindings := []Binding{
		TextValue("label", &h.text),
		BoolValue("flag", &h.flag),
		List("rows", h.rows, "id", "label"),
		Action("pick", func(args []Value) {
			h.actionCalls++
			h.actionArgs = append(h.actionArgs, args...)
		}, 1),
		Action("outer", func([]Value) { h.outerCalls++ }, 0),
	}
	bindings = append(bindings, extra...)
	registry, err := NewBindings(bindings)
	if err != nil {
		t.Fatalf("NewBindings: %v", err)
	}
	pkg := screenTestPackage(t, markup, css)
	template, problems := CompileScreen(pkg, "about", registry)
	if len(problems) != 0 {
		t.Fatalf("CompileScreen: %v", problems)
	}
	h.instance = NewScreenInstance(template, registry, func(name string) { h.navigated = name }, measurer)
	h.ctx = NewBareCtx(nil, nil)
	h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
	return h
}

func screenTestPackage(t *testing.T, markup, css string) *theme.Package {
	t.Helper()
	document, problems := theme.ReadMarkup("fixture.html", []byte(markup))
	if len(problems) != 0 {
		t.Fatalf("ReadMarkup: %v", problems)
	}
	sheet, problems := theme.ReadCSS("fixture.css", []byte(css))
	if len(problems) != 0 {
		t.Fatalf("ReadCSS: %v", problems)
	}
	return &theme.Package{Name: "fixture", Layout: document, Sheets: []*theme.Sheet{sheet}, Modules: map[string]*theme.Node{}}
}

func screenTestViewport() layout.Rect {
	return layout.Rect{W: screenTestWidth, H: screenTestHeight}
}

func (h *screenHarness) begin() {
	h.ctx.Frame.Begin(frameHarnessDt)
	h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
}

func (h *screenHarness) node(id string) *instanceNode {
	for _, node := range h.instance.nodes {
		if node.template.id == id {
			return node
		}
	}
	return nil
}

func (h *screenHarness) nodeByTag(tag string) *instanceNode {
	for _, node := range h.instance.nodes {
		if node.template.tag == tag {
			return node
		}
	}
	return nil
}

func (h *screenHarness) click(node *instanceNode) {
	h.begin()
	rect := h.instance.nodeRect(node)
	x, y := rect.X+rect.W/2, rect.Y+rect.H/2
	h.instance.HandleEvent(h.ctx, &sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: x, Y: y})
	h.instance.HandleEvent(h.ctx, &sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONDOWN, Button: sdl.BUTTON_LEFT, X: x, Y: y})
	h.instance.HandleEvent(h.ctx, &sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONUP, Button: sdl.BUTTON_LEFT, X: x, Y: y})
}

func (h *screenHarness) wheel(y int32) {
	h.begin()
	h.instance.HandleEvent(h.ctx, &sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: screenTestPointer, Y: screenTestPointer})
	h.instance.HandleEvent(h.ctx, &sdl.MouseWheelEvent{Type: sdl.MOUSEWHEEL, Y: y})
	h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, int64(SmoothScrollDuration))))
}

func TestScreenMarkupKeepsASCIIHyphen(t *testing.T) {
	h := newScreenHarness(t, `<screen name="about"><div id="literal">zero-allocation</div><div id="bound">{label}</div></screen>`, `div { white-space: nowrap; }`, nil, paintMeasurer{})
	h.ctx = drawnCtx(t)
	h.text = "2.11.0-asyncao"
	h.begin()
	wants := map[string]string{"literal": "zero-allocation", "bound": h.text}
	drawTexts := make(map[string]bool)
	for _, text := range h.instance.draw.Texts {
		drawTexts[text.Text] = true
	}
	for id, want := range wants {
		node := h.node(id)
		if node == nil {
			t.Fatalf("%s node missing", id)
		}
		box := &h.instance.tree.Boxes[node.box]
		if box.Text != want {
			t.Errorf("%s layout text = %q, want %q", id, box.Text, want)
		}
		runFound := false
		for _, line := range box.Lines {
			for _, run := range line.Runs {
				runFound = runFound || run.Text == want
			}
		}
		if !runFound {
			t.Errorf("%s layout runs do not contain %q", id, want)
		}
		if !drawTexts[want] {
			t.Errorf("draw list does not contain %q", want)
		}
	}
	var painted []string
	fonts := fontSourceFunc(func(_ style.FontKey, text string) *ttf.Font {
		painted = append(painted, text)
		return h.ctx.Fonts.ChromeFaceFor(text)
	})
	h.instance.Paint(NewPainter(h.ctx, nil, fonts))
	for _, want := range wants {
		found := false
		for _, text := range painted {
			found = found || text == want
		}
		if !found {
			t.Errorf("painter font source did not receive %q; got %q", want, painted)
		}
	}
}

func TestScreenWheelScrollsAndClamps(t *testing.T) {
	h := newScreenHarness(t, screenTestMarkup, screenTestCSS, nil, paintMeasurer{})
	scroll := h.node("scroll")
	if scroll == nil {
		t.Fatal("scroll node missing")
	}
	maximum := h.instance.tree.Boxes[scroll.box].ScrollSize.Y - h.instance.tree.Boxes[scroll.box].Content.H
	if maximum <= 0 {
		t.Fatalf("scroll content height = %v, style = %+v, box = %+v, boxes = %d", maximum, scroll.computed, h.instance.tree.Boxes[scroll.box], len(h.instance.tree.Boxes))
	}
	h.wheel(-1)
	if got := h.instance.scroll[scroll.box].Y; got != ScrollStepPx {
		t.Fatalf("scroll after one wheel = %v, want %v", got, ScrollStepPx)
	}
	for index := 0; index < screenTestWheelCount; index++ {
		h.wheel(-1)
	}
	if got := h.instance.scroll[scroll.box].Y; got != maximum {
		t.Fatalf("clamped scroll = %v, want %v", got, maximum)
	}
}

type screenChangingMeasurer struct {
	paintMeasurer
	scale float32
}

func (m *screenChangingMeasurer) Measure(font style.FontKey, text string, wrap float32) (float32, float32) {
	width, height := m.paintMeasurer.Measure(font, text, wrap)
	return width * m.scale, height
}

func (m *screenChangingMeasurer) MinContent(font style.FontKey, text string) float32 {
	return m.paintMeasurer.MinContent(font, text) * m.scale
}

func TestScreenFontChangeInvalidatesLayout(t *testing.T) {
	measurer := &screenChangingMeasurer{scale: 1}
	h := newScreenHarness(t, screenTestMarkup, screenTestCSS, nil, measurer)
	h.begin()
	before, ok := h.instance.RectForID("bound")
	if !ok || before.W <= 0 {
		t.Fatalf("initial bound rect = %+v, %v", before, ok)
	}
	measurer.scale = screenTestChangedFontScale
	h.ctx.Fonts.SetChain(nil, nil)
	h.begin()
	after, ok := h.instance.RectForID("bound")
	if !ok {
		t.Fatal("bound rect missing after font change")
	}
	if want := before.W * screenTestChangedFontScale; after.W != want {
		t.Fatalf("bound width after font change = %d, want %d (before %d)", after.W, want, before.W)
	}
}

func TestScreenBackRepeatActionAndInnermostHandler(t *testing.T) {
	h := newScreenHarness(t, screenTestMarkup, screenTestCSS, nil, paintMeasurer{})
	h.click(h.node("back"))
	if h.navigated != "back" {
		t.Fatalf("navigate = %q, want back", h.navigated)
	}
	var rows []*instanceNode
	for _, node := range h.instance.nodes {
		if len(node.template.classes) == 1 && node.template.classes[0] == "row" {
			rows = append(rows, node)
		}
	}
	if len(rows) != screenTestRowCount {
		t.Fatalf("repeat rows = %d, want %d", len(rows), screenTestRowCount)
	}
	h.click(rows[screenTestSecondRow])
	if h.actionCalls != 1 || len(h.actionArgs) != 1 || h.actionArgs[0] != Int(screenTestExpectedID) {
		t.Fatalf("repeat action = %v, calls %d, row box = %d, rect = %v, navigate = %q", h.actionArgs, h.actionCalls, rows[screenTestSecondRow].box, h.instance.nodeRect(rows[screenTestSecondRow]), h.navigated)
	}
	if h.outerCalls != 0 {
		t.Fatalf("ancestor handler ran %d times", h.outerCalls)
	}
}

type countingScreenMeasurer struct {
	calls int
	texts []string
}

func (m *countingScreenMeasurer) Measure(font style.FontKey, text string, wrap float32) (float32, float32) {
	m.calls++
	m.texts = append(m.texts, text)
	return paintMeasurer{}.Measure(font, text, wrap)
}
func (m *countingScreenMeasurer) MinContent(font style.FontKey, text string) float32 {
	m.calls++
	m.texts = append(m.texts, text)
	return paintMeasurer{}.MinContent(font, text)
}
func (m *countingScreenMeasurer) LineHeight(font style.FontKey) float32 {
	m.calls++
	return paintMeasurer{}.LineHeight(font)
}

func TestScreenUnchangedBindingsSkipLayout(t *testing.T) {
	measurer := &countingScreenMeasurer{}
	h := newScreenHarness(t, screenTestMarkup, screenTestCSS, nil, measurer)
	measurer.calls = 0
	for index := 0; index < screenTestIdleFrames; index++ {
		h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
	}
	if measurer.calls != 0 {
		t.Fatalf("unchanged frames measured text %d times", measurer.calls)
	}
	h.text = "changed"
	h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
	if measurer.calls == 0 {
		t.Fatal("changed binding did not relayout")
	}
}

func TestScreenBindingChangeUpdatesOnlyChangedBoxes(t *testing.T) {
	measurer := &countingScreenMeasurer{}
	h := newScreenHarness(t, `<screen name="about"><div id="bound">{label}</div><div id="sibling">fixed</div></screen>`,
		`#bound, #sibling { display: block; width: 100px; height: 20px; }`, nil, measurer)
	bound := h.node("bound")
	sibling := h.node("sibling")
	boundRevision := h.instance.tree.Boxes[bound.box].Revision
	siblingRevision := h.instance.tree.Boxes[sibling.box].Revision
	siblingOut := h.instance.tree.Boxes[sibling.box].Out
	measurer.texts = nil
	h.text = "tan"
	h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
	if got := h.instance.tree.Boxes[bound.box].Text; got != "tan" {
		t.Fatalf("bound text = %q, want tan", got)
	}
	if h.instance.tree.Boxes[bound.box].Revision == boundRevision {
		t.Fatal("changed binding kept the old layout revision")
	}
	if h.instance.tree.Boxes[sibling.box].Revision != siblingRevision || h.instance.tree.Boxes[sibling.box].Out != siblingOut {
		t.Fatal("changed binding invalidated its sibling")
	}
	for _, text := range measurer.texts {
		if strings.ContainsAny(text, "fixed") {
			t.Fatalf("changed binding measured sibling text %q", text)
		}
	}
	found := false
	for _, text := range h.instance.draw.Texts {
		if text.Text == "tan" {
			found = true
		}
	}
	if !found {
		t.Fatal("changed binding did not update the draw text")
	}
}

type screenCountingMeasurer struct{ calls int }

func (m *screenCountingMeasurer) Measure(font style.FontKey, text string, wrapW float32) (float32, float32) {
	m.calls++
	return paintMeasurer{}.Measure(font, text, wrapW)
}

func (m *screenCountingMeasurer) MinContent(font style.FontKey, text string) float32 {
	m.calls++
	return paintMeasurer{}.MinContent(font, text)
}

func (m *screenCountingMeasurer) LineHeight(font style.FontKey) float32 {
	m.calls++
	return paintMeasurer{}.LineHeight(font)
}

type screenImageMeasurer struct {
	screenCountingMeasurer
	width, height float32
	key           string
}

func (m *screenImageMeasurer) MeasureImage(key string) (float32, float32) {
	m.key = key
	return m.width, m.height
}

func TestScreenImageArrivalSizesPercentGridItem(t *testing.T) {
	const intrinsicSize = 80
	measurer := &screenImageMeasurer{}
	h := newScreenHarness(t, `<screen name="about"><div id="grid"><img id="image" src="image.png"></div></screen>`,
		`#grid { display: grid; width: 160px; height: 160px; } #image { width: 100%; height: 160px; background: #ffffff; }`, nil, measurer)
	before, ok := h.instance.RectForID("image")
	if !ok || before.W != 0 {
		t.Fatalf("image rect before arrival = %+v, present %v; want zero width", before, ok)
	}
	measurer.width, measurer.height = intrinsicSize, intrinsicSize
	h.begin()
	after, ok := h.instance.RectForID("image")
	if !ok || after.W != intrinsicSize {
		t.Fatalf("image rect after arrival = %+v, present %v; want width %d", after, ok, intrinsicSize)
	}
}

func TestScreenBoundImageUsesCurrentMeasureKey(t *testing.T) {
	const imageSize = 80
	measurer := &screenImageMeasurer{width: imageSize, height: imageSize}
	h := newScreenHarness(t, `<screen name="about"><div id="grid"><img id="image" src="{label}"></div></screen>`,
		`#grid { display: grid; width: 160px; } #image { width: 100%; height: 20px; background: #ffffff; }`, nil, measurer)
	h.text = "blue"
	h.begin()
	if measurer.key != "blue" {
		t.Fatalf("image measurement key = %q, want current binding %q", measurer.key, "blue")
	}
}

func TestScreenHoverUpdatesOnlyHoveredButtons(t *testing.T) {
	measurer := &screenCountingMeasurer{}
	h := newScreenHarness(t, `<screen name="about"><button id="one">One</button><button id="two">Two</button><div id="other">fixed</div></screen>`,
		`button { width: 100px; height: 20px; background: #000000; } button:hover { background: #ffffff; } #other { height: 20px; }`, nil, measurer)
	one := h.node("one")
	two := h.node("two")
	other := h.node("other")
	otherRevision := h.instance.tree.Boxes[other.box].Revision
	measurer.calls = 0
	white := style.Color{R: alphaOpaque, G: alphaOpaque, B: alphaOpaque, A: alphaOpaque}
	black := style.Color{A: alphaOpaque}
	move := func(node *instanceNode) {
		t.Helper()
		rect := h.instance.nodeRect(node)
		h.instance.HandleEvent(h.ctx, &sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: rect.X + rect.W/2, Y: rect.Y + rect.H/2})
		h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
	}
	move(one)
	if one.computed.Background.Color != white || two.computed.Background.Color != black {
		t.Fatalf("first hover colours = %v, %v", one.computed.Background.Color, two.computed.Background.Color)
	}
	move(two)
	if one.computed.Background.Color != black || two.computed.Background.Color != white {
		t.Fatalf("second hover colours = %v, %v", one.computed.Background.Color, two.computed.Background.Color)
	}
	if measurer.calls != 0 {
		t.Fatalf("paint-only hover ran text measurement %d times", measurer.calls)
	}
	if h.instance.tree.Boxes[other.box].Revision != otherRevision {
		t.Fatal("hover invalidated an unrelated node")
	}
	found := false
	for _, op := range h.instance.draw.Ops {
		if op.Node == two.box && op.Kind == DrawFill && op.Color == white {
			found = true
		}
	}
	if !found {
		t.Fatal("hover did not update the draw colour")
	}
}

func TestScreenStateLayoutChangesStillRelayout(t *testing.T) {
	const hoverWidth = 200
	tests := []struct {
		name string
		css  string
	}{
		{"direct width", `button { width: 100px; height: 20px; background: #ffffff; } button:hover { width: 200px; }`},
		{"custom property", `:root { --button-w: 100px; } button { width: var(--button-w); height: 20px; background: #ffffff; } button:hover { --button-w: 200px; }`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h := newScreenHarness(t, `<screen name="about"><button id="one">One</button></screen>`, test.css, nil, paintMeasurer{})
			before, ok := h.instance.RectForID("one")
			if !ok {
				t.Fatal("button missing before hover")
			}
			h.instance.HandleEvent(h.ctx, &sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: before.X + before.W/2, Y: before.Y + before.H/2})
			h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
			after, ok := h.instance.RectForID("one")
			if !ok || after.W != hoverWidth {
				t.Fatalf("hovered button rect = %+v, present %v; want width %d", after, ok, hoverWidth)
			}
		})
	}
}

func TestScreenBoundAttributeRecomputesCandidates(t *testing.T) {
	h := newScreenHarness(t, `<screen name="about"><div id="tip" title="{label}">Text</div></screen>`,
		`[title="red"] { color: #ff0000; } [title="blue"] { color: #0000ff; }`, nil, paintMeasurer{})
	h.text = "blue"
	h.begin()
	got := h.node("tip").computed.Color
	want := style.Color{B: alphaOpaque, A: alphaOpaque}
	if got != want {
		t.Fatalf("bound attribute colour = %+v, want %+v", got, want)
	}
}

func TestScreenResizeRecomputesCandidates(t *testing.T) {
	const (
		narrowWidth = 150
		narrowBoxW  = 50
	)
	h := newScreenHarness(t, `<screen name="about"><div id="box">Text</div></screen>`,
		`#box { width: 100px; height: 20px; background: #ffffff; } @media (max-width: 200px) { #box { width: 50px; } }`, nil, paintMeasurer{})
	viewport := screenTestViewport()
	viewport.W = narrowWidth
	h.instance.BeginFrame(h.ctx, viewport, render.PresentedTime(time.Unix(0, 0)))
	got, ok := h.instance.RectForID("box")
	if !ok || got.W != narrowBoxW {
		t.Fatalf("resized box rect = %+v, present %v; want width %d", got, ok, narrowBoxW)
	}
}

func TestScreenHoverAncestorSelectorUpdatesChild(t *testing.T) {
	h := newScreenHarness(t, `<screen name="about"><div id="parent"><span id="child">Child</span></div></screen>`,
		`#parent { width: 100px; height: 40px; } #child { color: #000000; } #parent:hover #child { color: #ff0000; }`, nil, paintMeasurer{})
	rect := h.instance.nodeRect(h.node("parent"))
	h.instance.HandleEvent(h.ctx, &sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: rect.X + rect.W/2, Y: rect.Y + rect.H/2})
	h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
	child := h.node("child")
	red := style.Color{R: alphaOpaque, A: alphaOpaque}
	if child.computed.Color != red {
		t.Fatalf("ancestor hover colour = %v, want %v", child.computed.Color, red)
	}
	h.instance.HandleEvent(h.ctx, &sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: -1, Y: -1})
	h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
	black := style.Color{A: alphaOpaque}
	if child.computed.Color != black {
		t.Fatalf("cleared hover colour = %v, want %v", child.computed.Color, black)
	}
}

func TestScreenParagraphOmitsHiddenSpans(t *testing.T) {
	h := newScreenHarness(t, `<screen name="about"><div id="name"><span>Visible</span><span if="flag">Hidden</span></div></screen>`,
		`#name { display: flex; } #name span { display: block; }`, nil, paintMeasurer{})
	box := h.instance.tree.Boxes[h.node("name").box]
	if box.Text != "Visible" {
		t.Fatalf("paragraph text = %q, want %q", box.Text, "Visible")
	}
}

func TestScreenConditionChangeRebuildsBoxes(t *testing.T) {
	h := newScreenHarness(t, `<screen name="about"><div id="conditional" if="flag">Shown</div><div id="after">After</div></screen>`,
		`#conditional, #after { display: block; height: 20px; }`, nil, paintMeasurer{})
	conditional := h.node("conditional")
	after := h.node("after")
	initialY := h.instance.tree.Boxes[after.box].Out.Y
	h.flag = true
	h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
	if conditional.box < 0 {
		t.Fatal("shown condition has no box")
	}
	if shownY := h.instance.tree.Boxes[after.box].Out.Y; shownY <= initialY {
		t.Fatalf("shown condition sibling Y = %v, initial %v", shownY, initialY)
	}
	h.flag = false
	h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
	if conditional.computed.Display != style.DisplayNone {
		t.Fatal("hidden condition is still displayed")
	}
	for _, op := range h.instance.draw.Ops {
		if op.Node == conditional.box {
			t.Fatal("hidden condition kept its draw ops")
		}
	}
	if got := h.instance.tree.Boxes[after.box].Out.Y; got != initialY {
		t.Fatalf("hidden condition sibling Y = %v, want %v", got, initialY)
	}
}

func TestScreenWarmFrameAllocs(t *testing.T) {
	h := newScreenHarness(t, screenTestMarkup, screenTestCSS, nil, paintMeasurer{})
	h.ctx = drawnCtx(t)
	h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
	painter := NewPainter(h.ctx, nil, nil)
	h.instance.Paint(painter)
	allocs := testing.AllocsPerRun(screenTestAllocRuns, func() {
		h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
		h.instance.Paint(painter)
	})
	if allocs != 0 {
		t.Fatalf("warm BeginFrame+Paint allocated %v times", allocs)
	}
}

func TestScreenTemplatesModulesSlotsAndScopedStyles(t *testing.T) {
	layoutDocument, problems := theme.ReadMarkup("layout.html", []byte(`<screen name="about"><module src="modules/panel.html"></module></screen>`))
	if len(problems) != 0 {
		t.Fatal(problems)
	}
	module, problems := theme.ReadMarkup("modules/panel.html", []byte(`
<template name="panel" params="title"><style>.title { color: #ff0000; }</style><div><span class="title">{title}</span><slot></slot></div></template>
<panel title="Hello"><span class="title">Slot</span></panel>`))
	if len(problems) != 0 {
		t.Fatal(problems)
	}
	pkg := &theme.Package{Name: "fixture", Layout: layoutDocument, Modules: map[string]*theme.Node{"modules/panel.html": module}}
	registry, err := NewBindings()
	if err != nil {
		t.Fatal(err)
	}
	template, problems := CompileScreen(pkg, "about", registry)
	if len(problems) != 0 {
		t.Fatalf("CompileScreen: %v", problems)
	}
	instance := NewScreenInstance(template, registry, nil, paintMeasurer{})
	ctx := NewBareCtx(nil, nil)
	instance.BeginFrame(ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
	var colors []style.Color
	for _, node := range instance.nodes {
		if node.template.tag == "span" && len(node.template.classes) == 1 && node.template.classes[0] == "title" {
			colors = append(colors, node.computed.Color)
		}
	}
	if len(colors) != screenTestTitleCount {
		t.Fatalf("title spans = %d, want %d", len(colors), screenTestTitleCount)
	}
	if colors[0].R != alphaOpaque || colors[1].R != 0 {
		t.Fatalf("scoped colors = %v", colors)
	}
}

func TestScreenInlineBoundCustomProperty(t *testing.T) {
	h := newScreenHarness(t, `<screen name="about"><div id="bound" style="--ink: {label}">Text</div></screen>`, `#bound { color: var(--ink); width: 20px; height: 20px; }`, nil, paintMeasurer{})
	node := h.node("bound")
	if node.computed.Color.R != alphaOpaque {
		t.Fatalf("initial inline colour = %v", node.computed.Color)
	}
	h.text = "#00ff00"
	h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
	if node.computed.Color.G != alphaOpaque {
		values, _ := node.vars.Lookup(node.template.inlineVars[0].name)
		t.Fatalf("changed inline colour = %v, external = %v, bound = %v", node.computed.Color, values, h.instance.values)
	}
}

func TestCompileScreenReportsNamesAndArgumentCounts(t *testing.T) {
	pkg := screenTestPackage(t, `<screen name="about"><div if="missing">{also.missing}</div><button on-click="pick()">X</button><button on-click="unknown()">Y</button></screen>`, ``)
	registry, err := NewBindings([]Binding{Action("pick", func([]Value) {}, 1)})
	if err != nil {
		t.Fatal(err)
	}
	_, problems := CompileScreen(pkg, "about", registry)
	if len(problems) < screenTestMaxProblems {
		t.Fatalf("problems = %v", problems)
	}
	for _, problem := range problems {
		if problem.Pos.Line == 0 {
			t.Errorf("problem has no position: %v", problem)
		}
	}
}

type fakeScreenElement struct {
	measures int
	draws    int
	inputs   int
	attrs    ElementAttrs
	due      time.Time
	inside   bool
}

func (e *fakeScreenElement) Measure(attrs ElementAttrs, _ layout.Rect) (float32, float32) {
	e.measures++
	e.attrs = attrs
	return screenTestElementW, screenTestElementH
}
func (e *fakeScreenElement) Draw(_ *Ctx, _ sdl.FRect, attrs ElementAttrs) {
	e.draws++
	e.attrs = attrs
}
func (e *fakeScreenElement) Input(in *ElementInput, _ sdl.FRect, attrs ElementAttrs) bool {
	e.inputs++
	e.attrs = attrs
	e.inside = in.Inside
	return false
}
func (e *fakeScreenElement) NextDue(time.Time) (time.Time, bool) { return e.due, true }

func TestScreenTitleTooltip(t *testing.T) {
	h := newScreenHarness(t, `<screen name="about"><div id="tip" title="{label}"></div></screen>`,
		`#tip { width: 40px; height: 30px; background: #ffffff; }`, nil, paintMeasurer{})
	h.ctx = drawnCtx(t)
	h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
	rect := h.instance.nodeRect(h.node("tip"))
	x, y := rect.X+rect.W/2, rect.Y+rect.H/2
	h.instance.HandleEvent(h.ctx, &sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: x, Y: y})
	h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
	h.instance.Paint(NewPainter(h.ctx, nil, nil))
	if got := h.ctx.Input.tipTextValue(); got != h.text {
		t.Fatalf("tooltip = %q, want %q", got, h.text)
	}
}

func TestScreenGoElementHost(t *testing.T) {
	element := &fakeScreenElement{due: time.Unix(screenTestDueSeconds, 0)}
	source := "ic"
	spec := GoElementSpec{
		Tag: "mascot", Attrs: []AttrSpec{{Name: "source", Kind: ValueText, Required: true}},
		Events: []string{"click"}, New: func() GoElement { return element },
	}
	h := newScreenHarness(t, `<screen name="about"><mascot source="{mascot.source}" on-click="screen(back)"></mascot></screen>`,
		`mascot { background: #ffffff; }`,
		[]Binding{Element(spec), TextValue("mascot.source", &source)}, paintMeasurer{})
	h.ctx = drawnCtx(t)
	h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
	h.instance.Paint(NewPainter(h.ctx, nil, nil))
	if element.measures == 0 || len(element.attrs.Values) != 1 || element.attrs.Values[0] != String("ic") {
		t.Fatalf("element measure/attrs = %d, %v", element.measures, element.attrs.Values)
	}
	if element.draws == 0 {
		t.Fatal("Go element did not draw")
	}
	if due, ok := h.instance.NextDue(time.Unix(0, 0)); !ok || !due.Equal(element.due) {
		t.Fatalf("NextDue = %v, %v", due, ok)
	}
	h.click(h.nodeByTag("mascot"))
	if element.inputs == 0 || !element.inside || h.navigated != "back" {
		node := h.nodeByTag("mascot")
		t.Fatalf("element input = %d, inside %v, navigate %q, box = %d, rect = %v, out = %+v", element.inputs, element.inside, h.navigated, node.box, h.instance.nodeRect(node), h.instance.tree.Boxes[node.box])
	}
}
