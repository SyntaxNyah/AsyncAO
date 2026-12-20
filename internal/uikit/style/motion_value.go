package style

import (
	"cmp"
	"slices"
)

const (
	discreteFlip       = 0.5
	maxAnimationFrames = 64
	identityMatrixD    = 3
)

// ValueFrame is one property's values at a keyframe offset.
type ValueFrame struct {
	Offset float32
	Values []Value
}

// AnimationProperty is one animated property and its keyframe values.
type AnimationProperty struct {
	Name   string
	Frames []ValueFrame
}

// AppendPropertyValues appends the canonical animatable value of property.
func AppendPropertyValues(property string, computed *Computed, dst []Value) []Value {
	property = canonicalProperty(property)
	length := func(value Length) []Value { return append(dst, Value{Kind: ValueLength, Length: value}) }
	number := func(value float32) []Value { return append(dst, Value{Kind: ValueNumber, Number: value}) }
	color := func(value Color) []Value { return append(dst, Value{Kind: ValueColor, Color: value}) }
	switch property {
	case "color":
		return color(computed.Color)
	case "background-color":
		return color(computed.Background.Color)
	case "border-color":
		for _, value := range computed.BorderColors {
			dst = append(dst, Value{Kind: ValueColor, Color: value})
		}
		return dst
	case "border-top-color":
		return color(computed.BorderColors[topSide])
	case "border-right-color":
		return color(computed.BorderColors[rightSide])
	case "border-bottom-color":
		return color(computed.BorderColors[bottomSide])
	case "border-left-color":
		return color(computed.BorderColors[leftSide])
	case "caret-color":
		return color(computed.CaretColor)
	case "accent-color":
		return color(computed.AccentColor)
	case "opacity":
		return number(computed.Opacity)
	case "width":
		return length(computed.Width)
	case "height":
		return length(computed.Height)
	case "min-width":
		return length(computed.MinW)
	case "min-height":
		return length(computed.MinH)
	case "max-width":
		return length(computed.MaxW)
	case "max-height":
		return length(computed.MaxH)
	case "margin":
		return appendLengths(dst, computed.Margin[:])
	case "padding":
		return appendLengths(dst, computed.Padding[:])
	case "border-width":
		return appendLengths(dst, computed.Border[:])
	case "margin-top":
		return length(computed.Margin[topSide])
	case "margin-right":
		return length(computed.Margin[rightSide])
	case "margin-bottom":
		return length(computed.Margin[bottomSide])
	case "margin-left":
		return length(computed.Margin[leftSide])
	case "padding-top":
		return length(computed.Padding[topSide])
	case "padding-right":
		return length(computed.Padding[rightSide])
	case "padding-bottom":
		return length(computed.Padding[bottomSide])
	case "padding-left":
		return length(computed.Padding[leftSide])
	case "border-top-width":
		return length(computed.Border[topSide])
	case "border-right-width":
		return length(computed.Border[rightSide])
	case "border-bottom-width":
		return length(computed.Border[bottomSide])
	case "border-left-width":
		return length(computed.Border[leftSide])
	case "inset":
		return appendLengths(dst, computed.Inset[:])
	case "top":
		return length(computed.Inset[topSide])
	case "right":
		return length(computed.Inset[rightSide])
	case "bottom":
		return length(computed.Inset[bottomSide])
	case "left":
		return length(computed.Inset[leftSide])
	case "border-radius":
		return length(Length{Value: computed.Radius, Unit: Px})
	case "outline-color":
		return color(computed.OutlineColor)
	case "outline-width":
		return length(computed.OutlineWidth)
	case "outline-offset":
		return length(computed.OutlineOffset)
	case "line-height":
		return length(computed.LineHeight)
	case "font-size":
		return length(Length{Value: computed.Font.Size, Unit: Px})
	case "translate":
		return appendLengths(dst, computed.Translate[:])
	case "scale":
		return numberPair(dst, computed.Scale)
	case "transform":
		for index := range computed.Transform {
			dst = append(dst, Value{Kind: ValueTransform, Transform: &computed.Transform[index]})
		}
		return dst
	case "transform-origin":
		return appendLengths(dst, computed.TransformOrigin[:])
	case "box-shadow":
		for index := range computed.Shadows {
			dst = append(dst, Value{Kind: ValueShadow, Shadow: &computed.Shadows[index]})
		}
		return dst
	case "text-shadow":
		dst = append(dst,
			Value{Kind: ValueLength, Length: Length{Value: computed.TextShadow.OffsetX, Unit: Px}},
			Value{Kind: ValueLength, Length: Length{Value: computed.TextShadow.OffsetY, Unit: Px}},
			Value{Kind: ValueLength, Length: Length{Value: computed.TextShadow.Blur, Unit: Px}},
			Value{Kind: ValueColor, Color: computed.TextShadow.Color})
		return dst
	case "background-size":
		return appendBackgroundLengths(dst, computed, true)
	case "background-position":
		return appendBackgroundLengths(dst, computed, false)
	case "object-position":
		return appendLengths(dst, computed.ObjectPosition[:])
	case "flex-grow":
		return number(computed.Flex.Grow)
	case "flex-shrink":
		return number(computed.Flex.Shrink)
	default:
		return dst
	}
}

