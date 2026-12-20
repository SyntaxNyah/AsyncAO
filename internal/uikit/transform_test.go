package uikit

import (
	"math"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	transformTestSize              = 100
	transformTestShortH            = 20
	transformTestX                 = 10
	transformTestY                 = 20
	transformTestCenter            = 50
	transformTestFar               = 90
	transformTestTranslated        = 12
	transformTestScaledTranslation = 22
	transformTestDouble            = 2
	transformTestTolerance         = 0.001
)

func transformedTestPoint(t *testing.T, declaration string, x, y float32) (float32, float32) {
	t.Helper()
	sheet, problems := theme.ReadCSS("transform.css", []byte(`.x { transform-origin: 0 0; `+declaration+" }"))
	if len(problems) != 0 {
		t.Fatalf("ReadCSS: %v", problems)
	}
	compiled, problems := style.Compile([]*theme.Sheet{sheet}, style.Scopes{})
	if len(problems) != 0 {
		t.Fatalf("Compile: %v", problems)
	}
	info := style.NodeInfo{Tag: "div", Classes: []string{"x"}, WindowWidth: transformTestSize, WindowHeight: transformTestSize}
	var computed style.Computed
	candidates := compiled.Candidates(info, nil)
	compiled.Resolve(candidates, info, 0, nil, nil, &computed)
	tree := layout.Tree{Boxes: []layout.Box{{Style: &computed}}}
	layout.Layout(&tree, layout.Rect{W: transformTestSize, H: transformTestSize}, paintMeasurer{}, nil)
	return tree.Boxes[0].Transform.Apply(x, y)
}

func assertTransformPoint(t *testing.T, declaration string, x, y, wantX, wantY float32) {
	t.Helper()
	gotX, gotY := transformedTestPoint(t, declaration, x, y)
	if math.Abs(float64(gotX-wantX)) > transformTestTolerance || math.Abs(float64(gotY-wantY)) > transformTestTolerance {
		t.Errorf("%s: point(%v, %v) = (%v, %v), want (%v, %v)", declaration, x, y, gotX, gotY, wantX, wantY)
	}
}

func TestTransformFunctions(t *testing.T) {
	tests := []struct {
		name        string
		declaration string
		x, y        float32
		wantX       float32
		wantY       float32
	}{
		{name: "translate", declaration: "transform: translate(10px, 20px)", x: 3, y: 4, wantX: 13, wantY: 24},
		{name: "translateX", declaration: "transform: translateX(10px)", x: 3, y: 4, wantX: 13, wantY: 4},
		{name: "translateY", declaration: "transform: translateY(20px)", x: 3, y: 4, wantX: 3, wantY: 24},
		{name: "scale", declaration: "transform: scale(2, 3)", x: 3, y: 4, wantX: 6, wantY: 12},
		{name: "scaleX", declaration: "transform: scaleX(2)", x: 3, y: 4, wantX: 6, wantY: 4},
		{name: "scaleY", declaration: "transform: scaleY(3)", x: 3, y: 4, wantX: 3, wantY: 12},
		{name: "rotate", declaration: "transform: rotate(90deg)", x: 10, y: 0, wantX: 0, wantY: 10},
		{name: "skew", declaration: "transform: skew(45deg, 0deg)", x: 10, y: 20, wantX: 30, wantY: 20},
		{name: "skewX", declaration: "transform: skewX(45deg)", x: 10, y: 20, wantX: 30, wantY: 20},
		{name: "skewY", declaration: "transform: skewY(45deg)", x: 10, y: 20, wantX: 10, wantY: 30},
		{name: "matrix", declaration: "transform: matrix(1, 2, 3, 4, 5, 6)", x: 10, y: 20, wantX: 75, wantY: 106},
		{name: "percent translate", declaration: "transform: translate(10%, 20%)", x: 3, y: 4, wantX: 13, wantY: 24},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertTransformPoint(t, test.declaration, test.x, test.y, test.wantX, test.wantY)
		})
	}
}

func TestTransformAngleUnits(t *testing.T) {
	for _, declaration := range []string{"transform: rotate(100grad)", "transform: rotate(1.570796rad)", "transform: rotate(0.25turn)"} {
		assertTransformPoint(t, declaration, transformTestX, 0, 0, transformTestX)
	}
}

func TestTransformCompositionOrder(t *testing.T) {
	assertTransformPoint(t, "transform: translate(10px, 0px) scale(2, 2)", 1, 1, transformTestTranslated, transformTestDouble)
	assertTransformPoint(t, "transform: scale(2, 2) translate(10px, 0px)", 1, 1, transformTestScaledTranslation, transformTestDouble)
}

