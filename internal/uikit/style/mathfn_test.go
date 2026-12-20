package style_test

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	mathTestViewportW  = 200
	mathTestViewportH  = 100
	mathTestRuns       = 100
	mathWantWidth      = 88
	mathWantHeight     = 30
	mathWantMargin     = 9
	mathWantMin        = 8
	mathWantMax        = 40
	mathWantClamp      = 10
	mathWantVmin       = 10
	mathWantVmax       = 20
	mathZeroAdvance    = 7
	mathXHeight        = 9
	mathWantChWidth    = 14
	mathWantExHeight   = 27
	mathWantChExMargin = 16
)

type mathTestMeasurer struct{}

func (mathTestMeasurer) Measure(font style.FontKey, text string, _ float32) (float32, float32) {
	if text == "0" {
		return mathZeroAdvance, font.Size
	}
	return 0, font.Size
}
func (mathTestMeasurer) MinContent(font style.FontKey, _ string) float32 { return 0 }
func (mathTestMeasurer) LineHeight(font style.FontKey) float32           { return font.Size }
func (mathTestMeasurer) GlyphSize(_ style.FontKey, text string) (float32, float32, bool) {
	if text == "x" {
		return mathZeroAdvance, mathXHeight, true
	}
	return mathZeroAdvance, mathXHeight, text == "0"
}

func TestFullCalcPrecedenceAndLayout(t *testing.T) {
	sheet := mustCompile(t, `.math {
		width: calc(50% - 20px + 5px * 2 - 6px / 3);
		height: calc((10px + 5px) * 2);
		margin-left: calc(var(--step) * 2 + 1px);
		--step: 4px;
	}`)
	node := style.NodeInfo{Tag: "div", Classes: []string{"math"}, WindowWidth: mathTestViewportW, WindowHeight: mathTestViewportH}
	child := resolveSelectorNode(sheet, node)
	root := resolveSelectorNode(sheet, style.NodeInfo{Tag: "div"})
	tree := layout.Tree{Boxes: []layout.Box{{Style: &root, Kids: []int32{1}}, {Style: &child}}}
	viewport := layout.Rect{W: mathTestViewportW, H: mathTestViewportH}
	layout.Layout(&tree, viewport, mathTestMeasurer{}, nil)
	if got := tree.Boxes[1].Out.W; got != mathWantWidth {
		t.Errorf("calc width = %v, want 88", got)
	}
	if got := tree.Boxes[1].Out.H; got != mathWantHeight {
		t.Errorf("nested calc height = %v, want 30", got)
	}
	if got := tree.Boxes[1].Out.X; got != mathWantMargin {
		t.Errorf("var() calc margin = %v, want 9", got)
	}
}

func TestMinMaxClampAndViewportUnits(t *testing.T) {
	sheet := mustCompile(t, `.math {
		width: min(10px, calc(5px * 2), 8px);
		height: max(10vw, 20vw);
		min-width: clamp(10px, 5px, 20px);
		max-width: 10vmin;
		margin-top: 10vmax;
	}`)
	got := resolveSelectorNode(sheet, style.NodeInfo{Tag: "div", Classes: []string{"math"}, WindowWidth: mathTestViewportW, WindowHeight: mathTestViewportH})
	if got.Width.Value != mathWantMin || got.Height.Value != mathWantMax || got.MinW.Value != mathWantClamp || got.MaxW.Value != mathWantVmin || got.Margin[0].Value != mathWantVmax {
		t.Fatalf("math values = width %+v height %+v min %+v max %+v margin %+v", got.Width, got.Height, got.MinW, got.MaxW, got.Margin[0])
	}
}

func TestCalcWarmResolveDoesNotAllocate(t *testing.T) {
	sheet := mustCompile(t, `.math { width: calc(50% - 20px + 5px * 2 - 6px / 3); }`)
	node := style.NodeInfo{Tag: "div", Classes: []string{"math"}}
	candidates := sheet.Candidates(node, nil)
	var vars style.Vars
	var computed style.Computed
	resolve := func() { sheet.Resolve(candidates, node, 0, nil, &vars, &computed) }
	resolve()
	if allocs := testing.AllocsPerRun(mathTestRuns, resolve); allocs != 0 {
		t.Fatalf("warm calc resolve allocated %v times", allocs)
	}
}

func TestFontRelativeUnitsUseGlyphMetrics(t *testing.T) {
	sheet := mustCompile(t, `.math { width: 2ch; height: 3ex; margin-left: calc(1ch + 1ex); }`)
	child := resolveSelectorNode(sheet, style.NodeInfo{Tag: "div", Classes: []string{"math"}})
	root := resolveSelectorNode(sheet, style.NodeInfo{Tag: "div"})
	tree := layout.Tree{Boxes: []layout.Box{{Style: &root, Kids: []int32{1}}, {Style: &child}}}
	layout.Layout(&tree, layout.Rect{W: mathTestViewportW, H: mathTestViewportH}, mathTestMeasurer{}, nil)
	if got := tree.Boxes[1].Out.W; got != mathWantChWidth {
		t.Errorf("ch width = %v, want %v", got, mathWantChWidth)
	}
	if got := tree.Boxes[1].Out.H; got != mathWantExHeight {
		t.Errorf("ex height = %v, want %v", got, mathWantExHeight)
	}
	if got := tree.Boxes[1].Out.X; got != mathWantChExMargin {
		t.Errorf("ch+ex margin = %v, want %v", got, mathWantChExMargin)
	}
}
