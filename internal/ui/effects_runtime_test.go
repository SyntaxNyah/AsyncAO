package ui

import (
	"context"
	"image"
	"strings"
	"testing"
	"testing/fstest"
	"time"
	"unsafe"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/media"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/scene"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/sound"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	threeEffectCount   = 3
	effectRepeatFrames = 5
	effectPixelBytes   = 4
)

func compileEffectAsset(t testing.TB, app *App, name, css string) *effectAsset {
	t.Helper()
	effect, problems := theme.ReadEffect(fstest.MapFS{
		"effect.json": {Data: []byte(`{"title":"` + name + `"}`)},
		"effect.html": {Data: []byte(`<div class="effect"></div>`)},
		"effect.css":  {Data: []byte(css)},
	})
	if len(problems) != 0 {
		t.Fatalf("ReadEffect(%s): %v", name, problems)
	}
	effect.Name = name
	skin, problems := prepareEffectSkin(effect, func(file string) string { return file })
	if len(problems) != 0 {
		t.Fatalf("prepareEffectSkin(%s): %v", name, problems)
	}
	bindings, err := uikit.NewBindings(nil)
	if err != nil {
		t.Fatal(err)
	}
	template, problems := uikit.CompileFragment(app.d.Markup.Package(), skin.Root, skin.Sheets, bindings)
	if len(problems) != 0 {
		t.Fatalf("CompileFragment(%s): %v", name, problems)
	}
	return &effectAsset{effect: effect, resolve: func(file string) string { return file }, doc: &chatboxDocument{
		app: app, label: "effect", bindings: bindings, skin: skin, template: template, compileOnly: true, status: chatboxDocumentReady,
	}}
}

func startTestEffect(t testing.TB, app *App, manager *effectManager, doc *effectDocument, vp sdl.Rect, sc *scene.Scene, room *courtroom.Courtroom) {
	t.Helper()
	sound, repeats, finished := doc.update(render.PresentedTime(app.wallNow()), vp, sc)
	manager.playSound(room, sound, repeats)
	if finished {
		t.Fatal("effect finished during startup")
	}
	doc.sound = func(base string, repeats int) { manager.playSound(room, base, repeats) }
	if !app.d.Viewport.StartEffect(doc) {
		t.Fatal("start effect")
	}
}

func TestStockRealizationStartsAndFinishes(t *testing.T) {
	fixture := newChatboxRuntimeFixture(t)
	defer fixture.cleanup()
	app := fixture.app
	manager := app.effects()
	urls := app.activeState().urls
	asset := manager.asset(urls, "REALIZATION", "")
	deadline := time.Now().Add(markupTestWait)
	for asset.doc.status == chatboxDocumentLoading {
		manager.poll()
		fixture.services.Poll()
		if time.Now().After(deadline) {
			t.Fatal("stock realization did not load")
		}
		time.Sleep(markupTestPollGap)
	}
	if asset.doc.status != chatboxDocumentReady || asset.effect.Name != "realization" {
		t.Fatalf("stock asset = %+v, status %v", asset.effect, asset.doc.status)
	}
	sc := &app.activeState().room.Scene
	sc.Effect = scene.SceneEffect{Name: "realization", Origin: urls.Origin(), Visible: true, Gen: 1}
	sc.MessageGen++
	vp := sdl.Rect{W: 640, H: 480}
	manager.lastMessage[app.d.Viewport] = sc.MessageGen
	manager.start(app.d.Viewport, vp, sc, sc.Effect, app.activeState().room)
	manager.lastTrigger[app.d.Viewport] = sc.Effect.Gen
	if app.d.Viewport.RunningEffects() != 1 {
		t.Fatalf("running effects = %d, want 1", app.d.Viewport.RunningEffects())
	}
	probe := newEffectDocument(app, asset, sc.Effect)
	probe.update(app.animationNow(), vp, sc)
	if layer := probe.EffectLayer(); layer != render.EffectLayerChat {
		t.Errorf("realization layer = %d, want chat", layer)
	}
	probe.close()
	app.frameNow = app.frameNow.Add(50 * time.Millisecond)
	manager.sync(app.d.Viewport, vp, sc, app.activeState().room)
	if app.d.Viewport.RunningEffects() == 1 {
		_ = app.ctx.Ren.SetDrawColor(0, 0, 0, 255)
		_ = app.ctx.Ren.Clear()
		app.d.Viewport.DrawChatbox(app.ctx.Ren, sc, nil, vp)
		pixel := effectCenterPixel(t, app.ctx.Ren, vp)
		if pixel[0] < 250 || pixel[1] < 250 || pixel[2] < 250 {
			t.Errorf("realization center pixel = %v, want white", pixel)
		}
	}
	app.frameNow = app.frameNow.Add(300 * time.Millisecond)
	manager.sync(app.d.Viewport, vp, sc, app.activeState().room)
	if app.d.Viewport.RunningEffects() != 0 {
		t.Errorf("finished realization still running: %d", app.d.Viewport.RunningEffects())
	}
}

