package ui

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/helper/parse"
)

// What the server settings window shows and what happens to a change, without the drawing (settingspanel.go). Every
// change is a slash command, and it counts as saved only once the server has sent the new value.

const (
	settingPageServer   = "server"
	settingPluginPrefix = "plugin/"

	settingAnswerWait = 1500 * time.Millisecond // how long a change may stay unconfirmed
	settingSavedShow  = 2500 * time.Millisecond

	settingTableCap   = 64 // rows of a table that show
	settingTableWidth = 6  // and columns
	settingTimeLayout = "15:04"
	settingListComma  = ","
)

// settingItem is a setting and the page it is on.
type settingItem struct {
	page string
	s    *courtroom.Setting
}

func (i settingItem) key() string { return i.page + "\n" + i.s.Name }

// settingSection is one group of a page, an entry of the drawer.
type settingSection struct {
	page, group  string
	title, where string // "Chat" and "Server"
	icon         string // a name of settingIcons
	items        []settingItem
}

func (s *settingSection) key() string { return s.page + "\n" + s.group }

// settingChange is a change we sent.
type settingChange struct {
	value, before string
	at            time.Time // when it was sent, and once saved, when that was
	seq           uint64    // OOCSeq when it was sent
	revision      uint64    // of the settings when it was sent
	saved         bool
}

// serverSettings is the window's state, per tab.
type serverSettings struct {
	from      *courtroom.Session // a new connection starts afresh
	section   string             // key of the one that shows
	search    string
	scroll    int32
	navScroll int32
	area      string                   // whose drafts these are: an area's are dropped when we leave it
	drafts    map[string]string        // typed and not saved yet, by item key
	changes   map[string]settingChange // the last one of each setting
	now       time.Time
	sections  []settingSection
	revision  uint64 // of the settings that sections were made from
	form      settingForm
	adding    string // what is typed behind the entries of the list addingTo
	addingTo  string
	colorOpen string // the setting whose colors show
	hex       string // the color being typed into hexOf
	hexOf     string
}

// refreshSettingSections asks for every page we may open and sorts their settings into groups.
func (a *App) refreshSettingSections() {
	state, sess := &a.activeScreen().srvSettings, a.activeState().sess
	if state.from != sess {
		*state = serverSettings{from: sess}
	}
	state.now = time.Now()
	sess.WatchSettings("")
	for _, page := range sess.SettingPages {
		sess.WatchSettings(page.Page)
	}
	if area := a.myAreaName(); area != state.area {
		state.area = area
		maps.DeleteFunc(state.drafts, func(key, _ string) bool {
			return strings.HasPrefix(key, courtroom.SettingPageArea+"\n")
		})
		state.form.isDone = false
	}
	if state.revision == sess.SettingsRevision() {
		return
	}
	state.revision, state.sections, state.form.isDone = sess.SettingsRevision(), nil, false
	for _, page := range sess.SettingPages {
		first := len(state.sections)
		settings := sess.Settings(page.Page)
		for i := range settings {
			item := settingItem{page: page.Page, s: &settings[i]}
			at := slices.IndexFunc(state.sections[first:], func(s settingSection) bool { return s.group == item.s.Group })
			if at < 0 {
				at = len(state.sections) - first
				section := settingSection{page: page.Page, group: item.s.Group, title: item.s.Group, where: page.Title}
				if section.group == "" {
					section.title, section.where = page.Title, ""
					if strings.HasPrefix(page.Page, settingPluginPrefix) {
						section.where = "Plugin"
					}
				}
				state.sections = append(state.sections, section)
			}
			section := &state.sections[first+at]
			section.items = append(section.items, item)
			if section.icon == "" {
				section.icon = item.s.Icon
			}
		}
	}
	if a.settingSectionIndex() < 0 && len(state.sections) > 0 {
		state.section = state.sections[0].key()
	}
}

