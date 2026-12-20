package style_test

import (
	"strings"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	testShadowX          = 1
	testShadowY          = 2
	testShadowBlur       = 3
	testShadowSpread     = 4
	testShadowInsetX     = 5
	testShadowInsetY     = 6
	testGradientStops    = 2
	testGradientLayers   = 2
	testFeatureAllocRuns = 100
	testGradientCentre   = 50
	testGradientEnd      = 100
	testLayerCap         = 17
)

func TestBoxShadowCascadeSupportsListsAndInset(t *testing.T) {
	sheet := mustCompile(t, `.a {
		color: #112233;
		box-shadow: 1px 2px 3px 4px #ff000080, inset 5px 6px currentcolor;
	}`)
	got := resolveTestNode(sheet, style.NodeInfo{Tag: "div", Classes: []string{"a"}}, nil, nil)
	if len(got.Shadows) != 2 {
		t.Fatalf("shadows = %d, want 2: %+v", len(got.Shadows), got.Shadows)
	}
	outer := got.Shadows[0]
	if outer.OffsetX.Value != testShadowX || outer.OffsetY.Value != testShadowY || outer.Blur.Value != testShadowBlur || outer.Spread.Value != testShadowSpread {
		t.Errorf("outer lengths = %+v", outer)
	}
	if outer.Color != (style.Color{R: 0xff, A: 0x80}) || outer.Inset {
		t.Errorf("outer colour/inset = %+v, %v", outer.Color, outer.Inset)
	}
	inset := got.Shadows[1]
	if !inset.Inset || inset.OffsetX.Value != testShadowInsetX || inset.OffsetY.Value != testShadowInsetY {
		t.Errorf("inset = %+v", inset)
	}
	if inset.Color != got.Color {
		t.Errorf("currentcolor shadow = %+v, want %+v", inset.Color, got.Color)
	}
	negativeSheet := mustCompile(t, `.negative { box-shadow: 0 0 0 -1px red; }`)
	negative := resolveTestNode(negativeSheet, style.NodeInfo{Tag: "div", Classes: []string{"negative"}}, nil, nil)
	if len(negative.Shadows) != 1 || negative.Shadows[0].Spread.Value != -1 {
		t.Errorf("negative spread = %+v, want -1px", negative.Shadows)
	}
}

func TestGradientBackgroundLayersAndStops(t *testing.T) {
	sheet := mustCompile(t, `.a { background-image: linear-gradient(90deg, #ff0000 0%, #0000ff 100%), radial-gradient(circle closest-side at 25% 75%, #00ff00, #000000); }`)
	got := resolveTestNode(sheet, style.NodeInfo{Tag: "div", Classes: []string{"a"}}, nil, nil)
	if len(got.Background.Layers) != testGradientLayers {
		t.Fatalf("background layers = %d, want 2", len(got.Background.Layers))
	}
	linear := got.Background.Layers[0].Gradient
	if linear == nil || linear.Kind != style.GradientLinear || len(linear.Stops) != testGradientStops {
		t.Fatalf("linear gradient = %+v", linear)
	}
	if linear.Stops[1].Position != 1 || !linear.Stops[1].Percent {
		t.Errorf("last linear stop = %+v", linear.Stops[1])
	}
	radial := got.Background.Layers[1].Gradient
	if radial == nil || radial.Kind != style.GradientRadial || radial.Shape != style.GradientCircle || radial.Size != style.GradientClosestSide {
		t.Fatalf("radial gradient = %+v", radial)
	}
	if radial.Position[0].Value != 25 || radial.Position[1].Value != 75 {
		t.Errorf("radial position = %+v", radial.Position)
	}
}

func TestBackgroundLonghandsSurviveLayerCountChanges(t *testing.T) {
	sheet := mustCompile(t, `.a {
		background-size: 10px 20px, 30px 40px;
		background-image: linear-gradient(red, blue);
		background-image: linear-gradient(red, blue), linear-gradient(green, black);
	}`)
	got := resolveTestNode(sheet, style.NodeInfo{Tag: "div", Classes: []string{"a"}}, nil, nil)
	if got.Background.LayerCount != testGradientLayers || len(got.Background.Layers) != testGradientLayers {
		t.Fatalf("active/stored layers = %d/%d, want 2/2", got.Background.LayerCount, len(got.Background.Layers))
	}
	second := got.Background.Layers[1]
	if second.Size[0].Value != 30 || second.Size[1].Value != 40 {
		t.Errorf("second layer size = %+v, want 30px 40px", second.Size)
	}
}

func TestPseudoElementContentAndDisplay(t *testing.T) {
	sheet := mustCompile(t, `.a::before { content: "[" attr(title) "]"; color: #ff0000; }`)
	node := style.NodeInfo{Tag: "div", Pseudo: "before", Classes: []string{"a"}, Attrs: []theme.Attr{{Name: "title", Value: "hint"}}}
	got := resolveTestNode(sheet, node, nil, nil)
	if got.Display != style.DisplayInline {
		t.Errorf("pseudo display = %v, want inline", got.Display)
	}
	if len(got.Content) != 3 || got.Content[0].Text != "[" || !got.Content[1].IsAttr || got.Content[1].Attr != "title" || got.Content[2].Text != "]" {
		t.Errorf("content = %+v", got.Content)
	}
	withoutContent := resolveTestNode(sheet, style.NodeInfo{Tag: "div", Pseudo: "after", Classes: []string{"a"}}, nil, nil)
	if withoutContent.Display != style.DisplayNone {
		t.Errorf("pseudo without content display = %v, want none", withoutContent.Display)
	}
}

