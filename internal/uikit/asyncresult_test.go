package uikit

import (
	"bytes"
	"context"
	"log"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const (
	asyncResultTestTimeout = 5 * time.Second
	asyncResultTestAnswer  = 42
)

func waitAsyncResultWake(t *testing.T, wake <-chan struct{}) {
	t.Helper()
	select {
	case <-wake:
	case <-time.After(asyncResultTestTimeout):
		t.Fatal("async result did not finish")
	}
}

func TestAsyncResultTakeOnce(t *testing.T) {
	wake := make(chan struct{}, 1)
	result := NewAsyncResult[int](nil, func() { wake <- struct{}{} })
	if !result.Start("answer", func(context.Context) (int, error) { return asyncResultTestAnswer, nil }) {
		t.Fatal("first start refused")
	}
	if result.Start("duplicate", func(context.Context) (int, error) { return 0, nil }) {
		t.Fatal("second start did not report busy")
	}
	waitAsyncResultWake(t, wake)
	value, err, ok := result.Take()
	if !ok || err != nil || value != asyncResultTestAnswer {
		t.Fatalf("Take = (%d, %v, %v), want (%d, nil, true)", value, err, ok, asyncResultTestAnswer)
	}
	if _, _, ok := result.Take(); ok {
		t.Fatal("Take returned the same result twice")
	}
}

func TestAsyncResultCancelDropsLateResult(t *testing.T) {
	wake := make(chan struct{}, 1)
	result := NewAsyncResult[int](nil, func() { wake <- struct{}{} })
	result.Start("cancelled", func(ctx context.Context) (int, error) {
		<-ctx.Done()
		return asyncResultTestAnswer, nil
	})
	result.Cancel()
	waitAsyncResultWake(t, wake)
	if result.Busy() {
		t.Fatal("cancelled result is busy")
	}
	if value, _, ok := result.Take(); ok {
		t.Fatalf("cancelled result returned %d", value)
	}
}

func TestAsyncResultPanicIsRecoveredAndReported(t *testing.T) {
	var logs bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(previous) })

	wake := make(chan struct{}, 1)
	result := NewAsyncResult[int](nil, func() { wake <- struct{}{} })
	result.Start("test operation", func(context.Context) (int, error) { panic("broken") })
	waitAsyncResultWake(t, wake)
	if _, err, ok := result.Take(); !ok || err == nil || !strings.Contains(err.Error(), "broken") {
		t.Fatalf("panic Take error = %v, ok = %v", err, ok)
	}
	if output := logs.String(); !strings.Contains(output, "test operation panic: broken") || !strings.Contains(output, "goroutine") {
		t.Fatalf("panic was not reported with its stack: %q", output)
	}
}

func TestAsyncGroupCloseCancelsAndJoinsRunningWork(t *testing.T) {
	group := NewAsyncGroup()
	started := make(chan struct{})
	var returned atomic.Bool
	result := NewAsyncResult[int](group, nil)
	result.Start("blocked work", func(ctx context.Context) (int, error) {
		close(started)
		<-ctx.Done()
		returned.Store(true)
		return 0, ctx.Err()
	})
	<-started
	if !group.Close() {
		t.Fatal("Close gave up on work that stops when cancelled")
	}
	if !returned.Load() {
		t.Error("Close returned before the work did")
	}
}
