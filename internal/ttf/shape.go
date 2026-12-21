package ttf

// A Shaper is a text engine that only records what SDL_ttf shaped: the glyph copy operations, with their face and
// glyph index, so the caller rasterises and draws them itself.

/*
#cgo pkg-config: sdl3-ttf
#cgo noescape TTF_GetStringSize
#cgo nocallback TTF_GetStringSize
#include <stdlib.h>
#include <SDL3/SDL.h>
#include <SDL3_ttf/SDL_ttf.h>
#include <SDL3_ttf/SDL_textengine.h>

typedef struct {
	int n, cap;
	TTF_CopyOperation *ops;
} asyncaoCapture;

static bool SDLCALL asyncaoCreateText(void *userdata, TTF_Text *text) {
	asyncaoCapture *c = (asyncaoCapture *)userdata;
	struct TTF_TextData *data = text->internal;
	c->n = 0;
	if (data->num_ops > c->cap) {
		int cap = data->num_ops * 2;
		TTF_CopyOperation *grown = (TTF_CopyOperation *)realloc(c->ops, sizeof(TTF_CopyOperation) * (size_t)cap);
		if (grown == NULL) {
			return false;
		}
		c->ops = grown;
		c->cap = cap;
	}
	for (int i = 0; i < data->num_ops; i++) {
		if (data->ops[i].cmd == TTF_DRAW_COMMAND_COPY) {
			c->ops[c->n++] = data->ops[i].copy;
		}
	}
	data->engine_text = c;
	return true;
}

static void SDLCALL asyncaoDestroyText(void *userdata, TTF_Text *text) {}

typedef struct {
	TTF_TextEngine engine;
	asyncaoCapture capture;
} asyncaoShaper;

static asyncaoShaper *asyncaoNewShaper(void) {
	asyncaoShaper *s = (asyncaoShaper *)calloc(1, sizeof(asyncaoShaper));
	if (s == NULL) {
		return NULL;
	}
	SDL_INIT_INTERFACE(&s->engine);
	s->engine.userdata = &s->capture;
	s->engine.CreateText = asyncaoCreateText;
	s->engine.DestroyText = asyncaoDestroyText;
	return s;
}

static void asyncaoFreeShaper(asyncaoShaper *s) {
	free(s->capture.ops);
	free(s);
}

static bool asyncaoShape(asyncaoShaper *s, TTF_Font *font, const char *text, size_t len) {
	TTF_Text *t = TTF_CreateText(&s->engine, font, text, len);
	if (t == NULL) {
		return false;
	}
	bool ok = TTF_UpdateText(t);
	TTF_DestroyText(t);
	return ok;
}

static bool asyncaoPrefixWidths(TTF_Font *font, const char *text, const int *ends, int n, int *out) {
	for (int i = 0; i < n; i++) {
		int w, h;
		if (!TTF_GetStringSize(font, text, (size_t)ends[i], &w, &h)) {
			return false;
		}
		out[i] = w;
	}
	return true;
}

static SDL_Surface *asyncaoGlyphImage(TTF_Font *font, Uint32 index, int *colour) {
	TTF_ImageType kind = TTF_IMAGE_INVALID;
	SDL_Surface *raw = TTF_GetGlyphImageForIndex(font, index, &kind);
	if (raw == NULL) {
		return NULL;
	}
	*colour = kind == TTF_IMAGE_COLOR;
	SDL_Surface *out = SDL_ConvertSurface(raw, SDL_PIXELFORMAT_RGBA32);
	SDL_DestroySurface(raw);
	return out;
}
*/
import "C"

import (
	"errors"
	"unsafe"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// Op is one shaped glyph: where it goes relative to the text's top left, and which face and glyph index draw it.
type Op struct {
	// Offset is the byte offset in the text that this glyph belongs to.
	Offset int32
	// Face is the ID of the face the glyph comes from, the font itself or one of its fallbacks.
	Face       uintptr
	Glyph      uint32
	X, Y, W, H int32
}

// Shaper shapes text with SDL_ttf and records the glyph operations. It belongs to the thread that made it.
type Shaper struct{ s *C.asyncaoShaper }

// NewShaper makes a shaper.
func NewShaper() (*Shaper, error) {
	s := C.asyncaoNewShaper()
	if s == nil {
		return nil, errors.New("ttf: out of memory")
	}
	return &Shaper{s: s}, nil
}

// Close frees the shaper.
func (sh *Shaper) Close() {
	if sh == nil || sh.s == nil {
		return
	}
	C.asyncaoFreeShaper(sh.s)
	sh.s = nil
}

// Shape appends the glyph operations of text in f to out, in drawing order.
func (sh *Shaper) Shape(f *Font, text string, out []Op) ([]Op, error) {
	if text == "" {
		return out, nil
	}
	p, n := cText(text)
	if !C.asyncaoShape(sh.s, f.f, p, n) {
		return out, sdl.GetError()
	}
	ops := unsafe.Slice(sh.s.capture.ops, int(sh.s.capture.n))
	for i := range ops {
		op := &ops[i]
		out = append(out, Op{
			Offset: int32(op.text_offset),
			Face:   uintptr(unsafe.Pointer(op.glyph_font)),
			Glyph:  uint32(op.glyph_index),
			X:      int32(op.dst.x), Y: int32(op.dst.y), W: int32(op.dst.w), H: int32(op.dst.h),
		})
	}
	return out, nil
}

// ID names the face, to match against Op.Face.
func (f *Font) ID() uintptr { return uintptr(unsafe.Pointer(f.f)) }

// PrefixWidths writes into out the width of text cut at each byte offset in ends.
func (f *Font) PrefixWidths(text string, ends, out []int32) error {
	if len(ends) == 0 {
		return nil
	}
	if len(out) < len(ends) {
		return errors.New("ttf: short output")
	}
	p, _ := cText(text)
	if !C.asyncaoPrefixWidths(f.f, p, (*C.int)(unsafe.Pointer(&ends[0])), C.int(len(ends)), (*C.int)(unsafe.Pointer(&out[0]))) {
		return sdl.GetError()
	}
	return nil
}

// GlyphImage is one glyph as straight-alpha RGBA bytes, W*H*4 long. Colour glyphs keep their own colours; the others
// are white with the shape in the alpha channel.
type GlyphImage struct {
	W, H   int32
	Colour bool
	Pixels []byte
}

// GlyphImage rasterises the glyph with the given index.
func (f *Font) GlyphImage(index uint32) (GlyphImage, error) {
	var colour C.int
	surf := C.asyncaoGlyphImage(f.f, C.Uint32(index), &colour)
	if surf == nil {
		return GlyphImage{}, sdl.GetError()
	}
	defer C.SDL_DestroySurface(surf)
	img := GlyphImage{W: int32(surf.w), H: int32(surf.h), Colour: colour != 0}
	const bytesPerPixel = 4
	rowBytes := int(surf.w) * bytesPerPixel
	img.Pixels = make([]byte, rowBytes*int(surf.h))
	src := unsafe.Slice((*byte)(surf.pixels), int(surf.pitch)*int(surf.h))
	for y := range int(surf.h) {
		copy(img.Pixels[y*rowBytes:(y+1)*rowBytes], src[y*int(surf.pitch):])
	}
	return img, nil
}
