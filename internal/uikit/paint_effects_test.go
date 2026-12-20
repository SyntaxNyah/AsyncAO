package uikit

import (
	"testing"
	"unsafe"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	effectTestLinearW          = 2
	effectTestLinearH          = 1
	effectTestRepeatW          = 4
	effectTestRadialSize       = 3
	effectTestRoundSize        = 8
	effectTestRoundCentre      = 4
	effectTestRadialCornerRed  = 15
	effectTestRadialCornerBlue = 240
	effectTestShadowCanvas     = 6
	effectTestRedQuarter       = 64
	effectTestRedThreeQuarter  = 191
	effectTestBlueQuarter      = 64
	effectTestBlueThreeQuarter = 191
	effectTestHalfChannel      = 128
	effectTestAllocRuns        = 20
	effectTestCentre           = 1
)

func effectTestStyle(t *testing.T, source string) style.Computed {
	t.Helper()
	parsed, problems := theme.ReadCSS("effect.css", []byte(source))
	if len(problems) != 0 {
		t.Fatalf("ReadCSS: %v", problems)
	}
	sheet, problems := style.Compile([]*theme.Sheet{parsed}, style.Scopes{})
	if len(problems) != 0 {
		t.Fatalf("Compile: %v", problems)
	}
	node := style.NodeInfo{Tag: "div", Classes: []string{"box"}}
	var out style.Computed
	sheet.Resolve(sheet.Candidates(node, nil), node, 0, nil, nil, &out)
	return out
}

func effectTestTree(t *testing.T, source string, child bool) *layout.Tree {
	t.Helper()
	root := effectTestStyle(t, "")
	if !child {
		root = effectTestStyle(t, source)
		return &layout.Tree{Boxes: []layout.Box{{Style: &root}}}
	}
	box := effectTestStyle(t, source)
	return &layout.Tree{Boxes: []layout.Box{{Style: &root, Kids: []int32{1}}, {Style: &box}}}
}

func effectTestPaint(t *testing.T, c *Ctx, tree *layout.Tree, viewport layout.Rect) (*DrawList, *Painter) {
	t.Helper()
	layout.Layout(tree, viewport, paintMeasurer{}, nil)
	var list DrawList
	if !list.Build(tree, nil) {
		t.Fatal("Build paint list")
	}
	painter := NewPainter(c, nil, nil)
	effectTestClear(c)
	painter.Paint(&list)
	return &list, painter
}

func effectTestClear(c *Ctx) {
	_ = c.Ren.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
	_ = c.Ren.SetDrawColor(0, 0, 0, alphaOpaque)
	_ = c.Ren.Clear()
}

func TestLinearGradientKnownPixelsAndWarmCache(t *testing.T) {
	c := drawnCtx(t)
	tree := effectTestTree(t, `div { background-image: linear-gradient(90deg, #ff0000 0%, #0000ff 100%); }`, false)
	list, painter := effectTestPaint(t, c, tree, layout.Rect{W: effectTestLinearW, H: effectTestLinearH})
	left := readPaintPixel(t, c.Ren, 0, 0)
	right := readPaintPixel(t, c.Ren, 1, 0)
	assertPaintChannel(t, "linear left red", left[0], effectTestRedThreeQuarter)
	assertPaintChannel(t, "linear left blue", left[2], effectTestBlueQuarter)
	assertPaintChannel(t, "linear right red", right[0], effectTestRedQuarter)
	assertPaintChannel(t, "linear right blue", right[2], effectTestBlueThreeQuarter)
	if len(c.Draw.effects.gradients.entries) != 1 {
		t.Fatalf("gradient cache entries = %d, want 1", len(c.Draw.effects.gradients.entries))
	}
	if allocs := testing.AllocsPerRun(effectTestAllocRuns, func() { painter.Paint(list) }); allocs != 0 {
		t.Errorf("warm gradient Paint allocated %v times per call", allocs)
	}
}

func TestRepeatingLinearGradientKnownPixels(t *testing.T) {
	c := drawnCtx(t)
	tree := effectTestTree(t, `div { background-image: repeating-linear-gradient(90deg, #ff0000 0px, #ff0000 1px, #0000ff 1px, #0000ff 2px); }`, false)
	effectTestPaint(t, c, tree, layout.Rect{W: effectTestRepeatW, H: effectTestLinearH})
	for x := int32(0); x < effectTestRepeatW; x++ {
		pixel := readPaintPixel(t, c.Ren, x, 0)
		wantRed := alphaOpaque
		wantBlue := 0
		if x%2 == 1 {
			wantRed, wantBlue = 0, alphaOpaque
		}
		assertPaintChannel(t, "repeating red", pixel[0], wantRed)
		assertPaintChannel(t, "repeating blue", pixel[2], wantBlue)
	}
}

