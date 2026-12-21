//go:build screenshot

package ui

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/cache"
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/platform/host"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/scene"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
)

const (
	screenshotDefaultWidth  = 1280
	screenshotDefaultHeight = 720
	screenshotMaxDimension  = 16384
	screenshotBytesPerPixel = 4
	screenshotMiBShift      = 20
	screenshotIntBits       = 32
	screenshotDecimalBase   = 10
	screenshotDirMode       = 0o755
	screenshotOpaqueAlpha   = 255
	screenshotIdentityScale = 1
	screenshotFrameDT       = 16 * time.Millisecond
	screenshotPollGap       = time.Millisecond
	screenshotFrameCap      = 4000
	screenshotStableFrames  = 3
	screenshotEffectLead    = 100 * time.Millisecond
	screenshotDefaultOutDir = "../../_scratch/shots"
	screenshotDefaultScreen = "about"
	screenshotDefaultAt     = 500 * time.Millisecond
)

type screenshotSize struct {
	w int32
	h int32
}

type screenshotOptions struct {
	screen     string
	sizes      []screenshotSize
	scrolls    []int32
	hover      string
	at         time.Duration
	atExplicit bool
	out        string
	theme      string
}

func init() {
	// The test runner parses flags before TestScreenshot. Parse the values again into local options there.
	for _, name := range []string{"screen", "size", "scroll", "hover", "at", "out", "theme"} {
		flag.Func(name, "screenshot tool option", func(string) error { return nil })
	}
}

func TestScreenshot(t *testing.T) {
	options, err := parseScreenshotOptions(os.Args[1:])
	if err != nil {
		t.Fatal(err)
	}
	if err := runScreenshot(t, options); err != nil {
		t.Fatal(err)
	}
}

func parseScreenshotOptions(args []string) (screenshotOptions, error) {
	options := screenshotOptions{screen: screenshotDefaultScreen, out: screenshotDefaultOutDir, at: screenshotDefaultAt}
	for index := 0; index < len(args); index++ {
		name, value, hasValue := strings.Cut(strings.TrimPrefix(args[index], "-"), "=")
		switch name {
		case "screen", "size", "scroll", "hover", "at", "out", "theme":
		default:
			continue
		}
		if !hasValue {
			index++
			if index >= len(args) {
				return options, fmt.Errorf("-%s needs a value", name)
			}
			value = args[index]
		}
		var err error
		switch name {
		case "screen":
			options.screen = strings.ReplaceAll(strings.ToLower(value), "-", "_")
		case "size":
			err = parseScreenshotSizes(value, &options.sizes)
		case "scroll":
			err = parseScreenshotScrolls(value, &options.scrolls)
		case "hover":
			options.hover = value
		case "at":
			options.at, err = time.ParseDuration(value)
			options.atExplicit = true
		case "out":
			options.out = value
		case "theme":
			options.theme = value
		}
		if err != nil {
			return options, fmt.Errorf("-%s=%s: %w", name, value, err)
		}
	}
	if options.screen == "" {
		return options, fmt.Errorf("screen is empty")
	}
	if options.at < 0 {
		return options, fmt.Errorf("at must not be negative")
	}
	if len(options.sizes) == 0 {
		options.sizes = []screenshotSize{{w: screenshotDefaultWidth, h: screenshotDefaultHeight}}
	}
	if len(options.scrolls) == 0 {
		options.scrolls = []int32{0}
	}
	return options, nil
}

func parseScreenshotSizes(value string, sizes *[]screenshotSize) error {
	for _, item := range strings.Split(value, ",") {
		width, height, ok := strings.Cut(strings.ToLower(item), "x")
		if !ok {
			return fmt.Errorf("size %q is not WxH", item)
		}
		w, err := strconv.ParseInt(width, screenshotDecimalBase, screenshotIntBits)
		if err != nil {
			return err
		}
		h, err := strconv.ParseInt(height, screenshotDecimalBase, screenshotIntBits)
		if err != nil {
			return err
		}
		if w <= 0 || h <= 0 || w > screenshotMaxDimension || h > screenshotMaxDimension {
			return fmt.Errorf("size %q is outside 1..%d", item, screenshotMaxDimension)
		}
		*sizes = append(*sizes, screenshotSize{w: int32(w), h: int32(h)})
	}
	return nil
}

func parseScreenshotScrolls(value string, scrolls *[]int32) error {
	for _, item := range strings.Split(value, ",") {
		offset, err := strconv.ParseInt(item, screenshotDecimalBase, screenshotIntBits)
		if err != nil {
			return err
		}
		if offset < 0 {
			return fmt.Errorf("scroll offset %q is negative", item)
		}
		*scrolls = append(*scrolls, int32(offset))
	}
	return nil
}

