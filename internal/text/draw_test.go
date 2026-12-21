package text

import (
	"os"
	"testing"
	"unsafe"

	"golang.org/x/image/font/gofont/goregular"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
)

const (
	canvasSize  = 256
	drawSize    = 24
	bigFakePx   = 100
	fakeSizes   = 12
	runeRows    = 26
	shiftPixels = 40
)

var white = sdl.Color{R: 255, G: 255, B: 255, A: 255}

// newCanvas is a software renderer on the dummy video driver, cleared to black.
func newCanvas(tb testing.TB) *sdl.Renderer {
	tb.Helper()
	os.Setenv("SDL_VIDEODRIVER", "dummy")
	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		tb.Skipf("SDL unavailable: %v", err)
	}
	win, err := sdl.CreateWindow("text", 0, 0, canvasSize, canvasSize, sdl.WINDOW_HIDDEN)
	if err != nil {
		sdl.Quit()
		tb.Skipf("window unavailable: %v", err)
	}
	ren, err := sdl.CreateRenderer(win, -1, sdl.RENDERER_SOFTWARE)
	if err != nil {
		win.Destroy()
		sdl.Quit()
		tb.Skipf("software renderer unavailable: %v", err)
	}
	tb.Cleanup(func() {
		ren.Destroy()
		win.Destroy()
		sdl.Quit()
	})
	_ = ren.SetDrawColor(0, 0, 0, 255)
	_ = ren.Clear()
	return ren
}

// pixels reads the canvas as RGBA bytes.
func pixels(tb testing.TB, ren *sdl.Renderer) []byte {
	tb.Helper()
	buf := make([]byte, canvasSize*canvasSize*bytesPerPixel)
	if err := ren.ReadPixels(nil, uint32(sdl.PIXELFORMAT_ABGR8888), unsafe.Pointer(&buf[0]), canvasSize*bytesPerPixel); err != nil {
		tb.Fatalf("read pixels: %v", err)
	}
	return buf
}

func inked(buf []byte) int {
	n := 0
	for i := 0; i < len(buf); i += bytesPerPixel {
		if buf[i]|buf[i+1]|buf[i+2] != 0 {
			n++
		}
	}
	return n
}

func realSystem(tb testing.TB) (*System, FontRef) {
	tb.Helper()
	becomeMainThread(tb)
	s, err := newSystem(threadChecked{ttfBinding{}})
	if err != nil {
		tb.Skipf("SDL_ttf unavailable: %v", err)
	}
	tb.Cleanup(s.Close)
	return s, s.AddFont(goregular.TTF)
}

func clearCanvas(ren *sdl.Renderer) {
	_ = ren.SetDrawColor(0, 0, 0, 255)
	_ = ren.Clear()
}

func TestDrawTintsGlyphsFromTheAtlas(t *testing.T) {
	ren := newCanvas(t)
	s, ref := realSystem(t)
	run := s.Shape("Hello", Style{Font: ref, Size: drawSize})
	s.Draw(ren, run, 0, 0, Paint{Color: sdl.Color{R: 255, A: 255}})
	buf := pixels(t, ren)
	if inked(buf) == 0 {
		t.Fatal("nothing was drawn")
	}
	for i := 0; i < len(buf); i += bytesPerPixel {
		if buf[i+1] != 0 || buf[i+2] != 0 {
			t.Fatal("a red text drew a pixel with green or blue")
		}
	}
	if len(s.atlasFor(ren).pages) != 1 {
		t.Fatal("one short run used more than one atlas page")
	}
}

func TestDrawLimitRevealsRunes(t *testing.T) {
	ren := newCanvas(t)
	s, ref := realSystem(t)
	run := s.Shape("Hello world", Style{Font: ref, Size: drawSize})
	s.Draw(ren, run, 0, 0, Paint{Color: white, Limit: 2})
	few := inked(pixels(t, ren))
	clearCanvas(ren)
	s.Draw(ren, run, 0, 0, Paint{Color: white})
	if all := inked(pixels(t, ren)); few == 0 || all <= few {
		t.Fatalf("2 runes inked %d pixels, all of them %d", few, all)
	}
}

func TestDrawOneGeometryCallPerPage(t *testing.T) {
	ren := newCanvas(t)
	s, ref := realSystem(t)
	run := s.Shape("Many glyphs in one run", Style{Font: ref, Size: drawSize})
	s.Draw(ren, run, 0, 0, Paint{Color: white})
	before := ren.Calls()
	s.Draw(ren, run, 0, 0, Paint{Color: white})
	if got := ren.Calls() - before; got != 1 {
		t.Fatalf("a warm run made %d SDL calls, want 1", got)
	}
}