func TestRepeatingGradientZeroPeriodUsesLastStop(t *testing.T) {
	c := drawnCtx(t)
	tree := effectTestTree(t, `div { background-image: repeating-linear-gradient(90deg, #ff0000 0px, #0000ff 0px); }`, false)
	effectTestPaint(t, c, tree, layout.Rect{W: effectTestLinearH, H: effectTestLinearH})
	pixel := readPaintPixel(t, c.Ren, 0, 0)
	assertPaintChannel(t, "zero period red", pixel[0], 0)
	assertPaintChannel(t, "zero period blue", pixel[2], alphaOpaque)
}

func TestRadialGradientKnownPixels(t *testing.T) {
	c := drawnCtx(t)
	tree := effectTestTree(t, `div { background-image: radial-gradient(circle closest-side at 50% 50%, #ff0000 0%, #0000ff 100%); }`, false)
	effectTestPaint(t, c, tree, layout.Rect{W: effectTestRadialSize, H: effectTestRadialSize})
	centre := readPaintPixel(t, c.Ren, effectTestCentre, effectTestCentre)
	corner := readPaintPixel(t, c.Ren, 0, 0)
	assertPaintChannel(t, "radial centre red", centre[0], alphaOpaque)
	assertPaintChannel(t, "radial centre blue", centre[2], 0)
	assertPaintChannel(t, "radial corner red", corner[0], effectTestRadialCornerRed)
	assertPaintChannel(t, "radial corner blue", corner[2], effectTestRadialCornerBlue)
}

func TestBackgroundGradientLayerOrder(t *testing.T) {
	c := drawnCtx(t)
	tree := effectTestTree(t, `div { background-image: linear-gradient(#ff000080, #ff000080), linear-gradient(#00ff00, #00ff00); }`, false)
	effectTestPaint(t, c, tree, layout.Rect{W: effectTestLinearH, H: effectTestLinearH})
	pixel := readPaintPixel(t, c.Ren, 0, 0)
	assertPaintChannel(t, "top translucent red", pixel[0], effectTestHalfChannel)
	assertPaintChannel(t, "bottom green", pixel[1], effectTestHalfChannel)
}

func TestGradientClippedByBorderRadius(t *testing.T) {
	c := drawnCtx(t)
	tree := effectTestTree(t, `div { border-radius: 4px; background-image: linear-gradient(#ff0000, #ff0000); }`, false)
	effectTestPaint(t, c, tree, layout.Rect{W: effectTestRoundSize, H: effectTestRoundSize})
	corner := readPaintPixel(t, c.Ren, 0, 0)
	centre := readPaintPixel(t, c.Ren, effectTestRoundCentre, effectTestRoundCentre)
	assertPaintChannel(t, "rounded corner red", corner[0], 0)
	assertPaintChannel(t, "rounded centre red", centre[0], alphaOpaque)
}

func TestBoxShadowPaintOrderAndInset(t *testing.T) {
	t.Run("outer order", func(t *testing.T) {
		c := drawnCtx(t)
		tree := effectTestTree(t, `.box { width: 2px; height: 2px; background: #0000ff; box-shadow: 1px 1px 0 #ff0000, 2px 2px 0 #00ff00; }`, true)
		effectTestPaint(t, c, tree, layout.Rect{W: effectTestShadowCanvas, H: effectTestShadowCanvas})
		assertPaintChannel(t, "first shadow on top", readPaintPixel(t, c.Ren, 2, 2)[0], alphaOpaque)
		assertPaintChannel(t, "second shadow behind", readPaintPixel(t, c.Ren, 3, 3)[1], alphaOpaque)
		assertPaintChannel(t, "background above outer shadow", readPaintPixel(t, c.Ren, 0, 0)[2], alphaOpaque)
	})
	t.Run("inset", func(t *testing.T) {
		c := drawnCtx(t)
		tree := effectTestTree(t, `.box { width: 2px; height: 2px; background: #0000ff; box-shadow: inset 1px 0 0 #ff0000; }`, true)
		effectTestPaint(t, c, tree, layout.Rect{W: effectTestShadowCanvas, H: effectTestShadowCanvas})
		assertPaintChannel(t, "inset left red", readPaintPixel(t, c.Ren, 0, 0)[0], alphaOpaque)
		assertPaintChannel(t, "inset interior blue", readPaintPixel(t, c.Ren, 1, 0)[2], alphaOpaque)
	})
	t.Run("positive inset spread", func(t *testing.T) {
		c := drawnCtx(t)
		tree := effectTestTree(t, `.box { width: 2px; height: 2px; background: #0000ff; box-shadow: inset 0 0 0 1px #ff0000; }`, true)
		effectTestPaint(t, c, tree, layout.Rect{W: effectTestShadowCanvas, H: effectTestShadowCanvas})
		assertPaintChannel(t, "spread fills collapsed cutout", readPaintPixel(t, c.Ren, 1, 1)[0], alphaOpaque)
	})
}

