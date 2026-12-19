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

// A command that is being filled in, the part that the two windows with commands share: a field per argument, the
// values that fit below the one under way, and what makes a quick command out of it.

const (
	commandLabelMax  = 40 // letters of a quick command's label
	commandAsked     = "?"
	commandAnswerCap = 60 // wrapped lines of the answer
	commandUsedCap   = 5
	commandChips     = 10 // values below a field
	commandStars     = "••••"
	commandColor     = "blue" // of a quick command without one
	commandLeftOut   = "(leave out)"
	commandPickHint  = "(pick one)"

	cmdLabelW   int32 = 150
	cmdChipH    int32 = 26
	cmdChipPad  int32 = 10
	cmdChipGap  int32 = 6
	cmdTextMaxH       = 3 // lines of an argument's description
)

// commandFill is the command that is open in a window.
type commandFill struct {
	name   string // "" for none
	form   int
	typed  []string // by argument
	active int      // the argument whose values show
	picked bool     // its value was clicked, so all the others show too
	height int32    // of the fields in the small window, when they were last drawn

	naming bool // the label of a new quick command is being typed
	label  string

	sent      string // the line that ran, "" before that
	sentAt    uint64 // OOCSeq then
	answer    []string
	answerSeq uint64
	answerW   int32
}

func (a *App) hasCommandList() bool {
	return a.activeState().sess != nil && len(a.activeState().sess.Commands) > 0
}

// filledCommand is the open command and its form, nil when there is none (any more).
func (a *App) filledCommand(fill *commandFill) (*courtroom.Command, *courtroom.CommandForm) {
	if fill.name == "" || a.activeState().sess == nil {
		return nil, nil
	}
	command := a.activeState().sess.FindCommand(fill.name)
	if command == nil || len(command.Forms) == 0 {
		return nil, nil
	}
	fill.form = min(fill.form, len(command.Forms)-1)
	form := &command.Forms[fill.form]
	if len(fill.typed) != len(form.Arguments) {
		typed := make([]string, len(form.Arguments)) // the forms of a command mostly start the same
		copy(typed, fill.typed)
		fill.typed = typed
	}
	fill.active = min(fill.active, max(len(form.Arguments)-1, 0))
	return command, form
}

// focusNextArgument goes to the first argument that is still empty.
func (a *App) focusNextArgument(fill *commandFill) {
	if next := slices.Index(fill.typed, ""); next >= 0 {
		fill.active, fill.picked = next, false
		a.ctx.Focus.Request(commandFieldID(next))
	}
}

// commandWindowID holds the command windows' widgets apart from every other widget.
var (
	commandWindowID = uikit.ID("cmdwin")
	commandSearchID = commandWindowID.With("search")
	commandLabelID  = commandWindowID.With("label")
)

func commandFieldID(argument int) uikit.WidgetID { return commandWindowID.At(argument) }

// commandValues are values for an argument: those that fit what is typed, or all after one was picked.
func (a *App) commandValues(fill *commandFill, form *courtroom.CommandForm, argument int) []courtroom.CommandHint {
	typed := slices.Clone(fill.typed[:argument+1])
	if fill.picked {
		typed[argument] = "" // all values
	}
	values := a.activeState().sess.ArgumentValues(*form, typed)
	return values[:min(len(values), commandChips)]
}

// fixedValues are the values of an argument that can only be picked.
func fixedValues(argument *courtroom.CommandArgument) []string {
	if argument.Separator != "" {
		return nil // a field, with the values to click below it
	}
	switch argument.Type {
	case courtroom.ArgumentChoice:
		return argument.Choices
	case courtroom.ArgumentYesNo:
		return []string{courtroom.SettingYes, courtroom.SettingNo}
	}
	return nil
}

