package ui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/cache"
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/platform/host"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	screenBenchmarkHelperEnv    = "ASYNCAO_SCREEN_BENCHMARK_HELPER"
	screenBenchmarkDirEnv       = "ASYNCAO_SCREEN_BENCHMARK_DIR"
	screenBenchmarkMasterEnv    = "ASYNCAO_SCREEN_BENCHMARK_MASTER"
	screenBenchmarkTargetEnv    = "ASYNCAO_SCREEN_BENCHMARK_TARGET"
	screenBenchmarkEnabled      = "1"
	screenBenchmarkResultPrefix = "ASYNCAO_SCREEN_RESULT "
	screenBenchmarkDirMode      = 0o755
	screenBenchmarkFileMode     = 0o600
	screenBenchmarkExeMode      = 0o755
	screenBenchmarkWidth        = int32(1280)
	screenBenchmarkHeight       = int32(720)
	screenBenchmarkFrameCap     = 4000
	screenBenchmarkPollGap      = time.Millisecond
	screenBenchmarkCharSelect   = "char_select"
	screenBenchmarkCourtroom    = "courtroom"
	screenBenchmarkSettings     = "settings"
	screenBenchmarkAbout        = "about"
	screenBenchmarkOpaqueAlpha  = 255
)

type screenBenchmarkResult struct {
	Screen     string `json:"screen"`
	Nanos      int64  `json:"nanos"`
	TotalAlloc uint64 `json:"totalAlloc"`
	Mallocs    uint64 `json:"mallocs"`
	HeapBytes  uint64 `json:"heapBytes"`
}

// BenchmarkScreenSwitch measures one cold switch in a fresh process. Earlier screens in the requested sequence are
// drawn before the timed region, so each result includes its own first draw and none of the next screen's work.
func BenchmarkScreenSwitch(b *testing.B) {
	for _, target := range []string{screenBenchmarkCharSelect, screenBenchmarkCourtroom, screenBenchmarkSettings, screenBenchmarkAbout} {
		b.Run(target, func(b *testing.B) {
			master := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte("[]"))
			}))
			defer master.Close()
			root := screenBenchmarkRepoRoot(b)
			var totalNanos, totalBytes, totalAllocs, totalHeap float64
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				dir := b.TempDir()
				executable := stageScreenBenchmarkExe(b, dir)
				writeScreenBenchmarkPrefs(b, filepath.Join(dir, config.PortableDirName, config.PrefsFileName), filepath.Join(dir, "cache"))
				command := exec.Command(executable, "-test.run=^TestScreenSwitchBenchmarkHelper$")
				command.Dir = root
				command.Env = append(os.Environ(),
					screenBenchmarkHelperEnv+"="+screenBenchmarkEnabled,
					screenBenchmarkDirEnv+"="+dir,
					screenBenchmarkMasterEnv+"="+master.URL,
					screenBenchmarkTargetEnv+"="+target,
					"APPDATA="+dir,
					"LOCALAPPDATA="+dir,
					"HOME="+dir,
					"XDG_CONFIG_HOME="+dir,
					"SDL_VIDEODRIVER=dummy",
					"SDL_AUDIODRIVER=dummy",
				)
				var stdout, stderr bytes.Buffer
				command.Stdout = &stdout
				command.Stderr = &stderr
				b.StartTimer()
				err := command.Run()
				b.StopTimer()
				if err != nil {
					b.Fatalf("screen helper: %v\nstdout:\n%s\nstderr:\n%s", err, stdout.String(), stderr.String())
				}
				result, ok := parseScreenBenchmarkResult(stdout.String())
				if !ok || result.Screen != target {
					b.Fatalf("screen helper returned %+v, want %q\nstdout:\n%s\nstderr:\n%s", result, target, stdout.String(), stderr.String())
				}
				totalNanos += float64(result.Nanos)
				totalBytes += float64(result.TotalAlloc)
				totalAllocs += float64(result.Mallocs)
				totalHeap += float64(result.HeapBytes)
			}
			b.ReportMetric(totalNanos/float64(b.N), "ns/op")
			b.ReportMetric(totalBytes/float64(b.N), "B/op")
			b.ReportMetric(totalAllocs/float64(b.N), "allocs/op")
			b.ReportMetric(totalHeap/float64(b.N), "heap-B")
		})
	}
}

// TestScreenSwitchBenchmarkHelper runs only in the fresh process launched by BenchmarkScreenSwitch.
func TestScreenSwitchBenchmarkHelper(t *testing.T) {
	if os.Getenv(screenBenchmarkHelperEnv) != screenBenchmarkEnabled {
		return
	}
	result, err := runScreenBenchmark()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("%s%s\n", screenBenchmarkResultPrefix, encoded)
	os.Exit(0)
}

