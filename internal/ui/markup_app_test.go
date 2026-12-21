package ui

import (
	"fmt"
	"github.com/SyntaxNyah/AsyncAO/internal/text"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	markupAppHelperEnv     = "ASYNC_AO_MARKUP_APP_HELPER"
	markupAppHelperDirEnv  = "ASYNC_AO_MARKUP_APP_DIR"
	markupAppHelperEnabled = "1"
	markupAppHelperFailure = 1
	markupAppInvalidMaster = "://invalid"
	markupAppHelperSuccess = "markup app ok"
)

// TestMarkupPackageReachesApp runs NewApp in a fresh process so its startup reads stay inside a temporary config dir.
func TestMarkupPackageReachesApp(t *testing.T) {
	if os.Getenv(markupAppHelperEnv) == markupAppHelperEnabled {
		runMarkupAppHelper()
		return
	}
	dir := t.TempDir()
	command := exec.Command(os.Args[0], "-test.run=^TestMarkupPackageReachesApp$")
	command.Env = append(os.Environ(),
		markupAppHelperEnv+"="+markupAppHelperEnabled,
		markupAppHelperDirEnv+"="+dir,
		"APPDATA="+dir,
		"LOCALAPPDATA="+dir,
		"HOME="+dir,
		"XDG_CONFIG_HOME="+dir,
		"SDL_VIDEODRIVER=dummy",
	)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("NewApp helper: %v\n%s", err, output)
	}
	if !strings.Contains(string(output), markupAppHelperSuccess) {
		t.Fatalf("NewApp helper did not run: %s", output)
	}
}

func TestNewAppRequiresFontDatabase(t *testing.T) {
	defer func() {
		recovered := recover()
		if recovered == nil {
			t.Fatal("NewApp accepted a nil FontDatabase")
		}
		if !strings.Contains(fmt.Sprint(recovered), "Deps.FontDatabase") {
			t.Fatalf("NewApp panic = %v, want the missing FontDatabase dependency", recovered)
		}
	}()
	NewApp(nil, Deps{})
}

func runMarkupAppHelper() {
	dir := os.Getenv(markupAppHelperDirEnv)
	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		markupAppHelperFail("SDL: %v", err)
	}
	if err := ttf.Init(); err != nil {
		markupAppHelperFail("SDL_ttf: %v", err)
	}
	window, err := sdl.CreateWindow("markup app test", 0, 0, markupTestWindowW, markupTestWindowH, sdl.WINDOW_HIDDEN)
	if err != nil {
		markupAppHelperFail("window: %v", err)
	}
	renderer, err := sdl.CreateRenderer(window, -1, sdl.RENDERER_SOFTWARE)
	if err != nil {
		markupAppHelperFail("renderer: %v", err)
	}
	textSystem, err := text.New()
	if err != nil {
		markupAppHelperFail("text: %v", err)
	}
	defer textSystem.Close()
	ctx, err := uikit.NewCtx(renderer, nil, textSystem)
	if err != nil {
		markupAppHelperFail("kit: %v", err)
	}
	prefs, err := config.New(filepath.Join(dir, "prefs.json"))
	if err != nil {
		markupAppHelperFail("preferences: %v", err)
	}
	pkg := &theme.Package{Name: "fixture"}
	db := uikit.NewFontDatabase()
	images := uikit.NewTextureImages(nil, nil)
	markup := NewMarkupServices(ctx, db, nil, images, pkg, "", 0, false, nil)
	app := NewApp(ctx, Deps{
		Prefs: prefs, MasterURL: markupAppInvalidMaster, FontDatabase: db,
		ThemeImages: images, Markup: markup,
	})
	if app.d.ThemeImages != images || app.d.Markup != markup || app.d.FontDatabase != db {
		markupAppHelperFail("NewApp did not retain the markup package and services")
	}
	fmt.Fprintln(os.Stdout, markupAppHelperSuccess)
	os.Exit(0)
}

func markupAppHelperFail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(markupAppHelperFailure)
}
