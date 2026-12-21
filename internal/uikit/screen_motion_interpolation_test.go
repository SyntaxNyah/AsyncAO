package uikit

import (
	"math"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

func TestMixedLengthTransitionsResolveAgainstCurrentBox(t *testing.T) {
	const (
		wideViewport   = 400
		viewportHeight = 240
	)
	tests := []struct {
		name      string
		from, to  string
		mid, wide float32
	}{
		{name: "mixed units", from: "10px", to: "50%", mid: 85, wide: 105},
		{name: "calculations", from: "calc(10px + 5%)", to: "calc(30px + 15%)", mid: 52, wide: 60},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h := newScreenHarness(t, `<screen name="about"><div id="x">A</div></screen>`, `
				#x { width: `+test.from+`; transition: width 100ms linear; }
				#x:hover { width: `+test.to+`; }
			`, nil, paintMeasurer{})
			origin := h.node("x")
			start := time.Unix(20, 0)
			h.hoverAt(start)
			h.beginAt(start.Add(motionTestHalf))
			if origin.computed.Width.Calc == nil || origin.computed.Width.Calc.Op != style.CalcInterpolate {
				t.Fatalf("midpoint width = %+v, want an interpolation calc", origin.computed.Width)
			}
			if got := h.instance.tree.Boxes[origin.box].Out.W; got != test.mid {
				t.Errorf("midpoint width = %v, want %v", got, test.mid)
			}
			h.ctx.Frame.Begin(frameHarnessDt)
			h.instance.BeginFrame(h.ctx, layout.Rect{W: wideViewport, H: viewportHeight}, render.PresentedTime(start.Add(motionTestHalf)))
			if got := h.instance.tree.Boxes[origin.box].Out.W; got != test.wide {
				t.Errorf("midpoint width after viewport change = %v, want %v", got, test.wide)
			}
		})
	}
}

func TestNonInterpolableLengthStaysDiscrete(t *testing.T) {
	const wantWidth = 20
	h := newScreenHarness(t, `<screen name="about"><div id="x">A</div></screen>`, `
		#x { width: auto; transition: width 100ms linear; }
		#x:hover { width: 20px; }
	`, nil, paintMeasurer{})
	origin := h.node("x")
	start := time.Unix(20, 0)
	h.hoverAt(start)
	h.beginAt(start.Add(motionTestQuarterDuration))
	if origin.computed.Width.Unit != style.Auto {
		t.Fatalf("quarter-point width = %+v, want auto", origin.computed.Width)
	}
	h.beginAt(start.Add(motionTestHalf))
	if origin.computed.Width.Unit != style.Px || origin.computed.Width.Value != wantWidth {
		t.Errorf("midpoint width = %+v, want 20px", origin.computed.Width)
	}
}

func TestMixedLengthAnimationUsesCalcInterpolation(t *testing.T) {
	h := newScreenHarness(t, `<screen name="about"><div id="x">A</div></screen>`, `
		@keyframes grow { from { width: 10px; } to { width: 50%; } }
		#x { width: 10px; animation: grow 100ms linear both; }
	`, nil, paintMeasurer{})
	h.beginAt(time.Unix(0, 0).Add(motionTestHalf))
	origin := h.node("x")
	if origin.computed.Width.Calc == nil || origin.computed.Width.Calc.Op != style.CalcInterpolate {
		t.Fatalf("midpoint width = %+v, want an interpolation calc", origin.computed.Width)
	}
	const want = 85
	if got := h.instance.tree.Boxes[origin.box].Out.W; got != want {
		t.Errorf("midpoint width = %v, want %v", got, want)
	}
}

func TestMismatchedTransformListsInterpolateMatrixParts(t *testing.T) {
	tests := []struct {
		name     string
		from, to string
		want     style.Matrix
	}{
		{name: "translate and scale", from: "translate(10px, 20px)", to: "scale(2, 3)", want: style.Matrix{A: 1.5, D: 2, E: 5, F: 10}},
		{name: "rotate and scale", from: "translate(0px)", to: "rotate(90deg) scale(2)", want: style.Matrix{A: 1.06066017, B: 1.06066017, C: -1.06066017, D: 1.06066017}},
		{name: "skew", from: "translate(0px)", to: "skewX(45deg)", want: style.Matrix{A: 1, C: 0.41421356, D: 1}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h := newScreenHarness(t, `<screen name="about"><div id="x">A</div></screen>`, `
				#x { width: 200px; height: 100px; background: #ffffff; transform: `+test.from+`; transition: transform 100ms linear; }
				#x:hover { transform: `+test.to+`; }
			`, nil, paintMeasurer{})
			origin := h.node("x")
			start := time.Unix(50, 0)
			hoverTransformAt(h, start)
			h.beginAt(start.Add(motionTestHalf))
			got := h.instance.tree.Boxes[origin.box].Transform
			const tolerance = 0.0001
			if math.Abs(float64(got.A-test.want.A)) > tolerance || math.Abs(float64(got.B-test.want.B)) > tolerance ||
				math.Abs(float64(got.C-test.want.C)) > tolerance || math.Abs(float64(got.D-test.want.D)) > tolerance ||
				math.Abs(float64(got.E-test.want.E)) > tolerance || math.Abs(float64(got.F-test.want.F)) > tolerance {
				t.Errorf("midpoint matrix = %+v, want %+v", got, test.want)
			}
		})
	}
}

