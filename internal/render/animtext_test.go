package render

import (
	"testing"
	"time"

	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/text"
	"github.com/SyntaxNyah/AsyncAO/internal/text/texttest"
)

// newAnimTestFace is a text system and Go Regular at size pixels.
func newAnimTestFace(t testing.TB, size int) (*text.System, text.Style) {
	t.Helper()
	sys := texttest.New(t)
	return sys, text.Style{Font: sys.AddFont(goregular.TTF), Size: size}
}

// monoFace is Go Mono at size pixels in sys.
func monoFace(sys *text.System, size int) text.Style {
	return text.Style{Font: sys.AddFont(gomono.TTF), Size: size}
}

var whiteInk = []sdl.Color{{R: 255, G: 255, B: 255, A: 255}}

// TestAnimatedTextDrawZeroAllocs is THE gate for #M5: the animated draw path is GATED out
// of BenchmarkRenderFrame (that renders plain text), so this is the only test that proves
// "no performance degradation" for the feature — drawing an animated message must allocate
// NOTHING per frame on a warm atlas. All three effects run so every branch is covered.
func TestAnimatedTextDrawZeroAllocs(t *testing.T) {
	ren, cleanup := newHeadlessRenderer(t)
	defer cleanup()
	sys, face := newAnimTestFace(t, 18)

	msg := "The quick brown fox jumps over the lazy dog!"
	n := len([]rune(msg))
	third := n / 3
	spans := []EffectSpan{
		{0, third, EffectShake},
		{third, third, EffectWave},
		{2 * third, n - 2*third, EffectRainbow},
	}
	at := RasterizeAnimated(sys, face, msg, spans, whiteInk, 1000, nil, 0)
	at.Draw(ren, 0, at.total, 10, 10, false) // warm the atlas

	if allocs := testing.AllocsPerRun(200, func() {
		at.Draw(ren, 123*time.Millisecond, at.total, 10, 10, false)
	}); allocs != 0 {
		t.Errorf("AnimatedText.Draw allocated %.1f/op, want 0 — the per-frame path must not allocate", allocs)
	}
	// reduce-motion path must also be allocation-free.
	if allocs := testing.AllocsPerRun(200, func() {
		at.Draw(ren, 123*time.Millisecond, at.total, 10, 10, true)
	}); allocs != 0 {
		t.Errorf("AnimatedText.Draw (reduce-motion) allocated %.1f/op, want 0", allocs)
	}
}

// BenchmarkAnimatedTextDraw is the per-frame cost of one animated message.
func BenchmarkAnimatedTextDraw(b *testing.B) {
	ren, cleanup := newHeadlessRenderer(b)
	defer cleanup()
	sys, face := newAnimTestFace(b, 18)
	msg := "The quick brown fox jumps over the lazy dog!"
	at := RasterizeAnimated(sys, face, msg, []EffectSpan{{0, len([]rune(msg)), EffectRainbow}}, whiteInk, 1000, nil, 0)
	at.Draw(ren, 0, at.total, 10, 10, false) // warm
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		at.Draw(ren, time.Duration(i)*time.Millisecond, at.total, 10, 10, false)
	}
}

// TestAnimatedTextAnimates pins the frame-pacing census contract (the FX-text-freezes-at-
// idle fix): clock-driven effects report Animates so the chatbox draw keeps frames coming,
// while gradient-only / effect-free layouts and reduce-motion report static (a parked
// chatbox stays free). EffectAnimates is the single source of truth and must agree with
// Draw's switch — the per-id sweep below catches a new effect missing a classification.
func TestAnimatedTextAnimates(t *testing.T) {
	sys, face := newAnimTestFace(t, 18)

	rainbow := RasterizeAnimated(sys, face, "abcdef", []EffectSpan{{0, 6, EffectRainbow}}, whiteInk, 1000, nil, 0)
	if !rainbow.Animates(false) {
		t.Error("rainbow must animate (it froze between idle=0 redraws)")
	}
	if rainbow.Animates(true) {
		t.Error("reduce-motion renders rainbow static — it must not hold frames")
	}
	if shake := RasterizeAnimated(sys, face, "abcdef", []EffectSpan{{2, 2, EffectShake}}, whiteInk, 1000, nil, 0); !shake.Animates(false) {
		t.Error("a partial shake span must animate")
	}
	if gradient := RasterizeAnimated(sys, face, "abcdef", []EffectSpan{{0, 6, EffectGradient}}, whiteInk, 1000, nil, 0); gradient.Animates(false) {
		t.Error("gradient is a static band — it must not hold frames")
	}
	if plain := RasterizeAnimated(sys, face, "abcdef", nil, whiteInk, 1000, nil, 0); plain.Animates(false) {
		t.Error("an effect-free layout must not hold frames")
	}
	// A span entirely past the visible text tags no rune → static (rune-accurate census).
	if past := RasterizeAnimated(sys, face, "ab", []EffectSpan{{10, 3, EffectShake}}, whiteInk, 1000, nil, 0); past.Animates(false) {
		t.Error("a span past the text must not hold frames")
	}
	for e := EffectShake; e <= EffectSparkle; e++ {
		want := e != EffectGradient
		if got := EffectAnimates(e, false); got != want {
			t.Errorf("EffectAnimates(%d) = %v, want %v", e, got, want)
		}
		if EffectAnimates(e, true) {
			t.Errorf("EffectAnimates(%d, reduceMotion) = true, want false (everything renders static)", e)
		}
	}
	if EffectAnimates(EffectNone, false) {
		t.Error("EffectNone must be static")
	}
}