func runScreenshot(t *testing.T, options screenshotOptions) error {
	dataDir := t.TempDir()
	for _, name := range []string{"APPDATA", "LOCALAPPDATA", "HOME", "XDG_CONFIG_HOME"} {
		t.Setenv(name, dataDir)
	}
	t.Setenv("SDL_VIDEODRIVER", "dummy")
	t.Setenv("SDL_AUDIODRIVER", "dummy")
	if err := sdl.Init(sdl.INIT_VIDEO | sdl.INIT_AUDIO | sdl.INIT_EVENTS); err != nil {
		return fmt.Errorf("SDL init: %w", err)
	}
	defer sdl.Quit()
	if err := ttf.Init(); err != nil {
		return fmt.Errorf("SDL_ttf init: %w", err)
	}
	defer ttf.Quit()
	uikit.EnsureWakeEvent()
	window, err := sdl.CreateWindow("AsyncAO screenshot", 0, 0, screenshotDefaultWidth, screenshotDefaultHeight, sdl.WINDOW_HIDDEN)
	if err != nil {
		return fmt.Errorf("window: %w", err)
	}
	defer window.Destroy()
	renderer, err := sdl.CreateRenderer(window, -1, sdl.RENDERER_SOFTWARE)
	if err != nil {
		return fmt.Errorf("software renderer: %w", err)
	}
	defer renderer.Destroy()
	ctx, err := uikit.NewCtx(renderer, ChatTabRank)
	if err != nil {
		return fmt.Errorf("UI context: %w", err)
	}
	defer ctx.Destroy()
	ctx.Window.Set(window)

	prefs, err := config.New(filepath.Join(dataDir, config.PrefsFileName))
	if err != nil {
		return fmt.Errorf("preferences: %w", err)
	}
	defer func() { _ = prefs.Close() }()
	prefs.Update(func(settings *config.Settings) {
		settings.UIScaleAutoOn = false
		settings.UIScalePct = uikit.DefaultScalePct
	})
	memory, err := cache.NewByteBudgetLRU[string, []byte](cache.DefaultMaxEntries, cache.DefaultT2BudgetBytes, nil)
	if err != nil {
		return fmt.Errorf("memory cache: %w", err)
	}
	disk, err := cache.NewDiskCache(filepath.Join(dataDir, "disk"), int64(prefs.Load().DiskCacheBudgetMiBVal)<<screenshotMiBShift)
	if err != nil {
		return fmt.Errorf("disk cache: %w", err)
	}
	defer disk.Close()
	store, err := render.NewTextureStoreBudget(renderer, int64(prefs.Load().TexBudgetMiB())<<screenshotMiBShift)
	if err != nil {
		return fmt.Errorf("texture store: %w", err)
	}
	defer store.Purge()
	mount := filepath.Join(dataDir, "mount")
	if err := os.MkdirAll(mount, screenshotDirMode); err != nil {
		return err
	}
	decoder := assets.NewDecoder()
	folders := assets.NewFolders()
	local := assets.NewLocalFetcher([]string{mount})
	web := assets.NewWeb(local)
	web.SetOffline(true)
	hosts := assets.NewHosts(web, filepath.Join(dataDir, "learned.json"))
	cached := assets.NewCache(memory, disk)
	results := assets.NewResults(uikit.PushWake)
	mediaManager, stopMedia := assets.NewMedia(assets.Parts{
		Prefs: prefs, Cache: cached, Folders: folders, Web: web, Hosts: hosts, Decoder: decoder, Results: results,
		Uploaded: store.ContainsAnimated, FailedLately: store.FailedRecently,
	})
	defer stopMedia()
	mixer, _ := (host.AudioDevices{}).OpenMixer()
	audio := render.NewAudio(mediaManager, results, mixer)
	defer audio.Close()
	pkg, themeDir, err := loadScreenshotTheme(options.theme)
	if err != nil {
		return err
	}
	captureTime := time.Unix(0, 0)
	frozen := false
	app, closeApp := NewAppWithMarkup(ctx, Deps{
		Prefs: prefs, Media: mediaManager, Results: results, Cache: cached, Memory: memory, Disk: disk,
		Decoder: decoder, Folders: folders, RecordingsDir: filepath.Join(dataDir, "recordings"), Web: web, Hosts: hosts,
		Store: store, Viewport: render.NewViewport(store, false), Audio: audio, GraphicsName: "software",
		Desktop: host.Desktop{}, ThemePackage: pkg,
	}, AppOptions{ThemeDir: themeDir, Offline: true, Now: func() time.Time { return captureTime }})
	defer closeApp()
	defer app.CloseWardrobe()
	defer app.CloseJukebox()
	defer app.CloseTranscript()
	app.SetPump(render.NewPump(store, results, cached, folders, app.IsLiveBase))
	app.updateChecked = true
	app.activeState().presenceInit = true
	screen, ok := screenshotScreens()[options.screen]
	if !ok {
		return fmt.Errorf("unknown screen %q", options.screen)
	}
	if screen == ScreenCourtroom {
		app.allocateTab()
		state := app.activeState()
		state.sess = courtroom.NewOfflineSession("Phoenix")
		state.room = courtroom.NewCourtroom(state.urls, app.d.Media, nil, state.sess, courtroom.NopAudio{})
		app.wireRoomCharMeta(state.room, nil)
	}
	if screen == ScreenCharSelect {
		const takenSlot = 1
		joinGivingServer(app, "Phoenix", "Maya", "Godot")
		ensureTestAsyncResult(app, &app.activeScreen().charINIres)
		app.activeState().sess.Chars[takenSlot].Taken = true
		app.activeState().room = nil
		app.activeScreen().charShowTaken = true
		app.resetWardrobeForSession()
		app.refreshWardrobeView()
	}
	app.navigation.Go(screen)
	if screen == ScreenCourtroom && app.activeState().room != nil {
		room := app.activeState().room
		room.HandleEvent(courtroom.Event{Kind: courtroom.EventMessage, Message: msgFor(0, "Witch", "The court is now in session")})
		room.SkipToIdle()
		room.Scene.Effect = scene.SceneEffect{Name: "realization", Origin: app.activeState().urls.Origin(), Visible: true, Gen: 1}
	}
	outDir, err := filepath.Abs(options.out)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(outDir, screenshotDirMode); err != nil {
		return err
	}

	draw := func(size screenshotSize) error {
		window.SetSize(size.w, size.h)
		app.BeginToolFrames(screenshotFrameDT)
		ctx.Frame.Begin(screenshotFrameDT)
		_ = renderer.SetScale(screenshotIdentityScale, screenshotIdentityScale)
		_ = renderer.SetDrawColor(0, 0, 0, screenshotOpaqueAlpha)
		_ = renderer.Clear()
		app.Frame(screenshotFrameDT, size.w, size.h)
		renderer.Submit()
		if err := renderer.Present(); err != nil {
			return err
		}
		app.DrawToolWindows()
		return nil
	}
	for _, size := range options.sizes {
		if err := waitScreenshotReady(app, screen, size, draw); err != nil {
			return err
		}
		if !frozen {
			captureTime = captureTime.Add(options.at)
			if screen == ScreenCourtroom {
				app.activeState().room.Scene.Effect.Gen++
				if err := draw(size); err != nil {
					return err
				}
				captureTime = captureTime.Add(screenshotEffectLead)
			}
			frozen = true
		}
		for _, scroll := range options.scrolls {
			if err := setScreenshotScroll(app, screen, scroll); err != nil {
				return err
			}
			if err := waitScreenshotReady(app, screen, size, draw); err != nil {
				return err
			}
			if options.hover != "" {
				if err := hoverScreenshotElement(app, screen, options.hover); err != nil {
					return err
				}
				if err := waitScreenshotReady(app, screen, size, draw); err != nil {
					return fmt.Errorf("hover draw: %w", err)
				}
			}
			path, err := writeScreenshot(renderer, outDir, options, size, scroll)
			if err != nil {
				return err
			}
			fmt.Println(path)
		}
	}
	return nil
}