func TestBlurredShadowCacheReuseAndWarmAllocs(t *testing.T) {
	c := drawnCtx(t)
	tree := effectTestTree(t, `.box { width: 2px; height: 2px; box-shadow: 0 0 2px #ff0000; }`, true)
	list, painter := effectTestPaint(t, c, tree, layout.Rect{W: effectTestShadowCanvas, H: effectTestShadowCanvas})
	cache := &c.Draw.effects.shadows
	if len(cache.entries) != 1 {
		t.Fatalf("shadow cache entries = %d, want 1", len(cache.entries))
	}
	texture := cache.entries[0].tex
	effectTestClear(c)
	painter.Paint(list)
	if len(cache.entries) != 1 || cache.entries[0].tex != texture {
		t.Fatal("warm shadow paint re-blurred instead of reusing its texture")
	}
	if pixel := readPaintPixel(t, c.Ren, 2, 2); pixel[0] == 0 {
		t.Error("blurred outer shadow has no coverage outside the border box")
	}
	if allocs := testing.AllocsPerRun(effectTestAllocRuns, func() { painter.Paint(list) }); allocs != 0 {
		t.Errorf("warm shadow Paint allocated %v times per call", allocs)
	}
}

const (
	effectTestShadowWide    = 120
	effectTestShadowHigh    = 90
	effectTestShadowAtX     = 20
	effectTestShadowAtY     = 20
	effectTestShadowRadius  = 8
	effectTestShadowBlur    = 6
	effectTestShadowSpread  = 2
	effectTestShadowCanvasW = harnessW
	effectTestShadowCanvasH = harnessH
	// SDL rounds fractional geometry coverage differently from RenderCopy.
	effectTestFractionalChannelTolerance = 2
)

func readEffectTestPixels(t *testing.T, c *Ctx) []byte {
	t.Helper()
	pixels := make([]byte, effectTestShadowCanvasW*effectTestShadowCanvasH*paintTestBytesPerPixel)
	rect := sdl.Rect{W: effectTestShadowCanvasW, H: effectTestShadowCanvasH}
	_ = c.Ren.SetScale(1, 1)
	if err := c.Ren.ReadPixels(&rect, uint32(sdl.PIXELFORMAT_ABGR8888), unsafe.Pointer(&pixels[0]), effectTestShadowCanvasW*paintTestBytesPerPixel); err != nil {
		t.Fatalf("ReadPixels: %v", err)
	}
	return pixels
}

func assertShadowPixelsMatch(t *testing.T, want, got []byte) {
	t.Helper()
	assertShadowPixelsMatchTolerance(t, want, got, paintTestChannelTolerance)
}

func assertShadowPixelsMatchTolerance(t *testing.T, want, got []byte, tolerance int) {
	t.Helper()
	maxDifference, maxIndex := 0, -1
	for index := range want {
		difference := int(got[index]) - int(want[index])
		if difference < 0 {
			difference = -difference
		}
		if difference > maxDifference {
			maxDifference, maxIndex = difference, index
		}
	}
	if maxDifference > tolerance {
		pixel := maxIndex / paintTestBytesPerPixel
		t.Fatalf("max difference %d at x=%d y=%d channel=%d: got %d, full blur %d", maxDifference, pixel%effectTestShadowCanvasW, pixel/effectTestShadowCanvasW, maxIndex%paintTestBytesPerPixel, got[maxIndex], want[maxIndex])
	}
}

const (
	effectTestGeometryW        = 64
	effectTestGeometryH        = 1
	effectTestGeometryDiagonal = 16
)

