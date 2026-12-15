package scene

import (
	"math"
	"testing"
)

// TestResolveScalingMode pins AO2's precedence: an explicit user choice wins, Auto defers to the character's mode,
// and two Auto values stay Auto (the draw site settles it against the target size).
func TestResolveScalingMode(t *testing.T) {
	tests := []struct {
		name string
		user ScalingMode
		char ScalingMode
		want ScalingMode
	}{
		{"user smooth wins over pixel", ScalingSmooth, ScalingPixel, ScalingSmooth},
		{"user pixel wins over smooth", ScalingPixel, ScalingSmooth, ScalingPixel},
		{"auto defers to smooth", ScalingAuto, ScalingSmooth, ScalingSmooth},
		{"auto defers to pixel", ScalingAuto, ScalingPixel, ScalingPixel},
		{"both auto stays auto", ScalingAuto, ScalingAuto, ScalingAuto},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ResolveScalingMode(tc.user, tc.char); got != tc.want {
				t.Errorf("ResolveScalingMode(%v, %v) = %v, want %v", tc.user, tc.char, got, tc.want)
			}
		})
	}
}

// TestSceneOverlayActive pins that a zero overlay is inactive and any base activates it.
func TestSceneOverlayActive(t *testing.T) {
	if (SceneOverlay{}).Active() {
		t.Error("a zero overlay must be inactive")
	}
	if !(SceneOverlay{Base: "effects/flash"}).Active() {
		t.Error("an overlay with a base must be active")
	}
}

// TestSpriteStyleActive pins which style fields make a style travel: neutral percentages and a too-short path do
// nothing, while any render-affecting choice does.
func TestSpriteStyleActive(t *testing.T) {
	tests := []struct {
		name  string
		style SpriteStyle
		want  bool
	}{
		{"zero style", SpriteStyle{}, false},
		{"opacity 100 is neutral", SpriteStyle{Opacity: 100}, false},
		{"brightness 100 is neutral", SpriteStyle{Brightness: 100}, false},
		{"scale 100 is neutral", SpriteStyle{Scale: 100}, false},
		{"opacity below 100 applies", SpriteStyle{Opacity: 99}, true},
		{"brightness away from 100 applies", SpriteStyle{Brightness: 99}, true},
		{"scale away from 100 applies", SpriteStyle{Scale: 99}, true},
		{"rotation applies", SpriteStyle{Rotation: 1}, true},
		{"one-point path is not a path", SpriteStyle{PathLen: 1}, false},
		{"two-point path applies", SpriteStyle{PathLen: 2}, true},
		{"motion none is neutral", SpriteStyle{Motion: MotionNone}, false},
		{"restyle none is neutral", SpriteStyle{Restyle: 0}, false},
		{"restyle applies", SpriteStyle{Restyle: uint8(FirstRestyle)}, true},
		{"tint applies", SpriteStyle{Tint: true}, true},
		{"motion applies", SpriteStyle{Motion: MotionOrbit}, true},
		{"outline applies", SpriteStyle{Outline: true}, true},
		{"glitch applies", SpriteStyle{Glitch: true}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.style.Active(); got != tc.want {
				t.Errorf("Active() = %v, want %v for %+v", got, tc.want, tc.style)
			}
		})
	}
}

// TestSpriteStyleVariantPrecedence pins Variant: a valid Restyle overrides the classic bools, classic Restyle values
// are not valid in the Restyle field, and the classic bools resolve Invert > Grayscale > Sepia > Posterize.
func TestSpriteStyleVariantPrecedence(t *testing.T) {
	tests := []struct {
		name  string
		style SpriteStyle
		want  VariantEffect
	}{
		{"none", SpriteStyle{}, VariantNone},
		{"invert beats grayscale", SpriteStyle{Invert: true, Grayscale: true}, VariantInvert},
		{"grayscale beats sepia", SpriteStyle{Grayscale: true, Sepia: true}, VariantGrayscale},
		{"sepia beats posterize", SpriteStyle{Sepia: true, Posterize: true}, VariantSepia},
		{"posterize alone", SpriteStyle{Posterize: true}, VariantPosterize},
		{"restyle beats invert", SpriteStyle{Restyle: uint8(VariantNeon), Invert: true}, VariantNeon},
		{"restyle at the last effect", SpriteStyle{Restyle: uint8(VariantCount - 1)}, VariantEffect(VariantCount - 1)},
		{"restyle at count is invalid", SpriteStyle{Restyle: uint8(VariantCount), Invert: true}, VariantInvert},
		{"restyle past count falls back to sepia", SpriteStyle{Restyle: uint8(VariantCount + 3), Sepia: true}, VariantSepia},
		{"silhouette is not a restyle", SpriteStyle{Restyle: uint8(VariantSilhouette), Invert: true}, VariantInvert},
		{"restyle before the range is not a restyle", SpriteStyle{Restyle: uint8(VariantInvert)}, VariantNone},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.style.Variant(); got != tc.want {
				t.Errorf("Variant() = %v, want %v for %+v", got, tc.want, tc.style)
			}
		})
	}
}