func screenshotScreens() map[string]Screen {
	return map[string]Screen{
		"lobby": ScreenLobby, "char_select": ScreenCharSelect, "courtroom": ScreenCourtroom,
		"settings": ScreenSettings, "about": ScreenAbout, "server_help": ScreenServerHelp,
		"changelog": ScreenChangelog, "logs": ScreenLogs, "help": ScreenHelp,
	}
}

func loadScreenshotTheme(folder string) (*theme.Package, string, error) {
	if folder == "" {
		pkg, err := theme.LoadDefaultPackage()
		return pkg, "", err
	}
	pkg, err := theme.LoadPackage(folder)
	if err != nil {
		return nil, "", fmt.Errorf("theme: %w", err)
	}
	return pkg, folder, nil
}

func waitScreenshotReady(app *App, screen Screen, size screenshotSize, draw func(screenshotSize) error) error {
	stable := 0
	for frame := 0; frame < screenshotFrameCap; frame++ {
		if err := draw(size); err != nil {
			return fmt.Errorf("draw: %w", err)
		}
		if screenshotReady(app, screen) {
			stable++
			if stable >= screenshotStableFrames {
				return nil
			}
		} else {
			stable = 0
		}
		time.Sleep(screenshotPollGap)
	}
	return fmt.Errorf("screen %v did not become ready in %d frames", screen, screenshotFrameCap)
}

