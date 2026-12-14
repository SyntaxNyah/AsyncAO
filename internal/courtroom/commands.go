package courtroom

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
)

// Slash commands as packets (Akashi's command_packets feature): CMD runs one, CML lists those we may use.

const (
	headerCommand     = "CMD"
	headerCommandList = "CML"
	commandPrefix     = "/"
	// commandCap bounds the command list (hard rule 4).
	commandCap = 1024
	// commandHintCap bounds the values offered for one argument; typing narrows a longer list down.
	commandHintCap = 512
)

// Argument types the hints know; a server may send others, which then show only their description.
const (
	ArgumentChoice = "choice"
	ArgumentYesNo  = "yes_no"
	ArgumentPerson = "person" // a player ID, an IPID and so on
)

// Lists of values that the server only names, because we have them ourselves. "person" is one too.
const (
	listCharacter    = "character"
	listCommand      = "command"
	listSong         = "song"
	listSettingPage  = "setting_page"
	listSetting      = "setting"       // of the page typed before it
	listSettingValue = "setting_value" // of the setting typed before it
)

// Command is one CML entry. A command can have several forms, and only those we may use are listed.
type Command struct {
	Name        string        `json:"name"`
	Aliases     []string      `json:"aliases"`
	Description string        `json:"description"`
	Forms       []CommandForm `json:"forms"`
	CommandGroup
}

// CommandGroup is where a command belongs when they all show. Icon names its picture, and Section is the heading above
// some groups. All are empty when the server sends no groups.
type CommandGroup struct {
	Title   string `json:"group"`
	Icon    string `json:"icon"`
	Section string `json:"section"`
}

type CommandForm struct {
	Usage       string            `json:"usage"`
	Description string            `json:"description"`
	Arguments   []CommandArgument `json:"arguments"`
}

type CommandArgument struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
	Optional    bool   `json:"optional"`
	Rest        bool   `json:"rest"` // takes the rest of the line
	Secret      bool   `json:"secret"`
	// Separator stands between the values of an argument that takes several, "" for one that takes a single value.
	Separator string `json:"separator"`
	Default   string `json:"default"`
	// Choices are all values there are for ArgumentChoice, and suggestions for other types. Meanings runs parallel to
	// it and may be shorter.
	Min      *float64 `json:"min"`
	Max      *float64 `json:"max"`
	Choices  []string `json:"choices"`
	Meanings []string `json:"meanings"`
	List     string   `json:"list"`
}

// parseCommands reads a CML, one JSON object per field; an unreadable entry is left out. The groups come in the order
// of the server, the commands by name.
func parseCommands(fields []string) (commands []Command, groups []CommandGroup) {
	commands = make([]Command, 0, min(len(fields), commandCap))
	for _, field := range fields {
		if len(commands) == commandCap {
			break
		}
		var command Command
		if json.Unmarshal([]byte(protocol.SanitizeText(field)), &command) == nil && command.Name != "" {
			commands = append(commands, command)
			if !slices.ContainsFunc(groups, func(g CommandGroup) bool { return g.Title == command.Title }) {
				groups = append(groups, command.CommandGroup)
			}
		}
	}
	slices.SortFunc(commands, func(a, b Command) int { return strings.Compare(a.Name, b.Name) })
	return commands, groups
}

// commandPacket builds CMD#<name>#<command>#<argument>… from a typed line; ok is false for a line that is no command.
// Empty parts stay, because the server puts the line together again when it is a password that starts with a slash.
func commandPacket(name, line string) (p protocol.Packet, ok bool) {
	typed, ok := strings.CutPrefix(line, commandPrefix)
	if !ok || typed == "" || strings.HasPrefix(typed, " ") {
		return protocol.Packet{}, false
	}
	return protocol.NewPacket(headerCommand, append([]string{name}, strings.Split(typed, " ")...)...), true
}

// CommandHint is one row of help for the line being typed.
type CommandHint struct {
	// Line is the whole line after taking this hint, "" for a row that only explains.
	Line string
	// Text is what to type; Detail explains it.
	Text   string
	Detail string
}

