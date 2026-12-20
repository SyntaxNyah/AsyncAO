package render

import (
	"github.com/SyntaxNyah/AsyncAO/internal/scene"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// ChatboxPart is what one chatbox box draws.
type ChatboxPart uint8

const (
	// ChatboxImage stretches skin art over the box.
	ChatboxImage ChatboxPart = iota
	// ChatboxFill is a flat panel with a one-pixel outline.
	ChatboxFill
	// ChatboxShowname is the speaker's name from the viewport's showname raster.
	ChatboxShowname
	// ChatboxMessage is the message from the viewport's chat raster or animated text.
	ChatboxMessage
)

// TextAlign places a line of text across its box.
type TextAlign uint8

const (
	// AlignLeft is the zero value: text starts at the box's left edge.
	AlignLeft TextAlign = iota
	// AlignCenter centres the text in the box.
	AlignCenter
	// AlignRight ends the text at the box's right edge.
	AlignRight
)

// VerticalAlign places a line of text up and down its box.
type VerticalAlign uint8

const (
	// VAlignTop is the zero value: the text's line starts at the box's top edge.
	VAlignTop VerticalAlign = iota
	// VAlignCenter centres the font's glyph box (ascent to descent) in the box.
	VAlignCenter
)

// ChatboxBox is one laid-out part of the chatbox, in the renderer's units, in z order.
type ChatboxBox struct {
	Kind ChatboxPart
	Rect sdl.Rect
	// Image is the ChatboxImage art; its owner keeps it alive for the frame.
	Image *sdl.Texture
	// Angle turns a ChatboxImage clockwise, in degrees.
	Angle float64
	// Color fills a ChatboxFill; Border outlines it.
	Color  sdl.Color
	Border sdl.Color
	// Align and VAlign place the showname across and up and down Rect.
	Align  TextAlign
	VAlign VerticalAlign
	// Clip is where the message may paint; ScrollY lifts it to keep the revealing row in view.
	Clip    sdl.Rect
	ScrollY int32
	// Opacity multiplies this part's alpha when OpacitySet is true.
	Opacity    float32
	OpacitySet bool
}

// ChatSelection is the highlighted rune range under the message.
type ChatSelection struct {
	On     bool
	Lo, Hi int
	Color  sdl.Color
}

// ChatboxDocument paints a laid-out skin document inside the viewport's chatbox pass.
type ChatboxDocument interface {
	PaintChatbox()
}

// ChatboxBoxes is the whole chatbox for one viewport; an empty Boxes draws no chatbox.
type ChatboxBoxes struct {
	Boxes     []ChatboxBox
	Document  ChatboxDocument
	Selection ChatSelection
	// ReduceMotion stills animated text.
	ReduceMotion bool
	// ScalePct is the renderer's scale in percent, for device-exact text.
	ScalePct int32
}

// DrawChatbox draws cb in order, then chat-layer effects over the chatbox (courtroom.cpp:3234-3237).
func (v *Viewport) DrawChatbox(ren *sdl.Renderer, sc *scene.Scene, cb *ChatboxBoxes, vp sdl.Rect) {
	if sc == nil {
		return
	}
	if cb != nil {
		if cb.Document != nil {
			cb.Document.PaintChatbox()
		} else {
			for i := range cb.Boxes {
				v.drawChatboxBox(ren, sc, cb, &cb.Boxes[i])
			}
		}
	}
	v.drawEffects(ren, vp, EffectLayerChat, EffectLayerTop)
}

// DrawChatboxPart draws one content element and restores the document painter's clip.
func (v *Viewport) DrawChatboxPart(ren *sdl.Renderer, sc *scene.Scene, cb *ChatboxBoxes, b *ChatboxBox) {
	previous := ren.GetClipRect()
	v.drawChatboxBox(ren, sc, cb, b)
	if previous == (sdl.Rect{}) {
		_ = ren.SetClipRect(nil)
	} else {
		_ = ren.SetClipRect(&previous)
	}
}

func (v *Viewport) drawChatboxBox(ren *sdl.Renderer, sc *scene.Scene, cb *ChatboxBoxes, b *ChatboxBox) {
	opacity := chatboxPartOpacity(b)
	switch b.Kind {
	case ChatboxImage:
		if b.Image == nil || opacity <= 0 {
			return
		}
		var previous sdl.TextureState
		if opacity < 1 {
			b.Image.State(&previous)
			_ = b.Image.SetAlphaMod(uint8(float32(previous.A) * opacity))
		}
		v.chatRect = b.Rect
		if b.Angle == 0 {
			_ = v.copies.Copy(ren, b.Image, nil, &v.chatRect)
		} else {
			_ = ren.CopyEx(b.Image, nil, &v.chatRect, b.Angle, nil, sdl.FLIP_NONE)
		}
		if opacity < 1 {
			_ = b.Image.SetColorMod(previous.R, previous.G, previous.B)
			_ = b.Image.SetAlphaMod(previous.A)
		}
	case ChatboxFill:
		fill, border := b.Color, b.Border
		fill.A = uint8(float32(fill.A) * opacity)
		border.A = uint8(float32(border.A) * opacity)
		v.fillChatRect(ren, b.Rect, fill)
		_ = ren.SetDrawColor(border.R, border.G, border.B, border.A)
		v.chatRect = b.Rect
		_ = ren.DrawRect(&v.chatRect)
	case ChatboxShowname:
		v.drawShowname(ren, cb, b, opacity)
	case ChatboxMessage:
		v.drawMessage(ren, sc, cb, b, opacity)
	}
}

func chatboxPartOpacity(b *ChatboxBox) float32 {
	if !b.OpacitySet {
		return 1
	}
	if b.Opacity < 0 {
		return 0
	}
	if b.Opacity > 1 {
		return 1
	}
	return b.Opacity
}

// fillChatRect fills r; an opaque colour skips blending, which SDL's software renderer does per pixel even at full alpha.
func (v *Viewport) fillChatRect(ren *sdl.Renderer, r sdl.Rect, col sdl.Color) {
	_ = ren.SetDrawColor(col.R, col.G, col.B, col.A)
	v.chatRect = r
	if col.A != channelMax {
		_ = ren.FillRect(&v.chatRect)
		return
	}
	_ = ren.SetDrawBlendMode(sdl.BLENDMODE_NONE)
	_ = ren.FillRect(&v.chatRect)
	_ = ren.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
}

// drawShowname draws the name raster in b.Rect, placed by b.Align and b.VAlign and clipped to the box's width.
func (v *Viewport) drawShowname(ren *sdl.Renderer, cb *ChatboxBoxes, b *ChatboxBox, opacity float32) {
	m := v.name
	if m == nil {
		return
	}
	x, w := alignedSpan(b.Rect, m.PrefixWidth(m.TotalRunes()), b.Align)
	y := shownameY(b.Rect, m, b.VAlign)
	clip := sdl.Rect{X: x, Y: y, W: w, H: m.Height()}
	v.chatRect = clip
	_ = ren.SetClipRect(&v.chatRect)
	m.DrawScaledOpacity(ren, m.TotalRunes(), x, y, cb.ScalePct, &clip, opacity)
	_ = ren.SetClipRect(nil)
}

// shownameY is where the name raster's top goes in box: the top edge, or the glyph box centred in the box.
func shownameY(box sdl.Rect, m *MessageRaster, al VerticalAlign) int32 {
	if al != VAlignCenter {
		return box.Y
	}
	top, h := m.GlyphBox()
	return box.Y + (box.H-h)/2 - top
}

// alignedSpan is where a line textW wide starts in box and how much of the box is left for it; never left of box.
func alignedSpan(box sdl.Rect, textW int32, al TextAlign) (x, maxW int32) {
	off := int32(0)
	switch al {
	case AlignCenter:
		off = (box.W - textW) / 2
	case AlignRight:
		off = box.W - textW
	}
	if off < 0 {
		off = 0
	}
	return box.X + off, box.W - off
}

// drawMessage draws the selection highlight, then the revealed message, inside b.Clip.
func (v *Viewport) drawMessage(ren *sdl.Renderer, sc *scene.Scene, cb *ChatboxBoxes, b *ChatboxBox, opacity float32) {
	if v.raster == nil && v.anim == nil {
		return
	}
	clip := b.Clip
	y := b.Rect.Y - b.ScrollY
	v.chatRect = clip
	_ = ren.SetClipRect(&v.chatRect)
	if cb.Selection.On {
		selection := cb.Selection
		selection.Color.A = uint8(float32(selection.Color.A) * opacity)
		v.drawChatSelection(ren, &selection, b.Rect.X, y, b.Rect.W, sc.VisibleRunes)
	}
	if v.anim != nil {
		v.anim.Draw(ren, v.glyphs, v.animFont, v.AnimClock(), sc.VisibleRunes, b.Rect.X, y, cb.ReduceMotion, opacity)
	} else {
		v.raster.DrawScaledOpacity(ren, sc.VisibleRunes, b.Rect.X, y, cb.ScalePct, &clip, opacity)
	}
	_ = ren.SetClipRect(nil)
}

// drawChatSelection fills the selected range, one band per line and only over revealed runes; animated text has no
// per-rune layout, so its whole block is highlighted.
func (v *Viewport) drawChatSelection(ren *sdl.Renderer, sel *ChatSelection, x, y, wrapW int32, visible int) {
	if v.raster == nil {
		v.fillChatRect(ren, sdl.Rect{X: x, Y: y, W: wrapW, H: v.anim.Height()}, sel.Color)
		return
	}
	lo, hi := sel.Lo, sel.Hi
	if lo > hi {
		lo, hi = hi, lo
	}
	if hi > visible {
		hi = visible
	}
	m := v.raster
	for i := 0; i < m.Lines(); i++ {
		if x0, x1, ok := m.LineSpanX(i, lo, hi); ok && x1 > x0 {
			v.fillChatRect(ren, sdl.Rect{X: x + x0, Y: y + int32(i)*m.LineH(), W: x1 - x0, H: m.LineH()}, sel.Color)
		}
	}
}