func appendLengths(dst []Value, lengths []Length) []Value {
	for _, length := range lengths {
		dst = append(dst, Value{Kind: ValueLength, Length: length})
	}
	return dst
}

func numberPair(dst []Value, numbers [2]float32) []Value {
	for _, number := range numbers {
		dst = append(dst, Value{Kind: ValueNumber, Number: number})
	}
	return dst
}

func appendBackgroundLengths(dst []Value, computed *Computed, size bool) []Value {
	count := computed.Background.LayerCount
	if count <= 0 {
		count = len(computed.Background.Layers)
	}
	for index := 0; index < count && index < len(computed.Background.Layers); index++ {
		if index > 0 {
			dst = append(dst, Value{Kind: ValueKeyword, Text: ","})
		}
		layer := &computed.Background.Layers[index]
		values := layer.Position
		if size {
			values = layer.Size
		}
		dst = appendLengths(dst, values[:])
	}
	return dst
}

// PropertyValuesEqual reports whether two canonical value lists are identical.
func PropertyValuesEqual(a, b []Value) bool {
	if len(a) != len(b) {
		return false
	}
	for index := range a {
		if !propertyValueEqual(a[index], b[index]) {
			return false
		}
	}
	return true
}

func propertyValueEqual(a, b Value) bool {
	if a.Kind != b.Kind {
		return false
	}
	switch a.Kind {
	case ValueLength:
		return lengthEqual(a.Length, b.Length)
	case ValueColor:
		return a.Color == b.Color
	case ValueNumber, ValueAngle:
		return a.Number == b.Number
	case ValueKeyword, ValueString, ValueURL, ValueAttr:
		return a.Text == b.Text
	case ValueTime:
		return a.Number == b.Number && a.Text == b.Text
	case ValueTransform:
		return transformValueEqual(a.Transform, b.Transform)
	case ValueGradient:
		return a.Gradient == b.Gradient
	case ValueShadow:
		return boxShadowValueEqual(a.Shadow, b.Shadow)
	case ValueTiming:
		return a.Timing == b.Timing || a.Timing != nil && b.Timing != nil && *a.Timing == *b.Timing
	default:
		return true
	}
}

func lengthEqual(a, b Length) bool {
	if a.Value != b.Value || a.Unit != b.Unit || (a.Calc == nil) != (b.Calc == nil) {
		return false
	}
	if a.Calc == nil {
		return true
	}
	return a.Calc.Op == b.Calc.Op && a.Calc.Progress == b.Calc.Progress && lengthEqual(a.Calc.Left, b.Calc.Left) && lengthEqual(a.Calc.Right, b.Calc.Right) && lengthEqual(a.Calc.Third, b.Calc.Third)
}