func effectCenterPixel(t *testing.T, ren *sdl.Renderer, vp sdl.Rect) []byte {
	t.Helper()
	pixel := make([]byte, effectPixelBytes)
	const inset = 10
	rect := sdl.Rect{X: vp.X + inset, Y: vp.Y + inset, W: 1, H: 1}
	if err := ren.ReadPixels(&rect, uint32(sdl.PIXELFORMAT_ABGR8888), unsafe.Pointer(&pixel[0]), effectPixelBytes); err != nil {
		t.Fatal(err)
	}
	return pixel
}

func TestEffectsStackAndCap(t *testing.T) {
	fixture := newChatboxRuntimeFixture(t)
	defer fixture.cleanup()
	app := fixture.app
	manager := app.effects()
	vp := sdl.Rect{W: 640, H: 480}
	sc := &app.activeState().room.Scene
	manager.lastMessage[app.d.Viewport] = sc.MessageGen
	layers := []struct {
		name string
		css  string
		want int32
	}{
		{"behind", `:root { z-index: var(--behind); }`, render.EffectLayerBehind},
		{"character", `:root { z-index: var(--character); }`, render.EffectLayerCharacter},
		{"over", `:root { z-index: var(--over); }`, render.EffectLayerOver},
	}
	for index, layer := range layers {
		asset := compileEffectAsset(t, app, layer.name, layer.css)
		manager.assets[effectKey{name: layer.name}] = asset
		manager.start(app.d.Viewport, vp, sc, scene.SceneEffect{Name: layer.name, Visible: true, Gen: uint64(index + 1)}, app.activeState().room)
	}
	manager.lastTrigger[app.d.Viewport] = sc.Effect.Gen
	manager.sync(app.d.Viewport, sdl.Rect{W: 640, H: 480}, &app.activeState().room.Scene, app.activeState().room)
	for index, layer := range layers {
		doc := newEffectDocument(app, manager.assets[effectKey{name: layer.name}], scene.SceneEffect{Name: layer.name, Visible: true, Gen: uint64(index + 1)})
		doc.update(app.animationNow(), sdl.Rect{W: 640, H: 480}, sc)
		if doc.EffectLayer() != layer.want {
			t.Errorf("%s layer = %d, want %d", layer.name, doc.EffectLayer(), layer.want)
		}
	}
	for index := len(layers); index < render.MaxRunningEffects+1; index++ {
		asset := compileEffectAsset(t, app, "fill", `:root { z-index: var(--over); }`)
		manager.assets[effectKey{name: "fill"}] = asset
		manager.start(app.d.Viewport, vp, sc, scene.SceneEffect{Name: "fill", Visible: true, Gen: uint64(index + 1)}, app.activeState().room)
	}
	if app.d.Viewport.RunningEffects() != render.MaxRunningEffects {
		t.Errorf("running = %d, want cap %d", app.d.Viewport.RunningEffects(), render.MaxRunningEffects)
	}
	if !manager.capNotified[app.d.Viewport] {
		t.Error("the running-effect cap did not report a notice")
	}
}

func TestNewMessageStopsLoopingOnly(t *testing.T) {
	fixture := newChatboxRuntimeFixture(t)
	defer fixture.cleanup()
	app := fixture.app
	manager := app.effects()
	static := newEffectDocument(app, compileEffectAsset(t, app, "static", `:root { z-index: var(--over); }`), scene.SceneEffect{Name: "static", Visible: true, Gen: 1})
	finite := newEffectDocument(app, compileEffectAsset(t, app, "finite", `.effect { animation: wait 10s linear both; } @keyframes wait { from { opacity: 0; } to { opacity: 1; } }`), scene.SceneEffect{Name: "finite", Visible: true, Gen: 2})
	for _, doc := range []*effectDocument{static, finite} {
		startTestEffect(t, app, manager, doc, sdl.Rect{W: 640, H: 480}, &app.activeState().room.Scene, app.activeState().room)
	}
	sc := &app.activeState().room.Scene
	sc.MessageGen++
	manager.sync(app.d.Viewport, sdl.Rect{W: 640, H: 480}, sc, app.activeState().room)
	if app.d.Viewport.RunningEffects() != 1 {
		t.Fatalf("running after new message = %d, want only the finite effect", app.d.Viewport.RunningEffects())
	}
	if static.doc.fonts != nil || finite.doc.fonts == nil {
		t.Errorf("wrong effect survived: static closed = %v, finite closed = %v", static.doc.fonts == nil, finite.doc.fonts == nil)
	}
}