// CommandHints answers what can follow in line: commands while the name is typed, then the values of the argument under
// way and, after them, how the command is used. A line that is no known command has none.
func (s *Session) CommandHints(line string) []CommandHint {
	typed, ok := strings.CutPrefix(line, commandPrefix)
	if !ok || len(s.Commands) == 0 {
		return nil
	}
	name, rest, hasArguments := strings.Cut(typed, " ")
	name = strings.ToLower(name)
	if !hasArguments {
		return s.nameHints(name)
	}
	command := s.FindCommand(name)
	if command == nil {
		return nil
	}
	// Only the forms that the typed words still fit; with none left, all of them explain what would.
	forms := make([]CommandForm, 0, len(command.Forms))
	for _, form := range command.Forms {
		if form.fits(form.split(rest)) {
			forms = append(forms, form)
		}
	}
	if len(forms) == 0 {
		forms = command.Forms
	}
	var values, usages []CommandHint
	for _, form := range forms {
		typed := form.split(rest)
		var argument *CommandArgument
		if at := len(typed) - 1; at < len(form.Arguments) {
			argument = &form.Arguments[at]
		}
		usages = append(usages, CommandHint{Text: form.Usage, Detail: form.explain(argument, command.Description)})
		if argument == nil {
			continue
		}
		given, current := argument.Values(typed[len(typed)-1])
		before, after := strings.TrimSuffix(line, current), " "
		if argument.Separator != "" && argument.Separator != after {
			after = "" // the separator may follow, or a space to go on
		}
		for _, value := range s.ArgumentValues(form, typed) {
			if value.Text == current && after == "" {
				// Complete, so Tab goes on to the next one instead of making 40 out of a 4.
				next := CommandHint{Line: line + argument.Separator, Text: value.Text + argument.Separator, Detail: "add another"}
				values = append([]CommandHint{next}, values...)
				continue
			}
			value.Line = before + value.Text + after
			if value.Text != current && !slices.Contains(given, value.Text) && !slices.Contains(values, value) {
				values = append(values, value)
			}
		}
	}
	return append(values, usages...)
}

// Values takes typed apart: the values that are complete, and the one under way, which may be empty. An argument that
// takes a single value has only that one.
func (a *CommandArgument) Values(typed string) (given []string, current string) {
	if a.Separator == "" {
		return nil, typed
	}
	parts := strings.Split(typed, a.Separator)
	for _, part := range parts[:len(parts)-1] {
		if part = strings.TrimSpace(part); part != "" {
			given = append(given, part)
		}
	}
	return given, strings.TrimLeft(parts[len(parts)-1], " ")
}

// FindCommand returns the command with this name or alias, nil when there is none.
func (s *Session) FindCommand(name string) *Command {
	i := slices.IndexFunc(s.Commands, func(c Command) bool { return c.Name == name || slices.Contains(c.Aliases, name) })
	if i < 0 {
		return nil
	}
	return &s.Commands[i]
}

// ReadLine takes a line apart: its command, the form it fits and what stands for each argument of that. The command is
// nil for one we do not have.
func (s *Session) ReadLine(line string) (command *Command, form int, typed []string) {
	name, rest, _ := strings.Cut(strings.TrimPrefix(line, commandPrefix), " ")
	command = s.FindCommand(strings.ToLower(name))
	if command == nil {
		return nil, 0, nil
	}
	form = max(slices.IndexFunc(command.Forms, func(f CommandForm) bool { return f.fits(f.split(rest)) }), 0)
	if form < len(command.Forms) {
		typed = make([]string, len(command.Forms[form].Arguments))
		copy(typed, command.Forms[form].split(rest))
	}
	return command, form, typed
}

// split gives what was typed for each argument, the one under way last; the last argument may take the rest of the line.
func (f CommandForm) split(rest string) []string {
	var typed []string
	for {
		rest = strings.TrimLeft(rest, " ")
		last := len(typed) == len(f.Arguments)-1
		word, after, ended := strings.Cut(rest, " ")
		if !ended || (last && f.Arguments[len(typed)].Rest) {
			return append(typed, rest)
		}
		typed, rest = append(typed, word), after
	}
}

// fits reports whether typed, with its last word still under way, can become this form.
func (f CommandForm) fits(typed []string) bool {
	if len(f.Arguments) == 0 {
		return strings.Contains(f.Usage, " ") // the server did not describe its arguments
	}
	if len(typed) > len(f.Arguments) {
		return false
	}
	for i, word := range typed[:len(typed)-1] {
		argument := &f.Arguments[i]
		if argument.Type != ArgumentChoice {
			continue
		}
		given, last := argument.Values(word)
		for _, value := range append(given, last) {
			if !slices.ContainsFunc(argument.Choices, func(choice string) bool { return strings.EqualFold(choice, value) }) {
				return false
			}
		}
	}
	return true
}

// Line puts the values typed for the arguments together. missing names the argument that still needs one.
func (f CommandForm) Line(command string, typed []string) (line, missing string) {
	line = commandPrefix + command
	skipped := ""
	for i := range f.Arguments {
		value := ""
		if i < len(typed) {
			value = strings.TrimSpace(typed[i])
		}
		switch {
		case value != "" && skipped != "":
			return "", skipped // the server tells arguments apart by their place
		case value != "":
			line += " " + value
		case !f.Arguments[i].Optional:
			return "", f.Arguments[i].Name
		case skipped == "":
			skipped = f.Arguments[i].Name
		}
	}
	return line, ""
}

func (s *Session) nameHints(prefix string) []CommandHint {
	var hints []CommandHint
	for _, command := range s.Commands {
		name := command.Name
		if !strings.HasPrefix(name, prefix) {
			i := slices.IndexFunc(command.Aliases, func(alias string) bool { return strings.HasPrefix(alias, prefix) })
			if i < 0 {
				continue
			}
			name = command.Aliases[i]
		}
		hints = append(hints, CommandHint{Line: commandPrefix + name + " ", Text: commandPrefix + name, Detail: command.Description})
	}
	return hints
}