// TestSpriteStyleAlphaMod pins opacity conversion: 0 and 100 are opaque, and anything below MinVisibleOpacity is
// floored so a received style cannot make a sprite invisible.
func TestSpriteStyleAlphaMod(t *testing.T) {
	const opaque = math.MaxUint8
	if got := (SpriteStyle{}).AlphaMod(); got != opaque {
		t.Errorf("zero opacity AlphaMod = %d, want %d", got, opaque)
	}
	if got := (SpriteStyle{Opacity: PercentMax}).AlphaMod(); got != opaque {
		t.Errorf("100%% opacity AlphaMod = %d, want %d", got, opaque)
	}
	floor := uint8(MinVisibleOpacity * opaque / PercentMax)
	if got := (SpriteStyle{Opacity: 1}).AlphaMod(); got != floor {
		t.Errorf("opacity 1 AlphaMod = %d, want floor %d", got, floor)
	}
	if got := (SpriteStyle{Opacity: MinVisibleOpacity}).AlphaMod(); got != floor {
		t.Errorf("floor opacity AlphaMod = %d, want %d", got, floor)
	}
	if got := (SpriteStyle{Opacity: 50}).AlphaMod(); got != 50*opaque/PercentMax {
		t.Errorf("50%% opacity AlphaMod = %d, want %d", got, 50*opaque/PercentMax)
	}
	// A corrupt or newer-client value above 100 must not wrap around the uint8 multiply: it stays opaque.
	for _, over := range []uint8{PercentMax + 1, 255} {
		if got := (SpriteStyle{Opacity: over}).AlphaMod(); got != opaque {
			t.Errorf("opacity %d AlphaMod = %d, want opaque %d", over, got, opaque)
		}
	}
	// One point below the floor still clamps up, not down.
	if got := (SpriteStyle{Opacity: MinVisibleOpacity - 1}).AlphaMod(); got != floor {
		t.Errorf("opacity %d AlphaMod = %d, want floor %d", MinVisibleOpacity-1, got, floor)
	}
}

// TestSceneOverlayLayerValues pins the overlay layer order shared with the renderer: zero is the chat layer, and
// each later layer is distinct so an older/newer client's layer byte degrades rather than aliasing.
func TestSceneOverlayLayerValues(t *testing.T) {
	if OverlayLayerChat != 0 {
		t.Errorf("OverlayLayerChat = %d, want the zero value", OverlayLayerChat)
	}
	layers := [...]uint8{OverlayLayerChat, OverlayLayerBehind, OverlayLayerCharacter, OverlayLayerOver}
	for i := range layers {
		for j := i + 1; j < len(layers); j++ {
			if layers[i] == layers[j] {
				t.Errorf("overlay layers %d and %d share value %d", i, j, layers[i])
			}
		}
	}
}

// TestSpriteStylePercentClamps pins the percent helpers: 0 means neutral 100, values outside the published range
// clamp to it, and rotation maps the byte over a full turn.
func TestSpriteStylePercentClamps(t *testing.T) {
	brightness := []struct {
		in   uint8
		want int
	}{
		{0, PercentMax},
		{uint8(MinStyleBrightness - 1), MinStyleBrightness},
		{uint8(MinStyleBrightness), MinStyleBrightness},
		{150, 150},
		{uint8(MaxStyleBrightness), MaxStyleBrightness},
		{255, MaxStyleBrightness},
	}
	for _, tc := range brightness {
		if got := (SpriteStyle{Brightness: tc.in}).BrightnessPct(); got != tc.want {
			t.Errorf("BrightnessPct(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
	scale := []struct {
		in   uint8
		want int
	}{
		{0, PercentMax},
		{uint8(MinStyleScale - 1), MinStyleScale},
		{uint8(MinStyleScale), MinStyleScale},
		{125, 125},
		{uint8(MaxStyleScale), MaxStyleScale},
		{255, MaxStyleScale},
	}
	for _, tc := range scale {
		if got := (SpriteStyle{Scale: tc.in}).ScalePct(); got != tc.want {
			t.Errorf("ScalePct(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
	rotation := []struct {
		in   uint8
		want float64
	}{
		{0, 0},
		{64, 90},
		{128, 180},
		{192, 270},
		{255, 358.59375},
	}
	for _, tc := range rotation {
		if got := (SpriteStyle{Rotation: tc.in}).RotationDeg(); got != tc.want {
			t.Errorf("RotationDeg(%d) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

// TestWireBoundsStayOrdered pins the enum and size invariants other packages' codecs rely on.
func TestWireBoundsStayOrdered(t *testing.T) {
	if FirstRestyle != VariantRedscale {
		t.Errorf("FirstRestyle = %d, want VariantRedscale (%d)", FirstRestyle, VariantRedscale)
	}
	if VariantSilhouette >= VariantCount {
		t.Errorf("VariantCount %d must be past VariantSilhouette %d", VariantCount, VariantSilhouette)
	}
	if VariantPosterize >= FirstRestyle {
		t.Errorf("classic variants (%d) must precede FirstRestyle (%d)", VariantPosterize, FirstRestyle)
	}
	if MotionCount > 8 {
		t.Errorf("MotionCount %d does not fit the 3-bit wire enum", MotionCount)
	}
	if MaxPathPoints != 16 {
		t.Errorf("MaxPathPoints = %d, want the documented 16", MaxPathPoints)
	}
	if MinVisibleOpacity != 25 {
		t.Errorf("MinVisibleOpacity = %d, want the documented 25", MinVisibleOpacity)
	}
}
