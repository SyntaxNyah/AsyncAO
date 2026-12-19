package ui

import (
	"fmt"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/helper/value"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	previewZoomButtonW = int32(22)
	previewZoomButtonH = int32(18)
	previewLayerName   = "sprite-preview"
)

var (
	previewLayerID       = uikit.ID(previewLayerName)
	previewPopupButtonID = uikit.ID("previewBox.drawSpritePreview/drawPopupButton")
	previewZoomMinusID   = uikit.ID("previewBox.drawPreviewZoom/minus")
	previewZoomPlusID    = uikit.ID("previewBox.drawPreviewZoom/plus")
)

// previewBox is the sprite-preview box presenter: it wraps a shared spriteView with the box's own activation
// (hover/right-click/overlay claims), controls (chrome, pin, pop-out window, drag, resize, zoom), close-on-leave
// travel corridor and caption.
type previewBox struct {
	owner *App
	view  spriteView

	previewBase    string
	previewName    string
	previewNameFor string
	previewZoom    int
	previewZoomFor string

	// overlayPreviewBase is the base the right-click preview opened the shared box on ("" = none). The box must close
	// with the list, but previewBase is shared, so only a box that is still ours may be closed.
	overlayPreviewBase string

	// Box placement and input state, cached for handlePreviewInput's hit tests.
	previewOffX, previewOffY int32
	previewDrag              bool
	previewDragMoved         bool
	previewDragStart         [2]int32
	previewDragBase          [2]int32
	previewFrameRect         sdl.Rect
	previewUserH             int32
	previewResize            bool
	previewResizeFrom        int32
	previewResizeBase        int32
	previewTriggerRect       sdl.Rect
	previewEntered           bool
	previewPinned            bool
	previewTemp              bool
	previewOutName           string
}

// spriteEnv supplies the shared sprite base without giving it an App pointer.
func (a *App) spriteEnv() spriteEnv {
	var urls courtroom.URLBuilder
	if a.appState != nil || a.passState != nil || len(a.tabs) > 0 {
		urls = a.activeState().urls
	}
	var ren *sdl.Renderer
	if a.ctx != nil {
		ren = a.ctx.Ren
	}
	return spriteEnv{
		store:         a.d.Store,
		media:         a.d.Media,
		prefs:         a.d.Prefs,
		urls:          urls,
		now:           a.now(),
		ren:           ren,
		charMeta:      a.charMetaFor,
		noteAnimating: a.NoteAnimating,
	}
}

func (p *previewBox) env() spriteEnv {
	if p.owner == nil {
		return spriteEnv{}
	}
	return p.owner.spriteEnv()
}

// assignSource records the base and caption on the presenter without touching the shared sprite base.
func (p *previewBox) assignSource(src spriteSource, caption string) {
	p.previewBase = src.base
	if caption != "" {
		p.previewName, p.previewNameFor = caption, src.base
	} else {
		p.previewName, p.previewNameFor = "", ""
	}
}

// setSource points the box at a sprite source without changing its pin/temporary state.
func (p *previewBox) setSource(src spriteSource, caption string) {
	p.assignSource(src, caption)
	p.view.show(p.env(), src, true)
	p.openSpritePreview()
}

func (p *previewBox) openSpritePreviewIn(c *uikit.Ctx) {
	if p.previewBase == "" || c == nil {
		return
	}
	c.Layers.Open(previewLayerID, uikit.LayerFloating, uikit.CloseOpts{Escape: p.previewIsPinned()})
}

func (p *previewBox) openSpritePreview() {
	if p.owner != nil {
		p.openSpritePreviewIn(p.owner.ctx)
	}
}

// showHoverSource activates a temporary hover preview on a source.
func (p *previewBox) showHoverSource(src spriteSource, caption string) {
	p.beginHoverPreview()
	p.setSource(src, caption)
}

// showOverlaySource opens a pinned overlay preview, remembering its base for the dropdown close edge. The overlay
// resolver already requested the effect art, so no new fetch is needed; the clock restarts on the new pick.
func (p *previewBox) showOverlaySource(src spriteSource, caption string) {
	p.pinPreview()
	p.assignSource(src, caption)
	p.overlayPreviewBase = src.base
	p.view.show(p.env(), src, false)
	p.view.restartAnimation()
	p.openSpritePreview()
}