// drawCommandFields draws the fields of the open command from r.Y down, and returns how high they are and whether
// Enter was pressed. In a narrow window the labels stand above the fields.
func (a *App) drawCommandFields(fill *commandFill, command *courtroom.Command, form *courtroom.CommandForm, r sdl.Rect, isNarrow bool) (height int32, enter bool) {
	c, lh, y := a.ctx, a.wardLineH(), r.Y
	if len(command.Forms) > 1 {
		usages := make([]string, len(command.Forms))
		for i := range command.Forms {
			usages[i] = command.Forms[i].Usage
		}
		next := -1
		if w := a.wardPillsW(usages); w <= r.W {
			next = a.wardPills(sdl.Rect{X: r.X, Y: y, W: w, H: wardTrackH}, usages, fill.form)
		} else if picked, changed := a.wardDropdown(commandWindowID.With("form"), sdl.Rect{X: r.X, Y: y, W: r.W, H: wardTrackH}, usages, fill.form); changed {
			next = picked
		}
		y += wardTrackH + setGap
		if next >= 0 && next != fill.form {
			fill.form = next
			a.filledCommand(fill)
			a.focusNextArgument(fill)
			return y - r.Y, false
		}
	}
	for i := range form.Arguments {
		argument := &form.Arguments[i]
		x, w, labelY, ink := r.X, r.W, y, wcDim
		if isNarrow {
			y += lh + wardRowGap
		} else {
			x, w = x+cmdLabelW+setGap, w-cmdLabelW-setGap
			labelY, ink = y+(wardFieldH-lh)/2, wcText
		}
		label := choiceLabel(argument.Name)
		c.Text.LabelClipped(r.X, labelY, cmdLabelW, label, ink)
		if used := c.Text.Width(label) + setGap; argument.Optional && used < cmdLabelW {
			c.Text.LabelClipped(r.X+used, labelY, cmdLabelW-used, "optional", wcFaint)
		}
		enter = a.drawCommandArgument(fill, argument, i, sdl.Rect{X: x, Y: y, W: w, H: wardFieldH}) || enter
		y += wardFieldH
		isFixed := len(fixedValues(argument)) > 0
		if !isNarrow && !isFixed && argument.Description != "" {
			text := strings.ToUpper(argument.Description[:1]) + argument.Description[1:]
			for _, line := range c.Text.Wrap(text, w, cmdTextMaxH) {
				c.Text.Label(x, y+setGap/2, line, wcDim)
				y += setLineH
			}
			y += setGap / 2
		}
		if fill.active == i && !isFixed {
			y += a.drawCommandChips(uikit.ID("App.drawCommandFields/drawCommandChips").At(i), fill, argument, a.commandValues(fill, form, i), sdl.Rect{X: x, Y: y + cmdChipGap, W: w})
		}
		y += setGap + cmdChipGap
	}
	return y - r.Y, enter
}

func (a *App) drawCommandArgument(fill *commandFill, argument *courtroom.CommandArgument, i int, r sdl.Rect) (enter bool) {
	c, id, value := a.ctx, commandFieldID(i), fill.typed[i]
	if fixed := fixedValues(argument); len(fixed) > 0 {
		a.drawCommandChoice(fill, argument, i, fixed, r)
		return false
	}
	next := value
	track := sdl.Rect{X: r.X, Y: r.Y + (r.H-wardTrackH)/2, W: setNumberW, H: wardTrackH}
	switch {
	case argument.Secret && argument.List == "":
		next, enter = a.wardSecretField(id, r, value, argument.Default)
	case argument.Type == courtroom.SettingNumber && argument.Separator == "" && argument.List == "" && len(argument.Choices) == 0:
		edge := wcLine
		if c.Focus.ID() == id {
			edge = a.ward.accent
		}
		limits := &courtroom.Setting{Type: courtroom.SettingNumber, Min: argument.Min, Max: argument.Max}
		next, enter = a.wardNumber(id, track, value, argument.Default, edge, limits)
	default:
		next, enter = a.wardField(id, r, value, argument.Default)
	}
	if next != value {
		fill.typed[i], fill.picked = next, false
	}
	if c.Focus.ID() == id && fill.active != i {
		fill.active, fill.picked = i, false
	}
	return enter
}