// explain describes the argument under way, or the whole form when there is none.
func (f CommandForm) explain(argument *CommandArgument, command string) string {
	if argument == nil {
		if f.Description != "" {
			return f.Description
		}
		return command
	}
	text := argument.Name
	if argument.Description != "" {
		text += ": " + argument.Description
	}
	switch {
	case argument.Default != "":
		text += " (" + argument.Default + " if left out)"
	case argument.Optional:
		text += " (can be left out)"
	}
	return text
}

// ArgumentValues offers values for the last of the typed arguments: those that start with what is typed, then those that
// have it anywhere, in their meaning too.
func (s *Session) ArgumentValues(form CommandForm, typed []string) []CommandHint {
	at := len(typed) - 1
	if at < 0 || at >= len(form.Arguments) {
		return nil
	}
	_, current := form.Arguments[at].Values(typed[at])
	current = strings.ToLower(current)
	var first, second []CommandHint
	for _, value := range s.allValues(form, typed) {
		text := strings.ToLower(value.Text)
		switch {
		case strings.HasPrefix(text, current):
			first = append(first, value)
		case strings.Contains(text, current) || strings.Contains(strings.ToLower(value.Detail), current):
			second = append(second, value)
		}
		if len(first) == commandHintCap {
			break
		}
	}
	all := append(first, second...)
	return all[:min(len(all), commandHintCap)]
}

func (s *Session) allValues(form CommandForm, typed []string) []CommandHint {
	argument := &form.Arguments[len(typed)-1]
	values := make([]CommandHint, 0, len(argument.Choices))
	for i, choice := range argument.Choices {
		value := CommandHint{Text: choice}
		if i < len(argument.Meanings) {
			value.Detail = argument.Meanings[i]
		}
		values = append(values, value)
	}
	if argument.Type == ArgumentYesNo {
		return append(values, CommandHint{Text: SettingYes}, CommandHint{Text: SettingNo})
	}
	list := argument.List
	if argument.Type == ArgumentPerson {
		list = ArgumentPerson
	}
	typedFor := func(list string) string {
		i := slices.IndexFunc(form.Arguments, func(a CommandArgument) bool { return a.List == list })
		if i < 0 || i >= len(typed) {
			return ""
		}
		return typed[i]
	}
	switch list {
	case ArgumentPerson:
		for _, player := range s.playersNearbyFirst() {
			values = append(values, CommandHint{Text: strconv.Itoa(player.ID), Detail: strings.TrimSpace(player.Char + " " + player.OOCName)})
		}
	case listCharacter:
		for i := range s.Chars {
			values = append(values, CommandHint{Text: s.Chars[i].Name})
		}
	case listSong:
		for _, song := range s.Music {
			if HasAudioExt(song) { // the rest are categories
				values = append(values, CommandHint{Text: song})
			}
		}
	case listCommand:
		for i := range s.Commands {
			values = append(values, CommandHint{Text: s.Commands[i].Name, Detail: s.Commands[i].Description})
		}
	case listSettingPage:
		s.WatchSettings("")
		for _, page := range s.SettingPages {
			if page.Page != SettingPageArea { // an area's settings have their own commands
				values = append(values, CommandHint{Text: page.Page, Detail: page.Title})
			}
		}
	case listSetting:
		for _, setting := range s.settingsToComplete(typedFor(listSettingPage)) {
			values = append(values, CommandHint{Text: setting.Name, Detail: setting.Description})
		}
	case listSettingValue:
		settings := s.settingsToComplete(typedFor(listSettingPage))
		i := slices.IndexFunc(settings, func(setting Setting) bool { return setting.Name == typedFor(listSetting) })
		if i < 0 {
			return values
		}
		for _, value := range settings[i].values() {
			hint := CommandHint{Text: value}
			if value == settings[i].Value {
				hint.Detail = "now"
			}
			values = append(values, hint)
		}
	}
	return values
}

// playersNearbyFirst are all players by ID, those in our area before the others.
func (s *Session) playersNearbyFirst() []LivePlayer {
	players := s.Players()
	area, known := s.PlayerArea(s.PlayerID)
	if !known {
		return players
	}
	slices.SortStableFunc(players, func(a, b LivePlayer) int {
		switch isHere := a.AreaID == area; {
		case isHere == (b.AreaID == area):
			return 0
		case isHere:
			return -1
		}
		return 1
	})
	return players
}

// settingsToComplete returns the settings of a page that exists, and asks for them when nobody did yet.
func (s *Session) settingsToComplete(page string) []Setting {
	s.WatchSettings("")
	if !slices.ContainsFunc(s.SettingPages, func(p SettingPage) bool { return p.Page == page }) {
		return nil
	}
	s.WatchSettings(page)
	return s.Settings(page)
}
