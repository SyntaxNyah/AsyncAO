package uikit

import (
	"image"
	"image/color"
	"image/draw"
	"testing"
	"unicode/utf8"
	"unsafe"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	paintTestFontSize         = 16
	paintTestLineHeight       = 1.25
	paintTestCharWidth        = 0.5
	paintTestViewportW        = 120
	paintTestViewportH        = 100
	paintTestBoxSize          = 20
	paintTestScroll           = 20
	paintTestAllocRuns        = 100
	paintTestBytesPerPixel    = 4
	paintTestChannelTolerance = 1
	paintTestSampleX          = 5
	paintTestSecondY          = 25
	paintTestOutsideY         = 50
	paintTestInsideY          = 10
	paintTestImageSize        = 2
	paintTestNestedChannel    = 64
	paintTestChildChannel     = 128
	paintTestHalfOpacity      = 0.5
	paintTestFractionX        = 0.4
	paintTestFractionNext     = 1.4
	paintTestFractionW        = 1
	paintTestFractionScale    = 150
	paintTestTopZ             = 1
	paintTestUnit             = 1
	paintTestSharedPixel      = 2
	paintTestSecondPixel      = 3
	paintTestFractionCanvasW  = 3
	paintTestNineSourceSize   = 3
	paintTestNineDestSize     = 9
	paintTestNineSlice        = 1
	paintTestNineCenter       = 4
	paintTestNineLast         = 8
	paintTestTileDestSize     = 4
	paintTestTileLast         = 3
	paintTestFlipScale        = -1
)

type paintMeasurer struct{}

func (paintMeasurer) Measure(font style.FontKey, text string, _ float32) (float32, float32) {
	return float32(utf8.RuneCountInString(text)) * paintTestCharWidth * font.Size, paintMeasurer{}.LineHeight(font)
}

func (paintMeasurer) MinContent(font style.FontKey, text string) float32 {
	widest := 0
	for len(text) > 0 {
		word := text
		for len(word) > 0 && word[0] != ' ' {
			_, size := utf8.DecodeRuneInString(word)
			word = word[size:]
		}
		widest = max(widest, utf8.RuneCountInString(text[:len(text)-len(word)]))
		text = word
		for len(text) > 0 && text[0] == ' ' {
			text = text[1:]
		}
	}
	return float32(widest) * paintTestCharWidth * font.Size
}

func (paintMeasurer) LineHeight(font style.FontKey) float32 { return font.Size * paintTestLineHeight }

type fontSourceFunc func(style.FontKey, string) *ttf.Font

func (f fontSourceFunc) Face(font style.FontKey, text string) *ttf.Font { return f(font, text) }

func resolvedPaintStyle(t *testing.T) style.Computed {
	t.Helper()
	sheet, problems := style.Compile(nil, style.Scopes{})
	if len(problems) != 0 {
		t.Fatalf("compile empty sheet: %v", problems)
	}
	var computed style.Computed
	sheet.Resolve(nil, style.NodeInfo{Tag: "div"}, 0, nil, nil, &computed)
	computed.Font.Size = paintTestFontSize
	return computed
}

func fixedPaintBox(computed *style.Computed, size float32) {
	computed.Width = style.Length{Value: size, Unit: style.Px}
	computed.Height = style.Length{Value: size, Unit: style.Px}
}

