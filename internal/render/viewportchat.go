package render

import (
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/text"
)

// ChatTextKey is everything a cached chat raster or animated text depends on; equal keys reuse the cached text.
type ChatTextKey struct {
	Raw      string
	Text     string
	Color    int
	Scale    int
	WrapW    int32
	Skinned  bool
	DevPct   int32
	EffSig   uint64
	Centered bool
	Font     text.Style
	Ink      sdl.Color
	RowPitch int32
}

// ShownameKey is everything a cached showname raster depends on; equal keys reuse it.
type ShownameKey struct {
	Text   string
	Color  sdl.Color
	Font   text.Style
	Emoji  text.Style
	Bold   bool
	DevPct int32
	Gen    int
}

// ShownameMatches reports whether the cached showname raster was built for key.
func (v *Viewport) ShownameMatches(key ShownameKey) bool { return v.name != nil && v.nameKey == key }

// SetShowname replaces the cached showname raster; nil clears it.
func (v *Viewport) SetShowname(key ShownameKey, m *MessageRaster) {
	v.name, v.nameKey = m, key
}

// Raster returns the plain message raster, nil when none is cached.
func (v *Viewport) Raster() *MessageRaster { return v.raster }

// Animated returns the per-glyph animated text, nil when none is cached.
func (v *Viewport) Animated() *AnimatedText { return v.anim }

// ChatReady reports whether any chat text is cached (a raster or an animated layout).
func (v *Viewport) ChatReady() bool { return v.raster != nil || v.anim != nil }

// ChatKey returns the key of the last successfully built chat text. It is meaningful only while ChatReady.
func (v *Viewport) ChatKey() ChatTextKey { return v.key }

// ChatMatches reports whether the cached chat text is present and was built for key.
func (v *Viewport) ChatMatches(key ChatTextKey) bool { return v.ChatReady() && v.key == key }

// BeginChatRebuild drops the current raster and animated text and returns the previous message's raw text, so the
// caller can clear the selection when a different message arrives.
func (v *Viewport) BeginChatRebuild() string {
	v.raster, v.anim = nil, nil
	return v.key.Raw
}

// SetChatRaster stores a freshly built raster as the current chat text.
func (v *Viewport) SetChatRaster(key ChatTextKey, raster *MessageRaster) {
	v.raster, v.anim = raster, nil
	v.key = key
}

// SetChatAnimated stores a freshly laid-out animated message as the current chat text.
func (v *Viewport) SetChatAnimated(key ChatTextKey, anim *AnimatedText) {
	v.raster, v.anim = nil, anim
	v.key = key
}

// InvalidateChatText forces the next Ensure to rebuild the chat text without discarding the cached copy yet.
func (v *Viewport) InvalidateChatText() { v.key.Text = "" }

// ReleaseChat drops the cached chat raster and layout.
func (v *Viewport) ReleaseChat() {
	v.raster, v.anim = nil, nil
	v.key = ChatTextKey{}
	v.name, v.nameKey = nil, ShownameKey{}
}
