package uikit

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	containTestBoundFont   = 11
	containTestSiblingFont = 17
	containTestChangedText = "changed changed changed"
	containTestWrappedA    = "aa aa aa"
	containTestWrappedB    = "bb bb bb"
)

const containTestMarkup = `<screen name="about"><div id="page"><div id="container"><div id="bound">{label}</div></div><div id="sibling">sibling</div></div></screen>`

const containTestCSS = `
#page { width: 400px; height: 200px; }
#container { width: 120px; height: 80px; }
#bound { width: 40px; font-size: 11px; }
#sibling { width: 80px; height: 20px; font-size: 17px; }
`

type containTestMeasurer struct {
	bound   int
	sibling int
}

func (m *containTestMeasurer) count(font style.FontKey) {
	switch font.Size {
	case containTestBoundFont:
		m.bound++
	case containTestSiblingFont:
		m.sibling++
	}
}

func (m *containTestMeasurer) Measure(font style.FontKey, text string, wrap float32) (float32, float32) {
	m.count(font)
	return paintMeasurer{}.Measure(font, text, wrap)
}

func (m *containTestMeasurer) MinContent(font style.FontKey, text string) float32 {
	m.count(font)
	return paintMeasurer{}.MinContent(font, text)
}

func (m *containTestMeasurer) LineHeight(font style.FontKey) float32 {
	return paintMeasurer{}.LineHeight(font)
}

func TestContainStopsBindingLayoutAtBoundary(t *testing.T) {
	declarations := []string{
		"",
		"contain: layout;",
		"contain: paint;",
		"contain: size;",
		"contain: inline-size;",
		"contain: content;",
		"contain: strict;",
	}
	for _, declaration := range declarations {
		t.Run(declaration, func(t *testing.T) {
			measurer := &containTestMeasurer{}
			h := newScreenHarness(t, containTestMarkup, containTestCSS+"#container { "+declaration+" }", nil, measurer)
			before, ok := h.instance.RectForID("sibling")
			if !ok {
				t.Fatal("sibling rectangle missing")
			}
			measurer.bound, measurer.sibling = 0, 0
			h.text = containTestChangedText
			h.begin()
			after, ok := h.instance.RectForID("sibling")
			if !ok || before != after {
				t.Fatalf("sibling rectangle changed from %+v to %+v", before, after)
			}
			if measurer.bound == 0 {
				t.Fatal("contained text was not laid out")
			}
			if measurer.sibling != 0 {
				t.Fatalf("sibling was measured %d times outside the boundary", measurer.sibling)
			}
		})
	}
}

func TestStrictContainKeepsAutoHeightIndependentOfContents(t *testing.T) {
	measurer := &containTestMeasurer{}
	css := `
#page { width: 400px; height: 200px; }
#container { width: 120px; contain: strict; }
#bound { width: 40px; font-size: 11px; }
#sibling { width: 80px; height: 20px; font-size: 17px; }
`
	h := newScreenHarness(t, containTestMarkup, css, nil, measurer)
	before, ok := h.instance.RectForID("container")
	if !ok || before.H != 0 {
		t.Fatalf("strict container height = %+v, want zero", before)
	}
	siblingBefore, _ := h.instance.RectForID("sibling")
	measurer.bound, measurer.sibling = 0, 0
	h.text = containTestChangedText
	h.begin()
	after, _ := h.instance.RectForID("container")
	siblingAfter, _ := h.instance.RectForID("sibling")
	if after.H != 0 || siblingBefore != siblingAfter {
		t.Fatalf("strict container or sibling moved: container %+v -> %+v, sibling %+v -> %+v", before, after, siblingBefore, siblingAfter)
	}
	if measurer.bound == 0 || measurer.sibling != 0 {
		t.Fatalf("measurement counts bound=%d sibling=%d, want bound>0 and sibling=0", measurer.bound, measurer.sibling)
	}
}

func TestEqualSizeWrappedTextStopsPropagation(t *testing.T) {
	measurer := &containTestMeasurer{}
	css := `
#page { width: 400px; height: 200px; }
#container { width: 120px; }
#bound { width: 40px; font-size: 11px; }
#sibling { width: 80px; height: 20px; font-size: 17px; }
`
	h := newScreenHarness(t, containTestMarkup, css, nil, measurer)
	h.text = containTestWrappedA
	h.begin()
	before, _ := h.instance.RectForID("sibling")
	measurer.bound, measurer.sibling = 0, 0
	h.text = containTestWrappedB
	h.begin()
	after, _ := h.instance.RectForID("sibling")
	if before != after || measurer.bound == 0 || measurer.sibling != 0 {
		t.Fatalf("equal-size wrap: sibling %+v -> %+v, bound=%d sibling measurements=%d", before, after, measurer.bound, measurer.sibling)
	}
	h.text = containTestChangedText + " " + containTestChangedText
	measurer.bound, measurer.sibling = 0, 0
	h.begin()
	different, _ := h.instance.RectForID("sibling")
	if after == different {
		t.Fatal("different-size wrapped text did not relayout its sibling")
	}
}

func TestInlineSizeContainAllowsBlockGrowth(t *testing.T) {
	measurer := &containTestMeasurer{}
	css := `
#page { width: 400px; height: 200px; }
#container { width: 120px; contain: inline-size; }
#bound { width: 40px; font-size: 11px; }
#sibling { width: 80px; height: 20px; font-size: 17px; }
`
	h := newScreenHarness(t, containTestMarkup, css, nil, measurer)
	h.text = containTestWrappedA
	h.begin()
	before, _ := h.instance.RectForID("sibling")
	h.text = containTestChangedText + " " + containTestChangedText
	h.begin()
	after, _ := h.instance.RectForID("sibling")
	if before == after {
		t.Fatal("inline-size containment suppressed block-axis growth")
	}
}

var _ layout.TextMeasurer = (*containTestMeasurer)(nil)