// CloneValues copies values, reusing pointed-to storage in dst.
func CloneValues(dst, source []Value) []Value {
	dst = dst[:0]
	for _, value := range source {
		if len(dst) < cap(dst) {
			dst = dst[:len(dst)+1]
		} else {
			dst = append(dst, Value{})
		}
		cloneValue(&dst[len(dst)-1], value)
	}
	return dst
}

func cloneValue(dst *Value, source Value) {
	calc := dst.Length.Calc
	transform := dst.Transform
	timing := dst.Timing
	shadow := dst.Shadow
	*dst = source
	switch source.Kind {
	case ValueLength:
		dst.Length.Calc = calc
		cloneLength(&dst.Length, source.Length)
	case ValueTransform:
		if source.Transform != nil {
			if transform == nil {
				transform = new(TransformFunction)
			}
			dst.Transform = transform
			cloneTransform(transform, *source.Transform)
		}
	case ValueTiming:
		if source.Timing != nil {
			if timing == nil {
				timing = new(TimingFunction)
			}
			dst.Timing = timing
			*timing = *source.Timing
		}
	case ValueShadow:
		if source.Shadow != nil {
			if shadow == nil {
				shadow = new(BoxShadow)
			}
			dst.Shadow = shadow
			cloneBoxShadow(shadow, *source.Shadow)
		}
	}
}

func cloneLength(dst *Length, source Length) {
	calc := dst.Calc
	*dst = source
	if source.Calc == nil {
		return
	}
	if calc == nil {
		calc = new(Calc)
	}
	dst.Calc = calc
	cloneCalc(calc, source.Calc)
}

func cloneCalc(dst, source *Calc) {
	dst.Op = source.Op
	dst.Progress = source.Progress
	cloneLength(&dst.Left, source.Left)
	cloneLength(&dst.Right, source.Right)
	cloneLength(&dst.Third, source.Third)
}

func cloneBoxShadow(dst *BoxShadow, source BoxShadow) {
	cloneLength(&dst.OffsetX, source.OffsetX)
	cloneLength(&dst.OffsetY, source.OffsetY)
	cloneLength(&dst.Blur, source.Blur)
	cloneLength(&dst.Spread, source.Spread)
	dst.Color = source.Color
	dst.CurrentColor = source.CurrentColor
	dst.Inset = source.Inset
}

func cloneTransform(dst *TransformFunction, source TransformFunction) {
	mix := dst.Mix
	*dst = source
	if source.Mix == nil {
		return
	}
	if mix == nil || mix == source.Mix {
		mix = new(TransformMix)
	}
	dst.Mix = mix
	*dst.Mix = *source.Mix
}

func boxShadowValueEqual(a, b *BoxShadow) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil || a.Color != b.Color || a.CurrentColor != b.CurrentColor || a.Inset != b.Inset {
		return false
	}
	return lengthEqual(a.OffsetX, b.OffsetX) && lengthEqual(a.OffsetY, b.OffsetY) && lengthEqual(a.Blur, b.Blur) && lengthEqual(a.Spread, b.Spread)
}

func transformValueEqual(a, b *TransformFunction) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil || a.Kind != b.Kind || a.Progress != b.Progress || a.Numbers != b.Numbers {
		return false
	}
	for index := range a.Lengths {
		if !lengthEqual(a.Lengths[index], b.Lengths[index]) {
			return false
		}
	}
	if a.Kind != TransformMatrixMix {
		return true
	}
	return transformMixEqual(a.Mix, b.Mix)
}

func transformMixEqual(a, b *TransformMix) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil || !PropertyValuesEqual(a.From, b.From) || !PropertyValuesEqual(a.To, b.To) {
		return false
	}
	return transformValueEqual(a.SingleFrom, b.SingleFrom) && transformValueEqual(a.SingleTo, b.SingleTo)
}

