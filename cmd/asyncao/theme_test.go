package main

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
)

const (
	startupTestDirMode  = 0o755
	startupTestFileMode = 0o644
)

func TestBrokenThemeRefusedAtStartup(t *testing.T) {
	t.Run("saved theme", func(t *testing.T) {
		root := t.TempDir()
		writeStartupTheme(t, root, "broken", startupLayout(`<blink>broken</blink>`))
		settings := &config.Settings{ThemeName: "broken"}
		message := loadStartupTheme("", settings, []string{root}).problem
		for _, want := range []string{"layout.html", "blink", "-theme=default"} {
			if !strings.Contains(message, want) {
				t.Errorf("refusal %q does not contain %q", message, want)
			}
		}
	})
	t.Run("flag overrides saved theme", func(t *testing.T) {
		root := t.TempDir()
		writeStartupTheme(t, root, "working", startupLayout(""))
		writeStartupTheme(t, root, "broken", startupLayout(`<blink>broken</blink>`))
		settings := &config.Settings{ThemeName: "working"}
		if message := loadStartupTheme("broken", settings, []string{root}).problem; !strings.Contains(message, "-theme=default") {
			t.Fatalf("broken flag theme was not refused: %q", message)
		}
	})
	t.Run("quoted direct custom folder", func(t *testing.T) {
		root := t.TempDir()
		dir := writeStartupTheme(t, root, "broken", startupLayout(`<blink>broken</blink>`))
		settings := &config.Settings{ThemeName: "broken", ThemeDir: `"` + dir + `"`}
		if message := loadStartupTheme("", settings, nil).problem; !strings.Contains(message, "-theme=default") {
			t.Fatalf("broken direct custom theme was not refused: %q", message)
		}
	})
	t.Run("custom themes folder keeps priority", func(t *testing.T) {
		custom := t.TempDir()
		standard := t.TempDir()
		writeStartupTheme(t, custom, "picked", startupLayout(`<blink>custom is broken</blink>`))
		writeStartupTheme(t, standard, "picked", startupLayout(""))
		settings := &config.Settings{ThemeName: "picked", ThemeDir: filepath.Join(custom, theme.ThemesDirName)}
		if message := loadStartupTheme("", settings, []string{standard}).problem; !strings.Contains(message, "-theme=default") {
			t.Fatalf("standard theme hid the broken custom theme: %q", message)
		}
	})
	t.Run("old theme stays with old loader", func(t *testing.T) {
		root := t.TempDir()
		dir := filepath.Join(root, theme.ThemesDirName, "old")
		if err := os.MkdirAll(dir, startupTestDirMode); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, theme.SidecarFileName), []byte("[theme]\n"), startupTestFileMode); err != nil {
			t.Fatal(err)
		}
		settings := &config.Settings{ThemeName: "old"}
		if message := loadStartupTheme("", settings, []string{root}).problem; message != "" {
			t.Fatalf("old theme was probed as v2: %q", message)
		}
	})
}

func TestThemeFlagDoesNotSaveSetting(t *testing.T) {
	t.Run("embedded default", func(t *testing.T) {
		root := t.TempDir()
		writeStartupTheme(t, root, theme.DefaultThemeName, startupLayout(`<blink>disk default is broken</blink>`))
		settings := &config.Settings{ThemeName: "saved", ThemeDir: "custom-root"}
		beforeName, beforeDir := settings.Theme()
		if message := loadStartupTheme(theme.DefaultThemeName, settings, []string{root}).problem; message != "" {
			t.Fatalf("embedded default did not load clean: %q", message)
		}
		afterName, afterDir := settings.Theme()
		if afterName != beforeName || afterDir != beforeDir {
			t.Fatalf("flag changed saved theme from %q, %q to %q, %q", beforeName, beforeDir, afterName, afterDir)
		}
	})
	t.Run("named override", func(t *testing.T) {
		root := t.TempDir()
		writeStartupTheme(t, root, "saved", startupLayout(`<blink>saved is broken</blink>`))
		writeStartupTheme(t, root, "flagged", startupLayout(""))
		settings := &config.Settings{ThemeName: "saved"}
		if message := loadStartupTheme("flagged", settings, []string{root}).problem; message != "" {
			t.Fatalf("valid flag theme was refused: %q", message)
		}
		if name, _ := settings.Theme(); name != "saved" {
			t.Fatalf("flag changed saved theme to %q", name)
		}
	})
}

func TestThemeFlagSurvivesRestart(t *testing.T) {
	args := withThemeFlag([]string{"-master=https://servers.example/list"}, theme.DefaultThemeName)
	flags := flag.NewFlagSet("asyncao", flag.ContinueOnError)
	master := flags.String("master", "", "")
	name := flags.String("theme", "", "")
	if err := flags.Parse(args); err != nil {
		t.Fatal(err)
	}
	if *master != "https://servers.example/list" || *name != theme.DefaultThemeName {
		t.Fatalf("restart args lost settings: %v", args)
	}
}

func TestStartupThemeKeepsSelectedPackage(t *testing.T) {
	t.Run("selected v2", func(t *testing.T) {
		root := t.TempDir()
		dir := writeStartupTheme(t, root, "picked", startupLayout(""))
		result := loadStartupTheme("", &config.Settings{ThemeName: "picked"}, []string{root})
		if result.problem != "" || result.pkg == nil || result.pkg.Name != "picked" || result.dir != dir {
			t.Fatalf("selected package = %+v, want %q at %q", result, "picked", dir)
		}
	})
	t.Run("empty pick uses embedded default", func(t *testing.T) {
		root := t.TempDir()
		writeStartupTheme(t, root, theme.DefaultThemeName, startupLayout(""))
		result := loadStartupTheme("", &config.Settings{}, []string{root})
		if result.problem != "" || result.pkg == nil || result.pkg.Name != theme.DefaultThemeName || result.dir != "" {
			t.Fatalf("empty-pick package = %+v, want embedded default", result)
		}
	})
	t.Run("old theme uses embedded default for markup", func(t *testing.T) {
		root := t.TempDir()
		dir := filepath.Join(root, theme.ThemesDirName, "old")
		if err := os.MkdirAll(dir, startupTestDirMode); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, theme.SidecarFileName), []byte("[theme]\n"), startupTestFileMode); err != nil {
			t.Fatal(err)
		}
		result := loadStartupTheme("", &config.Settings{ThemeName: "old"}, []string{root})
		if result.problem != "" || result.pkg == nil || result.pkg.Name != theme.DefaultThemeName || result.dir != "" {
			t.Fatalf("transition package = %+v, want embedded default", result)
		}
	})
}

func startupLayout(body string) string {
	return `<!doctype html>
<html>
<head><title>Case</title><meta name="format" content="2"></head>
<body><screen name="about">` + body + `</screen></body>
</html>`
}

func writeStartupTheme(t *testing.T, root, name, layout string) string {
	t.Helper()
	dir := filepath.Join(root, theme.ThemesDirName, name)
	if err := os.MkdirAll(dir, startupTestDirMode); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, theme.LayoutFileName), []byte(layout), startupTestFileMode); err != nil {
		t.Fatal(err)
	}
	return dir
}