func (a *App) settingSectionIndex() int {
	return slices.IndexFunc(a.activeScreen().srvSettings.sections, func(s settingSection) bool { return s.key() == a.activeScreen().srvSettings.section })
}

// shownSections is the open section, or the parts of all sections that fit the search.
func (a *App) shownSections() []settingSection {
	state := &a.activeScreen().srvSettings
	wanted := strings.ToLower(strings.TrimSpace(state.search))
	if wanted == "" {
		if i := a.settingSectionIndex(); i >= 0 {
			return state.sections[i : i+1]
		}
		return nil
	}
	var found []settingSection
	for _, section := range state.sections {
		section.items = slices.DeleteFunc(slices.Clone(section.items), func(item settingItem) bool {
			text := item.s.Title + "\n" + item.s.Name + "\n" + item.s.Description + "\n" + section.title
			return !strings.Contains(strings.ToLower(text), wanted)
		})
		if len(section.items) > 0 {
			found = append(found, section)
		}
	}
	return found
}

// settingDraft is what the setting shows: what was typed, the value under way, or the one it has.
func (a *App) settingDraft(item settingItem) (value string, typed bool) {
	state := &a.activeScreen().srvSettings
	if draft, ok := state.drafts[item.key()]; ok {
		return draft, true
	}
	change, ok := state.changes[item.key()]
	if ok && !item.s.Secret && !change.saved && item.s.Value == change.before && state.now.Sub(change.at) < settingAnswerWait {
		return change.value, false // so that nothing jumps back and forth
	}
	return item.s.Value, false
}

// typeSetting keeps a typed value for Save; the value it already has is no draft.
func (a *App) typeSetting(item settingItem, value string) {
	state := &a.activeScreen().srvSettings
	state.form.isDone = false // lists and long texts grow
	if value == item.s.Value {
		delete(state.drafts, item.key())
		return
	}
	if state.drafts == nil {
		state.drafts = map[string]string{}
	}
	state.drafts[item.key()] = value
}

func (a *App) undoSettingDrafts() {
	a.activeScreen().srvSettings.drafts, a.activeScreen().srvSettings.adding, a.activeScreen().srvSettings.form.isDone = nil, "", false
	a.ctx.focusID = ""
}

// sendSetting sends the command for a value.
func (a *App) sendSetting(item settingItem, value string) {
	state := &a.activeScreen().srvSettings
	delete(state.drafts, item.key())
	state.form.isDone = false
	line, ok := item.s.CommandFor(value)
	if !ok {
		return
	}
	if state.changes == nil {
		state.changes = map[string]settingChange{}
	}
	state.changes[item.key()] = settingChange{value: value, before: item.s.Value, at: state.now, seq: a.logs().OOCSeq(), revision: state.revision}
	a.activeState().sess.SendOOC(a.oocNameOrDefault(), line)
}

// settingDrafts lists what Save would send, in the order of the window, and whether all of it can be sent.
func (a *App) settingDrafts() (items []settingItem, allFine bool) {
	allFine = true
	if len(a.activeScreen().srvSettings.drafts) == 0 {
		return nil, true
	}
	for i := range a.activeScreen().srvSettings.sections {
		for _, item := range a.activeScreen().srvSettings.sections[i].items {
			if draft, typed := a.activeScreen().srvSettings.drafts[item.key()]; typed {
				items = append(items, item)
				allFine = allFine && settingProblem(item.s, draft) == ""
			}
		}
	}
	return items, allFine
}

func (a *App) saveSettingDrafts() {
	items, allFine := a.settingDrafts()
	if !allFine {
		return
	}
	for _, item := range items {
		a.sendSetting(item, a.activeScreen().srvSettings.drafts[item.key()])
	}
}