func TestOpacityMultipliesChildren(t *testing.T) {
	c := drawnCtx(t)
	c.Scale.SetUI(DefaultScalePct)
	rootStyle := resolvedPaintStyle(t)
	rootStyle.Display = style.DisplayFlex
	rootStyle.Flex.Direction = style.FlexColumn
	rootStyle.Flex.Align = style.AlignStart
	rootStyle.Opacity = paintTestHalfOpacity
	firstStyle := resolvedPaintStyle(t)
	fixedPaintBox(&firstStyle, paintTestBoxSize)
	firstStyle.Opacity = paintTestHalfOpacity
	firstStyle.Background.Color = style.Color{R: alphaOpaque, A: alphaOpaque}
	secondStyle := resolvedPaintStyle(t)
	fixedPaintBox(&secondStyle, paintTestBoxSize)
	secondStyle.Background.Color = style.Color{G: alphaOpaque, A: alphaOpaque}
	tree := layout.Tree{Boxes: []layout.Box{
		{Style: &rootStyle, Kids: []int32{1, 2}},
		{Style: &firstStyle},
		{Style: &secondStyle},
	}}
	layout.Layout(&tree, layout.Rect{W: paintTestViewportW, H: paintTestViewportH}, paintMeasurer{}, nil)
	var list DrawList
	if !list.Build(&tree, nil) {
		t.Fatal("build paint list")
	}
	_ = c.Ren.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
	_ = c.Ren.SetDrawColor(0, 0, 0, alphaOpaque)
	_ = c.Ren.Clear()
	NewPainter(c, nil, nil).Paint(&list)
	first := readPaintPixel(t, c.Ren, paintTestSampleX, paintTestSampleX)
	second := readPaintPixel(t, c.Ren, paintTestSampleX, paintTestSecondY)
	assertPaintChannel(t, "nested red", first[0], paintTestNestedChannel)
	assertPaintChannel(t, "child green", second[1], paintTestChildChannel)
	list.setValues(1, PaintValues{Fields: PaintValueOpacity, Opacity: 1})
	_ = c.Ren.Clear()
	NewPainter(c, nil, nil).Paint(&list)
	animated := readPaintPixel(t, c.Ren, paintTestSampleX, paintTestSampleX)
	assertPaintChannel(t, "animated child opacity", animated[0], paintTestChildChannel)
}

func TestPaintAnimatedTextReusesTextures(t *testing.T) {
	c := drawnCtx(t)
	c.Scale.SetUI(DefaultScalePct)
	list := DrawList{
		Ops: []DrawOp{{Kind: DrawText, Rect: layout.Rect{W: paintTestViewportW, H: paintTestBoxSize},
			Color: style.Color{R: alphaOpaque, G: alphaOpaque, B: alphaOpaque, A: alphaOpaque}}},
		Texts:  []PaintText{{Text: "Opacity", Font: style.FontKey{Size: paintTestFontSize}}},
		values: make([]PaintValues, 1),
	}
	painter := NewPainter(c, nil, fontSourceFunc(func(_ style.FontKey, text string) *ttf.Font {
		return c.Fonts.ChromeFaceFor(text)
	}))
	states := [...]PaintValues{
		{Fields: PaintValueOpacity, Opacity: paintTestHalfOpacity},
		{Fields: PaintValueOpacity, Opacity: 1},
		{Fields: PaintValueText, Text: style.Color{R: alphaOpaque, A: alphaOpaque}},
		{Fields: PaintValueText, Text: style.Color{G: alphaOpaque, A: alphaOpaque}},
	}
	for _, state := range states {
		list.setValues(0, state)
		painter.Paint(&list)
	}
	before := c.Ren.TextureStats
	allocs := testing.AllocsPerRun(paintTestAllocRuns, func() {
		for _, state := range states {
			list.setValues(0, state)
			painter.Paint(&list)
		}
	})
	if allocs != 0 {
		t.Fatalf("animated text paint allocated %v times", allocs)
	}
	if after := c.Ren.TextureStats; after != before {
		t.Fatalf("animated text changed texture work from %+v to %+v", before, after)
	}
}

func TestClipHidesScrolledHit(t *testing.T) {
	rootStyle := resolvedPaintStyle(t)
	rootStyle.Overflow = style.OverflowScroll
	buttonStyle := resolvedPaintStyle(t)
	buttonStyle.Width = style.Length{Value: paintTestViewportW, Unit: style.Px}
	buttonStyle.Height = style.Length{Value: paintTestViewportH, Unit: style.Px}
	buttonStyle.Background.Color = style.Color{B: alphaOpaque, A: alphaOpaque}
	tree := layout.Tree{Boxes: []layout.Box{
		{Style: &rootStyle, Kids: []int32{1}},
		{Style: &buttonStyle},
	}}
	scroll := make(layout.Scroll, len(tree.Boxes))
	scroll[0].Y = paintTestScroll
	layout.Layout(&tree, layout.Rect{W: paintTestViewportW, H: paintTestBoxSize * 2}, paintMeasurer{}, scroll)
	var list DrawList
	if !list.Build(&tree, nil) {
		t.Fatal("build paint list")
	}
	clicked := false
	click := func(y float32) {
		node, ok := list.HitTest(layout.Point{X: paintTestSampleX, Y: y})
		if ok && node == 1 {
			clicked = true
		}
	}
	click(paintTestOutsideY)
	if clicked {
		t.Fatal("a button scrolled outside the clip received a click")
	}
	click(paintTestInsideY)
	if !clicked {
		t.Fatal("the visible part of the button did not receive a click")
	}
}

