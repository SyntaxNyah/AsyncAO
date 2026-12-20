package main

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
	"runtime/pprof"
	"strings"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/platform"
	"github.com/SyntaxNyah/AsyncAO/internal/platform/host"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
)

const (
	startupBenchmarkHelperEnv     = "ASYNCAO_STARTUP_BENCHMARK_HELPER"
	startupBenchmarkMasterEnv     = "ASYNCAO_STARTUP_BENCHMARK_MASTER"
	startupBenchmarkCPUProfileEnv = "ASYNCAO_STARTUP_BENCHMARK_CPU_PROFILE"
	startupBenchmarkAllocProfile  = "ASYNCAO_STARTUP_BENCHMARK_ALLOC_PROFILE"
	startupBenchmarkEnabled       = "1"
	startupBenchmarkResultPrefix  = "ASYNCAO_STARTUP_RESULT "
	startupBenchmarkVersion       = "startup-benchmark"
	startupBenchmarkDirMode       = 0o755
	startupBenchmarkFileMode      = 0o600
	startupBenchmarkExeMode       = 0o755
)

type startupBenchmarkResult struct {
	FirstFrameUnixNano int64  `json:"firstFrameUnixNano"`
	TotalAlloc         uint64 `json:"totalAlloc"`
	Mallocs            uint64 `json:"mallocs"`
	HeapBytes          uint64 `json:"heapBytes"`
}

// BenchmarkStartupFirstServerList starts a fresh copy of the real composition root for every iteration. The only
// network endpoint is the parent's local empty master-list server; update checks and Discord are disabled in prefs.
func BenchmarkStartupFirstServerList(b *testing.B) {
	master := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("[]"))
	}))
	defer master.Close()
	root := startupBenchmarkRepoRoot(b)
	var totalNanos, totalBytes, totalAllocs, totalHeap float64
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		dir := b.TempDir()
		executable := stageStartupBenchmarkExe(b, dir)
		writeStartupBenchmarkPrefs(b, filepath.Join(dir, config.PortableDirName, config.PrefsFileName), filepath.Join(dir, "cache"))
		command := exec.Command(executable, "-test.run=^TestStartupBenchmarkHelper$")
		command.Dir = root
		command.Env = append(os.Environ(),
			startupBenchmarkHelperEnv+"="+startupBenchmarkEnabled,
			startupBenchmarkMasterEnv+"="+master.URL,
			"APPDATA="+dir,
			"LOCALAPPDATA="+dir,
			"HOME="+dir,
			"XDG_CONFIG_HOME="+dir,
			"SDL_VIDEODRIVER=dummy",
			"SDL_AUDIODRIVER=dummy",
		)
		for _, name := range []string{startupBenchmarkCPUProfileEnv, startupBenchmarkAllocProfile} {
			if value := os.Getenv(name); value != "" {
				command.Env = append(command.Env, name+"="+value)
			}
		}
		var stdout, stderr bytes.Buffer
		command.Stdout = &stdout
		command.Stderr = &stderr
		b.StartTimer()
		started := time.Now()
		err := command.Run()
		b.StopTimer()
		if err != nil {
			b.Fatalf("startup helper: %v\nstdout:\n%s\nstderr:\n%s", err, stdout.String(), stderr.String())
		}
		result, ok := parseStartupBenchmarkResult(stdout.String())
		if !ok {
			b.Fatalf("startup helper returned no first-frame result\nstdout:\n%s\nstderr:\n%s", stdout.String(), stderr.String())
		}
		elapsed := result.FirstFrameUnixNano - started.UnixNano()
		if elapsed <= 0 {
			b.Fatalf("first frame timestamp %d precedes process start %d", result.FirstFrameUnixNano, started.UnixNano())
		}
		totalNanos += float64(elapsed)
		totalBytes += float64(result.TotalAlloc)
		totalAllocs += float64(result.Mallocs)
		totalHeap += float64(result.HeapBytes)
	}
	b.ReportMetric(totalNanos/float64(b.N), "ns/op")
	b.ReportMetric(totalBytes/float64(b.N), "B/op")
	b.ReportMetric(totalAllocs/float64(b.N), "allocs/op")
	b.ReportMetric(totalHeap/float64(b.N), "heap-B")
}

// TestStartupBenchmarkHelper runs only in the fresh process launched by BenchmarkStartupFirstServerList.
func TestStartupBenchmarkHelper(t *testing.T) {
	if os.Getenv(startupBenchmarkHelperEnv) != startupBenchmarkEnabled {
		return
	}
	stopCPU, err := startStartupBenchmarkCPUProfile(os.Getenv(startupBenchmarkCPUProfileEnv))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { stopCPU() }()
	var result startupBenchmarkResult
	gpuOpts := host.GraphicsOptions{ForceSoftware: true}
	app := host.App{Name: windowTitle, Version: startupBenchmarkVersion, ID: appID}
	err = host.Main(app, platform.SystemProbe{}, func(rt *host.Runtime) error {
		return run(rt, "", os.Getenv(startupBenchmarkMasterEnv), theme.DefaultThemeName,
			gpuOpts, 0, false, false, func() {
				result.FirstFrameUnixNano = time.Now().UnixNano()
				var stats runtime.MemStats
				runtime.ReadMemStats(&stats)
				result.TotalAlloc = stats.TotalAlloc
				result.Mallocs = stats.Mallocs
				result.HeapBytes = stats.HeapAlloc
				stopCPU()
				stopCPU = func() {}
				if path := os.Getenv(startupBenchmarkAllocProfile); path != "" {
					if err := writeStartupBenchmarkAllocProfile(path); err != nil {
						panic(err)
					}
				}
				_, _ = sdl.PushEvent(&sdl.QuitEvent{Type: sdl.QUIT})
			})
	})
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf("%s%s\n", startupBenchmarkResultPrefix, encoded)
}

func startStartupBenchmarkCPUProfile(path string) (func(), error) {
	if path == "" {
		return func() {}, nil
	}
	file, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	if err := pprof.StartCPUProfile(file); err != nil {
		_ = file.Close()
		return nil, err
	}
	return func() {
		pprof.StopCPUProfile()
		_ = file.Close()
	}, nil
}

func writeStartupBenchmarkAllocProfile(path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	profile := pprof.Lookup("allocs")
	if profile == nil {
		_ = file.Close()
		return fmt.Errorf("allocs profile unavailable")
	}
	if err := profile.WriteTo(file, 0); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}

func parseStartupBenchmarkResult(output string) (startupBenchmarkResult, bool) {
	var result startupBenchmarkResult
	for _, line := range strings.Split(output, "\n") {
		encoded, ok := strings.CutPrefix(line, startupBenchmarkResultPrefix)
		if !ok {
			continue
		}
		if err := json.Unmarshal([]byte(encoded), &result); err != nil {
			return startupBenchmarkResult{}, false
		}
		return result, true
	}
	return startupBenchmarkResult{}, false
}

func startupBenchmarkRepoRoot(t testing.TB) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate benchmark source")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

func stageStartupBenchmarkExe(t testing.TB, dir string) string {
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
	output, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, startupBenchmarkExeMode)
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

func writeStartupBenchmarkPrefs(t testing.TB, path, cacheDir string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), startupBenchmarkDirMode); err != nil {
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
