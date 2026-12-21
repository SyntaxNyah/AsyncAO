package uikit

import (
	"context"
	"fmt"
	"log"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"
)

// asyncJoinWait bounds how long AsyncGroup.Close waits, so work stuck in a system call cannot hold quitting.
const asyncJoinWait = 2 * time.Second

// AsyncGroup is the set of operations that belong together, cancelled and joined as one. A nil group joins nothing.
type AsyncGroup struct {
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
	active atomic.Int64
}

// NewAsyncGroup returns an empty group.
func NewAsyncGroup() *AsyncGroup {
	ctx, cancel := context.WithCancel(context.Background())
	return &AsyncGroup{ctx: ctx, cancel: cancel}
}

// Running is how many operations of the group have not returned.
func (g *AsyncGroup) Running() int {
	if g == nil {
		return 0
	}
	return int(g.active.Load())
}

// Close cancels every running operation of the group and waits for them to return, up to asyncJoinWait; it reports
// whether they all did.
func (g *AsyncGroup) Close() bool {
	if g == nil {
		return true
	}
	g.cancel()
	joined := make(chan struct{})
	go func() {
		g.wg.Wait()
		close(joined)
	}()
	select {
	case <-joined:
		return true
	case <-time.After(asyncJoinWait):
		return false
	}
}

// AsyncResult owns one cancellable background operation and its single result.
type AsyncResult[T any] struct {
	group  *AsyncGroup
	mu     sync.Mutex
	wake   func()
	cancel context.CancelFunc
	gen    uint64
	busy   bool
	ready  bool
	value  T
	err    error
}

// NewAsyncResult returns an empty result that calls wake when its work finishes; its work belongs to group.
func NewAsyncResult[T any](group *AsyncGroup, wake func()) *AsyncResult[T] {
	return &AsyncResult[T]{group: group, wake: wake}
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
	parent := context.Background()
	if p.group != nil {
		parent = p.group.ctx
		p.group.wg.Add(1)
		p.group.active.Add(1)
	}
	ctx, cancel := context.WithCancel(parent)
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
		if p.group != nil {
			defer p.group.wg.Done()
			defer p.group.active.Add(-1)
		}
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