func TestStickyPositionCascades(t *testing.T) {
	sheet := mustCompile(t, `.a { position: sticky; top: 10px; }`)
	got := resolveTestNode(sheet, style.NodeInfo{Tag: "div", Classes: []string{"a"}}, nil, nil)
	if got.Position != style.PositionSticky || got.Inset[0].Value != 10 {
		t.Errorf("sticky style = %+v", got)
	}
}

func TestContainCascades(t *testing.T) {
	tests := []struct {
		source string
		want   style.Contain
	}{
		{`.a { contain: none; }`, 0},
		{`.a { contain: layout; }`, style.ContainLayout},
		{`.a { contain: paint; }`, style.ContainPaint},
		{`.a { contain: size; }`, style.ContainSize},
		{`.a { contain: inline-size; }`, style.ContainInlineSize},
		{`.a { contain: content; }`, style.ContainContent},
		{`.a { contain: strict; }`, style.ContainStrict},
		{`.a { contain: layout paint size inline-size; }`, style.ContainLayout | style.ContainPaint | style.ContainSize | style.ContainInlineSize},
	}
	for _, test := range tests {
		sheet := mustCompile(t, test.source)
		got := resolveTestNode(sheet, style.NodeInfo{Tag: "div", Classes: []string{"a"}}, nil, nil).Contain
		if got != test.want {
			t.Errorf("Contain(%q) = %v, want %v", test.source, got, test.want)
		}
	}
}

func TestRadialGradientKeywordPositions(t *testing.T) {
	sheet := mustCompile(t, `
		.top { background-image: radial-gradient(circle at top, red, blue); }
		.corner { background-image: radial-gradient(circle at bottom right, red, blue); }
	`)
	top := resolveTestNode(sheet, style.NodeInfo{Tag: "div", Classes: []string{"top"}}, nil, nil).Background.Layers[0].Gradient
	if top.Position[0].Value != testGradientCentre || top.Position[1].Value != 0 {
		t.Errorf("at top position = %+v, want 50%% 0%%", top.Position)
	}
	corner := resolveTestNode(sheet, style.NodeInfo{Tag: "div", Classes: []string{"corner"}}, nil, nil).Background.Layers[0].Gradient
	if corner.Position[0].Value != testGradientEnd || corner.Position[1].Value != testGradientEnd {
		t.Errorf("at bottom right position = %+v, want 100%% 100%%", corner.Position)
	}
}

func TestUnsupportedCSSFormsGiveLoadNotices(t *testing.T) {
	tests := []struct{ source, want string }{
		{`.a { background: linear-gradient(var(--angle), red, blue); }`, "var() inside a gradient"},
		{`.a { background: radial-gradient(circle 10px at center, red, blue); }`, "unsupported radial-gradient"},
		{`.a::before { content: counter(item); }`, "counter() in content is not supported"},
		{`.a { box-shadow: calc(1px + 2px) 0; }`, "calc() in a static shadow is not supported"},
		{`.a { background-image: ` + strings.Repeat("none,", testLayerCap) + `none; }`, "maxBackgroundLayers"},
		{`.a { transition: flex-basis 100ms; }`, "interpolation for flex-basis is not supported"},
		{`.a { transition-property: grid-template-columns; }`, "interpolation for grid-template-columns is not supported"},
		{`@keyframes glow { from { background: linear-gradient(red, blue); } to { background: linear-gradient(blue, red); } } .a { animation: glow 100ms; }`, "gradient interpolation is not supported"},
		{`.a { transition: color var(--duration); }`, "transition var() cannot be validated for interpolation"},
	}
	for _, test := range tests {
		_, _, problems := compileTestSheets(t, test.source)
		found := false
		for _, problem := range problems {
			found = found || problem.Kind == theme.ProblemNotice && strings.Contains(problem.Msg, test.want)
		}
		if !found {
			t.Errorf("Compile(%q) problems = %v, want notice containing %q", test.source, problems, test.want)
		}
	}
}

func TestDiscreteTransitionNeedsNoInterpolationNotice(t *testing.T) {
	_, _, problems := compileTestSheets(t, `.a { transition: display 100ms; }`)
	if len(problems) != 0 {
		t.Fatalf("discrete transition problems = %v, want none", problems)
	}
}

func TestTransitionAllNeedsNoInterpolationNotice(t *testing.T) {
	_, _, problems := compileTestSheets(t, `.a { transition: all 100ms; }`)
	if len(problems) != 0 {
		t.Fatalf("transition all problems = %v, want none", problems)
	}
}

func TestNewComputedValuesReuseWarmStorage(t *testing.T) {
	sheet := mustCompile(t, `.a {
		box-shadow: 1px 2px 3px #ff0000, inset 4px 5px #00ff00;
		background-image: linear-gradient(red, blue), radial-gradient(circle, #00ff00, #000000);
		border-image-source: url("x.png"); border-image-width: 2px; border-image-outset: 1px;
	}
	.a::before { content: "a" attr(title) "b"; }`)
	node := style.NodeInfo{Tag: "div", Pseudo: "before", Classes: []string{"a"}, Attrs: []theme.Attr{{Name: "title", Value: "x"}}}
	candidates := sheet.Candidates(node, nil)
	var vars style.Vars
	var out style.Computed
	sheet.Resolve(candidates, node, 0, nil, &vars, &out)
	if allocs := testing.AllocsPerRun(testFeatureAllocRuns, func() {
		sheet.Resolve(candidates, node, 0, nil, &vars, &out)
	}); allocs != 0 {
		t.Fatalf("warm feature Resolve allocated %v times per call", allocs)
	}
}
