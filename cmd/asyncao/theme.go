package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/platform"
	"github.com/SyntaxNyah/AsyncAO/internal/safepath"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
)

const (
	startupThemeResultCap = 1
	startupThemeRootCap   = 2
	startupThemeHint      = "Start AsyncAO with -theme=default to use the embedded default theme."
)

// startupTheme is the selected markup package and the refusal a broken v2 theme produces.
type startupTheme struct {
	pkg     *theme.Package
	dir     string
	problem string
}

// loadStartupTheme keeps the selected v2 package. Older and missing themes use the embedded default for markup screens.
func loadStartupTheme(flagName string, settings *config.Settings, roots []string) startupTheme {
	name, customRoot := settings.Theme()
	if flagName != theme.DefaultThemeName {
		if flagName != "" {
			name = flagName
		}
		if name != "" && name != "." && !safepath.UnsafeRel(name) && !strings.ContainsAny(name, `/\`) {
			if dir := findStartupThemeDir(name, customRoot, roots); dir != "" {
				pkg, err := theme.LoadPackage(dir)
				return startupTheme{pkg: pkg, dir: dir, problem: refusedThemeMessage(name, pkg, err)}
			}
		}
	}
	pkg, err := theme.LoadDefaultPackage()
	return startupTheme{pkg: pkg, problem: refusedThemeMessage(theme.DefaultThemeName, pkg, err)}
}

func refusedThemeMessage(name string, pkg *theme.Package, err error) string {
	if err == nil {
		return ""
	}
	var message strings.Builder
	fmt.Fprintf(&message, "Theme %q could not be loaded.\n\n", name)
	wroteProblem := false
	if pkg != nil {
		for _, problem := range pkg.Problems {
			fmt.Fprintf(&message, "%s:%d:%d: %s\n", problem.Pos.File, problem.Pos.Line, problem.Pos.Col, problem.Msg)
			wroteProblem = true
		}
	}
	if !wroteProblem {
		message.WriteString(err.Error())
		message.WriteByte('\n')
	}
	message.WriteByte('\n')
	message.WriteString(startupThemeHint)
	return message.String()
}

func findStartupThemeDir(name, customRoot string, roots []string) string {
	directRoot := cleanStartupThemeRoot(customRoot)
	if directRoot != "" && filepath.Base(directRoot) == name {
		if dir, ok := startupV2ThemeDir(directRoot); ok {
			return dir
		}
	}
	roots = startupThemeRootsWithCustom(startupThemeSearchRoot(directRoot), roots)
	for _, root := range roots {
		if dir, ok := startupV2ThemeDir(filepath.Join(root, theme.ThemesDirName, name)); ok {
			return dir
		}
	}
	for _, root := range roots {
		if dir, ok := startupV2ThemeDir(filepath.Join(root, name)); ok {
			return dir
		}
	}
	return ""
}

func startupV2ThemeDir(dir string) (string, bool) {
	_, err := os.Lstat(filepath.Join(dir, theme.LayoutFileName))
	if err == nil || !errors.Is(err, os.ErrNotExist) {
		return dir, true
	}
	return "", false
}

func cleanStartupThemeRoot(root string) string {
	root = strings.Trim(strings.TrimSpace(root), `"'`)
	if root == "" {
		return ""
	}
	return filepath.Clean(root)
}

func startupThemeSearchRoot(root string) string {
	if root == "" {
		return ""
	}
	if strings.EqualFold(filepath.Base(root), theme.ThemesDirName) {
		return filepath.Dir(root)
	}
	for _, file := range []string{theme.LayoutFileName, theme.SidecarFileName, theme.DesignFileName, theme.FontsFileName, theme.SoundsFileName} {
		if _, err := os.Lstat(filepath.Join(root, file)); err == nil {
			return filepath.Dir(root)
		}
	}
	return root
}

func startupThemeRootsWithCustom(customRoot string, roots []string) []string {
	out := make([]string, 0, len(roots)+1)
	add := func(root string) {
		root = cleanStartupThemeRoot(root)
		if root == "" {
			return
		}
		for _, existing := range out {
			if platform.SamePath(existing, root) {
				return
			}
		}
		out = append(out, root)
	}
	add(customRoot)
	for _, root := range roots {
		add(root)
	}
	return out
}

func startupThemeRoots() []string {
	roots := make([]string, 0, startupThemeRootCap)
	if exeDir := config.ExecutableDir(); exeDir != "" {
		roots = append(roots, exeDir)
	}
	if base, err := config.ConfigBaseDir(); err == nil && base != "" {
		roots = startupThemeRootsWithCustom(base, roots)
	}
	return roots
}

func withThemeFlag(args []string, name string) []string {
	if name == "" {
		return args
	}
	return append(args, "-theme="+name)
}
