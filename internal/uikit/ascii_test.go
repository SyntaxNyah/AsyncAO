package uikit

import "testing"

// TestIsASCII pins the cheap gate that keeps plain fields on the single-font fast path.
func TestIsASCII(t *testing.T) {
	for _, s := range []string{"", "hello", "a/b [shake] 123! ~done"} {
		if !isASCII(s) {
			t.Errorf("isASCII(%q) = false, want true", s)
		}
	}
	for _, s := range []string{"héllo", "emoji 😀", "Привет", "日本語"} {
		if isASCII(s) {
			t.Errorf("isASCII(%q) = true, want false", s)
		}
	}
}
