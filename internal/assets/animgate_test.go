package assets

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestAnimGateLimitsConcurrency(t *testing.T) {
	g := newAnimGate(2)

	var inFlight atomic.Int64
	var peak atomic.Int64
	var wg sync.WaitGroup

	const n = 16
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			g.acquire()
			defer g.release()
			cur := inFlight.Add(1)
			for {
				p := peak.Load()
				if cur <= p || peak.CompareAndSwap(p, cur) {
					break
				}
			}
			time.Sleep(5 * time.Millisecond)
			inFlight.Add(-1)
		}()
	}
	wg.Wait()

	if got := peak.Load(); got > 2 {
		t.Fatalf("peak in-flight %d exceeds gate limit 2", got)
	}
}

// Waiters go in by arrival order, so a small loop that came first isn't left behind a long animation that came later.
func TestAnimGateAdmitsWaitersInArrivalOrder(t *testing.T) {
	const waiters = 8
	g := newAnimGate(1)
	g.acquire()
	order := make(chan int, waiters)
	for i := range waiters {
		go func() {
			g.acquire()
			order <- i
			g.release()
		}()
		for queued := false; !queued; time.Sleep(time.Millisecond) {
			g.mu.Lock()
			queued = len(g.waiting) == i+1
			g.mu.Unlock()
		}
	}
	g.release()
	for want := range waiters {
		select {
		case got := <-order:
			if got != want {
				t.Fatalf("waiter %d went in at turn %d", got, want)
			}
		case <-time.After(time.Second):
			t.Fatalf("waiter %d never went in", want)
		}
	}
}
