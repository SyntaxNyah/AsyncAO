package courtroom

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
)

// The settings of an area, the server and its plugins (Akashi's settings_list feature): STL only shows them, a change
// is an ordinary slash command.

const (
	headerSettingList = "STL"
	// settingCap bounds the settings of a page, the pages and the choices of a setting (hard rule 4).
	settingCap = 512
	// SettingPageArea is the page of the area we stand in, which everybody has.
	SettingPageArea = "area"
)

// Setting types; one of another type is edited as text.
const (
	SettingYesNo    = "yes_no"
	SettingChoice   = "choice"
	SettingNumber   = "number"
	SettingDecimal  = "decimal"
	SettingTime     = "time" // of the day, like 04:30
	SettingLongText = "long_text"
	SettingURL      = "url"
	SettingColor    = "color" // the number of an RGB color
	SettingList     = "list"  // texts with commas between them
	SettingTable    = "table" // a JSON list, only to look at
	SettingYes      = "yes"
	SettingNo       = "no"
)

type SettingPage struct {
	Page  string `json:"page"`
	Title string `json:"title"`
}

// Setting is one STL entry.
type Setting struct {
	Name        string   `json:"name"`
	Title       string   `json:"title"`
	Group       string   `json:"group"` // the heading it belongs under, "" for none
	Icon        string   `json:"icon"`  // the name of that group's picture, on one of its settings
	Type        string   `json:"type"`
	Description string   `json:"description"`
	Value       string   `json:"value"`
	Choices     []string `json:"choices"`
	Min         *float64 `json:"min"`
	Max         *float64 `json:"max"`
	Secret      bool     `json:"secret"` // Value is withheld, IsSet says whether there is one
	IsSet       bool     `json:"is_set"`
	Restart     bool     `json:"restart"` // a change counts after a restart
	Refusal     string   `json:"refusal"` // why we may not change it
	// Command changes it with the new value at its end; Commands has whole commands for single values, "" clears it.
	Command  []string            `json:"command"`
	Commands map[string][]string `json:"commands"`
}

// CommandFor returns the slash command that gives the setting a value; ok is false when we can't.
func (s *Setting) CommandFor(value string) (line string, ok bool) {
	if s.Refusal != "" {
		return "", false
	}
	if whole := s.Commands[value]; len(whole) > 0 {
		return commandPrefix + strings.Join(whole, " "), true
	}
	if len(s.Command) == 0 || strings.TrimSpace(value) == "" {
		return "", false
	}
	return commandPrefix + strings.Join(s.Command, " ") + " " + value, true
}

// values lists what is worth offering for the setting.
func (s *Setting) values() []string {
	switch {
	case s.Type == SettingYesNo:
		return []string{SettingYes, SettingNo}
	case len(s.Choices) > 0:
		return s.Choices
	case s.Value != "":
		return []string{s.Value}
	}
	return nil
}

// parseJSONFields reads one JSON object per field, at most settingCap; an unreadable one is left out.
func parseJSONFields[T any](fields []string, keep func(*T) bool) []T {
	list := make([]T, 0, min(len(fields), settingCap))
	for _, field := range fields {
		if len(list) == settingCap {
			break
		}
		var entry T
		if json.Unmarshal([]byte(protocol.SanitizeText(field)), &entry) == nil && keep(&entry) {
			list = append(list, entry)
		}
	}
	return list
}

// keepSetting fills what the server left out, and offers only choices that can be picked and the current one.
func keepSetting(s *Setting) bool {
	if s.Name == "" {
		return false
	}
	if s.Title == "" {
		s.Title = s.Name
	}
	if s.Type == SettingChoice {
		s.Choices = slices.DeleteFunc(s.Choices[:min(len(s.Choices), settingCap)], func(choice string) bool {
			_, ok := s.CommandFor(choice)
			return !ok && choice != s.Value
		})
		if !slices.Contains(s.Choices, s.Value) {
			s.Choices = slices.Insert(s.Choices, 0, s.Value)
		}
	}
	return true
}

// WatchSettings asks for a page once, "" for the list of pages; from then on the server sends it whenever it changes.
func (s *Session) WatchSettings(page string) {
	if _, asked := s.settings[page]; asked || s.phase != PhaseReady || !s.Features.Has(protocol.FeatureSettingsList) {
		return
	}
	if s.settings == nil {
		s.settings = map[string][]Setting{}
	}
	s.settings[page] = nil
	if page == "" {
		s.reply(protocol.NewPacket(headerSettingList))
		return
	}
	s.reply(protocol.NewPacket(headerSettingList, page))
}

// SettingsRevision grows with every list of settings or pages that arrives.
func (s *Session) SettingsRevision() uint64 { return s.settingsRevision }

// Settings returns a page that was asked for, nil before the answer, empty when we may not open it.
func (s *Session) Settings(page string) []Setting { return s.settings[page] }

func (s *Session) handleSettingList(fields []string) []Event {
	page := ""
	if len(fields) > 0 {
		page, fields = fields[0], fields[1:]
	}
	if _, asked := s.settings[page]; !asked {
		return nil
	}
	s.settingsRevision++
	if page == "" {
		s.SettingPages = parseJSONFields(fields, func(p *SettingPage) bool { return p.Page != "" })
	} else {
		s.settings[page] = parseJSONFields(fields, keepSetting)
	}
	return []Event{{Kind: EventSettingsUpdated, Text: page}}
}
