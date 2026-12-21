package uikit

import (
	"fmt"
	"github.com/SyntaxNyah/AsyncAO/internal/text/texttest"
	"slices"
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
	enginePerfRepeatRows     = 64
	enginePerfCardNodes      = 4
	enginePerfViewportW      = 320
	enginePerfViewportH      = 240
	enginePerfResizeW        = 280
	enginePerfPoints         = 2
	enginePerfAlternate      = 2
	enginePerfWarmRuns       = 3
	enginePerfTransformEvery = 16
	enginePerfWheelDown      = -1
	enginePerfWheelUp        = 1
	enginePerfVersion        = 1
	enginePerfLabelA         = "red"
	enginePerfLabelB         = "tan"
	enginePerfStaticText     = "A realistic paragraph with enough words to wrap across lines."
	enginePerfMarkupName     = "about"
	enginePerfFixtureName    = "engine.html"
	enginePerfCSSName        = "engine.css"
	enginePerfThemeName      = "engine"
	enginePerfImageName      = "icon.png"
)

type enginePerfRow struct {
	label string
}

type enginePerfRows struct {
	rows []enginePerfRow
}

func (r *enginePerfRows) Len() int        { return len(r.rows) }
func (r *enginePerfRows) Version() uint64 { return enginePerfVersion }
func (r *enginePerfRows) Value(row int, field Field) Value {
	if row < 0 || row >= len(r.rows) || field != 0 {
		return Value{}
	}
	return String(r.rows[row].label)
}

type enginePerfFixture struct {
	instance *ScreenInstance
	ctx      *Ctx
	viewport layout.Rect
	label    string
	points   [enginePerfPoints]layout.Point
	events   [enginePerfPoints]sdl.MouseMotionEvent
}

type enginePerfCase uint8

const (
	enginePerfScratch enginePerfCase = iota
	enginePerfResize
	enginePerfBinding
	enginePerfHover
	enginePerfScroll
	enginePerfHit
	enginePerfPaint
)

func (c enginePerfCase) String() string {
	switch c {
	case enginePerfScratch:
		return "Scratch"
	case enginePerfResize:
		return "Resize"
	case enginePerfBinding:
		return "Binding"
	case enginePerfHover:
		return "Hover"
	case enginePerfScroll:
		return "Scroll"
	case enginePerfHit:
		return "Hit"
	case enginePerfPaint:
		return "Paint"
	default:
		return "Unknown"
	}
}

func enginePerfMarkup(size int) string {
	var markup strings.Builder
	markup.WriteString(`<screen name="about"><div id="scroll" class="scroller"><div class="list">`)
	markup.WriteString(`<repeat model="rows" as="row"><button class="row">{row.label}</button></repeat>`)
	markup.WriteString(`</div><div class="grid">`)
	cards := (size - enginePerfRepeatRows) / enginePerfCardNodes
	for index := 0; index < cards; index++ {
		class := "card"
		if index%enginePerfTransformEvery == 0 {
			class = "card transformed"
		}
		fmt.Fprintf(&markup, `<div class="%s"><span class="title">Title %d</span><span class="body">%s</span><img class="icon" src="%s"></div>`,
			class, index, enginePerfStaticText, enginePerfImageName)
	}
	markup.WriteString(`</div></div><span id="bound">{label}</span></screen>`)
	return markup.String()
}

const enginePerfCSS = `
#scroll { width: 100%; height: 240px; overflow: scroll; display: flex; flex-direction: column; }
.list { display: flex; flex-direction: column; flex-shrink: 0; }
.list .row { width: 280px; height: 32px; flex-shrink: 0; background: #202830; color: #ffffff; }
.row:hover { background: #405060; }
.grid { display: grid; grid-template-columns: repeat(2, 1fr); gap: 4px; flex-shrink: 0; }
.card { display: flex; flex-direction: column; width: 140px; height: 88px; padding: 4px; background: #303840; border: 1px solid #607080; }
.card:hover { background: #506070; }
.transformed { transform: translate(1px, 1px); }
.card .title { color: #ffffff; font-weight: 700; }
.card .body { color: #d0d0d0; font-size: 12px; }
.icon { width: 16px; height: 16px; }
#bound { color: #ffffff; }
`

