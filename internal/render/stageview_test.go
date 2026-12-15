package render

import (
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/scene"
)

// TestStageViewChatCache pins the chat-text cache key lifecycle StageView owns for a pane: a matching key keeps
// the built raster, invalidation forces a rebuild, a failed build arms the fallback until the next attempt, and
// releasing the chat drops the raster while keeping the bounded glyph cache.
func TestStageViewChatCache(t *testing.T) {
	s := NewStageView(nil, false)
	if s.ChatReady() || s.ChatMatches(ChatTextKey{}) {
		t.Fatal("a fresh StageView must hold no chat text")
	}
	key := ChatTextKey{Raw: "raw one", Text: "one", Scale: 100, WrapW: 300, DevPct: 100}
	raster := &MessageRaster{}
	s.SetChatRaster(key, raster)
	if !s.ChatReady() || !s.ChatMatches(key) || s.Raster() != raster || s.Animated() != nil {
		t.Fatal("SetChatRaster did not install the raster and its key")
	}
	if s.ChatMatches(ChatTextKey{Raw: "raw two", Text: "two"}) {
		t.Fatal("a different key must not match the cached raster")
	}
	if s.FailedText() != "" {
		t.Fatal("a successful build must clear the failure text")
	}

	// InvalidateChatText keeps the raster for this frame but breaks the key so the next Ensure rebuilds.
	s.InvalidateChatText()
	if s.Raster() != raster || s.ChatMatches(key) {
		t.Fatal("invalidate must keep the raster and force the next key mismatch")
	}

	if old := s.BeginChatRebuild(); old != "raw one" {
		t.Fatalf("BeginChatRebuild returned old raw %q, want raw one", old)
	}
	if s.ChatReady() || s.Raster() != nil || s.FailedText() != "" {
		t.Fatal("BeginChatRebuild must drop the raster and clear the failure text")
	}

	s.SetChatFailed("broken")
	if s.FailedText() != "broken" || s.ChatReady() || s.ChatMatches(key) {
		t.Fatal("SetChatFailed must arm the fallback without caching a key")
	}
	s.BeginChatRebuild()

	glyphs := s.EnsureGlyphCache(16)
	if glyphs == nil || s.GlyphCache() != glyphs || s.EnsureGlyphCache(64) != glyphs {
		t.Fatal("EnsureGlyphCache must create once and reuse the cache")
	}
	anim := &AnimatedText{}
	s.SetChatAnimated(key, anim, nil)
	if !s.ChatReady() || s.Animated() != anim || s.Raster() != nil {
		t.Fatal("SetChatAnimated must install the animated text without a raster")
	}
	s.ReleaseChat()
	if s.ChatReady() || s.Animated() != nil || s.GlyphCache() != glyphs {
		t.Fatal("ReleaseChat must drop text but keep the glyph cache")
	}
	s.PurgeChat()
	if s.GlyphCache() != nil || s.ChatKey() != (ChatTextKey{}) {
		t.Fatal("PurgeChat must drop the glyph cache and clear the key")
	}
}

// TestStageViewRebindClearsStageState pins the stage-to-stage move contract: no animation base, held-previous sprite,
// sticky scenery, stage-wide effect or chat raster from the old stage may survive, so another tab's picture can never
// leak through. The bounded glyph cache is content-addressed and may stay with the pane.
func TestStageViewRebindClearsStageState(t *testing.T) {
	s := NewStageView(nil, false)
	old := animState{
		base: "old/sprite", frame: 3, elapsed: time.Second, finished: true, startReported: true, shownSrc: 2,
		lastGood: "old/sprite", lastGoodName: "Phoenix", scaleName: "Phoenix", scaleIdleH: 12,
		coldFor: time.Second, fadeLeft: time.Second, heldKey: HeldKeyPrefix + "old/sprite",
	}
	s.speakerAnim, s.pairAnim, s.shoutAnim = old, old, old
	s.bgAnim, s.deskAnim, s.speedlineAnim = old, old, old
	s.slideAnim, s.slidePairAnim, s.overlayAnim, s.prevAnim = old, old, old, old
	s.groupAnims = []animState{old, old}
	s.overlayGen = 9
	s.shownBases[0] = "old/bg"
	s.punchLeft, s.prevShoutOn = time.Second, true
	s.entranceLeft, s.prevSpeaker = time.Second, "Phoenix"
	s.prevLayer = scene.SpriteLayer{Name: "Phoenix", Active: "old/sprite"}
	s.prevClockMark, s.fxClock, s.rainbowPhase = time.Second, time.Second, time.Second
	s.SetChatRaster(ChatTextKey{Raw: "old", Text: "old message"}, &MessageRaster{})
	glyphs := s.EnsureGlyphCache(16)

	s.Rebind()

	layers := map[string]*animState{
		"speaker": &s.speakerAnim, "pair": &s.pairAnim, "shout": &s.shoutAnim, "bg": &s.bgAnim,
		"desk": &s.deskAnim, "speedline": &s.speedlineAnim, "slide": &s.slideAnim,
		"slidePair": &s.slidePairAnim, "overlay": &s.overlayAnim, "preview": &s.prevAnim,
	}
	for name, a := range layers {
		if *a != (animState{}) {
			t.Errorf("%s animation state survived Rebind: %+v", name, *a)
		}
	}
	if s.groupAnims != nil {
		t.Errorf("group animations survived Rebind (%d entries), want cleared slice", len(s.groupAnims))
	}
	if s.overlayGen != 0 || s.shownBases != [shownLayers]string{} {
		t.Errorf("stage-wide animation state survived: overlayGen=%d shownBases=%v", s.overlayGen, s.shownBases)
	}
	if s.punchLeft != 0 || s.prevShoutOn || s.entranceLeft != 0 || s.prevSpeaker != "" {
		t.Errorf("shout/entrance state survived: punch=%v prevShout=%v entrance=%v prevSpeaker=%q",
			s.punchLeft, s.prevShoutOn, s.entranceLeft, s.prevSpeaker)
	}
	if s.prevLayer != (scene.SpriteLayer{}) || s.prevClockMark != 0 || s.fxClock != 0 || s.rainbowPhase != 0 {
		t.Errorf("preview/effect state survived: layer=%+v clockMark=%v fxClock=%v rainbow=%v",
			s.prevLayer, s.prevClockMark, s.fxClock, s.rainbowPhase)
	}
	if s.ChatReady() || s.ChatKey() != (ChatTextKey{}) {
		t.Errorf("chat text survived Rebind: ready=%v key=%+v", s.ChatReady(), s.ChatKey())
	}
	if s.GlyphCache() != glyphs {
		t.Error("Rebind dropped the bounded white-glyph cache; it is content-addressed and belongs to the pane")
	}
}
