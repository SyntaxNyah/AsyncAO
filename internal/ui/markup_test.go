package ui

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"
	"unsafe"

	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	markupTestWait          = 10 * time.Second
	markupTestPollGap       = time.Millisecond
	markupTestDirMode       = 0o755
	markupTestFileMode      = 0o644
	markupTestFontSize      = 24
	markupTestAllocRuns     = 20
	markupTestWindowW       = 320
	markupTestWindowH       = 240
	markupTestBytesPerPixel = 4
	markupTestTextX         = 10
	markupTestTextY         = 10
	markupTestTextW         = 200
	markupTestTextH         = 40
	markupTestImageWidth    = themeMediaMaxEdgePx * 2
	markupTestImageHeight   = 2
	markupTestImageWantH    = 1
	markupTestTinyImageSize = 1
)

const markupTestLayout = `<!doctype html>
<html><head><title>Fixture</title><meta name="format" content="2"></head>
<body><screen name="about"><img src="images/pixel.png"></screen></body></html>`

func TestMarkupFontSourceMeasuresAndRastersFixtureFont(t *testing.T) {
	ctx := drawnCtx(t, nil)
	services, _ := newMarkupTestServices(t, ctx, nil, "", nil, nil)
	key := style.FontKey{Family: "OpenDyslexic", Size: markupTestFontSize}
	const text = "Fixture text"
	waitMarkupFace(t, ctx, services, key, text)

	width, height := services.Measure(key, text, -1)
	if width <= 0 || height <= 0 {
		t.Fatalf("Measure = %v x %v, want positive metrics", width, height)
	}
	if got := services.LineHeight(key); got <= 0 {
		t.Fatalf("LineHeight = %v, want positive", got)
	}

	list := uikit.DrawList{
		Ops: []uikit.DrawOp{{Kind: uikit.DrawText, Rect: layout.Rect{
			X: markupTestTextX, Y: markupTestTextY, W: markupTestTextW, H: markupTestTextH,
		}, Color: style.Color{R: 0xff, G: 0xff, B: 0xff, A: 0xff}}},
		Texts: []uikit.PaintText{{Text: text, Font: key}},
	}
	painter := uikit.NewPainter(ctx, nil, services)
	_ = paintMarkupTextWhenReady(t, ctx, painter, &list)

	if allocs := testing.AllocsPerRun(markupTestAllocRuns, func() { painter.Paint(&list) }); allocs != 0 {
		t.Errorf("warm markup paint allocated %v times per frame", allocs)
	}
	_, _ = services.Measure(key, text, -1)
	if allocs := testing.AllocsPerRun(markupTestAllocRuns, func() {
		_, _ = services.Measure(key, text, -1)
		_ = services.LineHeight(key)
		services.Poll()
	}); allocs != 0 {
		t.Errorf("warm markup measurement and polling allocated %v times per frame", allocs)
	}
}

func TestMarkupMeasurementMatchesDrawnWidthAtFractionalScale(t *testing.T) {
	const fractionalScale = 135
	ctx := drawnCtx(t, nil)
	ctx.Scale.SetUI(fractionalScale)
	services, _ := newMarkupTestServices(t, ctx, nil, "", nil, nil)
	key := style.FontKey{Family: "OpenDyslexic", Size: markupTestFontSize}
	const text = "Fixture text"
	waitMarkupFace(t, ctx, services, key, text)
	face := services.Face(key, text)
	want := ctx.Text.DrawnWidth(face, text, false)
	got, _ := services.Measure(key, text, -1)
	if got != float32(want) {
		t.Fatalf("Measure width = %v, drawn width = %d at %d%% scale", got, want, fractionalScale)
	}
}

