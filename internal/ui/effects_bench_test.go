package ui

import (
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/scene"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

const effectBenchFrameStep = time.Millisecond

func BenchmarkEffectOpen(b *testing.B) {
	fixture := newChatboxRuntimeFixture(b)
	defer fixture.cleanup()
	app := fixture.app
	manager := app.effects()
	vp := sdl.Rect{W: chatboxBenchWideW, H: chatboxBenchWideH}
	sc := &app.activeState().room.Scene
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		asset := compileEffectAsset(b, app, "open", `.effect { animation: wait 1000000ms linear both; } @keyframes wait { from { opacity: 0; } to { opacity: 1; } }`)
		doc := newEffectDocument(app, asset, scene.SceneEffect{Name: "open", Visible: true, Gen: 1})
		startTestEffect(b, app, manager, doc, vp, sc, app.activeState().room)
		app.d.Viewport.StopEffect(doc)
	}
}

func BenchmarkEffectSteady(b *testing.B) {
	for _, size := range []sdl.Rect{{W: chatboxBenchWideW, H: chatboxBenchWideH}, {W: chatboxBenchFullW, H: chatboxBenchFullH}} {
		b.Run(sizeString(size), func(b *testing.B) {
			fixture := newChatboxRuntimeFixture(b)
			defer fixture.cleanup()
			app := fixture.app
			manager := app.effects()
			sc := &app.activeState().room.Scene
			for index := 0; index < threeEffectCount; index++ {
				asset := compileEffectAsset(b, app, "steady", `.effect { animation: wait 1000000ms linear both; } @keyframes wait { from { opacity: 0; } to { opacity: 1; } }`)
				doc := newEffectDocument(app, asset, scene.SceneEffect{Name: "steady", Visible: true, Gen: uint64(index + 1)})
				startTestEffect(b, app, manager, doc, size, sc, app.activeState().room)
			}
			if app.d.Viewport.RunningEffects() != threeEffectCount {
				b.Fatalf("running effects = %d, want %d", app.d.Viewport.RunningEffects(), threeEffectCount)
			}
			draw := func() {
				manager.sync(app.d.Viewport, size, sc, app.activeState().room)
				app.d.Viewport.Render(app.ctx.Ren, sc, size)
			}
			for range chatboxWarmFrames {
				draw()
			}
			generation := app.d.Store.Generation()
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				draw()
			}
			if after := app.d.Store.Generation(); after != generation {
				b.Fatalf("steady effects changed texture generation from %d to %d", generation, after)
			}
		})
	}
}

func BenchmarkEffectInteraction(b *testing.B) {
	fixture := newChatboxRuntimeFixture(b)
	defer fixture.cleanup()
	app := fixture.app
	manager := app.effects()
	sc := &app.activeState().room.Scene
	vp := sdl.Rect{W: chatboxBenchWideW, H: chatboxBenchWideH}
	for index := 0; index < threeEffectCount; index++ {
		asset := compileEffectAsset(b, app, "interaction", `.effect { animation: wait 1000000ms linear both; } @keyframes wait { from { opacity: 0; } to { opacity: 1; } }`)
		doc := newEffectDocument(app, asset, scene.SceneEffect{Name: "interaction", Visible: true, Gen: uint64(index + 1)})
		startTestEffect(b, app, manager, doc, vp, sc, app.activeState().room)
	}
	if app.d.Viewport.RunningEffects() != threeEffectCount {
		b.Fatalf("running effects = %d, want %d", app.d.Viewport.RunningEffects(), threeEffectCount)
	}
	draw := func() {
		manager.sync(app.d.Viewport, vp, sc, app.activeState().room)
		app.d.Viewport.Render(app.ctx.Ren, sc, vp)
	}
	for range chatboxWarmFrames {
		draw()
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		app.frameNow = app.frameNow.Add(effectBenchFrameStep)
		draw()
	}
	if app.d.Viewport.RunningEffects() != threeEffectCount {
		b.Fatalf("running effects after interaction = %d, want %d", app.d.Viewport.RunningEffects(), threeEffectCount)
	}
}