func runScreenBenchmark() (screenBenchmarkResult, error) {
	dir := os.Getenv(screenBenchmarkDirEnv)
	if err := sdl.Init(sdl.INIT_VIDEO | sdl.INIT_AUDIO | sdl.INIT_EVENTS); err != nil {
		return screenBenchmarkResult{}, err
	}
	defer sdl.Quit()
	if err := ttf.Init(); err != nil {
		return screenBenchmarkResult{}, err
	}
	defer ttf.Quit()
	uikit.EnsureWakeEvent()
	window, err := sdl.CreateWindow("screen benchmark", 0, 0, screenBenchmarkWidth, screenBenchmarkHeight, sdl.WINDOW_HIDDEN)
	if err != nil {
		return screenBenchmarkResult{}, err
	}
	defer window.Destroy()
	renderer, err := sdl.CreateRenderer(window, -1, sdl.RENDERER_SOFTWARE)
	if err != nil {
		return screenBenchmarkResult{}, err
	}
	defer renderer.Destroy()
	ctx, err := uikit.NewCtx(renderer, ChatTabRank)
	if err != nil {
		return screenBenchmarkResult{}, err
	}
	defer ctx.Destroy()
	ctx.Window.Set(window)
	prefs, err := config.New(filepath.Join(dir, config.PortableDirName, config.PrefsFileName))
	if err != nil {
		return screenBenchmarkResult{}, err
	}
	defer prefs.Close()
	memory, err := cache.NewByteBudgetLRU[string, []byte](cache.DefaultMaxEntries, cache.DefaultT2BudgetBytes, nil)
	if err != nil {
		return screenBenchmarkResult{}, err
	}
	disk, err := cache.NewDiskCache(filepath.Join(dir, "disk"), int64(prefs.Load().DiskCacheBudgetMiBVal)<<20)
	if err != nil {
		return screenBenchmarkResult{}, err
	}
	defer disk.Close()
	store, err := render.NewTextureStoreBudget(renderer, int64(prefs.Load().TexBudgetMiB())<<20)
	if err != nil {
		return screenBenchmarkResult{}, err
	}
	defer store.Purge()
	decoder := assets.NewDecoder()
	folders := assets.NewFolders()
	local := assets.NewLocalFetcher([]string{filepath.Join(dir, "mount")})
	web := assets.NewWeb(local)
	hosts := assets.NewHosts(web, "")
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
	fontDatabase := uikit.NewFontDatabase()
	defer fontDatabase.Close()
	pkg, err := theme.LoadDefaultPackage()
	if err != nil {
		return screenBenchmarkResult{}, err
	}
	images := uikit.NewTextureImages(store, mediaManager)
	markup := NewMarkupServices(ctx, fontDatabase, store, images, pkg, "", prefs.Load().TexBudgetMiB(), prefs.Load().PreferAnimated)
	defer markup.Close()
	app := NewApp(ctx, Deps{
		Prefs: prefs, Media: mediaManager, Results: results, Cache: cached, Memory: memory, Disk: disk,
		Decoder: decoder, Folders: folders, RecordingsDir: filepath.Join(dir, "recordings"), Web: web, Hosts: hosts,
		Store: store, Viewport: render.NewViewport(store, false), Audio: audio, GraphicsName: "dummy",
		Desktop: host.Desktop{}, MasterURL: os.Getenv(screenBenchmarkMasterEnv), FontDatabase: fontDatabase,
		ThemePackage: pkg, ThemeImages: images, Markup: markup,
	})
	defer app.CloseToolWindows()
	app.SetPump(render.NewPump(store, results, cached, folders, app.IsLiveBase))
	app.updateChecked = true
	app.activeState().presenceInit = true
	app.activeState().sess = &courtroom.Session{
		Chars: []courtroom.CharacterSlot{{Name: "Phoenix"}, {Name: "Maya"}}, AssetURL: local.BaseURL(),
	}
	app.activeState().urls = courtroom.NewURLBuilder(local.BaseURL())
	app.activeState().serverName = "Screen benchmark"
	app.activeState().serverKey = local.BaseURL()
	app.vpPct, app.chatPct, app.boxPct, app.logPct, app.inputPct = prefs.Load().LayoutScales()
	app.oocPct = prefs.Load().OOCScalePct
	app.musicPct, app.playerPct, app.areaPct, app.modDashPct = app.logPct, app.logPct, app.logPct, app.logPct
	draw := func() {
		app.BeginToolFrames(frameHarnessDt)
		app.ctx.Frame.Begin(frameHarnessDt)
		app.SetAutoScaleFromWindow(screenBenchmarkWidth, screenBenchmarkHeight)
		scale := float32(app.UIScale()) / float32(uikit.DefaultScalePct)
		_ = renderer.SetScale(scale, scale)
		_ = renderer.SetDrawColor(0, 0, 0, screenBenchmarkOpaqueAlpha)
		_ = renderer.Clear()
		app.Frame(frameHarnessDt, screenBenchmarkWidth, screenBenchmarkHeight)
		_ = renderer.Present()
	}
	draw()
	return measureScreenBenchmarkSwitch(app, draw)
}