func TestDrawWarmRunDoesNotAllocate(t *testing.T) {
	ren := newCanvas(t)
	s, ref := realSystem(t)
	run := s.Shape("Warm draw", Style{Font: ref, Size: drawSize})
	paint := Paint{Color: white}
	s.Draw(ren, run, 0, 0, paint)
	if n := testing.AllocsPerRun(100, func() { s.Draw(ren, run, 0, 0, paint) }); n != 0 {
		t.Fatalf("a warm Draw allocated %v times", n)
	}
	effect := func(rune int) GlyphPaint { return GlyphPaint{DY: int32(rune), Color: white, Alpha: 1} }
	paint.PerRune = effect
	if n := testing.AllocsPerRun(100, func() { s.Draw(ren, run, 0, 0, paint) }); n != 0 {
		t.Fatalf("a warm Draw with per-rune paint allocated %v times", n)
	}
}

// TestTextEffectsUseGlyphRuns moves one rune of a run and checks only that rune's quad moved.
func TestTextEffectsUseGlyphRuns(t *testing.T) {
	ren := newCanvas(t)
	s, ref := realSystem(t)
	run := s.Shape("II", Style{Font: ref, Size: drawSize})
	s.Draw(ren, run, 0, 0, Paint{Color: white})
	still := pixels(t, ren)
	clearCanvas(ren)
	s.Draw(ren, run, 0, 0, Paint{Color: white, PerRune: func(rune int) GlyphPaint {
		gp := GlyphPaint{Color: white, Alpha: 1}
		if rune == 1 {
			gp.DX = shiftPixels
		}
		return gp
	}})
	moved := pixels(t, ren)
	columns := func(buf []byte) (first, last int) {
		first, last = -1, -1
		for x := range canvasSize {
			for y := range canvasSize {
				if buf[(y*canvasSize+x)*bytesPerPixel] != 0 {
					if first < 0 {
						first = x
					}
					last = x
				}
			}
		}
		return first, last
	}
	f0, l0 := columns(still)
	f1, l1 := columns(moved)
	if f0 != f1 || l1 != l0+shiftPixels {
		t.Fatalf("ink columns %d-%d, moved %d-%d: only the second I should shift by %d", f0, l0, f1, l1, shiftPixels)
	}
}

func TestDrawScaleAndAlpha(t *testing.T) {
	ren := newCanvas(t)
	s, ref := realSystem(t)
	run := s.Shape("Hi", Style{Font: ref, Size: drawSize})
	s.Draw(ren, run, 0, 0, Paint{Color: white})
	normal := inked(pixels(t, ren))
	clearCanvas(ren)
	s.Draw(ren, run, 0, 0, Paint{Color: white, Scale: 2})
	if doubled := inked(pixels(t, ren)); doubled < 3*normal {
		t.Fatalf("scale 2 inked %d pixels against %d", doubled, normal)
	}
	clearCanvas(ren)
	s.Draw(ren, run, 0, 0, Paint{Color: white, Alpha: 0.25})
	buf := pixels(t, ren)
	for i := 0; i < len(buf); i += bytesPerPixel {
		if buf[i] > channelMax/2 {
			t.Fatalf("quarter opacity drew a pixel at %d", buf[i])
		}
	}
}

func TestColourEmojiAtlasGlyph(t *testing.T) {
	emoji, err := os.ReadFile(twemojiPath)
	if err != nil {
		t.Skipf("Twemoji unavailable: %v", err)
	}
	ren := newCanvas(t)
	s, _ := realSystem(t)
	style := Style{Font: s.AddFont(emoji), Size: drawSize}
	run := s.Shape("\u2b50", style)
	// A black base colour must not blacken the emoji: it keeps its own colours.
	s.Draw(ren, run, 0, 0, Paint{Color: sdl.Color{A: 255}})
	buf := pixels(t, ren)
	var red, blue int
	for i := 0; i < len(buf); i += bytesPerPixel {
		red += int(buf[i])
		blue += int(buf[i+2])
	}
	if red == 0 || red <= blue {
		t.Fatalf("the star is not yellow: red %d, blue %d", red, blue)
	}
	// The same glyph through SDL_ttf's own surface path must agree on the colour of the middle pixel.
	rw, _ := sdl.RWFromMem(emoji)
	face, err := ttf.OpenFontRW(rw, 1, drawSize)
	if err != nil {
		t.Fatal(err)
	}
	defer face.Close()
	surf, err := face.RenderUTF8Blended("\u2b50", sdl.Color{R: 255, G: 255, B: 255, A: 255})
	if err != nil {
		t.Fatal(err)
	}
	defer surf.Free()
	clearCanvas(ren)
	tex, _ := ren.CreateTextureFromSurface(surf)
	defer func() { _ = tex.Destroy() }()
	_ = tex.SetBlendMode(sdl.BLENDMODE_BLEND)
	_ = ren.Copy(tex, nil, &sdl.Rect{W: surf.W, H: surf.H})
	ref := pixels(t, ren)
	var refRed int
	for i := 0; i < len(ref); i += bytesPerPixel {
		refRed += int(ref[i])
	}
	if diff := red - refRed; diff > refRed/10 || -diff > refRed/10 {
		t.Fatalf("atlas red total %d differs from the surface path %d by more than 10%%", red, refRed)
	}
}

