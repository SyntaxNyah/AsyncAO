package text

import (
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
)

// faceSpec is one face to open: a size in pixels, a style, and the font that supplies glyphs the first lacks.
type faceSpec struct {
	data, fallback []byte
	size           int
	bold, italic   bool
}

// binding is the font library the System opens faces with; tests supply a second one.
type binding interface {
	start() error
	stop()
	open(spec faceSpec) (face, error)
	thread() uint64
}

// source says which font of a face a glyph comes from.
type source uint8

const (
	fromPrimary source = iota
	fromFallback
)

// glyphOp is one shaped glyph; x and y are relative to the text's top left, with the baseline of the first font.
type glyphOp struct {
	offset     int32
	from       source
	glyph      uint32
	x, y, w, h int32
}

// glyphImage is one rasterised glyph as straight-alpha RGBA bytes, w*h*4 long.
type glyphImage struct {
	w, h   int32
	colour bool
	pixels []byte
}

// face is one open font. Its calls belong to the thread that opened it.
type face interface {
	height() int
	ascent() int
	lineSkip() int
	size(text string) (w, h int, err error)
	shape(text string, out []glyphOp) ([]glyphOp, error)
	// prefixWidths writes the width of text cut at each byte offset in ends.
	prefixWidths(text string, ends, out []int32) error
	glyphImage(index uint32) (glyphImage, error)
	close()
}

type ttfBinding struct{}

var _ binding = ttfBinding{}

func (ttfBinding) start() error { return ttf.Init() }

func (ttfBinding) stop() { ttf.Quit() }

func (ttfBinding) thread() uint64 { return ttf.CurrentThread() }

func (ttfBinding) open(spec faceSpec) (face, error) {
	primary, err := openTTF(spec.data, spec)
	if err != nil {
		return nil, err
	}
	shaper, err := ttf.NewShaper()
	if err != nil {
		primary.Close()
		return nil, err
	}
	f := &ttfFace{primary: primary, shaper: shaper}
	if spec.fallback != nil {
		fb, err := openTTF(spec.fallback, spec)
		if err == nil {
			err = primary.AddFallbackFont(fb)
		}
		if err != nil {
			fb.Close()
			f.close()
			return nil, err
		}
		f.fallback = fb
	}
	return f, nil
}

func openTTF(data []byte, spec faceSpec) (*ttf.Font, error) {
	rw, err := sdl.RWFromMem(data)
	if err != nil {
		return nil, err
	}
	f, err := ttf.OpenFontRW(rw, 1, spec.size)
	if err != nil {
		return nil, err
	}
	style := ttf.STYLE_NORMAL
	if spec.bold {
		style |= ttf.STYLE_BOLD
	}
	if spec.italic {
		style |= ttf.STYLE_ITALIC
	}
	if style != ttf.STYLE_NORMAL {
		f.SetStyle(style)
	}
	return f, nil
}

// ttfFace is a font with an optional fallback font. SDL_ttf puts a fallback glyph by that font's own ascent, so shape
// moves it to the baseline of the first font.
type ttfFace struct {
	primary, fallback *ttf.Font
	shaper            *ttf.Shaper
	ops               []ttf.Op
}

func (t *ttfFace) height() int   { return t.primary.Height() }
func (t *ttfFace) ascent() int   { return t.primary.Ascent() }
func (t *ttfFace) lineSkip() int { return t.primary.LineSkip() }

func (t *ttfFace) size(text string) (w, h int, err error) { return t.primary.SizeUTF8(text) }

func (t *ttfFace) shape(text string, out []glyphOp) ([]glyphOp, error) {
	var err error
	t.ops, err = t.shaper.Shape(t.primary, text, t.ops[:0])
	if err != nil {
		return out, err
	}
	var drop int32
	var fallbackID uintptr
	if t.fallback != nil {
		drop = int32(t.primary.Ascent() - t.fallback.Ascent())
		fallbackID = t.fallback.ID()
	}
	for _, op := range t.ops {
		g := glyphOp{offset: op.Offset, glyph: op.Glyph, x: op.X, y: op.Y, w: op.W, h: op.H}
		if fallbackID != 0 && op.Face == fallbackID {
			g.from = fromFallback
			g.y += drop
		}
		out = append(out, g)
	}
	return out, nil
}

func (t *ttfFace) prefixWidths(text string, ends, out []int32) error {
	return t.primary.PrefixWidths(text, ends, out)
}

func (t *ttfFace) glyphImage(index uint32) (glyphImage, error) {
	img, err := t.primary.GlyphImage(index)
	if err != nil {
		return glyphImage{}, err
	}
	return glyphImage{w: img.W, h: img.H, colour: img.Colour, pixels: img.Pixels}, nil
}

func (t *ttfFace) close() {
	t.shaper.Close()
	t.primary.Close()
	t.fallback.Close()
}
