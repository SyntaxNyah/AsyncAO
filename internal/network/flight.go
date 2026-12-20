package network

import (
	"context"
	"sync"
)

// maxAssetFlights bounds the deduplication table; past it, calls still run and wait but are not shared.
const maxAssetFlights = 1024

// flight is one upstream fetch. Its result is published by closing done, so every waiter shares one channel.
type flight struct {
	done chan struct{}
	data []byte
	err  error
}

// flightGroup deduplicates fetches by URL and lets each caller stop waiting without cancelling the upstream fetch.
type flightGroup struct {
	mu    sync.Mutex
	calls map[string]*flight
}

func (g *flightGroup) Do(ctx context.Context, url string, fn func() ([]byte, error)) ([]byte, error) {
	g.mu.Lock()
	call := g.calls[url]
	if call != nil {
		g.mu.Unlock()
		return waitFlight(ctx, call)
	}
	call = &flight{done: make(chan struct{})}
	mapped := len(g.calls) < maxAssetFlights
	if mapped {
		if g.calls == nil {
			g.calls = map[string]*flight{}
		}
		g.calls[url] = call
	}
	g.mu.Unlock()
	go g.run(url, call, mapped, fn)
	return waitFlight(ctx, call)
}

func (g *flightGroup) run(url string, call *flight, mapped bool, fn func() ([]byte, error)) {
	defer func() {
		g.mu.Lock()
		if mapped && g.calls[url] == call {
			delete(g.calls, url)
		}
		close(call.done)
		g.mu.Unlock()
	}()
	call.data, call.err = fn()
}

func waitFlight(ctx context.Context, call *flight) ([]byte, error) {
	select {
	case <-call.done:
		return call.data, call.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
