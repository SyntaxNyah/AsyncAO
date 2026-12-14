package ui

import (
	"strings"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
)

func TestShareQuickCommands(t *testing.T) {
	const vault = `{"name":"vault","group":"Server","forms":[{"usage":"/vault <key>","arguments":[{"name":"key","type":"word","secret":true}]}]}`
	a := commandApp(t, &[]string{}, banCommand, vault)
	a.d.Prefs.SetMacros([]config.MacroSpec{
		{Name: "Out", Key: "q", Lines: []string{"/ban ? 1d"}, Asks: true, Icon: "hammer", Color: "red"},
		{Name: "Staff", Lines: []string{"/login", "ben hunter2"}},
		{Name: "Open", Lines: []string{"/vault hunter2"}},
	})
	text, count, private, err := a.quickText()
	if err != nil || count != 1 || private != 2 || strings.Contains(text, "hunter2") {
		t.Fatalf("%d shared, %d private, %v: %s", count, private, err, text)
	}
	if added, _, err := a.addQuickText(text); added != 0 || err != nil {
		t.Errorf("the same again: added %d, %v", added, err)
	}
	a.d.Prefs.SetMacros(nil)
	if added, _, err := a.addQuickText(text); added != 1 || err != nil {
		t.Fatalf("added %d, %v", added, err)
	}
	got := a.d.Prefs.Load().Macros()[0]
	if got.Name != "Out" || got.Key != "" || !got.Asks || got.Icon != "hammer" || got.Color != "red" || got.Lines[0] != "/ban ? 1d" {
		t.Errorf("came back as %+v", got)
	}
}

func TestImportStrangeText(t *testing.T) {
	a := commandApp(t, &[]string{}, banCommand)
	for _, text := range []string{"", "hello", `{"name":"x"}`, `[]`, `[{"url":"ws://x"}]`, `[{"name":"empty","lines":[" "]}]`} {
		if added, _, err := a.addQuickText(text); err == nil || added != 0 {
			t.Errorf("%q added %d without an error", text, added)
		}
	}
	long := `{"name":"` + strings.Repeat("x", commandLabelMax*2) + `","key":"a","lines":["/a"]}`
	if added, _, err := a.addQuickText("[" + long + "]"); added != 1 || err != nil {
		t.Fatalf("added %d, %v", added, err)
	}
	if got := a.d.Prefs.Load().Macros()[0]; len(got.Name) != commandLabelMax || got.Key != "" {
		t.Errorf("kept %+v", got)
	}
	var full []config.MacroSpec
	for range config.MacroCap {
		full = append(full, config.MacroSpec{Name: "m", Lines: []string{"/b"}})
	}
	a.d.Prefs.SetMacros(full)
	if added, skipped, _ := a.addQuickText("[" + long + "]"); added != 0 || skipped != 1 {
		t.Errorf("a full list: added %d, skipped %d", added, skipped)
	}
}
