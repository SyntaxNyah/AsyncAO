package ui

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// startWakeQueue starts SDL's event queue with the wake event registered and returns a drain that reports a wake.
func startWakeQueue(t *testing.T) (drainWake func() bool) {
	t.Helper()
	t.Setenv("SDL_VIDEODRIVER", "dummy")
	if err := sdl.Init(sdl.INIT_VIDEO | sdl.INIT_EVENTS); err != nil {
		t.Skipf("SDL unavailable: %v", err)
	}
	t.Cleanup(sdl.Quit)
	uikit.EnsureWakeEvent()
	return func() bool {
		woke := false
		for ev := sdl.PollEvent(); ev != nil; ev = sdl.PollEvent() {
			if uikit.IsWakeEvent(ev) {
				woke = true
			}
		}
		return woke
	}
}

// TestFontLoadingWakesAnIdleScreen pins the fix for labels that stayed boxes on a screen nobody touched: the render
// loop draws only when something happens, so a finished fallback-font load must wake it to install the faces.
func TestFontLoadingWakesAnIdleScreen(t *testing.T) {
	drainWake := startWakeQueue(t)
	drainWake()

	const fileMode = 0o600
	font := filepath.Join(t.TempDir(), "face.ttf")
	if err := os.WriteFile(font, []byte("font bytes"), fileMode); err != nil {
		t.Fatal(err)
	}
	woke := make(chan struct{}, 1)
	result := uikit.NewAsyncResult[[][]byte](func() { uikit.PushWake(); woke <- struct{}{} })
	result.Start("test font load", func(context.Context) ([][]byte, error) {
		return loadFontFiles([]string{font, filepath.Join(t.TempDir(), "missing.ttf")}), nil
	})
	waitTestWake(t, woke)
	if got, _, ok := result.Take(); !ok || len(got) != 1 {
		t.Errorf("loaded %d faces, want the 1 that exists", len(got))
	}
	if !drainWake() {
		t.Error("finished font load did not wake the loop")
	}
}

// TestPendingFontWorkGetsAFrame pins the other half: a wake event is not a
// reason to render, so a static screen that skips frames must still render one
// while font work is pending — a request a label raised, or a finished load to
// install — and go back to skipping once it is handled. The request is raised once
// per session: raised again on every draw, a machine without the faces would keep
// the loop rendering forever.
func TestPendingFontWorkGetsAFrame(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	asksForFonts := func() bool {
		a.RequestFrames(time.Now(), true)
		return a.Scheduler.Pending() != 0
	}
	if asksForFonts() {
		t.Fatal("precondition: a static lobby must skip")
	}

	a.ctx.Fonts.NoteScript("★ Saved")
	if !asksForFonts() {
		t.Error("a label's font request did not get a frame to start the load")
	}
	if !a.ctx.Fonts.TakeWantsFallback() {
		t.Fatal("the label did not raise a font request")
	}
	if asksForFonts() {
		t.Error("with the request taken, the static lobby must skip again")
	}
	a.ctx.Fonts.NoteScript("★ Saved")
	if asksForFonts() {
		t.Error("the request was raised a second time — on a machine without the faces the loop would never rest")
	}

	woke := make(chan struct{}, 1)
	a.fallbackFontRes = uikit.NewAsyncResult[[][]byte](func() { a.asyncWake(); woke <- struct{}{} })
	startTestAsyncResult(t, a.fallbackFontRes, func(context.Context) ([][]byte, error) {
		return [][]byte{[]byte("font bytes")}, nil
	})
	waitTestWake(t, woke)
	if !asksForFonts() {
		t.Error("a finished font load did not get a frame to install it")
	}
}