func TestEffectCullingSkipsCacheWork(t *testing.T) {
	const (
		outsideX = 100
		outsideY = 100
		boxSize  = 20
		blur     = 4
		autoSize = -1
	)
	c := drawnCtx(t)
	gradient := &style.Gradient{Kind: style.GradientLinear, Direction: [2]float32{1, 0}, Stops: []style.GradientStop{
		{Color: style.Color{R: alphaOpaque, A: alphaOpaque}},
		{Color: style.Color{B: alphaOpaque, A: alphaOpaque}},
	}}
	list := &DrawList{Ops: []DrawOp{
		{Kind: DrawShadow, Rect: layout.Rect{X: outsideX, Y: outsideY, W: boxSize, H: boxSize}, Blur: blur, Color: style.Color{A: alphaOpaque}},
		{Kind: DrawGradient, Rect: layout.Rect{X: outsideX, Y: outsideY, W: boxSize, H: boxSize}, Gradient: gradient, BackgroundSize: layout.Point{X: autoSize, Y: autoSize}},
	}, window: layout.Rect{W: boxSize, H: boxSize}}
	NewPainter(c, nil, nil).Paint(list)
	if len(c.Draw.effects.shadows.entries) != 0 || len(c.Draw.effects.gradients.entries) != 0 {
		t.Fatal("offscreen effects populated their caches")
	}
}

func assertLinearGradientMatchesRaster(t *testing.T, source string, width, height int32) {
	t.Helper()
	c := drawnCtx(t)
	tree := effectTestTree(t, source, false)
	layout.Layout(tree, layout.Rect{W: float32(width), H: float32(height)}, paintMeasurer{}, nil)
	var list DrawList
	if !list.Build(tree, nil) {
		t.Fatal("Build paint list")
	}
	var op DrawOp
	for _, candidate := range list.Ops {
		if candidate.Kind == DrawGradient {
			op = candidate
		}
	}
	key, ok := makeGradientKey(op, 1)
	if !ok {
		t.Fatal("gradient key")
	}
	want := rasterGradient(op.Gradient, key)
	painter := NewPainter(c, nil, nil)
	effectTestClear(c)
	painter.Paint(&list)
	for y := int32(0); y < height; y++ {
		for x := int32(0); x < width; x++ {
			got := readPaintPixel(t, c.Ren, x, y)
			for channel := 0; channel < paintTestBytesPerPixel; channel++ {
				wantChannel := want[(int(y)*int(width)+int(x))*paintTestBytesPerPixel+channel]
				difference := int(got[channel]) - int(wantChannel)
				if difference < 0 {
					difference = -difference
				}
				if difference > paintTestChannelTolerance {
					t.Fatalf("x=%d y=%d channel=%d differs by %d: got %d, raster %d", x, y, channel, difference, got[channel], wantChannel)
				}
			}
		}
	}
	if allocs := testing.AllocsPerRun(effectTestAllocRuns, func() { painter.Paint(&list) }); allocs != 0 {
		t.Errorf("warm geometry gradient Paint allocated %v times per call", allocs)
	}
}

func TestLinearGradientGeometryMatchesRaster(t *testing.T) {
	assertLinearGradientMatchesRaster(t, `div { background-image: linear-gradient(90deg, #ff0000 0%, #0000ff 100%); }`, effectTestGeometryW, effectTestGeometryH)
}

func TestDiagonalLinearGradientGeometryMatchesRaster(t *testing.T) {
	assertLinearGradientMatchesRaster(t, `div { background-image: linear-gradient(45deg, #ff0000 0%, #0000ff 100%); }`, effectTestGeometryDiagonal, effectTestGeometryDiagonal)
}