func appendShadowValue(dst []Value, shadow BoxShadow) []Value {
	index := len(dst)
	if index < cap(dst) {
		dst = dst[:index+1]
		if dst[index].Shadow == nil {
			dst[index].Shadow = new(BoxShadow)
		}
		*dst[index].Shadow = shadow
		dst[index].Kind = ValueShadow
		return dst
	}
	copy := shadow
	return append(dst, Value{Kind: ValueShadow, Shadow: &copy})
}

// InterpolateProperty interpolates canonical values at progress. Scratch is
// reset once per node frame, not between properties.
func InterpolateProperty(property string, from, to []Value, progress float32, dst []Value, scratch ...*ValueScratch) ([]Value, bool) {
	var local ValueScratch
	storage := &local
	if len(scratch) != 0 && scratch[0] != nil {
		storage = scratch[0]
	}
	return interpolateProperty(property, from, to, progress, dst[:0], storage)
}

func interpolateProperty(property string, from, to []Value, progress float32, dst []Value, storage *ValueScratch) ([]Value, bool) {
	if property == "transform" {
		return interpolateTransformList(from, to, progress, dst, storage)
	}
	if commaLists(from) || commaLists(to) {
		return interpolateCommaLists(property, from, to, progress, dst, storage)
	}
	if property == "box-shadow" {
		return interpolateShadows(from, to, progress, dst, storage)
	}
	if len(from) != len(to) {
		return dst, false
	}
	for index := range from {
		value, ok := interpolateValue(from[index], to[index], progress, storage)
		if !ok {
			return dst, false
		}
		dst = append(dst, value)
	}
	return dst, true
}

func commaLists(values []Value) bool {
	for _, value := range values {
		if value.Kind == ValueKeyword && value.Text == "," {
			return true
		}
	}
	return false
}

func interpolateCommaLists(property string, from, to []Value, progress float32, dst []Value, storage *ValueScratch) ([]Value, bool) {
	fromParts := splitValueLists(from)
	toParts := splitValueLists(to)
	if len(fromParts) != len(toParts) {
		return dst, false
	}
	for index := range fromParts {
		if index > 0 {
			dst = append(dst, Value{Kind: ValueKeyword, Text: ","})
		}
		values, ok := interpolateProperty(property, fromParts[index], toParts[index], progress, dst, storage)
		if !ok {
			return dst, false
		}
		dst = values
	}
	return dst, true
}

func splitValueLists(values []Value) [][]Value {
	var parts [][]Value
	start := 0
	for index, value := range values {
		if value.Kind == ValueKeyword && value.Text == "," {
			parts = append(parts, values[start:index])
			start = index + 1
		}
	}
	return append(parts, values[start:])
}

func interpolateValue(from, to Value, progress float32, storage *ValueScratch) (Value, bool) {
	if from.Kind != to.Kind {
		return Value{}, false
	}
	switch from.Kind {
	case ValueColor:
		return Value{Kind: ValueColor, Color: interpolateColor(from.Color, to.Color, progress)}, true
	case ValueNumber, ValueAngle:
		return Value{Kind: from.Kind, Number: lerp(from.Number, to.Number, progress), Text: from.Text}, true
	case ValueLength:
		return interpolateLengthValue(from.Length, to.Length, progress, storage)
	case ValueTransform:
		return interpolateTransform(from.Transform, to.Transform, progress, storage)
	case ValueKeyword, ValueString, ValueURL, ValueAttr:
		if progress < discreteFlip {
			return from, true
		}
		return to, true
	default:
		return Value{}, false
	}
}