// previewedEmoteName returns the name previewEmote cached for the current previewBase, or "" after another setter.
func (p *previewBox) previewedEmoteName() string {
	if p.previewBase == "" || p.previewNameFor != p.previewBase {
		return ""
	}
	return p.previewName
}

// previewEmote points the preview at an emote: its looping pre-animation if any, else the talking sprite.
func (p *previewBox) previewEmote(char string, e *courtroom.Emote) {
	name := e.Comment
	if name == "" {
		name = e.Anim
	}
	a := p.owner
	urls := a.activeState().urls
	if e.Preanim != "" && e.Preanim != "-" { // "-" / "" = no preanim (AO convention)
		base := urls.Emote(char, e.Preanim, courtroom.EmotePreanim)
		p.setSource(spriteSource{base: base, kind: assets.AssetTypeCharSprite, char: char}, name)
		return
	}
	base := urls.Emote(char, e.Anim, courtroom.EmoteTalk)
	alts := urls.EmoteAlts(char, e.Anim, courtroom.EmoteTalk)
	p.setSource(spriteSource{base: base, alts: alts, kind: assets.AssetTypeCharSprite, char: char}, name)
}

// previewHoveredEmote shows an emote a hover opened. Unless the preview is pinned (right-click or the sticky
// preference), it stays temporary: inside the main window and closed on leave, even with pop-outs on.
func (p *previewBox) previewHoveredEmote(char string, e *courtroom.Emote) {
	p.beginHoverPreview()
	p.previewEmote(char, e)
}

// beginHoverPreview marks the preview temporary for a hover-opened box before its base is assigned.
func (p *previewBox) beginHoverPreview() {
	p.previewTemp = !p.previewPinnedByChoice()
}

// followPinnedPreview retargets an open, pinned preview box to the picked emote; others are left alone.
func (p *previewBox) followPinnedPreview(char string, e *courtroom.Emote) {
	if p.previewBase == "" || !p.previewIsPinned() {
		return
	}
	p.previewTemp = false
	p.previewEmote(char, e)
}

// setCharPortraitPreview points the hover box at name's portrait; idempotent, as Tips.HoverPreview fires every frame.
func (p *previewBox) setCharPortraitPreview(name string) {
	a := p.owner
	urls := a.activeState().urls
	anim := a.previewPortraitAnim(name)
	base := urls.Emote(name, anim, courtroom.EmoteIdle)
	alts := urls.EmoteAlts(name, anim, courtroom.EmoteIdle)
	p.setSource(spriteSource{base: base, alts: alts, kind: assets.AssetTypeCharSprite, char: name}, "")
}

// correctPortraitPreview moves an open portrait only if "normal" is still shown and the pack has no such emote.
func (p *previewBox) correctPortraitPreview(name string) {
	a := p.owner
	if p.previewBase != a.activeState().urls.Emote(name, previewIdleAnim, courtroom.EmoteIdle) {
		return
	}
	if a.previewPortraitAnim(name) == previewIdleAnim {
		return
	}
	p.setCharPortraitPreview(name)
}

// previewPinnedByChoice reports an explicit pin: right-click this session, the pin button, or the sticky preference.
func (p *previewBox) previewPinnedByChoice() bool {
	return p.previewPinned || p.owner.d.Prefs.Load().PreviewPinned
}

// previewInOwnWindow reports whether the preview is drawn in its own window: the popup is set out and the preview is
// not a temporary hover preview.
func (p *previewBox) previewInOwnWindow() bool {
	return p.owner.previewIsOut() && !p.previewTemp
}

// previewIsPinned is the box's stays-open state: an explicit pin, or its own window for a non-temporary preview.
func (p *previewBox) previewIsPinned() bool {
	return p.previewPinnedByChoice() || p.previewInOwnWindow()
}

// pinPreview makes the preview stay open: pinned, no longer temporary.
func (p *previewBox) pinPreview() {
	p.previewPinned, p.previewTemp = true, false
	if p.owner != nil && p.owner.ctx != nil {
		p.owner.ctx.Layers.Close(previewLayerID)
	}
	p.openSpritePreview()
}

