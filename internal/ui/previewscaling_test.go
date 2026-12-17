package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/scene"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// TestPairPreviewUsesTheCharactersScaling pins the unified rule: the pair menu's ghost presenters now use the same
// char.ini scaling filter as the sprite-preview box.
func TestPairPreviewUsesTheCharactersScaling(t *testing.T) {
	const winW, winH = 800, 600
	for _, tc := range []struct {
		name    string
		scaling scene.ScalingMode
		before  sdl.ScaleMode
		want    sdl.ScaleMode
	}{
		{"pixel", scene.ScalingPixel, sdl.ScaleModeLinear, sdl.ScaleModeNearest},
		{"smooth", scene.ScalingSmooth, sdl.ScaleModeNearest, sdl.ScaleModeLinear},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newPreviewFeedApp(t)
			a.activeState().urls = courtroom.NewURLBuilder("http://test.example/base/")
			a.charMetaCache = map[string]charMeta{a.charINIURL(tc.name): {done: true, scaling: tc.scaling}}
			page, ok := a.d.Store.Get(previewFeedFixtureBase)
			if !ok {
				t.Fatal("fixture page missing")
			}
			page.ApplyScaleMode(a.ctx.Ren, tc.before)

			p := new(pairPreview)
			p.drawSprite(a, &p.self, a.spriteEnv(), sdl.Rect{X: 0, Y: 0, W: winW, H: winH}, tc.name, previewFeedFixtureBase, nil, 0, 0, false, 255)

			got, err := page.Frames[0].GetScaleMode()
			if err != nil {
				t.Skipf("scale mode unreadable: %v", err)
			}
			if got != tc.want {
				t.Errorf("pair preview filter = %d, want %d", got, tc.want)
			}
		})
	}
}

// TestSpritePreviewUsesTheCharactersScaling: the preview draws a character's sprite with its char.ini filter before
// the sprite has ever been on stage (#88).
func TestSpritePreviewUsesTheCharactersScaling(t *testing.T) {
	const winW, winH = 800, 600
	for _, tc := range []struct {
		name    string
		scaling scene.ScalingMode
		before  sdl.ScaleMode
		want    sdl.ScaleMode
	}{
		{"pixel", scene.ScalingPixel, sdl.ScaleModeLinear, sdl.ScaleModeNearest},
		{"smooth", scene.ScalingSmooth, sdl.ScaleModeNearest, sdl.ScaleModeLinear},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newPreviewFeedApp(t)
			a.activeState().urls = courtroom.NewURLBuilder("http://test.example/base/")
			a.charMetaCache = map[string]charMeta{a.charINIURL(tc.name): {done: true, scaling: tc.scaling}}
			page, ok := a.d.Store.Get(previewFeedFixtureBase)
			if !ok {
				t.Fatal("fixture page missing")
			}
			page.ApplyScaleMode(a.ctx.Ren, tc.before)

			a.setSource(spriteSource{base: a.previewBase, kind: assets.AssetTypeCharSprite, char: tc.name}, "")
			a.drawSpritePreview(winW, winH, "")

			got, err := page.Frames[0].GetScaleMode()
			if err != nil {
				t.Skipf("scale mode unreadable: %v", err)
			}
			if got != tc.want {
				t.Errorf("preview filter = %d, want %d", got, tc.want)
			}
		})
	}
}