func TestThreeEffectsSteadyAllocs(t *testing.T) {
	fixture := newChatboxRuntimeFixture(t)
	defer fixture.cleanup()
	app := fixture.app
	manager := app.effects()
	sc := &app.activeState().room.Scene
	vp := sdl.Rect{W: 640, H: 480}
	for index := 0; index < threeEffectCount; index++ {
		asset := compileEffectAsset(t, app, "stack", `.effect { animation: wait 10s linear both; } @keyframes wait { from { opacity: 0; } to { opacity: 1; } }`)
		doc := newEffectDocument(app, asset, scene.SceneEffect{Name: "stack", Visible: true, Gen: uint64(index + 1)})
		startTestEffect(t, app, manager, doc, vp, sc, app.activeState().room)
	}
	if app.d.Viewport.RunningEffects() != threeEffectCount {
		t.Fatalf("running effects = %d, want %d", app.d.Viewport.RunningEffects(), threeEffectCount)
	}
	draw := func() {
		manager.sync(app.d.Viewport, vp, sc, app.activeState().room)
		app.d.Viewport.Render(app.ctx.Ren, sc, vp)
	}
	for range chatboxWarmFrames {
		draw()
	}
	generation := app.d.Store.Generation()
	if allocs := testing.AllocsPerRun(markupTestAllocRuns, draw); allocs != 0 {
		t.Errorf("three-effect frame allocated %.2f times", allocs)
	}
	if after := app.d.Store.Generation(); after != generation {
		t.Errorf("three-effect frame changed texture generation from %d to %d", generation, after)
	}
	if app.d.Viewport.RunningEffects() != threeEffectCount {
		t.Errorf("running effects after allocation run = %d, want %d", app.d.Viewport.RunningEffects(), threeEffectCount)
	}
}

func TestStaticEffectStaysUntilNextMessage(t *testing.T) {
	fixture := newChatboxRuntimeFixture(t)
	defer fixture.cleanup()
	app := fixture.app
	manager := app.effects()
	doc := newEffectDocument(app, compileEffectAsset(t, app, "static", `:root { z-index: var(--over); }`), scene.SceneEffect{Name: "static", Visible: true, Gen: 1})
	sc := &app.activeState().room.Scene
	vp := sdl.Rect{W: 640, H: 480}
	manager.lastMessage[app.d.Viewport] = sc.MessageGen
	startTestEffect(t, app, manager, doc, vp, sc, app.activeState().room)
	app.frameNow = app.frameNow.Add(time.Hour)
	manager.sync(app.d.Viewport, vp, sc, app.activeState().room)
	if app.d.Viewport.RunningEffects() != 1 {
		t.Fatal("static effect ended without a new message")
	}
	sc.MessageGen++
	manager.sync(app.d.Viewport, vp, sc, app.activeState().room)
	if app.d.Viewport.RunningEffects() != 0 {
		t.Error("static effect survived the next message")
	}
}

type effectAudio struct{ sfx []string }

func (a *effectAudio) PlayShout(string) {}
func (a *effectAudio) PlaySFX(base string, _ time.Duration) sound.Sound {
	a.sfx = append(a.sfx, base)
	return sound.NopSound{}
}
func (a *effectAudio) PlayBlips(string, []time.Duration) sound.Sound { return sound.NopSound{} }
func (a *effectAudio) SetBlipScale(int)                              {}
func (a *effectAudio) PlayMusic(string, bool, int)                   {}
func (a *effectAudio) StopMusic()                                    {}

