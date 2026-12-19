package ui

import (
	"slices"
	"strconv"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// The window with every command of the server, in groups like a dictionary (toolwindow.go). A command opens in place.

const (
	cmdRowH       int32 = 46
	cmdNameW      int32 = 170
	cmdStarW      int32 = 26
	cmdRunW       int32 = 54
	cmdBarLabelW  int32 = 260
	cmdOpenTint         = 5 // percent of the accent behind the open command
	cmdHelpMaxH         = 6 // lines of the description of the open one
	cmdFavourites       = "\nfavourites"
)

// commandLookup is the window's state, per tab.
type commandLookup struct {
	group     string // the title of the one that shows, or cmdFavourites
	search    string
	scroll    int32
	height    int32 // of the content, when it was last drawn
	navScroll int32
	fill      commandFill
	openH     int32 // of the open command, when it was last drawn
	reveal    bool  // scroll to the open command
	news      string
	isGood    bool // what news says worked
}

// openCommandForm shows the window with an empty form of a command.
func (a *App) openCommandForm(name string, form int) {
	look := &a.activeScreen().cmdLookup
	look.fill = commandFill{name: name, form: form}
	look.search, look.news, look.reveal = "", "", true
	if command := a.activeState().sess.FindCommand(name); command != nil {
		look.group = command.Title
	}
	if !a.tools[toolCommands].isShown {
		a.toggleTool(toolCommands)
	}
}

func (a *App) drawCommandLookup(w, h int32) {
	c, look := a.ctx, &a.activeScreen().cmdLookup
	if c.Input.Esc() && !c.Layers.EscGoesToLayer() && c.Dropdowns.Open() == uikit.NoWidget {
		a.leaveCommandLookup()
	}
	a.ward.accent = rgbColor(a.d.Prefs.Load().WardrobeAccentRGB())
	c.Draw.Fill(sdl.Rect{W: w, H: h}, wcPanel)
	if !a.hasCommandList() {
		c.Text.Label(setPad, setPad, "This server does not send its commands.", wcDim)
		return
	}
	search, _ := a.drawToolBanner(sdl.Rect{W: w, H: wardBannerH}, "THE COMMANDS OF", commandSearchID, look.search, "Search all commands")
	if search != look.search {
		look.search, look.scroll = search, 0
	}
	if look.group != cmdFavourites && a.commandGroupIndex(look.group) < 0 {
		look.group = a.activeState().sess.CommandGroups[0].Title
	}
	drawer, form, bar := toolRects(w, h)
	a.drawCommandGroups(drawer)
	a.drawCommandBar(bar)
	a.drawCommandList(form)
}

// leaveCommandLookup is Escape: the label first, then the search, the open command and the window.
func (a *App) leaveCommandLookup() {
	look := &a.activeScreen().cmdLookup
	switch {
	case look.fill.naming:
		look.fill.naming = false
	case look.search != "":
		look.search, look.scroll = "", 0
	case look.fill.name != "":
		look.fill = commandFill{}
	default:
		a.tools[toolCommands].isShown = false
	}
}

func (a *App) commandGroupIndex(title string) int {
	return slices.IndexFunc(a.activeState().sess.CommandGroups, func(g courtroom.CommandGroup) bool { return g.Title == title })
}

// commandGroupLook is what a group is called and looks like.
func (a *App) commandGroupLook(group courtroom.CommandGroup) drawerRow {
	if group.Title == cmdFavourites {
		return drawerRow{title: "Favourites", icon: uikit.IconStar, col: wardrobeColorOf("yellow")}
	}
	look := drawerRow{title: group.Title, icon: commandIcon(group.Icon), col: wardrobeColorOf(a.commandGroupColor(group.Title))}
	if look.title == "" {
		look.title = "Other"
	}
	return look
}

// groupCommands are the commands of a group, or the favourites.
func (a *App) groupCommands(title string) []*courtroom.Command {
	var commands []*courtroom.Command
	favourites := a.d.Prefs.Load().CommandFavourites
	for i := range a.activeState().sess.Commands {
		command := &a.activeState().sess.Commands[i]
		fits := command.Title == title
		if title == cmdFavourites {
			fits = slices.Contains(favourites, command.Name)
		}
		if fits && len(command.Forms) > 0 {
			commands = append(commands, command)
		}
	}
	return commands
}

func (a *App) drawCommandGroups(r sdl.Rect) {
	look := &a.activeScreen().cmdLookup
	a.drawToolDrawer(r, &look.navScroll, func(row func(drawerRow) bool) {
		section := ""
		for _, group := range append([]courtroom.CommandGroup{{Title: cmdFavourites}}, a.activeState().sess.CommandGroups...) {
			b := a.commandGroupLook(group)
			b.count, b.isOpen = len(a.groupCommands(group.Title)), look.group == group.Title && look.search == ""
			if group.Section != section {
				section, b.head = group.Section, strings.ToUpper(group.Section)
			}
			if row(b) {
				look.group, look.search, look.scroll, look.fill, look.news = group.Title, "", 0, commandFill{}, ""
			}
		}
	})
}

// commandPart is a group with the commands of it that show.
type commandPart struct {
	group    courtroom.CommandGroup
	commands []*courtroom.Command
}

func (a *App) commandParts() []commandPart {
	look := &a.activeScreen().cmdLookup
	if search := commandSearch(look.search); search != "" {
		var parts []commandPart
		for _, command := range a.foundCommands(search) {
			i := slices.IndexFunc(parts, func(p commandPart) bool { return p.group.Title == command.Title })
			if i < 0 {
				i, parts = len(parts), append(parts, commandPart{group: command.CommandGroup})
			}
			parts[i].commands = append(parts[i].commands, command)
		}
		return parts
	}
	group := courtroom.CommandGroup{Title: cmdFavourites}
	if i := a.commandGroupIndex(look.group); i >= 0 {
		group = a.activeState().sess.CommandGroups[i]
	}
	return []commandPart{{group, a.groupCommands(group.Title)}}
}

func (a *App) drawCommandList(r sdl.Rect) {
	c, look := a.ctx, &a.activeScreen().cmdLookup
	look.scroll = a.toolScroll(commandWindowID.With("list"), r, look.scroll, look.height)
	clipPrev := c.Draw.PushClip(r)
	defer c.Draw.PopClip(clipPrev)
	x, w := r.X+setPad, min(r.W-2*setPad, setFormMaxW)
	top := r.Y - look.scroll
	y := top
	parts := a.commandParts()
	for _, part := range parts {
		b := a.commandGroupLook(part.group)
		count := strconv.Itoa(len(part.commands)) + " commands"
		if len(part.commands) == 1 {
			count = "1 command"
		}
		a.drawToolHead(sdl.Rect{X: x, Y: y, W: w, H: setHeadH}, b.icon, b.col, b.title, count)
		y += setHeadH
		if len(part.commands) == 0 {
			c.Text.Label(x, y, "The star of a command puts it here.", wcDim)
			y += setPad
			continue
		}
		y = a.drawCommandCard(part.commands, sdl.Rect{X: x, Y: y, W: w}, r) + setCardGap
	}
	if len(parts) == 0 {
		c.Text.Label(x, y+setPad, "No command matches your search.", wcDim)
	}
	look.height = y - top + setGap
}

// drawCommandCard draws the rows of one card from r.Y down and returns where it ends; view is what can be seen.
func (a *App) drawCommandCard(commands []*courtroom.Command, r, view sdl.Rect) int32 {
	c, look := a.ctx, &a.activeScreen().cmdLookup
	open := slices.IndexFunc(commands, func(command *courtroom.Command) bool { return command.Name == look.fill.name })
	openH := max(look.openH, cmdRowH)
	r.H = int32(len(commands)) * cmdRowH
	if open >= 0 {
		r.H += openH - cmdRowH
	}
	c.Draw.RoundRect(r, a.wardRad(wardRadCard), 1, wcCard, wcLine)
	y := r.Y
	for i, command := range commands {
		row := sdl.Rect{X: r.X, Y: y, W: r.W, H: cmdRowH}
		if i == open {
			row.H = openH
			a.drawOpenCommand(command, row)
			a.revealCommand(row, view)
		} else if row.Y+row.H >= view.Y && row.Y <= view.Y+view.H {
			a.drawCommandRow(uikit.ID("App.drawCommandCard/drawCommandRow").At(i), command, row, false)
		}
		if i > 0 && i != open && i-1 != open {
			c.Draw.Fill(sdl.Rect{X: r.X + setCardPad, Y: y, W: r.W - 2*setCardPad, H: 1}, wcLine)
		}
		y += row.H
	}
	return y
}

// revealCommand scrolls to the command that was just opened, once its height is known.
func (a *App) revealCommand(row, view sdl.Rect) {
	look := &a.activeScreen().cmdLookup
	if !look.reveal || row.H != look.openH {
		return
	}
	look.reveal = false
	if row.Y < view.Y || row.Y+row.H > view.Y+view.H {
		look.scroll = max(look.scroll+row.Y-view.Y-setGap, 0)
	}
}

// drawCommandRow draws the line of a command in the dictionary.
func (a *App) drawCommandRow(id uikit.WidgetID, command *courtroom.Command, r sdl.Rect, isOpen bool) {
	c, look := a.ctx, &a.activeScreen().cmdLookup
	right, midY := r.X+r.W-setCardPad, r.Y+cmdRowH/2
	form, isReady := readyForm(command)
	end := sdl.Rect{X: right - cmdRunW, Y: midY - wardSegH/2, W: cmdRunW, H: wardSegH}
	hasRun := isReady && !isOpen
	if hasRun {
		if a.wardButton(id.With("wardButton/Run"), end, "Run", wbGhost) {
			look.fill = commandFill{name: command.Name, form: form}
			look.openH, look.reveal = cmdRowH, true
			a.startCommand()
			return
		}
	} else {
		icon := uikit.IconChevron
		if isOpen {
			icon = uikit.IconMinus
		}
		c.Draw.Icon(icon, sdl.Rect{X: end.X + (end.W-wardCheckIcon)/2, Y: midY - wardCheckIcon/2, W: wardCheckIcon, H: wardCheckIcon}, wcDim)
	}
	star := sdl.Rect{X: end.X - setGap - cmdStarW, Y: midY - cmdStarW/2, W: cmdStarW, H: cmdStarW}
	a.drawCommandStar(command, star)

	click := sdl.Rect{X: r.X, Y: r.Y, W: star.X - r.X, H: cmdRowH}
	x, y, ink := r.X+setCardPad, midY-a.wardLineH()/2, wcText
	if c.Input.Hovering(click) {
		ink = a.ward.accent
	}
	c.Text.LabelClippedFont(c.Fonts.ChromeFace(), x, y, cmdNameW, "/"+command.Name, ink, true)
	if !isOpen {
		c.Text.LabelClipped(x+cmdNameW+setGap, y, star.X-x-cmdNameW-2*setGap, command.Description, wcDim)
	}
	if !c.Input.Pressable(id.With("click"), click, uikit.PressOpts{}).Clicked && (hasRun || !c.Input.Pressable(id.With("end"), end, uikit.PressOpts{}).Clicked) {
		return
	}
	look.news, look.fill = "", commandFill{}
	if !isOpen {
		look.fill.name, look.openH, look.reveal = command.Name, cmdRowH, true
		a.filledCommand(&look.fill)
		a.focusNextArgument(&look.fill)
	}
}

// starCommand adds a command to the favourites, or takes it out.
func (a *App) starCommand(name string, isFavourite bool) {
	a.d.Prefs.Update(func(s *config.Settings) {
		list := slices.DeleteFunc(slices.Clone(s.CommandFavourites), func(f string) bool { return f == name })
		if isFavourite && len(list) < config.CommandFavouritesCap {
			list = append(list, name)
		}
		s.CommandFavourites = list
	})
}

func (a *App) drawCommandStar(command *courtroom.Command, r sdl.Rect) {
	c, ink := a.ctx, wcFaint
	isFavourite := slices.Contains(a.d.Prefs.Load().CommandFavourites, command.Name)
	if isFavourite {
		ink = wcYellow
	}
	if c.Input.Hovering(r) {
		c.Draw.FillRound(r, a.wardRad(wardRadSeg), wcLine)
	}
	c.Draw.Icon(uikit.IconStar, sdl.Rect{X: r.X + (r.W-wardIconPx)/2, Y: r.Y + (r.H-wardIconPx)/2, W: wardIconPx, H: wardIconPx}, ink)
	c.Tips.Tooltip(r, "Favourite, shows in the quick commands too")
	if c.Input.Pressable(uikit.ID("App.drawCommandStar/r"), r, uikit.PressOpts{}).Clicked {
		a.starCommand(command.Name, !isFavourite)
	}
}

// drawOpenCommand draws the open command and notes its height.
func (a *App) drawOpenCommand(command *courtroom.Command, r sdl.Rect) {
	c, look, lh := a.ctx, &a.activeScreen().cmdLookup, a.wardLineH()
	c.Draw.FillRound(r, a.wardRad(wardRadCard), mixColor(wcCard, a.ward.accent, cmdOpenTint))
	c.Draw.FillRound(sdl.Rect{X: r.X, Y: r.Y, W: setDraftRail, H: r.H}, setDraftRail/2, a.ward.accent)
	a.drawCommandRow(uikit.ID("App.drawOpenCommand/drawCommandRow"), command, r, true)
	_, form := a.filledCommand(&look.fill)
	if form == nil {
		return // the click closed it
	}
	x, y, w := r.X+setCardPad, r.Y+cmdRowH-setGap/2, r.W-2*setCardPad
	for _, line := range c.Text.Wrap(command.Description, w, cmdHelpMaxH) {
		c.Text.Label(x, y, line, wcSoft)
		y += setLineH
	}
	if len(command.Aliases) > 0 {
		c.Text.LabelClipped(x, y, w, "Also /"+strings.Join(command.Aliases, ", /"), wcDim)
		y += setLineH
	}
	y += setGap + setGap/2
	height, enter := a.drawCommandFields(&look.fill, command, form, sdl.Rect{X: x, Y: y, W: w}, false)
	y += height
	if enter {
		a.startCommand()
	}
	if look.fill.sent != "" {
		answer := a.commandAnswer(&look.fill, w-2*setCardPad)
		box := sdl.Rect{X: x, Y: y, W: w, H: lh + int32(len(answer))*setLineH + 2*setGap}
		c.Draw.RoundRect(box, a.wardRad(wardRadRow), 1, wcInset, wcLine)
		mark := sdl.Rect{X: box.X + setGap, Y: box.Y + setGap + (lh-setBadgeMark)/2, W: setBadgeMark, H: setBadgeMark}
		c.Draw.Icon(uikit.IconCheck, mark, wcGreen)
		c.Text.LabelClipped(mark.X+mark.W+setGap, box.Y+setGap, box.W-4*setGap, "Sent "+look.fill.sent, wcGreen)
		for i, line := range answer {
			c.Text.LabelClipped(box.X+setGap, box.Y+setGap+lh+int32(i)*setLineH, box.W-2*setGap, line, wcSoft)
		}
		y += box.H + setGap
	}
	look.openH = y + setGap - r.Y
}

// startCommand runs the open command, which stays open with its answer.
func (a *App) startCommand() {
	look := &a.activeScreen().cmdLookup
	if command, form := a.filledCommand(&look.fill); command != nil && a.runCommand(&look.fill, command, form) {
		look.news = ""
	}
}

// drawCommandBar shows the line that will be sent, with the buttons for it.
func (a *App) drawCommandBar(r sdl.Rect) {
	c, look, lh := a.ctx, &a.activeScreen().cmdLookup, a.wardLineH()
	c.Draw.Fill(r, wcDrawer)
	c.Draw.Fill(sdl.Rect{X: r.X, Y: r.Y, W: r.W, H: 1}, wcLine)
	x, midY, right := r.X+setPad, r.Y+r.H/2, r.X+r.W-setPad
	command, form := a.filledCommand(&look.fill)
	if command == nil {
		c.Text.LabelClipped(x, midY-lh/2, right-x, "Open a command to fill it in. Typing / in the OOC box still works as before.", wcDim)
		return
	}
	button := func(label string, kind int) bool { return a.drawButtonBefore(&right, midY, label, kind) }
	if look.fill.naming {
		isAdded, isCancelled := button("Add", wbPrimary), button("Cancel", wbGhost)
		const lead = "Label of the quick command"
		c.Text.Label(x, midY-lh/2, lead, wcSoft)
		x += c.Text.Width(lead) + setGap
		label, enter := a.wardField(commandLabelID, sdl.Rect{X: x, Y: midY - wardFieldH/2, W: min(cmdBarLabelW, right-x), H: wardFieldH}, look.fill.label, "")
		look.fill.label = cutLabel(label)
		if isAdded || enter {
			look.news, look.isGood = a.keepQuick(&look.fill, command, form)
			look.fill.naming = look.news == ""
		} else if isCancelled {
			look.fill.naming = false
		}
		return
	}
	_, missing := form.Line(command.Name, look.fill.typed)
	run := wbPrimary
	if missing != "" {
		run = wbDisabled
	}
	if button("Run", run) {
		a.startCommand()
	}
	if button("Keep as quick command", wbGhost) {
		a.startNaming(&look.fill, command, form)
	}
	if button("Clear", wbGhost) {
		look.fill, look.news = commandFill{name: command.Name, form: look.fill.form}, ""
		a.filledCommand(&look.fill)
		a.focusNextArgument(&look.fill)
	}
	below, ink := look.news, wcGreen
	if !look.isGood {
		ink = wcDangerSoft
	}
	if below == "" && missing != "" {
		below, ink = "Still needed: "+choiceLabel(missing), wcDim
	}
	y := midY - lh/2
	if below != "" {
		c.Text.LabelClipped(x, midY+wardRowGap, right-x, below, ink)
		y = midY - lh + wardRowGap
	}
	c.Text.LabelClipped(x, y, right-x, shownLine(command, form, look.fill.typed), wcText)
}

// drawButtonBefore draws a button that ends at right, and moves right in front of it.
func (a *App) drawButtonBefore(right *int32, midY int32, label string, kind int) bool {
	w := a.wardButtonW(label) + setGap
	b := sdl.Rect{X: *right - w, Y: midY - wardBtnH/2, W: w, H: wardBtnH}
	*right = b.X - setGap
	return a.wardButton(uikit.ID("App.drawButtonBefore/wardButton"), b, label, kind)
}