// unpinPreview releases the pin and puts the box back on temporary hover behavior.
func (p *previewBox) unpinPreview() {
	p.previewPinned, p.previewTemp = false, true
	if p.owner != nil && p.owner.ctx != nil {
		p.owner.ctx.Layers.Close(previewLayerID)
	}
	p.openSpritePreview()
}

// togglePreviewPin flips both flag and preference; clearing the flag alone would leave a pref-pinned box up.
func (p *previewBox) togglePreviewPin() {
	on := !p.previewIsPinned()
	if on {
		p.pinPreview()
	} else {
		p.unpinPreview()
	}
	p.owner.d.Prefs.Update(func(sn *config.Settings) { sn.PreviewPinned = on })
}

// dismissPreviewOnPress closes the preview on a press outside it, for surfaces off the hover corridor; it honours the
// pin and disarms the dwell.
func (p *previewBox) dismissPreviewOnPress() {
	if p.pressedOutsidePreview() && !p.previewIsPinned() {
		p.closeSpritePreview()
	}
}

// pressedOutsidePreview reports a new press anywhere but on the box, whose presses handlePreviewInput owns.
func (p *previewBox) pressedOutsidePreview() bool {
	c := p.owner.ctx
	if !c.Input.Pressed() {
		return false
	}
	x, y := c.Input.PressPos()
	return !uikit.PointIn(x, y, p.previewFrameRect)
}

// closeSpritePreviewOnLeave dismisses the hover preview, which opens on a cell but lives elsewhere on screen.
// Until the cursor reaches the box it survives over the cell, box or corridor between; after, leaving it closes it.
func (p *previewBox) closeSpritePreviewOnLeave() {
	c := p.owner.ctx
	if p.previewIsPinned() {
		return // pinned: the box stays open until its x is clicked (handlePreviewInput)
	}
	if p.previewDrag || p.previewResize {
		p.previewEntered = true
		return
	}
	if p.pressedOutsidePreview() {
		p.closeSpritePreview()
		return
	}
	overBox := false
	if p.previewFrameRect.W > 0 && p.previewFrameRect.H > 0 && c.Layers.Begin(previewLayerID, p.previewFrameRect) {
		overBox = c.Input.Hovering(p.previewFrameRect)
		c.Layers.End()
	}
	// The trigger id goes stale when the trigger stops drawing, so a bare id would hold close-on-leave open forever.
	trigger, armed := c.Tips.HoverPreviewTrigger()
	overTrigger := armed && c.Input.Hovering(trigger)
	if overTrigger && !overBox {
		p.previewEntered = false       // back on a cell → (re)enter the travel phase
		p.previewTriggerRect = trigger // remember it so the corridor spans cell→box
	}
	if overBox {
		p.previewEntered = true
	}
	switch {
	case p.previewEntered:
		if !overBox && !overTrigger {
			p.closeSpritePreview() // used the box, then left it → close
		}
	case overTrigger || overBox || c.Input.Hovering(uikit.UnionRect(p.previewTriggerRect, p.previewFrameRect)):
		// still on the cell, the box, or the corridor between them → keep it up to travel
	default:
		p.closeSpritePreview() // strayed off the travel path → close
	}
}

// closeSpritePreview tears down the hover-preview box and resets its travel state.
func (p *previewBox) closeSpritePreview() {
	if p.owner != nil && p.owner.ctx != nil {
		p.owner.ctx.Layers.Close(previewLayerID)
	}
	p.previewBase = ""
	p.previewEntered = false
	p.previewPinned = false
	p.previewTemp = false
	// Disarm the dwell: with the pointer still on the trigger, the elapsed hoverSince would reopen it next frame.
	p.owner.ctx.Tips.DisarmHoverPreview()
}

// overlayPreviewCloseEdge takes an effect preview down when the list closes, once per frame; an edge, not a state.
func (p *previewBox) overlayPreviewCloseEdge() {
	a := p.owner
	if p.overlayPreviewBase == "" || a.ctx == nil {
		return
	}
	if a.ctx.Dropdowns.Open() == overlayEffectsDDID {
		return // still open: keep the box up across rows
	}
	if p.previewBase == p.overlayPreviewBase {
		// Through closeSpritePreview, never a raw previewBase = "": it also clears the pin and disarms the dwell id.
		p.closeSpritePreview()
	}
	p.overlayPreviewBase = ""
}

