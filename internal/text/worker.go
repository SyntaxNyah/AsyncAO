package text

import (
	"runtime"
	"sync"
)

// requestQueueCap bounds the measurements waiting for the worker; a caller past it waits for a place.
const requestQueueCap = 64

// worker is a thread locked to its goroutine, so the faces it opens stay on one OS thread until it closes them.
type worker struct {
	sys   *System
	queue chan *request
	sweep chan struct{}
	faces *faceSet
}

func newWorker(s *System) *worker {
	return &worker{
		sys:   s,
		queue: make(chan *request, requestQueueCap),
		sweep: make(chan struct{}, 1),
		faces: newFaceSet(s),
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

func (w *worker) serve(req *request) reply {
	f := w.faces.get(req.style)
	if f == nil {
		return reply{}
	}
	m := Metrics{
		Height:      float32(f.height()),
		Ascent:      float32(f.ascent()),
		LineSpacing: float32(max(f.height(), f.lineSkip())),
	}
	if req.text != "" {
		width, height, err := f.size(req.text)
		if err != nil {
			return reply{}
		}
		m.Width, m.Height = float32(width), float32(height)
	}
	return reply{m: m, ok: true}
}
