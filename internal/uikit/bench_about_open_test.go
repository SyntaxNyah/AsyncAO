package uikit

import (
	"github.com/SyntaxNyah/AsyncAO/internal/text/texttest"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	benchAboutOpenTextCap   = 4096
	benchAboutOpenEffectCap = 256
	benchAboutOpenDrainCap  = 512
	benchAboutOpenDrainGap  = time.Millisecond
)

type benchAboutOpenTimings struct {
	compile      time.Duration
	instance     time.Duration
	style        time.Duration
	layout       time.Duration
	draw         time.Duration
	paint        time.Duration
	textRaster   time.Duration
	effectRaster time.Duration
	upload       time.Duration
	times        aboutBenchTimes
}

type benchAboutOpenText struct {
	key               textKey
	surf              *sdl.Surface
	inkTop, inkBottom int32
}

type benchAboutOpenEffect struct {
	key    effectKey
	pixels []byte
}

// BenchmarkAboutColdOpen splits a cold About open at the real window and display scale.
func BenchmarkAboutColdOpen(b *testing.B) {
	if err := sdl.Init(sdl.INIT_VIDEO | sdl.INIT_EVENTS); err != nil {
		b.Fatalf("SDL init: %v", err)
	}
	defer sdl.Quit()
	if err := ttf.Init(); err != nil {
		b.Fatalf("SDL_ttf init: %v", err)
	}
	defer ttf.Quit()
	window, err := sdl.CreateWindow("About open benchmark", 0, 0, benchAboutScrollWindowW, benchAboutScrollWindowH, sdl.WINDOW_HIDDEN)
	if err != nil {
		b.Fatalf("About open window: %v", err)
	}
	defer window.Destroy()
	renderer, err := sdl.CreateRenderer(window, -1, sdl.RENDERER_SOFTWARE)
	if err != nil {
		b.Fatalf("About open renderer: %v", err)
	}
	defer renderer.Destroy()
	ctx, err := NewCtx(renderer, nil, texttest.New(b))
	if err != nil {
		b.Fatalf("About open context: %v", err)
	}
	defer ctx.Destroy()
	worker := newAsyncRasterWorker()
	defer worker.close()
	ctx.SetRasterWorker(worker)
	ctx.Scale.SetUI(benchAboutScrollScalePct)
	ctx.Window.Set(window)
	_ = renderer.SetScale(benchAboutScrollScale, benchAboutScrollScale)
	logicalW := float32(benchAboutScrollWindowW) / benchAboutScrollScale
	logicalH := float32(benchAboutScrollWindowH) / benchAboutScrollScale
	ctx.Layers.SetWindowRect(sdl.Rect{W: int32(logicalW), H: int32(logicalH)})
	base := buildBenchAboutPaintFixture(b)
	viewport := layout.Rect{W: logicalW, H: logicalH}
	var total benchAboutOpenTimings
	var elapsed aboutBenchTimes
	for b.Loop() {
		started := time.Now()
		one := measureBenchAboutColdOpen(b, ctx, base.pkg, base.instance.bindings, viewport)
		elapsed.build += time.Since(started) - one.times.submit
		elapsed.submit += one.times.submit
		total.compile += one.compile
		total.instance += one.instance
		total.style += one.style
		total.layout += one.layout
		total.draw += one.draw
		total.paint += one.paint
		total.textRaster += one.textRaster
		total.effectRaster += one.effectRaster
		total.upload += one.upload
	}
	reportAboutBenchTimes(b, elapsed, 1)
	runs := float64(b.N)
	b.ReportMetric(float64(total.compile)/runs/float64(time.Millisecond), "compile-ms")
	b.ReportMetric(float64(total.instance)/runs/float64(time.Millisecond), "instance-ms")
	b.ReportMetric(float64(total.style)/runs/float64(time.Millisecond), "style-ms")
	b.ReportMetric(float64(total.layout)/runs/float64(time.Millisecond), "layout-ms")
	b.ReportMetric(float64(total.draw)/runs/float64(time.Millisecond), "draw-list-ms")
	b.ReportMetric(float64(total.paint)/runs/float64(time.Millisecond), "paint-ms")
	b.ReportMetric(float64(total.textRaster)/runs/float64(time.Millisecond), "text-raster-ms")
	b.ReportMetric(float64(total.effectRaster)/runs/float64(time.Millisecond), "effect-raster-ms")
	b.ReportMetric(float64(total.upload)/runs/float64(time.Millisecond), "upload-ms")
	first := total.compile + total.instance + total.style + total.layout + total.draw + total.paint
	b.ReportMetric(float64(first)/runs/float64(time.Millisecond), "first-frame-ms")
}