func interpolateLengthValue(from, to Length, progress float32, storage *ValueScratch) (Value, bool) {
	if !interpolableLength(from) || !interpolableLength(to) {
		return Value{}, false
	}
	if from.Unit == to.Unit && from.Calc == nil && to.Calc == nil {
		length := from
		length.Value = lerp(length.Value, to.Value, progress)
		return Value{Kind: ValueLength, Length: length}, true
	}
	calc := storage.newCalc()
	*calc = Calc{Op: CalcInterpolate, Left: from, Right: to, Progress: progress}
	return Value{Kind: ValueLength, Length: Length{Calc: calc}}, true
}

func interpolableLength(length Length) bool {
	if length.Calc != nil {
		return true
	}
	switch length.Unit {
	case Px, Percent, Em, Rem, Vw, Vh, Cqw, Cqh:
		return true
	default:
		return false
	}
}

func interpolateColor(a, b Color, progress float32) Color {
	alphaA := float32(a.A) / alphaMax
	alphaB := float32(b.A) / alphaMax
	alpha := lerp(alphaA, alphaB, progress)
	if alpha <= 0 {
		return Color{}
	}
	channel := func(x, y uint8) uint8 {
		a := float32(x) / alphaMax * alphaA
		b := float32(y) / alphaMax * alphaB
		return uint8(max(0, min(alphaMax, lerp(a, b, progress)/alpha*alphaMax+discreteFlip)))
	}
	return Color{R: channel(a.R, b.R), G: channel(a.G, b.G), B: channel(a.B, b.B), A: uint8(alpha*alphaMax + discreteFlip)}
}

func interpolateTransformList(from, to []Value, progress float32, dst []Value, storage *ValueScratch) ([]Value, bool) {
	if !transformValues(from) || !transformValues(to) {
		return dst, false
	}
	if transformPrefixMatch(from, to) {
		count := max(len(from), len(to))
		for index := 0; index < count; index++ {
			left, right := transformAt(from, index), transformAt(to, index)
			if left == nil {
				identity := identityTransform(right)
				left = &identity
			}
			if right == nil {
				identity := identityTransform(left)
				right = &identity
			}
			value, ok := interpolateTransform(left, right, progress, storage)
			if !ok {
				return dst, false
			}
			dst = append(dst, value)
		}
		return dst, true
	}
	value := matrixMixValue(from, to, nil, nil, progress, storage)
	return append(dst, value), true
}

func transformValues(values []Value) bool {
	for _, value := range values {
		if value.Kind != ValueTransform || value.Transform == nil {
			return false
		}
	}
	return true
}

func transformAt(values []Value, index int) *TransformFunction {
	if index >= len(values) {
		return nil
	}
	return values[index].Transform
}

func transformPrefixMatch(from, to []Value) bool {
	count := min(len(from), len(to))
	for index := 0; index < count; index++ {
		if !compatibleTransforms(from[index].Transform.Kind, to[index].Transform.Kind) {
			return false
		}
	}
	return true
}

func compatibleTransforms(from, to TransformKind) bool {
	if from == to {
		return true
	}
	return transformGroup(from) == transformGroup(to) && transformGroup(from) != transformGroupOther
}

type transformGroupID uint8

const (
	transformGroupOther transformGroupID = iota
	transformGroupTranslate
	transformGroupScale
	transformGroupSkew
)

func transformGroup(kind TransformKind) transformGroupID {
	switch kind {
	case TransformTranslate, TransformTranslateX, TransformTranslateY:
		return transformGroupTranslate
	case TransformScale, TransformScaleX, TransformScaleY:
		return transformGroupScale
	case TransformSkew, TransformSkewX, TransformSkewY:
		return transformGroupSkew
	default:
		return transformGroupOther
	}
}

func identityTransform(function *TransformFunction) TransformFunction {
	identity := TransformFunction{Kind: function.Kind}
	switch function.Kind {
	case TransformScale:
		identity.Numbers[0], identity.Numbers[1] = 1, 1
	case TransformScaleX, TransformScaleY:
		identity.Numbers[0] = 1
	case TransformMatrix:
		identity.Numbers[0], identity.Numbers[identityMatrixD] = 1, 1
	}
	return identity
}

