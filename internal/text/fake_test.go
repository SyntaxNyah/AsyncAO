package text

import (
	"errors"
	"sync"

	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
)

// fakeBinding opens faces whose metrics follow their size and the first byte of their data (the leading), and
// counts what is open. It reads the real thread id so a thread-checked wrapper works over it.
type fakeBinding struct {
	mu        sync.Mutex
	started   int
	stopped   int
	opened    int
	openNow   int
	mostOpen  int
	inSize    int
	mostSize  int
	closeGate chan struct{}
	sizeGate  chan struct{}
	failOpen  bool
}

var _ binding = (*fakeBinding)(nil)

func (b *fakeBinding) start() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.started++
	return nil
}

func (b *fakeBinding) stop() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.stopped++
}

func (b *fakeBinding) thread() uint64 { return ttf.CurrentThread() }

func (b *fakeBinding) open(data []byte, size int) (face, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.failOpen {
		return nil, errors.New("fake: cannot open")
	}
	b.opened++
	b.openNow++
	b.mostOpen = max(b.mostOpen, b.openNow)
	return &fakeFace{b: b, px: size, leading: int(data[0])}, nil
}

func (b *fakeBinding) counts() (opened, openNow, mostOpen int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.opened, b.openNow, b.mostOpen
}

type fakeFace struct {
	b       *fakeBinding
	px      int
	leading int
}

func (f *fakeFace) height() int   { return f.px }
func (f *fakeFace) ascent() int   { return f.px - 1 }
func (f *fakeFace) lineSkip() int { return f.px + f.leading }

func (f *fakeFace) size(text string) (w, h int, err error) {
	f.b.mu.Lock()
	f.b.inSize++
	f.b.mostSize = max(f.b.mostSize, f.b.inSize)
	gate := f.b.sizeGate
	f.b.mu.Unlock()
	if gate != nil {
		<-gate
	}
	f.b.mu.Lock()
	f.b.inSize--
	f.b.mu.Unlock()
	return len(text) * f.px, f.px, nil
}

func (f *fakeFace) close() {
	if gate := f.b.closeGate; gate != nil {
		<-gate
	}
	f.b.mu.Lock()
	defer f.b.mu.Unlock()
	f.b.openNow--
}
