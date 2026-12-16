package assets

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"testing"
	"time"

	"github.com/kettek/apng"
)

// --- fixtures (generated in-memory; stdlib formats only) ----------------------

func encodePNG(t testing.TB, w, h int, c color.Color) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func encodeGIF(t testing.TB, frames int) []byte {
	t.Helper()
	g := &gif.GIF{Config: image.Config{Width: 8, Height: 8}}
	palette := color.Palette{color.Transparent, color.Black, color.White}
	for i := 0; i < frames; i++ {
		img := image.NewPaletted(image.Rect(0, 0, 8, 8), palette)
		for p := range img.Pix {
			img.Pix[p] = uint8(1 + i%2)
		}
		g.Image = append(g.Image, img)
		g.Delay = append(g.Delay, 5) // 50 ms
		g.Disposal = append(g.Disposal, gif.DisposalNone)
	}
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, g); err != nil {
		t.Fatalf("encode gif: %v", err)
	}
	return buf.Bytes()
}

func encodeAPNG(t testing.TB, frames int) []byte {
	t.Helper()
	a := apng.APNG{}
	for i := 0; i < frames; i++ {
		img := image.NewRGBA(image.Rect(0, 0, 8, 8))
		for p := 0; p < len(img.Pix); p += 4 {
			img.Pix[p] = uint8(50 * (i + 1))
			img.Pix[p+3] = 0xFF
		}
		a.Frames = append(a.Frames, apng.Frame{
			Image:            img,
			DelayNumerator:   1,
			DelayDenominator: 20, // 50 ms
		})
	}
	var buf bytes.Buffer
	if err := apng.Encode(&buf, a); err != nil {
		t.Fatalf("encode apng: %v", err)
	}
	return buf.Bytes()
}

func encodeJPEG(t testing.TB) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatalf("encode jpeg: %v", err)
	}
	return buf.Bytes()
}

// --- sniffing ------------------------------------------------------------------