func TestShadowNineSliceReusesTextureAcrossSizes(t *testing.T) {
	const sizeStep = 20
	c := drawnCtx(t)
	painter := NewPainter(c, nil, nil)
	op := DrawOp{
		Kind: DrawShadow, Rect: layout.Rect{X: effectTestShadowAtX, Y: effectTestShadowAtY, W: effectTestShadowWide, H: effectTestShadowHigh},
		Color: style.Color{R: 200, G: 100, B: 50, A: 180}, Radius: effectTestShadowRadius, Blur: effectTestShadowBlur,
	}
	list := func(op DrawOp) *DrawList {
		return &DrawList{Ops: []DrawOp{op}, window: layout.Rect{W: harnessW, H: harnessH}}
	}
	painter.Paint(list(op))
	second := op
	second.Rect.W += sizeStep
	second.Rect.H += sizeStep
	painter.Paint(list(second))
	if len(c.Draw.effects.shadows.entries) != 1 {
		t.Fatalf("shadow cache entries = %d, want one sliced entry", len(c.Draw.effects.shadows.entries))
	}
	texture := c.Draw.effects.shadows.entries[0].tex
	third := second
	third.Rect.W += sizeStep
	third.Rect.H += sizeStep
	painter.Paint(list(third))
	if len(c.Draw.effects.shadows.entries) != 1 || c.Draw.effects.shadows.entries[0].tex != texture {
		t.Fatal("different box sizes did not reuse the sliced shadow texture")
	}
	if allocs := testing.AllocsPerRun(effectTestAllocRuns, func() {
		painter.Paint(list(second))
		painter.Paint(list(third))
	}); allocs != 0 {
		t.Errorf("warm sized shadow Paint allocated %v times per call", allocs)
	}
}

func TestShadowNineSliceMatchesFullBlur(t *testing.T) {
	for _, test := range []struct {
		name   string
		inset  bool
		offset layout.Point
	}{
		{name: "outer"},
		{name: "inset", inset: true},
		{name: "inset offset", inset: true, offset: layout.Point{X: 7, Y: -5}},
	} {
		t.Run(test.name, func(t *testing.T) {
			op := DrawOp{
				Kind: DrawShadow, Rect: layout.Rect{X: effectTestShadowAtX, Y: effectTestShadowAtY, W: effectTestShadowWide, H: effectTestShadowHigh},
				Color: style.Color{R: 200, G: 100, B: 50, A: 180}, Radius: effectTestShadowRadius,
				Blur: effectTestShadowBlur, Spread: effectTestShadowSpread, Inset: test.inset, ShadowOffset: test.offset,
			}
			list := func(op DrawOp) *DrawList {
				return &DrawList{Ops: []DrawOp{op}, window: layout.Rect{W: harnessW, H: harnessH}}
			}
			var want []byte
			t.Run("full", func(t *testing.T) {
				c := drawnCtx(t)
				painter := NewPainter(c, nil, nil)
				painter.scale = 1
				painter.transform = identityPaintTransform()
				painter.opacity = 1
				c.Draw.device = true
				c.Draw.opacity = 1
				effectTestClear(c)
				painter.shadowFull(op)
				want = readEffectTestPixels(t, c)
			})
			t.Run("nine-slice", func(t *testing.T) {
				c := drawnCtx(t)
				effectTestClear(c)
				NewPainter(c, nil, nil).Paint(list(op))
				got := readEffectTestPixels(t, c)
				assertShadowPixelsMatch(t, want, got)
			})
		})
	}
}

func TestShadowFractionalScaleMatchesFullBlur(t *testing.T) {
	const scalePct = 135
	for _, test := range []struct {
		name      string
		inset     bool
		tolerance int
	}{
		{name: "outer", tolerance: effectTestFractionalChannelTolerance},
		{name: "inset", inset: true, tolerance: paintTestChannelTolerance},
	} {
		t.Run(test.name, func(t *testing.T) {
			op := DrawOp{
				Kind: DrawShadow, Rect: layout.Rect{X: 20.18518, Y: 20.3, W: 181, H: 104},
				Color: style.Color{R: 200, G: 100, B: 50, A: 180}, Radius: 12, Blur: 24, Inset: test.inset,
			}
			list := &DrawList{Ops: []DrawOp{op}, window: layout.Rect{W: harnessW, H: harnessH}}
			var want []byte
			t.Run("full", func(t *testing.T) {
				c := drawnCtx(t)
				c.Scale.SetUI(scalePct)
				painter := NewPainter(c, nil, nil)
				painter.scale = float32(scalePct) / percent
				painter.transform = identityPaintTransform()
				painter.opacity = 1
				c.Draw.device = true
				c.Draw.opacity = 1
				effectTestClear(c)
				painter.shadowFull(op)
				want = readEffectTestPixels(t, c)
			})
			t.Run("paint", func(t *testing.T) {
				c := drawnCtx(t)
				c.Scale.SetUI(scalePct)
				effectTestClear(c)
				NewPainter(c, nil, nil).Paint(list)
				got := readEffectTestPixels(t, c)
				assertShadowPixelsMatchTolerance(t, want, got, test.tolerance)
			})
		})
	}
}