// settingNews says how the last change of a setting went; the server's words when it did not take it.
func (a *App) settingNews(item settingItem) (saved bool, refusal string) {
	state := &a.activeScreen().srvSettings
	change, ok := state.changes[item.key()]
	if !ok {
		return false, ""
	}
	if !change.saved && (item.s.Value != change.before || (item.s.Secret && state.revision != change.revision)) {
		change.saved, change.at = true, state.now
		state.changes[item.key()] = change
	}
	since := state.now.Sub(change.at)
	switch {
	case change.saved:
		return since < settingSavedShow, ""
	case since < settingAnswerWait:
		return false, ""
	}
	return false, a.serverLineSince(change.seq, item.s.Name)
}

// serverLineSince is what the server said to us in OOC after seq: the line about name, or else the first one.
func (a *App) serverLineSince(seq uint64, name string) string {
	logs := a.logs()
	ooc := logs.OOC()
	first := ""
	for i := len(ooc) - int(min(logs.OOCSeq()-seq, uint64(len(ooc)))); i < len(ooc); i++ {
		if !ooc[i].FromServer {
			continue
		}
		line, _, _ := strings.Cut(strings.TrimPrefix(ooc[i].Text, ooc[i].Speaker+": "), "\n")
		if strings.Contains(line, name) {
			return line
		}
		if first == "" {
			first = line
		}
	}
	return first
}

// settingProblem says why a value can't be saved, "" when it can.
func settingProblem(s *courtroom.Setting, value string) string {
	if _, ok := s.CommandFor(value); !ok {
		return "This can't be empty."
	}
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	switch s.Type {
	case courtroom.SettingNumber, courtroom.SettingDecimal:
		return numberProblem(s, value)
	case courtroom.SettingTime:
		if _, err := time.Parse(settingTimeLayout, value); err != nil {
			return "Has to be a time like 04:30."
		}
	case courtroom.SettingURL:
		rest, ok := strings.CutPrefix(value, "https://")
		if !ok {
			rest, ok = strings.CutPrefix(value, "http://")
		}
		if !ok || rest == "" || strings.HasPrefix(rest, "/") || strings.ContainsAny(rest, " \t\n") {
			return "Has to be an address that starts with http:// or https://."
		}
	}
	return ""
}

func numberProblem(s *courtroom.Setting, value string) string {
	number, err := strconv.ParseFloat(value, 64)
	isWhole := s.Type == courtroom.SettingDecimal || number == float64(int64(number))
	if err == nil && isWhole && number == clampSetting(s, number) {
		return ""
	}
	text := "Has to be a whole number"
	if s.Type == courtroom.SettingDecimal {
		text = "Has to be a number"
	}
	if s.Min != nil {
		text += " from " + strconv.FormatFloat(*s.Min, 'f', -1, 64)
	}
	if s.Max != nil {
		text += " up to " + strconv.FormatFloat(*s.Max, 'f', -1, 64)
	}
	return text + "."
}

func clampSetting(s *courtroom.Setting, number float64) float64 {
	if s.Min != nil {
		number = max(number, *s.Min)
	}
	if s.Max != nil {
		number = min(number, *s.Max)
	}
	return number
}

// The buttons of a number go in steps of 1, from a hundred on in steps of 10, and from a thousand on of 100. Those of
// a decimal one go in tenths.
const (
	settingHundred  = 100
	settingThousand = 1000
	settingTens     = 10
)

// stepSetting is the value one click on + (direction 1) or - (-1) further.
func stepSetting(s *courtroom.Setting, value string, direction float64) string {
	number, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil {
		number = 0
	}
	if s.Type == courtroom.SettingDecimal {
		tenths := (math.Round(number*settingTens) + direction) / settingTens
		return strconv.FormatFloat(clampSetting(s, tenths), 'f', -1, 64)
	}
	step := 1.0
	if number >= settingThousand {
		step = settingHundred
	} else if number >= settingHundred {
		step = settingTens
	}
	return strconv.FormatFloat(clampSetting(s, number+direction*step), 'f', -1, 64)
}

