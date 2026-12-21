package ttf

import (
	"runtime"
	"sync"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"golang.org/x/image/font/gofont/goregular"
)

func TestLastQuitRequiresClosedFonts(t *testing.T) {
	if err := Init(); err != nil {
		t.Skipf("SDL_ttf unavailable: %v", err)
	}
	if err := Init(); err != nil {
		Quit()
		t.Skipf("SDL_ttf nested init unavailable: %v", err)
	}
	rw, err := sdl.RWFromMem(goregular.TTF)
	if err != nil {
		Quit()
		Quit()
		t.Fatalf("font stream: %v", err)
	}
	const size = 12
	font, err := OpenFontRW(rw, 1, size)
	if err != nil {
		Quit()
		Quit()
		t.Fatalf("open font: %v", err)
	}

	Quit() // A nested Quit leaves the font valid for the outer Init.
	if font.Height() <= 0 {
		t.Fatal("nested Quit invalidated the open font")
	}
	if open := OpenFonts(); open != 1 {
		t.Fatalf("open fonts after nested Quit = %d, want 1", open)
	}
	font.Close()
	font.Close()
	if open := OpenFonts(); open != 0 {
		t.Fatalf("open fonts after Close = %d, want 0", open)
	}
	Quit()
}

const (
	concurrentThreads = 4
	concurrentRounds  = 150
	concurrentSize    = 14
)

// Fonts opened, used and closed on different threads at once must not corrupt SDL_ttf's shared FreeType library.
func TestFontsOnSeveralThreads(t *testing.T) {
	if err := Init(); err != nil {
		t.Skipf("SDL_ttf unavailable: %v", err)
	}
	defer Quit()
	var wg sync.WaitGroup
	for range concurrentThreads {
		wg.Add(1)
		go func() {
			defer wg.Done()
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			shaper, err := NewShaper()
			if err != nil {
				t.Error(err)
				return
			}
			defer shaper.Close()
			var ops []Op
			for round := range concurrentRounds {
				rw, err := sdl.RWFromMem(goregular.TTF)
				if err != nil {
					t.Error(err)
					return
				}
				font, err := OpenFontRW(rw, 1, concurrentSize+round%concurrentSize)
				if err != nil {
					t.Error(err)
					return
				}
				ops, err = shaper.Shape(font, "Hello, wörld", ops[:0])
				if err != nil || len(ops) == 0 {
					t.Errorf("shape: %v, %d ops", err, len(ops))
				}
				if _, err := font.GlyphImage(ops[0].Glyph); err != nil {
					t.Error(err)
				}
				font.Close()
			}
		}()
	}
	wg.Wait()
}
