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
	services.Reload()
	waitMarkupReload(t, services, func() bool { return markupReportContains(services.TakeReport(), "unknown element") })
	compile()
	if template == nil || len(problems) != 0 {
		t.Fatalf("broken reload replaced the last good tree: %v, %+v", template, problems)
	}

	writeMarkupReloadLayout(t, dir, markupReloadLayout("settings", ""))
	services.Reload()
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
