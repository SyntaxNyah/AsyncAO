package ui

import (
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	testImageFrames     = 3
	testImageFrameDelay = 100 * time.Millisecond
	testImageLongDelay  = time.Second
)

type storeImages struct{ page *render.TexturePage }

func (s *storeImages) Page(uikit.PaintImage) *render.TexturePage { return s.page }

func testAnimatedPage(delay time.Duration) *render.TexturePage {
	delays := make([]time.Duration, testImageFrames)
	for i := range delays {
		delays[i] = delay
	}
	return &render.TexturePage{Frames: make([]*sdl.Texture, testImageFrames), Delays: delays, Animated: true}
}

func TestEffectImageReResolvesAfterEviction(t *testing.T) {
	store := &storeImages{page: testAnimatedPage(testImageFrameDelay)}
	source := &effectImageSource{base: store, animations: map[string]*effectImageAnimation{}, loop: true}
	image := uikit.PaintImage{Key: "effect.webp"}
	now := render.PresentedTime(time.Now())
	source.now = now
	if source.Page(image) == nil {
		t.Fatal("resident animated page did not resolve")
	}
	old := store.page
	store.page = nil
	source.update(render.PresentedTime(now.Time().Add(testImageLongDelay)))
	if delay, ok := source.nextDelay(); ok {
		t.Errorf("an evicted image reported due time %v", delay)
	}
	if source.done() {
		t.Error("an evicted image must wait for its page, not finish")
	}
	if source.animations[image.Key].frame != 0 {
		t.Error("an evicted image advanced")
	}
	store.page = testAnimatedPage(testImageLongDelay)
	source.update(render.PresentedTime(now.Time().Add(testImageLongDelay + testImageFrameDelay)))
	if delay, ok := source.nextDelay(); !ok || delay <= testImageFrameDelay {
		t.Errorf("due after reload = %v, %v, want the reloaded page's delays rather than %p's", delay, ok, old)
	}
}