func newEnginePerfFixture(b testing.TB, size int, renderer bool) *enginePerfFixture {
	b.Helper()
	fixture := &enginePerfFixture{label: enginePerfLabelA, viewport: layout.Rect{W: enginePerfViewportW, H: enginePerfViewportH}}
	rows := &enginePerfRows{rows: make([]enginePerfRow, enginePerfRepeatRows)}
	for index := range rows.rows {
		rows.rows[index].label = fmt.Sprintf("Row %d", index)
	}
	registry, err := NewBindings([]Binding{TextValue("label", &fixture.label), List("rows", rows, "label")})
	if err != nil {
		b.Fatalf("NewBindings: %v", err)
	}
	document, problems := theme.ReadMarkup(enginePerfFixtureName, []byte(enginePerfMarkup(size)))
	if len(problems) != 0 {
		b.Fatalf("ReadMarkup: %v", problems)
	}
	sheet, problems := theme.ReadCSS(enginePerfCSSName, []byte(enginePerfCSS))
	if len(problems) != 0 {
		b.Fatalf("ReadCSS: %v", problems)
	}
	pkg := &theme.Package{Name: enginePerfThemeName, Layout: document, Sheets: []*theme.Sheet{sheet}, Modules: map[string]*theme.Node{}}
	template, problems := CompileScreen(pkg, enginePerfMarkupName, registry)
	if len(problems) != 0 {
		b.Fatalf("CompileScreen: %v", problems)
	}
	fixture.instance = NewScreenInstance(template, registry, nil, paintMeasurer{})
	if renderer {
		ren, cleanup := newCaptureHarness(b)
		b.Cleanup(cleanup)
		fixture.ctx, err = NewCtx(ren, nil, texttest.New(b))
		if err != nil {
			b.Fatalf("NewCtx: %v", err)
		}
		b.Cleanup(fixture.ctx.Destroy)
	} else {
		fixture.ctx = NewBareCtx(nil, nil)
	}
	fixture.instance.BeginFrame(fixture.ctx, fixture.viewport, render.PresentedTime(time.Unix(0, 0)))
	fixture.findPoints()
	return fixture
}

func (f *enginePerfFixture) findPoints() {
	count := 0
	seen := make(map[WidgetID]bool)
	for _, node := range f.instance.nodes {
		if !slices.Contains(node.template.classes, "row") {
			continue
		}
		rect := f.instance.nodeRect(node)
		point := layout.Point{X: float32(rect.X + rect.W/2), Y: float32(rect.Y + rect.H/2)}
		if point.X < 0 || point.Y < 0 || point.X >= f.viewport.W || point.Y >= f.viewport.H {
			continue
		}
		hit := f.instance.hitNode(point)
		if hit == nil || seen[hit.capture] {
			continue
		}
		seen[hit.capture] = true
		f.points[count] = point
		f.events[count] = sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: int32(point.X), Y: int32(point.Y)}
		count++
		if count == len(f.points) {
			return
		}
	}
}

