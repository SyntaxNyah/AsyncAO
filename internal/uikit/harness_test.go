package uikit

import (
	"github.com/SyntaxNyah/AsyncAO/internal/text/texttest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/platform"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
)

// Headless window size and frame step for tests that draw.
const (
	harnessW       = 320
	harnessH       = 240
	frameHarnessDt = 16 * time.Millisecond
)

// newCaptureHarness opens SDL with the dummy video driver and returns a software renderer on a hidden window, plus
// the call that closes them; it skips when SDL is unavailable. One per test: closing it quits SDL.
func newCaptureHarness(t testing.TB) (*sdl.Renderer, func()) {
	t.Helper()
	t.Setenv("SDL_VIDEODRIVER", "dummy")
	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		t.Skipf("SDL unavailable: %v", err)
	}
	if err := ttf.Init(); err != nil {
		sdl.Quit()
		t.Skipf("SDL_ttf unavailable: %v", err)
	}
	win, err := sdl.CreateWindow("uikit test", 0, 0, harnessW, harnessH, sdl.WINDOW_HIDDEN)
	if err != nil {
		ttf.Quit()
		sdl.Quit()
		t.Skipf("window unavailable: %v", err)
	}
	ren, err := sdl.CreateRenderer(win, -1, sdl.RENDERER_SOFTWARE)
	if err != nil {
		win.Destroy()
		ttf.Quit()
		sdl.Quit()
		t.Skipf("software renderer unavailable: %v", err)
	}
	return ren, func() {
		ren.Destroy()
		win.Destroy()
		ttf.Quit()
		sdl.Quit()
	}
}

// bundledFont reads one of the fonts the app ships in internal/ui/fonts.
func bundledFont(t testing.TB, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "ui", "fonts", name))
	if err != nil {
		t.Fatalf("bundled font %s: %v", name, err)
	}
	return b
}

// twemojiFace is the bundled colour-emoji face; dyslexicFace the bundled OpenDyslexic.
func twemojiFace(t testing.TB) []byte  { return bundledFont(t, "Twemoji.ttf") }
func dyslexicFace(t testing.TB) []byte { return bundledFont(t, "OpenDyslexic-Regular.otf") }

// systemFallbackFaces loads the OS preference families through the public database, never through file-name matching.
func systemFallbackFaces(t testing.TB) [][]byte {
	t.Helper()
	db := NewFontDatabase()
	defer db.Close()
	fonts := platform.SystemFonts()
	for _, dir := range fonts.ScanDirs {
		db.AddFolder(dir)
	}
	var out [][]byte
	for _, family := range fonts.FallbackFamilies {
		face, ok := db.Find(family, "")
		if !ok {
			continue
		}
		data, err := db.Load(face)
		if err == nil {
			out = append(out, data)
		}
	}
	return out
}

// allocWindows is how many AllocsPerRun windows allocsPerCall tries before reporting the lowest.
const allocWindows = 3

// allocsPerCall is AllocsPerRun that retries a dirty window, since a window counts the whole process: a background
// allocation can land in one, while a real per-call allocation lands in every one.
func allocsPerCall(runs int, f func()) float64 {
	lowest := testing.AllocsPerRun(runs, f)
	for i := 1; i < allocWindows && lowest != 0; i++ {
		lowest = min(lowest, testing.AllocsPerRun(runs, f))
	}
	return lowest
}

// pointAt moves the pointer to (x, y).
func pointAt(c *Ctx, x, y int32) { c.Input.mouseX, c.Input.mouseY = x, y }

// pointerX is the pointer's x.
func pointerX(c *Ctx) int32 { return c.Input.mouseX }

// rightClick right-clicks where the pointer is.
func rightClick(c *Ctx) { c.Input.rightClicked = true }

// hoverArmed reports a hover preview trigger registered.
func hoverArmed(c *Ctx) bool { return c.Tips.hoverID != NoWidget }

// testFieldID is a text field id for tests that need one.
var testFieldID = ID("ic")

// drawnCtx is a kit on a headless renderer with the embedded fonts, closed when the test ends.
func drawnCtx(t *testing.T) *Ctx {
	t.Helper()
	ren, cleanup := newCaptureHarness(t)
	t.Cleanup(cleanup)
	c, err := NewCtx(ren, nil, texttest.New(t))
	if err != nil {
		t.Fatalf("NewCtx: %v", err)
	}
	worker := newSyncRasterWorker()
	c.SetRasterWorker(worker)
	t.Cleanup(worker.close)
	t.Cleanup(c.Destroy)
	return c
}
