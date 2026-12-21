package text

import (
	"os"
	"testing"

	"golang.org/x/image/font/gofont/goregular"
)

const (
	baselineSize      = 12
	baselinePrimaryY  = 3
	baselineFallbackY = 2
	twemojiPath       = "../ui/fonts/Twemoji.ttf"
)

func TestShapeCachesByTextAndStyle(t *testing.T) {
	s, b := newFake(t)
	ref := s.AddFont(fontBytes(0))
	style := Style{Font: ref, Size: testSize}
	first := s.Shape("abc", style)
	if first == nil || first.Runes() != 3 || first.Advance(2) != 2*testSize || first.Metrics().Width != 3*testSize {
		t.Fatalf("shape = %+v", first)
	}
	if s.Shape("abc", style) != first {
		t.Fatal("the same text and style shaped twice")
	}
	if s.Shape("abc", Style{Font: ref, Size: testSize + 1}) == first {
		t.Fatal("another size shared a run")
	}
	if s.Shape("abc", Style{Font: ref, Size: testSize, Bold: true}) == first {
		t.Fatal("another weight shared a run")
	}
	if s.Shape("abd", style) == first {
		t.Fatal("another text shared a run")
	}
	if b.shaped != 4 {
		t.Fatalf("%d shapings for 4 distinct keys", b.shaped)
	}
	if n := testing.AllocsPerRun(100, func() { s.Shape("abc", style) }); n != 0 {
		t.Fatalf("a cached Shape allocated %v times", n)
	}
	if n := testing.AllocsPerRun(100, func() { s.Measure("abc", style) }); n != 0 {
		t.Fatalf("a cached Measure of text allocated %v times", n)
	}
}

func TestShapeCacheStaysUnderItsCaps(t *testing.T) {
	s, _ := newFake(t)
	ref := s.AddFont(fontBytes(0))
	style := Style{Font: ref, Size: 1}
	for i := range shapeCacheEntries + testCallers {
		s.Shape(string(rune('a'+i%26))+string(rune(0x100+i)), style)
	}
	s.cacheMu.RLock()
	n, bytes := len(s.runs), s.runBytes
	s.cacheMu.RUnlock()
	if n > shapeCacheEntries || bytes > shapeCacheBytes {
		t.Fatalf("%d cached runs and %d bytes, caps %d and %d", n, bytes, shapeCacheEntries, shapeCacheBytes)
	}
}

func TestShapeForgetsReleasedFonts(t *testing.T) {
	s, _ := newFake(t)
	ref := s.AddFont(fontBytes(0))
	style := Style{Font: ref, Size: testSize}
	s.Shape("abc", style)
	s.ReleaseFont(ref)
	if s.Shape("abc", style) != nil {
		t.Fatal("a released font still shaped")
	}
}

func TestShapeRunesAndLongTextCap(t *testing.T) {
	s, _ := newFake(t)
	ref := s.AddFont(fontBytes(0))
	run := s.Shape("héllo", Style{Font: ref, Size: 1})
	if run.Runes() != len("héllo")-1 {
		t.Fatalf("runes = %d", run.Runes())
	}
	long := make([]byte, maxRunGlyphs+testCallers)
	for i := range long {
		long[i] = 'x'
	}
	if got := s.Shape(string(long), Style{Font: ref, Size: 1}).glyphs; len(got) != maxRunGlyphs {
		t.Fatalf("glyphs = %d, cap %d", len(got), maxRunGlyphs)
	}
}

// TestFallbackGlyphBaseline pins SDL_ttf 3.2.2's fallback placement: it puts a fallback glyph by that face's own ascent,
// and a shaped run must put it on the first face's baseline.
func TestFallbackGlyphBaseline(t *testing.T) {
	emoji, err := os.ReadFile(twemojiPath)
	if err != nil {
		t.Skipf("Twemoji unavailable: %v", err)
	}
	becomeMainThread(t)
	s, err := newSystem(threadChecked{ttfBinding{}})
	if err != nil {
		t.Skipf("SDL_ttf unavailable: %v", err)
	}
	t.Cleanup(s.Close)
	style := Style{Font: s.AddFont(goregular.TTF), Size: baselineSize, Fallback: s.AddFont(emoji)}
	run := s.Shape("H\u2b50H", style)
	if run == nil || len(run.glyphs) != 3 {
		t.Fatalf("run = %+v", run)
	}
	want := []int32{baselinePrimaryY, baselineFallbackY, baselinePrimaryY}
	for i, g := range run.glyphs {
		if g.y != want[i] {
			t.Errorf("glyph %d (rune %d) at y %d, want %d", i, g.rune, g.y, want[i])
		}
	}
	if run.glyphs[1].key.font != style.Fallback || run.glyphs[0].key.font != style.Font {
		t.Fatal("glyphs name the wrong font")
	}
}