func TestPaintAllocs(t *testing.T) {
	c := drawnCtx(t)
	c.Scale.SetUI(DefaultScalePct)
	fixture := buildAboutPaintFixture(t)
	var list DrawList
	if !list.Build(&fixture.tree, fixture.nodes) {
		t.Fatal("build About paint list")
	}
	fonts := fontSourceFunc(func(_ style.FontKey, text string) *ttf.Font { return c.Fonts.ChromeFaceFor(text) })
	store := uploadPaintTestImage(t, c.Ren, ThemeImageKey(theme.DefaultThemeName, "images/mayo.png"))
	images := NewTextureImages(store, nil)
	painter := NewPainter(c, images, fonts)
	painter.Paint(&list) // warm label and round-mask caches
	allocs := testing.AllocsPerRun(paintTestAllocRuns, func() { painter.Paint(&list) })
	if allocs != 0 {
		t.Fatalf("warm About paint allocated %v times per frame", allocs)
	}
}

func TestPaintRoundsEdgesNotSizes(t *testing.T) {
	c := drawnCtx(t)
	c.Scale.SetUI(paintTestFractionScale)
	rootStyle := resolvedPaintStyle(t)
	greenStyle := resolvedPaintStyle(t)
	greenStyle.Background.Color = style.Color{G: alphaOpaque, A: alphaOpaque}
	redStyle := resolvedPaintStyle(t)
	redStyle.Background.Color = style.Color{R: alphaOpaque, A: alphaOpaque}
	redStyle.ZIndex = paintTestTopZ
	greenRect := layout.Rect{X: paintTestFractionNext, W: paintTestFractionW, H: paintTestUnit}
	redRect := layout.Rect{X: paintTestFractionX, W: paintTestFractionW, H: paintTestUnit}
	tree := layout.Tree{Boxes: []layout.Box{
		{Style: &rootStyle, Kids: []int32{2, 1}, Out: layout.Rect{W: paintTestFractionCanvasW, H: paintTestUnit}},
		{Style: &greenStyle, Out: greenRect},
		{Style: &redStyle, Out: redRect},
	}}
	var list DrawList
	if !list.Build(&tree, nil) {
		t.Fatal("build paint list")
	}
	_ = c.Ren.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
	_ = c.Ren.SetDrawColor(0, 0, 0, alphaOpaque)
	_ = c.Ren.Clear()
	NewPainter(c, nil, nil).Paint(&list)
	assertPaintChannel(t, "before the first edge", readPaintPixel(t, c.Ren, 0, 0)[0], 0)
	assertPaintChannel(t, "first rounded edge", readPaintPixel(t, c.Ren, paintTestUnit, 0)[0], alphaOpaque)
	assertPaintChannel(t, "shared edge has no gap", readPaintPixel(t, c.Ren, paintTestSharedPixel, 0)[1], alphaOpaque)
	assertPaintChannel(t, "second rounded edge", readPaintPixel(t, c.Ren, paintTestSecondPixel, 0)[1], alphaOpaque)
}

func TestPaintImageArrival(t *testing.T) {
	c := drawnCtx(t)
	c.Scale.SetUI(DefaultScalePct)
	rootStyle := resolvedPaintStyle(t)
	out := layout.Rect{W: paintTestImageSize, H: paintTestImageSize}
	tree := layout.Tree{Boxes: []layout.Box{{Style: &rootStyle, Out: out, Content: out, Clip: out}}}
	key := ThemeImageKey(theme.DefaultThemeName, "images/mayo.png")
	nodes := []PaintNode{{Image: key}}
	var list DrawList
	if !list.Build(&tree, nodes) {
		t.Fatal("build paint list")
	}
	store := newPaintTestStore(t, c.Ren)
	images := NewTextureImages(store, nil)
	painter := NewPainter(c, images, nil)
	EnsureWakeEvent()
	drainPaintWake()
	_ = c.Ren.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
	_ = c.Ren.SetDrawColor(0, 0, 0, alphaOpaque)
	_ = c.Ren.Clear()
	painter.Paint(&list)
	assertPaintChannel(t, "image not ready", readPaintPixel(t, c.Ren, 0, 0)[0], 0)
	uploadPaintTestPage(t, store, key)
	images.ImageArrived()
	if !drainPaintWake() {
		t.Fatal("image arrival did not wake the frame loop")
	}
	_ = c.Ren.Clear()
	painter.Paint(&list)
	assertPaintChannel(t, "image arrived", readPaintPixel(t, c.Ren, 0, 0)[0], alphaOpaque)
}

