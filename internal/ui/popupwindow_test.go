package ui

import (
	"github.com/SyntaxNyah/AsyncAO/internal/text/texttest"
	"image"
	"path/filepath"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/platform/host"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// popupApp is an app in a courtroom whose popups open in windows.
func popupApp(t *testing.T) *App {
	t.Helper()
	a, cleanup := stageFrameDrivenApp(t)
	t.Cleanup(cleanup)
	a.d.OpenPopup = host.OpenPopupWindow
	t.Cleanup(a.CloseToolWindows)
	a.d.Prefs.Update(func(s *config.Settings) { s.SetPopupsInWindows(true) })
	driveFrame(a)
	return a
}

// popupPass is one pass of the main loop with the events of one popup. x and y are in the popup's own coordinates.
func popupPass(a *App, i int, events ...sdl.Event) {
	a.BeginToolFrames(frameHarnessDt)
	p := &a.popups[i]
	for _, ev := range events {
		a.HandleToolEvent(ev, p.id)
	}
	p.sawEvent = true
	a.DrawToolWindows()
}

// clickPopup clicks at a place given in the coordinates the popup is drawn with.
func clickPopup(a *App, i int, x, y int32) {
	p := &a.popups[i]
	button := func(kind uint32) sdl.Event {
		return &sdl.MouseButtonEvent{Type: kind, WindowID: p.id, Button: sdl.BUTTON_LEFT, X: x - p.frame.X, Y: y - p.frame.Y}
	}
	popupPass(a, i, button(sdl.MOUSEBUTTONDOWN))
	popupPass(a, i, button(sdl.MOUSEBUTTONUP))
}

func TestEveryPanelPopupDrawsInItsWindow(t *testing.T) {
	open := map[int]func(a *App){
		popupStyle:     func(a *App) { a.openFloatPanel(floatStyle) },
		popupFavEmotes: func(a *App) { a.openFloatPanel(floatFavEmotes) },
		popupPair:      func(a *App) { a.openFloatPanel(floatPair) },
		popupEvidence:  func(a *App) { a.openFloatPanel(floatEvidence) },
		popupTimer:     func(a *App) { a.openFloatPanel(floatTimer) },
		popupMod:       func(a *App) { a.openFloatPanel(floatModDash) },
		popupCM:        func(a *App) { a.activeState().amICMNow = true; a.openFloatPanel(floatCM) },
		popupDebug:     func(a *App) { a.openFloatPanel(floatDebug) },
	}
	for i := range popupKinds {
		if i == popupPreview {
			continue
		}
		t.Run(popupKinds[i].name, func(t *testing.T) {
			a := popupApp(t)
			open[i](a)
			id := floatID{layer: popupKinds[i].layer}
			inside := a.floatRect(id, a.winW, a.winH)
			popupPass(a, i)
			p := &a.popups[i]
			if p.win == nil || p.picture == nil || !p.isOpen {
				t.Fatal("no window with a picture")
			}
			if w, h := p.win.GetSize(); w != p.frame.W || h != p.frame.H {
				t.Errorf("window %dx%d, popup %dx%d", w, h, p.frame.W, p.frame.H)
			}
			if a.floatOpen(id) {
				t.Error("it is in the main window too")
			}
			if a.ctx == p.ctx || a.drawnPopup != nil {
				t.Error("the main Ctx is gone")
			}
			if now := a.floatRect(id, a.winW, a.winH); now != inside {
				t.Errorf("its place inside moved from %v to %v", inside, now)
			}

			a.switchPopup(i)
			popupPass(a, i)
			if p.win != nil || !a.floatOpen(id) {
				t.Error("it did not go back into the main window")
			}
		})
	}
}

func TestPopupWindowButtons(t *testing.T) {
	a := popupApp(t)
	a.openFloatPanel(floatTimer)
	popupPass(a, popupTimer)
	p := &a.popups[popupTimer]
	closeX, buttonY := p.frame.X+p.frame.W-20, p.frame.Y+floatTitleH/2

	clickPopup(a, popupTimer, closeX-20, buttonY)
	popupPass(a, popupTimer)
	if p.win != nil || !a.floatPanelOpen(floatID{layer: floatTimer}) || a.d.Prefs.Load().PopupInWindow("timer") || !a.d.Prefs.Load().PopupInWindow("style") {
		t.Fatal("the pop-out button did not put this one popup back")
	}
	a.switchPopup(popupTimer)
	popupPass(a, popupTimer)
	clickPopup(a, popupTimer, closeX, buttonY)
	popupPass(a, popupTimer)
	if a.floatPanelOpen(floatID{layer: floatTimer}) || p.win != nil {
		t.Error("its close button did not close it")
	}
}

func TestPopupWindowRemembersItsSize(t *testing.T) {
	const grow = int32(40)
	a := popupApp(t)
	a.openFloatPanel(floatTimer)
	popupPass(a, popupTimer)
	p := &a.popups[popupTimer]
	before := p.frame
	x, y := before.W-floatGripSz/2, before.H-floatGripSz/2
	button := func(kind uint32, x, y int32) sdl.Event {
		return &sdl.MouseButtonEvent{Type: kind, WindowID: p.id, Button: sdl.BUTTON_LEFT, X: x, Y: y}
	}
	popupPass(a, popupTimer, button(sdl.MOUSEBUTTONDOWN, x, y))
	popupPass(a, popupTimer, &sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, WindowID: p.id, X: x + grow, Y: y + grow})
	popupPass(a, popupTimer, button(sdl.MOUSEBUTTONUP, x+grow, y+grow))
	if p.frame.W != before.W+grow || p.frame.H != before.H+grow {
		t.Fatalf("resized from %v to %v", before, p.frame)
	}
	if got := a.d.Prefs.Load().Popups["timer"]; !got.HasPlace || int32(got.W) != p.frame.W || int32(got.H) != p.frame.H {
		t.Errorf("remembered %+v", got)
	}
	if a.timerWin.w != 0 {
		t.Error("the size inside AsyncAO changed too")
	}
	size := p.frame
	a.closeFloatPanel(floatTimer)
	popupPass(a, popupTimer)
	a.openFloatPanel(floatTimer)
	popupPass(a, popupTimer)
	if p.frame != size {
		t.Errorf("opened again with %v, want %v", p.frame, size)
	}
}

