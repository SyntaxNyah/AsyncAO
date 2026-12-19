package render

import (
	"image"
	"image/color"
	"testing"
	"time"
	"unsafe"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/scene"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"
)

// TestAlignedSpanPlacement runs the showname placement over real corpus showname rects,
// including the flat ones that are SHORTER than their text is tall and the tall
// ones where a mis-set alignment is most visible.
func TestAlignedSpanPlacement(t *testing.T) {
	cases := []struct {
		name     string
		box      sdl.Rect
		textW    int32
		al       TextAlign
		wantX    int32
		wantMaxW int32
	}{
		// AceAttorney2x, showname = 92x32.
		{"2x left", sdl.Rect{X: 100, Y: 50, W: 92, H: 32}, 40, AlignLeft, 100, 92},
		{"2x center", sdl.Rect{X: 100, Y: 50, W: 92, H: 32}, 40, AlignCenter, 126, 66},
		{"2x right", sdl.Rect{X: 100, Y: 50, W: 92, H: 32}, 40, AlignRight, 152, 40},
		// microsoft surface 4k webao, showname = 232x120 — the tall fixture.
		{"4k center", sdl.Rect{X: 0, Y: 0, W: 232, H: 120}, 100, AlignCenter, 66, 166},
		// va-11 hall-a, showname = 310x13 — a rect shorter than the text is tall.
		// Height plays no part in horizontal placement, which is the point.
		{"flat center", sdl.Rect{X: 5, Y: 5, W: 310, H: 13}, 110, AlignCenter, 105, 210},
		// CCSmol, showname = 256x17.
		{"smol right", sdl.Rect{X: 0, Y: 0, W: 256, H: 17}, 56, AlignRight, 200, 56},
		// A name WIDER than its box: the offset floors at zero for every alignment,
		// so the name's head always survives and its tail clips.
		{"overflow center", sdl.Rect{X: 20, Y: 0, W: 46, H: 15}, 300, AlignCenter, 20, 46},
		{"overflow right", sdl.Rect{X: 20, Y: 0, W: 46, H: 15}, 300, AlignRight, 20, 46},
		{"exact fit right", sdl.Rect{X: 20, Y: 0, W: 46, H: 15}, 46, AlignRight, 20, 46},
	}
	for _, c := range cases {
		x, maxW := alignedSpan(c.box, c.textW, c.al)
		if x != c.wantX || maxW != c.wantMaxW {
			t.Errorf("%s: alignedSpan = (%d, %d), want (%d, %d)", c.name, x, maxW, c.wantX, c.wantMaxW)
		}
		if x < c.box.X {
			t.Errorf("%s: origin %d is left of the box (%d) — the name's head would be cut", c.name, x, c.box.X)
		}
		if x+maxW != c.box.X+c.box.W {
			t.Errorf("%s: the clip window ends at %d, want the box's right edge %d", c.name, x+maxW, c.box.X+c.box.W)
		}
	}
}

// solidDecoded is a side×side image of one colour.
func solidDecoded(side int, c color.RGBA) *assets.Decoded {
	img := image.NewRGBA(image.Rect(0, 0, side, side))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, c.A
	}
	return &assets.Decoded{Frames: []*image.RGBA{img}, Delays: []time.Duration{0}, Width: side, Height: side}
}

// pixelAt reads one pixel of the renderer's target as r, g, b.
func pixelAt(t *testing.T, ren *sdl.Renderer, x, y int32) (r, g, b uint8) {
	t.Helper()
	const bytesPerPixel = 4
	var px [bytesPerPixel]byte
	if err := ren.ReadPixels(&sdl.Rect{X: x, Y: y, W: 1, H: 1}, uint32(sdl.PIXELFORMAT_ARGB8888),
		unsafe.Pointer(&px[0]), bytesPerPixel); err != nil {
		t.Skipf("ReadPixels unavailable headlessly: %v", err)
	}
	const rIdx, gIdx, bIdx = 2, 1, 0 // ARGB8888 is B, G, R, A in memory on little-endian
	return px[rIdx], px[gIdx], px[bIdx]
}