func TestPaintBackgroundImageDefaults(t *testing.T) {
	c := drawnCtx(t)
	c.Scale.SetUI(DefaultScalePct)
	rootStyle := resolvedPaintStyle(t)
	key := ThemeImageKey(theme.DefaultThemeName, "images/background.png")
	rootStyle.Background.Layers = []style.BackgroundLayer{{Image: key, Size: [2]style.Length{{Unit: style.Auto}, {Unit: style.Auto}}}}
	rootStyle.Background.LayerCount = 1
	tree := layout.Tree{Boxes: []layout.Box{{Style: &rootStyle}}}
	layout.Layout(&tree, layout.Rect{W: paintTestImageSize, H: paintTestImageSize}, paintMeasurer{}, nil)
	var list DrawList
	if !list.Build(&tree, nil) {
		t.Fatal("build paint list")
	}
	store := uploadPaintTestImage(t, c.Ren, key)
	_ = c.Ren.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
	_ = c.Ren.SetDrawColor(0, 0, 0, alphaOpaque)
	_ = c.Ren.Clear()
	NewPainter(c, NewTextureImages(store, nil), nil).Paint(&list)
	assertPaintChannel(t, "default background size", readPaintPixel(t, c.Ren, 0, 0)[0], alphaOpaque)
}

func TestPaintNineSlice(t *testing.T) {
	c := drawnCtx(t)
	c.Scale.SetUI(DefaultScalePct)
	rootStyle := resolvedPaintStyle(t)
	key := ThemeImageKey(theme.DefaultThemeName, "images/panel.png")
	rootStyle.BorderImage.Source = key
	rootStyle.BorderImage.Slice = style.Insets{
		Top: paintTestNineSlice, Right: paintTestNineSlice, Bottom: paintTestNineSlice, Left: paintTestNineSlice,
	}
	rootStyle.BorderImage.Fill = true
	tree := layout.Tree{Boxes: []layout.Box{{Style: &rootStyle}}}
	layout.Layout(&tree, layout.Rect{W: paintTestNineDestSize, H: paintTestNineDestSize}, paintMeasurer{}, nil)
	var list DrawList
	if !list.Build(&tree, nil) {
		t.Fatal("build paint list")
	}
	red := color.RGBA{R: alphaOpaque, A: alphaOpaque}
	green := color.RGBA{G: alphaOpaque, A: alphaOpaque}
	yellow := color.RGBA{R: alphaOpaque, G: alphaOpaque, A: alphaOpaque}
	blue := color.RGBA{B: alphaOpaque, A: alphaOpaque}
	colors := [paintTestNineSourceSize][paintTestNineSourceSize]color.RGBA{
		{red, green, red},
		{yellow, blue, yellow},
		{red, green, red},
	}
	pixels := image.NewRGBA(image.Rect(0, 0, paintTestNineSourceSize, paintTestNineSourceSize))
	for y := 0; y < paintTestNineSourceSize; y++ {
		for x := 0; x < paintTestNineSourceSize; x++ {
			pixels.SetRGBA(x, y, colors[y][x])
		}
	}
	store := newPaintTestStore(t, c.Ren)
	uploadPaintTestPixels(t, store, key, pixels)
	_ = c.Ren.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
	_ = c.Ren.SetDrawColor(0, 0, 0, alphaOpaque)
	_ = c.Ren.Clear()
	NewPainter(c, NewTextureImages(store, nil), nil).Paint(&list)
	assertPaintChannel(t, "nine-slice corner", readPaintPixel(t, c.Ren, 0, 0)[0], alphaOpaque)
	assertPaintChannel(t, "nine-slice top edge", readPaintPixel(t, c.Ren, paintTestNineCenter, 0)[1], alphaOpaque)
	assertPaintChannel(t, "nine-slice left edge", readPaintPixel(t, c.Ren, 0, paintTestNineCenter)[0], alphaOpaque)
	assertPaintChannel(t, "nine-slice centre", readPaintPixel(t, c.Ren, paintTestNineCenter, paintTestNineCenter)[2], alphaOpaque)
	assertPaintChannel(t, "nine-slice last corner", readPaintPixel(t, c.Ren, paintTestNineLast, paintTestNineLast)[0], alphaOpaque)
}

