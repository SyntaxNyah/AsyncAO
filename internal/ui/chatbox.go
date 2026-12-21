package ui

import (
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/scene"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// chatboxSpec says where one chatbox goes. The document lays itself out in vp; exportPct is nonzero for an export.
type chatboxSpec struct {
	vp sdl.Rect
	// The old layout fields stay until phase 4 moves player resizing to user.css.
	lay *themeLayoutCache
	box sdl.Rect
	// movable lets the layout editor move the overlay; winW and winH are the window its position is a fraction of.
	movable    bool
	winW, winH int32
	exportPct  int
}

// chatboxNameVAlign centres the name's glyph box in its document element.
const chatboxNameVAlign = render.VAlignCenter

// chatboxHidden reports a blankpost or an idle stage, which show no chatbox.
func chatboxHidden(sc *scene.Scene) bool {
	return sc.IsBlankPost || (sc.MessageText == "" && sc.ShownameText == "")
}

// drawChatbox draws a skin document through the viewport's one chatbox pass. Until a document is ready, only text draws.
func (a *App) drawChatbox(sc *scene.Scene, s chatboxSpec) {
	p := a.drawingPane()
	cb := &p.chatbox
	cb.Boxes = cb.Boxes[:0]
	cb.Document = nil
	shown := !chatboxHidden(sc)
	box := s.vp
	if shown {
		doc := a.skins().document(p, sc)
		if doc != nil && doc.status == chatboxDocumentReady {
			doc.begin(p.stage, sc, s, cb)
			if rect, ok := doc.rootRect(); ok {
				box = rect
			}
		} else {
			box = a.drawChatboxTextOnly(p, sc, s, cb)
		}
	}
	p.stage.DrawChatbox(a.ctx.Ren, sc, cb, s.vp)
	if shown && s.exportPct == 0 {
		a.drawChatEgg(box, sc.MessageText)
	}
}

// drawChatboxTextOnly is the no-skin path required by the format: text remains visible without inventing a skin.
func (a *App) drawChatboxTextOnly(p *pane, sc *scene.Scene, s chatboxSpec, cb *render.ChatboxBoxes) sdl.Rect {
	vp := s.vp
	boxPct := a.boxPct
	if boxPct <= 0 {
		boxPct = uikit.DefaultScalePct
	}
	boxH := vp.H / 4 * int32(boxPct) / uikit.DefaultScalePct
	if most := vp.H * 3 / 5; boxH > most {
		boxH = most
	}
	box := sdl.Rect{X: vp.X, Y: vp.Y + vp.H - boxH, W: vp.W, H: boxH}
	pct := a.messagePct()
	fitH := int32(0)
	if s.exportPct > 0 {
		pct, fitH = s.exportPct, vp.H
	}
	wrapW := box.W - 2*chatOverlayPadX
	a.ensureChatRaster(sc, wrapW, false, pct, fitH)
	lineH := a.messageRowPitchLogical(pct, a.messageFontFor(pct, sc.MessageText))
	grown := grownChatBoxH(box.H, vp.H, int32(a.chatMsgLines(wrapW, sc)), lineH)
	box.Y -= grown - box.H
	box.H = grown
	name := sdl.Rect{X: box.X + chatOverlayPadX, Y: box.Y + chatOverlayNameY, W: wrapW, H: chatBoxTopStrip - 2*chatOverlayNameY}
	message := sdl.Rect{X: box.X + chatOverlayPadX, Y: box.Y + chatBoxTopStrip, W: wrapW, H: box.H - chatBoxTopStrip}
	prefs := a.d.Prefs.Load()
	nameColor := uikit.ColAccent
	if prefs.NameColors {
		nameColor = nameColorForDocument(sc.ShownameText, prefs.NameSat, prefs.NameVal)
	}
	primary := a.elemFontFor(uikit.ElemShowname, uikit.DefaultScalePct, sc.ShownameText)
	emoji := a.elemEmoji(uikit.ElemShowname, uikit.DefaultScalePct)
	bold := prefs.BoldNamesOn() || a.elemBold(uikit.ElemShowname)
	a.ensureShowname(p.stage, primary, emoji, sc.ShownameText, nameColor, bold)
	cb.Boxes = append(cb.Boxes,
		render.ChatboxBox{Kind: render.ChatboxShowname, Rect: name, VAlign: chatboxNameVAlign},
		render.ChatboxBox{Kind: render.ChatboxMessage, Rect: message, Clip: message})
	cb.ReduceMotion = prefs.ReduceMotionOn || prefs.DisableEffects
	cb.ScalePct = a.ctx.Scale.RenderPct()
	if s.exportPct == 0 {
		scroll := a.chatCrawlFollow(chatCrawlOffset(p.stage.Raster(), sc.VisibleRunes, message.H))
		cb.Boxes[1].ScrollY = scroll
		a.handleChatSelect(message, scroll, sc)
		cb.Selection = render.ChatSelection{On: a.chatSelActive, Lo: a.chatSelA, Hi: a.chatSelB, Color: a.highlightFill()}
	}
	if anim := p.stage.Animated(); anim != nil && anim.Animates(cb.ReduceMotion) {
		a.NoteAnimating()
	}
	a.noteChatDrawn(name)
	a.noteChatDrawn(message)
	return box
}

// ensureShowname builds the viewport's showname raster when the name, its face or its ink changed.
func (a *App) ensureShowname(st *render.Viewport, primary, emoji *ttf.Font, text string, col sdl.Color, bold bool, override ...chatTextStyle) {
	if len(override) != 0 {
		style := override[0]
		primary = style.face(uikit.DefaultScalePct, text, primary)
		col = style.color
		bold = style.fontKey.Weight >= markupBoldWeight
	}
	c := a.ctx
	key := render.ShownameKey{Text: text, Color: col, Font: c.Fonts.StyleOf(primary), Emoji: c.Fonts.StyleOf(emoji), Bold: bold, DevPct: c.Scale.TextDevPct(), Gen: c.Fonts.Generation()}
	if st.ShownameMatches(key) {
		return
	}
	if text == "" || primary == nil {
		st.SetShowname(key, nil)
		return
	}
	st.SetShowname(key, a.ctx.Text.LabelRaster(primary, emoji, text, col, bold))
}
