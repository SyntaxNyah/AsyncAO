package ui

import "testing"

// TestCloseTopOverlay pins Esc's "back out one layer" behaviour: it closes the
// single topmost overlay (dropdown → modal → floating panel), reports whether it
// closed anything, and leaves the rest for the next press.
func TestCloseTopOverlay(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)

	if a.closeTopOverlay() {
		t.Fatal("nothing open: closeTopOverlay should return false")
	}

	// A floating panel closes and reports true.
	a.activeScreen().showMessages = true
	if !a.closeTopOverlay() || a.activeScreen().showMessages {
		t.Errorf("showMessages should close (closed=%v)", !a.activeScreen().showMessages)
	}

	// Priority: a confirm modal closes before a floating panel.
	a.activeScreen().showMessages = true
	a.activeScreen().banBoxKind = 1
	if !a.closeTopOverlay() {
		t.Fatal("should close the modal")
	}
	if a.activeScreen().banBoxKind != 0 {
		t.Error("ban confirm should close before the panel")
	}
	if !a.activeScreen().showMessages {
		t.Error("the panel must survive until the modal is gone")
	}
	if !a.closeTopOverlay() || a.activeScreen().showMessages {
		t.Error("the next press should close the panel")
	}

	// A dropdown wins over everything.
	a.activeScreen().showMessages = true
	a.ctx.ddOpen = "swatch"
	a.closeTopOverlay()
	if a.ctx.ddOpen != "" {
		t.Error("an open dropdown should close first")
	}
	if !a.activeScreen().showMessages {
		t.Error("the panel must survive while a dropdown was open")
	}
}

// TestCapturingKey pins that the Esc handler stands down while a key-bind capture
// is armed (those use Esc to cancel).
func TestCapturingKey(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.macroBind = -1 // mirror the real App default (NewApp sets -1 = no macro armed)
	if a.capturingKey() {
		t.Fatal("fresh app should not be capturing a key (macroBind must default to -1)")
	}
	a.shownameBindFor = "Judge"
	if !a.capturingKey() {
		t.Error("an armed hotkey capture should report capturingKey")
	}
	a.shownameBindFor = ""
	a.macroBind = 0 // 0 = armed (slot 0)
	if !a.capturingKey() {
		t.Error("an armed macro capture should report capturingKey")
	}
}