func TestEffectSoundPlaysEachRepeat(t *testing.T) {
	fixture := newChatboxRuntimeFixture(t)
	defer fixture.cleanup()
	app := fixture.app
	audio := &effectAudio{}
	room := courtroom.NewCourtroom(app.activeState().urls, nil, nil, nil, audio)
	manager := app.effects()
	asset := compileEffectAsset(t, app, "loop", `:root { z-index: var(--over); }`)
	asset.effect.Loop = true
	asset.effect.Sound = "sound.opus"
	asset.effect.Root.Kids = []*theme.Node{{Tag: "img", Attrs: []theme.Attr{{Name: "class", Value: "effect"}, {Name: "src", Value: "anim.png"}}}}
	skin, _ := prepareEffectSkin(asset.effect, asset.resolve)
	asset.doc.skin = skin
	template, problems := uikit.CompileFragment(app.d.Markup.Package(), skin.Root, skin.Sheets, asset.doc.bindings)
	if len(problems) != 0 {
		t.Fatal(problems)
	}
	asset.doc.template = template
	dec := &assets.Decoded{
		Frames: []*image.RGBA{image.NewRGBA(image.Rect(0, 0, 2, 2)), image.NewRGBA(image.Rect(0, 0, 2, 2))},
		Delays: []time.Duration{10 * time.Millisecond, 10 * time.Millisecond}, Animated: true, Width: 2, Height: 2,
	}
	if err := app.d.Store.Upload("anim.png", dec); err != nil {
		t.Fatal(err)
	}
	trigger := scene.SceneEffect{Name: "loop", Visible: true, Gen: 1}
	doc := newEffectDocument(app, asset, trigger)
	doc.soundBase = manager.effectSound(asset, trigger, app.activeState().urls)
	sc := &app.activeState().room.Scene
	vp := sdl.Rect{W: 640, H: 480}
	manager.lastMessage[app.d.Viewport] = sc.MessageGen
	startTestEffect(t, app, manager, doc, vp, sc, room)
	for range effectRepeatFrames {
		manager.sync(app.d.Viewport, vp, sc, room)
		doc.DrawEffect(app.ctx.Ren, vp)
		app.frameNow = app.frameNow.Add(10 * time.Millisecond)
	}
	if len(audio.sfx) < 3 {
		t.Fatalf("loop sounds = %v, want start and at least two repeats", audio.sfx)
	}
	for _, base := range audio.sfx {
		if base != "sound.opus" {
			t.Errorf("sound URL = %q, want sound.opus", base)
		}
	}
}

func TestEffectLookupOrder(t *testing.T) {
	urls := courtroom.NewURLBuilder("https://server/")
	newJSON := urls.EffectDocument("hearts", "effect.json")
	newHTML := urls.EffectDocument("hearts", "effect.html")
	newCSS := urls.EffectDocument("hearts", "effect.css")
	fake := &fakeRawFiles{files: map[string]assets.Found{
		newJSON: {URL: newJSON, Data: []byte(`{"title":"New"}`)},
		newHTML: {URL: newHTML, Data: []byte(`<div class="effect"></div>`)},
		newCSS:  {URL: newCSS, Data: []byte(`:root { z-index: var(--over); }`)},
		urls.LegacyEffectDocument("", "hearts", "effects.ini"): {URL: "legacy", Data: []byte("[version]\nmajor=2\n[0]\nname=hearts\n")},
	}}
	load, err := readEffectAsset(context.Background(), new(media.Manager), urls, "hearts", "pack", fake.read)
	if err != nil {
		t.Fatal(err)
	}
	if load.effect.Title != "New" {
		t.Fatalf("lookup title = %q, want new format", load.effect.Title)
	}
	for _, request := range fake.requests {
		if strings.Contains(request, "themes/default") || strings.Contains(request, "/misc/") {
			t.Errorf("new format hit but legacy was probed: %s", request)
		}
	}
}

func TestLegacyEffectFirstKeyWins(t *testing.T) {
	urls := courtroom.NewURLBuilder("https://server/")
	defaultINI := urls.LegacyEffectDocument("", "hearts", "effects.ini")
	miscINI := urls.LegacyEffectDocument("pack", "hearts", "effects.ini")
	defaultImage := urls.LegacyEffectDocument("", "hearts", "")
	fake := &fakeRawFiles{files: map[string]assets.Found{
		defaultINI:   {URL: defaultINI, Data: []byte("[version]\nmajor=2\n[0]\nname=hearts\nsound=default\nlayer=behind\n")},
		miscINI:      {URL: miscINI, Data: []byte("[version]\nmajor=2\n[0]\nname=hearts\nsound=misc\nlayer=over\n")},
		defaultImage: {URL: defaultImage, Data: []byte("image")},
	}}
	load, err := readEffectAsset(context.Background(), new(media.Manager), urls, "hearts", "pack", fake.read)
	if err != nil {
		t.Fatal(err)
	}
	if load.effect.WireSound != "default" || load.effect.Source != 0 {
		t.Fatalf("legacy merge = %+v, want default theme's first keys", load.effect)
	}
	if !strings.Contains(string(load.effect.Files["effect.css"]), "var(--behind)") {
		t.Errorf("legacy layer did not come from the first ini: %s", load.effect.Files["effect.css"])
	}
}

func TestStockEffectFallback(t *testing.T) {
	urls := courtroom.NewURLBuilder("https://server/")
	fake := &fakeRawFiles{files: map[string]assets.Found{}}
	load, err := readEffectAsset(context.Background(), new(media.Manager), urls, "realization", "", fake.read)
	if err != nil {
		t.Fatal(err)
	}
	if load.effect.Name != "realization" || load.effect.Format != theme.EffectFormatNew {
		t.Fatalf("stock fallback = %+v", load.effect)
	}
}
