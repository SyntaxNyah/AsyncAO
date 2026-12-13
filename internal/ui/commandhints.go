package ui

import (
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// Help while a slash command is typed into an OOC field, from the list the server sent (courtroom.Session.Commands).
// Tab or a click takes a row; on a server without the list nothing shows and Tab moves on as always.

const (
	commandHintRows = 8
	commandHintRowH = int32(22)
	commandHintPad  = int32(4)
	commandHintGap  = int32(2) // between the rows and the field
	commandHintMinW = int32(360)
	commandHintSepW = int32(14) // between a row's text and its explanation
)

// commandHints is the state of the help shown for one tab's OOC line.
type commandHints struct {
	rows []courtroom.CommandHint
	line string
	// stale asks for new rows although the line is the same: the commands or the players changed.
	stale bool
	// panel is where the rows were last drawn, for clicks on the next frame; W is 0 while none show.
	panel sdl.Rect
	// field is the focused OOC field's rect this frame, W 0 when none is focused.
	field sdl.Rect
}

func isOOCField(id string) bool { return id == "ooc" || id == "oocmsg" }

// noteOOCField tells the hints where the OOC field that has the focus drew.
func (a *App) noteOOCField(id string, r sdl.Rect) {
	if a.ctx.focusID == id {
		a.cmdHints.field = r
	}
}

// currentCommandHints is recomputed only when something changed, so an idle frame does no work.
func (a *App) currentCommandHints() []courtroom.CommandHint {
	if a.sess == nil || !isOOCField(a.ctx.focusID) {
		return nil
	}
	h := &a.cmdHints
	if h.stale || h.line != a.oocInput {
		h.rows = a.sess.CommandHints(a.oocInput, commandHintRows)
		h.line, h.stale = a.oocInput, false
	}
	return h.rows
}

// handleCommandHints takes a row by Tab or click. It runs before the screens draw, so neither reaches anything else.
func (a *App) handleCommandHints() {
	c := a.ctx
	panel := a.cmdHints.panel
	a.cmdHints.field = sdl.Rect{}
	rows := a.currentCommandHints()
	if len(rows) == 0 || panel.W == 0 {
		return
	}
	if c.hovering(panel) {
		a.logSelPressed = false // a press here must not start a selection in the log underneath
		if c.clicked {
			c.clicked = false
			if i := int((c.mouseY - panel.Y - commandHintPad) / commandHintRowH); i >= 0 && i < len(rows) {
				a.takeCommandHint(rows[i])
			}
			return
		}
	}
	// Values come before the rows that only explain, so the first row says whether Tab has something to take.
	if c.tabPressed && !c.tabShift && rows[0].Line != "" {
		c.tabPressed = false
		a.takeCommandHint(rows[0])
	}
}

func (a *App) takeCommandHint(hint courtroom.CommandHint) {
	if hint.Line == "" {
		return
	}
	a.oocInput = hint.Line
	a.ctx.caretField = "" // the caret goes to the end of the new line
}

// drawCommandHints draws the rows above the OOC field, or below it when there is no room.
func (a *App) drawCommandHints(w, h int32) {
	c := a.ctx
	a.cmdHints.panel = sdl.Rect{}
	field := a.cmdHints.field
	rows := a.currentCommandHints()
	if field.W == 0 || len(rows) == 0 || a.paletteOpen {
		return
	}
	panel := sdl.Rect{X: field.X, W: max(field.W, commandHintMinW), H: int32(len(rows))*commandHintRowH + 2*commandHintPad}
	panel.X = max(min(panel.X, w-panel.W), 0)
	panel.Y = field.Y - panel.H - commandHintGap
	if panel.Y < 0 {
		panel.Y = min(field.Y+field.H+commandHintGap, max(h-panel.H, 0))
	}
	a.cmdHints.panel = panel
	c.Fill(panel, ColBackground)
	c.Border(panel, ColAccent)
	for i, row := range rows {
		r := sdl.Rect{X: panel.X + commandHintPad, Y: panel.Y + commandHintPad + int32(i)*commandHintRowH, W: panel.W - 2*commandHintPad, H: commandHintRowH}
		ink := ColText
		if row.Line == "" {
			ink = ColTextDim
		} else if i == 0 || c.hovering(r) {
			c.Fill(r, ColPanelHi)
		}
		c.LabelClipped(r.X+commandHintPad, r.Y+commandHintGap, r.W-2*commandHintPad, row.Text, ink)
		used := c.TextWidth(row.Text) + commandHintSepW + 2*commandHintPad
		if row.Detail != "" && used < r.W {
			c.LabelClipped(r.X+used, r.Y+commandHintGap, r.W-used, row.Detail, ColTextDim)
		}
	}
}
