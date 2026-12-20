package sdl

import "testing"

const (
	stateTestRepeats = 3
	stateTestAlpha   = 80
)

func TestStateCacheSkipsUnchangedSDLCalls(t *testing.T) {
	ren := newSoftwareRenderer(t)
	tex, err := ren.CreateTexture(uint32(PIXELFORMAT_ABGR8888), TEXTUREACCESS_STATIC, texTestTexW, texTestTexW)
	if err != nil {
		t.Fatalf("CreateTexture: %v", err)
	}
	defer tex.Destroy()
	clip := Rect{X: 1, Y: 2, W: 5, H: 6}
	drawColor := Color{R: 10, G: 20, B: 30, A: 40}
	textureColor := Color{R: 50, G: 60, B: 70}
	start := ren.Calls()
	_ = ren.SetDrawColor(drawColor.R, drawColor.G, drawColor.B, drawColor.A)
	_ = ren.SetDrawBlendMode(BLENDMODE_BLEND)
	_ = ren.SetClipRect(&clip)
	_ = tex.SetColorMod(textureColor.R, textureColor.G, textureColor.B)
	_ = tex.SetAlphaMod(stateTestAlpha)
	_ = tex.SetBlendMode(BLENDMODE_BLEND)
	_ = tex.SetScaleMode(ScaleModeNearest)
	if ren.Calls() == start {
		t.Fatal("the initial state changes made no SDL calls")
	}

	before := ren.Calls()
	for i := 0; i < stateTestRepeats; i++ {
		_ = ren.SetDrawColor(drawColor.R, drawColor.G, drawColor.B, drawColor.A)
		_ = ren.SetDrawBlendMode(BLENDMODE_BLEND)
		_ = ren.SetClipRect(&clip)
		_ = tex.SetColorMod(textureColor.R, textureColor.G, textureColor.B)
		_ = tex.SetAlphaMod(stateTestAlpha)
		_ = tex.SetBlendMode(BLENDMODE_BLEND)
		_ = tex.SetScaleMode(ScaleModeNearest)
		var state TextureState
		tex.State(&state)
		_ = tex.Access()
		_, _ = tex.GetBlendMode()
		_, _ = tex.GetAlphaMod()
		_, _ = tex.GetScaleMode()
		_ = ren.GetClipRect()
		_ = ren.IsClipEnabled()
		_ = ren.GetRenderTarget()
	}
	if got := ren.Calls() - before; got != 0 {
		t.Fatalf("unchanged state made %d SDL calls, want 0", got)
	}
}

func TestStateCacheRestoresClipPerRenderTarget(t *testing.T) {
	ren := newSoftwareRenderer(t)
	first, err := ren.CreateTexture(uint32(PIXELFORMAT_ABGR8888), TEXTUREACCESS_TARGET, texTestTexW, texTestTexW)
	if err != nil {
		t.Fatalf("first target: %v", err)
	}
	defer first.Destroy()
	second, err := ren.CreateTexture(uint32(PIXELFORMAT_ABGR8888), TEXTUREACCESS_TARGET, texTestTexW, texTestTexW)
	if err != nil {
		t.Fatalf("second target: %v", err)
	}
	defer second.Destroy()
	firstClip := Rect{X: 1, Y: 2, W: 5, H: 6}
	secondClip := Rect{X: 3, Y: 4, W: 7, H: 8}
	_ = ren.SetRenderTarget(first)
	_ = ren.SetClipRect(&firstClip)
	_ = ren.SetRenderTarget(second)
	_ = ren.SetClipRect(&secondClip)
	_ = ren.SetRenderTarget(first)
	if got := ren.GetRenderTarget(); got != first {
		t.Fatalf("target = %p, want first %p", got, first)
	}
	if got := ren.GetClipRect(); got != firstClip {
		t.Errorf("first target clip = %+v, want %+v", got, firstClip)
	}
	before := ren.Calls()
	_ = ren.SetRenderTarget(first)
	_ = ren.SetClipRect(&firstClip)
	if got := ren.Calls() - before; got != 0 {
		t.Errorf("repeated target and clip made %d SDL calls, want 0", got)
	}
	_ = ren.SetRenderTarget(second)
	if got := ren.GetClipRect(); got != secondClip {
		t.Errorf("second target clip = %+v, want %+v", got, secondClip)
	}
}