// TestAtlasPageCapsAndLRU draws more glyphs than the atlas holds and checks the pages stay at their cap.
func TestAtlasPageCapsAndLRU(t *testing.T) {
	ren := newCanvas(t)
	s, _ := newFake(t)
	ref := s.AddFont(fontBytes(0))
	var runs []*Run
	for size := range fakeSizes * atlasMaxPages {
		runs = append(runs, s.Shape("abcdefghijklmnopqrstuvwxyz", Style{Font: ref, Size: bigFakePx - size}))
	}
	for _, run := range runs {
		s.Draw(ren, run, 0, 0, Paint{Color: white})
		if n := len(s.atlasFor(ren).pages); n > atlasMaxPages {
			t.Fatalf("%d atlas pages, cap %d", n, atlasMaxPages)
		}
	}
	a := s.atlasFor(ren)
	if len(a.pages) != atlasMaxPages {
		t.Fatalf("%d pages after filling the atlas, want %d", len(a.pages), atlasMaxPages)
	}
	if a.generation == 0 {
		t.Fatal("the atlas never evicted a page")
	}
	for key, e := range a.entries {
		if e.page != nil && a.pages[e.page.index] != e.page {
			t.Fatalf("entry %+v points at a page that is not in the atlas", key)
		}
	}
}

func TestAtlasEvictionHealsRun(t *testing.T) {
	ren := newCanvas(t)
	s, _ := newFake(t)
	ref := s.AddFont(fontBytes(0))
	first := s.Shape("abcdefghijklmnopqrstuvwxyz", Style{Font: ref, Size: bigFakePx})
	s.Draw(ren, first, 0, 0, Paint{Color: white})
	a := s.atlasFor(ren)
	generation := a.generation
	for size := 1; size <= fakeSizes*atlasMaxPages && a.generation == generation; size++ {
		s.Draw(ren, s.Shape("abcdefghijklmnopqrstuvwxyz", Style{Font: ref, Size: bigFakePx - size}), 0, 0, Paint{Color: white})
	}
	if a.generation == generation {
		t.Fatal("no eviction happened")
	}
	clearCanvas(ren)
	s.Draw(ren, first, 0, 0, Paint{Color: white})
	if inked(pixels(t, ren)) == 0 {
		t.Fatal("a run drawn after its glyphs were evicted drew nothing")
	}
	for i := range first.entries {
		if first.entries[i].page == nil || a.pages[first.entries[i].page.index] != first.entries[i].page {
			t.Fatal("the healed run still points at an evicted page")
		}
	}
}

func TestAtlasEntryCap(t *testing.T) {
	ren := newCanvas(t)
	s, _ := newFake(t)
	ref := s.AddFont(fontBytes(0))
	a := s.atlasFor(ren)
	for i := range atlasMaxEntries {
		a.entries[glyphKey{font: ref, size: 1, index: uint32(i)}] = &atlasEntry{}
	}
	s.Draw(ren, s.Shape("ab", Style{Font: ref, Size: 1}), 0, 0, Paint{Color: white})
	if len(a.entries) > atlasMaxEntries {
		t.Fatalf("%d atlas entries, cap %d", len(a.entries), atlasMaxEntries)
	}
}

func TestReleaseRendererDestroysPages(t *testing.T) {
	ren := newCanvas(t)
	s, ref := realSystem(t)
	s.Draw(ren, s.Shape("x", Style{Font: ref, Size: drawSize}), 0, 0, Paint{Color: white})
	before := ren.TextureStats.Destroyed
	s.ReleaseRenderer(ren)
	if ren.TextureStats.Destroyed != before+1 {
		t.Fatal("the atlas page survived ReleaseRenderer")
	}
	if len(s.atlases) != 0 {
		t.Fatal("the atlas stayed registered")
	}
}
