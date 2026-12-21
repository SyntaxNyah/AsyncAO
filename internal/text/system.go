package text

import (
	"sync"
	"sync/atomic"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// System owns every font file and face of the client; the composition root builds one and passes it down.
type System struct {
	bind  binding
	fonts *fontTable
	// main shapes for the thread that built the System, with faces only that thread touches; measure serves every
	// other thread.
	main       *shaper
	mainThread uint64
	mainSweep  atomic.Bool
	measure    *worker
	quit       chan struct{}
	done       sync.WaitGroup
	closing    sync.Once

	cacheMu  sync.RWMutex
	metrics  map[Style]Metrics
	runs     map[shapeKey]*Run
	runBytes int

	atlasMu sync.Mutex
	atlases map[*sdl.Renderer]*atlas
}

// New starts the font library and the thread that measures text for threads other than the caller's, which must be the
// main thread: it shapes and measures on its own faces and calls Close.
func New() (*System, error) { return newSystem(ttfBinding{}) }

func newSystem(b binding) (*System, error) {
	if err := b.start(); err != nil {
		return nil, err
	}
	s := &System{
		bind:    b,
		fonts:   newFontTable(),
		quit:    make(chan struct{}),
		metrics: make(map[Style]Metrics, metricsCacheCap),
		runs:    make(map[shapeKey]*Run, shapeCacheEntries),
		atlases: map[*sdl.Renderer]*atlas{},
	}
	s.mainThread = b.thread()
	s.main = newShaper(s)
	s.measure = newWorker(s)
	s.done.Add(1)
	go s.measure.run(&s.done)
	return s, nil
}

// Close, on the main thread, closes its faces and stops the worker, which closes its faces on its own thread, then frees the font bytes and stops the
// library. It is safe to call twice and on nil.
func (s *System) Close() {
	if s == nil {
		return
	}
	s.closing.Do(func() {
		close(s.quit)
		s.done.Wait()
		s.main.faces.closeAll()
		s.fonts.clear()
		s.bind.stop()
	})
}

// AddFont registers font bytes, which the caller must not change, and returns the reference styles name them by.
// Registering the same slice again returns the same reference and counts one more ReleaseFont. The zero reference
// means the caps on font files or bytes are reached.
func (s *System) AddFont(data []byte) FontRef {
	if s == nil {
		return FontRef{}
	}
	return s.fonts.add(data)
}

// FontData returns the bytes behind ref, or nil when ref is stale. The caller must not change them.
func (s *System) FontData(ref FontRef) []byte {
	if s == nil {
		return nil
	}
	return s.fonts.data(ref)
}

// ReleaseFont undoes one AddFont. The last release makes ref stale at once; the bytes stay until the faces made
// from them close.
func (s *System) ReleaseFont(ref FontRef) {
	if s == nil || !s.fonts.release(ref) {
		return
	}
	s.forget(ref)
	s.mainSweep.Store(true)
	s.measure.wake()
}