// TestDrawChatboxPaintsBoxesInOrder draws a flat panel and skin art over part of it: the art wins where it lies, the
// panel shows elsewhere, its outline is drawn, and a steady redraw allocates nothing.
func TestDrawChatboxPaintsBoxesInOrder(t *testing.T) {
	ren, cleanup := newHeadlessRenderer(t)
	defer cleanup()
	store, err := NewTextureStoreBudget(ren, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Purge()
	const skinKey, side = "test://skin", 8
	red := color.RGBA{R: 255, A: 255}
	if err := store.Upload(skinKey, solidDecoded(side, red)); err != nil {
		t.Fatal(err)
	}
	page, ok := store.Get(skinKey)
	if !ok {
		t.Fatal("skin not resident")
	}
	panel := sdl.Rect{X: 10, Y: 10, W: 100, H: 60}
	skin := sdl.Rect{X: 60, Y: 20, W: 40, H: 40}
	green := sdl.Color{G: 255, A: 255}
	blue := sdl.Color{B: 255, A: 255}
	cb := &ChatboxBoxes{Boxes: []ChatboxBox{
		{Kind: ChatboxFill, Rect: panel, Color: green, Border: blue},
		{Kind: ChatboxImage, Rect: skin, Image: page.Frames[0]},
		{Kind: ChatboxShowname, Rect: panel},
		{Kind: ChatboxMessage, Rect: panel, Clip: panel},
	}, ScalePct: 100}
	v := NewViewport(store, false)
	sc := &scene.Scene{}
	vp := sdl.Rect{W: 200, H: 150}
	_ = ren.SetDrawColor(0, 0, 0, 255)
	_ = ren.Clear()
	v.DrawChatbox(ren, sc, cb, vp)

	if r, g, b := pixelAt(t, ren, skin.X+skin.W/2, skin.Y+skin.H/2); r != 255 || g != 0 || b != 0 {
		t.Errorf("skin area = %d,%d,%d, want the red art drawn over the panel", r, g, b)
	}
	if r, g, b := pixelAt(t, ren, panel.X+panel.W/4, panel.Y+panel.H/2); r != 0 || g != 255 || b != 0 {
		t.Errorf("panel area = %d,%d,%d, want the green fill", r, g, b)
	}
	if r, g, b := pixelAt(t, ren, panel.X, panel.Y+panel.H/2); r != 0 || g != 0 || b != 255 {
		t.Errorf("panel edge = %d,%d,%d, want the blue outline", r, g, b)
	}
	if n := testing.AllocsPerRun(100, func() { v.DrawChatbox(ren, sc, cb, vp) }); n != 0 {
		t.Errorf("a steady chatbox draw allocates %.1f/op, want 0", n)
	}
}

// TestChatboxShownameCentred builds name rasters from three faces at 100%, 150% and 200% and checks that a centred
// showname puts the font's glyph box (ascent to descent) in the middle of its box, within one device pixel.
func TestChatboxShownameCentred(t *testing.T) {
	ren, cleanup := newHeadlessRenderer(t)
	defer cleanup()
	if err := ttf.Init(); err != nil {
		t.Skipf("ttf init: %v", err)
	}
	defer ttf.Quit()
	const pointSize = 16
	faces := map[string][]byte{"regular": goregular.TTF, "mono": gomono.TTF, "bold": gobold.TTF}
	box := sdl.Rect{X: 20, Y: 40, W: 200, H: 37}
	for name, data := range faces {
		for _, scale := range []int32{100, 150, 200} {
			f := openFontBytes(t, data, int(pointSize*scale/DefaultDevScale))
			surf, err := f.RenderUTF8Blended("Phoenix Wright", sdl.Color{A: channelMax})
			if err != nil {
				t.Fatalf("%s: render: %v", name, err)
			}
			m, err := LabelRaster(ren, surf, "Phoenix Wright", scale, 0, int32(f.Height()))
			surf.Free()
			if err != nil {
				t.Fatalf("%s: raster: %v", name, err)
			}
			y := shownameY(box, m, VAlignCenter)
			glyphMidDev := y*scale/DefaultDevScale + int32(f.Height())/2
			boxMidDev := (box.Y*2 + box.H) * scale / DefaultDevScale / 2
			if d := glyphMidDev - boxMidDev; d < -1 || d > 1 {
				t.Errorf("%s at %d%%: glyph box centre %d, box centre %d (device px)", name, scale, glyphMidDev, boxMidDev)
			}
			if top := shownameY(box, m, VAlignTop); top != box.Y {
				t.Errorf("%s at %d%%: top alignment put the name at %d, want the box top %d", name, scale, top, box.Y)
			}
			m.Destroy()
			f.Close()
		}
	}
}