// TestRasterizeAnimatedLayout pins the layout: rune count and per-span effect assignment.
func TestRasterizeAnimatedLayout(t *testing.T) {
	sys, face := newAnimTestFace(t, 18)
	at := RasterizeAnimated(sys, face, "abcdef", []EffectSpan{{2, 2, EffectWave}}, whiteInk, 1000, nil, 0)
	if at.TotalRunes() != 6 {
		t.Fatalf("TotalRunes = %d, want 6", at.TotalRunes())
	}
	want := []uint8{EffectNone, EffectNone, EffectWave, EffectWave, EffectNone, EffectNone}
	for i := range want {
		if at.effects[i] != want[i] {
			t.Errorf("rune %d effect = %d, want %d", i, at.effects[i], want[i])
		}
	}
	if len(at.segments) != 1 || at.segments[0].run.Runes() != 6 {
		t.Fatalf("one face on one line must be one run, got %d segments", len(at.segments))
	}
}

// TestRasterizeAnimatedColors pins colour composition (#M5 finish): each glyph takes its
// per-rune colour so \cN composes with shake/wave; a single-element slice paints uniformly;
// a short slice clamps the wrapped/overflow tail to the last colour.
func TestRasterizeAnimatedColors(t *testing.T) {
	sys, face := newAnimTestFace(t, 18)
	red := sdl.Color{R: 255, A: 255}
	grn := sdl.Color{G: 255, A: 255}
	blu := sdl.Color{B: 255, A: 255}

	cols := []sdl.Color{red, red, grn, grn, blu, blu}
	at := RasterizeAnimated(sys, face, "abcdef", nil, cols, 1000, nil, 0)
	for i, want := range cols {
		if at.colors[i] != want {
			t.Errorf("rune %d colour = %v, want %v", i, at.colors[i], want)
		}
	}

	at = RasterizeAnimated(sys, face, "abc", nil, []sdl.Color{grn}, 1000, nil, 0) // single → uniform
	for i := range at.colors {
		if at.colors[i] != grn {
			t.Errorf("uniform rune %d colour = %v, want green", i, at.colors[i])
		}
	}

	at = RasterizeAnimated(sys, face, "abcde", nil, []sdl.Color{red, grn}, 1000, nil, 0) // short → tail clamps
	if at.colors[4] != grn {
		t.Errorf("clamped tail colour = %v, want green", at.colors[4])
	}
}

// TestRasterizeAnimatedPerRuneFonts is the Task-E core: with a resolver present, each stretch of runes is shaped in
// the face the resolver returned (a fallback face for the runes it lacks, the emoji face for an emoji rune) instead of
// the single base face. Go Mono stands in for a "fallback face"; a larger size stands in for the emoji face. When
// resolve is nil every rune keeps the base face.
func TestRasterizeAnimatedPerRuneFonts(t *testing.T) {
	sys, base := newAnimTestFace(t, 18)
	fallback := monoFace(sys, 18)
	emojiFace := monoFace(sys, 22) // distinct size = a stand-in emoji face

	// Runes 2,3 route to the fallback face; rune 4 to the "emoji" face; the rest stay base.
	str := "aabbe"
	resolve := func(gi int, _ rune) (text.Style, bool) {
		switch gi {
		case 2, 3:
			return fallback, true
		case 4:
			return emojiFace, true
		}
		return base, false
	}
	at := RasterizeAnimated(sys, base, str, nil, whiteInk, 1000, resolve, 7)

	if at.ChainGen() != 7 {
		t.Errorf("ChainGen = %d, want 7 (font-chain stamp for lazy-tier re-raster)", at.ChainGen())
	}
	if at.TotalRunes() != 5 {
		t.Fatalf("TotalRunes = %d, want 5", at.TotalRunes())
	}
	wantFace := []text.Style{base, fallback, emojiFace}
	wantFirst := []int{0, 2, 4}
	if len(at.segments) != len(wantFace) {
		t.Fatalf("%d segments, want one per face change (%d)", len(at.segments), len(wantFace))
	}
	for i, seg := range at.segments {
		if seg.first != wantFirst[i] {
			t.Errorf("segment %d starts at rune %d, want %d", i, seg.first, wantFirst[i])
		}
		if want := sys.Measure("", wantFace[i]); seg.run.Metrics().Height != want.Height {
			t.Errorf("segment %d is shaped at height %v, want its resolved face's %v", i, seg.run.Metrics().Height, want.Height)
		}
	}
	// The fallback runes MUST NOT be on the base face — that's exactly the CJK/emoji-as-base bug this fixes.
	if at.segments[1].run.Metrics().Width == at.segments[0].run.Metrics().Width {
		t.Error("a resolved fallback stretch measured like the base face")
	}

	// nil resolver → one run in the base face (pre-fallback behaviour, single-font path).
	plain := RasterizeAnimated(sys, base, str, nil, whiteInk, 1000, nil, 0)
	if len(plain.segments) != 1 {
		t.Errorf("nil-resolver message has %d runs, want 1", len(plain.segments))
	}
}