func measureScreenBenchmarkSwitch(app *App, draw func()) (screenBenchmarkResult, error) {
	target := os.Getenv(screenBenchmarkTargetEnv)
	if target != screenBenchmarkCharSelect {
		app.navigation.Go(ScreenCharSelect)
		draw()
	}
	if target != screenBenchmarkCharSelect && target != screenBenchmarkCourtroom {
		app.buildRoom()
		draw()
	}
	if target != screenBenchmarkCharSelect && target != screenBenchmarkCourtroom && target != screenBenchmarkSettings {
		app.menuGoto(ScreenSettings)
		draw()
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	started := time.Now()
	switch target {
	case screenBenchmarkCharSelect:
		app.navigation.Go(ScreenCharSelect)
		draw()
	case screenBenchmarkCourtroom:
		app.buildRoom()
		draw()
	case screenBenchmarkSettings:
		app.menuGoto(ScreenSettings)
		draw()
	case screenBenchmarkAbout:
		app.menuGoto(ScreenAbout)
		for frame := 0; !app.about.ready; frame++ {
			if frame >= screenBenchmarkFrameCap {
				return screenBenchmarkResult{}, fmt.Errorf("About did not draw in %d frames", screenBenchmarkFrameCap)
			}
			draw()
			time.Sleep(screenBenchmarkPollGap)
		}
	default:
		return screenBenchmarkResult{}, fmt.Errorf("unknown screen %q", target)
	}
	elapsed := time.Since(started)
	runtime.ReadMemStats(&after)
	return screenBenchmarkResult{
		Screen: target, Nanos: elapsed.Nanoseconds(), TotalAlloc: after.TotalAlloc - before.TotalAlloc,
		Mallocs: after.Mallocs - before.Mallocs, HeapBytes: after.HeapAlloc,
	}, nil
}

func parseScreenBenchmarkResult(output string) (screenBenchmarkResult, bool) {
	var result screenBenchmarkResult
	for _, line := range strings.Split(output, "\n") {
		encoded, ok := strings.CutPrefix(line, screenBenchmarkResultPrefix)
		if !ok {
			continue
		}
		if err := json.Unmarshal([]byte(encoded), &result); err != nil {
			return screenBenchmarkResult{}, false
		}
		return result, true
	}
	return screenBenchmarkResult{}, false
}

func screenBenchmarkRepoRoot(t testing.TB) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate benchmark source")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

func stageScreenBenchmarkExe(t testing.TB, dir string) string {
	t.Helper()
	source, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, filepath.Base(source))
	if err := os.Link(source, target); err == nil {
		return target
	}
	input, err := os.Open(source)
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	output, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, screenBenchmarkExeMode)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(output, input); err != nil {
		_ = output.Close()
		t.Fatal(err)
	}
	if err := output.Close(); err != nil {
		t.Fatal(err)
	}
	return target
}

// BenchmarkEmbeddedDecode prices the cold decodes NewApp used to perform on the render thread.
func BenchmarkEmbeddedDecode(b *testing.B) {
	for _, test := range []struct {
		name string
		data []byte
	}{
		{name: "missingno", data: missingnoWebP},
		{name: "defense_speedlines", data: defenseSpeedlinesPNG},
		{name: "prosecution_speedlines", data: prosecutionSpeedlinesPNG},
	} {
		b.Run(test.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				dec, err := assets.DecodeImage(test.data, false)
				if err != nil {
					b.Fatal(err)
				}
				dec.Release()
			}
		})
	}
}

func writeScreenBenchmarkPrefs(t testing.TB, path, cacheDir string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), screenBenchmarkDirMode); err != nil {
		t.Fatal(err)
	}
	prefs, err := config.New(path)
	if err != nil {
		if prefs != nil {
			_ = prefs.Close()
		}
		t.Fatal(err)
	}
	prefs.Update(func(settings *config.Settings) {
		settings.UpdateCheck = false
		settings.DiscordRPC.Enabled = false
		settings.AutoConnectOnLaunch = false
		settings.RestoreTabs = false
		settings.DetailedLog = false
		settings.CacheDirVal = cacheDir
	})
	if err := prefs.Close(); err != nil {
		t.Fatal(err)
	}
}
