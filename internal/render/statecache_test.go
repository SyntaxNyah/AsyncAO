package render_test

import (
	"bytes"
	"github.com/SyntaxNyah/AsyncAO/internal/text/texttest"
	"image"
	"testing"
	"unsafe"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	stateTestWindowW      = 320
	stateTestWindowH      = 240
	stateTestBytes        = 4
	stateTestTextureW     = 32
	stateTestTextureH     = 32
	stateTestAlpha        = 173
	stateTestNoiseAlpha   = 90
	stateTestAngle        = 27
	stateTestRadius       = 12
	stateTestThickness    = 3
	stateTestOpaque       = 255
	stateTestRedScale     = 7
	stateTestGreenScale   = 11
	stateTestBlueOffset   = 40
	stateTestAlphaXScale  = 5
	stateTestAlphaYScale  = 3
	stateTestGreenChannel = 1
	stateTestBlueChannel  = 2
	stateTestAlphaChannel = 3
	stateTestTextX        = 20
	stateTestTextY        = 180
)

func newStateTestRenderer(t *testing.T) (*sdl.Renderer, func()) {
	t.Helper()
	t.Setenv("SDL_VIDEODRIVER", "dummy")
	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		t.Skipf("SDL unavailable: %v", err)
	}
	win, err := sdl.CreateWindow("state cache", 0, 0, stateTestWindowW, stateTestWindowH, sdl.WINDOW_HIDDEN)
	if err != nil {
		sdl.Quit()
		t.Skipf("window unavailable: %v", err)
	}
	ren, err := sdl.CreateRenderer(win, -1, sdl.RENDERER_SOFTWARE)
	if err != nil {
		_ = win.Destroy()
		sdl.Quit()
		t.Skipf("software renderer unavailable: %v", err)
	}
	return ren, func() {
		_ = ren.Destroy()
		_ = win.Destroy()
		sdl.Quit()
	}
}

func stateTestTexture(t *testing.T, ren *sdl.Renderer) *sdl.Texture {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, stateTestTextureW, stateTestTextureH))
	for y := 0; y < stateTestTextureH; y++ {
		for x := 0; x < stateTestTextureW; x++ {
			i := img.PixOffset(x, y)
			img.Pix[i] = uint8(x * stateTestRedScale)
			img.Pix[i+stateTestGreenChannel] = uint8(y * stateTestGreenScale)
			img.Pix[i+stateTestBlueChannel] = uint8(x*y + stateTestBlueOffset)
			img.Pix[i+stateTestAlphaChannel] = uint8(x*stateTestAlphaXScale + y*stateTestAlphaYScale)
		}
	}
	tex, err := ren.CreateTexture(uint32(sdl.PIXELFORMAT_ABGR8888), sdl.TEXTUREACCESS_STATIC, stateTestTextureW, stateTestTextureH)
	if err != nil {
		t.Fatalf("CreateTexture: %v", err)
	}
	if err := tex.Update(nil, unsafe.Pointer(&img.Pix[0]), img.Stride); err != nil {
		_ = tex.Destroy()
		t.Fatalf("Update: %v", err)
	}
	_ = tex.SetBlendMode(sdl.BLENDMODE_BLEND)
	return tex
}

func readStateTestWindow(t *testing.T, ren *sdl.Renderer) []byte {
	t.Helper()
	pix := make([]byte, stateTestWindowW*stateTestWindowH*stateTestBytes)
	rect := sdl.Rect{W: stateTestWindowW, H: stateTestWindowH}
	if err := ren.ReadPixels(&rect, uint32(sdl.PIXELFORMAT_ARGB8888), unsafe.Pointer(&pix[0]), stateTestWindowW*stateTestBytes); err != nil {
		t.Skipf("ReadPixels: %v", err)
	}
	return pix
}

