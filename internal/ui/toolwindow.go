package ui

import (
	"log"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/platform/host"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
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
	toolIdleRate  = 250 * time.Millisecond // what came from the server shows this late at most
)

// noCursor is no cursor SDL has, so the next one asked for is set.
const noCursor sdl.SystemCursor = -1

type toolKind struct {
	title      string
	w, h       int32
	minW, minH int32
	draw       func(a *App, w, h int32)
	focus      string // the field that has the focus at first
}

var toolKinds = [toolCount]toolKind{
	toolSettings: {"AsyncAO: server settings", 960, 640, 640, 360, (*App).drawServerSettings, ""},
	toolCommands: {"AsyncAO: commands", 960, 640, 640, 360, (*App).drawCommandLookup, commandSearchID},
	toolQuick:    {"AsyncAO: quick commands", 380, 560, 300, 260, (*App).drawQuickCommands, commandSearchID},
}

// toolWindow is one of them. Without an opener (tests) it only remembers that it is shown.
type toolWindow struct {
	isShown bool
	win     *sdl.Window
	ren     *sdl.Renderer
	ctx     *Ctx
	id      uint32
	// fontGen is the main Ctx's fontChainGen that the fonts were taken from.
	fontGen    int
	awakeUntil time.Time
	drawnAt    time.Time
	sawEvent   bool
}

func (a *App) toggleTool(kind int) {
	t := &a.tools[kind]
	t.isShown = !t.isShown
	PushWake()
}

// openTool opens the OS window of a tool that is shown and has none.
func (a *App) openTool(kind int) {
	t, k := &a.tools[kind], &toolKinds[kind]
	scale := int32(a.UIScale())
	win, ren, err := a.d.OpenWindow(k.title, k.w*scale/DefaultScalePct, k.h*scale/DefaultScalePct)
	if err != nil {
		log.Printf("%s: %v", k.title, err)
		t.isShown = false
		return
	}
	ctx, err := NewCtx(ren)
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
	host.LinkWindowOwner(win, a.ctx.win)
	ctx.SetWindow(win)
	ctx.FocusField(k.focus)
	ctx.winID, ctx.cursorShown = id, noCursor
	t.win, t.ren, t.ctx, t.id, t.fontGen = win, ren, ctx, id, noFontGen
	t.awakeUntil = time.Now().Add(toolAwakeTime)
}

// noFontGen is no fontChainGen, so a new window takes the fonts over.
const noFontGen = -1

func (t *toolWindow) close() {
	if t.win == nil {
		return
	}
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
	a.ctx.winID = 0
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
			t.ctx.BeginFrame(dt)
			a.ctx.winID = a.mainWindowID()
		}
	}
	a.letClicksThrough(a.ctx.winID != 0 && (a.ToolWindowFocused() || a.ctx.win.GetFlags()&sdl.WINDOW_INPUT_FOCUS != 0))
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
	if a.ctx.win == nil {
		return 0
	}
	id, _ := a.ctx.win.GetID()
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
		t.ctx.HandleEvent(ev)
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

// isDue reports whether the window has something new to show.
func (t *toolWindow) isDue(now time.Time) bool {
	return t.sawEvent || now.Before(t.awakeUntil) || now.Sub(t.drawnAt) >= toolIdleRate
}

// toolWakeCap is how long the loop may sleep at most, 0 when no window is open.
func (a *App) toolWakeCap() time.Duration {
	wait := time.Duration(0)
	now := time.Now()
	for i := range otherWindowCount {
		t := a.otherWindow(i)
		if t.win == nil {
			continue
		}
		next := toolIdleRate
		if i >= toolCount && a.popups[i-toolCount].isAnimated {
			next = popupAnimRate
		}
		if now.Before(t.awakeUntil) {
			next = toolAwakeRate
		}
		if wait == 0 || next < wait {
			wait = next
		}
	}
	return wait
}

// DrawToolWindows draws and presents every window that has something new.
func (a *App) DrawToolWindows() {
	now := time.Now()
	for i := range a.tools {
		t := &a.tools[i]
		if t.win == nil || !t.isDue(now) {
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
		if p := &a.popups[i]; p.win != nil && a.popupIsDue(p, &popupKinds[i], now) {
			a.drawPopup(i, now)
		}
	}
}

func (a *App) drawTool(t *toolWindow, k *toolKind) {
	a.prepareWindowCtx(t)
	w, h := t.win.GetSize()
	scale := float32(a.UIScale()) / DefaultScalePct
	_ = t.ren.SetScale(scale*a.ctx.devScale, scale*a.ctx.devScale)
	_ = t.ren.SetDrawColor(0, 0, 0, 255)
	_ = t.ren.Clear()
	// What does not fit in a small window is cut off rather than squeezed into itself.
	a.paintTool(t.ctx, k, max(int32(float32(w)/scale), k.minW), max(int32(float32(h)/scale), k.minH))
	_ = t.ren.Present()
	a.askForFonts(t.ctx)
}

// prepareWindowCtx gives the Ctx of a window the fonts and the settings of the main one.
func (a *App) prepareWindowCtx(t *toolWindow) {
	a.shareFonts(t)
	if pct := a.UIScale(); int(t.ctx.uiPct) != pct {
		t.ctx.SetUIScale(pct)
	}
	t.ctx.SetDeviceScaleFactor(a.ctx.devScale)
	t.ctx.SetWordDelete(a.d.Prefs.Load().WordDelete)
	t.ctx.activeShape = a.ctx.activeShape
}

// askForFonts makes the main Ctx load the faces for a script that a window has none for; shareFonts brings them there.
func (a *App) askForFonts(ctx *Ctx) {
	if ctx.wantFallback && !a.ctx.fallbackAsked {
		a.ctx.wantFallback, a.ctx.fallbackAsked = true, true
	}
	if ctx.wantCJK && !a.ctx.cjkAsked {
		a.ctx.wantCJK, a.ctx.cjkAsked = true, true
	}
}

// paintTool draws the content of a window through its Ctx.
func (a *App) paintTool(ctx *Ctx, k *toolKind, w, h int32) {
	main := a.ctx
	a.ctx = ctx
	defer func() { a.ctx = main }()
	ctx.BeginDraw()
	k.draw(a, w, h)
	ctx.FinishFrame()
	ctx.drawTooltip(w, h)
}

// shareFonts gives a window the fonts of the main one.
func (a *App) shareFonts(t *toolWindow) {
	from := a.ctx
	if t.fontGen == from.fontChainGen {
		return
	}
	t.fontGen = from.fontChainGen
	t.ctx.SetFontChain(from.fontNames, from.fontChain)
	t.ctx.SetChromeFont(from.chromeData)
	t.ctx.SetFallbackFonts(from.fallbackData)
	t.ctx.SetCJKFonts(from.cjkData)
	t.ctx.SetEmojiFont(from.emojiData)
}

// notePointerWindow moves the pointer out of a Ctx whose window it is not over. A drag that left the window goes on.
func (c *Ctx) notePointerWindow() {
	away := c.winID != 0 && !c.mouseDown && sdl.GetMouseFocusID() != c.winID
	if away {
		c.mouseX, c.mouseY = -1, -1
	} else if c.pointerAway {
		c.cursorShown = noCursor // the other window may have set another
	}
	c.pointerAway = away
}