func TestMismatchedTransformAnimationInterpolatesMatrixParts(t *testing.T) {
	h := newScreenHarness(t, `<screen name="about"><div id="x">A</div></screen>`, `
		@keyframes morph { from { transform: translate(10px, 20px); } to { transform: scale(2, 3); } }
		#x { width: 200px; height: 100px; animation: morph 100ms linear both; }
	`, nil, paintMeasurer{})
	h.beginAt(time.Unix(0, 0).Add(motionTestHalf))
	got := h.instance.tree.Boxes[h.node("x").box].Transform
	const (
		midScaleX = 1.5
		midScaleY = 2
		midX      = 5
		midY      = 10
		tolerance = 0.0001
	)
	if math.Abs(float64(got.A-midScaleX)) > tolerance || math.Abs(float64(got.D-midScaleY)) > tolerance ||
		math.Abs(float64(got.E-midX)) > tolerance || math.Abs(float64(got.F-midY)) > tolerance {
		t.Errorf("midpoint matrix = %+v, want scale(%v, %v) translate(%v, %v)", got, midScaleX, midScaleY, midX, midY)
	}
}

func hoverTransformAt(h *screenHarness, now time.Time) {
	const pointer = 50
	h.instance.HandleEvent(h.ctx, &sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: pointer, Y: pointer})
	h.beginAt(now)
}

func TestPrefixTransformListsInterpolatePerFunction(t *testing.T) {
	h := newScreenHarness(t, `<screen name="about"><div id="x">A</div></screen>`, `
		#x { width: 200px; height: 100px; background: #ffffff; transform: translate(10px) scale(2); transition: transform 100ms linear; }
		#x:hover { transform: translate(20px) scale(4) rotate(90deg); }
	`, nil, paintMeasurer{})
	origin := h.node("x")
	start := time.Unix(50, 0)
	hoverTransformAt(h, start)
	h.beginAt(start.Add(motionTestHalf))
	transforms := origin.computed.Transform
	if len(transforms) != 3 || transforms[0].Kind != style.TransformTranslate || transforms[1].Kind != style.TransformScale || transforms[2].Kind != style.TransformRotate {
		t.Fatalf("midpoint transforms = %+v, want translate, scale, rotate", transforms)
	}
	const (
		midTranslate = 15
		midScale     = 3
		tolerance    = 0.0001
	)
	if transforms[0].Lengths[0].Value != midTranslate || transforms[1].Numbers[0] != midScale || transforms[1].Numbers[1] != midScale {
		t.Errorf("midpoint translate/scale = %+v", transforms)
	}
	if want := float32(math.Atan(1)); math.Abs(float64(transforms[2].Numbers[0]-want)) > tolerance {
		t.Errorf("midpoint rotation = %v, want %v", transforms[2].Numbers[0], want)
	}
}

func TestMatchingTransformLengthsResolveAgainstBox(t *testing.T) {
	h := newScreenHarness(t, `<screen name="about"><div id="x">A</div></screen>`, `
		#x { width: 200px; height: 100px; background: #ffffff; transform: translate(10px, 20%); transition: transform 100ms linear; }
		#x:hover { transform: translate(30px, 60%); }
	`, nil, paintMeasurer{})
	origin := h.node("x")
	start := time.Unix(50, 0)
	hoverTransformAt(h, start)
	h.beginAt(start.Add(motionTestHalf))
	matrix := h.instance.tree.Boxes[origin.box].Transform
	const midX, midY = 20, 40
	if matrix.E != midX || matrix.F != midY {
		t.Errorf("midpoint translation = (%v, %v), want (%v, %v)", matrix.E, matrix.F, midX, midY)
	}
}