// listEntries splits the value of a list.
func listEntries(value string) []string {
	entries := strings.Split(value, settingListComma)
	for i := range entries {
		entries[i] = strings.TrimSpace(entries[i])
	}
	return slices.DeleteFunc(entries, func(entry string) bool { return entry == "" })
}

// addListEntry puts what was typed behind the entries.
func (a *App) addListEntry(item settingItem, value string) {
	entries := append(listEntries(value), listEntries(a.activeScreen().srvSettings.adding)...)
	a.activeScreen().srvSettings.adding = ""
	a.typeSetting(item, strings.Join(entries, settingListComma))
}

// colorValue is the RGB number in a setting's value.
func colorValue(value string) int {
	number, _ := strconv.Atoi(strings.TrimSpace(value))
	return number & 0xFFFFFF
}

func colorHex(rgb int) string { return fmt.Sprintf("#%06x", rgb) }

// typeSettingColor takes a color that was typed as hex digits.
func (a *App) typeSettingColor(item settingItem, text string) {
	a.activeScreen().srvSettings.hex = text
	if col, ok := parse.HexColor(text); ok {
		a.typeSetting(item, strconv.Itoa(packRGB(col.R, col.G, col.B)))
	}
}

// settingTable reads a JSON list for showing: the names of the fields first, then a row per entry. Nil when there is
// nothing in it.
func settingTable(value string) [][]string {
	var entries []any
	if json.Unmarshal([]byte(value), &entries) != nil || len(entries) == 0 {
		return nil
	}
	entries = entries[:min(len(entries), settingTableCap)]
	names := map[string]bool{}
	for _, entry := range entries {
		if fields, ok := entry.(map[string]any); ok {
			for name := range fields {
				names[name] = true
			}
		}
	}
	columns := slices.Sorted(maps.Keys(names))
	columns = columns[:min(len(columns), settingTableWidth)]
	var rows [][]string
	if len(columns) > 0 {
		head := make([]string, len(columns))
		for i, name := range columns {
			head[i] = choiceLabel(name)
		}
		rows = append(rows, head)
	}
	for _, entry := range entries {
		fields, ok := entry.(map[string]any)
		if !ok {
			rows = append(rows, []string{cellText(entry)})
			continue
		}
		row := make([]string, len(columns))
		for i, name := range columns {
			row[i] = cellText(fields[name])
		}
		rows = append(rows, row)
	}
	return rows
}

func cellText(value any) string {
	switch v := value.(type) {
	case nil:
		return "–"
	case bool:
		if v {
			return "Yes"
		}
		return "No"
	case string:
		if v == "" {
			return "–"
		}
		return v
	}
	return fmt.Sprint(value)
}

// choiceCapitals are the words in choices that are abbreviations.
var choiceCapitals = []string{"ffa", "cm", "rp", "sql", "id"}

// choiceLabel is a choice for reading: "hidden_cm" is "Hidden CM".
func choiceLabel(choice string) string {
	words := strings.FieldsFunc(choice, func(r rune) bool { return r == '_' || r == '-' })
	for i, word := range words {
		switch {
		case slices.Contains(choiceCapitals, word):
			words[i] = strings.ToUpper(word)
		case i == 0:
			words[i] = strings.ToUpper(word[:1]) + word[1:]
		}
	}
	return strings.Join(words, " ")
}

// settingText is a value for reading.
func settingText(s *courtroom.Setting) string {
	switch {
	case s.Secret && s.IsSet:
		return "Set, not shown"
	case s.Secret, s.Value == "", s.Type == courtroom.SettingTable:
		return "Empty"
	case s.Type == courtroom.SettingYesNo && s.Value == courtroom.SettingYes:
		return "On"
	case s.Type == courtroom.SettingYesNo:
		return "Off"
	case s.Type == courtroom.SettingChoice:
		return choiceLabel(s.Value)
	case s.Type == courtroom.SettingColor:
		return colorHex(colorValue(s.Value))
	}
	return s.Value
}