// drawCommandChoice draws an argument with fixed values: buttons when they have room, else a list.
func (a *App) drawCommandChoice(fill *commandFill, argument *courtroom.CommandArgument, i int, fixed []string, r sdl.Rect) {
	labels, on := choiceLabels(fixed), slices.Index(fixed, fill.typed[i])
	if w := a.wardPillsW(labels); w <= r.W {
		next := a.wardPills(sdl.Rect{X: r.X, Y: r.Y + (r.H-wardTrackH)/2, W: w, H: wardTrackH}, labels, on)
		if next < 0 {
			return
		}
		fill.typed[i] = fixed[next]
		if next == on {
			fill.typed[i] = ""
		}
		a.focusNextArgument(fill)
		return
	}
	none := commandPickHint
	if argument.Optional {
		none = commandLeftOut
	}
	if next, changed := a.wardDropdown(commandFieldID(i), r, append([]string{none}, labels...), on+1); changed {
		fill.typed[i] = ""
		if next > 0 {
			fill.typed[i] = fixed[next-1]
		}
		a.focusNextArgument(fill)
	}
}

// drawCommandChips draws values that can be clicked and returns the height they take below the field.
func (a *App) drawCommandChips(id uikit.WidgetID, fill *commandFill, argument *courtroom.CommandArgument, values []courtroom.CommandHint, r sdl.Rect) int32 {
	if len(values) == 0 {
		return 0
	}
	c, x, y, active := a.ctx, r.X, r.Y, fill.active
	given, current := argument.Values(fill.typed[active])
	for _, value := range values {
		textW := c.Text.Width(value.Text)
		w := textW + 2*cmdChipPad
		if value.Detail != "" {
			w += c.Text.Width(value.Detail) + setGap
		}
		w = min(w, r.W)
		if x > r.X && x+w > r.X+r.W {
			x, y = r.X, y+cmdChipH+cmdChipGap
		}
		chip := sdl.Rect{X: x, Y: y, W: w, H: cmdChipH}
		x += w + cmdChipGap
		isOn := value.Text == current || slices.Contains(given, value.Text)
		edge, ink := wcLine, wcSoft
		if isOn || c.Input.Hovering(chip) {
			edge, ink = a.ward.accent, wcText
		}
		c.Draw.RoundRect(chip, a.wardRad(wardRadRow), 1, wcInset, edge)
		textY := chip.Y + (chip.H-a.wardLineH())/2
		c.Text.LabelClipped(chip.X+cmdChipPad, textY, chip.W-2*cmdChipPad, value.Text, ink)
		if left := chip.W - 2*cmdChipPad - textW - setGap; value.Detail != "" && left > 0 {
			c.Text.LabelClipped(chip.X+cmdChipPad+textW+setGap, textY, left+1, value.Detail, wcDim)
		}
		if c.Input.Pressable(id.With("chip"), chip, uikit.PressOpts{}).Clicked {
			if argument.Separator != "" {
				fill.toggleValue(argument, value.Text)
				continue // there may be more to pick
			}
			fill.typed[active], fill.picked = value.Text, true
			if isOn && argument.Optional {
				fill.typed[active] = ""
			}
			a.focusNextArgument(fill)
		}
	}
	return y + cmdChipH + cmdChipGap - r.Y
}

// toggleValue adds a value to the active argument, in place of one that is half typed, or takes it out again.
func (fill *commandFill) toggleValue(argument *courtroom.CommandArgument, picked string) {
	values, current := argument.Values(fill.typed[fill.active])
	if current == picked || (fill.picked && current != "") {
		values = append(values, current)
	}
	if at := slices.Index(values, picked); at >= 0 {
		values = slices.Delete(values, at, at+1)
	} else {
		values = append(values, picked)
	}
	fill.typed[fill.active], fill.picked = strings.Join(values, argument.Separator), true
}