func screenshotReady(app *App, screen Screen) bool {
	markup := app.d.Markup
	if markup == nil || len(markup.pending) != 0 || len(markup.requests) != 0 || len(markup.fontResults) != 0 ||
		len(markup.screenRequests) != 0 || len(markup.screenResults) != 0 {
		return false
	}
	if app.fontRes.Busy() {
		return false
	}
	if app.emojiFontRes.Busy() || app.fallbackFontRes.Busy() || app.cjkFontRes.Busy() {
		return false
	}
	if app.themeRes != nil && app.themeRes.result.Busy() {
		return false
	}
	if screen == ScreenCourtroom && app.chatboxSkins != nil && len(app.chatboxSkins.loading) != 0 {
		return false
	}
	if screen == ScreenCourtroom && app.effectsMgr != nil && (len(app.effectsMgr.loading) != 0 || len(app.effectsMgr.rosterLoading) != 0) {
		return false
	}
	if screen == ScreenCourtroom && app.effectsMgr != nil && len(app.effectsMgr.running) == 0 {
		return false
	}
	if screen == ScreenCourtroom && app.d.Viewport != nil && app.d.Viewport.RunningEffects() == 0 {
		return false
	}
	if screen == ScreenCharSelect {
		if !app.charMarkup.ready || app.charMarkup.screen == nil || app.charMarkup.template == nil {
			return false
		}
		return !app.charMarkup.screen.Preparing(app.ctx)
	}
	if screen != ScreenAbout {
		return true
	}
	if !app.about.ready || app.about.screen == nil || app.about.template == nil {
		return false
	}
	for _, path := range markupThemeImagePaths(markup.pkg) {
		if _, ok := app.d.Store.Get(uikit.ThemeImageKey(markup.pkg.Name, path)); !ok {
			return false
		}
	}
	return !app.about.screen.Preparing(app.ctx)
}

func setScreenshotScroll(app *App, screen Screen, scroll int32) error {
	if screen == ScreenCharSelect {
		if app.charMarkup.screen == nil || !app.charMarkup.screen.SetScroll(charSelectScrollID, layout.Point{Y: float32(scroll)}) {
			return fmt.Errorf("scroll element %q is unavailable", charSelectScrollID)
		}
		return nil
	}
	if screen != ScreenAbout {
		if scroll != 0 {
			return fmt.Errorf("scroll is supported only on markup screens; %v is hand-drawn", screen)
		}
		return nil
	}
	if app.about.screen == nil || !app.about.screen.SetScroll(aboutScrollID, layout.Point{Y: float32(scroll)}) {
		return fmt.Errorf("scroll element %q is unavailable", aboutScrollID)
	}
	return nil
}

func hoverScreenshotElement(app *App, screen Screen, id string) error {
	var instance *uikit.ScreenInstance
	switch screen {
	case ScreenAbout:
		instance = app.about.screen
	case ScreenCharSelect:
		instance = app.charMarkup.screen
	default:
		return fmt.Errorf("hover by element id is supported only on markup screens")
	}
	if instance == nil {
		return fmt.Errorf("hover by element id is supported only on markup screens")
	}
	rect, ok := instance.RectForID(id)
	if !ok {
		return fmt.Errorf("hover element %q is unavailable", id)
	}
	app.HandleEvent(&sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: rect.X + rect.W/2, Y: rect.Y + rect.H/2})
	return nil
}

func writeScreenshot(renderer *sdl.Renderer, outDir string, options screenshotOptions, size screenshotSize, scroll int32) (string, error) {
	w, h, err := renderer.GetOutputSize()
	if err != nil {
		return "", err
	}
	if w != size.w || h != size.h {
		return "", fmt.Errorf("renderer output is %dx%d, want %dx%d", w, h, size.w, size.h)
	}
	pitch := int(w) * screenshotBytesPerPixel
	pixels := make([]byte, pitch*int(h))
	rect := sdl.Rect{W: w, H: h}
	if err := renderer.ReadPixels(&rect, uint32(sdl.PIXELFORMAT_ABGR8888), unsafe.Pointer(&pixels[0]), pitch); err != nil {
		return "", fmt.Errorf("read pixels: %w", err)
	}
	name := fmt.Sprintf("%s-%dx%d-%d", options.screen, w, h, scroll)
	if options.hover != "" {
		name += "-hover"
	}
	if options.atExplicit {
		name += "-" + options.at.String()
	}
	path := filepath.Join(outDir, name+".png")
	if err := writeScreenshotPNG(path, pixels, int(w), int(h), pitch); err != nil {
		return "", err
	}
	return path, nil
}
