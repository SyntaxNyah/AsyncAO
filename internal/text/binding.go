package text

import (
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
)

// binding is the font library the System opens faces with; tests supply a second one.
type binding interface {
	start() error
	stop()
	open(data []byte, size int) (face, error)
	thread() uint64
}

// face is one open font. Its calls belong to the thread that opened it.
type face interface {
	height() int
	ascent() int
	lineSkip() int
	size(text string) (w, h int, err error)
	close()
}

type ttfBinding struct{}

var _ binding = ttfBinding{}

func (ttfBinding) start() error { return ttf.Init() }

func (ttfBinding) stop() { ttf.Quit() }

func (ttfBinding) thread() uint64 { return ttf.CurrentThread() }

func (ttfBinding) open(data []byte, size int) (face, error) {
	rw, err := sdl.RWFromMem(data)
	if err != nil {
		return nil, err
	}
	f, err := ttf.OpenFontRW(rw, 1, size)
	if err != nil {
		return nil, err
	}
	return ttfFace{f}, nil
}

type ttfFace struct{ f *ttf.Font }

func (t ttfFace) height() int   { return t.f.Height() }
func (t ttfFace) ascent() int   { return t.f.Ascent() }
func (t ttfFace) lineSkip() int { return t.f.LineSkip() }
func (t ttfFace) close()        { t.f.Close() }

func (t ttfFace) size(text string) (w, h int, err error) { return t.f.SizeUTF8(text) }
