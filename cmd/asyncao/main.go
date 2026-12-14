// Command asyncao is the AsyncAO client: a maximum-performance, zero-fallback
// Attorney Online 2 client. See docs/ARCHITECTURE.md.
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"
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
	"github.com/SyntaxNyah/AsyncAO/internal/ui"
	"github.com/SyntaxNyah/AsyncAO/internal/update"
)

const (
	windowTitle    = "AsyncAO"
	appID          = "io.github.SyntaxNyah.AsyncAO"
	windowWidth    = 1152
	windowHeight   = 864
	frameCap       = 16667 * time.Microsecond // ~60 FPS when vsync is off
	debugPprofAddr = "localhost:6060"
	// minimizedNap paces the loop while nothing draws; the session still pumps.
	minimizedNap = 50 * time.Millisecond
	// maxFrameDelta clamps dt after a stall so the typewriter and blips don't burst.
	maxFrameDelta = 100 * time.Millisecond
)

func main() {
	var (
		flagServer      = flag.String("server", "", "skip the lobby and connect to this ws:// or wss:// URL")
		flagMaster      = flag.String("master", network.DefaultMasterServerURL, "master server list endpoint")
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
		return run(rt, *flagServer, *flagMaster, gpuOpts, *flagGPURecovery, *flagStalled, *flagDebug)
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

func run(rt *host.Runtime, serverURL, masterURL string, gpuOpts host.GraphicsOptions, gpuRecoveries int, rendererStalled, debugMode bool) error {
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
	client.SetAssetOrigin(prefs.Load().AssetOrigin) // power-user Origin/CORS override for asset streaming
	client.SetAdaptiveLatencyMultiple(prefs.Load().AdaptiveLatMultipleVal)
	decoder := assets.NewDecoder()
	decoder.SetAnimatedBudgetMiB(prefs.Load().AnimatedBudgetMiB())
	decoder.SetAnimatedDecodeConcurrency(prefs.Load().AnimDecodeConcurrency())

	// --- SDL (render thread = this thread, forever) ---
	// Packet arrivals and finished decodes push this event to wake a parked loop.
	ui.EnsureWakeEvent()

	// Start at the saved windowed size if any, else the default.
	winW, winH := int32(windowWidth), int32(windowHeight)
	if sw, sh := prefs.Load().WindowSize(); sw > 0 && sh > 0 {
		winW, winH = int32(sw), int32(sh)
	}
	window, err := rt.OpenMainWindow(host.WindowSpec{Title: windowTitle + " " + update.Current().Label(), Width: winW, Height: winH})
	if err != nil {
		return err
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
				pos := ui.CenteredWindowPos(di)
				window.SetSize(int32(cw), int32(ch))
				window.SetPosition(pos, pos)
			}
		}
	}
	if prefs.Load().WindowFull {
		_ = window.SetFullscreen(sdl.WINDOW_FULLSCREEN_DESKTOP)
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
			// config.EffectiveSpriteCap applies the user's downscale override to this base.
			decoder.SetSpriteCap(config.EffectiveSpriteCap(spriteCapBase, prefs.Load().SpriteDownscaleOff, prefs.Load().SpriteDownscalePctVal))
			decoder.SetAnimatedSpriteCap(prefs.Load().AnimatedSpriteCapPxVal)
		}
	}

	graphics, err := host.OpenGraphics(window, gpuOpts)
	if err != nil {
		return err
	}
	ren := graphics.Renderer
	defer func() { _ = ren.Destroy() }()
	log.Printf("renderer: %s, display %s", graphics.Name, window.PixelFormatName())
	if graphics.Software {
		log.Printf("software renderer draws into %s", graphics.Format)
	}
	gpuWatcher := host.NewGPUWatcher(gpuRecoveries, graphics.Software, time.Now)
	// A frame stuck in the driver never returns an error, so only a clock notices it; the CPU renderer is the last step.
	stalls := host.NewStallWatch(rendererStallLimit, stallCheckEvery, time.Now, func(time.Duration) {
		if !graphics.Software {
			fallBackToCPU(prefs, cpuFallbackArgs(masterURL, vsync, debugMode))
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

	// Only compress to formats this renderer can upload; the software fallback cannot.
	texCompressMode := assets.CompressOff
	if mode := prefs.TexCompression(); mode != config.TexCompressOff {
		if info, err := ren.GetInfo(); err == nil {
			dxt5 := slices.Contains(info.TextureFormats, assets.DXT5FourCC)
			dxt1 := slices.Contains(info.TextureFormats, assets.DXT1FourCC)
			switch {
			case mode == config.TexCompressDXT5 && dxt5:
				texCompressMode = assets.CompressDXT5
			case mode == config.TexCompressDXT1 && dxt1:
				texCompressMode = assets.CompressDXT1
			}
		}
	}
	decoder.SetTextureCompression(texCompressMode)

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
	results := assets.NewResults(ui.PushWake)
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

	// 1 Hz sampler: heap, GC pause p99, cache hit rate, probe counts.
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

	uiCtx, err := ui.NewCtx(ren)
	if err != nil {
		return err
	}
	defer uiCtx.Destroy()
	uiCtx.SetWindow(window) // modcall/case-alert taskbar flashing
	// preview stays closed, at no cost, until the user pops it out.
	preview := render.NewPreviewWindow(host.OpenExtraWindow)
	defer preview.Close()
	ui.SetWindowIcon(window) // window / taskbar icon = the Mayo mascot (mascot.go)

	// Enabled is checked in updatePresence, so dialing here is safe; it idles without Discord.
	pres := presence.New(config.DefaultDiscordAppID, platform.DialDiscord)
	defer pres.Close()
	toasts := toast.New(toast.App{ID: appID, Name: windowTitle, Icon: appIcon})
	defer toasts.Close()

	app := ui.NewApp(uiCtx, ui.Deps{
		Profiler:         profiler,
		Prefs:            prefs,
		Media:            assetMedia,
		Results:          results,
		Cache:            cached,
		Memory:           t2,
		Disk:             disk,
		Client:           client,
		Decoder:          decoder,
		Folders:          folders,
		Web:              web,
		Hosts:            hosts,
		Store:            store,
		Viewport:         viewport,
		FlushLayers:      debugMode,
		Pump:             nil, // set below (needs app for liveness)
		Audio:            audio,
		GraphicsName:     graphics.Name,
		Desktop:          rt.Desktop,
		Sockets:          sockets,
		Capabilities:     rt.Platform.Capabilities,
		Preview:          preview,
		OpenWindow:       host.OpenExtraWindow,
		Presence:         pres,
		Toasts:           toasts,
		MasterURL:        masterURL,
		RestoreTabs:      gpuRecoveries > 0, // restarted after a GPU device loss: reopen the saved tabs
		RendererStalled:  rendererStalled,
		ConfigQuarantine: configQuarantine,
		AutoMounts:       autoMounts,
	})
	defer app.CloseToolWindows()
	pump := render.NewPump(store, results, cached, folders, app.IsLiveBase)
	app.SetPump(pump)
	app.SetSpriteCapBase(spriteCapBase)     // the Settings downscale sliders re-derive the cap from this live
	uiCtx.SetDeviceScaleFactor(retinaScale) // macOS Retina: device pixel scale for text raster only (no-op off macOS)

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
			app.RequestRelaunch(gpuRecoveryArgs(recovery, masterURL, gpuOpts, gpuRecoveries, debugMode), true)
		}
	}
	// The windows besides the main one keep going while it is minimized or has nothing new.
	drawOtherWindows := func() {
		app.DrawToolWindows()
		app.AdvanceDetachedPreview()
		preview.Present()
	}
	var lastRedrawLog time.Time
	for running {
		now := time.Now()
		dt := now.Sub(last)
		last = now
		// Clamp a stall (window drag, driver freeze, sleep wake) so the typewriter doesn't burst.
		if limit := scheduledNap + maxFrameDelta; dt > limit {
			dt = limit
		}
		scheduledNap = 0

		// BeginFrame resets the input snapshot HandleEvent fills, so it must run first.
		app.BeginToolFrames(dt)
		uiCtx.BeginFrame(dt)
		sawEvent := false
		sawInput := false // any non-motion event (click, key, wheel, window)
		handleEv := func(ev sdl.Event) {
			if ui.IsWakeEvent(ev) {
				return // a background doorbell (packet/decode), never user input
			}
			if mainWindowShouldQuit(ev, mainWindowID) {
				running = false
			}
			// What belongs to another window stays out of uiCtx and the main-window state below (see dispatchEvent).
			if id, ok := eventWindowID(ev); ok && app.HandleToolEvent(ev, id) {
				return
			}
			if dispatchEvent(ev, uiCtx, preview) {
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
		if pendingEv != nil {
			handleEv(pendingEv)
			pendingEv = nil
		}
		for ev := sdl.PollEvent(); ev != nil; ev = sdl.PollEvent() {
			handleEv(ev)
		}
		// Real input restores full rate; bare motion only gets a short grace.
		if sawInput {
			app.NoteInput()
		} else if sawEvent {
			app.NoteMotion()
		}

		if window.GetFlags()&sdl.WINDOW_MINIMIZED != 0 {
			app.Background(dt) // keep the session alive, draw nothing
			// The preview is its own OS window and must keep animating while this one is minimized.
			drawOtherWindows()
			nap := minimizedNap
			// Don't freeze an animating preview for the whole nap.
			if wakeCap := app.PreviewAnimWakeCap(); wakeCap > 0 && nap > wakeCap {
				nap = wakeCap
			}
			if wakeCap := app.ToolWakeCap(); wakeCap > 0 && nap > wakeCap {
				nap = wakeCap
			}
			scheduledNap = nap
			// Interruptible, so restoring the window redraws at once.
			if ev := sdl.WaitEventTimeout(int(nap / time.Millisecond)); ev != nil {
				pendingEv = ev
			}
			continue
		}

		// Nothing new to show: skip render and present, and keep the session pumping.
		focused := window.GetFlags()&sdl.WINDOW_INPUT_FOCUS != 0 || app.ToolWindowFocused()
		// Limiter off: render every pass and let vsync pace.
		limiterOff := prefs.Load().DisableFrameLimiter
		if !limiterOff && app.SkipFrame(focused, sawEvent) {
			app.Background(dt)
			// Keep the preview animating on passes the main window skips.
			drawOtherWindows()
			// Background may have produced work: render it. Otherwise wait for input, a wake or a deadline.
			if app.RenderNeeded() && !app.RenderSuppressed(focused) {
				continue
			}
			wait, renderDue := app.NextWakeDelay(focused)
			// Only shortens the wait; it never forces a main-window redraw.
			if wakeCap := app.PreviewAnimWakeCap(); wakeCap > 0 && wait > wakeCap {
				wait = wakeCap
			}
			if wakeCap := app.ToolWakeCap(); wakeCap > 0 && wait > wakeCap {
				wait, renderDue = wakeCap, false
			}
			scheduledNap = wait
			if ev := sdl.WaitEventTimeout(int(wait / time.Millisecond)); ev != nil {
				pendingEv = ev
			} else if renderDue {
				app.NoteDeadline() // a real deadline is due — draw one frame for it
			}
			continue
		}

		// SDL's software renderer keeps the window's pixels, so a frame only the stage's animation or a playing message
		// asked for redraws that region alone.
		region, partial := sdl.Rect{}, false
		if graphics.Software && !limiterOff && retinaScale == 1 {
			region, partial = app.PartialRedraw(focused, sawEvent)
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
		app.NoteRedraw(partial, focused, sawEvent)
		if partial {
			app.Frame(dt, lw, lh)
			partialFrame.End(ren)
		} else {
			_ = ren.SetDrawColor(0, 0, 0, 255)
			_ = ren.Clear()
			app.Frame(dt, lw, lh)
		}
		recoverGPU(gpuWatcher.Observe(ren.Present()))
		if debugMode && now.Sub(lastRedrawLog) >= redrawLogEvery {
			log.Printf("redraws: %s", app.RedrawSummary())
			lastRedrawLog = now
		}
		app.DrawToolWindows()
		preview.Present()
		stalls.FrameDone()
		// A click's state change only appears on the next frame, so force one.
		if sawInput {
			app.NoteInteraction()
		}

		// vsync can't be the throttle: it follows the panel's rate, and some windowed presents don't block.
		pace := app.FramePace(focused)
		hardCap := app.HardCapBudget(focused)
		if limiterOff {
			pace, hardCap = 0, 0 // #5 bypass: no adaptive cap AND no ceiling — vsync paces the presents
		}
		if !vsync {
			if pace == 0 || pace > frameCap {
				pace = frameCap // -vsync=false keeps at least its old 60 fps sleep (bypass included)
			}
			if hardCap == 0 || hardCap > frameCap {
				hardCap = frameCap
			}
		}
		elapsed := time.Since(now)
		budget := pace
		if hardCap > budget {
			budget = hardCap // unfocused: the ceiling can be slower than the tier
		}
		if nap := budget - elapsed; nap > 0 {
			scheduledNap = nap // total intended sleep — the stall guard must allow it in full
		}
		// While a message types, advance the room and blips in fine steps through the sleep, or a low
		// frame cap fires a whole period of blips at once. The hard cap stays uninterruptible.
		audioPace := !limiterOff && app.AudioPaceActive(budget)
		// fineAdvance sleeps total in audio-sized steps; only the surplus tier yields to input.
		fineAdvance := func(total time.Duration, interruptible bool) {
			end := time.Now().Add(total)
			for {
				rem := time.Until(end)
				if rem <= 0 {
					return
				}
				step := app.AudioFineTick()
				if step > rem {
					step = rem
				}
				app.Background(step)      // advance room + audio at the fine cadence, no draw
				app.MarkRoomPreAdvanced() // the next Frame draws the advanced room without re-advancing it
				if interruptible {
					if ev := sdl.WaitEventTimeout(int(step / time.Millisecond)); ev != nil {
						pendingEv = ev // input / background wake: render the next frame now
						return
					}
				} else {
					time.Sleep(step)
				}
			}
		}
		// The ceiling, uninterruptibly: nothing renders faster than the cap.
		if s := hardCap - elapsed; s > 0 {
			if audioPace {
				fineAdvance(s, false) // cap floor preserved; audio still advances finely
			} else {
				time.Sleep(s)
			}
		}
		// Surplus beyond the cap: input or a wake renders at once.
		if pace > hardCap {
			if sleep := pace - time.Since(now); sleep > 0 {
				switch {
				case audioPace:
					fineAdvance(sleep, true)
				default:
					if ev := sdl.WaitEventTimeout(int(sleep / time.Millisecond)); ev != nil {
						pendingEv = ev
					}
				}
			}
		}
	}

	app.RememberOpenTabs() // restore-on-launch: snapshot tabs before the final flush (no-op when off)
	app.CloseTranscript()  // flush + close the detailed-log file (no-op when off/unopened)
	app.CloseJukebox()     // flush the global music library (no-op until loaded)
	app.CloseWardrobe()    // and the saved characters
	_ = prefs.SaveNow()
	if args, ok := app.RelaunchRequest(); ok {
		rt.RelaunchAfterExit(args)
	}
	return nil
}
