package render

import (
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
)

// StageView is one visible stage's graphics: a Viewport plus the chat message's cached text. It lives on a pane
// (ui.pane), never on a tab's session state, so a background tab owns no rendered text or stage textures.
type StageView struct {
	*Viewport
	raster   *MessageRaster
	anim     *AnimatedText
	animFont *ttf.Font
	glyphs   *GlyphCache
	key      ChatTextKey
	failed   string
}

// NewStageView builds a StageView over a fresh Viewport.
func NewStageView(store *TextureStore, flushLayers bool) *StageView {
	return &StageView{Viewport: NewViewport(store, flushLayers)}
}

// WrapStageView builds a StageView around an existing Viewport.
func WrapStageView(vp *Viewport) *StageView {
	return &StageView{Viewport: vp}
}

// ChatTextKey is everything a cached chat raster or animated text depends on; equal keys reuse the cached text.
type ChatTextKey struct {
	Raw        string
	Text       string
	Color      int
	Scale      int
	WrapW      int32
	Skinned    bool
	MsgR       uint8
	MsgG       uint8
	MsgB       uint8
	MsgColorOn bool
	DevPct     int32
	EffSig     uint64
	Centered   bool
}

// Raster returns the plain message raster, nil when none is cached.
func (s *StageView) Raster() *MessageRaster { return s.raster }

// Animated returns the per-glyph animated text, nil when none is cached.
func (s *StageView) Animated() *AnimatedText { return s.anim }

// AnimatedFont returns the face the animated text was laid out with.
func (s *StageView) AnimatedFont() *ttf.Font { return s.animFont }

// FailedText returns the message whose raster could not be built, arming the plain-label fallback.
func (s *StageView) FailedText() string { return s.failed }

// GlyphCache returns the shared white-glyph cache, nil until an animated message creates it.
func (s *StageView) GlyphCache() *GlyphCache { return s.glyphs }

// EnsureGlyphCache returns the glyph cache, creating it at cap on first use.
func (s *StageView) EnsureGlyphCache(cap int) *GlyphCache {
	if s.glyphs == nil {
		s.glyphs = NewGlyphCache(cap)
	}
	return s.glyphs
}

// ChatReady reports whether any chat text is cached (a raster or an animated layout).
func (s *StageView) ChatReady() bool { return s.raster != nil || s.anim != nil }

// ChatKey returns the key of the last successfully built chat text. It is meaningful only while ChatReady.
func (s *StageView) ChatKey() ChatTextKey { return s.key }

// ChatMatches reports whether the cached chat text is present and was built for key.
func (s *StageView) ChatMatches(key ChatTextKey) bool { return s.ChatReady() && s.key == key }

// BeginChatRebuild drops the current raster and animated text and returns the previous message's raw text, so the
// caller can clear the selection when a different message arrives.
func (s *StageView) BeginChatRebuild() string {
	if s.raster != nil {
		s.raster.Destroy()
		s.raster = nil
	}
	s.anim, s.animFont = nil, nil
	s.failed = ""
	return s.key.Raw
}

// SetChatRaster stores a freshly built raster as the current chat text.
func (s *StageView) SetChatRaster(key ChatTextKey, raster *MessageRaster) {
	s.raster, s.anim, s.animFont = raster, nil, nil
	s.key, s.failed = key, ""
}

// SetChatAnimated stores a freshly laid-out animated message as the current chat text.
func (s *StageView) SetChatAnimated(key ChatTextKey, anim *AnimatedText, font *ttf.Font) {
	s.raster, s.anim, s.animFont = nil, anim, font
	s.key, s.failed = key, ""
}

// SetChatFailed records that the message could not be rasterized; the next frame retries and, until then, the caller
// draws the plain wrapped label.
func (s *StageView) SetChatFailed(text string) { s.failed = text }

// Rebind moves this view to another stage: the viewport drops its animation state, held-previous sprites and
// sticky scenery, and the chat raster is released so the new stage's message rasterizes afresh. The bounded glyph
// cache is kept: it is content-addressed by font and rune, not by any one stage.
func (s *StageView) Rebind() {
	s.ReleaseChat()
	if s.Viewport != nil {
		s.Viewport.Rebind()
	}
}

// InvalidateChatText forces the next Ensure to rebuild the chat text without discarding the cached copy yet.
func (s *StageView) InvalidateChatText() { s.key.Text = "" }

// ReleaseChat frees the cached chat raster and layout but keeps the white-glyph cache.
func (s *StageView) ReleaseChat() {
	if s.raster != nil {
		s.raster.Destroy()
	}
	s.raster, s.anim, s.animFont = nil, nil, nil
	s.key, s.failed = ChatTextKey{}, ""
}

// PurgeChat frees the cached chat raster, layout and white-glyph textures.
func (s *StageView) PurgeChat() {
	s.ReleaseChat()
	if s.glyphs != nil {
		s.glyphs.Purge()
		s.glyphs = nil
	}
}
