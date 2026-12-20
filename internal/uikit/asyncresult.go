package uikit

import (
	"context"
	"fmt"
	"log"
	"runtime/debug"
	"sync"
)

// AsyncResult owns one cancellable background operation and its single result.
type AsyncResult[T any] struct {
	mu     sync.Mutex
	wake   func()
	cancel context.CancelFunc
	gen    uint64
	busy   bool
	ready  bool
	value  T
	err    error
}

// NewAsyncResult returns an empty result that calls wake when its work finishes.
func NewAsyncResult[T any](wake func()) *AsyncResult[T] {
	return &AsyncResult[T]{wake: wake}
}

// Start runs fn in one goroutine, or returns false while this result is busy.
func (p *AsyncResult[T]) Start(what string, fn func(context.Context) (T, error)) bool {
	if p == nil {
		return false
	}
	p.mu.Lock()
	if p.busy {
		p.mu.Unlock()
		return false
	}
	ctx, cancel := context.WithCancel(context.Background())
	p.gen++
	gen := p.gen
	p.cancel = cancel
	p.busy = true
	p.ready = false
	var zero T
	p.value = zero
	p.err = nil
	p.mu.Unlock()

	go p.run(what, gen, ctx, fn)
	return true
}

func (p *AsyncResult[T]) run(what string, gen uint64, ctx context.Context, fn func(context.Context) (T, error)) {
	var value T
	var err error
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%s panic: %v", what, r)
			log.Printf("%s panic: %v\n%s", what, r, debug.Stack())
		}
		p.finish(gen, value, err)
	}()
	value, err = fn(ctx)
}

func (p *AsyncResult[T]) finish(gen uint64, value T, err error) {
	p.mu.Lock()
	var cancel context.CancelFunc
	if p.gen == gen {
		p.busy = false
		p.ready = true
		p.value = value
		p.err = err
		cancel = p.cancel
		p.cancel = nil
	}
	wake := p.wake
	p.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if wake != nil {
		wake()
	}
}

// Busy reports whether the current operation has not finished or been cancelled.
func (p *AsyncResult[T]) Busy() bool {
	if p == nil {
		return false
	}
	p.mu.Lock()
	busy := p.busy
	p.mu.Unlock()
	return busy
}

// Take returns a finished result once. Cancelled and superseded work returns nothing.
func (p *AsyncResult[T]) Take() (T, error, bool) {
	if p == nil {
		var zero T
		return zero, nil, false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.ready {
		var zero T
		return zero, nil, false
	}
	value, err := p.value, p.err
	p.ready = false
	var zero T
	p.value = zero
	p.err = nil
	return value, err, true
}

// Cancel supersedes the current operation and drops its result when it finishes.
func (p *AsyncResult[T]) Cancel() {
	if p == nil {
		return
	}
	p.mu.Lock()
	p.gen++
	cancel := p.cancel
	p.cancel = nil
	p.busy = false
	p.ready = false
	var zero T
	p.value = zero
	p.err = nil
	p.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}
