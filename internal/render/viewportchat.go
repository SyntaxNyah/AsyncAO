package render

import (
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
)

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

// ShownameKey is everything a cached showname raster depends on; equal keys reuse it.
type ShownameKey struct {
	Text   string
	Color  sdl.Color
	Font   *ttf.Font
	Emoji  *ttf.Font
	Bold   bool
	DevPct int32
	Gen    int
}

// ShownameMatches reports whether the cached showname raster was built for key.
func (v *Viewport) ShownameMatches(key ShownameKey) bool { return v.name != nil && v.nameKey == key }

// SetShowname replaces the cached showname raster; nil clears it.
func (v *Viewport) SetShowname(key ShownameKey, m *MessageRaster) {
	if v.name != nil && v.name != m {
		v.name.Destroy()
	}
	v.name, v.nameKey = m, key
}

// Raster returns the plain message raster, nil when none is cached.
func (v *Viewport) Raster() *MessageRaster { return v.raster }

// Animated returns the per-glyph animated text, nil when none is cached.
func (v *Viewport) Animated() *AnimatedText { return v.anim }

// EnsureGlyphCache returns the glyph cache, creating it at cap on first use.
func (v *Viewport) EnsureGlyphCache(cap int) *GlyphCache {
	if v.glyphs == nil {
		v.glyphs = NewGlyphCache(cap)
	}
	return v.glyphs
}

// ChatReady reports whether any chat text is cached (a raster or an animated layout).
func (v *Viewport) ChatReady() bool { return v.raster != nil || v.anim != nil }

// ChatKey returns the key of the last successfully built chat text. It is meaningful only while ChatReady.
func (v *Viewport) ChatKey() ChatTextKey { return v.key }

// ChatMatches reports whether the cached chat text is present and was built for key.
func (v *Viewport) ChatMatches(key ChatTextKey) bool { return v.ChatReady() && v.key == key }

// BeginChatRebuild drops the current raster and animated text and returns the previous message's raw text, so the
// caller can clear the selection when a different message arrives.
func (v *Viewport) BeginChatRebuild() string {
	if v.raster != nil {
		v.raster.Destroy()
		v.raster = nil
	}
	v.anim, v.animFont = nil, nil
	return v.key.Raw
}

// SetChatRaster stores a freshly built raster as the current chat text.
func (v *Viewport) SetChatRaster(key ChatTextKey, raster *MessageRaster) {
	v.raster, v.anim, v.animFont = raster, nil, nil
	v.key = key
}

// SetChatAnimated stores a freshly laid-out animated message as the current chat text.
func (v *Viewport) SetChatAnimated(key ChatTextKey, anim *AnimatedText, font *ttf.Font) {
	v.raster, v.anim, v.animFont = nil, anim, font
	v.key = key
}

// InvalidateChatText forces the next Ensure to rebuild the chat text without discarding the cached copy yet.
func (v *Viewport) InvalidateChatText() { v.key.Text = "" }

// ReleaseChat frees the cached chat raster and layout but keeps the white-glyph cache.
func (v *Viewport) ReleaseChat() {
	if v.raster != nil {
		v.raster.Destroy()
	}
	v.raster, v.anim, v.animFont = nil, nil, nil
	v.key = ChatTextKey{}
	if v.name != nil {
		v.name.Destroy()
	}
	v.name, v.nameKey = nil, ShownameKey{}
}

// PurgeChat frees the cached chat raster, layout and white-glyph textures.
func (v *Viewport) PurgeChat() {
	v.ReleaseChat()
	if v.glyphs != nil {
		v.glyphs.Purge()
		v.glyphs = nil
	}
}
