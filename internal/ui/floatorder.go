package ui

import (
	"slices"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// The order of the floating windows, and which of them has the mouse. The kit has no z-order, so every window drawn
// under the cursor would react to the same click; only the topmost one gets the real mouse, and the rest draw as if it
// were elsewhere.

// floatLayer is one kind of floating window. Windows that open together stack in this order.
type floatLayer int

const (
	floatNone floatLayer = iota
	floatClient
	floatExtras
	floatTornWidget // item = the Extras widget's id
	floatFavEmotes
	floatStyle
	floatPair
	floatModDash
	floatDebug
	floatFxPicker
	floatColorWheel
	floatCM
	floatEvidence
	floatEvidInspector
	floatTimer
	floatLogin
	floatPairPopup
	floatModcall
	floatMessages
	floatBan
	floatTornTab // item = index in tornTabTable

	// These stay above the windows in floatZ, the later one on top.
	floatPieces
	floatPalette
	floatInvite
	floatHotkeys
	floatLayerCount
)

// floatID names one floating window; item tells apart the kinds that can be open several times.
type floatID struct {
	layer floatLayer
	item  int
}

// widgetID returns the stable kit id for this floating window.
func (id floatID) widgetID() uikit.WidgetID {
	return uikit.ID("floating-window").At(int(id.layer)).At(id.item)
}

// floatOpen reports whether a panel is open in the main window, even if a full-screen popup hides it for now.
func (a *App) floatOpen(id floatID) bool { return !a.floatIsOut[id.layer] && a.panelShown(id) }

func floatLayerGlobal(layer floatLayer) bool {
	switch layer {
	case floatClient, floatExtras, floatTornWidget, floatFavEmotes, floatTimer, floatTornTab, floatPieces, floatPalette, floatHotkeys:
		return true
	}
	return false
}

func floatLayerClosable(layer floatLayer) bool {
	switch layer {
	case floatExtras, floatStyle, floatPair, floatModDash, floatDebug, floatFxPicker, floatColorWheel,
		floatCM, floatEvidence, floatTimer, floatLogin, floatPairPopup, floatModcall, floatMessages, floatBan, floatPieces:
		return true
	}
	return false
}

func (a *App) openFloatWindow(id floatID) {
	if a.ctx == nil {
		return
	}
	if id.layer == floatEvidence && a.activeScreen().evidInspectorDetached {
		a.openFloatWindow(floatID{layer: floatEvidInspector})
	}
	opts := uikit.CloseOpts{Escape: floatLayerClosable(id.layer)}
	kind := uikit.LayerFloating
	if id.layer == floatPalette {
		kind = uikit.LayerModal
	}
	if id.layer == floatFavEmotes {
		a.d.Prefs.Update(func(s *config.Settings) { s.FavEmoteBox = true })
	}
	if floatLayerGlobal(id.layer) {
		a.ctx.Layers.Open(id.widgetID(), kind, opts)
		return
	}
	a.openTabLayer(id.widgetID(), kind, opts)
}

func (a *App) openFloatPanel(layer floatLayer) { a.openFloatWindow(floatID{layer: layer}) }

func (a *App) toggleFloatPanel(layer floatLayer) {
	if a.floatPanelOpen(floatID{layer: layer}) {
		a.closeFloatPanel(layer)
		return
	}
	a.openFloatPanel(layer)
}

func (a *App) closeFloatWindow(id floatID) {
	if a.ctx == nil {
		return
	}
	if id.layer == floatEvidence {
		a.closeFloatWindow(floatID{layer: floatEvidInspector})
	}
	if id.layer == floatFavEmotes {
		a.d.Prefs.Update(func(s *config.Settings) { s.FavEmoteBox = false })
	}
	if floatLayerGlobal(id.layer) {
		a.ctx.Layers.Close(id.widgetID())
		return
	}
	a.closeTabLayer(id.widgetID())
}

func (a *App) floatPanelOpen(id floatID) bool {
	if a.ctx == nil {
		return false
	}
	if floatLayerGlobal(id.layer) {
		return a.ctx.Layers.IsOpen(id.widgetID())
	}
	return a.tabLayerOpen(id.widgetID())
}

func (a *App) beginFloatPanel(id floatID, r sdl.Rect) bool {
	if floatLayerGlobal(id.layer) {
		return a.ctx.Layers.Begin(id.widgetID(), r)
	}
	return a.beginTabLayer(id.widgetID(), r)
}

func (a *App) takeFloatPanelClosed(id floatID) (uikit.CloseReason, bool) {
	if floatLayerGlobal(id.layer) {
		return a.ctx.Layers.TakeClosed(id.widgetID())
	}
	return a.takeTabLayerClosed(id.widgetID())
}

// panelShown reports whether the user has a panel open, here or in its own window.
func (a *App) panelShown(id floatID) bool {
	if id.layer == floatPieces && a.ctx.Layers.IsOpen(paletteLayerID) {
		return false // it steps aside for the palette without losing its retained open state
	}
	return a.floatPanelOpen(id)
}

// restoreFloatLayers opens saved floating surfaces once at startup.
func (a *App) restoreFloatLayers() {
	if a.floatLayersRestored {
		return
	}
	a.floatLayersRestored = true
	a.ensureClassicOv()
	if a.d.Prefs.Load().FavEmoteBox {
		a.openFloatPanel(floatFavEmotes)
	}
	for i := range tornTabTable {
		if _, ok := a.classicOv[tornTabTable[i].key]; ok && !a.tabHidden(tornTabTable[i].id) {
			a.openFloatWindow(floatID{layer: floatTornTab, item: i})
		}
	}
}

// floatRect is an open window's rect.
func (a *App) floatRect(id floatID, w, h int32) sdl.Rect {
	switch id.layer {
	case floatClient:
		return a.clientWinRect(w, h)
	case floatExtras:
		return a.extrasBoxRect(w, h)
	case floatTornWidget:
		return a.detachedBoxRect(a.tornWidgetIndex(id.item), w, h)
	case floatFavEmotes:
		return a.favBoxRect(w, h)
	case floatStyle:
		r, _ := a.styleBoxRect(w, h)
		return r
	case floatPair:
		return a.pairPanelRect(w, h)
	case floatModDash:
		return a.modDashRect(w, h)
	case floatDebug:
		return a.debugPanelRect(w, h)
	case floatFxPicker:
		return a.fxPickerRect(w, h)
	case floatColorWheel:
		return a.icColorWheelRect(w, h)
	case floatCM:
		return a.cmPanelRect(w, h)
	case floatEvidence:
		return a.evidPanelRect(w, h)
	case floatEvidInspector:
		return a.evidInspectorRect(w, h)
	case floatTimer:
		return a.timerPanelRect(w, h)
	case floatLogin:
		return a.loginPanelRect(w, h)
	case floatPairPopup:
		return a.pairPopPanelRect(w, h)
	case floatModcall:
		return a.modcallPanelRect(w, h)
	case floatMessages:
		return a.msgPanelRect(w, h)
	case floatBan:
		return a.banBoxRect(w, h)
	case floatTornTab:
		if r, ok := a.tornTabRect(tornTabTable[id.item].key, w, h); ok && r.W >= classicMinPx && r.H >= classicMinPx {
			return r
		}
	case floatPieces:
		return a.toolboxPiecesRect(w, h)
	case floatPalette:
		return sdl.Rect{W: w, H: h} // a click outside closes it, so it owns the whole window
	case floatInvite:
		return a.inviteToastRect(w)
	case floatHotkeys:
		return a.hkSheetRect(w, h)
	}
	return sdl.Rect{}
}

// floatMoving reports whether a window is being dragged or resized; it keeps the mouse even when the cursor outruns it.
func (a *App) floatMoving(id floatID) bool {
	busy := func(fw *floatWin) bool { return fw.dragging || fw.resizing }
	switch id.layer {
	case floatClient:
		return busy(&a.clientWin) || a.clientPanning
	case floatExtras:
		return a.extrasDragging || a.extrasPressing || a.extrasResizing
	case floatTornWidget:
		return (a.extrasDetachDragging || a.extrasDetachResizing) && a.tornWidgetIndex(id.item) == a.extrasDetachIdx
	case floatFavEmotes:
		return a.activeScreen().favBoxDragging
	case floatStyle:
		return a.activeScreen().styleBoxDragging || a.activeScreen().styleBoxResizing
	case floatPair:
		return busy(&a.pairWin)
	case floatModDash:
		return busy(&a.modWin)
	case floatDebug:
		return busy(&a.debugWin)
	case floatCM:
		return busy(&a.cmWin)
	case floatEvidence:
		return busy(&a.evidWin)
	case floatEvidInspector:
		return busy(&a.activeScreen().evidInspectorWin)
	case floatTimer:
		return busy(&a.timerWin)
	case floatLogin:
		return busy(&a.loginWin)
	case floatPairPopup:
		return busy(&a.pairPopWin)
	case floatModcall:
		return busy(&a.modcallWin)
	case floatMessages:
		return busy(&a.msgWin)
	case floatBan:
		return busy(&a.banWin)
	case floatPieces:
		return busy(&a.piecesWin)
	case floatHotkeys:
		return busy(&a.hkWin)
	}
	return false
}

// tornWidgetIndex finds an Extras widget's torn-off box in extrasDetached, or -1.
func (a *App) tornWidgetIndex(widget int) int {
	return slices.IndexFunc(a.extrasDetached, func(d detachedWidget) bool { return d.id == widget })
}

// updateFloatOrder drops closed windows from floatZ and puts newly opened ones on top.
func (a *App) updateFloatOrder() {
	a.floatZ = slices.DeleteFunc(a.floatZ, func(id floatID) bool { return !a.floatOpen(id) })
	a.addOpenedFloats()
}

func (a *App) addOpenedFloats() {
	add := func(id floatID) {
		if a.floatOpen(id) && !slices.Contains(a.floatZ, id) {
			a.floatZ = append(a.floatZ, id)
		}
	}
	for l := floatNone + 1; l < floatPieces; l++ {
		switch l {
		case floatTornWidget:
			for _, d := range a.extrasDetached {
				if d.id >= 0 && d.id < len(a.extrasWidgets()) {
					add(floatID{l, d.id})
				}
			}
		case floatTornTab:
			for i := range tornTabTable {
				add(floatID{l, i})
			}
		default:
			add(floatID{layer: l})
		}
	}
}

// raiseFloat brings a window to the front; the always-on-top ones aren't in floatZ and stay where they are.
func (a *App) raiseFloat(id floatID) {
	if i := slices.Index(a.floatZ, id); i >= 0 {
		a.floatZ = append(slices.Delete(a.floatZ, i, i+1), id)
	}
	if floatLayerGlobal(id.layer) {
		a.ctx.Layers.Raise(id.widgetID())
		return
	}
	a.raiseTabLayer(id.widgetID())
}

// movingFloat returns the window being dragged or resized, else floatNone. A window closed mid-drag keeps its flag, so
// only open ones count.
func (a *App) movingFloat() floatID {
	if a.extrasSurfaceLive() {
		for _, id := range a.floatZ {
			if a.floatMoving(id) && a.floatOpen(id) {
				return id
			}
		}
	}
	for l := floatPieces; l < floatLayerCount; l++ {
		if id := (floatID{layer: l}); a.floatMoving(id) && a.floatOpen(id) {
			return id
		}
	}
	return floatID{}
}

// floatHit reports whether id's own layer receives the pointer at its rect.
func (a *App) floatHit(id floatID, w, h int32) bool {
	if !a.floatOpen(id) {
		return false
	}
	r := a.floatRect(id, w, h)
	if !a.beginFloatPanel(id, r) {
		return false
	}
	hit := a.ctx.Input.Hovering(r)
	a.ctx.Layers.End()
	return hit
}

// floatAtCursor returns the topmost window under the cursor, else floatNone.
func (a *App) floatAtCursor(w, h int32) floatID {
	live := a.extrasSurfaceLive()
	for l := floatLayerCount - 1; l >= floatPieces; l-- {
		if l == floatPieces && !live {
			continue
		}
		if id := (floatID{layer: l}); a.floatHit(id, w, h) {
			return id
		}
	}
	if !live {
		return floatID{}
	}
	for _, id := range slices.Backward(a.floatZ) {
		if a.floatHit(id, w, h) {
			return id
		}
	}
	return floatID{}
}

// findMouseOwner settles which window has the mouse for this frame: the one being moved, else the one a held press
// began in, else the topmost one under the cursor. A new press also brings that window to the front. It runs before any
// screen draws, so a window opened by a click can't also receive that click, and dragging a slider across another
// window can't press that one.
func (a *App) findMouseOwner(w, h int32) {
	c := a.ctx
	a.updateFloatOrder()
	wasHeld := a.mouseHeld
	a.mouseHeld = c.Input.MouseDown()
	if moving := a.movingFloat(); moving.layer != floatNone {
		a.mouseOwner = moving
	} else if !c.Input.MouseDown() || !wasHeld {
		a.mouseOwner = a.floatAtCursor(w, h)
	}
	// A quick click can arrive pressed and released within one frame.
	newPress := c.Input.Pressed() && !wasHeld
	if newPress && c.Input.HasCapture(uikit.NoWidget) && !a.aboveFloats() {
		a.raiseFloat(a.mouseOwner)
	}
}

// aboveFloats reports whether a menu, modal or open dropdown suppresses raising a window.
func (a *App) aboveFloats() bool {
	c := a.ctx
	return c.Dropdowns.Open() != uikit.NoWidget || c.Layers.ModalOrPopoverUnderPointer()
}

// floatHover uses an uncaptured layer hit for drawFloat windows.
func (a *App) floatHover(r sdl.Rect) bool {
	return a.ctx.Input.HasCapture(uikit.NoWidget) && a.ctx.Input.Hovering(r)
}

// floatDragHover keeps a continuous float drag active after its initial press capture settles.
func (a *App) floatDragHover(r sdl.Rect) bool {
	return a.ctx.Input.Hovering(r) && (!a.ctx.Input.Pressed() || a.ctx.Input.HasCapture(uikit.NoWidget))
}

// closeFloat answers Escape for a closable floating panel and closes it.
func (a *App) closeFloat(id floatID) bool {
	if !floatLayerClosable(id.layer) {
		return false
	}
	if _, closed := a.takeFloatPanelClosed(id); !closed {
		return false
	}
	return a.closeFloatPanel(id.layer)
}

// closeFloatPanel closes a floating panel without consulting Escape.
func (a *App) closeFloatPanel(layer floatLayer) bool {
	if layer <= floatNone || layer >= floatLayerCount {
		return false
	}
	switch layer {
	case floatPairPopup:
		a.activeScreen().pairPopupChar, a.activeScreen().pairPopupUID = "", ""
	case floatModcall:
		a.activeScreen().modReason = ""
	case floatBan:
		wasOpen := a.floatPanelOpen(floatID{layer: floatBan}) || a.activeScreen().banBoxKind != 0
		a.activeScreen().banBoxKind = 0
		a.closeFloatWindow(floatID{layer: floatBan})
		if wasOpen {
			a.openFloatPanel(floatModDash)
		}
		return true
	}
	a.closeFloatWindow(floatID{layer: layer})
	return true
}
