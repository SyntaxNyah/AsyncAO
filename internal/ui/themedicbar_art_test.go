package ui

import (
	"image"
	"image/color"
	"image/draw"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// TestShoutAdjacentIconsDrawThemeArt proves the themed draw uses each button's resident art.
func TestShoutAdjacentIconsDrawThemeArt(t *testing.T) {
	const (
		shoutArtWindowW        = 1280
		shoutArtWindowH        = 720
		shoutArtSide           = 2
		shoutArtOpaque         = 255
		shoutArtPointerOutside = -1000
	)
	a, cleanup := stageThemedCourtroom(t)
	defer cleanup()
	a.themeTex = map[string]bool{}
	a.themePages = map[string]*render.TexturePage{}
	lay := a.themeWindowLayout(shoutArtWindowW, shoutArtWindowH)
	if !lay.Valid {
		t.Fatal("the staged theme did not produce a canvas")
	}
	ct, err := render.NewCaptureTarget(a.ctx.Ren, shoutArtWindowW, shoutArtWindowH)
	if err != nil {
		t.Skipf("capture target unavailable: %v", err)
	}
	defer ct.Close()
	pointAt(a.ctx, shoutArtPointerOutside, shoutArtPointerOutside)

	tests := []struct {
		key  string
		want color.RGBA
	}{
		{"realization", color.RGBA{R: shoutArtOpaque, A: shoutArtOpaque}},
		{"screenshake", color.RGBA{G: shoutArtOpaque, A: shoutArtOpaque}},
	}
	for _, tc := range tests {
		img := image.NewRGBA(image.Rect(0, 0, shoutArtSide, shoutArtSide))
		draw.Draw(img, img.Bounds(), image.NewUniform(tc.want), image.Point{}, draw.Src)
		dec := &assets.Decoded{
			Frames: []*image.RGBA{img},
			Width:  shoutArtSide,
			Height: shoutArtSide,
			Opaque: true,
		}
		stem := themeBtnStem(tc.key)
		if err := a.d.Store.UploadPinned(themeTexKey(stem), dec); err != nil {
			t.Fatalf("upload %q: %v", stem, err)
		}
		a.themeTex[stem] = true
	}

	frame, err := ct.Capture(a.ctx.Ren, func(sdl.Rect) {
		a.drawCourtroom(shoutArtWindowW, shoutArtWindowH)
	})
	if err != nil {
		t.Skipf("offscreen capture unavailable headlessly: %v", err)
	}
	for _, tc := range tests {
		r, ok := lay.Rect(tc.key)
		if !ok {
			t.Errorf("%q has no themed rect", tc.key)
			continue
		}
		got := frame.RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2))
		if got != tc.want {
			t.Errorf("%q centre pixel = %+v, want theme art %+v", tc.key, got, tc.want)
		}
	}
}