func matrixMixValue(from, to []Value, singleFrom, singleTo *TransformFunction, progress float32, storage *ValueScratch) Value {
	mix := storage.newTransformMix()
	*mix = TransformMix{From: from, To: to, SingleFrom: singleFrom, SingleTo: singleTo}
	transform := storage.newTransform()
	*transform = TransformFunction{Kind: TransformMatrixMix, Mix: mix, Progress: progress}
	return Value{Kind: ValueTransform, Transform: transform}
}

func interpolateTransform(from, to *TransformFunction, progress float32, storage *ValueScratch) (Value, bool) {
	if from == nil || to == nil {
		return Value{}, false
	}
	if from.Kind == TransformMatrix || from.Kind == TransformMatrixMix || to.Kind == TransformMatrix || to.Kind == TransformMatrixMix {
		if from.Kind != to.Kind {
			return Value{}, false
		}
		return matrixMixValue(nil, nil, from, to, progress, storage), true
	}
	left, right := *from, *to
	if from.Kind != to.Kind {
		var ok bool
		left, right, ok = canonicalTransformPair(*from, *to)
		if !ok {
			return Value{}, false
		}
	}
	out := storage.newTransform()
	*out = left
	for index := range out.Lengths {
		value, ok := interpolateLengthValue(left.Lengths[index], right.Lengths[index], progress, storage)
		if !ok {
			return Value{}, false
		}
		out.Lengths[index] = value.Length
	}
	for index := range out.Numbers {
		out.Numbers[index] = lerp(left.Numbers[index], right.Numbers[index], progress)
	}
	return Value{Kind: ValueTransform, Transform: out}, true
}

func canonicalTransformPair(from, to TransformFunction) (TransformFunction, TransformFunction, bool) {
	switch transformGroup(from.Kind) {
	case transformGroupTranslate:
		return canonicalTranslate(from), canonicalTranslate(to), true
	case transformGroupScale:
		return canonicalScale(from), canonicalScale(to), true
	case transformGroupSkew:
		return canonicalSkew(from), canonicalSkew(to), true
	default:
		return TransformFunction{}, TransformFunction{}, false
	}
}

func canonicalTranslate(function TransformFunction) TransformFunction {
	out := TransformFunction{Kind: TransformTranslate}
	switch function.Kind {
	case TransformTranslate:
		out.Lengths = function.Lengths
	case TransformTranslateX:
		out.Lengths[0] = function.Lengths[0]
	case TransformTranslateY:
		out.Lengths[1] = function.Lengths[0]
	}
	return out
}

func canonicalScale(function TransformFunction) TransformFunction {
	out := TransformFunction{Kind: TransformScale}
	out.Numbers[0], out.Numbers[1] = 1, 1
	switch function.Kind {
	case TransformScale:
		out.Numbers[0], out.Numbers[1] = function.Numbers[0], function.Numbers[1]
	case TransformScaleX:
		out.Numbers[0] = function.Numbers[0]
	case TransformScaleY:
		out.Numbers[1] = function.Numbers[0]
	}
	return out
}

func canonicalSkew(function TransformFunction) TransformFunction {
	out := TransformFunction{Kind: TransformSkew}
	switch function.Kind {
	case TransformSkew:
		out.Numbers[0], out.Numbers[1] = function.Numbers[0], function.Numbers[1]
	case TransformSkewX:
		out.Numbers[0] = function.Numbers[0]
	case TransformSkewY:
		out.Numbers[1] = function.Numbers[0]
	}
	return out
}