// drawSpritePreview shows the previewed sprite, captioned with name when it is not empty.
func (p *previewBox) drawSpritePreview(w, h int32, name string) {
	a := p.owner
	c := a.ctx
	mx, my := c.Input.Mouse()
	if p.previewInOwnWindow() && a.drawnPopup == nil { // its own window draws it (popupwindow.go)
		c.Layers.Close(previewLayerID)
		p.previewOutName, p.previewFrameRect = name, sdl.Rect{}
		return
	}
	env := p.env()
	page, ok := p.view.pageForSource(env)
	ready := ok && len(page.Frames) > 0
	if !ready {
		p.previewFrameRect = sdl.Rect{} // no box this frame — no phantom wheel/drag target
		return
	}
	boxH := p.previewUserH
	if boxH == 0 {
		boxH = int32(a.d.Prefs.Load().PreviewHeightPx())
	}
	pw, ph := boxH, boxH // placeholder box while the next sprite streams in
	if p.previewBase != p.previewZoomFor {
		p.previewZoomFor = p.previewBase
		p.previewZoom = 1 // a new sprite starts unzoomed
	}
	srcW, srcH := page.W, page.H
	if srcW < 1 {
		srcW = 1
	}
	if srcH < 1 {
		srcH = 1
	}
	maxW := previewMaxW
	if winMax := w - 4*pad; winMax > previewMinW && winMax < maxW {
		maxW = winMax
	}
	pw, ph = spriteFitSize(srcW, srcH, boxH, maxW, previewMinW, true)

	// Default centred right, shifted by drag and clamped to the window; bottom-right would cover the IC bar.
	capH := ph + previewCaptionH
	baseX, baseY := w-pw-pad*2, (h-capH)/2
	hiX, hiY := w-pw-pad, h-capH-pad
	if hiX < pad {
		hiX = pad
	}
	if hiY < pad {
		hiY = pad
	}
	dst := sdl.Rect{X: value.Clamp(baseX+p.previewOffX, pad, hiX), Y: value.Clamp(baseY+p.previewOffY, pad, hiY), W: pw, H: ph}
	frame := sdl.Rect{X: dst.X - 4, Y: dst.Y - 4, W: dst.W + 8, H: dst.H + 8 + previewCaptionH}
	p.previewFrameRect = frame // cached for handlePreviewInput (wheel zoom + drag + resize)
	if !c.Layers.Begin(previewLayerID, frame) {
		return
	}
	defer c.Layers.End()
	c.Draw.Fill(frame, uikit.ColPanel)
	c.Draw.Border(frame, uikit.ColAccent)
	if p.previewZoom > 1 {
		// Magnifier: blit a window of the sprite centred on the cursor, so moving the mouse pans.
		zw, zh := page.W/int32(p.previewZoom), page.H/int32(p.previewZoom)
		if zw < 1 {
			zw = 1
		}
		if zh < 1 {
			zh = 1
		}
		relX := value.Clamp(float64(mx-dst.X)/float64(dst.W), 0, 1)
		relY := value.Clamp(float64(my-dst.Y)/float64(dst.H), 0, 1)
		src := sdl.Rect{X: value.Clamp(int32(relX*float64(page.W))-zw/2, 0, page.W-zw), Y: value.Clamp(int32(relY*float64(page.H))-zh/2, 0, page.H-zh), W: zw, H: zh}
		p.view.draw(c, env, page, dst, spriteStyle{src: &src, animated: true})
	} else {
		p.view.draw(c, env, page, dst, spriteStyle{animated: true})
	}
	p.drawPreviewZoom(frame, page.W, page.H, dst.H)
	// Resize grip at the image's bottom-right, above the caption; handlePreviewInput does the drag.
	gr := previewGripRect(frame)
	for i := int32(0); i < 3; i++ {
		c.Draw.Fill(sdl.Rect{X: gr.X + 3 + i*3, Y: gr.Y + gr.H - 3 - i*3, W: 2, H: 2}, uikit.ColAccent)
		c.Draw.Fill(sdl.Rect{X: gr.X + gr.W - 3 - i*3, Y: gr.Y + 3 + i*3, W: 2, H: 2}, uikit.ColAccent)
	}
	c.Tips.Tooltip(gr, "Drag to resize the preview")
	// The chrome paints after the blit, or the sprite would cover buttons that remain clickable.
	// Emote-name strip: skipped with no name (character previews).
	if name != "" {
		strip := sdl.Rect{X: frame.X, Y: frame.Y, W: frame.W, H: previewNameStripH}
		c.Draw.Fill(strip, sdl.Color{R: 0, G: 0, B: 0, A: 205})
		c.Text.LabelClipped(strip.X+4, strip.Y+3, frame.W-8-previewChromeW, name, uikit.ColAccent)
	}
	if a.d.OpenPopup != nil {
		a.drawPopupButton(previewPopupButtonID, popupPreview, previewDetachRect(frame))
	}
	// Pin toggle, lit accent while pinned.
	pinB := previewPinRect(frame)
	pinBg := uikit.ColPanelHi
	if p.previewIsPinned() {
		pinBg = uikit.ColAccent
	}
	c.Draw.Fill(pinB, pinBg)
	drawToolIcon(c, iconPin, pinB, uikit.ColText)
	c.Tips.Tooltip(pinB, "Pin the preview open. This also sets it to stay pinned by default — unpin to turn that off.")
	// Close always draws: unpinned it matches a body click, pinned it is the only exit.
	closeB := previewCloseRect(frame)
	c.Draw.Fill(closeB, uikit.ColPanelHi)
	c.Text.Label(closeB.X+5, closeB.Y+1, "x", uikit.ColText)
	c.Tips.Tooltip(closeB, "Close the preview")
}