// TestRasterizeAnimatedNonUniformAdvance pins that the pen advances by each rune's OWN face:
// a proportional base + a fixed-width fallback produce a non-uniform run of x positions, so
// CJK (which used to get one uniform base advance per rune) lays out at real widths. Also
// pins left-to-right monotonicity across the mixed faces.
func TestRasterizeAnimatedNonUniformAdvance(t *testing.T) {
	sys, base := newAnimTestFace(t, 18)
	fallback := monoFace(sys, 18)

	// "iWmix" on the PROPORTIONAL base already varies per rune; route the tail to the mono
	// face so more than one font contributes to the advances.
	str := "iWmix"
	resolve := func(gi int, _ rune) (text.Style, bool) {
		if gi >= 3 {
			return fallback, true
		}
		return base, false
	}
	at := RasterizeAnimated(sys, base, str, nil, whiteInk, 1000, resolve, 0)
	if at.TotalRunes() != 5 {
		t.Fatalf("TotalRunes = %d, want 5", at.TotalRunes())
	}
	// Per-rune pen positions across both runs must not all step by the same amount (the uniform-advance regression).
	var pens []int32
	for _, seg := range at.segments {
		for i := range seg.run.Runes() {
			pens = append(pens, seg.x+seg.run.Advance(i))
		}
	}
	var deltas []int32
	for i := 1; i < len(pens); i++ {
		if pens[i] < pens[i-1] {
			t.Errorf("rune %d pen=%d < prev %d (must be left to right)", i, pens[i], pens[i-1])
		}
		deltas = append(deltas, pens[i]-pens[i-1])
	}
	uniform := true
	for _, d := range deltas[1:] {
		if d != deltas[0] {
			uniform = false
			break
		}
	}
	if uniform {
		t.Errorf("all advances identical (%v) — CJK/mixed text would render monospaced/stretched", deltas)
	}
}

// TestRasterizeAnimatedBaseline pins the shared-baseline align: with faces of differing
// ascents on one line, each stretch's yOff + face-ascent (its baseline) lands on the SAME
// line, so CJK/emoji don't ride high or low next to Latin.
func TestRasterizeAnimatedBaseline(t *testing.T) {
	sys, base := newAnimTestFace(t, 18)
	tall := monoFace(sys, 30) // a taller face → a larger ascent than base

	if faceAscent(sys, tall) == faceAscent(sys, base) {
		t.Skip("test faces have equal ascent — nothing to align (baseline test is a no-op)")
	}
	str := "AbCd"
	resolve := func(gi int, _ rune) (text.Style, bool) {
		if gi%2 == 1 {
			return tall, true // alternate runes onto the taller face
		}
		return base, false
	}
	at := RasterizeAnimated(sys, base, str, nil, whiteInk, 1000, resolve, 0)
	if len(at.segments) != 4 {
		t.Fatalf("%d segments, want one per alternation (4)", len(at.segments))
	}
	faceOf := func(i int) text.Style {
		if i%2 == 1 {
			return tall
		}
		return base
	}
	want := at.segments[0].yOff + faceAscent(sys, base)
	for i, seg := range at.segments {
		if got := seg.yOff + faceAscent(sys, faceOf(i)); got != want {
			t.Errorf("segment %d baseline = %d, want %d — mixed faces ride high/low", i, got, want)
		}
	}
}
