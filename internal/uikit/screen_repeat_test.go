package uikit

import (
	"strconv"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
)

const (
	repeatTestRowCount       = 1000
	repeatTestRowHeight      = 40
	repeatTestGap            = 10
	repeatTestColumns        = 2
	repeatTestScrollY        = 4000
	repeatTestMaxRows        = 14
	repeatTestAllocRuns      = 50
	repeatTestPointerX       = 20
	repeatTestPointerY       = 20
	repeatTestPointerSecondX = 200
	repeatTestVersionOne     = 1
	repeatTestTakenField     = Field(2)
	repeatTestTakenOpacity   = 0.5
)

type repeatTestList struct {
	version uint64
	labels  []string
	taken   []bool
	seen    map[int]bool
}

func (r *repeatTestList) Len() int        { return repeatTestRowCount }
func (r *repeatTestList) Version() uint64 { return r.version }
func (r *repeatTestList) Value(row int, field Field) Value {
	if row < 0 || row >= repeatTestRowCount {
		return Value{}
	}
	if r.seen != nil {
		r.seen[row] = true
	}
	switch field {
	case screenRowID:
		return Int(int64(row))
	case screenRowLabel:
		return String(r.labels[row])
	case repeatTestTakenField:
		return Bool(r.taken[row])
	default:
		return Value{}
	}
}

func newRepeatTestHarness(t *testing.T) (*screenHarness, *repeatTestList) {
	t.Helper()
	rows := &repeatTestList{
		version: repeatTestVersionOne,
		labels:  make([]string, repeatTestRowCount),
		taken:   make([]bool, repeatTestRowCount),
	}
	for index := range rows.labels {
		rows.labels[index] = "row " + strconv.Itoa(index)
	}
	h := &screenHarness{}
	registry, err := NewBindings([]Binding{
		List("rows", rows, "id", "label", "taken"),
		Action("pick", func(args []Value) {
			h.actionCalls++
			h.actionArgs = append(h.actionArgs, args...)
		}, 1),
	})
	if err != nil {
		t.Fatalf("NewBindings: %v", err)
	}
	markup := `<screen name="about"><div id="scroll"><div class="grid"><repeat model="rows" as="row"><button class="row" class.taken="{row.taken}" on-click="pick({row.id})">{row.label}</button></repeat></div></div></screen>`
	css := `
#scroll { width: 320px; height: 100px; overflow: scroll; }
.grid { display: grid; grid-template-columns: repeat(2, 1fr); grid-auto-rows: auto; gap: 10px; }
.row { height: 40px; background: #ffffff; }
.row.taken { opacity: 0.5; }
.grid:hover .row { background: #ff0000; }
`
	template, problems := CompileScreen(screenTestPackage(t, markup, css), "about", registry)
	if len(problems) != 0 {
		t.Fatalf("CompileScreen: %v", problems)
	}
	h.instance = NewScreenInstance(template, registry, nil, paintMeasurer{})
	h.ctx = NewBareCtx(nil, nil)
	h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
	return h, rows
}

func TestRepeatLaysOutVisibleRowsOnly(t *testing.T) {
	h, rows := newRepeatTestHarness(t)
	rows.seen = map[int]bool{}
	if !h.instance.SetScroll("scroll", layout.Point{Y: repeatTestScrollY}) {
		t.Fatal("scroll container not found")
	}
	h.begin()
	if len(rows.seen) == 0 || len(rows.seen) > repeatTestMaxRows {
		t.Fatalf("laid out %d rows after scrolling, want 1..%d: %v", len(rows.seen), repeatTestMaxRows, rows.seen)
	}
	firstVisible := repeatTestScrollY / (repeatTestRowHeight + repeatTestGap) * repeatTestColumns
	for row := range rows.seen {
		if row < firstVisible-repeatTestColumns*visibleRowMargin || row > firstVisible+repeatTestMaxRows {
			t.Fatalf("row %d outside the visible window: %v", row, rows.seen)
		}
	}
}

func TestRepeatRowReuse(t *testing.T) {
	h, _ := newRepeatTestHarness(t)
	offset := layout.Point{Y: repeatTestScrollY}
	if !h.instance.SetScroll("scroll", offset) {
		t.Fatal("scroll container not found")
	}
	h.begin()
	nodes := append([]*instanceNode(nil), h.instance.nodes...)
	allocs := testing.AllocsPerRun(repeatTestAllocRuns, func() {
		h.instance.SetScroll("scroll", layout.Point{})
		h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
		h.instance.SetScroll("scroll", offset)
		h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
	})
	if allocs != 0 {
		t.Fatalf("scrolling reused rows with %v allocations per run", allocs)
	}
	if len(h.instance.nodes) != len(nodes) {
		t.Fatalf("scrolling changed the instance count from %d to %d", len(nodes), len(h.instance.nodes))
	}
	for index, node := range nodes {
		if h.instance.nodes[index] != node {
			t.Fatalf("scrolling replaced row instance %d", index)
		}
	}
}

