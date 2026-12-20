package ui

// Viewport camera zoom: Ctrl+wheel over the stage zooms toward the cursor, Ctrl+drag pans while zoomed,
// the 1x chip resets.
// The scene renders into an expanded destination rect under a clip, so everything magnifies together. Sprite
// dragging pauses while zoomed, since hit rects assume 1x.

import (
	"github.com/SyntaxNyah/AsyncAO/internal/helper/value"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	// vpZoomMax bounds the camera.
	vpZoomMax = 6.0
	// vpZoomStep is the per-wheel-tick multiplier.
	vpZoomStep = 1.15
	// vpZoomSnap collapses near-1x back to exactly 1x, clearing the clip path and re-enabling sprite drag.
	vpZoomSnap = 1.05
)

// zoomDst maps the viewport rect to the zoomed destination: vp scaled by vpZoom,
// with the pan fractions picking the slice.
func (a *App) zoomDst(vp sdl.Rect) sdl.Rect {
	if a.activeScreen().vpZoom <= 1 {
		return vp
	}
	zw := int32(float64(vp.W) * a.activeScreen().vpZoom)
	zh := int32(float64(vp.H) * a.activeScreen().vpZoom)
	return sdl.Rect{
		X: vp.X - int32(a.activeScreen().vpPanX*float64(zw-vp.W)),
		Y: vp.Y - int32(a.activeScreen().vpPanY*float64(zh-vp.H)),
		W: zw,
		H: zh,
	}
}

// renderViewportZoomed draws the scene at the current camera (clip set only while zoomed) and the 1x reset chip.
func (a *App) renderViewportZoomed(id uikit.WidgetID, vp sdl.Rect) {
	c := a.ctx
	sc := a.renderScene() // real scene, or the slideshow's background override
	a.frameStages++
	a.frameStageRect = vp
	// Report ambient FX from the draw site, like drawSpritePreview: while the drawn stage animates on the free-running
	// clock (washes, a transmitted sprite style's motion, live weather). It fires only while such a stage actually
	// renders, so the lobby, Settings and an empty stage park like any static screen.
	if a.d.Viewport != nil && a.d.Viewport.AmbientAnimating(sc) {
		a.NoteAnimating()
	}
	if a.activeScreen().vpZoom <= 1 {
		a.effects().sync(a.d.Viewport, vp, sc, a.activeState().room)
		a.d.Viewport.Render(c.Ren, sc, vp)
		a.drawStageEgg(vp, sc) // Scatterflower petals, behind the frame and the chatbox
		a.drawStageFrame(vp)   // #56 decorative frame (Off by default → no-op)
		return
	}
	prev := c.Draw.PushClip(vp)
	a.effects().sync(a.d.Viewport, a.zoomDst(vp), sc, a.activeState().room)
	a.d.Viewport.Render(c.Ren, sc, a.zoomDst(vp))
	c.Draw.PopClip(prev)
	// Petals ride the stage rect, not the zoomed scene rect: they are chrome over the stage, like the frame below.
	a.drawStageEgg(vp, sc)
	a.drawStageFrame(vp) // frame is chrome — it stays fixed while the camera zooms
	// Reset chip, top-right of the stage.
	chip := sdl.Rect{X: vp.X + vp.W - 40, Y: vp.Y + 4, W: 36, H: 20}
	if c.Widgets.Button(id.With("1×"), chip, "1×") {
		a.activeScreen().vpZoom, a.activeScreen().vpPanX, a.activeScreen().vpPanY = 1, 0, 0
	}
}

// handleViewportZoom owns the camera input: Ctrl+wheel zooms toward the cursor, Ctrl+drag pans. It skips when the
// cursor is in the chat box band, where Ctrl+wheel resizes text.
func (a *App) handleViewportZoom(vp sdl.Rect, inChatBox bool) {
	c := a.ctx
	mx, my := c.Input.Mouse()
	if vp.W <= 0 || vp.H <= 0 || a.activeScreen().dragVpDivider || a.courtModalOpen() {
		return // a blocking popup (Pair menu, evidence…) fences the stage
	}

	// Zoom: Ctrl+wheel over the stage (outside the chat text band).
	var ticks int32
	if c.Input.Ctrl() && !inChatBox {
		ticks = c.Input.WheelIn(vp)
	}
	if ticks != 0 {
		old := a.activeScreen().vpZoom
		if old < 1 {
			old = 1
		}
		z := old
		for i := ticks; i > 0; i-- {
			z *= vpZoomStep
		}
		for i := ticks; i < 0; i++ {
			z /= vpZoomStep
		}
		if z > vpZoomMax {
			z = vpZoomMax
		}
		if z < vpZoomSnap {
			a.activeScreen().vpZoom, a.activeScreen().vpPanX, a.activeScreen().vpPanY = 1, 0, 0
			return
		}
		// Zoom-to-cursor: keep the scene point under the mouse fixed.
		// u is the fraction of the zoomed image at the cursor.
		oldDst := a.zoomDst(vp)
		u := float64(mx-oldDst.X) / float64(oldDst.W)
		v := float64(my-oldDst.Y) / float64(oldDst.H)
		a.activeScreen().vpZoom = z
		zw := float64(vp.W) * z
		zh := float64(vp.H) * z
		// Solve pan so u stays under the cursor: dst.X = mouseX - u*zw.
		if zw > float64(vp.W) {
			a.activeScreen().vpPanX = value.Clamp((u*zw-float64(mx-vp.X))/(zw-float64(vp.W)), 0, 1)
		}
		if zh > float64(vp.H) {
			a.activeScreen().vpPanY = value.Clamp((v*zh-float64(my-vp.Y))/(zh-float64(vp.H)), 0, 1)
		}
	}

	// Pan: Ctrl+drag while zoomed.
	if a.activeScreen().vpZoom <= 1 {
		a.activeScreen().zoomDrag = false
		return
	}
	panID := uikit.ID("App.handleViewportZoom/pan")
	pressed := c.Input.MouseDown() && !a.activeScreen().zoomPrev
	a.activeScreen().zoomPrev = c.Input.MouseDown()
	if pressed && c.Input.Ctrl() && c.Input.Hovering(vp) {
		c.Input.Capture(panID)
		a.activeScreen().zoomDrag = true
		a.activeScreen().zoomBase = [2]float64{a.activeScreen().vpPanX, a.activeScreen().vpPanY}
	}
	if a.activeScreen().zoomDrag {
		_, _, dx, dy, ok := c.Input.Drag(panID)
		if !ok || !c.Input.MouseDown() {
			a.activeScreen().zoomDrag = false
		} else {
			overX := float64(vp.W) * (a.activeScreen().vpZoom - 1)
			overY := float64(vp.H) * (a.activeScreen().vpZoom - 1)
			if overX > 0 {
				a.activeScreen().vpPanX = value.Clamp(a.activeScreen().zoomBase[0]-float64(dx)/overX, 0, 1)
			}
			if overY > 0 {
				a.activeScreen().vpPanY = value.Clamp(a.activeScreen().zoomBase[1]-float64(dy)/overY, 0, 1)
			}
		}
	}
}