func measureBenchAboutColdOpen(b *testing.B, ctx *Ctx, pkg *theme.Package, bindings *Bindings, viewport layout.Rect) benchAboutOpenTimings {
	b.Helper()
	ctx.Text.PurgeCache()
	ctx.Draw.effects.Purge()
	var out benchAboutOpenTimings
	started := time.Now()
	template, problems := CompileScreen(pkg, "about", bindings)
	out.compile = time.Since(started)
	if len(problems) != 0 {
		b.Fatalf("CompileScreen: %v", problems)
	}
	started = time.Now()
	instance := NewScreenInstance(template, bindings, nil, paintMeasurer{})
	out.instance = time.Since(started)
	instance.viewport = viewport
	instance.buildInstanceTree()
	instance.readBindings(false)
	instance.rememberListVersions()
	instance.initialized = true
	instance.markDirty(instance.root)
	started = time.Now()
	instance.resolveTree(ctx, time.Unix(0, 0))
	out.style = time.Since(started)
	started = time.Now()
	instance.rebuildBoxes()
	layout.Layout(&instance.tree, viewport, instance.measurer, instance.scroll)
	out.layout = time.Since(started)
	started = time.Now()
	if !instance.draw.Build(&instance.tree, instance.paintNodes) {
		b.Fatal("Build About draw list")
	}
	out.draw = time.Since(started)
	instance.clearChangedBoxes()
	painter := NewPainter(ctx, nil, fontSourceFunc(func(_ style.FontKey, text string) *ttf.Font {
		return ctx.Fonts.ChromeFaceFor(text)
	}))
	ctx.Frame.Begin(frameHarnessDt)
	started = time.Now()
	painter.Paint(&instance.draw)
	out.paint = time.Since(started)
	out.times.submitTo(ctx.Ren)
	for frame := 0; frame < benchAboutOpenDrainCap && instance.Preparing(ctx); frame++ {
		painter.Paint(&instance.draw)
		out.times.submitTo(ctx.Ren)
		time.Sleep(benchAboutOpenDrainGap)
	}
	if instance.Preparing(ctx) {
		b.Fatalf("About open raster work did not drain: text=%d effects=%d prepare=%v text-index=%d/%d", len(ctx.Text.pending), len(ctx.Draw.effects.pending), instance.prepareNeeded, instance.prepareTextIndex, len(instance.prepareText))
	}
	ctx.Text.PurgeCache()
	ctx.Draw.effects.Purge()
	text, textTime := rasterBenchAboutOpenText(ctx, painter, &instance.draw)
	effects, effectTime := rasterBenchAboutOpenEffects(painter, &instance.draw)
	out.textRaster = textTime
	out.effectRaster = effectTime
	out.upload = uploadBenchAboutOpen(ctx, text, effects)
	out.times.submitTo(ctx.Ren)
	return out
}

