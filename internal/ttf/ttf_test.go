package ttf

import (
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
