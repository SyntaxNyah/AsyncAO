package ui

import (
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/helper/value"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// Help while a slash command is typed into an OOC field, from the list the server sent (courtroom.Session.Commands).
// The wheel and Up/Down go through the rows, and Tab or a click takes one. On a server without the list nothing shows
// and the keys keep their usual meaning.

const (
	commandHintRows = 8 // rows in view, the usage rows included
	// commandHintUsageRows caps the usage rows that stay in view under a list of values.
	commandHintUsageRows = 3
	commandHintWheelRows = 3 // rows per wheel step
	commandHintRowH      = int32(22)
	commandHintPad       = int32(4)
	commandHintGap       = int32(2) // between the rows and the field
	commandHintMinW      = int32(360)
	commandHintSepW      = int32(14) // between a row's text and its explanation
)

var commandHintScrollID = uikit.ID("cmdhints")

// commandHints is the state of the help shown for one tab's OOC line.
type commandHints struct {
	// list scrolls; usage stays below it.
	list, usage []courtroom.CommandHint
	// selected is the row Tab takes, top the first one in view; both index list.
	selected, top int
	line          string
	// stale asks for new rows although the line is the same: the commands or the players changed.
	stale bool
	// panel is where the help was last drawn, for input on the next frame; W is 0 while none shows.
	panel sdl.Rect
	// field is the focused OOC field's rect this frame, W 0 when none is focused.
	field sdl.Rect
}

// set splits the rows: those that can be taken scroll, and the explanations after them stay in view. With nothing to
// take, the explanations are the list.
func (h *commandHints) set(line string, rows []courtroom.CommandHint) {
	takeable := 0
	for takeable < len(rows) && rows[takeable].Line != "" {
		takeable++
	}
	if takeable == 0 {
		takeable = len(rows)
	}
	h.list, h.usage = rows[:takeable], rows[takeable:min(len(rows), takeable+commandHintUsageRows)]
	if line != h.line {
		h.selected, h.top = 0, 0
	}
	h.line, h.stale = line, false
	h.selected = value.Clamp(h.selected, 0, max(len(h.list)-1, 0))
	h.scrollTo(h.top)
}

// inView is how many list rows show at once.
func (h *commandHints) inView() int { return min(len(h.list), commandHintRows-len(h.usage)) }

func (h *commandHints) scrollTo(top int) { h.top = value.Clamp(top, 0, len(h.list)-h.inView()) }

// selectRow moves the selection and scrolls only as far as needed to show it.
func (h *commandHints) selectRow(row int) {
	h.selected = value.Clamp(row, 0, len(h.list)-1)
	if h.selected < h.top {
		h.scrollTo(h.selected)
	} else if h.selected >= h.top+h.inView() {
		h.scrollTo(h.selected - h.inView() + 1)
	}
}

func isOOCField(id uikit.WidgetID) bool { return id == oocFieldID || id == oocBoxFieldID }

// noteOOCField tells the hints where the OOC field that has the focus drew.
func (a *App) noteOOCField(id uikit.WidgetID, r sdl.Rect) {
	if a.ctx.Focus.ID() == id {
		a.activeScreen().cmdHints.field = r
	}
}

// updateCommandHints reports whether there is help for the line. An unchanged line does no work.
func (a *App) updateCommandHints() bool {
	if a.activeState().sess == nil || !isOOCField(a.ctx.Focus.ID()) || a.d.Prefs.Load().HideCommandHints {
		return false
	}
	if h := &a.activeScreen().cmdHints; h.stale || h.line != a.draftRef().OOC {
		h.set(a.draftRef().OOC, a.activeState().sess.CommandHints(a.draftRef().OOC))
	}
	return len(a.activeScreen().cmdHints.list) > 0
}

// handleCommandHints runs before the screens draw, so the input it uses reaches nothing else.
func (a *App) handleCommandHints() {
	c, h := a.ctx, &a.activeScreen().cmdHints
	h.field = sdl.Rect{}
	if c.Layers.IsOpen(paletteLayerID) || !a.updateCommandHints() || h.panel.W == 0 {
		return
	}
	if c.Input.Hovering(h.panel) {
		a.logSelPressed = false // a press here must not start a selection in the log underneath
		if ticks := c.Input.WheelIn(h.panel); ticks != 0 {
			h.scrollTo(h.top - int(ticks)*commandHintWheelRows)
		}
	}

	list := a.commandHintListRect()
	row := sdl.Rect{X: list.X, Y: list.Y, W: list.W, H: commandHintRowH}
	taken := -1
	for i := h.top; i < h.top+h.inView(); i++ {
		if c.Input.Pressable(commandHintScrollID.With("row").At(i), row, uikit.PressOpts{}).Clicked {
			taken = i
		}
		row.Y += commandHintRowH
	}
	// Rows win their presses; this registers only the blank panel left around them.
	c.Input.Pressable(commandHintScrollID.With("blank"), h.panel, uikit.PressOpts{})
	if taken >= 0 {
		a.takeCommandHint(h.list[taken])
		return
	}
	if h.list[0].Line == "" {
		return // nothing to choose from, only explanations
	}
	// While sent lines are being recalled, Up and Down go on doing that.
	if !a.activeScreen().oocRecalling {
		switch c.Input.Key() {
		case sdl.K_UP:
			h.selectRow(h.selected - 1)
			c.Input.TakeKey()
		case sdl.K_DOWN:
			h.selectRow(h.selected + 1)
			c.Input.TakeKey()
		}
	}
	if pressed, back := c.Input.Tab(); pressed && !back {
		c.Input.TakeTab()
		a.takeCommandHint(h.list[h.selected])
	}
}

func (a *App) takeCommandHint(hint courtroom.CommandHint) {
	if hint.Line == "" {
		return
	}
	a.draftRef().OOC = hint.Line
	a.activeScreen().oocRecalling = false // a taken hint is a new draft
	a.ctx.Fields.ResetCaret()
}

// commandHintListRect is the scrolling rows' part of the panel, without the scrollbar.
func (a *App) commandHintListRect() sdl.Rect {
	h := &a.activeScreen().cmdHints
	r := sdl.Rect{X: h.panel.X + commandHintPad, Y: h.panel.Y + commandHintPad, W: h.panel.W - 2*commandHintPad, H: int32(h.inView()) * commandHintRowH}
	if h.inView() < len(h.list) {
		r.W -= uikit.ScrollBarW + scrollBarGap
	}
	return r
}

// drawCommandHints draws the help above the OOC field, or below it when there is no room.
func (a *App) drawCommandHints(w, h int32) {
	c, hints := a.ctx, &a.activeScreen().cmdHints
	hints.panel = sdl.Rect{}
	field := hints.field
	if field.W == 0 || c.Layers.IsOpen(paletteLayerID) || !a.updateCommandHints() {
		return
	}
	rows := int32(hints.inView() + len(hints.usage))
	panel := sdl.Rect{X: field.X, W: max(field.W, commandHintMinW), H: rows*commandHintRowH + 2*commandHintPad}
	panel.X = max(min(panel.X, w-panel.W), 0)
	panel.Y = field.Y - panel.H - commandHintGap
	if panel.Y < 0 {
		panel.Y = min(field.Y+field.H+commandHintGap, max(h-panel.H, 0))
	}
	hints.panel = panel
	c.Draw.Fill(panel, uikit.ColBackground)
	c.Draw.Border(panel, uikit.ColAccent)

	list := a.commandHintListRect()
	if hidden := len(hints.list) - hints.inView(); hidden > 0 {
		track := sdl.Rect{X: list.X + list.W + scrollBarGap, Y: list.Y, W: uikit.ScrollBarW, H: list.H}
		was := int32(hints.top) * commandHintRowH
		now := c.Widgets.VScrollbar(commandHintScrollID, track, was, int32(len(hints.list))*commandHintRowH, list.H)
		if now != was {
			hints.scrollTo(int((now + commandHintRowH/2) / commandHintRowH))
		}
	}
	row := sdl.Rect{X: list.X, Y: list.Y, W: list.W, H: commandHintRowH}
	for i := hints.top; i < hints.top+hints.inView(); i++ {
		a.drawCommandHint(row, hints.list[i], i == hints.selected)
		row.Y += commandHintRowH
	}
	row.W = panel.W - 2*commandHintPad
	for _, usage := range hints.usage {
		a.drawCommandHint(row, usage, false)
		row.Y += commandHintRowH
	}
}

func (a *App) drawCommandHint(r sdl.Rect, hint courtroom.CommandHint, selected bool) {
	c := a.ctx
	ink := uikit.ColTextDim
	if hint.Line != "" {
		ink = uikit.ColText
		if selected {
			c.Draw.Fill(r, uikit.ColPanelHi)
		} else if c.Input.Hovering(r) {
			c.Draw.Fill(r, uikit.ColPanel)
		}
	}
	c.Text.LabelClipped(r.X+commandHintPad, r.Y+commandHintGap, r.W-2*commandHintPad, hint.Text, ink)
	used := c.Text.Width(hint.Text) + commandHintSepW + 2*commandHintPad
	if hint.Detail != "" && used < r.W {
		c.Text.LabelClipped(r.X+used, r.Y+commandHintGap, r.W-used, hint.Detail, uikit.ColTextDim)
	}
}
