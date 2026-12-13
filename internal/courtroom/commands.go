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
)

// Argument types the hints know; a server may send others, which then show only their description.
const (
	ArgumentChoice = "choice"
	ArgumentYesNo  = "yes_no"
	ArgumentPerson = "person" // a player ID, an IPID and so on
)

// Command is one CML entry. A command can have several forms, and only those we may use are listed.
type Command struct {
	Name        string        `json:"name"`
	Aliases     []string      `json:"aliases"`
	Description string        `json:"description"`
	Forms       []CommandForm `json:"forms"`
}

type CommandForm struct {
	Usage       string            `json:"usage"`
	Description string            `json:"description"`
	Arguments   []CommandArgument `json:"arguments"`
}

type CommandArgument struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	Description string   `json:"description"`
	Optional    bool     `json:"optional"`
	Rest        bool     `json:"rest"` // takes the rest of the line
	Secret      bool     `json:"secret"`
	Default     string   `json:"default"`
	Choices     []string `json:"choices"`
}

// parseCommands reads a CML, one JSON object per field; an unreadable entry is left out.
func parseCommands(fields []string) []Command {
	commands := make([]Command, 0, min(len(fields), commandCap))
	for _, field := range fields {
		if len(commands) == commandCap {
			break
		}
		var command Command
		if json.Unmarshal([]byte(protocol.SanitizeText(field)), &command) == nil && command.Name != "" {
			commands = append(commands, command)
		}
	}
	slices.SortFunc(commands, func(a, b Command) int { return strings.Compare(a.Name, b.Name) })
	return commands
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

// CommandHints answers what can follow in line, at most limit rows: commands while the name is typed, then the values
// of the argument under way and how the command is used. A line that is no known command has none.
func (s *Session) CommandHints(line string, limit int) []CommandHint {
	typed, ok := strings.CutPrefix(line, commandPrefix)
	if !ok || len(s.Commands) == 0 {
		return nil
	}
	name, rest, hasArguments := strings.Cut(typed, " ")
	name = strings.ToLower(name)
	if !hasArguments {
		return s.nameHints(name, limit)
	}
	i := slices.IndexFunc(s.Commands, func(c Command) bool { return c.Name == name || slices.Contains(c.Aliases, name) })
	if i < 0 {
		return nil
	}
	words := strings.Fields(rest)
	current := ""
	if rest != "" && !strings.HasSuffix(rest, " ") {
		current = words[len(words)-1]
		words = words[:len(words)-1]
	}
	before := strings.TrimSuffix(line, current)

	var values, usages []CommandHint
	for _, form := range s.Commands[i].Forms {
		argument := form.argumentAt(len(words))
		usages = append(usages, CommandHint{Text: form.Usage, Detail: form.explain(argument, s.Commands[i].Description)})
		if argument == nil {
			continue
		}
		for _, value := range s.argumentValues(argument) {
			matches := strings.HasPrefix(strings.ToLower(value.Text), strings.ToLower(current)) && value.Text != current
			value.Line = before + value.Text + " "
			if matches && !slices.Contains(values, value) {
				values = append(values, value)
			}
		}
	}
	// The usage rows matter more than a long list of values, so they keep their place.
	usages = usages[:min(len(usages), limit)]
	return append(values[:min(len(values), limit-len(usages))], usages...)
}

func (s *Session) nameHints(prefix string, limit int) []CommandHint {
	var hints []CommandHint
	for _, command := range s.Commands {
		if len(hints) == limit {
			break
		}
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

// argumentAt returns the argument after the given number of finished words, nil past the last one.
func (f CommandForm) argumentAt(finished int) *CommandArgument {
	if finished < len(f.Arguments) {
		return &f.Arguments[finished]
	}
	if last := len(f.Arguments) - 1; last >= 0 && f.Arguments[last].Rest {
		return &f.Arguments[last]
	}
	return nil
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

// argumentValues lists the values worth offering for an argument.
func (s *Session) argumentValues(argument *CommandArgument) []CommandHint {
	switch argument.Type {
	case ArgumentChoice:
		values := make([]CommandHint, len(argument.Choices))
		for i, choice := range argument.Choices {
			values[i] = CommandHint{Text: choice}
		}
		return values
	case ArgumentYesNo:
		return []CommandHint{{Text: "yes"}, {Text: "no"}}
	case ArgumentPerson:
		players := s.Players()
		values := make([]CommandHint, len(players))
		for i, player := range players {
			values[i] = CommandHint{Text: strconv.Itoa(player.ID), Detail: strings.TrimSpace(player.Char + " " + player.OOCName)}
		}
		return values
	}
	return nil
}