func TestPopupWindowThatCannotOpenStaysInside(t *testing.T) {
	a := popupApp(t)
	a.d.OpenPopup = func(string, int32, int32, bool) (*sdl.Window, *sdl.Renderer, error) {
		return nil, nil, sdl.GetError()
	}
	a.openFloatPanel(floatTimer)
	a.BeginToolFrames(frameHarnessDt)
	a.BeginToolFrames(frameHarnessDt)
	if !a.floatOpen(floatID{layer: floatTimer}) {
		t.Error("the popup is nowhere")
	}
}

func TestKeepOnDisplays(t *testing.T) {
	a := popupApp(t)
	_ = a
	const size, far = int32(100), int32(20000)
	if x, y := keepOnDisplays(size, size, size, size); x != size || y != size {
		t.Errorf("a window in view moved to %d, %d", x, y)
	}
	if x, y := keepOnDisplays(-far, far, size, size); x < 0 || y < 0 || x >= far || y >= far {
		t.Errorf("a window out of view stayed out, at %d, %d", x, y)
	}
}

func TestPopupWindowsCostNothingWhileClosed(t *testing.T) {
	const runs = 100
	a := popupApp(t)
	if n := testing.AllocsPerRun(runs, func() { a.BeginToolFrames(frameHarnessDt); a.DrawToolWindows() }); n != 0 {
		t.Errorf("%v allocations", n)
	}
}

// previewFeedFixtureBase is the picture that newPreviewFeedApp shows in the emote preview.
const previewFeedFixtureBase = "preview-fixture://sprite"

// newPreviewFeedApp is an app with the emote preview open on one uploaded picture.
func newPreviewFeedApp(t testing.TB) *App {
	t.Helper()
	const w, h = 40, 30
	ren, cleanup := newCaptureHarness(t)
	t.Cleanup(cleanup)
	ctx, err := uikit.NewCtx(ren, nil, texttest.New(t))
	if err != nil {
		t.Skipf("Ctx unavailable: %v", err)
	}
	store, err := render.NewTextureStoreBudget(ren, 0)
	if err != nil {
		t.Skipf("texture store unavailable: %v", err)
	}
	dec := &assets.Decoded{Frames: []*image.RGBA{image.NewRGBA(image.Rect(0, 0, w, h))}, Delays: []time.Duration{0}, Width: w, Height: h}
	if err := store.Upload(previewFeedFixtureBase, dec); err != nil {
		t.Skipf("texture upload unavailable: %v", err)
	}
	prefs, err := config.New(filepath.Join(t.TempDir(), "prefs.json"))
	if err != nil {
		t.Fatalf("prefs: %v", err)
	}
	t.Cleanup(func() { _ = prefs.Close() })
	a := newTestApp(t, bareTestApp, &App{ctx: ctx, activeTab: -1, uiScalePct: uikit.DefaultScalePct})
	a.d.Prefs, a.d.Store = prefs, store
	a.resetSessionState()
	a.setSource(spriteSource{base: previewFeedFixtureBase, kind: assets.AssetTypeCharSprite}, "")
	return a
}

// TestTemporaryPreviewStaysInMainWindow pins that a temporary hover preview never opens its own window even when
// popups in windows are enabled, and still paints in the main window.
func TestTemporaryPreviewStaysInMainWindow(t *testing.T) {
	a := newPreviewFeedApp(t)
	a.d.OpenPopup = host.OpenPopupWindow
	t.Cleanup(a.CloseToolWindows)
	a.d.Prefs.Update(func(s *config.Settings) { s.SetPopupsInWindows(true) })
	a.previewTemp = true
	popupPass(a, popupPreview)
	p := &a.popups[popupPreview]
	if p.win != nil {
		t.Fatal("temporary hover preview opened a separate window")
	}
	a.drawSpritePreview(a.winW, a.winH, "")
	if a.previewFrameRect.W == 0 {
		t.Error("temporary hover preview did not draw in the main window")
	}
}

func TestPreviewOpensInItsWindow(t *testing.T) {
	a := newPreviewFeedApp(t)
	a.d.OpenPopup = host.OpenPopupWindow
	t.Cleanup(a.CloseToolWindows)
	a.d.Prefs.Update(func(s *config.Settings) { s.SetPopupsInWindows(true) })
	popupPass(a, popupPreview)
	p := &a.popups[popupPreview]
	if p.win == nil || !p.isOpen || int(p.frame.H) < a.d.Prefs.Load().PreviewHeightPx() {
		t.Fatalf("no window with the preview: %+v", p.frame)
	}
	a.drawSpritePreview(a.winW, a.winH, "")
	if a.previewFrameRect.W != 0 {
		t.Error("the main window draws it too")
	}
	closeB := previewCloseRect(p.frame)
	clickPopup(a, popupPreview, closeB.X+closeB.W/2, closeB.Y+closeB.H/2)
	popupPass(a, popupPreview)
	if a.previewBase != "" || p.win != nil {
		t.Error("its close button did not close it")
	}
}