func benchmarkEnginePerf(b *testing.B, size int, testCase enginePerfCase) {
	fixture := newEnginePerfFixture(b, size, testCase == enginePerfPaint)
	s := fixture.instance
	ctx := fixture.ctx
	viewport := fixture.viewport
	elements := len(s.tree.Boxes)
	wheelEvents := [...]sdl.MouseWheelEvent{
		{Type: sdl.MOUSEWHEEL, Y: enginePerfWheelDown},
		{Type: sdl.MOUSEWHEEL, Y: enginePerfWheelUp},
	}
	if testCase == enginePerfHover || testCase == enginePerfHit {
		if fixture.events[1].Type == 0 {
			b.Fatal("could not find two visible pointer targets")
		}
	}
	if testCase == enginePerfScroll {
		pointAt(ctx, int32(fixture.points[0].X), int32(fixture.points[0].Y))
		ctx.Frame.Begin(frameHarnessDt)
		s.HandleEvent(ctx, &wheelEvents[0])
	}
	var painter *Painter
	if testCase == enginePerfPaint {
		fonts := fontSourceFunc(func(_ style.FontKey, text string) *ttf.Font { return ctx.Fonts.ChromeFaceFor(text) })
		painter = NewPainter(ctx, nil, fonts)
	}
	run := func(index int) {
		switch testCase {
		case enginePerfScratch:
			for _, node := range s.nodes {
				node.candidatesValid = false
			}
			s.markDirty(s.root)
			s.resolveTree(ctx, time.Unix(0, 0))
			s.updateChangedBoxes()
			layout.Layout(&s.tree, viewport, s.measurer, s.scroll)
			s.draw.Build(&s.tree, s.paintNodes)
			s.clearChangedBoxes()
			s.layoutNeeded = false
			s.paintNeeded = false
			s.boxesNeeded = false
		case enginePerfResize:
			viewport.W = enginePerfViewportW
			if index%enginePerfAlternate == 1 {
				viewport.W = enginePerfResizeW
			}
			s.BeginFrame(ctx, viewport, render.PresentedTime(time.Unix(0, 0)))
		case enginePerfBinding:
			fixture.label = enginePerfLabelA
			if index%enginePerfAlternate == 1 {
				fixture.label = enginePerfLabelB
			}
			s.BeginFrame(ctx, viewport, render.PresentedTime(time.Unix(0, 0)))
		case enginePerfHover:
			s.HandleEvent(ctx, &fixture.events[index%len(fixture.events)])
			s.BeginFrame(ctx, viewport, render.PresentedTime(time.Unix(0, 0)))
		case enginePerfScroll:
			ctx.Frame.Begin(frameHarnessDt)
			s.HandleEvent(ctx, &wheelEvents[index%len(wheelEvents)])
		case enginePerfHit:
			s.draw.HitTest(fixture.points[index%len(fixture.points)])
		case enginePerfPaint:
			painter.Paint(&s.draw)
			ctx.Ren.Submit()
		}
	}
	for index := 0; index < enginePerfWarmRuns; index++ {
		run(index)
	}
	index := 0
	for b.Loop() {
		run(index)
		index++
	}
	b.ReportMetric(float64(elements), "elements")
	b.ReportMetric(float64(b.Elapsed())/float64(b.N*elements), "ns/element")
}

func TestEnginePerfScrollMoves(t *testing.T) {
	fixture := newEnginePerfFixture(t, 500, false)
	s := fixture.instance
	var scroll *instanceNode
	for _, node := range s.nodes {
		if node.template.id == "scroll" {
			scroll = node
			break
		}
	}
	if scroll == nil {
		t.Fatal("scroll node missing")
	}
	pointAt(fixture.ctx, int32(fixture.points[0].X), int32(fixture.points[0].Y))
	for index := 0; index < 4; index++ {
		fixture.ctx.Frame.Begin(frameHarnessDt)
		before := s.scroll[scroll.box].Y
		wheel := int32(enginePerfWheelDown)
		if index%enginePerfAlternate == 1 {
			wheel = enginePerfWheelUp
		}
		s.HandleEvent(fixture.ctx, &sdl.MouseWheelEvent{Type: sdl.MOUSEWHEEL, Y: wheel})
		s.BeginFrame(fixture.ctx, fixture.viewport, render.PresentedTime(time.Unix(int64(index+1), 0)))
		after := s.scroll[scroll.box].Y
		if after == before {
			t.Fatalf("step %d did not scroll: before %v, after %v, content %v, viewport %v, wheel %d", index, before, after, s.tree.Boxes[scroll.box].ScrollSize, s.tree.Boxes[scroll.box].Content, wheel)
		}
	}
}

func BenchmarkEngineScaling(b *testing.B) {
	sizes := [...]int{500, 2000, 5000}
	cases := [...]enginePerfCase{enginePerfScratch, enginePerfResize, enginePerfBinding, enginePerfHover, enginePerfScroll, enginePerfHit, enginePerfPaint}
	for _, size := range sizes {
		for _, testCase := range cases {
			b.Run(fmt.Sprintf("%s/%d", testCase, size), func(b *testing.B) {
				benchmarkEnginePerf(b, size, testCase)
			})
		}
	}
}
