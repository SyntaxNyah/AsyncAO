package ui

import (
	"log"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/platform/host"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// Windows of their own beside the main one, like the server settings. Each has its own renderer and its own Ctx; while
// one is drawn or handles an event, a.ctx is that one. What is open stays open when the tab changes, and then shows
// the new tab. Main thread only.

// WindowOpener opens a window with its own renderer; the caller destroys both.
type WindowOpener func(title string, w, h int32) (*sdl.Window, *sdl.Renderer, error)

// The tool windows, indexes of App.tools.
const (
	toolSettings = iota
	toolCommands
	toolQuick
	toolCount
)

const (
	toolAwakeTime = 400 * time.Millisecond // how long a window keeps drawing after input, for what it changed
	toolAwakeRate = 16 * time.Millisecond
)

type toolKind struct {
	title      string
	w, h       int32
	minW, minH int32
	draw       func(a *App, w, h int32)
	focus      uikit.WidgetID // the field that has the focus at first
}

var toolKinds = [toolCount]toolKind{
	toolSettings: {"AsyncAO: server settings", 960, 640, 640, 360, (*App).drawServerSettings, uikit.NoWidget},
	toolCommands: {"AsyncAO: commands", 960, 640, 640, 360, (*App).drawCommandLookup, commandSearchID},
	toolQuick:    {"AsyncAO: quick commands", 380, 560, 300, 260, (*App).drawQuickCommands, commandSearchID},
}

// toolWindow is one of them. Without an opener (tests) it only remembers that it is shown.
type toolWindow struct {
	isShown    bool
	win        *sdl.Window
	ren        *sdl.Renderer
	ctx        *uikit.Ctx
	id         uint32
	awakeUntil time.Time
	drawnAt    time.Time
	sawEvent   bool
}

func (a *App) toggleTool(kind int) {
	t := &a.tools[kind]
	t.isShown = !t.isShown
	uikit.PushWake()
}

// openTool opens the OS window of a tool that is shown and has none.
func (a *App) openTool(kind int) {
	t, k := &a.tools[kind], &toolKinds[kind]
	scale := int32(a.UIScale())
	win, ren, err := a.d.OpenWindow(k.title, k.w*scale/uikit.DefaultScalePct, k.h*scale/uikit.DefaultScalePct)
	if err != nil {
		log.Printf("%s: %v", k.title, err)
		t.isShown = false
		return
	}
	ctx, err := uikit.NewCtx(ren, ChatTabRank, a.d.Text)
	id, idErr := win.GetID()
	if err != nil || idErr != nil {
		log.Printf("%s: %v %v", k.title, err, idErr)
		_ = ren.Destroy()
		_ = win.Destroy()
		t.isShown = false
		return
	}
	_ = ren.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
	if err := win.StartTextInput(); err != nil {
		log.Printf("%s: no text input: %v", k.title, err)
	}
	SetWindowIcon(win)
	host.LinkWindowOwner(win, a.ctx.Window.Handle())
	ctx.Window.Set(win)
	ctx.Window.SetID(id)
	ctx.Focus.Request(k.focus)
	t.win, t.ren, t.ctx, t.id = win, ren, ctx, id
	t.awakeUntil = time.Now().Add(toolAwakeTime)
}

func (t *toolWindow) close() {
	if t.win == nil {
		return
	}
	t.ctx.Fonts.System().ReleaseRenderer(t.ren)
	t.ctx.Destroy()
	_ = t.ren.Destroy()
	_ = t.win.Destroy()
	*t = toolWindow{isShown: t.isShown}
}

// CloseToolWindows closes them all and the popups too, before SDL quits.
func (a *App) CloseToolWindows() {
	for i := range a.tools {
		a.tools[i].close()
	}
	for i := range a.popups {
		a.popups[i].close()
	}
	a.dropPopupCanvas()
}

// otherWindowCount is how many windows there can be beside the main one.
const otherWindowCount = int(toolCount) + popupCount

// otherWindow returns one of them: the tools, then the popups.
func (a *App) otherWindow(i int) *toolWindow {
	if i < toolCount {
		return &a.tools[i]
	}
	return &a.popups[i-toolCount].toolWindow
}

// BeginToolFrames starts a pass: it opens and closes windows and resets the input of those that are open.
func (a *App) BeginToolFrames(dt time.Duration) {
	a.ctx.Window.SetID(0)
	for i := range a.tools {
		t := &a.tools[i]
		switch {
		case !t.isShown:
			t.close()
		case t.win == nil && a.d.OpenWindow != nil:
			a.openTool(i)
		}
	}
	a.updatePopups()
	for i := range otherWindowCount {
		if t := a.otherWindow(i); t.win != nil {
			t.ctx.Frame.Begin(dt)
			a.ctx.Window.SetID(a.mainWindowID())
		}
	}
	a.letClicksThrough(a.ctx.Window.ID() != 0 && (a.ToolWindowFocused() || a.ctx.Window.Handle().GetFlags()&sdl.WINDOW_INPUT_FOCUS != 0))
}

// letClicksThrough decides whether the click that moves the keyboard to another window counts. Between our own windows
// it has to, or every change of window would cost a click.
func (a *App) letClicksThrough(on bool) {
	if on == a.clicksGoThrough {
		return
	}
	a.clicksGoThrough = on
	value := "0"
	if on {
		value = "1"
	}
	sdl.SetHint(sdl.HINT_MOUSE_FOCUS_CLICKTHROUGH, value)
}

func (a *App) mainWindowID() uint32 {
	if a.ctx.Window.Handle() == nil {
		return 0
	}
	id, _ := a.ctx.Window.Handle().GetID()
	return id
}

// HandleToolEvent takes an event that belongs to one of the windows.
func (a *App) HandleToolEvent(ev sdl.Event, windowID uint32) bool {
	for i := range otherWindowCount {
		t := a.otherWindow(i)
		if t.win == nil || t.id != windowID {
			continue
		}
		if w, ok := ev.(*sdl.WindowEvent); ok && w.Event == sdl.WINDOWEVENT_CLOSE {
			t.isShown = false
			if i >= toolCount {
				a.closePopup(i - toolCount)
			}
		}
		t.ctx.Input.HandleEvent(ev)
		t.sawEvent = true
		return true
	}
	return false
}

// ToolWindowFocused reports whether the keyboard is in one of the windows.
func (a *App) ToolWindowFocused() bool {
	for i := range otherWindowCount {
		if t := a.otherWindow(i); t.win != nil && t.win.GetFlags()&sdl.WINDOW_INPUT_FOCUS != 0 {
			return true
		}
	}
	return false
}

// isDue reports whether the window has something new to show. With idle off it follows the main window, which draws
// when the session changed something.
func (t *toolWindow) isDue(now time.Time, idle toolIdle) bool {
	if t.sawEvent || now.Before(t.awakeUntil) {
		return true
	}
	if idle.isOff {
		return idle.mainDrawn.After(t.drawnAt)
	}
	return now.Sub(t.drawnAt) >= idle.gap
}

// toolIdle is the idle setting of the main window, which every tool window follows, and when the main window last drew.
type toolIdle struct {
	gap       time.Duration
	isOff     bool
	mainDrawn time.Time
}

func (a *App) toolIdle() toolIdle {
	prefs := a.d.Prefs.Load()
	gap, isOff, _ := idleBudget(prefs, paceBudget(prefs.FPSCap()))
	return toolIdle{gap: gap, isOff: isOff, mainDrawn: a.lastFrameDrawn}
}

// toolWakeCap is how long the loop may sleep at most, 0 when no window is open.
func (a *App) toolWakeCap() time.Duration {
	wait := time.Duration(0)
	now := time.Now()
	idle := a.toolIdle()
	for i := range otherWindowCount {
		t := a.otherWindow(i)
		if t.win == nil {
			continue
		}
		next := idle.gap
		if idle.isOff {
			next = 0
		}
		if i >= toolCount && a.popups[i-toolCount].isAnimated {
			next = popupAnimRate
		}
		if now.Before(t.awakeUntil) {
			next = toolAwakeRate
		}
		if next > 0 && (wait == 0 || next < wait) {
			wait = next
		}
	}
	return wait
}

// DrawToolWindows draws and presents every window that has something new.
func (a *App) DrawToolWindows() {
	now := time.Now()
	idle := a.toolIdle()
	for i := range a.tools {
		t := &a.tools[i]
		if t.win == nil || !t.isDue(now, idle) {
			continue
		}
		if t.sawEvent {
			t.awakeUntil = now.Add(toolAwakeTime)
		}
		t.sawEvent, t.drawnAt = false, now
		if t.win.GetFlags()&sdl.WINDOW_MINIMIZED == 0 {
			a.drawTool(t, &toolKinds[i])
		}
	}
	for i := range a.popups {
		if p := &a.popups[i]; p.win != nil && a.popupIsDue(p, &popupKinds[i], now, idle) {
			a.drawPopup(i, now)
		}
	}
}

func (a *App) drawTool(t *toolWindow, k *toolKind) {
	a.prepareWindowCtx(t)
	w, h := t.win.GetSize()
	scale := float32(a.UIScale()) / uikit.DefaultScalePct
	_ = t.ren.SetScale(scale*a.ctx.Scale.Device(), scale*a.ctx.Scale.Device())
	_ = t.ren.SetDrawColor(0, 0, 0, 255)
	_ = t.ren.Clear()
	// What does not fit in a small window is cut off rather than squeezed into itself.
	a.paintTool(t.ctx, k, max(int32(float32(w)/scale), k.minW), max(int32(float32(h)/scale), k.minH))
	_ = t.ren.Present()
	a.ctx.Fonts.TakeRequests(t.ctx)
}

// prepareWindowCtx gives the Ctx of a window the fonts and the settings of the main one.
func (a *App) prepareWindowCtx(t *toolWindow) {
	t.ctx.Fonts.ShareFrom(a.ctx)
	t.ctx.Scale.SetUI(a.UIScale())
	t.ctx.Scale.SetDeviceFactor(a.ctx.Scale.Device())
	t.ctx.Fields.SetWordDelete(a.d.Prefs.Load().WordDelete)
}

// paintTool draws the content of a window through its Ctx.
func (a *App) paintTool(ctx *uikit.Ctx, k *toolKind, w, h int32) {
	main := a.ctx
	a.ctx = ctx
	defer func() { a.ctx = main }()
	ctx.Layers.SetWindowRect(sdl.Rect{W: w, H: h})
	ctx.Frame.BeginDraw()
	k.draw(a, w, h)
	ctx.Frame.Finish()
	ctx.Tips.DrawTooltip(w, h)
}