func TestMarkupFontArrivalInvalidatesMeasurements(t *testing.T) {
	ctx := drawnCtx(t, nil)
	services, _ := newMarkupTestServices(t, ctx, nil, "", nil, nil)
	key := style.FontKey{Family: "OpenDyslexic", Size: markupTestFontSize}
	const text = "Fixture text"
	waitMarkupFace(t, ctx, services, key, text)
	next := key
	next.Size++
	before := ctx.Fonts.Generation()
	waitMarkupFace(t, ctx, services, next, text)
	if after := ctx.Fonts.Generation(); after == before {
		t.Fatal("installing a markup font did not invalidate measured text")
	}
}

func TestMarkupFontFaceFromThemeFolderOnly(t *testing.T) {
	ctx := drawnCtx(t, nil)
	root := t.TempDir()
	dir := filepath.Join(root, "theme")
	if err := os.MkdirAll(filepath.Join(dir, "fonts"), markupTestDirMode); err != nil {
		t.Fatal(err)
	}
	copyMarkupFont(t, filepath.Join(dir, "fonts", "inside.otf"))
	copyMarkupFont(t, filepath.Join(root, "outside.otf"))
	sheet, problems := theme.ReadCSS("style.css", []byte(`
@font-face { font-family: "Inside Fixture"; src: url("fonts/inside.otf"); }
@font-face { font-family: "Outside Fixture"; src: url("../outside.otf"); }
`))
	if len(problems) != 0 {
		t.Fatalf("ReadCSS problems: %+v", problems)
	}
	pkg := &theme.Package{Name: "fixture", Sheets: []*theme.Sheet{sheet}}
	services, db := newMarkupTestServices(t, ctx, pkg, dir, nil, nil)
	key := style.FontKey{Family: "Inside Fixture", Size: markupTestFontSize}
	waitMarkupFace(t, ctx, services, key, "Inside")
	if _, ok := db.Find("Inside Fixture", ""); !ok {
		t.Fatal("@font-face family was not registered from the theme folder")
	}
	if _, ok := db.Find("Outside Fixture", ""); ok {
		t.Fatal("@font-face registered a font outside the theme folder")
	}
}

func TestMarkupThemeImageArrivesDownscaledAndWakes(t *testing.T) {
	ctx := drawnCtx(t, nil)
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "images"), markupTestDirMode); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, theme.LayoutFileName), []byte(markupTestLayout), markupTestFileMode); err != nil {
		t.Fatal(err)
	}
	writeMarkupPNG(t, filepath.Join(dir, "images", "pixel.png"), markupTestImageWidth, markupTestImageHeight)
	writeMarkupPNG(t, filepath.Join(dir, "images", "unreferenced.png"), markupTestTinyImageSize, markupTestTinyImageSize)
	pkg, err := theme.LoadPackage(dir)
	if err != nil {
		if pkg != nil {
			t.Fatalf("LoadPackage: %v (%+v)", err, pkg.Problems)
		}
		t.Fatalf("LoadPackage: %v", err)
	}
	store, err := render.NewTextureStoreBudget(ctx.Ren, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		store.Purge()
		store.DrainDestroyQueue()
	})
	images := uikit.NewTextureImages(store, nil)
	services, _ := newMarkupTestServices(t, ctx, pkg, dir, store, images)
	uikit.EnsureWakeEvent()
	drain := drainMarkupWake
	drain()
	key := uikit.ThemeImageKey(pkg.Name, "images/pixel.png")
	page := waitMarkupImage(t, services, store, key, drain)
	if page.W != themeMediaMaxEdgePx || page.H != markupTestImageWantH {
		t.Fatalf("image page = %dx%d, want %dx%d", page.W, page.H, themeMediaMaxEdgePx, markupTestImageWantH)
	}
	if got := images.Page(uikit.PaintImage{Key: key}); got == nil {
		t.Fatal("TextureImages did not resolve the arrived theme image")
	}
	if _, ok := pkg.Files["images/unreferenced.png"]; ok {
		t.Fatal("package loader retained an unreferenced image")
	}
	if _, ok := store.Get(uikit.ThemeImageKey(pkg.Name, "images/unreferenced.png")); ok {
		t.Fatal("theme worker uploaded an unreferenced image")
	}
}

