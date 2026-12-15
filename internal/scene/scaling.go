package scene

// Per-sprite texture filtering, ported from AO2-Client: the user's mode overrides char.ini, not the other way round.
type ScalingMode uint8

const (
	ScalingAuto ScalingMode = iota
	// ScalingSmooth filters with SDL linear.
	ScalingSmooth
	// ScalingPixel point-samples with SDL nearest.
	ScalingPixel
)

// ResolveScalingMode applies AO2's precedence; the caller settles Auto, as only the draw site knows the target size.
func ResolveScalingMode(user, char ScalingMode) ScalingMode {
	if user != ScalingAuto {
		return user // an explicit user choice is not overridable by an asset
	}
	return char
}
