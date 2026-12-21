package mainwait

import (
	"testing"
	"time"
)

func TestWaitWithinBoundIsNotRecorded(t *testing.T) {
	m := New()
	m.Wait("quick", 0, func() {})
	m.Wait("bounded", 20*time.Millisecond, func() { time.Sleep(5 * time.Millisecond) })
	if count, _ := m.Totals(); count != 0 {
		t.Fatalf("recorded %d overruns, want 0", count)
	}
}

func TestWaitPastBoundIsRecordedWithItsSite(t *testing.T) {
	m := New()
	m.Wait("slow", 0, func() { time.Sleep(3 * Threshold) })
	count, worst := m.Totals()
	if count != 1 || worst.Site != "slow" || worst.Waited < 3*Threshold {
		t.Fatalf("totals = %d, %+v; want one overrun at slow of at least %v", count, worst, 3*Threshold)
	}
}

func TestEndFrameCountsOnlyThatFrame(t *testing.T) {
	m := New()
	m.Wait("a", 0, func() { time.Sleep(3 * Threshold) })
	if count, worst := m.EndFrame(); count != 1 || worst.Site != "a" {
		t.Fatalf("first frame = %d, %+v", count, worst)
	}
	if count, _ := m.EndFrame(); count != 0 {
		t.Fatalf("second frame = %d, want 0", count)
	}
	if total, _ := m.Totals(); total != 1 {
		t.Fatalf("total = %d, want 1 kept across frames", total)
	}
}