func TestPaintTiledBackground(t *testing.T) {
	c := drawnCtx(t)
	c.Scale.SetUI(DefaultScalePct)
	rootStyle := resolvedPaintStyle(t)
	key := ThemeImageKey(theme.DefaultThemeName, "images/tile.png")
	rootStyle.Background.Layers = []style.BackgroundLayer{{Image: key, Size: [2]style.Length{{Unit: style.Auto}, {Unit: style.Auto}}}}
	rootStyle.Background.LayerCount = 1
	tree := layout.Tree{Boxes: []layout.Box{{Style: &rootStyle}}}
	layout.Layout(&tree, layout.Rect{W: paintTestTileDestSize, H: paintTestTileDestSize}, paintMeasurer{}, nil)
	var list DrawList
	if !list.Build(&tree, nil) {
		t.Fatal("build paint list")
	}
	pixels := image.NewRGBA(image.Rect(0, 0, paintTestImageSize, paintTestImageSize))
	pixels.SetRGBA(0, 0, color.RGBA{R: alphaOpaque, A: alphaOpaque})
	pixels.SetRGBA(paintTestUnit, 0, color.RGBA{G: alphaOpaque, A: alphaOpaque})
	pixels.SetRGBA(0, paintTestUnit, color.RGBA{B: alphaOpaque, A: alphaOpaque})
	pixels.SetRGBA(paintTestUnit, paintTestUnit, color.RGBA{R: alphaOpaque, G: alphaOpaque, A: alphaOpaque})
	store := newPaintTestStore(t, c.Ren)
	uploadPaintTestPixels(t, store, key, pixels)
	_ = c.Ren.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
	_ = c.Ren.SetDrawColor(0, 0, 0, alphaOpaque)
	_ = c.Ren.Clear()
	NewPainter(c, NewTextureImages(store, nil), nil).Paint(&list)
	assertPaintChannel(t, "tile origin", readPaintPixel(t, c.Ren, 0, 0)[0], alphaOpaque)
	assertPaintChannel(t, "tile right neighbour", readPaintPixel(t, c.Ren, paintTestUnit, 0)[1], alphaOpaque)
	assertPaintChannel(t, "tile horizontal repeat", readPaintPixel(t, c.Ren, paintTestSharedPixel, 0)[0], alphaOpaque)
	assertPaintChannel(t, "tile first row repeats vertically", readPaintPixel(t, c.Ren, 0, paintTestSharedPixel)[0], alphaOpaque)
	assertPaintChannel(t, "tile vertical repeat", readPaintPixel(t, c.Ren, 0, paintTestTileLast)[2], alphaOpaque)
	assertPaintChannel(t, "tile diagonal repeat", readPaintPixel(t, c.Ren, paintTestTileLast, paintTestTileLast)[0], alphaOpaque)
}

func TestPaintNegativeScaleFlipsImage(t *testing.T) {
	c := drawnCtx(t)
	c.Scale.SetUI(DefaultScalePct)
	rootStyle := resolvedPaintStyle(t)
	rootStyle.Scale = [2]float32{paintTestFlipScale, 1}
	out := layout.Rect{W: paintTestImageSize, H: paintTestUnit}
	tree := layout.Tree{Boxes: []layout.Box{{Style: &rootStyle, Out: out, Content: out, Clip: out}}}
	key := ThemeImageKey(theme.DefaultThemeName, "images/flip.png")
	nodes := []PaintNode{{Image: key}}
	var list DrawList
	if !list.Build(&tree, nodes) {
		t.Fatal("build paint list")
	}
	pixels := image.NewRGBA(image.Rect(0, 0, paintTestImageSize, paintTestUnit))
	pixels.SetRGBA(0, 0, color.RGBA{R: alphaOpaque, A: alphaOpaque})
	pixels.SetRGBA(paintTestUnit, 0, color.RGBA{B: alphaOpaque, A: alphaOpaque})
	store := newPaintTestStore(t, c.Ren)
	uploadPaintTestPixels(t, store, key, pixels)
	_ = c.Ren.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
	_ = c.Ren.SetDrawColor(0, 0, 0, alphaOpaque)
	_ = c.Ren.Clear()
	NewPainter(c, NewTextureImages(store, nil), nil).Paint(&list)
	assertPaintChannel(t, "flipped left pixel", readPaintPixel(t, c.Ren, 0, 0)[2], alphaOpaque)
	assertPaintChannel(t, "flipped right pixel", readPaintPixel(t, c.Ren, paintTestUnit, 0)[0], alphaOpaque)
}