func newMarkupTestServices(t testing.TB, ctx *uikit.Ctx, pkg *theme.Package, dir string, store *render.TextureStore, images *uikit.TextureImages) (*MarkupServices, *uikit.FontDatabase) {
	t.Helper()
	db := uikit.NewFontDatabase()
	if pkg == nil {
		db.AddFolder("fonts")
	}
	services := NewMarkupServices(ctx, db, store, images, pkg, dir, 0, false, nil)
	t.Cleanup(func() {
		services.Close()
		db.Close()
	})
	return services, db
}

func waitMarkupFace(t *testing.T, ctx *uikit.Ctx, services *MarkupServices, key style.FontKey, text string) {
	t.Helper()
	fallback := ctx.Fonts.ChromeFaceFor(text)
	deadline := time.Now().Add(markupTestWait)
	for {
		if face := services.Face(key, text); face != nil && face != fallback {
			return
		}
		services.Poll()
		if time.Now().After(deadline) {
			t.Fatalf("font %q did not arrive", key.Family)
		}
		time.Sleep(markupTestPollGap)
	}
}

func waitMarkupImage(t *testing.T, services *MarkupServices, store *render.TextureStore, key string, drain func() bool) *render.TexturePage {
	t.Helper()
	deadline := time.Now().Add(markupTestWait)
	for {
		drain()
		services.Poll()
		if page, ok := store.Get(key); ok {
			if !drain() {
				t.Fatal("image arrival did not wake the frame loop")
			}
			return page
		}
		if time.Now().After(deadline) {
			t.Fatalf("image %q did not arrive", key)
		}
		time.Sleep(markupTestPollGap)
	}
}

func drainMarkupWake() bool {
	woke := false
	for event := sdl.PollEvent(); event != nil; event = sdl.PollEvent() {
		if uikit.IsWakeEvent(event) {
			woke = true
		}
	}
	return woke
}

func markupTextPixels(t *testing.T, ren *sdl.Renderer) ([]byte, bool) {
	t.Helper()
	pixels := make([]byte, markupTestWindowW*markupTestWindowH*markupTestBytesPerPixel)
	rect := sdl.Rect{W: markupTestWindowW, H: markupTestWindowH}
	if err := ren.ReadPixels(&rect, uint32(sdl.PIXELFORMAT_ABGR8888), unsafe.Pointer(&pixels[0]), markupTestWindowW*markupTestBytesPerPixel); err != nil {
		t.Fatalf("ReadPixels: %v", err)
	}
	for i := 0; i < len(pixels); i += markupTestBytesPerPixel {
		if pixels[i] != 0 || pixels[i+1] != 0 || pixels[i+2] != 0 {
			return pixels, true
		}
	}
	return pixels, false
}

func paintMarkupTextWhenReady(t *testing.T, ctx *uikit.Ctx, painter *uikit.Painter, list *uikit.DrawList) []byte {
	t.Helper()
	deadline := time.Now().Add(markupTestWait)
	for {
		_ = ctx.Ren.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
		_ = ctx.Ren.SetDrawColor(0, 0, 0, 0)
		_ = ctx.Ren.Clear()
		painter.Paint(list)
		pixels, ok := markupTextPixels(t, ctx.Ren)
		if ok {
			return pixels
		}
		if time.Now().After(deadline) {
			t.Fatal("markup painter rasterized no text pixels")
		}
		time.Sleep(markupTestPollGap)
	}
}

func copyMarkupFont(t *testing.T, destination string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("fonts", "OpenDyslexic-Regular.otf"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(destination, data, markupTestFileMode); err != nil {
		t.Fatal(err)
	}
}

func writeMarkupPNG(t *testing.T, file string, width, height int) {
	t.Helper()
	pixels := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(pixels, pixels.Bounds(), image.NewUniform(color.RGBA{R: 0xff, A: 0xff}), image.Point{}, draw.Src)
	var data bytes.Buffer
	if err := png.Encode(&data, pixels); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, data.Bytes(), markupTestFileMode); err != nil {
		t.Fatal(err)
	}
}
