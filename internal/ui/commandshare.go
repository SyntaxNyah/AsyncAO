package ui

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// Quick commands as text on the clipboard, to share them or take them to another computer.

var errNoQuickCommands = errors.New("no quick commands in the text")

// privateCommands are parts of the names of commands that people type passwords and keys into.
var privateCommands = [...]string{"login", "pass", "auth", "register", "user", "usr", "config"}

// isPrivateMacro reports whether a macro may hold a password. One such line is enough, as the next can be the answer.
func (a *App) isPrivateMacro(macro *config.MacroSpec) bool {
	return slices.ContainsFunc(macro.Lines, func(line string) bool {
		name, _, _ := strings.Cut(strings.ToLower(line), " ")
		if strings.HasPrefix(name, "/") && slices.ContainsFunc(privateCommands[:], func(part string) bool { return strings.Contains(name, part) }) {
			return true
		}
		if a.activeState().sess == nil {
			return false
		}
		command, _, _ := a.activeState().sess.ReadLine(line)
		return command != nil && slices.ContainsFunc(command.Forms, func(form courtroom.CommandForm) bool {
			return slices.ContainsFunc(form.Arguments, func(argument courtroom.CommandArgument) bool { return argument.Secret })
		})
	})
}

// quickText is the text with the quick commands, and how many are in it and were left out as private.
func (a *App) quickText() (text string, count, private int, err error) {
	macros := a.d.Prefs.Load().Macros()
	shared := make([]config.MacroSpec, 0, len(macros))
	for i := range macros {
		if a.isPrivateMacro(&macros[i]) {
			private++
			continue
		}
		macros[i].Key = ""
		shared = append(shared, macros[i])
	}
	data, err := json.MarshalIndent(shared, "", "  ")
	return string(data), len(shared), private, err
}

// addQuickText adds the quick commands of a text that are not there yet. Keys stay out, so nothing new runs by itself.
func (a *App) addQuickText(text string) (added, skipped int, err error) {
	var found []config.MacroSpec
	if err := json.Unmarshal([]byte(strings.TrimSpace(text)), &found); err != nil {
		return 0, 0, err
	}
	macros := a.d.Prefs.Load().Macros()
	isUsable := false
	for _, macro := range found {
		macro.Key = ""
		macro.Name = cutLabel(strings.Join(strings.Fields(macro.Name), " "))
		clean := config.CleanMacros([]config.MacroSpec{macro})
		if len(clean) == 0 {
			continue
		}
		isUsable = true
		isKnown := slices.ContainsFunc(macros, func(m config.MacroSpec) bool {
			return m.Name == clean[0].Name && slices.Equal(m.Lines, clean[0].Lines)
		})
		switch {
		case isKnown:
		case len(macros) >= config.MacroCap:
			skipped++
		default:
			macros = append(macros, clean[0])
			added++
		}
	}
	if !isUsable {
		return 0, 0, errNoQuickCommands
	}
	a.d.Prefs.SetMacros(macros)
	return added, skipped, nil
}

func (a *App) exportQuick() {
	a.finishQuickEdit()
	text, count, private, err := a.quickText()
	if err == nil && count > 0 {
		err = sdl.SetClipboardText(text)
	}
	switch {
	case err != nil:
		a.sayQuick("Not copied: "+err.Error(), false)
	case count == 0 && private == 0:
		a.sayQuick("There is nothing to copy yet", false)
	case count == 0:
		a.sayQuick("Nothing copied, all may hold a password", false)
	case private > 0:
		a.sayQuick(fmt.Sprintf("Copied %d, left out %d with logins", count, private), true)
	default:
		a.sayQuick(fmt.Sprintf("Copied %d to the clipboard", count), true)
	}
}

func (a *App) importQuick() {
	a.finishQuickEdit()
	text, err := sdl.GetClipboardText()
	if err != nil || strings.TrimSpace(text) == "" {
		a.sayQuick("The clipboard is empty", false)
		return
	}
	added, skipped, err := a.addQuickText(text)
	switch {
	case err != nil:
		a.sayQuick("No quick commands in the clipboard", false)
	case skipped > 0:
		a.sayQuick(fmt.Sprintf("Added %d, no room for %d more", added, skipped), false)
	case added == 0:
		a.sayQuick("You have all of these already", true)
	default:
		a.sayQuick(fmt.Sprintf("Added %d from the clipboard", added), true)
	}
}
