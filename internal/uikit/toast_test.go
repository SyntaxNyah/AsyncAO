package uikit

import (
	"testing"
	"time"
)

const toastTestStartUnix = 100

func TestToastReplacesPrevious(t *testing.T) {
	start := time.Unix(toastTestStartUnix, 0)
	replacement := start.Add(toastShowDuration)
	var toast Toast
	toast.Show("first", start)
	toast.Show("second", replacement)
	if got := toast.Line(replacement.Add(time.Second)); got != "second" {
		t.Fatalf("Line() = %q, want the replacement and its new lifetime", got)
	}
	toast.Clear()
	if got := toast.Line(replacement); got != "" {
		t.Fatalf("Line() after Clear = %q, want empty", got)
	}
}

func TestToastExpiresOnTime(t *testing.T) {
	start := time.Unix(toastTestStartUnix, 0)
	var toast Toast
	toast.Show("notice", start)
	if got := toast.Line(start.Add(toastShowDuration - time.Nanosecond)); got != "notice" {
		t.Fatalf("Line() before expiry = %q, want notice", got)
	}
	if got := toast.Line(start.Add(toastShowDuration)); got != "" {
		t.Fatalf("Line() at expiry = %q, want empty", got)
	}
}