// shownLine is the line for reading: secrets have stars, and what is missing stands in brackets.
func shownLine(command *courtroom.Command, form *courtroom.CommandForm, typed []string) string {
	line := "/" + command.Name
	last := lastTyped(typed)
	for i := range form.Arguments {
		argument := &form.Arguments[i]
		value := strings.TrimSpace(typed[i])
		switch {
		case value != "" && argument.Secret:
			line += " " + commandStars
		case value != "":
			line += " " + value
		case argument.Optional && i > last:
			line += " [" + argument.Name + "]"
		default:
			line += " <" + argument.Name + ">"
		}
	}
	return line
}

func lastTyped(typed []string) int {
	last := len(typed) - 1
	for last >= 0 && strings.TrimSpace(typed[last]) == "" {
		last--
	}
	return last
}

// runCommand sends the line of the open command and remembers the command as used.
func (a *App) runCommand(fill *commandFill, command *courtroom.Command, form *courtroom.CommandForm) bool {
	line, missing := form.Line(command.Name, fill.typed)
	if missing != "" {
		return false
	}
	typed := form.Arguments[:lastTyped(fill.typed)+1]
	shown := shownLine(command, &courtroom.CommandForm{Arguments: typed}, fill.typed)
	seq := a.logs().OOCSeq()
	fill.sent, fill.sentAt, fill.answer, fill.answerSeq = shown, seq, nil, seq
	a.commandsUsed = slices.DeleteFunc(a.commandsUsed, func(name string) bool { return name == command.Name })
	a.commandsUsed = slices.Insert(a.commandsUsed, 0, command.Name)
	a.commandsUsed = a.commandsUsed[:min(len(a.commandsUsed), commandUsedCap)]
	a.activeState().sess.SendOOC(a.oocNameOrDefault(), line)
	return true
}

// commandAnswer is what the server said since the command ran, wrapped for a width.
func (a *App) commandAnswer(fill *commandFill, width int32) []string {
	logs := a.logs()
	seq := logs.OOCSeq()
	if fill.answerSeq == seq && fill.answerW == width {
		return fill.answer
	}
	fill.answer, fill.answerSeq, fill.answerW = nil, seq, width
	ooc := logs.OOC()
	first := len(ooc) - int(min(seq-fill.sentAt, uint64(len(ooc))))
	for i := first; i < len(ooc); i++ {
		if !ooc[i].FromServer {
			continue
		}
		for _, line := range strings.Split(strings.TrimPrefix(ooc[i].Text, ooc[i].Speaker+": "), "\n") {
			left := commandAnswerCap - len(fill.answer)
			if left <= 0 {
				return fill.answer
			}
			fill.answer = append(fill.answer, a.ctx.Text.Wrap(line, width, left)...)
		}
	}
	return fill.answer
}

// startNaming asks for the label of a quick command made of what is filled in.
func (a *App) startNaming(fill *commandFill, command *courtroom.Command, form *courtroom.CommandForm) {
	label := choiceLabel(command.Name)
	for i, value := range fill.typed {
		if value = strings.TrimSpace(value); value != "" && !form.Arguments[i].Secret {
			label += " " + value
		}
	}
	fill.naming, fill.label = true, cutLabel(label)
	a.ctx.Focus.Request(commandLabelID)
}

// keepQuick makes the quick command and says how that went, "" when the label is missing.
func (a *App) keepQuick(fill *commandFill, command *courtroom.Command, form *courtroom.CommandForm) (news string, ok bool) {
	label := strings.TrimSpace(fill.label)
	if label == "" {
		return "", false
	}
	macros := a.d.Prefs.Load().Macros()
	if len(macros) >= config.MacroCap {
		return "There are " + strconv.Itoa(config.MacroCap) + " already, remove one first", false
	}
	line, asks := quickLine(command, form, fill.typed)
	a.d.Prefs.SetMacros(append(macros, config.MacroSpec{
		Name: label, Lines: []string{line}, Asks: asks, Icon: command.Icon, Color: a.commandGroupColor(command.Title),
	}))
	fill.naming = false
	return "Added “" + label + "”", true
}

