// Command asyncao is the AsyncAO client: a maximum-performance, zero-fallback
// Attorney Online 2 client. See docs/ARCHITECTURE.md.
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/cache"
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/metrics"
	"github.com/SyntaxNyah/AsyncAO/internal/netproxy"
	"github.com/SyntaxNyah/AsyncAO/internal/network"
	"github.com/SyntaxNyah/AsyncAO/internal/platform"
	"github.com/SyntaxNyah/AsyncAO/internal/platform/host"
	"github.com/SyntaxNyah/AsyncAO/internal/platform/toast"
	"github.com/SyntaxNyah/AsyncAO/internal/presence"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/text"
	"github.com/SyntaxNyah/AsyncAO/internal/themepack"
	"github.com/SyntaxNyah/AsyncAO/internal/ui"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
	"github.com/SyntaxNyah/AsyncAO/internal/update"
)

const (
	windowTitle    = "AsyncAO"
	appID          = "io.github.SyntaxNyah.AsyncAO"
	windowWidth    = 1152
	windowHeight   = 864
	debugPprofAddr = "localhost:6060"
	maxFrameEvents = 256
	// minimizedNap paces the loop while nothing draws; the session still pumps.
	minimizedNap = 50 * time.Millisecond
	// maxFrameDelta clamps dt after a stall, so that animations don't jump; what is left out goes to NoteStall.
	maxFrameDelta       = 100 * time.Millisecond
	minimumFrameLatency = 1
)

// recordingsDir is the default recordings folder beside the executable.
func recordingsDir() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	return filepath.Join(filepath.Dir(exe), "recordings")
}

func displayFrameInterval(window *sdl.Window) time.Duration {
	index, err := window.GetDisplayIndex()
	if err != nil {
		return defaultFrameInterval
	}
	mode, err := sdl.GetCurrentDisplayMode(index)
	if err != nil {
		return defaultFrameInterval
	}
	if mode.RefreshRateNumerator > 0 && mode.RefreshRateDenominator > 0 {
		return time.Duration(float64(time.Second) * float64(mode.RefreshRateDenominator) / float64(mode.RefreshRateNumerator))
	}
	if mode.RefreshRate > 0 {
		return time.Duration(float64(time.Second) / float64(mode.RefreshRate))
	}
	return defaultFrameInterval
}

func main() {
	var (
		flagServer      = flag.String("server", "", "skip the lobby and connect to this ws:// or wss:// URL")
		flagMaster      = flag.String("master", network.DefaultMasterServerURL, "master server list endpoint")
		flagTheme       = flag.String("theme", "", "use this theme for this run; default uses the embedded default")
		flagPackTheme   = flag.String("pack-theme", "", "pack this version 2 theme folder as .aotheme and exit")
		flagPackOut     = flag.String("pack-out", "", "output path for -pack-theme; default is the folder name plus .aotheme")
		flagDebug       = flag.Bool("debug", false, "expose pprof on "+debugPprofAddr+", draw the stage layer by layer for profiling, and write the log to asyncao-debug.log")
		flagVsync       = flag.Bool("vsync", true, "use vsync presentation")
		flagSoftGPU     = flag.Bool("software-gpu", false, "draw on the CPU, for broken GPU drivers")
		flagGPURecovery = flag.Int("gpu-recovery", 0, "set by the client when it restarts after a GPU device loss: losses so far")
		flagStalled     = flag.Bool(rendererStalledFlag, false, "set by the client when it restarts on the CPU renderer after the graphics driver froze")
		flagVersion     = flag.Bool("version", false, "print the version and exit")
	)
	// Ignored: SDL's own renderer is the only one. Accepted so shortcuts that still pass -renderer=sdl start.
	_ = flag.String("renderer", "", "ignored; kept so old shortcuts still start")
	flag.Parse()

	if *flagVersion {
		fmt.Println(update.Version)
		return
	}
	if *flagPackTheme != "" {
		output := *flagPackOut
		if output == "" {
			output = filepath.Clean(*flagPackTheme) + themepack.PackExt
		}
		manifest, err := themepack.Pack(filepath.Clean(*flagPackTheme), output)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Packed %s as %s (%d files)\n", manifest.Name, output, manifest.Files)
		return
	}

	if *flagDebug {
		// A restart after a GPU loss or a frozen driver keeps the log of the run it replaces.
		defer host.LogToFile(windowTitle, *flagGPURecovery == 0 && !*flagStalled)()
		go func() {
			log.Printf("pprof listening on http://%s/debug/pprof/", debugPprofAddr)
			log.Println(http.ListenAndServe(debugPprofAddr, nil))
		}()
	}

	gpuOpts := host.GraphicsOptions{VSync: *flagVsync, ForceSoftware: *flagSoftGPU}
	app := host.App{Name: windowTitle, Version: update.Version, ID: appID}
	err := host.Main(app, platform.SystemProbe{}, func(rt *host.Runtime) error {
		return run(rt, *flagServer, *flagMaster, *flagTheme, gpuOpts, *flagGPURecovery, *flagStalled, *flagDebug, nil)
	})
	if err != nil {
		log.Fatal(err)
	}
}