func interpolateShadows(from, to []Value, progress float32, dst []Value, storage *ValueScratch) ([]Value, bool) {
	count := max(len(from), len(to))
	for index := 0; index < count; index++ {
		left := zeroShadow()
		right := zeroShadow()
		if index < len(from) && from[index].Shadow != nil {
			left = *from[index].Shadow
		}
		if index < len(to) && to[index].Shadow != nil {
			right = *to[index].Shadow
		}
		if left.Inset != right.Inset {
			return dst, false
		}
		shadow := left
		var ok bool
		if shadow.OffsetX, ok = interpolateLength(left.OffsetX, right.OffsetX, progress, storage); !ok {
			return dst, false
		}
		if shadow.OffsetY, ok = interpolateLength(left.OffsetY, right.OffsetY, progress, storage); !ok {
			return dst, false
		}
		if shadow.Blur, ok = interpolateLength(left.Blur, right.Blur, progress, storage); !ok {
			return dst, false
		}
		if shadow.Spread, ok = interpolateLength(left.Spread, right.Spread, progress, storage); !ok {
			return dst, false
		}
		shadow.Color = interpolateColor(left.Color, right.Color, progress)
		shadow.CurrentColor = false
		dst = appendShadowValue(dst, shadow)
	}
	return dst, true
}

func zeroShadow() BoxShadow {
	return BoxShadow{Color: Color{}}
}

func interpolateLength(a, b Length, progress float32, storage *ValueScratch) (Length, bool) {
	value, ok := interpolateLengthValue(a, b, progress, storage)
	return value.Length, ok
}

func lerp(a, b, progress float32) float32 {
	return a + (b-a)*progress
}

// ApplyPropertyValue applies an interpolated value through the normal declaration applier.
func (s *Sheet) ApplyPropertyValue(property string, values []Value, node NodeInfo, vars *Vars, out *Computed) {
	if vars == nil {
		vars = &Vars{}
	}
	context := evalContext{sheet: s, vars: vars, node: node, computed: out, fontSize: out.Font.Size}
	decl := compiledDecl{name: canonicalProperty(property)}
	applyProperty(&decl, values, &context)
}

// PropertyChangesLayout reports whether property can change box geometry.
func PropertyChangesLayout(property string) bool {
	switch canonicalProperty(property) {
	case "width", "height", "min-width", "min-height", "max-width", "max-height",
		"margin", "margin-top", "margin-right", "margin-bottom", "margin-left",
		"padding", "padding-top", "padding-right", "padding-bottom", "padding-left",
		"border-width", "border-top-width", "border-right-width", "border-bottom-width", "border-left-width",
		"inset", "top", "right", "bottom", "left", "line-height", "font-size", "flex-grow", "flex-shrink",
		"outline-width", "outline-offset", "contain":
		return true
	default:
		return false
	}
}

// AllAnimatableProperties appends the properties the motion engine can interpolate.
func AllAnimatableProperties(dst []string) []string {
	properties := [...]string{
		"color", "background-color", "border-color", "border-top-color", "border-right-color", "border-bottom-color", "border-left-color",
		"caret-color", "accent-color", "opacity", "width", "height", "min-width", "min-height", "max-width", "max-height",
		"margin", "margin-top", "margin-right", "margin-bottom", "margin-left", "padding", "padding-top", "padding-right", "padding-bottom", "padding-left",
		"border-width", "border-top-width", "border-right-width", "border-bottom-width", "border-left-width", "border-radius",
		"outline-color", "outline-width", "outline-offset",
		"inset", "top", "right", "bottom", "left", "line-height", "font-size", "translate", "scale", "transform", "transform-origin",
		"box-shadow", "text-shadow", "background-size", "background-position", "object-position", "flex-grow", "flex-shrink",
	}
	return append(dst, properties[:]...)
}

