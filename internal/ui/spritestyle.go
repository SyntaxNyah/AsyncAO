package ui

import (
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/scene"
)

// Sprite Style: a recolour, opacity, glow and motion for your own character, sent with each message in a MEX so AsyncAO
// players see it while AO2/webAO see a normal character. Sticky (config), sent in sendIC.

// styleFromPref converts the saved pref to the courtroom value; config can't import courtroom.
func styleFromPref(p config.SpriteStylePref) scene.SpriteStyle {
	s := scene.SpriteStyle{
		Tint: p.Tint, R: p.R, G: p.G, B: p.B,
		Opacity: p.Opacity, Glow: p.Glow, Wobble: p.Wobble, Spin: p.Spin,
		HueCycle: p.HueCycle, FlipH: p.FlipH,
		Invert: p.Invert, Grayscale: p.Grayscale, Sepia: p.Sepia, Posterize: p.Posterize, Motion: p.Motion,
		Restyle: p.Restyle, // the "10 more restyles" picker (a courtroom.Variant* code, or 0)
		Outline: p.Outline, DropShadow: p.DropShadow, Glitch: p.Glitch,
		OutlineR: p.OutlineR, OutlineG: p.OutlineG, OutlineB: p.OutlineB, // custom outline colour (0,0,0 = white)
		Brightness: p.Brightness, Scale: p.Scale, Rotation: p.Rotation,
	}
	// Custom motion path: 2 or more active points turn it on; PathLen 0 falls back to Motion.
	s.Path = p.Path
	if p.PathLen >= 2 && int(p.PathLen) <= len(s.Path) {
		s.PathLen = p.PathLen
	}
	// Two-tone hue paint needs Tint+Grayscale and a split; otherwise all-zero, so a stale pref can't fatten the wire
	// frame or fire a change marker that renders the same.
	if p.Tint && p.Grayscale && p.PaintSplit != 0 {
		s.PaintSplit = p.PaintSplit
		s.Paint2R, s.Paint2G, s.Paint2B = p.Paint2R, p.Paint2G, p.Paint2B
	}
	// Same gating for Glitch; an out-of-range stored mode falls back to Classic, like decode.
	if p.Glitch {
		if p.GlitchMode < scene.GlitchModeCount {
			s.GlitchMode = p.GlitchMode
		}
		s.GlitchAR, s.GlitchAG, s.GlitchAB = p.GlitchAR, p.GlitchAG, p.GlitchAB
		s.GlitchBR, s.GlitchBG, s.GlitchBB = p.GlitchBR, p.GlitchBG, p.GlitchBB
	}
	return s
}

func (a *App) mySpriteStyle() scene.SpriteStyle {
	return styleFromPref(a.d.Prefs.Load().MySpriteStyle)
}

func (a *App) openSpriteStyle() { a.activeScreen().showStyleBox = !a.activeScreen().showStyleBox }

// styleTravels says how others get the sprite style and text effects: with a MEX, or as hidden characters in the
// message on a server without it if the player wants that. Neither means only this player sees them.
func (a *App) styleTravels() (mex, hidden bool) {
	if a.activeState().sess == nil {
		return false, false
	}
	mex = a.activeState().sess.Features.Has(protocol.FeatureMessageExtras)
	return mex, !mex && a.d.Prefs.Load().StyleInChatText
}

// styleTravelNote is a line for the Restyle and Text FX places when others won't see them.
func (a *App) styleTravelNote() string {
	if mex, hidden := a.styleTravels(); mex || hidden || a.activeState().sess == nil {
		return ""
	}
	return "This server has no MEX, so others don't see it (Settings can hide it in the text)."
}

// spriteStylePresets are the picker's quick tint swatches.
var spriteStylePresets = []struct {
	name    string
	r, g, b uint8
}{
	{"Red", 255, 70, 70}, {"Orange", 255, 140, 40}, {"Gold", 255, 205, 50},
	{"Lime", 150, 240, 70}, {"Green", 60, 220, 90}, {"Cyan", 60, 220, 230},
	{"Blue", 80, 140, 255}, {"Purple", 180, 90, 245}, {"Pink", 255, 110, 220},
	{"White", 255, 255, 255}, {"Shadow", 70, 70, 95},
	// A fuller palette.
	{"Crimson", 180, 30, 55}, {"Magenta", 235, 50, 190}, {"Indigo", 85, 65, 200},
	{"Teal", 25, 170, 160}, {"Mint", 155, 245, 205}, {"Lavender", 200, 175, 255},
	{"Rose", 255, 150, 175}, {"Brown", 150, 100, 60}, {"Slate", 110, 125, 150},
}
