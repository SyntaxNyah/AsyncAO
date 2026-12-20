package style

import (
	"cmp"
	"slices"
)

const (
	discreteFlip       = 0.5
	maxAnimationFrames = 64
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
			dst = append(dst, Value{Kind: ValueTransform, Transform: computed.Transform[index]})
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
		return a.Transform == b.Transform
	case ValueGradient:
		return a.Gradient == b.Gradient
	case ValueShadow:
		return a.Shadow == b.Shadow || a.Shadow != nil && b.Shadow != nil && *a.Shadow == *b.Shadow
	case ValueTiming:
		return a.Timing == b.Timing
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
	return a.Calc.Op == b.Calc.Op && lengthEqual(a.Calc.Left, b.Calc.Left) && lengthEqual(a.Calc.Right, b.Calc.Right) && lengthEqual(a.Calc.Third, b.Calc.Third)
}

// CloneValues copies values, reusing shadow storage in dst.
func CloneValues(dst, source []Value) []Value {
	dst = dst[:0]
	for _, value := range source {
		if value.Kind == ValueShadow && value.Shadow != nil {
			dst = appendShadowValue(dst, *value.Shadow)
			continue
		}
		dst = append(dst, value)
	}
	return dst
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

// InterpolateProperty interpolates canonical values at progress.
func InterpolateProperty(property string, from, to []Value, progress float32, dst []Value) ([]Value, bool) {
	return interpolateProperty(property, from, to, progress, dst[:0])
}

func interpolateProperty(property string, from, to []Value, progress float32, dst []Value) ([]Value, bool) {
	if commaLists(from) || commaLists(to) {
		return interpolateCommaLists(property, from, to, progress, dst)
	}
	if property == "box-shadow" {
		return interpolateShadows(from, to, progress, dst)
	}
	if len(from) != len(to) {
		return dst, false
	}
	for index := range from {
		value, ok := interpolateValue(from[index], to[index], progress)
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

func interpolateCommaLists(property string, from, to []Value, progress float32, dst []Value) ([]Value, bool) {
	fromParts := splitValueLists(from)
	toParts := splitValueLists(to)
	if len(fromParts) != len(toParts) {
		return dst, false
	}
	for index := range fromParts {
		if index > 0 {
			dst = append(dst, Value{Kind: ValueKeyword, Text: ","})
		}
		values, ok := interpolateProperty(property, fromParts[index], toParts[index], progress, dst)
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

func interpolateValue(from, to Value, progress float32) (Value, bool) {
	if from.Kind != to.Kind {
		return Value{}, false
	}
	switch from.Kind {
	case ValueColor:
		return Value{Kind: ValueColor, Color: interpolateColor(from.Color, to.Color, progress)}, true
	case ValueNumber, ValueAngle:
		return Value{Kind: from.Kind, Number: lerp(from.Number, to.Number, progress), Text: from.Text}, true
	case ValueLength:
		if from.Length.Unit != to.Length.Unit || from.Length.Calc != nil || to.Length.Calc != nil {
			return Value{}, false
		}
		length := from.Length
		length.Value = lerp(length.Value, to.Length.Value, progress)
		return Value{Kind: ValueLength, Length: length}, true
	case ValueTransform:
		return interpolateTransform(from.Transform, to.Transform, progress)
	case ValueKeyword, ValueString, ValueURL, ValueAttr:
		if progress < discreteFlip {
			return from, true
		}
		return to, true
	default:
		return Value{}, false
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

func interpolateTransform(from, to TransformFunction, progress float32) (Value, bool) {
	if from.Kind != to.Kind {
		return Value{}, false
	}
	out := from
	for index := range out.Lengths {
		value, ok := interpolateValue(Value{Kind: ValueLength, Length: from.Lengths[index]}, Value{Kind: ValueLength, Length: to.Lengths[index]}, progress)
		if !ok {
			return Value{}, false
		}
		out.Lengths[index] = value.Length
	}
	for index := range out.Numbers {
		out.Numbers[index] = lerp(from.Numbers[index], to.Numbers[index], progress)
	}
	return Value{Kind: ValueTransform, Transform: out}, true
}

func interpolateShadows(from, to []Value, progress float32, dst []Value) ([]Value, bool) {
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
		if shadow.OffsetX, ok = interpolateLength(left.OffsetX, right.OffsetX, progress); !ok {
			return dst, false
		}
		if shadow.OffsetY, ok = interpolateLength(left.OffsetY, right.OffsetY, progress); !ok {
			return dst, false
		}
		if shadow.Blur, ok = interpolateLength(left.Blur, right.Blur, progress); !ok {
			return dst, false
		}
		if shadow.Spread, ok = interpolateLength(left.Spread, right.Spread, progress); !ok {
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

func interpolateLength(a, b Length, progress float32) (Length, bool) {
	value, ok := interpolateValue(Value{Kind: ValueLength, Length: a}, Value{Kind: ValueLength, Length: b}, progress)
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
		"inset", "top", "right", "bottom", "left", "line-height", "font-size", "flex-grow", "flex-shrink":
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