func TestTakenCharacterGetsClass(t *testing.T) {
	h, rows := newRepeatTestHarness(t)
	rows.taken[0] = true
	h.begin()
	for _, node := range h.instance.nodes {
		if node.row == nil || node.row.row != 0 || node.template.tag != "button" {
			continue
		}
		if len(node.template.dynamicClass) != 1 {
			t.Fatalf("taken button has %d dynamic classes, want 1", len(node.template.dynamicClass))
		}
		attr := node.template.dynamicClass[0].attr
		if got := node.info.Attrs[attr].Value; got != trueClassValue {
			t.Fatalf("taken class = %q, want %q", got, trueClassValue)
		}
		if node.computed.Opacity != repeatTestTakenOpacity {
			t.Fatalf("taken button opacity = %v, want %v", node.computed.Opacity, repeatTestTakenOpacity)
		}
		return
	}
	t.Fatal("the taken character's button was not instantiated")
}

func TestRepeatHoverFollowsPointer(t *testing.T) {
	h, _ := newRepeatTestHarness(t)
	motion := &sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: repeatTestPointerX, Y: repeatTestPointerY}
	h.instance.HandleEvent(h.ctx, motion)
	_, firstRow, firstRect, ok := h.instance.HoveredRowRect()
	if !ok {
		t.Fatal("no row under the first pointer position")
	}
	motion.X = repeatTestPointerSecondX
	h.instance.HandleEvent(h.ctx, motion)
	_, secondRow, secondRect, ok := h.instance.HoveredRowRect()
	if !ok {
		t.Fatal("no row under the second pointer position")
	}
	if secondRow == firstRow || secondRect.X <= firstRect.X {
		t.Fatalf("hover moved from row %d at %+v to row %d at %+v", firstRow, firstRect, secondRow, secondRect)
	}
}

func TestRepeatHoverUsesStateIndexedAncestorRules(t *testing.T) {
	h, _ := newRepeatTestHarness(t)
	var row *instanceNode
	for _, node := range h.instance.nodes {
		if node.row != nil && node.row.row == 0 && node.template.tag == "button" {
			row = node
			break
		}
	}
	if row == nil {
		t.Fatal("the first repeated row was not instantiated")
	}
	before := row.computed.Background.Color
	rect := h.instance.nodeRect(row)
	h.instance.HandleEvent(h.ctx, &sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: rect.X + rect.W/2, Y: rect.Y + rect.H/2})
	h.begin()
	if got := row.computed.Background.Color; got == before {
		t.Fatalf("ancestor hover left the row color unchanged at %+v", got)
	}
	h.instance.HandleEvent(h.ctx, &sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: -1, Y: -1})
	h.begin()
	if got := row.computed.Background.Color; got != before {
		t.Fatalf("row color after hover left = %+v, want %+v", got, before)
	}
}

func TestPressedRowRectMatchesAction(t *testing.T) {
	h, _ := newRepeatTestHarness(t)
	h.instance.HandleEvent(h.ctx, &sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: repeatTestPointerX, Y: repeatTestPointerY})
	h.instance.HandleEvent(h.ctx, &sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONDOWN, Button: sdl.BUTTON_LEFT, X: repeatTestPointerX, Y: repeatTestPointerY})
	if _, _, _, _, ok := h.instance.PressedRowRect("pick"); !ok {
		t.Fatal("the pressed row did not report its pick action")
	}
	if _, _, _, _, ok := h.instance.PressedRowRect("save"); ok {
		t.Fatal("the pressed row reported an action it does not have")
	}
	h.instance.HandleEvent(h.ctx, &sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONUP, Button: sdl.BUTTON_LEFT, X: repeatTestPointerX, Y: repeatTestPointerY})
}

func TestRepeatClickPicksRowAfterScrolling(t *testing.T) {
	h, _ := newRepeatTestHarness(t)
	if !h.instance.SetScroll("scroll", layout.Point{Y: repeatTestScrollY}) {
		t.Fatal("scroll container not found")
	}
	h.begin()
	point := layout.Point{X: repeatTestPointerX, Y: repeatTestPointerY}
	h.instance.HandleEvent(h.ctx, &sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: repeatTestPointerX, Y: repeatTestPointerY})
	node := h.instance.hitNode(point)
	if node == nil || node.row == nil {
		t.Fatalf("no repeated row under the pointer after scrolling (hit %v)", node)
	}
	want := int64(node.row.row)
	h.instance.HandleEvent(h.ctx, &sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONDOWN, Button: sdl.BUTTON_LEFT, X: repeatTestPointerX, Y: repeatTestPointerY})
	h.instance.HandleEvent(h.ctx, &sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONUP, Button: sdl.BUTTON_LEFT, X: repeatTestPointerX, Y: repeatTestPointerY})
	if want < repeatTestScrollY/(repeatTestRowHeight+repeatTestGap)*repeatTestColumns {
		t.Fatalf("clicked row %d above the visible window", want)
	}
	if h.actionCalls != 1 || len(h.actionArgs) != 1 || h.actionArgs[0].Int != want {
		t.Fatalf("click picked %v (calls %d), want row %d", h.actionArgs, h.actionCalls, want)
	}
}
