package courtroom

import (
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/scene"
)

// char.ini [Options] scaling= spellings; "fast" is AO2's Qt alias for pixel (see get_scaling).
const (
	scalingKeyPixel  = "pixel"
	scalingKeyFast   = "fast"
	scalingKeySmooth = "smooth"
)

// ScalingMode resolves the char.ini request; unknown and absent are Auto, as AO2 falls through.
func (c *CharINI) ScalingMode() scene.ScalingMode {
	if c == nil {
		return scene.ScalingAuto
	}
	return ParseScalingMode(c.Scaling)
}

// ParseScalingMode maps a raw scaling= value to a mode, ignoring case and spaces because char.inis are hand-edited.
func ParseScalingMode(raw string) scene.ScalingMode {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case scalingKeyPixel, scalingKeyFast:
		return scene.ScalingPixel
	case scalingKeySmooth:
		return scene.ScalingSmooth
	default:
		return scene.ScalingAuto
	}
}

// scalingFor asks the App what filter a character requested; call once per message, never per frame.
func (c *Courtroom) scalingFor(charName string) scene.ScalingMode {
	if c.Assets == nil || charName == "" {
		return scene.ScalingAuto
	}
	return c.Assets.SpriteScaling(charName)
}
