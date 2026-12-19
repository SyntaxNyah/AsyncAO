package ui

import (
	"github.com/SyntaxNyah/AsyncAO/internal/network"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// The look of the server list: its colours, buttons and fields.

// Green is encrypted, yellow is not, red cannot be joined, and gold is saved.
var (
	lcPanel   = sdl.Color{R: 26, G: 26, B: 32, A: 255}
	lcBar     = sdl.Color{R: 21, G: 21, B: 26, A: 255}
	lcCard    = sdl.Color{R: 37, G: 37, B: 45, A: 255}
	lcHover   = sdl.Color{R: 48, G: 48, B: 58, A: 255}
	lcInset   = sdl.Color{R: 17, G: 17, B: 21, A: 255}
	lcLine    = sdl.Color{R: 51, G: 51, B: 61, A: 255}
	lcLineHi  = sdl.Color{R: 72, G: 72, B: 84, A: 255}
	lcDim     = sdl.Color{R: 168, G: 168, B: 174, A: 255}
	lcQuiet   = sdl.Color{R: 146, G: 146, B: 153, A: 255}
	lcStar    = sdl.Color{R: 122, G: 122, B: 130, A: 255}
	lcLoading = sdl.Color{R: 57, G: 57, B: 66, A: 255}
	lcGreen   = sdl.Color{R: 70, G: 200, B: 90, A: 255}
	lcYellow  = sdl.Color{R: 222, G: 205, B: 58, A: 255}
	lcGold    = sdl.Color{R: 255, G: 176, B: 32, A: 255}
	lcOldEdge = sdl.Color{R: 201, G: 79, B: 79, A: 255}
	lcWhite   = sdl.Color{R: 255, G: 255, B: 255, A: 255}
)

// How much of the highlight colour, or of the red of a warning, is in a part of the list, in percent.
const (
	serverMixBar      = 9
	serverMixBarLine  = 30
	serverMixStrip    = 11
	serverMixStripEnd = 34
	serverMixForm     = 12
	serverMixMarked   = 18
	serverMixJoin     = 24
	serverMixJoinEdge = 75
	serverMixJoining  = 10
	serverMixWaitEdge = 45
	serverMixOutline  = 60
	serverMixCalm     = 65
)

// How much white is in the light variants of the highlight colour, in percent.
const (
	serverMixPale  = 50
	serverMixLight = 20
)

const serverButtonPad int32 = 12

// serverLook is the colours of a button, at rest and under the mouse.
type serverLook struct{ fill, edge, ink, hoverFill, hoverEdge, hoverInk sdl.Color }

// serverPale is the highlight colour for text on dark buttons, serverCalm the one for the edge of rows that are no
// servers: the bright one looks thicker than it is.
func (a *App) serverPale() sdl.Color { return mixColor(a.ward.accent, lcWhite, serverMixPale) }
func (a *App) serverCalm() sdl.Color { return mixColor(lcPanel, a.ward.accent, serverMixCalm) }

// outlineLook is a quiet button, in the highlight colour or grey.
func (a *App) outlineLook(isBlue bool) serverLook {
	if !isBlue {
		return serverLook{lcPanel, lcLineHi, wcSoft, lcPanel, a.ward.accent, wcText}
	}
	return serverLook{lcPanel, mixColor(lcPanel, a.ward.accent, serverMixOutline), a.serverPale(), lcPanel, a.ward.accent, wcText}
}

func (a *App) strongLook() serverLook {
	accent, light := a.ward.accent, mixColor(a.ward.accent, lcWhite, serverMixLight)
	return serverLook{accent, accent, wcAccentInk, light, light, wcAccentInk}
}

func (a *App) joinLook() serverLook {
	accent := a.ward.accent
	return serverLook{mixColor(lcCard, accent, serverMixJoin), mixColor(lcCard, accent, serverMixJoinEdge), a.serverPale(), accent, accent, wcAccentInk}
}

func (a *App) joiningLook() serverLook {
	accent, fill := a.ward.accent, mixColor(lcPanel, a.ward.accent, serverMixJoining)
	return serverLook{fill, mixColor(lcPanel, accent, serverMixWaitEdge), accent, fill, accent, a.serverPale()}
}

func serverSecurityColor(e *network.ServerEntry) sdl.Color {
	switch e.Security() {
	case network.SecurityWSS:
		return lcGreen
	case network.SecurityWS:
		return lcYellow
	}
	return lcOldEdge
}

func (a *App) serverButton(id uikit.WidgetID, r sdl.Rect, label string, look serverLook, isBold bool) bool {
	c := a.ctx
	fill, edge, ink := look.fill, look.edge, look.ink
	if c.Input.Hovering(r) {
		fill, edge, ink = look.hoverFill, look.hoverEdge, look.hoverInk
	}
	c.Draw.RoundRect(r, a.wardRad(wardRadSeg), 1, fill, edge)
	face := c.Fonts.ChromeFace()
	w, _ := c.Text.FontWidth(face, label, isBold)
	c.Text.LabelClippedFont(face, r.X+max((r.W-w)/2, 0), r.Y+(r.H-a.wardLineH())/2, r.W, label, ink, isBold)
	return c.Input.Pressable(id.With("r"), r, uikit.PressOpts{}).Clicked
}

func (a *App) serverButtonW(label string) int32 {
	return a.ctx.Text.Width(label) + 2*serverButtonPad
}

// drawServerIcon draws an icon, size pixels wide, in the middle of r.
func (a *App) drawServerIcon(icon uikit.Icon, r sdl.Rect, size int32, ink sdl.Color) {
	a.ctx.Draw.Icon(icon, sdl.Rect{X: r.X + (r.W-size)/2, Y: r.Y + (r.H-size)/2, W: size, H: size}, ink)
}

func (a *App) serverField(id uikit.WidgetID, r sdl.Rect, value, hint string, isLocked bool) (string, bool) {
	c := a.ctx
	edge := lcLineHi
	switch {
	case a.lobby.badField == id:
		edge = wcDanger
	case c.Focus.ID() == id:
		edge = a.ward.accent
	}
	c.Draw.RoundRect(r, a.wardRad(wardRadSeg), 1, lcInset, edge)
	if isLocked {
		c.Text.LabelClipped(r.X+serverGap, r.Y+(r.H-a.wardLineH())/2, r.W-2*serverGap, value, lcDim)
		return value, false
	}
	next, enter := c.Fields.TextFieldBare(id, sdl.Rect{X: r.X + 2, Y: r.Y + 1, W: r.W - 4, H: r.H - 2}, value, hint)
	if next != value && a.lobby.badField == id {
		a.lobby.badField = uikit.NoWidget
	}
	return next, enter
}

// serverCheck draws a tick box with its label, starting at x, and reports a click.
func (a *App) serverCheck(id uikit.WidgetID, x, midY int32, label string, isOn bool, ink sdl.Color) bool {
	c := a.ctx
	r := sdl.Rect{X: x, Y: midY - serverBarButtonH/2, W: serverCheckW(c, label), H: serverBarButtonH}
	if c.Input.Hovering(r) {
		ink = wcText
	}
	a.wardCheck(x, midY-wardCheckPx/2, isOn)
	c.Text.Label(x+wardCheckPx+serverGap, midY-a.wardLineH()/2, label, ink)
	return c.Input.Pressable(id.With("r"), r, uikit.PressOpts{}).Clicked
}

func serverCheckW(c *uikit.Ctx, label string) int32 {
	return wardCheckPx + serverGap + c.Text.Width(label)
}

// serverLink draws a word to click at x.
func (a *App) serverLink(id uikit.WidgetID, x, midY int32, label string, do serverAction) {
	c := a.ctx
	r := sdl.Rect{X: x, Y: midY - serverBarButtonH/2, W: c.Text.Width(label), H: serverBarButtonH}
	ink := a.ward.accent
	if c.Input.Hovering(r) {
		ink = a.serverPale()
	}
	c.Text.Label(x, midY-a.wardLineH()/2, label, ink)
	if c.Input.Pressable(id.With("r"), r, uikit.PressOpts{}).Clicked {
		a.lobby.press(do, nil)
	}
}

// serverClose draws an X button at x.
func (a *App) serverClose(id uikit.WidgetID, x, midY int32, do serverAction) {
	const cross = 12
	c := a.ctx
	r := sdl.Rect{X: x, Y: midY - serverBarButtonH/2, W: serverBarButtonH, H: serverBarButtonH}
	ink := lcDim
	if c.Input.Hovering(r) {
		c.Draw.FillRound(sdl.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}, a.wardRad(wardRadSeg), lcLine)
		ink = wcText
	}
	a.drawServerIcon(uikit.IconCross, r, cross, ink)
	if c.Input.Pressable(id.With("r"), r, uikit.PressOpts{}).Clicked {
		a.lobby.press(do, nil)
	}
}
