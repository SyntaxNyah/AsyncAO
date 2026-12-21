package ui

import (
	"log"
	"time"
	"unsafe"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// Popups in windows of their own. A popup looks and works the same inside AsyncAO and in its own window, because the
// same code draws it: for a window it draws into a texture of the main renderer, and the window, which has no frame,
// shows a copy of that. The user decides for all popups in the settings and for one with its pop-out button.

// The popups that can have a window, indexes of App.popups.
const (
	popupPreview = iota
	popupStyle
	popupFavEmotes
	popupPair
	popupEvidence
	popupTimer
	popupMod
	popupCM
	popupDebug
	popupCount
)

const (
	popupOrigin      = floatWinMargin        // where the panels draw themselves, the nearest they come to the edge
	popupAnimRate    = 33 * time.Millisecond // while something in the popup moves by itself
	popupButtonSize  = int32(18)             // the pop-out button
	popupButtonRoom  = popupButtonSize + 4   // what it takes from the title bar
	popupGrabbable   = 40                    // so much of a window's corner must be on a display
	popupPixelFormat = sdl.PIXELFORMAT_ABGR8888
	popupPixelBytes  = 4
)

// popupKind describes one popup.
type popupKind struct {
	name, title string
	layer       floatLayer // floatNone for the emote preview, which is no floating panel
	// takesKeys is false for a popup without text fields: the keyboard then stays with the main window.
	takesKeys bool
	// followsStage is for a popup that shows something moving at the stage's pace.
	followsStage bool
	// swap exchanges the place, the size and the dragging of the popup with g, so a window has its own.
	swap func(a *App, g *floatWin)
}

var popupKinds = [popupCount]popupKind{
	popupPreview:   {name: "preview", title: "Emote preview", swap: (*App).swapPreviewGeometry},
	popupStyle:     {name: "style", title: "Sprite style", layer: floatStyle, takesKeys: true, followsStage: true, swap: (*App).swapStyleGeometry},
	popupFavEmotes: {name: "favEmotes", title: "Favourite emotes", layer: floatFavEmotes, swap: (*App).swapFavGeometry},
	popupPair:      {name: "pair", title: "Pairing", layer: floatPair, takesKeys: true, swap: func(a *App, g *floatWin) { a.pairWin, *g = *g, a.pairWin }},
	popupEvidence:  {name: "evidence", title: "Evidence", layer: floatEvidence, takesKeys: true, swap: func(a *App, g *floatWin) { a.evidWin, *g = *g, a.evidWin }},
	popupTimer:     {name: "timer", title: "Timer", layer: floatTimer, swap: func(a *App, g *floatWin) { a.timerWin, *g = *g, a.timerWin }},
	popupMod:       {name: "mod", title: "Moderation", layer: floatModDash, takesKeys: true, swap: func(a *App, g *floatWin) { a.modWin, *g = *g, a.modWin }},
	popupCM:        {name: "cm", title: "Area control", layer: floatCM, takesKeys: true, swap: func(a *App, g *floatWin) { a.cmWin, *g = *g, a.cmWin }},
	popupDebug:     {name: "debug", title: "Debug", layer: floatDebug, takesKeys: true, swap: func(a *App, g *floatWin) { a.debugWin, *g = *g, a.debugWin }},
}

func (a *App) swapPreviewGeometry(g *floatWin) {
	a.previewOffX, g.x = g.x, a.previewOffX
	a.previewOffY, g.y = g.y, a.previewOffY
	a.previewUserH, g.h = g.h, a.previewUserH
	a.previewDrag, g.dragging = g.dragging, a.previewDrag
	a.previewResize, g.resizing = g.resizing, a.previewResize
}

func (a *App) swapStyleGeometry(g *floatWin) {
	a.activeScreen().styleBoxX, g.x = g.x, a.activeScreen().styleBoxX
	a.activeScreen().styleBoxY, g.y = g.y, a.activeScreen().styleBoxY
	a.activeScreen().styleBoxUserW, g.w = g.w, a.activeScreen().styleBoxUserW
	a.activeScreen().styleBoxPlaced, g.placed = g.placed, a.activeScreen().styleBoxPlaced
	a.activeScreen().styleBoxDragging, g.dragging = g.dragging, a.activeScreen().styleBoxDragging
	a.activeScreen().styleBoxResizing, g.resizing = g.resizing, a.activeScreen().styleBoxResizing
	a.activeScreen().styleBoxGrabDX, g.grabDX = g.grabDX, a.activeScreen().styleBoxGrabDX
	a.activeScreen().styleBoxGrabDY, g.grabDY = g.grabDY, a.activeScreen().styleBoxGrabDY
}

func (a *App) swapFavGeometry(g *floatWin) {
	a.activeScreen().favBoxX, g.x = g.x, a.activeScreen().favBoxX
	a.activeScreen().favBoxY, g.y = g.y, a.activeScreen().favBoxY
	a.activeScreen().favBoxPlaced, g.placed = g.placed, a.activeScreen().favBoxPlaced
	a.activeScreen().favBoxDragging, g.dragging = g.dragging, a.activeScreen().favBoxDragging
}

// popupWindow is the window of one popup.
type popupWindow struct {
	toolWindow
	// isOut says that the popup has its own window rather than a place in the main one.
	isOut bool
	// failed says that the system gave us no window; the popup then stays inside until the next start.
	failed bool
	isOpen bool // its first picture was shown

	geometry         floatWin
	canvasW, canvasH int32    // the most room the popup may take
	frame            sdl.Rect // what it covered on the canvas in the last drawing
	firstPlace       sdl.Point
	hasPlace         bool // there is a first place

	picture            *sdl.Texture // of the window's own renderer
	pictureW, pictureH int32

	isMoving     bool
	grabX, grabY int32
	dragArea     sdl.Rect // where the window is held to move it, in the popup's coordinates
	systemDrags  bool     // the system moves the window, as a program can't on Wayland
	isAnimated   bool
	saidError    bool
}

// PopupOpener opens a hidden window without a frame and with its own renderer; the caller destroys both.
type PopupOpener func(title string, w, h int32, takesKeys bool) (*sdl.Window, *sdl.Renderer, error)

// updatePopups decides which popups have a window, and opens and closes those.
func (a *App) updatePopups() {
	prefs := a.d.Prefs.Load()
	anyOpen := false
	for i := range a.popups {
		p, k := &a.popups[i], &popupKinds[i]
		wasOut := p.isOut
		p.isOut = a.d.OpenPopup != nil && !p.failed && prefs.PopupInWindow(k.name)
		id := floatID{layer: k.layer}
		if wasOut && !p.isOut && p.win != nil {
			if k.layer == floatNone {
				a.openSpritePreview()
			} else {
				a.openFloatWindow(id)
			}
		}
		wanted := p.isOut && a.popupShown(i)
		switch {
		case !wanted && p.win != nil:
			p.close()
		case !wanted:
		case p.win == nil:
			a.openPopupWindow(p, k)
		}
		if k.layer == floatNone {
			if p.isOut && !wasOut {
				a.ctx.Layers.Close(previewLayerID)
			}
			if p.isOut && p.win != nil {
				a.openSpritePreviewIn(p.ctx)
			}
		} else {
			if p.isOut && p.win != nil {
				if !wasOut {
					a.closeFloatWindow(id)
				}
				if !p.ctx.Layers.IsOpen(id.widgetID()) {
					p.ctx.Layers.Open(id.widgetID(), uikit.LayerFloating, uikit.CloseOpts{Escape: floatLayerClosable(k.layer)})
				}
			}
			a.floatIsOut[k.layer] = p.isOut
		}
		if p.isOut != wasOut {
			var inside floatWin
			k.swap(a, &inside)
			inside.isOut = p.isOut
			k.swap(a, &inside)
		}
		anyOpen = anyOpen || p.win != nil
	}
	if !anyOpen {
		a.dropPopupCanvas()
	}
}

// popupShown reports whether the user has the popup open, wherever it is.
func (a *App) popupShown(i int) bool {
	if i == popupPreview {
		return a.previewBase != "" && a.previewInOwnWindow()
	}
	if a.popups[i].isOut && a.popups[i].ctx != nil {
		return a.popups[i].ctx.Layers.IsOpen(floatID{layer: popupKinds[i].layer}.widgetID())
	}
	return a.activeState().room != nil && a.activeState().sess != nil && a.panelShown(floatID{layer: popupKinds[i].layer})
}

func (a *App) previewIsOut() bool { return a.popups[popupPreview].isOut }

// closePopup closes a popup like its own close button.
func (a *App) closePopup(i int) {
	switch i {
	case popupPreview:
		a.closeSpritePreview()
	case popupFavEmotes:
		a.closeFloatPanel(floatFavEmotes)
	default:
		a.closeFloatPanel(popupKinds[i].layer)
	}
}

// switchPopup moves one popup out of the main window or back into it.
func (a *App) switchPopup(i int) {
	a.popups[i].failed = false
	a.d.Prefs.Update(func(s *config.Settings) {
		s.ChangePopup(popupKinds[i].name, func(p *config.PopupPref) { p.Switched = !p.Switched })
	})
	uikit.PushWake()
}

func (a *App) openPopupWindow(p *popupWindow, k *popupKind) {
	fail := func(err error) {
		log.Printf("%s: no window: %v", k.title, err)
		p.close()
		p.failed, p.isOut = true, false
	}
	win, ren, err := a.d.OpenPopup("AsyncAO: "+k.title, popupGrabbable, popupGrabbable, k.takesKeys)
	if err != nil {
		fail(err)
		return
	}
	p.win, p.ren = win, ren
	// The main renderer draws the popup, so the Ctx and its text textures belong to that one.
	if p.ctx, err = uikit.NewCtx(a.ctx.Ren, ChatTabRank, a.d.Text); err != nil {
		fail(err)
		return
	}
	if p.id, err = win.GetID(); err != nil {
		fail(err)
		return
	}
	if k.takesKeys {
		if err := win.StartTextInput(); err != nil {
			log.Printf("%s: no text input: %v", k.title, err)
		}
	}
	SetWindowIcon(win)
	if a.ctx.Window.Handle() != nil {
		if err := win.SetParent(a.ctx.Window.Handle()); err != nil {
			log.Printf("%s: does not stay above the main window: %v", k.title, err)
		}
	}
	p.ctx.Window.Set(win)
	p.ctx.Window.SetID(p.id)
	p.systemDrags = sdl.GetCurrentVideoDriver() == "wayland"
	p.canvasW, p.canvasH = a.popupRoom()
	a.placePopup(p, k)
	p.awakeUntil = time.Now().Add(toolAwakeTime)
}

// popupRoom is the usable size of the primary display, in the kit's units.
func (a *App) popupRoom() (w, h int32) {
	w, h = a.winW, a.winH
	if b, err := sdl.GetDisplayUsableBounds(0); err == nil {
		pct := int32(a.UIScale())
		w, h = b.W*uikit.DefaultScalePct/pct, b.H*uikit.DefaultScalePct/pct
	}
	return w, h
}

// placePopup finds the first place and size of a window: the last one, or where the popup is in the main window.
func (a *App) placePopup(p *popupWindow, k *popupKind) {
	saved := a.d.Prefs.Load().Popups[k.name]
	if saved.HasPlace {
		p.geometry = floatWin{w: int32(saved.W), h: int32(saved.H)}
		p.firstPlace, p.hasPlace = sdl.Point{X: int32(saved.X), Y: int32(saved.Y)}, true
		return
	}
	inside := a.previewFrameRect
	if k.layer != floatNone {
		inside = a.floatRect(floatID{layer: k.layer}, a.winW, a.winH)
	}
	// The window starts with the size the popup has inside.
	var now floatWin
	k.swap(a, &now)
	p.geometry = floatWin{w: now.w, h: now.h}
	k.swap(a, &now)
	if inside.W <= 0 || a.ctx.Window.Handle() == nil {
		return
	}
	pct := int32(a.UIScale())
	x, y := a.ctx.Window.Handle().GetPosition()
	p.firstPlace, p.hasPlace = sdl.Point{X: x + inside.X*pct/uikit.DefaultScalePct, Y: y + inside.Y*pct/uikit.DefaultScalePct}, true
}

func (p *popupWindow) close() {
	if p.picture != nil {
		_ = p.picture.Destroy()
	}
	if p.ctx != nil && p.ren != nil {
		p.ctx.Fonts.System().ReleaseRenderer(p.ren)
	}
	if p.ctx != nil {
		p.ctx.Destroy()
	}
	if p.ren != nil {
		_ = p.ren.Destroy()
	}
	if p.win != nil {
		_ = p.win.Destroy()
	}
	*p = popupWindow{isOut: p.isOut, failed: p.failed}
}

// popupIsDue reports whether the popup has something new to show.
func (a *App) popupIsDue(p *popupWindow, k *popupKind, now time.Time, idle toolIdle) bool {
	if p.isDue(now, idle) {
		return true
	}
	moves := p.isAnimated || (k.followsStage && a.lastFrameDrawn.After(p.drawnAt))
	return moves && now.Sub(p.drawnAt) >= popupAnimRate
}

// drawPopup draws one popup and shows it in its window.
func (a *App) drawPopup(i int, now time.Time) {
	p, k := &a.popups[i], &popupKinds[i]
	hadInput := p.sawEvent
	if hadInput {
		p.awakeUntil = now.Add(toolAwakeTime)
	}
	p.sawEvent, p.drawnAt, p.isAnimated = false, now, false
	a.prepareWindowCtx(&p.toolWindow)
	p.ctx.Tips.SetHoverPreview(a.d.Prefs.Load().SpritePreviewOn, a.d.Prefs.PreviewHoverDelay())

	// The panels draw at a fixed place on the canvas, whatever their place in the main window.
	p.geometry.x, p.geometry.y, p.geometry.placed = popupOrigin, popupOrigin, true
	w, h := previewMaxW+2*pad, previewMaxH+previewCaptionH+2*pad // the preview only knows its size once it is drawn
	if k.layer != floatNone {
		k.swap(a, &p.geometry)
		p.frame = a.floatRect(floatID{layer: k.layer}, p.canvasW, p.canvasH)
		k.swap(a, &p.geometry)
		w, h = p.frame.X+p.frame.W, p.frame.Y+p.frame.H
	}
	ren, scale := a.ctx.Ren, float32(a.UIScale())/uikit.DefaultScalePct*a.ctx.Scale.Device()
	if !a.fitPopupCanvas(int32(float32(w)*scale)+1, int32(float32(h)*scale)+1) {
		return
	}
	before := ren.GetRenderTarget()
	if err := ren.SetRenderTarget(a.popupCanvas); err != nil {
		return
	}
	_ = ren.SetScale(scale, scale)
	_ = ren.SetClipRect(nil)
	_ = ren.SetDrawColor(0, 0, 0, 255)
	_ = ren.Clear()
	wasHeld := p.isMoving || p.geometry.resizing
	a.paintPopup(i)
	if p.frame.W > 0 && a.popupShown(i) { // without one, as while a sprite loads, the window keeps its picture
		if err := a.showPopup(p, scale); err != nil && !p.saidError {
			log.Printf("%s: %v", k.title, err)
			p.saidError = true
		}
	}
	_ = ren.SetRenderTarget(before)
	a.ctx.Fonts.TakeRequests(p.ctx)

	if wasHeld && !p.isMoving && !p.geometry.resizing {
		a.rememberPopup(p, k)
	}
	if hadInput {
		a.NoteInteraction() // the stage may look different now
	}
}

// fitPopupCanvas makes the texture the popups are drawn on at least that large.
func (a *App) fitPopupCanvas(w, h int32) bool {
	if a.popupCanvas != nil && w <= a.popupCanvasW && h <= a.popupCanvasH {
		return true
	}
	w, h = max(w, a.popupCanvasW), max(h, a.popupCanvasH)
	a.dropPopupCanvas()
	canvas, err := a.ctx.Ren.CreateTexture(uint32(popupPixelFormat), sdl.TEXTUREACCESS_TARGET, w, h)
	if err != nil {
		return false
	}
	a.popupCanvas, a.popupCanvasW, a.popupCanvasH = canvas, w, h
	return true
}

func (a *App) dropPopupCanvas() {
	if a.popupCanvas != nil {
		_ = a.popupCanvas.Destroy()
		a.popupCanvas, a.popupCanvasW, a.popupCanvasH = nil, 0, 0
	}
}

// paintPopup runs the normal drawing code of a popup with the Ctx, the geometry and the mouse of its window.
func (a *App) paintPopup(i int) {
	p, k := &a.popups[i], &popupKinds[i]
	c, id := p.ctx, floatID{layer: k.layer}
	pressed := c.Input.Pressed()

	c.Layers.SetWindowRect(sdl.Rect{W: p.canvasW, H: p.canvasH})
	c.Frame.BeginDraw()
	main, winW, winH, owner, previewInside := a.ctx, a.winW, a.winH, a.mouseOwner, a.previewFrameRect
	if p.geometry.resizing && !c.Input.MouseDown() {
		c.Input.TakeClick() // the end of a resize is no click on what is under it
	}
	k.swap(a, &p.geometry)
	a.ctx, a.drawnPopup, a.mouseOwner, a.winW, a.winH = c, p, id, p.canvasW, p.canvasH
	defer func() {
		k.swap(a, &p.geometry)
		a.ctx, a.drawnPopup, a.mouseOwner, a.winW, a.winH = main, nil, owner, winW, winH
		a.previewFrameRect = previewInside
	}()

	if k.layer != floatNone {
		a.drawFloat(id, p.canvasW, p.canvasH, &pressed)
	} else {
		a.previewFrameRect = p.frame
		a.handlePreviewInput(uikit.ID("App.paintPopup/handlePreviewInput"))
		if a.previewBase != "" {
			a.drawSpritePreview(0, 0, a.previewOutName)
		}
		p.frame = a.previewFrameRect
	}
	if c.Input.Esc() && c.Dropdowns.Open() == uikit.NoWidget && a.popupShown(i) {
		a.closePopup(i)
	}
	c.Frame.Finish()
	c.Tips.DrawTooltip(p.frame.X+p.frame.W, p.frame.Y+p.frame.H)
	if !k.takesKeys { // a pick puts the caret into the chat field, which the main window has
		c.Focus.PassRequest(main)
	}
}

// showPopup copies what the popup covers on the canvas into its window and gives the window that size.
func (a *App) showPopup(p *popupWindow, scale float32) error {
	p.ctx.Window.SetOrigin(p.frame.X, p.frame.Y)
	from := sdl.Rect{X: int32(float32(p.frame.X) * scale), Y: int32(float32(p.frame.Y) * scale),
		W: max(int32(float32(p.frame.W)*scale), 1), H: max(int32(float32(p.frame.H)*scale), 1)}
	pitch := int(from.W) * popupPixelBytes
	if need := pitch * int(from.H); need > len(a.popupPixels) {
		a.popupPixels = make([]byte, need)
	}
	if err := a.ctx.Ren.ReadPixels(&from, uint32(popupPixelFormat), unsafe.Pointer(&a.popupPixels[0]), pitch); err != nil {
		return err
	}
	if p.picture == nil || p.pictureW != from.W || p.pictureH != from.H {
		if p.picture != nil {
			_ = p.picture.Destroy()
			p.picture = nil
		}
		picture, err := p.ren.CreateTexture(uint32(popupPixelFormat), sdl.TEXTUREACCESS_STREAMING, from.W, from.H)
		if err != nil {
			return err
		}
		_ = picture.SetBlendMode(sdl.BLENDMODE_NONE)
		p.picture, p.pictureW, p.pictureH = picture, from.W, from.H
	}
	if err := p.picture.Update(nil, unsafe.Pointer(&a.popupPixels[0]), pitch); err != nil {
		return err
	}

	pct := int32(a.UIScale())
	w, h := max(p.frame.W*pct/uikit.DefaultScalePct, 1), max(p.frame.H*pct/uikit.DefaultScalePct, 1)
	if nowW, nowH := p.win.GetSize(); nowW != w || nowH != h {
		p.win.SetSize(w, h)
	}
	if p.systemDrags {
		area := p.dragArea
		if err := p.win.SetDragArea(sdl.Rect{X: (area.X - p.frame.X) * pct / uikit.DefaultScalePct, Y: (area.Y - p.frame.Y) * pct / uikit.DefaultScalePct,
			W: area.W * pct / uikit.DefaultScalePct, H: area.H * pct / uikit.DefaultScalePct}); err != nil {
			return err
		}
	}
	if err := p.ren.Copy(p.picture, nil, nil); err != nil {
		return err
	}
	if !p.isOpen {
		p.isOpen = true
		a.putPopup(p, w, h)
		// The user goes on typing in the main window.
		sdl.SetHint(sdl.HINT_WINDOW_ACTIVATE_WHEN_SHOWN, "0")
		err := p.win.Show()
		sdl.SetHint(sdl.HINT_WINDOW_ACTIVATE_WHEN_SHOWN, "1")
		if err != nil {
			return err
		}
	}
	return p.ren.Present()
}

// putPopup gives a window its first place; without one, that is at the right of the main window.
func (a *App) putPopup(p *popupWindow, w, h int32) {
	x, y := p.firstPlace.X, p.firstPlace.Y
	if !p.hasPlace {
		if a.ctx.Window.Handle() == nil {
			return
		}
		x, y = a.ctx.Window.Handle().GetPosition()
		mainW, mainH := a.ctx.Window.Handle().GetSize()
		x, y = x+mainW-w-2*pad, y+(mainH-h)/2
	}
	p.win.SetPosition(keepOnDisplays(x, y, w, h))
}

// keepOnDisplays returns x, y if the window can be grabbed there, else the middle of the primary display.
func keepOnDisplays(x, y, w, h int32) (int32, int32) {
	n, err := sdl.GetNumVideoDisplays()
	if err != nil {
		return x, y
	}
	for i := range n {
		b, err := sdl.GetDisplayUsableBounds(i)
		if err == nil && x+popupGrabbable >= b.X && x+popupGrabbable < b.X+b.W && y+popupGrabbable >= b.Y && y+popupGrabbable < b.Y+b.H {
			return x, y
		}
	}
	b, err := sdl.GetDisplayUsableBounds(0)
	if err != nil {
		return x, y
	}
	return b.X + (b.W-w)/2, b.Y + (b.H-h)/2
}

// rememberPopup saves the place and the size after the user changed one of them.
func (a *App) rememberPopup(p *popupWindow, k *popupKind) {
	x, y := p.win.GetPosition()
	a.d.Prefs.Update(func(s *config.Settings) {
		s.ChangePopup(k.name, func(pref *config.PopupPref) {
			pref.HasPlace = true
			pref.X, pref.Y, pref.W, pref.H = int(x), int(y), int(p.geometry.w), int(p.geometry.h)
		})
	})
}

// movePopup moves the window that is being drawn while its handle is held.
func (a *App) movePopup(handle sdl.Rect, pressed *bool) {
	p, c := a.drawnPopup, a.ctx
	p.dragArea = handle
	if p.systemDrags {
		return
	}
	if *pressed && c.Input.Hovering(handle) {
		*pressed = false
		p.isMoving = true
		pct := int32(a.UIScale())
		px, py := c.Input.PressInWindow()
		p.grabX, p.grabY = px*pct/uikit.DefaultScalePct, py*pct/uikit.DefaultScalePct
	}
	if !p.isMoving {
		return
	}
	// The mouse in the window's coordinates stays the same while the window follows it.
	x, y := sdl.GetGlobalMouseState()
	p.win.SetPosition(x-p.grabX, y-p.grabY)
	p.isMoving = c.Input.MouseDown()
}

// popupButton draws the button that moves the panel being drawn out of the main window or back, at the right end of
// its title bar, and returns what is left of handle to drag it by.
func (a *App) popupButton(handle sdl.Rect) sdl.Rect {
	i := a.drawnPopupKind()
	if i < 0 || a.d.OpenPopup == nil || handle.W < 2*popupButtonRoom {
		return handle
	}
	b := sdl.Rect{X: handle.X + handle.W - popupButtonSize, Y: handle.Y + (handle.H-popupButtonSize)/2, W: popupButtonSize, H: popupButtonSize}
	a.drawPopupButton(uikit.ID("App.popupButton/drawPopupButton"), i, b)
	handle.W -= popupButtonRoom
	return handle
}

func (a *App) drawPopupButton(id uikit.WidgetID, i int, b sdl.Rect) {
	c := a.ctx
	col := uikit.ColPanelHi
	if c.Input.Hovering(b) {
		col = uikit.ColAccent
	}
	c.Draw.Fill(b, col)
	drawToolIcon(c, iconPopOut, b, uikit.ColText)
	if a.drawnPopup != nil {
		c.Tips.Tooltip(b, "Put it back into the main window")
	} else {
		c.Tips.Tooltip(b, "Open it in a window of its own")
	}
	if c.Input.Pressable(id.With("b"), b, uikit.PressOpts{}).Clicked {
		c.Input.TakeClick()
		a.switchPopup(i)
	}
}

// drawnPopupKind is the index of the floating panel being drawn, -1 for one that stays inside.
func (a *App) drawnPopupKind() int {
	for i := range popupKinds {
		if l := popupKinds[i].layer; l != floatNone && l == a.drawnFloat {
			return i
		}
	}
	return -1
}