func TestSniff(t *testing.T) {
	cases := []struct {
		name string
		data []byte
		want Format
	}{
		{"png", encodePNG(t, 4, 4, color.White), FormatPNG},
		{"apng", encodeAPNG(t, 2), FormatAPNG},
		{"gif", encodeGIF(t, 2), FormatGIF},
		{"jpeg", encodeJPEG(t), FormatJPEG},
		{"ogg", []byte("OggS\x00more"), FormatOgg},
		{"wav", append([]byte("RIFF\x10\x00\x00\x00WAVE"), make([]byte, 8)...), FormatWAV},
		{"mp3-id3", []byte("ID3\x04\x00rest"), FormatMP3},
		{"mp3-sync", []byte{0xFF, 0xFB, 0x90, 0x00}, FormatMP3},
		{"webp-static", webpStaticHeader(), FormatWebP},
		{"webp-anim", webpAnimHeader(), FormatWebPAnim},
		{"junk", []byte{0xDE, 0xAD, 0xBE, 0xEF}, FormatUnknown},
		{"short", []byte{0x89}, FormatUnknown},
	}
	for _, tc := range cases {
		if got := Sniff(tc.data); got != tc.want {
			t.Errorf("Sniff(%s) = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// webpStaticHeader fabricates a minimal RIFF/WEBP/VP8 header (sniffable, not
// decodable).
func webpStaticHeader() []byte {
	b := []byte("RIFF\x24\x00\x00\x00WEBPVP8 ")
	return append(b, make([]byte, 16)...)
}

// webpAnimHeader fabricates a RIFF/WEBP/VP8X header with the ANIM flag.
func webpAnimHeader() []byte {
	b := []byte("RIFF\x30\x00\x00\x00WEBPVP8X")
	b = append(b, 0x0A, 0x00, 0x00, 0x00) // VP8X chunk size
	b = append(b, vp8xANIMFlag)           // flags
	return append(b, make([]byte, 12)...)
}

func TestSniffIsImage(t *testing.T) {
	for f, want := range map[Format]bool{
		FormatPNG: true, FormatAPNG: true, FormatWebP: true, FormatWebPAnim: true,
		FormatGIF: true, FormatJPEG: true,
		FormatOgg: false, FormatWAV: false, FormatMP3: false, FormatUnknown: false,
	} {
		if got := f.IsImage(); got != want {
			t.Errorf("%v.IsImage() = %v, want %v", f, got, want)
		}
	}
}

// --- decoding ------------------------------------------------------------------

func TestDecodePNGStatic(t *testing.T) {
	d, err := DecodeImage(encodePNG(t, 16, 12, color.RGBA{R: 255, A: 255}), true)
	if err != nil {
		t.Fatalf("DecodeImage(png): %v", err)
	}
	defer d.Release()
	if d.Animated || len(d.Frames) != 1 || d.Width != 16 || d.Height != 12 {
		t.Errorf("png decode: animated=%v frames=%d %dx%d", d.Animated, len(d.Frames), d.Width, d.Height)
	}
	if got := d.Frames[0].RGBAAt(8, 6); got.R != 255 || got.A != 255 {
		t.Errorf("pixel = %+v, want red", got)
	}
	if d.PixelBytes() != 16*12*4 {
		t.Errorf("PixelBytes = %d, want %d", d.PixelBytes(), 16*12*4)
	}
}

func TestDecodeGIFAnimated(t *testing.T) {
	d, err := DecodeImage(encodeGIF(t, 3), true)
	if err != nil {
		t.Fatalf("DecodeImage(gif): %v", err)
	}
	defer d.Release()
	if !d.Animated || len(d.Frames) != 3 || len(d.Delays) != 3 {
		t.Fatalf("gif decode: animated=%v frames=%d delays=%d", d.Animated, len(d.Frames), len(d.Delays))
	}
	for i, delay := range d.Delays {
		if delay != 50*time.Millisecond {
			t.Errorf("frame %d delay = %v, want 50ms", i, delay)
		}
	}
}

func TestDecodeGIFFirstFrameOnly(t *testing.T) {
	// PlayAnimations=false: decode only the first frame but still report
	// the payload as animated (decode-level toggle, spec §4).
	d, err := DecodeImage(encodeGIF(t, 3), false)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Release()
	if !d.Animated {
		t.Error("Animated flag lost with PlayAnimations=false")
	}
	if len(d.Frames) != 1 {
		t.Errorf("frames = %d, want 1", len(d.Frames))
	}
}

func TestDecodeAPNGAnimated(t *testing.T) {
	d, err := DecodeImage(encodeAPNG(t, 2), true)
	if err != nil {
		t.Fatalf("DecodeImage(apng): %v", err)
	}
	defer d.Release()
	if !d.Animated || len(d.Frames) != 2 {
		t.Fatalf("apng decode: animated=%v frames=%d", d.Animated, len(d.Frames))
	}
	for i, delay := range d.Delays {
		if delay != 50*time.Millisecond {
			t.Errorf("frame %d delay = %v, want 50ms", i, delay)
		}
	}
	// Frame pixels must differ (composition actually happened).
	if d.Frames[0].Pix[0] == d.Frames[1].Pix[0] {
		t.Error("apng frames identical; composition broken")
	}
}

func TestDecodeJPEG(t *testing.T) {
	d, err := DecodeImage(encodeJPEG(t), true)
	if err != nil {
		t.Fatalf("DecodeImage(jpeg): %v", err)
	}
	defer d.Release()
	if d.Animated || len(d.Frames) != 1 {
		t.Errorf("jpeg decode: animated=%v frames=%d", d.Animated, len(d.Frames))
	}
}

func TestDecodeRejectsJunk(t *testing.T) {
	if _, err := DecodeImage([]byte("definitely not an image"), true); err == nil {
		t.Error("junk payload decoded without error")
	}
}

// --- decoder ---------------------------------------------------------------------

func TestDecoderDeliversResults(t *testing.T) {
	const decodes = 4
	p := NewDecoder()
	payload := encodePNG(t, 8, 8, color.White)
	for range decodes {
		p.Decode(DecodeRequest{
			URL: "http://example.com/a.png", Data: payload, Type: AssetTypeCharSprite, PlayAnimations: true,
			OnDone: func(_ string, d *Decoded, err error) {
				if err != nil {
					t.Fatalf("decode error: %v", err)
				}
				d.Release()
			},
		})
	}
	if s := p.Stats(); s.Decoded != decodes || s.Failed != 0 {
		t.Errorf("Stats = %+v", s)
	}
}

// pinSmallAnimatedBudget shrinks the live animated frame budget so the
// budget-fit downscale can be exercised deterministically regardless of the
// shipped (128 MiB) default, restoring the prior value on cleanup.
func pinSmallAnimatedBudget(t *testing.T) {
	t.Helper()
	old := maxAnimatedDecodedAssetBytes.Load()
	maxAnimatedDecodedAssetBytes.Store(28 << 20) // the old default-64 MiB share
	t.Cleanup(func() { maxAnimatedDecodedAssetBytes.Store(old) })
}

// TestBoundedFrameCount pins the per-asset decode budget: animations
// truncate to the frames whose decoded bytes fit maxAnimatedDecodedAssetBytes
// (community sprite packs ship hundreds of full-canvas frames; unbounded,
// one page outgrew the whole T1 budget and the character became invisible
// when its owner talked). The clamp never drops below one frame.
func TestBoundedFrameCount(t *testing.T) {
	pinSmallAnimatedBudget(t)
	const w, h = 1000, 1000 // 4 MB per decoded frame
	fits := int(maxAnimatedDecodedAssetBytes.Load()) / (w * h * rgbaBytesPerPixel)
	if fits < 2 {
		t.Fatalf("test geometry no longer fits the budget (fits=%d)", fits)
	}
	cases := []struct {
		name           string
		w, h, in, want int
	}{
		{"under budget untouched", w, h, fits - 1, fits - 1},
		{"exactly at budget", w, h, fits, fits},
		{"over budget truncated", w, h, fits + 50, fits},
		{"giant canvas clamps to one frame", 8000, 8000, 10, 1},
		{"degenerate canvas left alone", 0, 0, 7, 7},
	}
	for _, tc := range cases {
		if got := boundedFrameCount(tc.w, tc.h, tc.in); got != tc.want {
			t.Errorf("%s: boundedFrameCount(%d,%d,%d) = %d, want %d",
				tc.name, tc.w, tc.h, tc.in, got, tc.want)
		}
	}
}

// TestDecodeGIFDownscalesToFitBudget runs a real decode through the budget: a
// GIF whose frame count exceeds the cap at native size is DOWNSCALED (never
// decimated) so every authored frame fits at a smaller canvas — the #110 fix:
// smooth (full frame count) without the memory hog, instead of dropping frames
// into a slideshow.
func TestDecodeGIFDownscalesToFitBudget(t *testing.T) {
	pinSmallAnimatedBudget(t)
	const w, h = 500, 500
	fits := int(maxAnimatedDecodedAssetBytes.Load()) / (w * h * rgbaBytesPerPixel)
	frames := fits + 3 // would exceed the budget at native size

	g := &gif.GIF{Config: image.Config{Width: w, Height: h}}
	pal := color.Palette{color.Black, color.White}
	for i := 0; i < frames; i++ {
		img := image.NewPaletted(image.Rect(0, 0, w, h), pal)
		g.Image = append(g.Image, img)
		g.Delay = append(g.Delay, 5) // 5 centiseconds/frame
		g.Disposal = append(g.Disposal, gif.DisposalNone)
	}
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, g); err != nil {
		t.Fatal(err)
	}

	d, err := DecodeImage(buf.Bytes(), true)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Release()
	if len(d.Frames) != frames {
		t.Errorf("downscaled decode kept %d frames, want the full %d (no decimation)", len(d.Frames), frames)
	}
	if !d.Animated {
		t.Error("downscaled animation must stay flagged Animated")
	}
	// Downscaled to fit the budget: a smaller canvas, not a dropped frame count.
	if d.Width >= w || d.Height >= h {
		t.Errorf("expected a downscaled canvas, got %dx%d (native %dx%d)", d.Width, d.Height, w, h)
	}
	if d.PixelBytes() > maxAnimatedDecodedAssetBytes.Load() {
		t.Errorf("downscaled payload %d bytes exceeds the %d-byte budget", d.PixelBytes(), maxAnimatedDecodedAssetBytes.Load())
	}
	// Full duration preserved: every frame's delay is present.
	var got time.Duration
	for _, dl := range d.Delays {
		got += dl
	}
	want := time.Duration(frames) * gifFrameDelay(g, 0)
	if got != want {
		t.Errorf("total duration = %v, want %v", got, want)
	}
}

// TestDecodeGIFDownscalesInsteadOfDecimating pins the #110 fix: with a
// decode-time height cap (the sprite cap), the frame budget is measured against
// the DOWNSCALED bytes, so a high-res animation keeps its full authored frame
// rate instead of being decimated to a slideshow — while the resident frames
// still land at the smaller on-screen size.
func TestDecodeGIFDownscalesInsteadOfDecimating(t *testing.T) {
	pinSmallAnimatedBudget(t)
	const w, h = 500, 500
	fits := int(maxAnimatedDecodedAssetBytes.Load()) / (w * h * rgbaBytesPerPixel)
	if fits < 2 {
		t.Fatalf("test geometry no longer fits the budget (fits=%d)", fits)
	}
	frames := fits + 3 // would decimate under the old native-canvas budget

	g := &gif.GIF{Config: image.Config{Width: w, Height: h}}
	pal := color.Palette{color.Black, color.White}
	for i := 0; i < frames; i++ {
		img := image.NewPaletted(image.Rect(0, 0, w, h), pal)
		g.Image = append(g.Image, img)
		g.Delay = append(g.Delay, 5) // 5 centiseconds/frame
		g.Disposal = append(g.Disposal, gif.DisposalNone)
	}
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, g); err != nil {
		t.Fatal(err)
	}

	// Half height quarters the per-frame bytes, so the whole clip now fits and
	// must keep every frame at its authored timing.
	d, err := DecodeImageSized(buf.Bytes(), true, h/2)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Release()
	if len(d.Frames) != frames {
		t.Errorf("downscaled decode kept %d frames, want the full %d (no decimation)", len(d.Frames), frames)
	}
	if d.Width != w/2 || d.Height != h/2 {
		t.Errorf("downscaled dims = %dx%d, want %dx%d", d.Width, d.Height, w/2, h/2)
	}
	var got time.Duration
	for _, dl := range d.Delays {
		got += dl
	}
	want := time.Duration(frames) * gifFrameDelay(g, 0)
	if got != want {
		t.Errorf("downscaled total duration = %v, want %v", got, want)
	}
}

// TestFrameDecimator pins the decimation primitive: exactly `keep` frames are
// materialised, spanning both endpoints (0 and total-1), with skipped frames'
// delays folded forward so the total is preserved.
func TestFrameDecimator(t *testing.T) {
	const total, keep = 100, 34
	fd := newFrameDecimator(total, keep)
	const per = 33 * time.Millisecond

	var kept []int
	var sum time.Duration
	for i := 0; i < total; i++ {
		if dur, ok := fd.step(i, per); ok {
			kept = append(kept, i)
			sum += dur
		}
	}
	if len(kept) != keep {
		t.Fatalf("kept %d frames, want %d", len(kept), keep)
	}
	if kept[0] != 0 {
		t.Errorf("first kept frame = %d, want 0 (start pose)", kept[0])
	}
	if kept[len(kept)-1] != total-1 {
		t.Errorf("last kept frame = %d, want %d (final pose)", kept[len(kept)-1], total-1)
	}
	for i := 1; i < len(kept); i++ {
		if kept[i] <= kept[i-1] {
			t.Fatalf("kept indices not strictly increasing at %d: %v", i, kept)
		}
	}
	if want := time.Duration(total) * per; sum != want {
		t.Errorf("folded total = %v, want %v (no time lost to decimation)", sum, want)
	}

	// keep ≥ total is the identity: every frame kept, delays unchanged.
	id := newFrameDecimator(5, 9)
	var n int
	for i := 0; i < 5; i++ {
		if dur, ok := id.step(i, per); ok {
			n++
			if dur != per {
				t.Errorf("identity frame %d folded delay = %v, want %v", i, dur, per)
			}
		}
	}
	if n != 5 {
		t.Errorf("identity kept %d frames, want 5 (no decimation below budget)", n)
	}
}

// TestSpreadLoopDelays pins the loop-aware decimation: a UNIFORM source (a
// looping idle/talk cycle) decimated to fewer frames gets its kept delays
// spread evenly — a constant frame rate at the same total time — instead of the
// [D, 2D, 2D, …] fold that judders when the loop wraps. A non-uniform source
// (a one-shot preanim with a final hold) is left folded so the hold survives.
func TestSpreadLoopDelays(t *testing.T) {
	const per = 33 * time.Millisecond

	// Uniform loop: 100 frames at 33 ms, decimated to 34 — every kept delay
	// must be within 1 ns of the others (the ±1 ns remainder) and sum exactly.
	d := &Decoded{Delays: make([]time.Duration, 34)}
	src := make([]time.Duration, 100)
	for i := range src {
		src[i] = per
	}
	spreadLoopDelays(d, src)
	var sum time.Duration
	minD, maxD := d.Delays[0], d.Delays[0]
	for _, dl := range d.Delays {
		sum += dl
		if dl < minD {
			minD = dl
		}
		if dl > maxD {
			maxD = dl
		}
	}
	if maxD-minD > 1 {
		t.Fatalf("uniform loop delays not evenly spread: %v", d.Delays)
	}
	if want := time.Duration(100) * per; sum != want {
		t.Errorf("spread total = %v, want %v (no time lost)", sum, want)
	}

	// Non-uniform source (final-frame hold): the fold must survive — the hold
	// stays on the last kept frame, not smeared across the clip.
	held := &Decoded{Delays: []time.Duration{per, 2 * per, 12 * per}}
	heldSrc := []time.Duration{per, per, per, per, 10 * per}
	before := append([]time.Duration(nil), held.Delays...)
	spreadLoopDelays(held, heldSrc)
	for i := range held.Delays {
		if held.Delays[i] != before[i] {
			t.Fatalf("non-uniform hold was spread: %v → %v", before, held.Delays)
		}
	}

	// Not decimated (kept == source length): untouched.
	noop := &Decoded{Delays: []time.Duration{per, per}}
	spreadLoopDelays(noop, []time.Duration{per, per})
	if noop.Delays[0] != per || noop.Delays[1] != per {
		t.Fatalf("non-decimated clip was modified: %v", noop.Delays)
	}
}

// TestFrameKeepIndexMapping pins the exported forward map (#17): a kept-frame
// ordinal maps back to the SOURCE frame index the sender authored networked frame
// effects against. It must round-trip endpoints, stay identity when nothing was
// decimated, and clamp/guard hostile args without panicking.
func TestFrameKeepIndexMapping(t *testing.T) {
	// Decimated 100→34: endpoints span the whole clip, monotonically increasing.
	const total, keep = 100, 34
	prev := -1
	for j := 0; j < keep; j++ {
		src := FrameKeepIndex(j, total, keep)
		if src <= prev {
			t.Fatalf("ordinal %d → src %d not strictly increasing (prev %d)", j, src, prev)
		}
		if src < 0 || src >= total {
			t.Fatalf("ordinal %d → src %d out of [0,%d)", j, src, total)
		}
		prev = src
	}
	if got := FrameKeepIndex(0, total, keep); got != 0 {
		t.Errorf("first kept ordinal → src %d, want 0", got)
	}
	if got := FrameKeepIndex(keep-1, total, keep); got != total-1 {
		t.Errorf("last kept ordinal → src %d, want %d (final pose reachable)", got, total-1)
	}

	// No decimation (keep >= total, or keep == total): identity map.
	for _, keptCount := range []int{total, total + 5} {
		for j := 0; j < total; j++ {
			if got := FrameKeepIndex(j, total, keptCount); got != j {
				t.Fatalf("identity keptCount=%d ordinal %d → %d, want %d", keptCount, j, got, j)
			}
		}
	}

	// Guards: non-positive args and out-of-range ordinals never panic and stay
	// in a sane range.
	if got := FrameKeepIndex(3, 0, 0); got != 3 {
		t.Errorf("zero total/keep → %d, want identity 3", got)
	}
	if got := FrameKeepIndex(-1, 100, 34); got != 0 {
		t.Errorf("negative ordinal → %d, want clamped 0", got)
	}
	if got := FrameKeepIndex(999, total, keep); got != total-1 {
		t.Errorf("over-range ordinal → %d, want clamped to last src %d", got, total-1)
	}
}

// TestDecoderThumbnailsFixedCellTypes pins decode-time thumbnailing: types
// drawn at fixed small cells (char icons, emote buttons) rescale to their
// cell size inside the decode pool, so a 500×500 pack icon costs ~16 KB of
// T1 instead of ~1 MB; every other type keeps its native size.
func TestDecoderThumbnailsFixedCellTypes(t *testing.T) {
	pool := NewDecoder()
	decode := func(data []byte, typ AssetType) *Decoded {
		t.Helper()
		var out *Decoded
		pool.Decode(DecodeRequest{
			URL: "x", Data: data, Type: typ, PlayAnimations: true,
			OnDone: func(_ string, d *Decoded, err error) {
				if err != nil {
					t.Errorf("decode failed: %v", err)
				}
				out = d
			},
		})
		return out
	}

	big := encodePNG(t, 256, 256, color.RGBA{R: 9, G: 99, B: 199, A: 255})

	icon := decode(big, AssetTypeCharIcon)
	if icon.Width != charIconDecodePx || icon.Height != charIconDecodePx {
		t.Errorf("char icon decoded to %dx%d, want %dx%d thumbnail",
			icon.Width, icon.Height, charIconDecodePx, charIconDecodePx)
	}
	icon.Release()

	button := decode(big, AssetTypeEmoteButton)
	if button.Width != emoteButtonDecodePx {
		t.Errorf("emote button decoded to %dx%d, want %d px thumbnail",
			button.Width, button.Height, emoteButtonDecodePx)
	}
	button.Release()

	sprite := decode(big, AssetTypeCharSprite)
	if sprite.Width != 256 || sprite.Height != 256 {
		t.Errorf("sprite decoded to %dx%d, want native 256x256", sprite.Width, sprite.Height)
	}
	sprite.Release()

	// Native art already at cell size passes through untouched.
	exact := decode(encodePNG(t, 40, 40, color.White), AssetTypeEmoteButton)
	if exact.Width != 40 || exact.Height != 40 {
		t.Errorf("native-size button rescaled to %dx%d", exact.Width, exact.Height)
	}
	exact.Release()
}

// TestDecoderSpriteCapDownscalesToHeight pins the decode-time downscale: art taller than
// the cap comes out with that height and its aspect kept, art within it stays native, and
// a zero cap leaves everything native.
func TestDecoderSpriteCapDownscalesToHeight(t *testing.T) {
	decode := func(pool *Decoder, data []byte) *Decoded {
		t.Helper()
		var out *Decoded
		pool.Decode(DecodeRequest{
			URL: "x", Data: data, Type: AssetTypeCharSprite, PlayAnimations: false,
			OnDone: func(_ string, d *Decoded, err error) {
				if err != nil {
					t.Fatalf("decode failed: %v", err)
				}
				out = d
			},
		})
		return out
	}

	pool := NewDecoder()
	pool.SetSpriteCap(120)
	capped := decode(pool, encodePNG(t, 240, 200, color.RGBA{R: 1, G: 2, B: 3, A: 255}))
	if capped.Height != 120 || capped.Width != 240*120/200 {
		t.Errorf("capped sprite = %dx%d, want %dx120 (height-bound, aspect kept)", capped.Width, capped.Height, 240*120/200)
	}
	capped.Release()

	small := decode(pool, encodePNG(t, 60, 50, color.White))
	if small.Width != 60 || small.Height != 50 {
		t.Errorf("sprite within the cap = %dx%d, want native 60x50", small.Width, small.Height)
	}
	small.Release()

	pool.SetSpriteCap(0)
	native := decode(pool, encodePNG(t, 240, 200, color.White))
	if native.Width != 240 || native.Height != 200 {
		t.Errorf("uncapped sprite = %dx%d, want native 240x200", native.Width, native.Height)
	}
	native.Release()
}

// TestDecoderCompressesToDXT5WhenEnabled pins the texture compression: with DXT5 on, a 4-aligned
// sprite comes out compressed and its raw frames are released; off, it keeps raw RGBA.
func TestDecoderCompressesToDXT5WhenEnabled(t *testing.T) {
	const w, h = 16, 16
	data := encodePNG(t, w, h, color.RGBA{R: 10, G: 20, B: 30, A: 255})
	decode := func(pool *Decoder) *Decoded {
		t.Helper()
		var out *Decoded
		pool.Decode(DecodeRequest{
			URL: "x", Data: data, Type: AssetTypeCharSprite, PlayAnimations: false,
			OnDone: func(_ string, d *Decoded, err error) {
				if err != nil {
					t.Fatalf("decode failed: %v", err)
				}
				out = d
			},
		})
		return out
	}

	on := NewDecoder()
	on.SetDXT5Compression(true)
	comp := decode(on)
	if comp.DXTFormat != DXT5FourCC || len(comp.Compressed) != 1 {
		t.Fatalf("with DXT5 on: DXTFormat=%#x Compressed=%d, want DXT5 and 1 frame", comp.DXTFormat, len(comp.Compressed))
	}
	if comp.Frames != nil {
		t.Error("raw frames must be released once compressed")
	}
	if want := int64((w / 4) * (h / 4) * 16); comp.PixelBytes() != want {
		t.Errorf("PixelBytes = %d, want the DXT5 size %d", comp.PixelBytes(), want)
	}
	comp.Release()

	off := NewDecoder()
	raw := decode(off)
	if raw.DXTFormat != 0 || raw.Compressed != nil || len(raw.Frames) != 1 {
		t.Fatalf("with DXT5 off: DXTFormat=%#x Compressed=%v frames=%d, want raw RGBA", raw.DXTFormat, raw.Compressed, len(raw.Frames))
	}
	raw.Release()
}

// TestDownscaleKeepsSourceFrames pins that resizing an animation preserves its
// SOURCE frame space.
//
// Both downscalers rebuilt Decoded as a fresh struct literal and listed every
// field except SourceFrames, so a decimated animation that was ALSO taller than
// the display came out of fit() with SourceFrames == 0. FrameKeepIndex reads a
// non-positive sourceTotal as "no decimation happened" and returns the identity,
// so the viewport mapped kept-frame ordinals straight onto source indices and
// #17 networked frame effects fired on the wrong frames — silently, and only for
// animations that hit both paths, which is why it survived.
//
// The two conditions are independent: a downscale changes PIXELS, decimation
// changes FRAME COUNT. Neither downscaler drops a frame, so SourceFrames must
// come through untouched.
func TestDownscaleKeepsSourceFrames(t *testing.T) {
	// A long preanim decimated 100 -> 4, then shrunk to fit the display.
	const (
		sourceFrames = 100
		keptFrames   = 4
		bigW, bigH   = 400, 800
	)
	newDecoded := func() *Decoded {
		d := &Decoded{Animated: true, Width: bigW, Height: bigH, SourceFrames: sourceFrames}
		for i := 0; i < keptFrames; i++ {
			d.Frames = append(d.Frames, image.NewRGBA(image.Rect(0, 0, bigW, bigH)))
			d.Delays = append(d.Delays, time.Millisecond*40)
		}
		return d
	}

	t.Run("aspect", func(t *testing.T) {
		out := downscaleDecodedAspect(newDecoded(), bigH/4)
		if out.SourceFrames != sourceFrames {
			t.Fatalf("SourceFrames = %d after an aspect downscale, want %d — "+
				"FrameKeepIndex will fall back to the identity and mis-map frame effects",
				out.SourceFrames, sourceFrames)
		}
		if len(out.Frames) != keptFrames {
			t.Errorf("a downscale must not change the frame COUNT: got %d, want %d", len(out.Frames), keptFrames)
		}
		if out.Height != bigH/4 {
			t.Errorf("test setup: the downscale must have actually run, height = %d", out.Height)
		}
	})

	t.Run("square", func(t *testing.T) {
		out := downscaleDecoded(newDecoded(), 64)
		if out.SourceFrames != sourceFrames {
			t.Fatalf("SourceFrames = %d after a square downscale, want %d", out.SourceFrames, sourceFrames)
		}
		if len(out.Frames) != keptFrames {
			t.Errorf("a downscale must not change the frame COUNT: got %d, want %d", len(out.Frames), keptFrames)
		}
	})

	// The end-to-end consequence, so the test names the symptom and not just the
	// field: with the count carried, frame 3 of 4 maps deep into the source clip;
	// with it lost it maps to source frame 3, near the very start.
	mapped := FrameKeepIndex(keptFrames-1, sourceFrames, keptFrames)
	if mapped <= keptFrames {
		t.Errorf("the last kept frame mapped to source %d — that is the identity, "+
			"which is exactly the bug this test exists to catch", mapped)
	}
	if identity := FrameKeepIndex(keptFrames-1, 0, keptFrames); identity != keptFrames-1 {
		t.Errorf("a zero sourceTotal must read as the identity (%d), got %d — "+
			"if this changes, the failure above stops being silent and this comment is stale",
			keptFrames-1, identity)
	}
}

// TestDecoderMarksOpaqueFrames pins the Opaque flag: set only when every pixel has full alpha, so a renderer can copy
// the frames without blending, and cleared by a single transparent pixel.
func TestDecoderMarksOpaqueFrames(t *testing.T) {
	const (
		side  = 16
		solid = 255
		faint = 254
	)
	pool := NewDecoder()
	decode := func(data []byte) *Decoded {
		t.Helper()
		var out *Decoded
		pool.Decode(DecodeRequest{URL: "x", Data: data, Type: AssetTypeBackground,
			OnDone: func(_ string, d *Decoded, err error) {
				if err != nil {
					t.Errorf("decode failed: %v", err)
				}
				out = d
			}})
		return out
	}

	opaque := decode(encodePNG(t, side, side, color.RGBA{R: 1, G: 2, B: 3, A: solid}))
	if opaque == nil || !opaque.Opaque {
		t.Error("a fully opaque image was not marked Opaque")
	}

	img := image.NewRGBA(image.Rect(0, 0, side, side))
	for i := range img.Pix {
		img.Pix[i] = solid
	}
	img.SetRGBA(side-1, side-1, color.RGBA{R: solid, G: solid, B: solid, A: faint})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if d := decode(buf.Bytes()); d == nil || d.Opaque {
		t.Error("an image with one translucent pixel was marked Opaque")
	}
}