// handlePreviewInput drives the preview box's wheel zoom, chrome buttons, resize and drag. It runs before any screen
// draws, against last frame's box rect, so it claims input ahead of the widgets the box overlaps.
func (p *previewBox) handlePreviewInput(id uikit.WidgetID) {
	a := p.owner
	c := a.ctx
	mx, my := c.Input.Mouse()
	if p.previewBase == "" {
		p.previewDrag = false
		return
	}
	box := p.previewFrameRect
	if box.W <= 0 || box.H <= 0 { // no preview drawn yet
		return
	}
	if _, closed := c.Layers.TakeClosed(previewLayerID); closed && p.previewIsPinned() && !a.previewIsOut() {
		p.closeSpritePreview()
		return
	}
	if !c.Layers.Begin(previewLayerID, box) {
		return
	}
	defer c.Layers.End()
	// The top-right chrome claims the click before the drag-start below.
	detachB, pinB, closeB := previewDetachRect(box), previewPinRect(box), previewCloseRect(box)
	if c.Input.Pressable(previewPopupButtonID.With("b"), detachB, uikit.PressOpts{}).Clicked {
		if p.previewTemp {
			p.pinPreview()
		}
		if !a.previewIsOut() {
			a.switchPopup(popupPreview)
		}
		c.Input.TakeClick()
		return
	}
	if c.Input.Pressable(id.With("pinB"), pinB, uikit.PressOpts{}).Clicked {
		p.togglePreviewPin()
		c.Input.TakeClick()
		return
	}
	if c.Input.Pressable(id.With("closeB"), closeB, uikit.PressOpts{}).Clicked {
		p.closeSpritePreview()
		c.Input.TakeClick()
		return
	}
	minus, plus, _ := previewZoomRects(box)
	if c.Input.Pressable(previewZoomMinusID, minus, uikit.PressOpts{}).Clicked {
		if p.previewZoom > 1 {
			p.previewZoom--
		}
		c.Input.TakeClick()
		return
	}
	if c.Input.Pressable(previewZoomPlusID, plus, uikit.PressOpts{}).Clicked {
		if p.previewZoom < previewZoomMax {
			p.previewZoom++
		}
		c.Input.TakeClick()
		return
	}
	// Claim the wheel so the list or grid under the box doesn't also scroll.
	if ticks := c.Input.WheelIn(box); ticks != 0 {
		p.previewZoom = int(value.Clamp(int32(p.previewZoom)+ticks, 1, previewZoomMax))
	}
	// Corner-grip resize: drag vertically to change the height; width follows the art's aspect on the next draw.
	grip := previewGripRect(box)
	if c.Input.Hovering(grip) {
		c.Window.SetCursor(sdl.CursorResizeCorner)
	}
	if c.Input.MouseDown() && c.Input.HasCapture(uikit.NoWidget) && !p.previewResize && !p.previewDrag && c.Input.Hovering(grip) {
		p.previewResize = true
		p.previewResizeFrom = my
		p.previewResizeBase = p.previewUserH
		if p.previewResizeBase == 0 {
			p.previewResizeBase = int32(a.d.Prefs.Load().PreviewHeightPx())
		}
	}
	if p.previewResize {
		if c.Input.MouseDown() {
			p.previewUserH = value.Clamp(p.previewResizeBase+(my-p.previewResizeFrom), previewMinH, previewMaxH)
		} else {
			p.previewResize = false
			c.Input.TakeClick() // a finished resize isn't a dismiss/selection
		}
		return // resizing owns the pointer — no move-drag underneath
	}
	// Left-drag to reposition, starting only on the body. Chrome buttons are excluded.
	body := sdl.Rect{X: box.X, Y: box.Y, W: box.W, H: box.H - previewDragBottomReserve}
	if a.drawnPopup != nil {
		chrome, pressed := detachB.Y+detachB.H-box.Y, c.Input.Pressed()
		a.movePopup(sdl.Rect{X: body.X, Y: body.Y + chrome, W: body.W, H: body.H - chrome}, &pressed)
		return
	}
	if c.Input.MouseDown() && c.Input.HasCapture(uikit.NoWidget) && !p.previewDrag && c.Input.Hovering(body) && !c.Input.Hovering(detachB) && !c.Input.Hovering(pinB) && !c.Input.Hovering(closeB) {
		p.previewDrag = true
		p.previewDragMoved = false
		p.previewDragStart = [2]int32{mx, my}
		p.previewDragBase = [2]int32{p.previewOffX, p.previewOffY}
	}
	if p.previewDrag {
		if c.Input.MouseDown() {
			dx, dy := mx-p.previewDragStart[0], my-p.previewDragStart[1]
			if dx != 0 || dy != 0 {
				p.previewDragMoved = true
			}
			p.previewOffX = p.previewDragBase[0] + dx
			p.previewOffY = p.previewDragBase[1] + dy
		} else {
			if !p.previewDragMoved && !p.previewIsPinned() {
				p.closeSpritePreview()
			}
			c.Input.TakeClick()
			p.previewDrag = false
		}
	}
}