// drawStateTestFrame draws every kind of geometry whose state the binding caches. noisy repeats and reverses state
// changes between draws; the resulting pixels must be identical to the clean pass.
func drawStateTestFrame(ctx *uikit.Ctx, tex *sdl.Texture, noisy bool) {
	ren := ctx.Ren
	ctx.Frame.Begin(0)
	ctx.Frame.BeginDraw()
	defer ctx.Frame.Finish()
	_ = ren.SetRenderTarget(nil)
	_ = ren.SetScale(1, 1)
	ctx.Draw.PopClip(uikit.ClipToken{})
	_ = ren.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
	_ = tex.SetColorMod(stateTestOpaque, stateTestOpaque, stateTestOpaque)
	_ = tex.SetAlphaMod(stateTestOpaque)
	_ = tex.SetBlendMode(sdl.BLENDMODE_BLEND)
	_ = tex.SetScaleMode(sdl.ScaleModeLinear)
	if noisy {
		noise := sdl.Color{R: 1, G: 2, B: 3, A: 4}
		_ = ren.SetDrawColor(noise.R, noise.G, noise.B, noise.A)
		_ = ren.SetDrawBlendMode(sdl.BLENDMODE_NONE)
		_ = tex.SetColorMod(noise.R, noise.G, noise.B)
		_ = tex.SetAlphaMod(noise.A)
		_ = tex.SetBlendMode(sdl.BLENDMODE_NONE)
		_ = tex.SetScaleMode(sdl.ScaleModeNearest)
		_ = ren.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
		_ = tex.SetColorMod(stateTestOpaque, stateTestOpaque, stateTestOpaque)
		_ = tex.SetAlphaMod(stateTestOpaque)
		_ = tex.SetBlendMode(sdl.BLENDMODE_BLEND)
		_ = tex.SetScaleMode(sdl.ScaleModeLinear)
	}

	ctx.Draw.Fill(sdl.Rect{W: stateTestWindowW, H: stateTestWindowH}, sdl.Color{A: stateTestOpaque})
	ctx.Draw.Fill(sdl.Rect{X: 10, Y: 10, W: 100, H: 60}, sdl.Color{R: 30, G: 60, B: 210, A: 180})
	clip := sdl.Rect{X: 120, Y: 10, W: 80, H: 80}
	token := ctx.Draw.PushClip(clip)
	if noisy {
		nested := ctx.Draw.PushClip(sdl.Rect{X: 130, Y: 20, W: 50, H: 50})
		ctx.Draw.PopClip(nested)
	}
	ctx.Draw.Fill(sdl.Rect{X: 100, Y: 0, W: 160, H: 120}, sdl.Color{G: 220, A: stateTestOpaque})
	ctx.Draw.PopClip(token)

	_ = tex.SetAlphaMod(stateTestAlpha)
	if noisy {
		_ = tex.SetAlphaMod(stateTestNoiseAlpha)
		_ = tex.SetAlphaMod(stateTestAlpha)
	}
	dst := sdl.Rect{X: 20, Y: 90, W: 64, H: 64}
	_ = ren.Copy(tex, nil, &dst)
	rotated := sdl.Rect{X: 110, Y: 100, W: 70, H: 50}
	_ = ren.CopyEx(tex, nil, &rotated, stateTestAngle, nil, sdl.FLIP_HORIZONTAL)
	ctx.Draw.RoundRect(sdl.Rect{X: 210, Y: 20, W: 90, H: 70}, stateTestRadius, stateTestThickness,
		sdl.Color{}, sdl.Color{R: 240, G: 190, B: 40, A: stateTestOpaque})
	ctx.Text.Label(stateTestTextX, stateTestTextY, "State cache text", sdl.Color{R: 240, G: 240, B: 240, A: stateTestOpaque})
}

func TestStateCachePreservesPixels(t *testing.T) {
	ren, cleanup := newStateTestRenderer(t)
	defer cleanup()
	if err := ttf.Init(); err != nil {
		t.Skipf("ttf init: %v", err)
	}
	defer ttf.Quit()
	ctx, err := uikit.NewCtx(ren, nil, texttest.New(t))
	if err != nil {
		t.Skipf("kit unavailable: %v", err)
	}
	defer ctx.Destroy()
	tex := stateTestTexture(t, ren)
	defer tex.Destroy()

	drawStateTestFrame(ctx, tex, false)
	want := readStateTestWindow(t, ren)
	ink := 0
	for i := 0; i < len(want); i += stateTestBytes {
		if want[i] != 0 || want[i+stateTestGreenChannel] != 0 || want[i+stateTestBlueChannel] != 0 {
			ink++
		}
	}
	if ink == 0 {
		t.Fatal("the reference frame has no ink; the comparison would be vacuous")
	}

	drawStateTestFrame(ctx, tex, true)
	got := readStateTestWindow(t, ren)
	if !bytes.Equal(got, want) {
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("state caching changed byte %d: got %d, want %d", i, got[i], want[i])
			}
		}
	}
}
