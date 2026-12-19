package ui

import (
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/scene"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// chatboxSpec says where one chatbox goes. Without lay it is the overlay at the bottom of vp.
type chatboxSpec struct {
	vp sdl.Rect
	// lay and box place the chatbox at the theme's ao2_chatbox rect.
	lay *themeLayoutCache
	box sdl.Rect
	// movable lets the layout editor move the overlay; winW and winH are the window its position is a fraction of.
	movable    bool
	winW, winH int32
	// exportPct is a GIF frame's message size, shrunk until the message fits the frame. 0 is a live chatbox, which
	// takes input; an export frame takes none.
	exportPct int
}

// chatboxNameVAlign places the showname up and down its box, in every chatbox. AO2 draws a non-outlined name at
// its rect's top (courtroom.cpp:93 sets AlignLeft only); render.VAlignTop gives that back.
const chatboxNameVAlign = render.VAlignCenter

// chatboxOpaque is full alpha.
const chatboxOpaque = 255

// chatboxPanelColor is the flat panel's colour before the user's opacity applies.
var chatboxPanelColor = sdl.Color{R: 16, G: 16, B: 24, A: chatboxOpaque}

// chatboxHidden reports a blankpost or an idle stage, which show no chatbox.
func chatboxHidden(sc *scene.Scene) bool {
	return sc.IsBlankPost || (sc.MessageText == "" && sc.ShownameText == "")
}

// drawChatbox lays out the drawing pane's chatbox and has its viewport draw it, with the chat-layer overlay on top.
func (a *App) drawChatbox(sc *scene.Scene, s chatboxSpec) {
	p := a.drawingPane()
	cb := &p.chatbox
	cb.Boxes = cb.Boxes[:0]
	var box sdl.Rect
	shown := !chatboxHidden(sc)
	if shown {
		box = a.layoutChatbox(p, sc, s, cb)
	}
	p.stage.DrawChatbox(a.ctx.Ren, sc, cb, s.vp)
	if shown && s.exportPct == 0 {
		a.drawChatEgg(box, sc.MessageText)
	}
}

// charChatSkin is the speaker's own char.ini chat= art once resident; it wins over the theme's (AO2 get_chat).
func (a *App) charChatSkin(sc *scene.Scene) *sdl.Texture {
	if sc.ChatSkinBase == "" {
		return nil
	}
	if page, ok := a.d.Store.Get(sc.ChatSkinBase); ok && len(page.Frames) > 0 {
		return page.Frames[0]
	}
	return nil
}

// chatNameColor is the showname ink: theme or character colours only over a drawn skin, per-speaker colours over all.
func (a *App) chatNameColor(sc *scene.Scene, skinned bool) sdl.Color {
	prefs := a.d.Prefs.Load()
	if prefs.NameColors {
		return nameColor(sc.ShownameText, float64(prefs.NameSat)/uikit.DefaultScalePct, float64(prefs.NameVal)/uikit.DefaultScalePct)
	}
	switch {
	case skinned && sc.ChatSkinNameHas:
		return sdl.Color{R: sc.ChatSkinNameColor.R, G: sc.ChatSkinNameColor.G, B: sc.ChatSkinNameColor.B, A: chatboxOpaque}
	case skinned && a.themeHasName:
		return a.themeNameCol
	}
	return uikit.ColAccent
}

// chatPanelColor is the flat panel's fill: the part tint or the default, a per-character tint, the user's opacity.
func (a *App) chatPanelColor(showname string) sdl.Color {
	prefs := a.d.Prefs.Load()
	bg := a.partPanelOr(partChatbox, chatboxPanelColor)
	bg.A = uint8(chatboxOpaque * prefs.ChatboxOpacity / uikit.DefaultScalePct)
	if prefs.ChatboxTint && showname != "" {
		bg = chatboxTintFor(showname, bg)
	}
	return bg
}

// chatboxGeometry is where a chatbox's parts land, before any text is built.
type chatboxGeometry struct {
	box, name, msg sdl.Rect
	nameFont       *ttf.Font
	nameEmoji      *ttf.Font
	nameBold       bool
	align          render.TextAlign
	angle          float64
	skin           *render.TexturePage
	pct            int
}

// layoutChatbox fills cb for sc and returns the chatbox rectangle.
func (a *App) layoutChatbox(p *pane, sc *scene.Scene, s chatboxSpec, cb *render.ChatboxBoxes) sdl.Rect {
	c := a.ctx
	live := s.exportPct == 0
	charSkin := a.charChatSkin(sc)
	themeSkin, themeSkinned := a.themePage(themeStemChatbox)
	skinned := charSkin != nil || themeSkinned
	nameCol := a.chatNameColor(sc, skinned)
	var g chatboxGeometry
	if s.lay != nil {
		g = a.themedChatboxGeometry(sc, s, themeSkin, charSkin != nil, nameCol)
	} else {
		g = a.overlayChatboxGeometry(p, sc, s, themeSkin, charSkin != nil, skinned)
	}
	a.ensureChatText(sc, g.msg.W, skinned, g.pct, s)

	switch {
	case charSkin != nil:
		cb.Boxes = append(cb.Boxes, render.ChatboxBox{Kind: render.ChatboxImage, Rect: g.box, Image: charSkin, Angle: g.angle})
	case g.skin != nil:
		cb.Boxes = append(cb.Boxes, render.ChatboxBox{Kind: render.ChatboxImage, Rect: g.box, Image: a.themeFrame(g.skin), Angle: g.angle})
	default:
		cb.Boxes = append(cb.Boxes, render.ChatboxBox{Kind: render.ChatboxFill, Rect: g.box, Color: a.chatPanelColor(sc.ShownameText), Border: uikit.ColAccent})
	}
	a.ensureShowname(p.stage, g.nameFont, g.nameEmoji, sc.ShownameText, nameCol, g.nameBold)
	cb.Boxes = append(cb.Boxes, render.ChatboxBox{Kind: render.ChatboxShowname, Rect: g.name, Align: g.align, VAlign: chatboxNameVAlign})

	st := p.stage
	raster, anim := st.Raster(), st.Animated()
	scroll := chatCrawlOffset(raster, sc.VisibleRunes, g.msg.H)
	cb.Boxes = append(cb.Boxes, render.ChatboxBox{Kind: render.ChatboxMessage, Rect: g.msg,
		Clip: chatCrawlClip(g.box, g.msg.Y, anim), ScrollY: scroll})
	prefs := a.d.Prefs.Load()
	cb.ReduceMotion = prefs.ReduceMotionOn || prefs.DisableEffects
	cb.ScalePct = c.Scale.RenderPct()
	cb.Selection = render.ChatSelection{}
	if !live {
		return g.box
	}
	a.handleChatSelect(g.msg, scroll, sc)
	cb.Selection = render.ChatSelection{On: a.chatSelActive, Lo: a.chatSelA, Hi: a.chatSelB, Color: a.highlightFill()}
	if anim != nil && anim.Animates(cb.ReduceMotion) {
		a.NoteAnimating()
	}
	a.noteChatDrawn(g.box)
	a.noteChatDrawn(g.name)
	a.noteChatDrawn(g.msg)
	a.frameChatRotated = a.frameChatRotated || g.angle != 0
	a.noteChatDiag(p, sc, s.vp, g)
	a.chatZoomWheel(g.box)
	return g.box
}

// themedChatboxGeometry places the chatbox at the theme's ao2_chatbox rect with its children at their design rects.
func (a *App) themedChatboxGeometry(sc *scene.Scene, s chatboxSpec, themeSkin *render.TexturePage, charSkin bool, nameCol sdl.Color) chatboxGeometry {
	g := chatboxGeometry{box: s.box, skin: themeSkin, angle: s.lay.angle(themeChatboxKey), pct: s.exportPct}
	g.name, g.msg = chatboxTextRects(g.box, s.lay, g.box.Y+chatBoxTopStrip)
	// The message runs to the chatbox's bottom: AO2 only offsets it by the chatbox origin (courtroom.cpp:3310), and
	// several themes' message rects overhang their chatbox.
	g.msg.H = g.box.Y + g.box.H - g.msg.Y
	// The canvas scale folds into the font as into the rects (one themeScalingFactor in AO2).
	g.nameFont, g.nameEmoji = a.themedChatFace(uikit.ElemShowname, uikit.DefaultScalePct, s.lay, sc.ShownameText)
	g.nameBold = a.elemBold(uikit.ElemShowname)
	g.align = renderAlign(a.themeShownameAlign)
	if g.pct == 0 {
		g.pct = a.themedChatPct(uikit.ElemMessage, a.chatPct, s.lay)
	}
	if charSkin {
		g.skin = nil
		return g
	}
	// AO2's widen-and-swap ladder, then the plate-less art for a blank name (courtroom.cpp:3320-3378); theme art only.
	g.name, g.skin = a.chatboxSkinLadder(g.name, s.lay, g.skin, g.nameFont, g.nameEmoji, sc.ShownameText, nameCol)
	g.skin, _ = a.chatboxSkinForShowname(sc.ShownameText, g.skin)
	return g
}

// overlayChatboxGeometry places the chatbox across the bottom of the stage, a flat panel growing to fit its message.
func (a *App) overlayChatboxGeometry(p *pane, sc *scene.Scene, s chatboxSpec, themeSkin *render.TexturePage, charSkin, skinned bool) chatboxGeometry {
	vp := s.vp
	boxH := vp.H / 4 * int32(a.boxPct) / uikit.DefaultScalePct
	if most := vp.H * 3 / 5; boxH > most {
		boxH = most
	}
	box := sdl.Rect{X: vp.X, Y: vp.Y + vp.H - boxH, W: vp.W, H: boxH}
	if s.movable {
		box = a.slotRect(slotChatbox, box, s.winW, s.winH)
	}
	g := chatboxGeometry{pct: s.exportPct}
	if g.pct == 0 {
		g.pct = a.messagePct()
	}
	wrapW := box.W - 2*chatOverlayPadX
	if !skinned {
		// The text is built first so the panel grows to the message it will show this frame. FontLineSpacing, not
		// the glyph box: the raster stacks rows by line spacing.
		a.ensureChatText(sc, wrapW, skinned, g.pct, s)
		lineH := a.messageRowPitchLogical(g.pct, a.messageFontFor(g.pct, sc.MessageText))
		grown := grownChatBoxH(box.H, vp.H, int32(a.chatMsgLines(wrapW, sc)), lineH)
		p.chatDiag.grew = grown > box.H
		box.Y -= grown - box.H
		box.H = grown
	}
	if !charSkin && themeSkin != nil {
		g.skin, _ = a.chatboxSkinForShowname(sc.ShownameText, themeSkin)
	}
	g.box = box
	// The name row is the strip above the message, inset alike above and below.
	g.name = sdl.Rect{X: box.X + chatOverlayPadX, Y: box.Y + chatOverlayNameY, W: wrapW, H: chatBoxTopStrip - 2*chatOverlayNameY}
	g.msg = sdl.Rect{X: box.X + chatOverlayPadX, Y: box.Y + chatBoxTopStrip, W: wrapW, H: box.H - chatBoxTopStrip}
	g.nameFont = a.elemFontFor(uikit.ElemShowname, uikit.DefaultScalePct, sc.ShownameText)
	g.nameEmoji = a.elemEmoji(uikit.ElemShowname, uikit.DefaultScalePct)
	g.nameBold = a.d.Prefs.Load().BoldNamesOn() || a.elemBold(uikit.ElemShowname)
	return g
}

// renderAlign maps the theme's showname_align to the drawer's.
func renderAlign(al shownameAlign) render.TextAlign {
	switch al {
	case shownameAlignCenter:
		return render.AlignCenter
	case shownameAlignRight:
		return render.AlignRight
	}
	return render.AlignLeft
}

// ensureChatText builds the drawing pane's message text for this chatbox; an export frame fits it to the frame.
func (a *App) ensureChatText(sc *scene.Scene, wrapW int32, skinned bool, pct int, s chatboxSpec) {
	if s.exportPct == 0 {
		a.ensureChatRaster(sc, wrapW, skinned, pct, 0)
		return
	}
	a.ensureChatRaster(sc, wrapW, skinned, pct, s.vp.H)
}

// ensureShowname builds the viewport's showname raster when the name, its face or its ink changed.
func (a *App) ensureShowname(st *render.Viewport, primary, emoji *ttf.Font, text string, col sdl.Color, bold bool) {
	c := a.ctx
	key := render.ShownameKey{Text: text, Color: col, Font: primary, Emoji: emoji, Bold: bold, DevPct: c.Scale.TextDevPct(), Gen: c.Fonts.Generation()}
	if st.ShownameMatches(key) {
		return
	}
	if text == "" || primary == nil {
		st.SetShowname(key, nil)
		return
	}
	st.SetShowname(key, a.ctx.Text.LabelRaster(primary, emoji, text, col, bold))
}

// noteChatDiag records the chatbox geometry for Debug → Session.
func (a *App) noteChatDiag(p *pane, sc *scene.Scene, vp sdl.Rect, g chatboxGeometry) {
	d := &p.chatDiag
	d.vpH, d.boxY, d.boxH = vp.H, g.box.Y, g.box.H
	d.textY, d.wrapW = g.msg.Y, g.msg.W
	d.renderPct, d.devScale = a.ctx.Scale.RenderPct(), a.ctx.Scale.TextDevPct()
	d.visible = int32(sc.VisibleRunes)
	d.lines, d.lineH, d.total = 0, 0, 0
	if r := p.stage.Raster(); r != nil {
		d.lines, d.lineH, d.total = int32(r.Lines()), r.LineH(), int32(r.TotalRunes())
	}
}
