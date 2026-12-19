package ui

import (
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// Command palette (Ctrl+Space): one fuzzy search over every Extras action (the canonical client-action table) plus this
// server's slash-command reference (software-aware, from the mod dashboard's data). Running an action fires it; picking
// a slash command inserts its form into the OOC input; the palette never sends a server command itself. Drawn over the
// courtroom only while open.

const (
	paletteW    = int32(540)
	paletteRowH = int32(24)
	paletteMaxN = 12 // visible matches (the query narrows the rest)
)

var paletteInputID = uikit.ID("palette_q")

// paletteMatch is one filtered row: an Extras action (widget >= 0), a slash
// command reference line (cmd != ""), or a palette-only extra action (run != nil).
type paletteMatch struct {
	label, hint string
	owner       string // command name or action family, kept separate from the display label
	// widget indexes extrasWidgets() (-1 for command / extra-action rows); cmd is
	// the command form to insert ("" for actions); run is set ONLY for
	// paletteExtraActions rows (a method value, so no per-call closure alloc).
	widget int
	cmd    string
	run    func(a *App)
}

// paletteExtra is one palette-only action row: the actions of the retired Extras "Hide chrome"/"Edit Layout"
// widgets plus the toolbox's own entries, which have no extrasWidgets() slot. run is a method value bound at
// table-build time, never a closure capturing an *App, so the table is package-level and iteration stays
// allocation-free (as with compactToolboxChips).
type paletteExtra struct {
	label, desc string
	run         func(a *App)
	// offered hides the row while it answers false; nil is always shown.
	offered func(a *App) bool
}

// paletteExtraActions is the fixed set of palette-only actions, merged ahead of the server commands. They reuse the
// compact* method values so the palette, hotkey and toolbox chip behave identically.
var paletteExtraActions = []paletteExtra{
	{"Edit Layout", "Rearrange the courtroom — drag & resize every box", (*App).compactEditLayout, nil},
	{"Hide UI pieces", "Per-piece show/hide list for the courtroom chrome", (*App).compactHideUI, nil},
	{"Add a player on this server", "Play a second character here in its own tab, over the same connection", (*App).requestAddPlayer, (*App).canAddPlayer},
}

// fuzzyMatch reports whether every rune of query appears in s in order (case-insensitive).
func fuzzyMatch(s, query string) bool {
	if query == "" {
		return true
	}
	s, query = strings.ToLower(s), strings.ToLower(query)
	i := 0
	for _, r := range s {
		if i < len(query) && r == rune(query[i]) {
			i++
		}
	}
	return i == len(query)
}

// paletteCommandForm extracts the insertable command from a reference line
// ("Ban — /ban -i <ipid> …" → "/ban -i <ipid> …"); lines without a slash form
// (footnotes) return "".
func paletteCommandForm(line string) string {
	if i := strings.Index(line, "/"); i >= 0 {
		return strings.TrimSpace(line[i:])
	}
	return ""
}

// paletteMatches builds the filtered rows for the query: actions first (the
// things you run), then this server's slash commands. Bounded by paletteMaxN.
func (a *App) paletteMatches(query string) []paletteMatch {
	out := make([]paletteMatch, 0, paletteMaxN)
	for i, w := range a.extrasWidgets() {
		if len(out) >= paletteMaxN {
			return out
		}
		if fuzzyMatch(w.label+" "+w.desc, query) {
			out = append(out, paletteMatch{label: w.label, hint: w.desc, widget: i})
		}
	}
	// Palette-only actions have no extrasWidgets() slot (the toolbox owns them), so they'd be unreachable otherwise.
	// widget -1 marks a non-widget row.
	for i := range paletteExtraActions {
		if len(out) >= paletteMaxN {
			return out
		}
		e := &paletteExtraActions[i]
		if e.offered != nil && !e.offered(a) {
			continue
		}
		if fuzzyMatch(e.label+" "+e.desc, query) {
			out = append(out, paletteMatch{label: e.label, hint: e.desc, owner: "extra", widget: -1, run: e.run})
		}
	}
	if a.activeState().sess != nil && len(a.activeState().sess.Commands) > 0 { // the server's own list beats our reference
		for _, command := range a.activeState().sess.Commands {
			for i, form := range command.Forms {
				if len(out) >= paletteMaxN {
					return out
				}
				if fuzzyMatch(form.Usage+" "+command.Description, query) {
					out = append(out, paletteMatch{label: form.Usage, hint: command.Description, owner: command.Name, widget: -1, run: func(a *App) { a.openCommandForm(command.Name, i) }})
				}
			}
		}
	} else if a.activeState().sess != nil {
		for _, line := range courtroom.CommandReference(a.detectedSoftware()) {
			if len(out) >= paletteMaxN {
				return out
			}
			cmd := paletteCommandForm(line)
			if cmd == "" || !fuzzyMatch(line, query) {
				continue
			}
			out = append(out, paletteMatch{label: cmd, hint: "server command — inserts into OOC", owner: "reference", widget: -1, cmd: cmd})
		}
	}
	return out
}

// togglePalette opens/closes the palette (the Ctrl+Space hotkey).
func (a *App) togglePalette() {
	a.paletteOpen = !a.paletteOpen
	if a.paletteOpen {
		a.paletteQuery = ""
		a.paletteSel = 0
		a.ctx.Focus.Set(paletteInputID) // type immediately, and binds stand down
	} else if a.ctx.Focus.ID() == paletteInputID {
		a.ctx.Focus.Blur()
	}
}

// runPaletteMatch executes a picked row: an action fires (palette closes
// first, so an action that opens a screen isn't covered), a command form
// lands in the OOC input ready to fill in.
func (a *App) runPaletteMatch(m paletteMatch) {
	a.paletteOpen = false
	if a.ctx.Focus.ID() == paletteInputID {
		a.ctx.Focus.Blur()
	}
	if m.widget >= 0 {
		ws := a.extrasWidgets()
		if m.widget < len(ws) {
			ws[m.widget].run()
		}
		return
	}
	if m.run != nil { // a palette-only extra action (Edit Layout / Hide UI pieces)
		m.run(a)
		return
	}
	if m.cmd != "" {
		// Overwriting the OOC draft is recoverable: the field's undo history records the rewrite (fields_history.go).
		a.draftRef().OOC = m.cmd       // both layouts' OOC fields read this
		a.ctx.Focus.Set(oocBoxFieldID) // caret into the default layout's OOC box
	}
}

// drawPalette renders the overlay: a centred search field + the filtered rows.
// ↑/↓ move, Enter runs, Escape and click-outside close.
func (a *App) drawPalette(w, h int32) {
	if !a.paletteOpen {
		return
	}
	c := a.ctx
	layerID := floatID{layer: floatPalette}.widgetID()
	c.Layers.Push(uikit.LayerModal, layerID, sdl.Rect{W: w, H: h})
	defer c.Layers.Pop()
	if c.Layers.EscFor(layerID) {
		a.paletteOpen = false
		if c.Focus.ID() == paletteInputID {
			c.Focus.Blur()
		}
		return
	}
	matches := a.paletteMatches(a.paletteQuery)
	if a.paletteSel >= len(matches) {
		a.paletteSel = len(matches) - 1
	}
	if a.paletteSel < 0 {
		a.paletteSel = 0
	}
	pw := paletteW
	if pw > w-2*pad {
		pw = w - 2*pad
	}
	ph := fieldH + 10 + int32(len(matches))*paletteRowH + 12
	px := (w - pw) / 2
	py := h / 6
	panel := sdl.Rect{X: px, Y: py, W: pw, H: ph}
	c.Draw.Fill(panel, uikit.ColBackground)
	c.Draw.Border(panel, uikit.ColAccent)

	prev := a.paletteQuery
	var submit bool
	a.paletteQuery, submit = c.Fields.TextField(paletteInputID, sdl.Rect{X: px + 6, Y: py + 6, W: pw - 12, H: fieldH}, a.paletteQuery, "type a command… (↑↓ pick · Enter run · Esc close)")
	if a.paletteQuery != prev {
		a.paletteSel = 0 // a new query restarts the selection at the best match
	}
	// Keyboard: ↑/↓ steer even while the field has focus (arrows don't type).
	switch c.Input.Key() {
	case sdl.K_DOWN:
		if a.paletteSel < len(matches)-1 {
			a.paletteSel++
		}
		c.Input.TakeKey()
	case sdl.K_UP:
		if a.paletteSel > 0 {
			a.paletteSel--
		}
		c.Input.TakeKey()
	}
	ry := py + 6 + fieldH + 4
	for i, m := range matches {
		r := sdl.Rect{X: px + 4, Y: ry, W: pw - 8, H: paletteRowH - 2}
		id := uikit.ID("App.drawPalette/r")
		switch {
		case m.widget >= 0:
			id = id.With("widget").At(m.widget)
		case m.cmd != "":
			id = id.With("command").With(m.owner).With(m.cmd).With(m.hint)
		default:
			id = id.With("action").With(m.owner).With(m.label).With(m.hint)
		}
		press := c.Input.Pressable(id, r, uikit.PressOpts{})
		if i == a.paletteSel {
			c.Draw.Fill(r, uikit.ColPanelHi)
			c.Draw.Border(r, uikit.ColAccent)
		} else if press.Hover {
			c.Draw.Fill(r, uikit.ColPanel)
		}
		labW := c.Text.Width(m.label)
		c.Text.LabelClipped(r.X+6, r.Y+3, r.W-12, m.label, uikit.ColText)
		if hintW := r.W - 12 - labW - 14; hintW > 60 {
			c.Text.LabelClipped(r.X+6+labW+14, r.Y+3, hintW, m.hint, uikit.ColTextDim)
		}
		if press.Clicked {
			a.runPaletteMatch(m)
			c.Input.TakeClick()
			return
		}
		ry += paletteRowH
	}
	if len(matches) == 0 {
		c.Text.LabelClipped(px+8, ry+2, pw-16, "no matches — try fewer letters", uikit.ColTextDim)
	}
	if submit && len(matches) > 0 {
		a.runPaletteMatch(matches[a.paletteSel])
		return
	}
	// Empty panel space belongs to the palette too; rows and the field asked first keep their priority.
	c.Input.Pressable(uikit.ID("App.drawPalette/panel"), panel, uikit.PressOpts{})
	// A press outside the panel closes it (and doesn't leak underneath).
	if c.Input.TakePressOutside(panel) {
		a.paletteOpen = false
		c.Layers.Retire(layerID)
		if c.Focus.ID() == paletteInputID {
			c.Focus.Blur()
		}
		c.Input.TakeClick()
	}
}
