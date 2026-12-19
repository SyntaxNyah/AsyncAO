package uikit

import (
	"os"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/platform"
)

// TestInvisibleRunesNeverQueueACensusLookup pins that formatting characters are
// not treated as missing fonts. They are supposed to render as nothing, they are
// rarely in any cmap, and chasing them would spend the bounded census queue (and
// the bounded face slots) on characters that are invisible when they WORK.
func TestInvisibleRunesNeverQueueACensusLookup(t *testing.T) {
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
			t.Errorf("U+%04X is real text and must still be able to ask the census for a font", r)
		}
	}
}

// TestMissingRuneQueueIsBoundedAndDedupes pins the render-thread side: a fixed
// array that never allocates, dedupes within a frame, and simply stops accepting
// once full — a paragraph of unknown runes needs one answer, not four hundred.
func TestMissingRuneQueueIsBoundedAndDedupes(t *testing.T) {
	c := NewBareCtx(nil, nil)
	for i := 0; i < CensusQueueCap*4; i++ {
		c.Fonts.noteUncovered(rune(0x10000 + i))
	}
	if c.Fonts.missingN != CensusQueueCap {
		t.Errorf("queued %d runes, want the cap %d", c.Fonts.missingN, CensusQueueCap)
	}
	got := c.Fonts.TakeMissingRunes(nil)
	if len(got) != CensusQueueCap {
		t.Errorf("drained %d runes, want %d", len(got), CensusQueueCap)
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

	// The drain reuses the caller's buffer, so it must not allocate.
	buf := make([]rune, 0, CensusQueueCap)
	if n := testing.AllocsPerRun(100, func() {
		c.Fonts.noteUncovered('ก')
		buf = c.Fonts.TakeMissingRunes(buf)
	}); n != 0 {
		t.Errorf("the missing-rune drain allocates %v per frame, want 0", n)
	}
}

// TestScaledChatboxStillAsksTheCensus pins the census hand-off on the DEVICE
// resolver, not just the 1:1 one.
//
// deviceCoverRunes delegates upward only at exactly 100%; every other UI scale
// runs its own loop. Auto-scale ships ON and a maximised 1080p window lands
// around 130%, so the un-delegated branch is the COMMON case — leaving the
// hand-off out of it meant the IC chatbox, the surface the whole fix was written
// for, never once asked the census for a font it was missing.
func TestScaledChatboxStillAsksTheCensus(t *testing.T) {
	ren, cleanup := newCaptureHarness(t)
	defer cleanup()
	c, err := NewCtx(ren, nil)
	if err != nil {
		t.Skipf("Ctx unavailable: %v", err)
	}
	defer c.Destroy()

	var loaded [][]byte
	for _, p := range platform.SystemFonts().Fallback {
		if b, err := os.ReadFile(p); err == nil && len(b) > 0 {
			loaded = append(loaded, b)
		}
	}
	if len(loaded) == 0 {
		t.Skip("no system fallback face installed")
	}
	c.Fonts.SetFallbacks(loaded)

	const hieroglyph = '\U00013000' // in no curated face — the census's whole reason to exist
	for _, pct := range []int{100, 125, 150, 200} {
		c.Scale.SetUI(pct)
		primary := c.Fonts.ChatFor(DefaultScalePct, "warm the set")
		if primary == nil {
			t.Skip("no chat face")
		}
		c.Fonts.missingN = 0
		c.Fonts.deviceCoverRunes(primary, []rune{hieroglyph})
		if c.Fonts.missingN == 0 {
			t.Errorf("at %d%% UI scale an uncoverable chatbox rune queued nothing — the census is never asked at this scale", pct)
		}
	}
}