// KeyframeProperties resolves one animation's properties and fills missing endpoints from base.
func (s *Sheet) KeyframeProperties(name string, node NodeInfo, base *Computed, vars *Vars, dst []AnimationProperty) []AnimationProperty {
	dst = dst[:0]
	compiled := s.keyframes[name]
	if len(compiled.frames) == 0 {
		return dst
	}
	if vars == nil {
		vars = &Vars{}
	}
	context := evalContext{sheet: s, vars: vars, node: node, computed: base, fontSize: base.Font.Size}
	var normalized Computed
	var canonical []Value
	for _, frame := range compiled.frames {
		for index := frame.declFrom; index < frame.declTo; index++ {
			decl := &s.decls[index]
			property := canonicalProperty(decl.name)
			values := context.vars.scratch[:0]
			if !context.eval(decl.expr, &values) {
				continue
			}
			context.vars.scratch = values
			CloneComputed(&normalized, base)
			s.ApplyPropertyValue(decl.name, values, node, vars, &normalized)
			canonical = AppendPropertyValues(property, &normalized, canonical[:0])
			values = canonical
			propertyIndex := animationPropertyIndex(dst, property)
			if propertyIndex < 0 {
				dst = append(dst, AnimationProperty{Name: property})
				propertyIndex = len(dst) - 1
			}
			frames := &dst[propertyIndex].Frames
			frameIndex := valueFrameIndex(*frames, frame.offset)
			if frameIndex < 0 {
				*frames = append(*frames, ValueFrame{Offset: frame.offset})
				frameIndex = len(*frames) - 1
			}
			(*frames)[frameIndex].Values = CloneValues((*frames)[frameIndex].Values, values)
			if len(*frames) > maxAnimationFrames {
				*frames = (*frames)[:maxAnimationFrames]
			}
		}
	}
	for propertyIndex := range dst {
		property := &dst[propertyIndex]
		baseValues := AppendPropertyValues(property.Name, base, nil)
		ensureValueFrame(&property.Frames, 0, baseValues)
		ensureValueFrame(&property.Frames, 1, baseValues)
		sortValueFrames(property.Frames)
	}
	return dst
}

func animationPropertyIndex(properties []AnimationProperty, name string) int {
	for index := range properties {
		if properties[index].Name == name {
			return index
		}
	}
	return -1
}

func valueFrameIndex(frames []ValueFrame, offset float32) int {
	for index := range frames {
		if frames[index].Offset == offset {
			return index
		}
	}
	return -1
}

func ensureValueFrame(frames *[]ValueFrame, offset float32, values []Value) {
	if valueFrameIndex(*frames, offset) >= 0 {
		return
	}
	*frames = append(*frames, ValueFrame{Offset: offset, Values: CloneValues(nil, values)})
}

func sortValueFrames(frames []ValueFrame) {
	slices.SortStableFunc(frames, func(a, b ValueFrame) int { return cmp.Compare(a.Offset, b.Offset) })
}

// CloneComputed copies computed style into reusable independent slice storage.
func CloneComputed(dst, source *Computed) {
	columns := dst.Grid.Columns[:0]
	rows := dst.Grid.Rows[:0]
	areas := dst.Grid.Areas[:0]
	area := dst.Grid.Area[:0]
	row := dst.Grid.Row[:0]
	column := dst.Grid.Column[:0]
	transforms := dst.Transform[:0]
	shadows := dst.Shadows[:0]
	content := dst.Content[:0]
	layers := dst.Background.Layers[:0]
	*dst = *source
	dst.Grid.Columns = append(columns, source.Grid.Columns...)
	dst.Grid.Rows = append(rows, source.Grid.Rows...)
	dst.Grid.Areas = append(areas, source.Grid.Areas...)
	dst.Grid.Area = append(area, source.Grid.Area...)
	dst.Grid.Row = append(row, source.Grid.Row...)
	dst.Grid.Column = append(column, source.Grid.Column...)
	dst.Transform = append(transforms, source.Transform...)
	dst.Shadows = append(shadows, source.Shadows...)
	dst.Content = append(content, source.Content...)
	dst.Background.Layers = append(layers, source.Background.Layers...)
}
