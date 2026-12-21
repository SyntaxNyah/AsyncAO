package ttf

// Text calls pass the Go string's bytes with a length, as SDL3_ttf never keeps them; noescape keeps out-params local.

/*
#cgo pkg-config: sdl3-ttf
#cgo noescape TTF_GetStringSize
#cgo nocallback TTF_GetStringSize
#cgo noescape TTF_RenderText_Blended
#cgo nocallback TTF_RenderText_Blended
#include <SDL3/SDL_thread.h>
#include <SDL3_ttf/SDL_ttf.h>

static const char *asyncaoEmptyText(void) { return ""; }
*/
import "C"

import (
	"log"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// FreeType: opening and closing faces needs external serialising when they share one FT_Library, as SDL_ttf
// makes them do; per-face work does not. Fallback lists link two fonts, and closing a font edits the lists of
// the fonts it is linked to, so they go under the same lock.
var faceLifetime sync.Mutex

// SDL_ttf owns process-wide library state, so its init and open-font counts do too.
var initCalls atomic.Int64
var openFonts atomic.Int64

// Font is an open font at one size.
type Font struct{ f *C.TTF_Font }

// Font styles.
const (
	STYLE_NORMAL = C.TTF_STYLE_NORMAL
	STYLE_BOLD   = C.TTF_STYLE_BOLD
	STYLE_ITALIC = C.TTF_STYLE_ITALIC
)

// CurrentThread is SDL's id of the calling OS thread, for checking that a font stays on the thread that opened it.
func CurrentThread() uint64 { return uint64(C.SDL_GetCurrentThreadID()) }

// Init starts SDL_ttf. Calls nest: each Init needs a matching Quit.
func Init() error {
	faceLifetime.Lock()
	defer faceLifetime.Unlock()
	if !C.TTF_Init() {
		return sdl.GetError()
	}
	initCalls.Add(1)
	return nil
}

// Quit undoes one Init. The last Quit leaves SDL_ttf running if fonts are still open.
func Quit() {
	faceLifetime.Lock()
	defer faceLifetime.Unlock()
	remaining := initCalls.Add(-1)
	if remaining < 0 {
		initCalls.Store(0)
		log.Print("ttf: Quit without Init")
		return
	}
	if remaining == 0 {
		if open := OpenFonts(); open != 0 {
			initCalls.Add(1)
			log.Printf("ttf: Quit skipped with %d fonts still open", open)
			return
		}
	}
	C.TTF_Quit()
}

// OpenFonts returns the number of fonts opened through this binding and not yet closed.
func OpenFonts() int { return int(openFonts.Load()) }

// OpenFontRW opens a font from a stream at size points. A non-zero freesrc
// closes the stream with the font; the stream's memory must outlive the font.
func OpenFontRW(src *sdl.RWops, freesrc, size int) (*Font, error) {
	faceLifetime.Lock()
	defer faceLifetime.Unlock()
	f := C.TTF_OpenFontIO((*C.SDL_IOStream)(unsafe.Pointer(src)), freesrc != 0, C.float(size))
	if f == nil {
		return nil, sdl.GetError()
	}
	openFonts.Add(1)
	return &Font{f: f}, nil
}

// Close frees the font. It is safe to call more than once.
func (f *Font) Close() {
	if f == nil || f.f == nil {
		return
	}
	faceLifetime.Lock()
	defer faceLifetime.Unlock()
	C.TTF_CloseFont(f.f)
	f.f = nil
	openFonts.Add(-1)
}

// AddFallbackFont makes fb draw every glyph f lacks, in the order fallbacks are
// added, for both rendering and measuring. fb must be the same size as f and stay
// open while it is attached. Both fonts belong to the calling thread.
func (f *Font) AddFallbackFont(fb *Font) error {
	faceLifetime.Lock()
	defer faceLifetime.Unlock()
	if !C.TTF_AddFallbackFont(f.f, fb.f) {
		return sdl.GetError()
	}
	return nil
}

// ClearFallbackFonts detaches every fallback added to f.
func (f *Font) ClearFallbackFonts() {
	faceLifetime.Lock()
	defer faceLifetime.Unlock()
	C.TTF_ClearFallbackFonts(f.f)
}

// Height is the font's maximum glyph height in pixels.
func (f *Font) Height() int { return int(C.TTF_GetFontHeight(f.f)) }

// Ascent is the distance from the baseline to the top, in pixels.
func (f *Font) Ascent() int { return int(C.TTF_GetFontAscent(f.f)) }

// LineSkip is the recommended distance between baselines.
func (f *Font) LineSkip() int { return int(C.TTF_GetFontLineSkip(f.f)) }

// GetStyle returns the STYLE_* flags.
func (f *Font) GetStyle() int { return int(C.TTF_GetFontStyle(f.f)) }

// SetStyle sets the STYLE_* flags.
func (f *Font) SetStyle(style int) { C.TTF_SetFontStyle(f.f, C.TTF_FontStyleFlags(style)) }

func cText(text string) (*C.char, C.size_t) {
	if text == "" {
		return C.asyncaoEmptyText(), 0
	}
	return (*C.char)(unsafe.Pointer(unsafe.StringData(text))), C.size_t(len(text))
}

// SizeUTF8 returns the pixel size text would render at.
func (f *Font) SizeUTF8(text string) (w, h int, err error) {
	var cw, ch C.int
	p, n := cText(text)
	if !C.TTF_GetStringSize(f.f, p, n, &cw, &ch) {
		return 0, 0, sdl.GetError()
	}
	return int(cw), int(ch), nil
}

// RenderUTF8Blended renders text anti-aliased onto a new ARGB surface.
func (f *Font) RenderUTF8Blended(text string, fg sdl.Color) (*sdl.Surface, error) {
	p, n := cText(text)
	col := C.SDL_Color{r: C.Uint8(fg.R), g: C.Uint8(fg.G), b: C.Uint8(fg.B), a: C.Uint8(fg.A)}
	return sdl.WrapSurface(unsafe.Pointer(C.TTF_RenderText_Blended(f.f, p, n, col)))
}