func TestTransformOrigin(t *testing.T) {
	sheet, problems := theme.ReadCSS("origin.css", []byte(`.x { transform: rotate(90deg); transform-origin: 10px 10px; }`))
	if len(problems) != 0 {
		t.Fatal(problems)
	}
	compiled, problems := style.Compile([]*theme.Sheet{sheet}, style.Scopes{})
	if len(problems) != 0 {
		t.Fatal(problems)
	}
	info := style.NodeInfo{Tag: "div", Classes: []string{"x"}}
	var computed style.Computed
	compiled.Resolve(compiled.Candidates(info, nil), info, 0, nil, nil, &computed)
	tree := layout.Tree{Boxes: []layout.Box{{Style: &computed}}}
	layout.Layout(&tree, layout.Rect{W: transformTestSize, H: transformTestSize}, paintMeasurer{}, nil)
	box := tree.Boxes[0]
	matrix := style.Translation(box.TransformOrigin.X, box.TransformOrigin.Y).Multiply(box.Transform).
		Multiply(style.Translation(-box.TransformOrigin.X, -box.TransformOrigin.Y))
	x, y := matrix.Apply(transformTestY, transformTestX)
	if math.Abs(float64(x-transformTestX)) > transformTestTolerance || math.Abs(float64(y-transformTestY)) > transformTestTolerance {
		t.Fatalf("origin point = (%v, %v), want (%v, %v)", x, y, transformTestX, transformTestY)
	}
}

func TestTransformHitTestUsesInverse(t *testing.T) {
	sheet, problems := theme.ReadCSS("hit.css", []byte(`.x { transform: rotate(90deg); background: #ff0000; }`))
	if len(problems) != 0 {
		t.Fatal(problems)
	}
	compiled, problems := style.Compile([]*theme.Sheet{sheet}, style.Scopes{})
	if len(problems) != 0 {
		t.Fatal(problems)
	}
	info := style.NodeInfo{Tag: "div", Classes: []string{"x"}}
	var computed style.Computed
	compiled.Resolve(compiled.Candidates(info, nil), info, 0, nil, nil, &computed)
	tree := layout.Tree{Boxes: []layout.Box{{Style: &computed}}}
	layout.Layout(&tree, layout.Rect{W: transformTestSize, H: transformTestShortH}, paintMeasurer{}, nil)
	var list DrawList
	if !list.Build(&tree, nil) {
		t.Fatal("build draw list")
	}
	if _, ok := list.HitTest(layout.Point{X: transformTestCenter, Y: transformTestCenter}); !ok {
		t.Fatal("rotated content was not hit at its transformed point")
	}
	if _, ok := list.HitTest(layout.Point{X: transformTestFar, Y: transformTestX}); ok {
		t.Fatal("hit test used the untransformed box")
	}
}

func TestPainterUsesAffineGeometry(t *testing.T) {
	c := drawnCtx(t)
	sheet, problems := theme.ReadCSS("paint.css", []byte(`.x { transform: rotate(90deg); background: #ff0000; }`))
	if len(problems) != 0 {
		t.Fatal(problems)
	}
	compiled, problems := style.Compile([]*theme.Sheet{sheet}, style.Scopes{})
	if len(problems) != 0 {
		t.Fatal(problems)
	}
	info := style.NodeInfo{Tag: "div", Classes: []string{"x"}}
	var computed style.Computed
	compiled.Resolve(compiled.Candidates(info, nil), info, 0, nil, nil, &computed)
	tree := layout.Tree{Boxes: []layout.Box{{Style: &computed}}}
	layout.Layout(&tree, layout.Rect{W: transformTestShortH, H: transformTestX}, paintMeasurer{}, nil)
	var list DrawList
	if !list.Build(&tree, nil) {
		t.Fatal("build draw list")
	}
	_ = c.Ren.SetDrawColor(0, 0, 0, alphaOpaque)
	_ = c.Ren.Clear()
	NewPainter(c, nil, nil).Paint(&list)
	pixel := readPaintPixel(t, c.Ren, transformTestX, transformTestX)
	assertPaintChannel(t, "rotated fill", pixel[0], alphaOpaque)
}

func TestTransformOriginKeywords(t *testing.T) {
	sheet, problems := theme.ReadCSS("keywords.css", []byte(`.x { transform-origin: top left; }`))
	if len(problems) != 0 {
		t.Fatal(problems)
	}
	compiled, problems := style.Compile([]*theme.Sheet{sheet}, style.Scopes{})
	if len(problems) != 0 {
		t.Fatal(problems)
	}
	info := style.NodeInfo{Tag: "div", Classes: []string{"x"}}
	var computed style.Computed
	compiled.Resolve(compiled.Candidates(info, nil), info, 0, nil, nil, &computed)
	if computed.TransformOrigin[0].Value != 0 || computed.TransformOrigin[1].Value != 0 ||
		computed.TransformOrigin[0].Unit != style.Percent || computed.TransformOrigin[1].Unit != style.Percent {
		t.Fatalf("keyword origin = %v", computed.TransformOrigin)
	}
}

func TestUnknownTransformFunctionIsProblem(t *testing.T) {
	sheet, problems := theme.ReadCSS("unknown.css", []byte(`.x { transform: matrix3d(1, 0, 0, 0); }`))
	if len(problems) != 0 {
		t.Fatal(problems)
	}
	_, problems = style.Compile([]*theme.Sheet{sheet}, style.Scopes{})
	if len(problems) == 0 {
		t.Fatal("unknown transform function was accepted")
	}
}
