package uikit

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/text/texttest"
)

// TestInvisibleRunesNeverQueueAFontLookup pins that formatting characters are not treated as missing fonts. They are
// supposed to render as nothing, they are rarely in any cmap, and chasing them would spend the bounded queue on
// characters that are invisible when they work.
func TestInvisibleRunesNeverQueueAFontLookup(t *testing.T) {
	invisible := []rune{
		0x00AD, 0x200B, 0x200C, 0x200D, 0x200E, 0x200F,
		0x202A, 0x202E, 0x2060, 0x2066, 0x2069, 0xFEFF,
		0xFE0E, 0xFE0F, 0xE0020, 0xE007F, 0xE0100,
	}
	for _, r := range invisible {
		if !isInvisibleRune(r) {
			t.Errorf("U+%04X should be treated as invisible formatting, not a missing glyph", r)
		}
	}
	visible := []rune{'A', 0x0410, 0x0E01, 0x4E00, 0x1F600, 0x20000, 0xFFFD}
	for _, r := range visible {
		if isInvisibleRune(r) {
			t.Errorf("U+%04X is real text and must still be able to ask the font database for a font", r)
		}
	}
}

// TestMissingRuneQueueIsBoundedAndDedupes pins the render-thread side: a fixed array that never allocates, dedupes
// within a frame, and stops accepting once full.
func TestMissingRuneQueueIsBoundedAndDedupes(t *testing.T) {
	c := NewBareCtx(nil, nil)
	for i := 0; i < DiscoveredQueueCap*4; i++ {
		c.Fonts.noteUncovered(rune(0x10000 + i))
	}
	if c.Fonts.missingN != DiscoveredQueueCap {
		t.Errorf("queued %d runes, want the cap %d", c.Fonts.missingN, DiscoveredQueueCap)
	}
	got := c.Fonts.TakeMissingRunes(nil)
	if len(got) != DiscoveredQueueCap {
		t.Errorf("drained %d runes, want %d", len(got), DiscoveredQueueCap)
	}
	if c.Fonts.missingN != 0 {
		t.Errorf("the queue must be empty after a drain, got %d", c.Fonts.missingN)
	}

	c.Fonts.noteUncovered('ก')
	c.Fonts.noteUncovered('ก')
	c.Fonts.noteUncovered('ก')
	if c.Fonts.missingN != 1 {
		t.Errorf("the same rune queued %d times in one frame, want 1", c.Fonts.missingN)
	}

	buf := make([]rune, 0, DiscoveredQueueCap)
	if n := testing.AllocsPerRun(100, func() {
		c.Fonts.noteUncovered('ก')
		buf = c.Fonts.TakeMissingRunes(buf)
	}); n != 0 {
		t.Errorf("the missing-rune drain allocates %v per frame, want 0", n)
	}
}

// TestScaledChatboxStillAsksTheFontDatabase pins the hand-off on the device resolver, not just the 1:1 one.
func TestScaledChatboxStillAsksTheFontDatabase(t *testing.T) {
	ren, cleanup := newCaptureHarness(t)
	defer cleanup()
	c, err := NewCtx(ren, nil, texttest.New(t))
	if err != nil {
		t.Skipf("Ctx unavailable: %v", err)
	}
	defer c.Destroy()

	loaded := systemFallbackFaces(t)
	if len(loaded) == 0 {
		t.Skip("no system fallback face installed")
	}
	c.Fonts.SetFallbacks(loaded)

	const hieroglyph = '\U00013000'
	for _, pct := range []int{100, 125, 150, 200} {
		c.Scale.SetUI(pct)
		primary := c.Fonts.ChatFor(DefaultScalePct, "warm the set")
		if primary == nil {
			t.Skip("no chat face")
		}
		c.Fonts.missingN = 0
		c.Fonts.deviceCoverRunes(primary, []rune{hieroglyph})
		if c.Fonts.missingN == 0 {
			t.Errorf("at %d%% UI scale an uncoverable chatbox rune queued nothing", pct)
		}
	}
}
