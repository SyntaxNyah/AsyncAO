package courtroom

import (
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/scene"
)

// OverlayRealizationEffect is the effect name started by the realization field and inline triggers.
const OverlayRealizationEffect = "realization"

// EffectNameIsNone reports the wire's no-effect sentinels.
func EffectNameIsNone(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "-", "none":
		return true
	default:
		return false
	}
}

// OverlaySoundPlayable filters sound sentinels.
func OverlaySoundPlayable(sound string) bool {
	switch strings.ToLower(strings.TrimSpace(sound)) {
	case "", "0", "-", "none":
		return false
	default:
		return true
	}
}

// parseEffectsField splits EFFECTS per courtroom.cpp:4154-4172.
func parseEffectsField(raw string) (fx, folder, sound string) {
	parts := strings.Split(raw, "|")
	fx = parts[0]
	if len(parts) > 1 {
		sound = parts[1]
	}
	if len(parts) > 2 {
		folder = parts[1]
		sound = parts[2]
	}
	return fx, folder, sound
}

// BuildEffectsField assembles "<name>|<folder>|<sound>".
func BuildEffectsField(name, folder, sound string) string {
	if name == "" {
		return ""
	}
	return name + "|" + folder + "|" + sound
}

// beginMessage marks a new message and clears only its trigger; running finite effects stay alive.
func (c *Courtroom) beginMessage() {
	c.Scene.MessageGen++
	c.Scene.Effect = scene.SceneEffect{Gen: c.Scene.Effect.Gen}
}

// fireEffect records one document trigger for the UI's effect manager.
func (c *Courtroom) fireEffect(name, folder, wireSound, char string, realization bool) {
	if strings.TrimSpace(name) == "" {
		return
	}
	c.Scene.Effect = scene.SceneEffect{
		Name: name, Origin: c.urls.Origin(), Folder: folder, WireSound: wireSound, CharName: char,
		Realization: realization, Visible: c.effectsVisible(), Gen: c.Scene.Effect.Gen + 1,
	}
}

// OverlayEffectsFolderFor defaults to the sender's char.ini effects folder.
func (c *Courtroom) OverlayEffectsFolderFor(char string) string {
	if c.Assets == nil || char == "" {
		return ""
	}
	return strings.TrimSpace(c.Assets.EffectsFolderFor(char))
}

// realizationFolder is the legacy lookup folder for field, inline and frame realization.
func (c *Courtroom) realizationFolder(char string) string {
	if c.Chars == nil {
		return ""
	}
	return strings.TrimSpace(c.Chars.ChatSkinFor(char))
}

// PlayEffectSound plays a resolved effect sound through the room's own audio sink.
func (c *Courtroom) PlayEffectSound(base string) {
	if base != "" {
		c.audio.PlaySFX(base, 0) // AssetType: SFX (effect document)
	}
}
