package ui

import (
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// pairPreview is the Pair menu's sprite presenter: a backdrop, the partner ghost and your own sprite, wrapped in the
// pair panel's own controls (drag/arrow-key offsets, flip, selected emote) and activation (the Pair panel draw).
type pairPreview struct {
	backdrop spriteView
	partner  spriteView
	self     spriteView

	drag     bool
	prevDown bool // last frame's mouseDown (edge detect)
	dragBase [2]int
}

// draw renders the live offset editor: the partner translucent at their offsets, your idle sprite at yours.
// grip is the panel's resize corner, which overlaps the stage; a press there must not also start a drag.
func (p *pairPreview) draw(a *App, pv, grip sdl.Rect) {
	c := a.ctx
	dragID := uikit.ID("App.pairPreview/drag")
	// Clip the stage: a sprite is fitted to stage height with its aspect ratio (animationlayer.cpp:229-260), so it can
	// be wider than this column; AO2's child widgets clip, ours must. Draw.PushClip so Input.Hovering() honours the same rect.
	prevClip := c.Draw.PushClip(pv)
	defer c.Draw.PopClip(prevClip)
	env := a.spriteEnv()
	// Real background behind the ghosts, from your own position; a flat fill until it streams in.
	scenery := a.activeState().urls.PositionScenery(a.activeState().sess.Background, a.mySide(), nil)
	bgBase := scenery.Background
	bgSrc := spriteSource{base: bgBase, alts: scenery.Alts, kind: assets.AssetTypeBackground}
	p.backdrop.show(env, bgSrc, false)
	bgReady := false
	if bgBase != "" {
		if page, ok := p.backdrop.pageForSource(env); ok && len(page.Frames) > 0 {
			p.backdrop.draw(c, env, page, pv, spriteStyle{})
			bgReady = true
		}
	}
	if !bgReady {
		c.Draw.Fill(pv, sdl.Color{R: 12, G: 12, B: 16, A: 255})
		if bgBase != "" {
			p.backdrop.show(env, bgSrc, true)
		}
	}
	c.Draw.Border(pv, uikit.ColPanelHi)

	// Partner ghost first (behind), then me.
	if a.activeScreen().pairWith >= 0 && a.activeScreen().pairWith < len(a.activeState().sess.Chars) {
		name := a.activeState().sess.Chars[a.activeScreen().pairWith].Name
		// The scene's pair layer has their real offsets and idle sprite once a paired message arrived; before that use
		// their char.ini's first [Emotions] anim (AO2's emote 1), already fetched for blips, so no extra probe.
		gx, gy := 0, 0
		anim := a.iniIdleAnimFor(name, ghostFallbackEmote)
		base := a.activeState().urls.Emote(name, anim, courtroom.EmoteIdle)
		alts := a.activeState().urls.EmoteAlts(name, anim, courtroom.EmoteIdle)
		if sc := &a.activeState().room.Scene; sc.PairActive && strings.EqualFold(sc.Pair.Name, name) {
			gx, gy = sc.Pair.OffsetX, sc.Pair.OffsetY
			if sc.Pair.IdleBase != "" {
				base, alts = sc.Pair.IdleBase, nil // the exact sprite on stage — already resolved
			}
		}
		p.drawSprite(a, &p.partner, env, pv, name, base, alts, gx, gy, false, ghostAlpha)
	}
	if me := a.activeCharName(); me != "" { // iniswap-aware: preview the folder that actually renders
		// The selected emote's idle is what the next message shows; many packs have no normal.* sprite.
		anim := ghostFallbackEmote
		if a.draftRef().EmoteIdx >= 0 && a.draftRef().EmoteIdx < len(a.activeScreen().emotes) {
			anim = a.activeScreen().emotes[a.draftRef().EmoteIdx].Anim
		}
		base := a.activeState().urls.Emote(me, anim, courtroom.EmoteIdle)
		alts := a.activeState().urls.EmoteAlts(me, anim, courtroom.EmoteIdle)
		p.drawSprite(a, &p.self, env, pv, me, base, alts, a.draftRef().PairOffX, a.draftRef().PairOffY, a.draftRef().Flip, 255)
	}
	c.Text.Label(pv.X+4, pv.Y+2, "drag your sprite to place — arrow keys nudge 1%", uikit.ColTextDim)

	// Drag anywhere in the stage moves your sprite, the only thing being edited.
	pressed := c.Input.MouseDown() && !p.prevDown
	p.prevDown = c.Input.MouseDown()
	// Except on the resize corner: floatWinResize already consumed the chrome's pressed flag, so exclude it by rect.
	if pressed && c.Input.Hovering(pv) && !c.Input.Hovering(grip) {
		c.Input.Capture(dragID)
		p.drag = true
		p.dragBase = [2]int{a.draftRef().PairOffX, a.draftRef().PairOffY}
	}
	if a.pairWin.resizing { // a resize that started outside pv must not capture it mid-gesture either
		p.drag = false
	}
	if p.drag && pv.W > 0 && pv.H > 0 {
		_, _, dx, dy, ok := c.Input.Drag(dragID)
		if !ok || !c.Input.MouseDown() {
			p.drag = false
		} else {
			a.setPairOffset(p.dragBase[0]+int(dx)*offsetLimit/int(pv.W), p.dragBase[1]+int(dy)*offsetLimit/int(pv.H))
			a.refreshPairOffsetBufs() // a focused numeric row must follow the drag live
		}
	}
	// Arrow keys nudge 1%, only with no text field focused (they would move the caret); up lowers Y, matching the drag.
	if c.Focus.ID() == uikit.NoWidget {
		x, y := a.draftRef().PairOffX, a.draftRef().PairOffY
		switch c.Input.Key() {
		case sdl.K_LEFT:
			a.setPairOffset(x-1, y)
		case sdl.K_RIGHT:
			a.setPairOffset(x+1, y)
		case sdl.K_UP:
			a.setPairOffset(x, y-1)
		case sdl.K_DOWN:
			a.setPairOffset(x, y+1)
		}
	}
}

// drawSprite presents one pair layer through the shared sprite base; a missing page shows the name in its place.
func (p *pairPreview) drawSprite(a *App, v *spriteView, env spriteEnv, pv sdl.Rect, name, base string, alts []string, offX, offY int, flip bool, alpha uint8) {
	src := spriteSource{base: base, alts: alts, kind: assets.AssetTypeCharSprite, char: name}
	v.show(env, src, false)
	page, ok := v.pageForSource(env)
	if !ok || len(page.Frames) == 0 || page.H == 0 {
		c := a.ctx
		c.Text.Label(pv.X+pv.W/2-c.Text.Width(name)/2, pv.Y+pv.H/2, name, uikit.ColTextDim)
		v.show(env, src, true)
		return
	}
	dst := spriteStageRect(pv, page.W, page.H, spriteLayout{offXPct: offX, offYPct: offY})
	v.draw(a.ctx, env, page, dst, spriteStyle{alpha: alpha, flip: flip, animated: true})
}

// ghostFallbackEmote is AO's conventional default idle, guessed while a character's real sprite is unknown.
const ghostFallbackEmote = "normal"

// ghostAlpha is the partner ghost's translucency.
const ghostAlpha = 110