// quickLine is the line of a quick command; a needed argument that is empty becomes a "?", and then it asks first.
func quickLine(command *courtroom.Command, form *courtroom.CommandForm, typed []string) (line string, asks bool) {
	last := lastTyped(typed)
	line = "/" + command.Name
	for i := range form.Arguments {
		value := strings.TrimSpace(typed[i])
		if value == "" {
			if form.Arguments[i].Optional && i > last {
				break
			}
			value, asks = commandAsked, true
		}
		line += " " + value
	}
	return line, asks
}

// openLine fills a command in from the line of a quick command.
func (a *App) openLine(fill *commandFill, line string) bool {
	if a.activeState().sess == nil {
		return false
	}
	command, form, typed := a.activeState().sess.ReadLine(line)
	if command == nil {
		return false
	}
	for i := range typed {
		if typed[i] == commandAsked {
			typed[i] = ""
		}
	}
	*fill = commandFill{name: command.Name, form: form, typed: typed}
	a.focusNextArgument(fill)
	return true
}

// cutLabel keeps a label short while it is typed.
func cutLabel(label string) string {
	runes := []rune(label)
	return string(runes[:min(len(runes), commandLabelMax)])
}

// commandGroupColors go around the sections, so each has its own.
var commandGroupColors = [...]string{"blue", "green", "red", "purple", "orange", "pink"}

// commandGroupColor is the color name of a group: that of its section.
func (a *App) commandGroupColor(title string) string {
	var sections []string
	for _, group := range a.activeState().sess.CommandGroups {
		at := slices.Index(sections, group.Section)
		if at < 0 {
			at, sections = len(sections), append(sections, group.Section)
		}
		if group.Title == title {
			return commandGroupColors[at%len(commandGroupColors)]
		}
	}
	return commandColor
}

func commandIcon(name string) uikit.Icon {
	if icon, ok := settingIcons[name]; ok {
		return icon
	}
	return uikit.IconGrid
}

// matchCommand says how well a command fits a search, 0 best, -1 not at all.
func matchCommand(command *courtroom.Command, search string) int {
	starts := func(name string) bool { return strings.HasPrefix(name, search) }
	has := func(name string) bool { return strings.Contains(name, search) }
	for rank, fits := range [...]bool{
		command.Name == search || slices.Contains(command.Aliases, search),
		starts(command.Name),
		slices.ContainsFunc(command.Aliases, starts),
		has(command.Name) || slices.ContainsFunc(command.Aliases, has),
		has(strings.ToLower(command.Description)),
	} {
		if fits {
			return rank
		}
	}
	return -1
}

// foundCommands are the commands that fit a search, the best first.
func (a *App) foundCommands(search string) []*courtroom.Command {
	var found []*courtroom.Command
	for i := range a.activeState().sess.Commands {
		if command := &a.activeState().sess.Commands[i]; len(command.Forms) > 0 && matchCommand(command, search) >= 0 {
			found = append(found, command)
		}
	}
	slices.SortStableFunc(found, func(x, y *courtroom.Command) int { return matchCommand(x, search) - matchCommand(y, search) })
	return found
}

func commandSearch(typed string) string {
	return strings.ToLower(strings.TrimPrefix(strings.TrimSpace(typed), "/"))
}

// readyForm is the form of a command that runs without being filled in.
func readyForm(command *courtroom.Command) (form int, ok bool) {
	form = slices.IndexFunc(command.Forms, func(f courtroom.CommandForm) bool {
		_, missing := f.Line("", nil)
		return missing == ""
	})
	return max(form, 0), form >= 0
}