// redrawLogEvery is how often --debug logs why recent frames were drawn, so a profile can be read against it.
const redrawLogEvery = 5 * time.Second

// logSamples prints the 1 Hz profiler snapshot in --debug mode.
func logSamples(p *metrics.Profiler) {
	ticker := time.NewTicker(metrics.SampleInterval)
	defer ticker.Stop()
	for range ticker.C {
		s := p.Latest()
		if s == nil {
			continue
		}
		log.Printf("heap=%dMiB sys=%dMiB gcP99=%s hitRate=%.0f%% probes=%d cached404=%d",
			s.HeapBytes>>20, s.TotalBytes>>20, s.GCPauseP99, s.CacheHitRate*100, s.Probes, s.Cached404s)
	}
}

func run(rt *host.Runtime, serverURL, masterURL, themeFlag string, gpuOpts host.GraphicsOptions, gpuRecoveries int, rendererStalled, debugMode bool, afterFirstFrame func()) error {
	vsync := gpuOpts.VSync
	// --- engine singletons (SDL-free) ---
	prefsPath, err := config.DefaultPath()
	if err != nil {
		return err
	}
	prefs, err := config.New(prefsPath)
	if err != nil {
		log.Printf("config: %v", err) // defaults already applied
	}
	// A driver that froze a frame stays unused until Settings switches it back.
	if prefs.Load().CPURenderer {
		gpuOpts.ForceSoftware = true
	}
	// Corrupt settings were renamed aside; tell the user, since release builds have no console.
	configQuarantine := prefs.Quarantine()
	defer prefs.Close()

	// The startup probe does its disk reads on the theme worker; the result channel holds one reply.
	themeSettings := prefs.Load()
	themeResult := make(chan startupTheme, startupThemeResultCap)
	go func() {
		themeResult <- loadStartupTheme(themeFlag, themeSettings, startupThemeRoots())
	}()

	t2, err := cache.NewByteBudgetLRU[string, []byte](cache.DefaultMaxEntries, cache.DefaultT2BudgetBytes, nil)
	if err != nil {
		return err
	}
	diskRoot, err := cache.DefaultDiskRoot()
	if err != nil {
		return err
	}
	if dir := prefs.Load().CacheDir(); dir != "" {
		diskRoot = cache.DiskRootIn(dir) // the player's own folder (Settings > Assets > Cache)
	}
	// Pass the cap up front so the at-open sweep enforces it (0 = unlimited).
	disk, err := cache.NewDiskCache(diskRoot, int64(prefs.Load().DiskCacheBudgetMiBVal)<<20)
	if err != nil {
		return err
	}
	defer disk.Close()

	// Resolve the proxy before anything can dial, or the earliest requests would go direct.
	sockets := netproxy.New(platform.SystemProxySettings)
	log.Printf("proxy: %s", sockets.Apply(netproxy.Mode(prefs.Load().ProxyModeVal), prefs.Load().ProxyURL, prefs.Load().ProxyBypass).Describe())

	// The 404 TTL is set at construction, so changing it needs a restart.
	client := network.NewClientNotFoundTTL(time.Duration(prefs.Load().NotFoundTTLSecVal)*time.Second, sockets)
	decoder := assets.NewDecoder()

	// --- SDL (render thread = this thread, forever) ---
	// Packet arrivals and finished decodes push this event to wake a parked loop.
	uikit.EnsureWakeEvent()

	// Start at the saved windowed size if any, else the default.
	winW, winH := int32(windowWidth), int32(windowHeight)
	if sw, sh := prefs.Load().WindowSize(); sw > 0 && sh > 0 {
		winW, winH = int32(sw), int32(sh)
	}
	window, err := rt.OpenMainWindow(host.WindowSpec{Title: windowTitle + " " + update.Current().Label(), Width: winW, Height: winH})
	if err != nil {
		return err
	}
	startup := <-themeResult
	if startup.problem != "" {
		_ = sdl.ShowErrorBox(windowTitle, startup.problem, window)
		return nil
	}
	mainWindowID, idErr := window.GetID()
	if idErr != nil {
		// 0 is no real window id, so quitting falls back to SDL_QUIT alone.
		mainWindowID = 0
	}
	// Clamp a stale saved size to the display we landed on.
	if di, err := window.GetDisplayIndex(); err == nil {
		if ub, err := sdl.GetDisplayUsableBounds(di); err == nil {
			if cw, ch := config.ClampWindowSize(int(winW), int(winH), int(ub.W), int(ub.H)); int32(cw) != winW || int32(ch) != winH {
				// Use the measured display, or the window lands on one monitor sized for another.
				pos := uikit.CenteredWindowPos(di)
				window.SetSize(int32(cw), int32(ch))
				window.SetPosition(pos, pos)
			}
		}
	}
	if prefs.Load().WindowFull {
		_ = window.SetFullscreen(sdl.WINDOW_FULLSCREEN)
	}

	// Cap textures at the stage height, which keeps the per-frame GPU scale gentle.
	const (
		stageBottomReservePx = 220 // mirrors screens.go default-courtroom chatbox reserve
		minSpriteCapPx       = 480
	)
	spriteCapBase := 0 // display-derived downscale base (0 = display unknown → no cap)
	if di, err := window.GetDisplayIndex(); err == nil {
		if db, err := sdl.GetDisplayBounds(di); err == nil && db.H > 0 {
			spriteCapBase = int(db.H) - stageBottomReservePx
			if spriteCapBase < minSpriteCapPx {
				spriteCapBase = int(db.H) // tiny display: keep full height, don't over-shrink
			}
			decoder.SetSpriteCap(spriteCapBase)
		}
	}

	graphics, err := host.OpenGraphics(window, gpuOpts)
	if err != nil {
		return err
	}
	ren := graphics.Renderer
	defer func() { _ = ren.Destroy() }()
	setPresentationVSync := func(enabled bool) (bool, error) {
		if err := ren.SetVSync(enabled); err != nil {
			return false, err
		}
		active, err := ren.VSync()
		if err == nil && active {
			if latencyErr := ren.SetMaximumFrameLatency(minimumFrameLatency); latencyErr != nil {
				log.Printf("renderer: could not limit frame latency: %v", latencyErr)
			}
		}
		return active, err
	}
	vsyncActive, _ := setPresentationVSync(vsync)
	refresh := displayFrameInterval(window)
	presentation, err := newPresentation(presentationConfig{
		d3d11:          graphics.Name == direct3D11RendererName,
		vsyncRequested: gpuOpts.VSync,
		vsyncActive:    vsyncActive,
		fullscreen:     window.GetFlags()&sdl.WINDOW_FULLSCREEN != 0,
		refresh:        refresh,
		setVSync:       setPresentationVSync,
		waitVBlank:     ren.WaitForVBlank,
	})
	if err != nil {
		log.Printf("presentation: %v", err)
	}
	pacer := newFramePacer(refresh, presentation.vsyncActive, time.Now)
	gcMeter := newRuntimeGCMeter()
	hitchLog := newHitchLogger(refresh, time.Now, func(line string) { log.Print(line) }, gcMeter.delta)
	log.Printf("renderer: %s, display %s", graphics.Name, window.PixelFormatName())
	if graphics.Software {
		log.Printf("software renderer draws into %s", graphics.Format)
	}
	gpuWatcher := host.NewGPUWatcher(gpuRecoveries, graphics.Software, time.Now)
	// A frame stuck in the driver never returns an error, so only a clock notices it; the CPU renderer is the last step.
	stalls := host.NewStallWatch(rendererStallLimit, stallCheckEvery, time.Now, func(time.Duration) {
		if !graphics.Software {
			fallBackToCPU(prefs, withThemeFlag(cpuFallbackArgs(masterURL, vsync, debugMode), themeFlag))
		}
	})
	defer stalls.Close()
	// Linear or nearest, for every texture created from now on.
	_ = ren.SetDefaultTextureScaleMode(ui.TextureScaleMode(prefs.Load().SmoothScaling))
	// macOS Retina: fold the 2x drawable into the render scale, since SetLogicalSize would break hit-testing.
	retinaScale := host.RetinaScale(ren, window)
	// Declared after ren so its texture is released first.
	var partialFrame render.PartialFrame
	defer partialFrame.Release()
	// SDL defaults to no blending, which draws every alpha fill opaque.
	_ = ren.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
	// DXT5 is used whenever the renderer can upload that format; SDL's software renderer cannot, and stays raw RGBA.
	if info, ierr := ren.GetInfo(); ierr == nil && slices.Contains(info.TextureFormats, assets.DXT5FourCC) {
		decoder.SetDXT5Compression(true)
	}

	// Applied at restart.
	store, err := render.NewTextureStoreBudget(ren, int64(prefs.Load().TexBudgetMiB())<<20)
	if err != nil {
		return err
	}
	defer store.Purge()

	// --- asset pipeline ---
	// Packages beside the executable; the UI appends them after the manual mounts, so an explicit folder wins.
	autoMounts := config.DiscoverPackages(config.ExecutableDir())
	learnedPath, err := config.LearnedPath()
	if err != nil {
		log.Printf("learned formats won't be kept: %v", err)
	}
	folders := assets.NewFolders()
	web := assets.NewWeb(client)
	hosts := assets.NewHosts(web, learnedPath)
	cached := assets.NewCache(t2, disk)
	results := assets.NewResults(uikit.PushWake)
	assetMedia, stopMedia := assets.NewMedia(assets.Parts{
		Prefs:        prefs,
		Cache:        cached,
		Folders:      folders,
		Web:          web,
		Hosts:        hosts,
		Decoder:      decoder,
		Results:      results,
		Uploaded:     store.ContainsAnimated,
		FailedLately: store.FailedRecently,
	})
	defer stopMedia()

	viewport := render.NewViewport(store, debugMode)
	mixer, err := rt.Audio.OpenMixer()
	if err != nil {
		log.Printf("audio disabled: %v", err)
	}
	audio := render.NewAudio(assetMedia, results, mixer)
	defer audio.Close()
	audio.SetVolumes(prefs.Load().AudioVolumes())

	// 1 Hz sampler: heap, GC pause p99, cache hit rate, probe counts, and drawn-frame phases.
	profiler := metrics.NewProfiler(metrics.StatsSource{
		CacheHits: func() (int64, int64) {
			s := t2.Stats()
			return s.Hits, s.Misses
		},
		NetRequests: func() (int64, int64) {
			s := client.Stats()
			return s.Requests, s.Cached404s
		},
	})
	profiler.Start()
	defer profiler.Stop()
	if debugMode {
		go logSamples(profiler)
	}

	textSystem, err := text.New()
	if err != nil {
		return fmt.Errorf("sdl_ttf: %w", err)
	}
	defer textSystem.Close()              // after every Ctx, which closes its faces first
	defer textSystem.ReleaseRenderer(ren) // before the renderer goes, so the glyph pages go with it
	uiCtx, err := uikit.NewCtx(ren, ui.ChatTabRank, textSystem)
	if err != nil {
		return err
	}
	defer uiCtx.Destroy()
	uiCtx.Window.Set(window) // modcall/case-alert taskbar flashing
	ui.SetWindowIcon(window) // window / taskbar icon = the Mayo mascot (mascot.go)

	// Enabled is checked in updatePresence, so dialing here is safe; it idles without Discord.
	pres := presence.New(config.DefaultDiscordAppID, platform.DialDiscord)
	defer pres.Close()
	toasts := toast.New(toast.App{ID: appID, Name: windowTitle, Icon: appIcon})
	defer toasts.Close()

	app, closeApp := ui.NewAppWithMarkup(uiCtx, ui.Deps{
		Profiler:         profiler,
		FrameDelta:       pacer.Delta,
		AnimationNow:     func() render.PresentedTime { return render.PresentedTime(pacer.Now()) },
		Prefs:            prefs,
		Media:            assetMedia,
		Results:          results,
		Cache:            cached,
		Memory:           t2,
		Disk:             disk,
		Client:           client,
		Decoder:          decoder,
		Folders:          folders,
		RecordingsDir:    recordingsDir(),
		Web:              web,
		Hosts:            hosts,
		Store:            store,
		Viewport:         viewport,
		Text:             textSystem,
		FlushLayers:      debugMode,
		Pump:             nil, // set below (needs app for liveness)
		Audio:            audio,
		GraphicsName:     graphics.Name,
		Desktop:          rt.Desktop,
		Sockets:          sockets,
		Capabilities:     rt.Platform.Capabilities,
		OpenWindow:       host.OpenExtraWindow,
		OpenPopup:        host.OpenPopupWindow,
		Presence:         pres,
		Toasts:           toasts,
		MasterURL:        masterURL,
		RestoreTabs:      gpuRecoveries > 0, // restarted after a GPU device loss: reopen the saved tabs
		RendererStalled:  rendererStalled,
		ConfigQuarantine: configQuarantine,
		AutoMounts:       autoMounts,
	}, ui.AppOptions{ThemeDir: startup.dir, ThemePackage: startup.pkg})
	defer closeApp()
	updateSchedulerGap := func() {
		if presentation.vsyncActive() {
			if app.Scheduler.MinGap != 0 {
				app.Scheduler.MinGap = 0
			}
			return
		}
		if app.Scheduler.MinGap != refresh {
			app.Scheduler.MinGap = refresh
		}
	}
	updateSchedulerGap()
	pump := render.NewPump(store, results, cached, folders, app.IsLiveBase)
	app.SetPump(pump)
	uiCtx.Scale.SetDeviceFactor(retinaScale) // macOS Retina: device pixel scale for text raster only (no-op off macOS)

	// Auto UI scale combines display DPI and window size, floored at 100% so a bad reading never shrinks the UI.
	// sdl.GetDisplayDPI reports a flat 96 under per-monitor-v2 awareness, hence the per-monitor query.
	app.SeedDisplayDPIScale()

	if serverURL != "" {
		app.Connect(serverURL, serverURL)
	}

	// --- main loop: fixed-cadence update + single render pass ---
	last := time.Now()
	// scheduledNap is the sleep we chose last pass. The stall guard must allow it in full,
	// or slow pacing tiers play animations in slow motion.
	scheduledNap := time.Duration(0)
	// pendingEv is the event a wait dequeued; the next pass handles it first.
	var pendingEv sdl.Event
	presentPaced := presentation.vblankActive() && !graphics.Software &&
		!app.Scheduler.Paused() && app.HasActiveFrames()
	running := true
	// recoverGPU acts on a lost device: restart, or quit when even the CPU renderer lost it.
	recoverGPU := func(recovery host.GPURecovery) {
		switch recovery {
		case host.GPUWorking:
		case host.GPUGiveUp:
			log.Printf("gpu: the CPU renderer lost its device too; quitting instead of restarting again")
			_ = sdl.ShowErrorBox(windowTitle, gpuGiveUpMessage, window)
			running = false
		default:
			app.RequestRelaunch(withThemeFlag(gpuRecoveryArgs(recovery, masterURL, gpuOpts, gpuRecoveries, debugMode), themeFlag), true)
		}
	}
	var lastRedrawLog time.Time
	missedRefreshTotal := 0
	fallbackTotal := 0
	pendingVSyncFallbacks := 0
	presentationErrorLogged := false
	logPresentationError := func(err error) {
		if err != nil && !presentationErrorLogged {
			log.Printf("presentation: %v", err)
			presentationErrorLogged = true
		}
	}
	finishPresent := func(sample metrics.FrameSample, callsStart uint64, drawn bool, inputStart time.Time, textureStart sdl.TextureStats, rasterStart uikit.RasterStats) {
		if presentation.automatic() {
			logPresentationError(presentation.SetFullscreen(window.GetFlags()&sdl.WINDOW_FULLSCREEN != 0))
		}
		updateSchedulerGap()
		presentStart := time.Now()
		presentErr := ren.Present()
		presentEnd := time.Now()
		sample.PresentWait = presentEnd.Sub(presentStart)
		sample.MissedRefreshes = countMissedRefreshes(sample.PresentWait, refresh)
		missedRefreshTotal += sample.MissedRefreshes
		sample.SDLCalls = ren.Calls() - callsStart
		pacer.Presented()
		app.NotePresentedFrame(pacer.PresentedInterval(), pacer.RefreshRate())
		recoverGPU(gpuWatcher.Observe(presentErr))
		sample.VSyncFallbacks = pendingVSyncFallbacks
		pendingVSyncFallbacks = 0
		profiler.RecordFrame(sample)
		textureEnd := ren.TextureStats
		rasterEnd := uiCtx.RasterStats()
		textResults := rasterEnd.TextResults - rasterStart.TextResults
		effectResults := rasterEnd.EffectResults - rasterStart.EffectResults
		var presentP50, presentP99 time.Duration
		if latest := profiler.Latest(); latest != nil {
			presentP50, presentP99 = latest.Frame.PresentWait.P50, latest.Frame.PresentWait.P99
		}
		mainWaits, worstWait := uiCtx.Waits.EndFrame()
		hitchLog.record(hitchFrame{
			total: presentEnd.Sub(inputStart), inputUpdate: sample.InputUpdate,
			layoutDraw: sample.LayoutDraw, submit: sample.Submit, present: sample.PresentWait,
			presentP50: presentP50, presentP99: presentP99, missedRefreshes: missedRefreshTotal, vsyncFallbacks: fallbackTotal, drawn: drawn,
			steps:           sample.Steps,
			sdlCalls:        sample.SDLCalls,
			texturesCreated: textureEnd.Created - textureStart.Created, texturesUpdated: textureEnd.Updated - textureStart.Updated,
			uploadedBytes: textureEnd.UploadedBytes - textureStart.UploadedBytes,
			rasterResults: textResults + effectResults, textRasterResults: textResults, effectRasterResults: effectResults,
			effectQueue: rasterEnd.EffectQueue, textQueue: rasterEnd.TextQueue, mainWaits: mainWaits, worstWait: worstWait, screen: app.Screen().String(),
		})
		if drawn && afterFirstFrame != nil {
			afterFirstFrame()
			afterFirstFrame = nil
		}
		if drawn && debugMode && time.Since(lastRedrawLog) >= redrawLogEvery {
			log.Printf("redraws: %s", app.RedrawSummary())
			lastRedrawLog = time.Now()
		}
		app.DrawToolWindows()
		stalls.FrameDone()
	}
	drawFrame := func(dt time.Duration, sawEvent bool, inputStart, inputEnd time.Time, callsStart uint64, textureStart sdl.TextureStats, rasterStart uikit.RasterStats) {
		buildStart := time.Now()
		// SDL's software renderer keeps the window's pixels, so a frame only the stage's animation or a playing message
		// asked for redraws that region alone.
		region, partial := sdl.Rect{}, false
		if graphics.Software && retinaScale == 1 {
			region, partial = app.PartialRedraw(sawEvent)
		}

		// Draw at logical size and let the GPU scale the frame; the kit unprojects the mouse to match.
		w, h := window.GetSize()
		app.SetAutoScaleFromWindow(w, h) // window-relative auto scale (when auto-scale is on)
		scale := float32(app.UIScale()) / 100
		_ = ren.SetScale(scale*retinaScale, scale*retinaScale)
		lw := int32(float32(w) / scale)
		lh := int32(float32(h) / scale)
		stalls.FrameStart()
		partial = partial && partialFrame.Begin(ren, region, int32(app.UIScale()), w, h)
		app.NoteRedraw(partial, sawEvent)
		if partial {
			app.Frame(dt, lw, lh)
			partialFrame.End(ren)
		} else {
			_ = ren.SetDrawColor(0, 0, 0, 255)
			_ = ren.Clear()
			app.Frame(dt, lw, lh)
		}
		buildEnd := time.Now()
		// Submit flushes the queued work Present would, so handing it to SDL is timed on its own.
		ren.Submit()
		submitEnd := time.Now()
		finishPresent(metrics.FrameSample{
			InputUpdate: inputEnd.Sub(inputStart),
			LayoutDraw:  buildEnd.Sub(buildStart),
			Submit:      submitEnd.Sub(buildEnd),
			Steps:       uiCtx.FrameSteps,
		}, callsStart, true, inputStart, textureStart, rasterStart)
	}
	presentOnly := func(inputStart, inputEnd time.Time, callsStart uint64, textureStart sdl.TextureStats, rasterStart uikit.RasterStats) {
		stalls.FrameStart()
		finishPresent(metrics.FrameSample{InputUpdate: inputEnd.Sub(inputStart), Steps: uiCtx.FrameSteps}, callsStart, false, inputStart, textureStart, rasterStart)
	}
	// nextDelta is the time since the last pass, clamped after a stall (window drag, driver freeze, sleep wake).
	nextDelta := func(now time.Time) time.Duration {
		dt := now.Sub(last)
		last = now
		if limit := scheduledNap + maxFrameDelta; dt > limit {
			app.NoteStall(dt - limit)
			dt = limit
		}
		scheduledNap = 0
		return dt
	}
	for running {
		callsStart := ren.Calls()
		if presentation.automatic() {
			logPresentationError(presentation.SetFullscreen(window.GetFlags()&sdl.WINDOW_FULLSCREEN != 0))
		}
		var workP99 time.Duration
		if presentation.needsWorkP99() && !app.Scheduler.Paused() && app.HasActiveFrames() {
			if latest := profiler.Latest(); latest != nil {
				workP99 = latest.Frame.Work.P99
			}
		}
		fallbackStarted, updateErr := presentation.Update(workP99, time.Now())
		logPresentationError(updateErr)
		if fallbackStarted {
			fallbackTotal++
			pendingVSyncFallbacks++
		}
		waitActive := presentPaced && !app.Scheduler.Paused() && app.HasActiveFrames()
		waitErr := presentation.Wait(waitActive)
		now := time.Now()
		textureStart := ren.TextureStats
		rasterStart := uiCtx.RasterStats()
		dt := nextDelta(now)
		updateSchedulerGap()
		logPresentationError(waitErr)

		sawEvent := false
		sawInput := false // any non-motion event (click, key, wheel, window)
		handleEv := func(ev sdl.Event) {
			if uikit.IsWakeEvent(ev) {
				return // a background doorbell (packet/decode), never user input
			}
			if mainWindowShouldQuit(ev, mainWindowID) {
				running = false
			}
			// What belongs to another window stays out of uiCtx and the main-window state below (see HandleToolEvent).
			if id, ok := eventWindowID(ev); ok && app.HandleToolEvent(ev, id) {
				return
			}
			mouseX, mouseY := uiCtx.Input.Mouse()
			app.HandleEvent(ev)
			if afterX, afterY := uiCtx.Input.Mouse(); isStationaryMotion(ev, mouseX == afterX && mouseY == afterY) {
				return
			}
			switch e := ev.(type) {
			case *sdl.RenderEvent:
				if e.Type == sdl.RENDER_DEVICE_RESET || e.Type == sdl.RENDER_DEVICE_LOST {
					recoverGPU(gpuWatcher.DeviceReset())
				}
			case *sdl.DropEvent:
				if e.Type == sdl.DROPFILE {
					app.HandleFileDrop(e.File)
				}
			case *sdl.WindowEvent:
				if e.Event == sdl.WINDOWEVENT_ENTER_FULLSCREEN || e.Event == sdl.WINDOWEVENT_LEAVE_FULLSCREEN {
					logPresentationError(presentation.SetFullscreen(e.Event == sdl.WINDOWEVENT_ENTER_FULLSCREEN))
					updateSchedulerGap()
				}
				// DISPLAY_CHANGED is exact; MOVED covers SDL builds without it.
				if e.Event == sdl.WINDOWEVENT_DISPLAY_CHANGED || e.Event == sdl.WINDOWEVENT_MOVED {
					app.NoteDisplayChanged()
				}
				// The user may have changed files in another program: recheck the theme catalog.
				if e.Event == sdl.WINDOWEVENT_FOCUS_GAINED {
					app.NoteFocusGained()
				}
				if e.Event == sdl.WINDOWEVENT_FOCUS_LOST {
					app.NoteFocusLost()
				}
			}
			sawEvent = true
			if _, motion := ev.(*sdl.MouseMotionEvent); !motion {
				sawInput = true
			}
		}
		// Collect first, then reset the input snapshot and dispatch immediately before update/layout. Events beyond the
		// named cap stay in SDL's queue for the next refresh instead of growing an unbounded Go queue.
		var events [maxFrameEvents]sdl.Event
		eventCount := 0
		if pendingEv != nil {
			events[eventCount] = pendingEv
			eventCount++
			pendingEv = nil
		}
		for eventCount < len(events) {
			ev := sdl.PollEvent()
			if ev == nil {
				break
			}
			events[eventCount] = ev
			eventCount++
		}
		// Frame.Begin resets the input snapshot Input.HandleEvent fills, so it must run before dispatch.
		app.BeginToolFrames(pacer.Delta())
		uiCtx.Frame.Begin(pacer.Delta())
		for index := 0; index < eventCount; index++ {
			handleEv(events[index])
		}
		// Real input restores full rate; bare motion only gets a short grace.
		if sawInput {
			app.NoteInput()
		} else if sawEvent {
			app.NoteMotion()
		}

		if window.GetFlags()&sdl.WINDOW_MINIMIZED != 0 {
			presentPaced = false
			app.Background(dt) // keep the session alive, draw nothing
			app.DrawToolWindows()
			nap := min(minimizedNap, app.MaxSleep())
			scheduledNap = nap
			// Interruptible, so restoring the window redraws at once.
			if ev := sdl.WaitEventTimeout(int(nap / time.Millisecond)); ev != nil {
				pendingEv = ev
			}
			continue
		}

		focused := window.GetFlags()&sdl.WINDOW_INPUT_FOCUS != 0 || app.ToolWindowFocused()
		// An event always draws, whatever the cap: its input is gone with the pass.
		draws := sawEvent || app.Scheduler.Due(now) != 0
		inputEnd := time.Now()
		switch {
		case draws:
			drawFrame(dt, sawEvent, now, inputEnd, callsStart, textureStart, rasterStart)
			// A click's state change only appears on the next frame, so ask for one.
			if sawInput {
				app.NoteInteraction()
			}
		case presentPaced:
			// Presentation paces this pass; Background keeps its clock and session work moving.
			app.Background(dt)
			presentOnly(now, inputEnd, callsStart, textureStart, rasterStart)
		default:
			app.Background(dt)
			app.DrawToolWindows() // they go on while the main one has nothing new
		}
		app.RequestFrames(now, focused)
		presentPaced = presentation.presentPaced() &&
			!graphics.Software && !app.Scheduler.Paused() && app.HasActiveFrames()

		// The cap: no event is read, as it would have to draw at once. But a message goes on in time under any cap.
		if draws && !presentPaced {
			for nap := app.Scheduler.UntilAllowed(time.Now()); nap > 0; nap = app.Scheduler.UntilAllowed(time.Now()) {
				part := min(nap, app.UntilPhaseEnd())
				scheduledNap += part
				time.Sleep(part)
				if part < nap {
					app.Background(nextDelta(time.Now()))
				}
			}
		}
		// Then until something is due; an event or a wake ends it. Active vsync frames and the vblank wait skip this wait.
		wait := app.Scheduler.Sleep(time.Now(), app.MaxSleep())
		if pacer.ShouldSleep(presentPaced) && !(presentation.vblankActive() && presentPaced) {
			scheduledNap += wait
			if ms := int(wait / time.Millisecond); ms > 0 {
				pendingEv = sdl.WaitEventTimeout(ms)
			} else {
				time.Sleep(wait) // too short for SDL, which waits whole milliseconds
			}
		}
		app.Scheduler.Woke()
	}

	app.RememberOpenTabs() // restore-on-launch: snapshot tabs before the final flush (no-op when off)
	app.CloseTranscript()  // flush + close the detailed-log file (no-op when off/unopened)
	app.CloseJukebox()     // flush the global music library (no-op until loaded)
	app.CloseWardrobe()    // and the saved characters
	app.CloseAsync()       // cancel background loads and give them a moment to return
	_ = prefs.SaveNow()
	if args, ok := app.RelaunchRequest(); ok {
		rt.RelaunchAfterExit(args)
	}
	return nil
}
