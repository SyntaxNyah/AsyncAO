package layout_test

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	sharedText          = "shared words wrap across lines"
	sharedTextWidth     = 80
	sharedTextHeight    = 40
	sharedViewportW     = 200
	sharedViewportH     = 100
	sharedTextOneBox    = 1
	sharedTextTwoBoxes  = 2
	sharedNarrowWidth   = 160
	sharedTextAllocRuns = 100
)

type sharedCountingMeasurer struct {
	measureCalls int
	lineCalls    int
}

func (m *sharedCountingMeasurer) Measure(font style.FontKey, text string, wrap float32) (float32, float32) {
	m.measureCalls++
	return testTextWidth(font, text), testMeasurer{}.LineHeight(font)
}

func (m *sharedCountingMeasurer) MinContent(font style.FontKey, text string) float32 {
	m.measureCalls++
	return testMeasurer{}.MinContent(font, text)
}

func (m *sharedCountingMeasurer) LineHeight(font style.FontKey) float32 {
	m.lineCalls++
	return testMeasurer{}.LineHeight(font)
}

func sharedTextTree(count int) layout.Tree {
	styles := make([]style.Computed, count+1)
	boxes := make([]layout.Box, count+1)
	styles[0] = testComputed()
	boxes[0].Style = &styles[0]
	for index := 1; index <= count; index++ {
		styles[index] = testComputed()
		styles[index].Width = style.Length{Value: sharedTextWidth, Unit: style.Px}
		styles[index].Height = style.Length{Value: sharedTextHeight, Unit: style.Px}
		boxes[index].Style = &styles[index]
		boxes[index].Text = sharedText
		boxes[0].Kids = append(boxes[0].Kids, int32(index))
	}
	return layout.Tree{Boxes: boxes}
}

func TestSharedTextWarmAllocs(t *testing.T) {
	measurer := &sharedCountingMeasurer{}
	tree := sharedTextTree(sharedTextTwoBoxes)
	viewport := layout.Rect{W: sharedViewportW, H: sharedViewportH}
	run := func() {
		viewport.W = sharedViewportW
		layout.Layout(&tree, viewport, measurer, nil)
		viewport.W = sharedNarrowWidth
		layout.Layout(&tree, viewport, measurer, nil)
	}
	run()
	if allocs := testing.AllocsPerRun(sharedTextAllocRuns, run); allocs != 0 {
		t.Fatalf("warm shared text layouts allocated %v times", allocs)
	}
}

func TestSharedTextMeasuresAndWrapsIdenticalBoxesOnce(t *testing.T) {
	oneMeasurer := &sharedCountingMeasurer{}
	one := sharedTextTree(sharedTextOneBox)
	layout.Layout(&one, layout.Rect{W: sharedViewportW, H: sharedViewportH}, oneMeasurer, nil)
	twoMeasurer := &sharedCountingMeasurer{}
	two := sharedTextTree(sharedTextTwoBoxes)
	layout.Layout(&two, layout.Rect{W: sharedViewportW, H: sharedViewportH}, twoMeasurer, nil)
	if twoMeasurer.measureCalls != oneMeasurer.measureCalls {
		t.Fatalf("identical second box added measure calls: one box %d, two boxes %d", oneMeasurer.measureCalls, twoMeasurer.measureCalls)
	}
	if twoMeasurer.lineCalls != oneMeasurer.lineCalls {
		t.Fatalf("identical second box added line-height calls: one box %d, two boxes %d", oneMeasurer.lineCalls, twoMeasurer.lineCalls)
	}
	first, second := two.Boxes[1], two.Boxes[2]
	if len(first.Lines) != len(second.Lines) {
		t.Fatalf("line counts differ: %d and %d", len(first.Lines), len(second.Lines))
	}
	for index := range first.Lines {
		a, b := first.Lines[index], second.Lines[index]
		if a.Text != b.Text || a.Out.W != b.Out.W || a.Out.H != b.Out.H || a.Width != b.Width || a.Height != b.Height {
			t.Errorf("line %d differs: first %+v, second %+v", index, a, b)
		}
	}
}
