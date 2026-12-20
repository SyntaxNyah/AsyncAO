package theme

import (
	"slices"
	"strings"
	"testing"
)

func TestReportListsMissingScreens(t *testing.T) {
	dir := t.TempDir()
	writeThemeFile(t, dir, LayoutFileName, []byte(packageLayout("", "")))
	pkg, err := LoadPackage(dir)
	if err != nil {
		t.Fatal(err)
	}
	report := BuildReport(pkg, nil)
	for _, name := range []string{"servers", "charselect", "courtroom", "settings", "wardrobe"} {
		if !reportHas(report, "screen is not in the theme: "+name) {
			t.Errorf("report does not list missing %s: %+v", name, report)
		}
	}
	if reportHas(report, "screen is not in the theme: about") {
		t.Errorf("report lists the present About screen: %+v", report)
	}
}

func TestReportListsAuthoringNotices(t *testing.T) {
	dir := t.TempDir()
	head := `<link rel="stylesheet" href="base.css">`
	body := `<repeat model="rows" as="row"><div class="row">same</div></repeat><div class="row">same</div><div class="row">same</div><mascot></mascot>`
	writeThemeFile(t, dir, LayoutFileName, []byte(packageLayout(head, body)))
	writeThemeFile(t, dir, "base.css", []byte(`.row { color: white; width: var(--used); }`))
	pkg, err := LoadPackage(dir)
	if err != nil {
		t.Fatal(err)
	}
	user := []byte(`:root { --used: 1px; --unused: 2px; } #row { display: block; }`)
	report := BuildReport(pkg, user)
	if again := BuildReport(pkg, user); !slices.Equal(report, again) {
		t.Fatalf("report order changed between identical builds:\n%+v\n%+v", report, again)
	}
	for _, want := range []string{"default chatbox", "Go-drawn element is not in the theme: viewport", "repeat body has no fixed size", "repeated one-off", "--unused", "user.css declaration is not applied: display"} {
		if !reportHas(report, want) {
			t.Errorf("report does not contain %q: %+v", want, report)
		}
	}
	if reportHas(report, "custom property is not read by the theme: --used") {
		t.Errorf("report calls a property used by var() unused: %+v", report)
	}
}

func TestReportUserPropertyUsedByThemeIsNotListed(t *testing.T) {
	dir := t.TempDir()
	head := `<link rel="stylesheet" href="base.css">`
	writeThemeFile(t, dir, LayoutFileName, []byte(packageLayout(head, `<div class="row">x</div>`)))
	writeThemeFile(t, dir, "base.css", []byte(`.row { width: var(--used); }`))
	pkg, err := LoadPackage(dir)
	if err != nil {
		t.Fatal(err)
	}
	report := BuildReport(pkg, []byte(`:root { --used: 10px; }`))
	if reportHas(report, "--used") {
		t.Fatalf("used property listed: %+v", report)
	}
}

func TestReportRepeatFixedSize(t *testing.T) {
	tests := []struct {
		name  string
		style string
		css   string
		slow  bool
	}{
		{name: "inline height", style: ` style="height: 10px"`, slow: false},
		{name: "stylesheet height", style: ` class="row"`, css: `.row { height: 10px; }`, slow: false},
		{name: "custom property is not height", style: ` style="--height: 10px"`, slow: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			head := `<link rel="stylesheet" href="base.css">`
			body := `<repeat model="rows" as="row"><div` + test.style + `>row</div></repeat>`
			writeThemeFile(t, dir, LayoutFileName, []byte(packageLayout(head, body)))
			writeThemeFile(t, dir, "base.css", []byte(test.css))
			pkg, err := LoadPackage(dir)
			if err != nil {
				t.Fatal(err)
			}
			if got := reportHas(BuildReport(pkg, nil), "repeat body has no fixed size"); got != test.slow {
				t.Fatalf("slow repeat = %v, want %v; report: %+v", got, test.slow, BuildReport(pkg, nil))
			}
		})
	}
}

func reportHas(report []Problem, text string) bool {
	for _, problem := range report {
		if strings.Contains(problem.Msg, text) {
			return true
		}
	}
	return false
}