func previewZoomRects(frame sdl.Rect) (minus, plus sdl.Rect, y int32) {
	y = frame.Y + frame.H - previewZoomButtonH - 1
	minus = sdl.Rect{X: frame.X + 2, Y: y, W: previewZoomButtonW, H: previewZoomButtonH}
	plus = sdl.Rect{X: frame.X + frame.W - previewZoomButtonW - 2, Y: y, W: previewZoomButtonW, H: previewZoomButtonH}
	return minus, plus, y
}

// drawPreviewZoom draws the bottom caption strip (source resolution and scale). handlePreviewInput consumes the
// buttons' clicks before underlying widgets or click-to-dismiss can see them.
func (p *previewBox) drawPreviewZoom(frame sdl.Rect, srcW, srcH, shownH int32) {
	c := p.owner.ctx
	minus, plus, y := previewZoomRects(frame)
	pct := int32(100)
	if srcH > 0 {
		pct = shownH * 100 / srcH
	}
	caption := fmt.Sprintf("%d×%d · %d%%", srcW, srcH, pct)
	if p.previewZoom > 1 {
		caption += fmt.Sprintf(" · %dx", p.previewZoom)
	}
	capW := c.Text.Width(caption) + 12
	lvl := sdl.Rect{X: frame.X + (frame.W-capW)/2, Y: y, W: capW, H: previewZoomButtonH}
	for _, b := range []struct {
		r     sdl.Rect
		label string
	}{{minus, "-"}, {lvl, caption}, {plus, "+"}} {
		c.Draw.Fill(b.r, sdl.Color{R: 0, G: 0, B: 0, A: 205})
		c.Text.LabelClipped(b.r.X+6, b.r.Y+1, b.r.W-8, b.label, uikit.ColAccent)
	}
	c.Tips.Tooltip(minus, "Zoom out (or scroll the wheel over the box)")
	c.Tips.Tooltip(plus, "Zoom in (or scroll the wheel) — at >1× move the mouse to pan. Drag the box to move it.")
}
