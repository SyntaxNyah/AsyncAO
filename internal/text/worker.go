package text

import (
	"runtime"
	"slices"
	"sync"
)

// requestQueueCap bounds the requests waiting for the worker; a caller past it waits for a place.
const requestQueueCap = 64

// shaper measures, shapes and rasterises with the faces of one thread, which is the only one that may call it.
type shaper struct {
	faces *faceSet
	// ops and starts are scratch for one shaping.
	ops    []glyphOp
	starts []int32
}

func newShaper(s *System) *shaper { return &shaper{faces: newFaceSet(s)} }

// worker is a thread locked to its goroutine, so the faces it opens stay on one OS thread until it closes them. It
// serves every thread other than the main one.
type worker struct {
	*shaper
	sys   *System
	queue chan *request
	sweep chan struct{}
}

func newWorker(s *System) *worker {
	return &worker{
		shaper: newShaper(s),
		sys:    s,
		queue:  make(chan *request, requestQueueCap),
		sweep:  make(chan struct{}, 1),
	}
}

// wake asks the worker to close the faces of released fonts.
func (w *worker) wake() {
	select {
	case w.sweep <- struct{}{}:
	default:
	}
}

func (w *worker) run(done *sync.WaitGroup) {
	defer done.Done()
	runtime.LockOSThread()
	defer w.faces.closeAll()
	for {
		select {
		case req := <-w.queue:
			req.reply <- w.serve(req)
		case <-w.sweep:
			w.faces.dropStale()
		case <-w.sys.quit:
			return
		}
	}
}

func (sh *shaper) serve(req *request) reply {
	switch req.kind {
	case kindShape:
		return sh.shape(req.text, req.style)
	case kindRaster:
		return sh.rasterise(req.keys)
	default:
		return sh.measureLine(req.style)
	}
}

func lineMetrics(f face) Metrics {
	return Metrics{
		Height:      float32(f.height()),
		Ascent:      float32(f.ascent()),
		LineSpacing: float32(max(f.height(), f.lineSkip())),
	}
}

func (sh *shaper) measureLine(style Style) reply {
	f := sh.faces.get(style)
	if f == nil {
		return reply{}
	}
	return reply{m: lineMetrics(f), ok: true}
}

// shape builds the run of text: one SDL_ttf shaping for the glyphs and one pass for the width after each rune.
func (sh *shaper) shape(text string, style Style) reply {
	f := sh.faces.get(style)
	if f == nil {
		return reply{}
	}
	var err error
	if sh.ops, err = f.shape(text, sh.ops[:0]); err != nil {
		return reply{}
	}
	sh.starts = sh.starts[:0]
	for i := range text {
		sh.starts = append(sh.starts, int32(i))
	}
	runes := len(sh.starts)
	sh.starts = append(sh.starts, int32(len(text)))
	advance := make([]int32, runes+1)
	if err := f.prefixWidths(text, sh.starts[1:], advance[1:]); err != nil {
		return reply{}
	}
	m := lineMetrics(f)
	m.Width = float32(advance[runes])
	run := &Run{text: text, advance: advance, metrics: m}
	run.glyphs = make([]runGlyph, 0, min(len(sh.ops), maxRunGlyphs))
	for _, op := range sh.ops {
		if len(run.glyphs) == maxRunGlyphs {
			break
		}
		if op.w <= 0 || op.h <= 0 {
			continue
		}
		font := style.Font
		if op.from == fromFallback {
			font = style.Fallback
		}
		index, _ := slices.BinarySearch(sh.starts[:runes], op.offset)
		if index == runes || sh.starts[index] != op.offset { // an offset inside a rune belongs to that rune
			index--
		}
		run.glyphs = append(run.glyphs, runGlyph{
			key: glyphKey{font: font, size: int32(style.Size), bold: style.Bold, italic: style.Italic, index: op.glyph},
			x:   op.x, y: op.y, w: op.w, h: op.h, rune: int32(max(index, 0)),
		})
	}
	return reply{run: run, ok: true}
}

// rasterised is one glyph image the worker made, or w and h zero when the glyph has none.
type rasterised struct {
	key   glyphKey
	image glyphImage
}

// rasterise draws each glyph with a plain face of its own font, on this thread.
func (sh *shaper) rasterise(keys []glyphKey) reply {
	out := make([]rasterised, 0, len(keys))
	for _, key := range keys {
		r := rasterised{key: key}
		if f := sh.faces.get(Style{Font: key.font, Size: int(key.size), Bold: key.bold, Italic: key.italic}); f != nil {
			if img, err := f.glyphImage(key.index); err == nil {
				r.image = img
			}
		}
		out = append(out, r)
	}
	return reply{images: out, ok: true}
}
