package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	markupReloadTestDirMode  = 0o755
	markupReloadTestFileMode = 0o644
	markupReloadTestWait     = 5 * time.Second
	markupReloadTestGap      = time.Millisecond
)

func TestReloadKeepsLastGoodTree(t *testing.T) {
	dir := t.TempDir()
	writeMarkupReloadLayout(t, dir, markupReloadLayout("about", "<div>good</div>"))
	pkg, err := theme.LoadPackage(dir)
	if err != nil {
		t.Fatal(err)
	}
	services := NewMarkupServices(nil, nil, nil, nil, pkg, dir, 0, false, nil)
	defer services.Close()
	registry, err := uikit.NewBindings()
	if err != nil {
		t.Fatal(err)
	}
	var template *uikit.ScreenTemplate
	var problems []theme.Problem
	compiled := false
	compile := func() {
		compiled = false
		template = nil
		problems = nil
		services.CompileScreen("about", registry, func(next *uikit.ScreenTemplate, nextProblems []theme.Problem) {
			template = next
			problems = nextProblems
			compiled = true
		})
		waitMarkupReload(t, services, func() bool { return compiled })
	}
	compile()
	if template == nil || len(problems) != 0 {
		t.Fatalf("initial compile = %v, %+v", template, problems)
	}

	writeMarkupReloadLayout(t, dir, markupReloadLayout("about", "<blink>broken</blink>"))
	services.Install(services.LoadPackage())
	waitMarkupReload(t, services, func() bool { return markupReportContains(services.TakeReport(), "unknown element") })
	compile()
	if template == nil || len(problems) != 0 {
		t.Fatalf("broken reload replaced the last good tree: %v, %+v", template, problems)
	}

	writeMarkupReloadLayout(t, dir, markupReloadLayout("settings", ""))
	services.Install(services.LoadPackage())
	waitMarkupReload(t, services, func() bool { return markupReportContains(services.TakeReport(), "screen is not in the theme: about") })
	compile()
	if !markupProblemsContain(problems, "screen not found: about") {
		t.Fatalf("good reload did not swap the tree: %+v", problems)
	}
}

func markupReloadLayout(screen, body string) string {
	return `<!doctype html><html><head><title>Reload</title><meta name="format" content="2"></head><body><screen name="` + screen + `">` + body + `</screen></body></html>`
}

func writeMarkupReloadLayout(t *testing.T, dir, layout string) {
	t.Helper()
	if err := os.MkdirAll(dir, markupReloadTestDirMode); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, theme.LayoutFileName), []byte(layout), markupReloadTestFileMode); err != nil {
		t.Fatal(err)
	}
}

func waitMarkupReload(t *testing.T, services *MarkupServices, done func() bool) {
	t.Helper()
	deadline := time.Now().Add(markupReloadTestWait)
	for !done() {
		if time.Now().After(deadline) {
			t.Fatalf("reload did not finish; report: %v", services.TakeReport())
		}
		services.Poll()
		time.Sleep(markupReloadTestGap)
	}
	services.Poll()
}

func markupReportContains(lines []string, text string) bool {
	for _, line := range lines {
		if strings.Contains(line, text) {
			return true
		}
	}
	return false
}

func markupProblemsContain(problems []theme.Problem, text string) bool {
	for _, problem := range problems {
		if strings.Contains(problem.Msg, text) {
			return true
		}
	}
	return false
}

func TestOneReloadIsOneGenerationForBothFormats(t *testing.T) {
	fixture := newChatboxRuntimeFixture(t)
	defer fixture.cleanup()
	app, services := fixture.app, fixture.services
	pkgBefore, appliedBefore, generationBefore := services.Package(), app.themeAppliedGen, services.generation
	app.applyThemeAsync()
	deadline := time.Now().Add(markupReloadTestWait)
	for app.themeAppliedGen == appliedBefore {
		if time.Now().After(deadline) {
			t.Fatal("the reload never landed")
		}
		app.pollThemeApply()
		time.Sleep(markupReloadTestGap)
	}
	if app.themeAppliedGen != appliedBefore+1 || services.generation != generationBefore+1 {
		t.Fatalf("one reload gave INI generation %d and package generation %d, want one each", app.themeAppliedGen-appliedBefore, services.generation-generationBefore)
	}
	if services.Package() == pkgBefore || app.d.Markup.Package() != services.Package() {
		t.Fatal("the package did not change in the same frame as the INI tables")
	}
	if app.skins().defaultDocument(fixture.pane) == fixture.doc {
		t.Fatal("the chatbox kept the old generation's document after the reload")
	}
	app.pollThemeApply()
	if app.themeAppliedGen != appliedBefore+1 || services.generation != generationBefore+1 {
		t.Fatal("a second poll landed another generation")
	}
}