func drainPaintWake() bool {
	woke := false
	for event := sdl.PollEvent(); event != nil; event = sdl.PollEvent() {
		if IsWakeEvent(event) {
			woke = true
		}
	}
	return woke
}

func newPaintTestStore(t *testing.T, ren *sdl.Renderer) *render.TextureStore {
	t.Helper()
	store, err := render.NewTextureStoreBudget(ren, 0)
	if err != nil {
		t.Fatalf("NewTextureStoreBudget: %v", err)
	}
	t.Cleanup(func() {
		store.Purge()
		store.DrainDestroyQueue()
	})
	return store
}

func uploadPaintTestImage(t *testing.T, ren *sdl.Renderer, key string) *render.TextureStore {
	t.Helper()
	store := newPaintTestStore(t, ren)
	uploadPaintTestPage(t, store, key)
	return store
}

func uploadPaintTestPage(t *testing.T, store *render.TextureStore, key string) {
	t.Helper()
	pixels := image.NewRGBA(image.Rect(0, 0, paintTestImageSize, paintTestImageSize))
	white := image.NewUniform(color.RGBA{R: alphaOpaque, G: alphaOpaque, B: alphaOpaque, A: alphaOpaque})
	draw.Draw(pixels, pixels.Bounds(), white, image.Point{}, draw.Src)
	uploadPaintTestPixels(t, store, key, pixels)
}

func uploadPaintTestPixels(t *testing.T, store *render.TextureStore, key string, pixels *image.RGBA) {
	t.Helper()
	decoded := &assets.Decoded{
		Frames: []*image.RGBA{pixels}, Width: pixels.Bounds().Dx(), Height: pixels.Bounds().Dy(), Opaque: true,
	}
	if err := store.Upload(key, decoded); err != nil {
		t.Fatalf("Upload(%s): %v", key, err)
	}
}

func readPaintPixel(t *testing.T, ren *sdl.Renderer, x, y int32) [paintTestBytesPerPixel]byte {
	t.Helper()
	var pixel [paintTestBytesPerPixel]byte
	rect := sdl.Rect{X: x, Y: y, W: paintTestUnit, H: paintTestUnit}
	if err := ren.ReadPixels(&rect, uint32(sdl.PIXELFORMAT_ABGR8888), unsafe.Pointer(&pixel[0]), paintTestBytesPerPixel); err != nil {
		t.Skipf("ReadPixels: %v", err)
	}
	return pixel
}

func TestRoundRectTransparentFillLeavesInterior(t *testing.T) {
	const (
		boxSize      = 20
		boxRadius    = 4
		borderWidth  = 2
		borderAlpha  = 128
		centre       = 10
		greenChannel = 0xff
	)
	c := drawnCtx(t)
	_ = c.Ren.SetDrawBlendMode(sdl.BLENDMODE_NONE)
	_ = c.Ren.SetDrawColor(0, greenChannel, 0, alphaOpaque)
	_ = c.Ren.Clear()
	c.Draw.RoundRect(sdl.Rect{W: boxSize, H: boxSize}, boxRadius, borderWidth, sdl.Color{},
		sdl.Color{R: alphaOpaque, A: borderAlpha})
	pixel := readPaintPixel(t, c.Ren, centre, centre)
	assertPaintChannel(t, "rounded border interior green", pixel[1], greenChannel)
	assertPaintChannel(t, "rounded border interior red", pixel[0], 0)
	edge := readPaintPixel(t, c.Ren, centre, 0)
	if edge[0] == 0 {
		t.Error("rounded border edge was not painted")
	}
}

func assertPaintChannel(t *testing.T, name string, got byte, want int) {
	t.Helper()
	difference := int(got) - want
	if difference < 0 {
		difference = -difference
	}
	if difference > paintTestChannelTolerance {
		t.Errorf("%s channel = %d, want %d", name, got, want)
	}
}
