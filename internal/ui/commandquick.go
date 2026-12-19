package ui

import (
	"slices"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// The small window for the commands one uses all the time (toolwindow.go): the macros as buttons, the starred commands
// and the last used ones, and a search through all of them.

const (
	quickPad      int32 = 10
	quickSearchH  int32 = 34
	quickTileH    int32 = 38
	quickTileGap  int32 = 6
	quickFootH    int32 = 46
	quickHeadH    int32 = 28
	quickTileTint       = 13 // percent of a button's color
	quickTileEdge       = 34
	quickTileOver       = 24
	quickFoundCap       = 12 // commands that a search shows
	quickHint           = "Esc goes back"
)

// commandQuick is the window's state, per tab.
type commandQuick struct {
	search  string
	marked  int  // the row that Enter takes
	reveal  bool // scroll to it
	scroll  int32
	height  int32 // of the content, when it was last drawn
	fill    commandFill
	editing bool
	labels  []string // while editing, by macro
	// isPicking shows all commands to make a button of one; a click then runs nothing.
	isPicking bool
	foot      string // "" for the hint
	isGood    bool   // what foot says worked
	isSent    bool   // foot says that something was sent, and the answer follows it
	sentAt    uint64 // OOCSeq then
}

// quickRow is something the window lists: a macro, or a command.
type quickRow struct {
	macro   int
	command *courtroom.Command
}

// quickPart is a heading with the rows below it. The first part always has the macros.
type quickPart struct {
	head string
	rows []quickRow
}

func (a *App) sayQuick(foot string, isGood bool) {
	quick := &a.activeScreen().cmdQuick
	quick.foot, quick.isGood, quick.isSent = foot, isGood, false
}

func (a *App) sentQuick(what string, at uint64) {
	a.sayQuick("Sent "+what, true)
	a.activeScreen().cmdQuick.isSent, a.activeScreen().cmdQuick.sentAt = true, at
}

// backToQuickList closes the open command and shows everything again.
func (a *App) backToQuickList() {
	quick := &a.activeScreen().cmdQuick
	quick.fill, quick.search, quick.marked, quick.scroll, quick.isPicking = commandFill{}, "", 0, 0, false
	a.ctx.Focus.Request(commandSearchID)
}

func (a *App) quickParts(macros []config.MacroSpec) []quickPart {
	search := commandSearch(a.activeScreen().cmdQuick.search)
	parts := []quickPart{{head: "QUICK COMMANDS"}}
	if a.activeScreen().cmdQuick.isPicking {
		macros = nil
	}
	for i := range macros {
		if strings.Contains(strings.ToLower(macros[i].Name+" "+strings.Join(macros[i].Lines, " ")), search) {
			parts[0].rows = append(parts[0].rows, quickRow{macro: i})
		}
	}
	if !a.hasCommandList() {
		return parts
	}
	add := func(head string, commands []*courtroom.Command) {
		part := quickPart{head: head}
		for _, command := range commands {
			part.rows = append(part.rows, quickRow{command: command})
		}
		if len(part.rows) > 0 {
			parts = append(parts, part)
		}
	}
	if a.activeScreen().cmdQuick.isPicking {
		add("PICK A COMMAND", a.foundCommands(search))
		return parts
	}
	if search != "" {
		found := a.foundCommands(search)
		add("COMMANDS", found[:min(len(found), quickFoundCap)])
		return parts
	}
	favourites := a.groupCommands(cmdFavourites)
	add("FAVOURITES", favourites)
	var used []*courtroom.Command
	for _, name := range a.commandsUsed {
		if command := a.activeState().sess.FindCommand(name); command != nil && !slices.Contains(favourites, command) {
			used = append(used, command)
		}
	}
	add("LAST USED", used)
	return parts
}

func (a *App) drawQuickCommands(w, h int32) {
	c, quick := a.ctx, &a.activeScreen().cmdQuick
	if c.Input.Esc() && !c.Layers.EscGoesToLayer() && c.Dropdowns.Open() == uikit.NoWidget {
		a.leaveQuickCommands()
	}
	a.ward.accent = rgbColor(a.d.Prefs.Load().WardrobeAccentRGB())
	c.Draw.Fill(sdl.Rect{W: w, H: h}, wcPanel)
	if a.activeState().sess == nil {
		c.Text.Label(quickPad, quickPad, "Join a server first.", wcDim)
		return
	}
	box := sdl.Rect{X: quickPad, Y: quickPad, W: w - 2*quickPad, H: quickSearchH}
	search, enter := a.drawToolSearch(box, commandSearchID, quick.search, "Find a command")
	if search != quick.search {
		quick.search, quick.marked, quick.scroll, quick.fill = search, 0, 0, commandFill{}
	}
	macros := a.d.Prefs.Load().Macros()
	parts := a.quickParts(macros)
	var rows []quickRow
	for _, part := range parts {
		rows = append(rows, part.rows...)
	}
	a.moveQuickMark(len(rows))
	if enter && !quick.editing && quick.marked < len(rows) {
		a.takeQuickRow(macros, rows[quick.marked])
	}
	top := box.Y + box.H + quickPad
	c.Draw.Fill(sdl.Rect{Y: top, W: w, H: 1}, wcLine)
	a.drawQuickFoot(sdl.Rect{Y: h - quickFootH, W: w, H: quickFootH})
	a.drawQuickList(sdl.Rect{Y: top + 1, W: w, H: h - quickFootH - top - 1}, macros, parts)
}

// leaveQuickCommands is Escape: the label first, then the open command, the search and the window.
func (a *App) leaveQuickCommands() {
	quick := &a.activeScreen().cmdQuick
	switch {
	case quick.fill.naming:
		quick.fill.naming = false
	case quick.editing:
		a.finishQuickEdit()
	case quick.fill.name != "" || quick.search != "" || quick.isPicking:
		a.backToQuickList()
		a.sayQuick("", false)
	default:
		a.tools[toolQuick].isShown = false
	}
}

func (a *App) moveQuickMark(count int) {
	c, quick := a.ctx, &a.activeScreen().cmdQuick
	quick.marked = max(min(quick.marked, count-1), 0)
	if c.Focus.ID() != commandSearchID {
		return
	}
	switch c.Input.Key() {
	case sdl.K_DOWN:
		quick.marked = min(quick.marked+1, max(count-1, 0))
	case sdl.K_UP:
		quick.marked = max(quick.marked-1, 0)
	default:
		return
	}
	c.Input.TakeKey()
	quick.reveal = true
}

// takeQuickRow runs what can run, and opens what has to be filled in first.
func (a *App) takeQuickRow(macros []config.MacroSpec, row quickRow) {
	if row.command == nil {
		a.runQuick(macros, row.macro)
		return
	}
	quick := &a.activeScreen().cmdQuick
	quick.fill = commandFill{name: row.command.Name}
	a.sayQuick("", false)
	_, form := a.filledCommand(&quick.fill)
	if form != nil && len(row.command.Forms) == 1 && len(form.Arguments) == 0 {
		if quick.isPicking {
			a.startNaming(&quick.fill, row.command, form)
		} else {
			a.runQuickFill()
		}
		return
	}
	a.focusNextArgument(&quick.fill)
}

// runQuick runs a macro, or opens its command when it asks for something first.
func (a *App) runQuick(macros []config.MacroSpec, macro int) {
	quick, m := &a.activeScreen().cmdQuick, macros[macro]
	if !m.Asks || len(m.Lines) != 1 {
		at := a.logs().OOCSeq()
		a.runMacro(m)
		a.sentQuick(m.Name, at)
		return
	}
	if !a.openLine(&quick.fill, m.Lines[0]) {
		name, _, _ := strings.Cut(m.Lines[0], " ")
		a.sayQuick("This server has no "+name, false)
		return
	}
	a.sayQuick("", false)
	// The search brings the command into the list, below the buttons that fit too.
	quick.search, quick.marked, quick.reveal = quick.fill.name, 0, true
	for _, part := range a.quickParts(macros) {
		at := slices.IndexFunc(part.rows, func(row quickRow) bool { return row.command != nil && row.command.Name == quick.fill.name })
		if at >= 0 {
			quick.marked += at
			return
		}
		quick.marked += len(part.rows)
	}
}

// runQuickFill runs the open command and goes back to the list.
func (a *App) runQuickFill() {
	quick := &a.activeScreen().cmdQuick
	command, form := a.filledCommand(&quick.fill)
	if command == nil || !a.runCommand(&quick.fill, command, form) {
		return
	}
	a.sentQuick(quick.fill.sent, quick.fill.sentAt)
	a.backToQuickList()
}

func (a *App) startQuickEdit() {
	quick := &a.activeScreen().cmdQuick
	quick.editing, quick.labels = true, nil
	for _, macro := range a.d.Prefs.Load().UserMacros {
		quick.labels = append(quick.labels, macro.Name)
	}
	a.sayQuick("Type a new label, the cross removes", false)
}

// finishQuickEdit keeps the new labels; an empty one stays as it was.
func (a *App) finishQuickEdit() {
	quick := &a.activeScreen().cmdQuick
	macros := a.d.Prefs.Load().Macros()
	if quick.editing && len(quick.labels) == len(macros) {
		for i, label := range quick.labels {
			if label = strings.TrimSpace(label); label != "" {
				macros[i].Name = label
			}
		}
		a.d.Prefs.SetMacros(macros)
	}
	quick.editing, quick.labels = false, nil
	a.sayQuick("", false)
}

func (a *App) removeQuick(macro int) {
	a.finishQuickEdit()
	if macros := a.d.Prefs.Load().Macros(); macro < len(macros) {
		a.d.Prefs.SetMacros(slices.Delete(macros, macro, macro+1))
	}
	a.startQuickEdit()
}

func (a *App) drawQuickList(r sdl.Rect, macros []config.MacroSpec, parts []quickPart) {
	c, quick := a.ctx, &a.activeScreen().cmdQuick
	quick.scroll = a.toolScroll(commandWindowID.With("quick"), r, quick.scroll, quick.height)
	clipPrev := c.Draw.PushClip(r)
	defer c.Draw.PopClip(clipPrev)
	x, w := r.X+setGap, r.W-setGap-uikit.ScrollBarW-wardOutline
	top := r.Y - quick.scroll
	y, at := top+wardOutline, 0
	for i, part := range parts {
		isMacros := i == 0
		if isMacros && len(part.rows) == 0 && (quick.search != "" || quick.isPicking) {
			continue
		}
		c.Text.Label(x+setGap/2, y+setGap, part.head, wcDim)
		if isMacros {
			a.drawQuickActions(sdl.Rect{X: x, Y: y, W: w, H: quickHeadH})
		}
		y += quickHeadH
		if isMacros {
			y = a.drawQuickTiles(macros, part.rows, sdl.Rect{X: x, Y: y, W: w}, r)
			at += len(part.rows)
			continue
		}
		for _, row := range part.rows {
			b := sdl.Rect{X: x, Y: y, W: w, H: wardRowH}
			isInView := y < r.Y+r.H && y+b.H > r.Y
			if !isInView && at != quick.marked && row.command.Name != quick.fill.name {
				y += b.H + wardRowGap
				at++
				continue
			}
			b.H += a.drawQuickCommand(uikit.ID("App.drawQuickList/drawQuickCommand").At(i), row, b, at == quick.marked)
			if at == quick.marked {
				a.revealQuick(b, r)
			}
			y += b.H + wardRowGap
			at++
		}
	}
	if at == 0 && quick.search != "" {
		c.Text.Label(x+setGap/2, y+setGap, "Nothing matches your search.", wcDim)
	}
	quick.height = y - top + setGap
}

// revealQuick scrolls to the marked row after the keyboard moved the mark.
func (a *App) revealQuick(row, view sdl.Rect) {
	quick := &a.activeScreen().cmdQuick
	if !quick.reveal {
		return
	}
	quick.reveal = false
	if row.Y < view.Y {
		quick.scroll += row.Y - view.Y
	} else if below := row.Y + row.H - view.Y - view.H; below > 0 {
		quick.scroll += min(below, row.Y-view.Y)
	}
}

// drawQuickActions draws what can be done with all the buttons, at the right of the heading.
func (a *App) drawQuickActions(r sdl.Rect) {
	quick, right := &a.activeScreen().cmdQuick, r.X+r.W
	if quick.editing {
		if a.drawQuickAction(uikit.ID("App.drawQuickActions/drawQuickAction/Done"), &right, r, "Done", "Keep the labels") {
			a.finishQuickEdit()
		}
		return
	}
	if a.drawQuickAction(uikit.ID("App.drawQuickActions/drawQuickAction/Edit"), &right, r, "Edit", "Change labels and remove buttons") {
		a.startQuickEdit()
	}
	if a.drawQuickAction(uikit.ID("App.drawQuickActions/drawQuickAction/Export"), &right, r, "Export", "Copy your quick commands as text, without the ones that log in") {
		a.exportQuick()
	}
	if a.drawQuickAction(uikit.ID("App.drawQuickActions/drawQuickAction/Import"), &right, r, "Import", "Add quick commands from copied text") {
		a.importQuick()
	}
}

// drawQuickAction draws a word to click that ends at right, and moves right in front of it.
func (a *App) drawQuickAction(id uikit.WidgetID, right *int32, r sdl.Rect, label, hint string) bool {
	c := a.ctx
	w := c.Text.Width(label) + setGap
	b, ink := sdl.Rect{X: *right - w, Y: r.Y, W: w, H: r.H}, wcDim
	*right = b.X
	if c.Input.Hovering(b) {
		ink = wcText
	}
	c.Text.Label(b.X+setGap/2, r.Y+setGap, label, ink)
	c.Tips.Tooltip(b, hint)
	return c.Input.Pressable(id.With("b"), b, uikit.PressOpts{}).Clicked
}

// drawQuickTiles draws the buttons in two columns and returns where they end.
func (a *App) drawQuickTiles(macros []config.MacroSpec, rows []quickRow, r, view sdl.Rect) int32 {
	quick := &a.activeScreen().cmdQuick
	w, count := (r.W-quickTileGap)/2, 0
	next := func() sdl.Rect {
		tile := sdl.Rect{X: r.X + int32(count%2)*(w+quickTileGap), Y: r.Y + int32(count/2)*(quickTileH+quickTileGap), W: w, H: quickTileH}
		count++
		return tile
	}
	for i, row := range rows {
		tile := next()
		if quick.editing {
			a.drawQuickTileEdit(uikit.ID("App.drawQuickTiles/drawQuickTileEdit").At(i), &macros[row.macro], row.macro, tile)
			continue
		}
		if a.drawQuickTile(uikit.ID("App.drawQuickTiles/drawQuickTile").At(i), &macros[row.macro], tile, i == quick.marked) {
			a.runQuick(macros, row.macro)
		}
		if i == quick.marked {
			a.revealQuick(tile, view)
		}
	}
	if quick.search == "" {
		a.drawQuickNew(next())
	}
	return r.Y + int32((count+1)/2)*(quickTileH+quickTileGap)
}

func (a *App) drawQuickIcon(icon uikit.Icon, r sdl.Rect, col sdl.Color) {
	a.ctx.Draw.Icon(icon, sdl.Rect{X: r.X + quickPad, Y: r.Y + (r.H-wardIconPx)/2, W: wardIconPx, H: wardIconPx}, col)
}

func quickLook(macro *config.MacroSpec) (icon uikit.Icon, col sdl.Color) {
	name := macro.Color
	if name == "" {
		name = commandColor
	}
	if macro.Icon == "" {
		return uikit.IconChat, wardrobeColorOf(name)
	}
	return commandIcon(macro.Icon), wardrobeColorOf(name)
}

func (a *App) drawQuickTile(id uikit.WidgetID, macro *config.MacroSpec, r sdl.Rect, isMarked bool) bool {
	c := a.ctx
	icon, col := quickLook(macro)
	tint, edge := quickTileTint, mixColor(wcCard, col, quickTileEdge)
	if c.Input.Hovering(r) {
		tint = quickTileOver
	}
	if isMarked {
		edge = col
	}
	c.Draw.RoundRect(r, a.wardRad(wardRadRow), 1, mixColor(wcCard, col, tint), edge)
	a.drawQuickIcon(icon, r, col)
	label := macro.Name
	if macro.Asks {
		label += " …"
	}
	x := r.X + quickPad + wardIconPx + setGap
	c.Text.LabelClipped(x, r.Y+(r.H-a.wardLineH())/2, r.X+r.W-x-setGap/2, label, wcText)
	if c.Input.Hovering(r) && !a.isPrivateMacro(macro) {
		label += ": " + strings.Join(macro.Lines, "  ")
	}
	c.Tips.Tooltip(r, label)
	return c.Input.Pressable(id.With("r"), r, uikit.PressOpts{}).Clicked
}

// drawQuickTileEdit draws a button whose label can be typed, with a cross that removes it.
func (a *App) drawQuickTileEdit(id uikit.WidgetID, macro *config.MacroSpec, i int, r sdl.Rect) {
	c, quick := a.ctx, &a.activeScreen().cmdQuick
	if i >= len(quick.labels) {
		return
	}
	icon, col := quickLook(macro)
	tileID := commandWindowID.With("tile").At(i)
	edge := mixColor(wcCard, col, wardSelectedEdge)
	if c.Focus.ID() == tileID {
		edge = a.ward.accent
	}
	c.Draw.RoundRect(r, a.wardRad(wardRadRow), 1, wcInset, edge)
	a.drawQuickIcon(icon, r, col)
	cross := sdl.Rect{X: r.X + r.W - cmdStarW, Y: r.Y, W: cmdStarW, H: r.H}
	x := r.X + quickPad + wardIconPx + setGap/2
	label, enter := c.Fields.TextFieldBare(tileID, sdl.Rect{X: x, Y: r.Y + (r.H-fieldH)/2, W: cross.X - x, H: fieldH}, quick.labels[i], "")
	quick.labels[i] = cutLabel(label)
	ink := wcDangerSoft
	if c.Input.Hovering(cross) {
		ink = wcDanger
	}
	c.Draw.Icon(uikit.IconCross, sdl.Rect{X: cross.X + (cross.W-setBadgeMark)/2, Y: cross.Y + (cross.H-setBadgeMark)/2, W: setBadgeMark, H: setBadgeMark}, ink)
	c.Tips.Tooltip(cross, "Remove")
	if c.Input.Pressable(tileID.With("cross"), cross, uikit.PressOpts{}).Clicked {
		a.removeQuick(i)
	} else if enter {
		a.finishQuickEdit()
	}
}

func (a *App) drawQuickNew(r sdl.Rect) {
	c, fill := a.ctx, wcPanel
	if c.Input.Hovering(r) {
		fill = wcHover
	}
	c.Draw.RoundRect(r, a.wardRad(wardRadRow), 1, fill, uikit.ColLineHi)
	a.drawQuickIcon(uikit.IconPlus, r, wcDim)
	c.Text.Label(r.X+quickPad+wardIconPx+setGap, r.Y+(r.H-a.wardLineH())/2, "New", wcDim)
	if !c.Input.Pressable(uikit.ID("App.drawQuickNew/r"), r, uikit.PressOpts{}).Clicked {
		return
	}
	a.finishQuickEdit()
	a.backToQuickList()
	if a.hasCommandList() {
		a.activeScreen().cmdQuick.isPicking = true
		a.sayQuick("Nothing runs while you pick", false)
	} else {
		a.sayQuick("Add it in Settings, under Macros", false)
	}
}

// drawQuickCommand draws a command, with its fields below when it is open, and returns how high those are.
func (a *App) drawQuickCommand(id uikit.WidgetID, row quickRow, r sdl.Rect, isMarked bool) int32 {
	c, quick, command := a.ctx, &a.activeScreen().cmdQuick, row.command
	isOpen, whole := command.Name == quick.fill.name, r
	if isOpen {
		whole.H += quick.fill.height
	}
	switch {
	case isMarked || isOpen:
		c.Draw.RoundRect(whole, a.wardRad(wardRadRow), 1, mixColor(wcPanel, a.ward.accent, wardSelectedTint), mixColor(wcPanel, a.ward.accent, wardSelectedEdge))
	case c.Input.Hovering(r):
		c.Draw.FillRound(r, a.wardRad(wardRadRow), wcHover)
	}
	name, x, y := "/"+command.Name, r.X+quickPad, r.Y+(r.H-a.wardLineH())/2
	nameW, _ := c.Text.FontWidth(c.Fonts.ChromeFace(), name, true)
	c.Text.LabelClippedFont(c.Fonts.ChromeFace(), x, y, r.W-2*quickPad, name, wcText, true)
	x += nameW + setGap
	c.Text.LabelClipped(x, y, r.X+r.W-quickPad-x, command.Description, wcDim)
	c.Tips.Tooltip(r, command.Description)
	if c.Input.Pressable(id.With("r"), r, uikit.PressOpts{}).Clicked {
		if isOpen {
			quick.fill = commandFill{}
		} else {
			a.takeQuickRow(nil, row)
		}
		return whole.H - r.H
	}
	_, form := a.filledCommand(&quick.fill)
	if !isOpen || form == nil {
		return 0
	}
	inside := sdl.Rect{X: r.X + quickPad, Y: r.Y + r.H, W: r.W - 2*quickPad}
	fieldsH, enter := a.drawCommandFields(&quick.fill, command, form, inside, true)
	inside.Y += fieldsH
	fieldsH += a.drawQuickButtons(command, form, inside, enter) + quickPad
	quick.fill.height = fieldsH
	return whole.H - r.H
}

// drawQuickButtons draws what is below the fields of the open command, and returns its height.
func (a *App) drawQuickButtons(command *courtroom.Command, form *courtroom.CommandForm, r sdl.Rect, enter bool) int32 {
	c, fill, right := a.ctx, &a.activeScreen().cmdQuick.fill, r.X+r.W
	if fill.naming {
		height := a.wardLineH() + wardRowGap
		c.Text.Label(r.X, r.Y, "Label of the quick command", wcDim)
		label, added := a.wardField(commandLabelID, sdl.Rect{X: r.X, Y: r.Y + height, W: r.W, H: wardFieldH}, fill.label, "")
		fill.label = cutLabel(label)
		height += wardFieldH + setGap
		midY := r.Y + height + wardBtnH/2
		if a.drawButtonBefore(&right, midY, "Add", wbPrimary) || added {
			news, ok := a.keepQuick(fill, command, form)
			if news != "" {
				a.sayQuick(news, ok)
			}
			if ok {
				a.backToQuickList()
			}
		}
		if a.drawButtonBefore(&right, midY, "Cancel", wbGhost) {
			fill.naming = false
		}
		return height + wardBtnH
	}
	kind, midY := wbPrimary, r.Y+wardBtnH/2
	if a.activeScreen().cmdQuick.isPicking {
		if a.drawButtonBefore(&right, midY, "Keep as quick command", wbPrimary) || enter {
			a.startNaming(fill, command, form)
		}
		return wardBtnH
	}
	if _, missing := form.Line(command.Name, fill.typed); missing != "" {
		kind = wbDisabled
	}
	if a.drawButtonBefore(&right, midY, "Run", kind) || enter {
		a.runQuickFill()
	} else if a.drawButtonBefore(&right, midY, "Keep as quick command", wbGhost) {
		a.startNaming(fill, command, form)
	}
	return wardBtnH
}

// drawQuickFoot says what happened last: that a line went out, and then what the server answered.
func (a *App) drawQuickFoot(r sdl.Rect) {
	c, quick := a.ctx, &a.activeScreen().cmdQuick
	c.Draw.Fill(r, wcDrawer)
	c.Draw.Fill(sdl.Rect{X: r.X, Y: r.Y, W: r.W, H: 1}, wcLine)
	x, midY, right := r.X+quickPad+setGap/2, r.Y+r.H/2, r.X+r.W-quickPad
	if a.hasCommandList() && a.drawButtonBefore(&right, midY, "All commands", wbGhost) && !a.tools[toolCommands].isShown {
		a.toggleTool(toolCommands)
	}
	text, ink := quick.foot, wcDim
	if text == "" {
		text = quickHint
	} else if quick.isGood {
		ink = wcGreen
	}
	if quick.isSent {
		if answer := a.serverLineSince(quick.sentAt, ""); answer != "" {
			text, ink = answer, wcSoft
		}
	}
	at := sdl.Rect{X: x, Y: midY - a.wardLineH()/2, W: right - x, H: a.wardLineH()}
	c.Text.LabelClipped(at.X, at.Y, at.W, text, ink)
	c.Tips.Tooltip(at, text)
}