func rasterBenchAboutOpenText(ctx *Ctx, painter *Painter, list *DrawList) ([]benchAboutOpenText, time.Duration) {
	items := make([]benchAboutOpenText, 0, benchAboutOpenTextCap)
	seen := make(map[textKey]bool, benchAboutOpenTextCap)
	started := time.Now()
	for _, op := range list.Ops {
		if op.Kind != DrawText || int(op.Text) >= len(list.Texts) || !paintOpVisible(list, op, op.Rect, painter.window) {
			continue
		}
		text := &list.Texts[op.Text]
		face := painter.fonts.Face(text.Font, text.Text)
		tint := op.Node >= 0 && int(op.Node) < len(list.values) && list.values[op.Node].Fields&PaintValueText != 0
		col := paintSDLColor(op.Color)
		if tint {
			col = sdl.Color{R: alphaOpaque, G: alphaOpaque, B: alphaOpaque, A: alphaOpaque}
		}
		bold := text.Font.Weight >= boldFontWeight
		key := textKey{text: text.Text, color: col, font: face, bold: bold, tint: tint}
		if seen[key] {
			continue
		}
		seen[key] = true
		dev := ctx.Fonts.deviceTextFont(face)
		surf, err := ctx.Text.renderLabel(face, dev, text.Text, col, bold)
		if err != nil {
			continue
		}
		inkTop, inkBottom, _ := inkRows(surf)
		items = append(items, benchAboutOpenText{key: key, surf: surf, inkTop: inkTop, inkBottom: inkBottom})
		if len(items) >= benchAboutOpenTextCap {
			break
		}
	}
	return items, time.Since(started)
}

func rasterBenchAboutOpenEffects(painter *Painter, list *DrawList) ([]benchAboutOpenEffect, time.Duration) {
	items := make([]benchAboutOpenEffect, 0, benchAboutOpenEffectCap)
	seen := make(map[effectKey]bool, benchAboutOpenEffectCap)
	started := time.Now()
	painter.transform = identityPaintTransform()
	for _, op := range list.Ops {
		if op.Kind != DrawShadow && op.Kind != DrawGradient || !paintOpVisible(list, op, op.Rect, painter.window) {
			continue
		}
		var key effectKey
		var ok bool
		switch op.Kind {
		case DrawShadow:
			key, _, _, ok = painter.shadowSliceKey(op, painter.effectScale())
			if !ok {
				key, ok = fullShadowKey(op, painter.effectScale())
			}
		case DrawGradient:
			key, ok = makeGradientKey(op, painter.effectScale())
		}
		if !ok || seen[key] {
			continue
		}
		seen[key] = true
		var pixels []byte
		if op.Kind == DrawShadow {
			pixels = rasterShadow(key)
		} else {
			pixels = rasterGradient(op.Gradient, key)
		}
		items = append(items, benchAboutOpenEffect{key: key, pixels: pixels})
		if len(items) >= benchAboutOpenEffectCap {
			break
		}
	}
	return items, time.Since(started)
}

func uploadBenchAboutOpen(ctx *Ctx, text []benchAboutOpenText, effects []benchAboutOpenEffect) time.Duration {
	started := time.Now()
	for _, item := range text {
		tex, slot, ok := ctx.Text.atlasPlace(item.surf)
		owned := false
		if !ok {
			var err error
			tex, err = ctx.Ren.CreateTextureFromSurface(item.surf)
			if err != nil {
				item.surf.Free()
				continue
			}
			slot = sdl.Rect{W: item.surf.W, H: item.surf.H}
			owned = true
		}
		ctx.Text.textCache[item.key] = cachedText{tex: tex, src: slot, w: item.surf.W, h: item.surf.H, owned: owned, devPct: ctx.Scale.TextDevPct(), inkTop: item.inkTop, inkBottom: item.inkBottom}
		item.surf.Free()
	}
	for _, item := range effects {
		cache := &ctx.Draw.effects.gradients
		if item.key.kind == DrawShadow {
			cache = &ctx.Draw.effects.shadows
		}
		ctx.Draw.effects.upload(cache, item.key, item.pixels, item.key.w, item.key.h)
	}
	return time.Since(started)
}
