package style

import "strings"

const (
	topSide = iota
	rightSide
	bottomSide
	leftSide
)

const (
	oneValue    = 1
	twoValues   = 2
	threeValues = 3
	fourValues  = 4
	noSide      = -1
)

func (s *Sheet) applyDecl(decl *compiledDecl, context *evalContext) {
	if decl.static != nil {
		applyProperty(decl, decl.static, context)
		return
	}
	values := context.vars.scratch[:0]
	ok := context.eval(decl.expr, &values)
	context.vars.scratch = values
	if !ok {
		context.vars.scratch = context.vars.scratch[:0]
		return
	}
	applyProperty(decl, values, context)
	context.vars.scratch = context.vars.scratch[:0]
}

func applyProperty(decl *compiledDecl, values []Value, context *evalContext) {
	out := context.computed
	name := decl.name
	switch name {
	case "width":
		out.Width = lengthValue(values, context)
	case "height":
		out.Height = lengthValue(values, context)
	case "min-width":
		out.MinW = lengthValue(values, context)
	case "min-height":
		out.MinH = lengthValue(values, context)
	case "max-width":
		out.MaxW = lengthValue(values, context)
	case "max-height":
		out.MaxH = lengthValue(values, context)
	case "margin":
		if sides, ok := lengthSides(values, context); ok {
			out.Margin = sides
		}
	case "padding":
		if sides, ok := lengthSides(values, context); ok {
			out.Padding = sides
		}
	case "margin-top":
		out.Margin[topSide] = lengthValue(values, context)
	case "margin-right":
		out.Margin[rightSide] = lengthValue(values, context)
	case "margin-bottom":
		out.Margin[bottomSide] = lengthValue(values, context)
	case "margin-left":
		out.Margin[leftSide] = lengthValue(values, context)
	case "padding-top":
		out.Padding[topSide] = lengthValue(values, context)
	case "padding-right":
		out.Padding[rightSide] = lengthValue(values, context)
	case "padding-bottom":
		out.Padding[bottomSide] = lengthValue(values, context)
	case "padding-left":
		out.Padding[leftSide] = lengthValue(values, context)
	case "border", "border-top", "border-right", "border-bottom", "border-left":
		applyBorder(decl.name, values, context)
	case "border-width":
		if sides, ok := lengthSides(values, context); ok {
			out.Border = sides
		}
	case "border-top-width":
		out.Border[topSide] = lengthValue(values, context)
	case "border-right-width":
		out.Border[rightSide] = lengthValue(values, context)
	case "border-bottom-width":
		out.Border[bottomSide] = lengthValue(values, context)
	case "border-left-width":
		out.Border[leftSide] = lengthValue(values, context)
	case "border-color":
		if colors, ok := colorSides(values, out); ok {
			setBorderColors(out, colors)
		}
	case "border-top-color":
		out.BorderColors[topSide] = colorValue(values, out)
	case "border-right-color":
		out.BorderColors[rightSide] = colorValue(values, out)
	case "border-bottom-color":
		out.BorderColors[bottomSide] = colorValue(values, out)
	case "border-left-color":
		out.BorderColors[leftSide] = colorValue(values, out)
	case "border-style":
		if styles, ok := borderStyleSides(values); ok {
			out.BorderStyles = styles
		}
	case "border-top-style":
		out.BorderStyles[topSide] = borderStyle(values)
	case "border-right-style":
		out.BorderStyles[rightSide] = borderStyle(values)
	case "border-bottom-style":
		out.BorderStyles[bottomSide] = borderStyle(values)
	case "border-left-style":
		out.BorderStyles[leftSide] = borderStyle(values)
	case "border-radius", "border-top-left-radius", "border-top-right-radius", "border-bottom-left-radius", "border-bottom-right-radius":
		out.Radius = lengthValue(values, context).Value
	case "box-shadow":
		applyBoxShadow(values, context, out)
	case "outline", "outline-width", "outline-style", "outline-color", "outline-offset":
		applyOutline(decl.name, values, context)
	case "aspect-ratio":
		if ratio, ok := aspectRatio(values); ok {
			out.AspectRatio = ratio
		}
	case "display":
		out.Display = displayValue(values)
		out.displaySet = true
	case "content":
		applyContent(values, out)
	case "position":
		if keyword(values, "absolute") {
			out.Position = PositionAbsolute
		} else if keyword(values, "sticky") {
			out.Position = PositionSticky
		} else if keyword(values, "static") {
			out.Position = PositionStatic
		}
	case "inset":
		if sides, ok := lengthSides(values, context); ok {
			out.Inset = sides
		}
	case "top":
		out.Inset[topSide] = lengthValue(values, context)
	case "right":
		out.Inset[rightSide] = lengthValue(values, context)
	case "bottom":
		out.Inset[bottomSide] = lengthValue(values, context)
	case "left":
		out.Inset[leftSide] = lengthValue(values, context)
	case "z-index":
		if number, ok := numberValue(values); ok {
			out.ZIndex = int32(number)
		}
	case "overflow", "overflow-x", "overflow-y":
		out.Overflow = overflowValue(values)
	case "scrollbar-width":
		if validScrollbarDeclaration(name, values) {
			out.ScrollbarWidth = scrollbarWidthValue(values)
		}
	case "scrollbar-color":
		if validScrollbarDeclaration(name, values) {
			applyScrollbarColor(values, out)
		}
	case "scrollbar-gutter":
		if validScrollbarDeclaration(name, values) {
			if keyword(values, "stable") {
				out.ScrollbarGutter = ScrollbarGutterStable
			} else {
				out.ScrollbarGutter = ScrollbarGutterAuto
			}
		}
	case "scroll-behavior":
		if validScrollbarDeclaration(name, values) {
			if keyword(values, "smooth") {
				out.ScrollBehavior = ScrollBehaviorSmooth
			} else {
				out.ScrollBehavior = ScrollBehaviorAuto
			}
		}
	case "contain":
		out.Contain = containValue(values)
	case "opacity":
		if number, ok := numberValue(values); ok {
			out.Opacity = max(0, min(fullOpacity, number))
		}
	case "color":
		out.Color = colorValue(values, out)
	case "caret-color":
		out.CaretColor = colorValue(values, out)
	case "accent-color":
		out.AccentColor = colorValue(values, out)
	case "background", "background-color", "background-image", "background-repeat", "background-size", "background-position":
		applyBackgroundDeclaration(name, values, context, out)
	case "border-image", "border-image-source":
		out.BorderImage.Source = urlValue(values)
		if name == "border-image" {
			applyBorderImage(values, out)
		}
	case "border-image-slice":
		applyInsets(values, &out.BorderImage.Slice)
	case "border-image-width":
		if sides, ok := lengthSides(values, context); ok {
			out.BorderImage.Width = sides
		}
	case "border-image-outset":
		if sides, ok := lengthSides(values, context); ok {
			out.BorderImage.Outset = sides
		}
	case "border-image-repeat":
		out.BorderImage.Repeat = nineSliceRepeat(values)
	case "font", "font-family", "font-size", "font-weight", "font-style", "font-stretch", "font-variant":
		applyFont(decl, values, context)
	case "line-height":
		applyLineHeight(values, context)
	case "text-align":
		out.TextAlign = textAlign(values)
	case "text-overflow":
		if keyword(values, "ellipsis") {
			out.TextOverflow = TextOverflowEllipsis
		} else {
			out.TextOverflow = TextOverflowClip
		}
	case "white-space":
		if keyword(values, "nowrap") {
			out.WhiteSpace = WhiteSpaceNowrap
		} else {
			out.WhiteSpace = WhiteSpaceNormal
		}
	case "text-shadow":
		applyTextShadow(values, context, out)
	case "object-fit":
		out.ObjectFit = objectFit(values)
	case "object-position":
		applyLengthPair(values, context, &out.ObjectPosition)
	case "image-rendering":
		if keyword(values, "pixelated") {
			out.ImageRendering = ImageRenderingPixelated
		} else {
			out.ImageRendering = ImageRenderingAuto
		}
	case "translate":
		applyLengthPair(values, context, &out.Translate)
	case "scale":
		applyScale(values, out)
	case "transform":
		out.Transform = appendTransforms(out.Transform[:0], values)
	case "transform-origin":
		applyTransformOrigin(values, context, out)
	case "transition", "transition-property", "transition-duration", "transition-timing-function", "transition-delay",
		"animation", "animation-name", "animation-duration", "animation-timing-function", "animation-delay",
		"animation-iteration-count", "animation-direction", "animation-fill-mode", "animation-play-state":
		applyMotionProperty(name, values, context)
	case "flex-direction":
		out.Flex.Direction = flexDirection(values)
	case "flex-wrap":
		out.Flex.Wrap = flexWrap(values)
	case "flex-grow":
		out.Flex.Grow = numberOr(values, out.Flex.Grow)
	case "flex-shrink":
		out.Flex.Shrink = numberOr(values, out.Flex.Shrink)
	case "flex-basis":
		out.Flex.Basis = lengthValue(values, context)
	case "justify-content":
		out.Flex.Justify = justifyContent(values)
	case "align-items":
		out.Flex.Align = alignItems(values)
	case "align-self":
		out.Flex.AlignSelf = alignSelf(values)
	case "gap":
		applyLengthPair(values, context, &out.Flex.Gap)
		out.Grid.Gap = out.Flex.Gap
	case "flex":
		applyFlex(values, context, out)
	case "grid-template-columns":
		out.Grid.Columns = appendTracks(out.Grid.Columns[:0], values, context)
	case "grid-template-rows":
		out.Grid.Rows = appendTracks(out.Grid.Rows[:0], values, context)
	case "grid-auto-rows":
		out.Grid.AutoRows = lengthValue(values, context)
	case "grid-auto-columns":
		out.Grid.AutoColumns = lengthValue(values, context)
	case "grid-area":
		out.Grid.Area = appendValues(out.Grid.Area[:0], values)
	case "grid-row":
		out.Grid.Row = appendValues(out.Grid.Row[:0], values)
	case "grid-column":
		out.Grid.Column = appendValues(out.Grid.Column[:0], values)
	case "grid-template-areas":
		out.Grid.Areas = appendValues(out.Grid.Areas[:0], values)
	}
}

func lengthValue(values []Value, context *evalContext) Length {
	if len(values) != 1 {
		return Length{Unit: Auto}
	}
	length, _ := valueLength(values[0], context.node, context.fontSize)
	return length
}

func lengthSides(values []Value, context *evalContext) ([boxSides]Length, bool) {
	var sides [boxSides]Length
	if len(values) == 0 || len(values) > fourValues {
		return sides, false
	}
	for side := 0; side < boxSides; side++ {
		value, ok := valueLength(values[shorthandIndex(len(values), side)], context.node, context.fontSize)
		if !ok {
			return sides, false
		}
		sides[side] = value
	}
	return sides, true
}

func shorthandIndex(count, side int) int {
	switch count {
	case oneValue:
		return 0
	case twoValues:
		if side == topSide || side == bottomSide {
			return 0
		}
		return 1
	case threeValues:
		switch side {
		case topSide:
			return 0
		case rightSide, leftSide:
			return 1
		default:
			return bottomSide
		}
	default:
		return side
	}
}

func colorSides(values []Value, out *Computed) ([boxSides]Color, bool) {
	var colors [boxSides]Color
	if len(values) == 0 || len(values) > fourValues {
		return colors, false
	}
	for side := 0; side < boxSides; side++ {
		color, ok := valueColor(values[shorthandIndex(len(values), side)], out)
		if !ok {
			return colors, false
		}
		colors[side] = color
	}
	return colors, true
}

func setBorderColors(out *Computed, colors [boxSides]Color) {
	out.BorderColors = colors
	out.BorderColor = colors[topSide]
}

func borderStyleSides(values []Value) ([boxSides]BorderStyle, bool) {
	var styles [boxSides]BorderStyle
	if len(values) == 0 || len(values) > fourValues {
		return styles, false
	}
	for side := 0; side < boxSides; side++ {
		styles[side] = borderStyle(values[shorthandIndex(len(values), side):])
	}
	return styles, true
}

func borderStyle(values []Value) BorderStyle {
	if len(values) == 0 {
		return BorderNone
	}
	switch {
	case keyword(values[:1], "solid"):
		return BorderSolid
	case keyword(values[:1], "dashed"):
		return BorderDashed
	case keyword(values[:1], "dotted"):
		return BorderDotted
	case keyword(values[:1], "double"):
		return BorderDouble
	default:
		return BorderNone
	}
}

func applyBorder(name string, values []Value, context *evalContext) {
	out := context.computed
	side := noSide
	switch name {
	case "border-top":
		side = topSide
	case "border-right":
		side = rightSide
	case "border-bottom":
		side = bottomSide
	case "border-left":
		side = leftSide
	}
	current := topSide
	if side != noSide {
		current = side
	}
	width := out.Border[current]
	color := out.BorderColors[current]
	style := BorderNone
	for index, value := range values {
		if length, ok := valueLength(value, context.node, context.fontSize); ok {
			width = length
			continue
		}
		if parsed, ok := valueColor(value, out); ok {
			color = parsed
			continue
		}
		style = borderStyle(values[index : index+1])
	}
	setBorderSide(out, side, width, color, style)
}

func setBorderSide(out *Computed, side int, width Length, color Color, style BorderStyle) {
	if side >= 0 {
		out.Border[side] = width
		out.BorderColors[side] = color
		out.BorderStyles[side] = style
		if side == topSide {
			out.BorderColor = color
		}
		return
	}
	for index := 0; index < boxSides; index++ {
		out.Border[index] = width
		out.BorderColors[index] = color
		out.BorderStyles[index] = style
	}
	out.BorderColor = color
}

func valueColor(value Value, out *Computed) (Color, bool) {
	if value.Kind == ValueColor {
		return value.Color, true
	}
	if value.Kind == ValueKeyword && strings.EqualFold(value.Text, "currentcolor") {
		return out.Color, true
	}
	return Color{}, false
}

func colorValue(values []Value, out *Computed) Color {
	if len(values) != 1 {
		return out.Color
	}
	color, ok := valueColor(values[0], out)
	if !ok {
		return out.Color
	}
	return color
}

func numberValue(values []Value) (float32, bool) {
	if len(values) != 1 || values[0].Kind != ValueNumber {
		return 0, false
	}
	return values[0].Number, true
}

func numberOr(values []Value, fallback float32) float32 {
	if number, ok := numberValue(values); ok {
		return number
	}
	return fallback
}

func keyword(values []Value, want string) bool {
	return len(values) == 1 && values[0].Kind == ValueKeyword && strings.EqualFold(values[0].Text, want)
}

func hasKeyword(values []Value, want string) bool {
	for _, value := range values {
		if value.Kind == ValueKeyword && strings.EqualFold(value.Text, want) {
			return true
		}
	}
	return false
}

func displayValue(values []Value) Display {
	switch {
	case keyword(values, "none"):
		return DisplayNone
	case keyword(values, "flex"):
		return DisplayFlex
	case keyword(values, "grid"):
		return DisplayGrid
	case keyword(values, "inline"):
		return DisplayInline
	default:
		return DisplayBlock
	}
}

func overflowValue(values []Value) Overflow {
	switch {
	case keyword(values, "hidden"):
		return OverflowHidden
	case keyword(values, "scroll"):
		return OverflowScroll
	case keyword(values, "auto"):
		return OverflowAuto
	case keyword(values, "clip"):
		return OverflowClip
	default:
		return OverflowVisible
	}
}

func scrollbarWidthValue(values []Value) ScrollbarWidth {
	switch {
	case keyword(values, "thin"):
		return ScrollbarWidthThin
	case keyword(values, "none"):
		return ScrollbarWidthNone
	default:
		return ScrollbarWidthAuto
	}
}

func applyScrollbarColor(values []Value, out *Computed) {
	if len(values) == 1 && keyword(values, "auto") {
		out.ScrollbarColor = ScrollbarColors{}
		return
	}
	if len(values) < 1 || len(values) > twoValues {
		return
	}
	thumb, ok := valueColor(values[0], out)
	if !ok {
		return
	}
	track := thumb
	if len(values) == twoValues {
		track, ok = valueColor(values[1], out)
		if !ok {
			return
		}
	}
	out.ScrollbarColor = ScrollbarColors{Thumb: thumb, Track: track, ThumbSet: true, TrackSet: true}
}

func containValue(values []Value) Contain {
	if hasKeyword(values, "none") {
		return 0
	}
	var out Contain
	for _, value := range values {
		if value.Kind != ValueKeyword {
			continue
		}
		switch {
		case strings.EqualFold(value.Text, "layout"):
			out |= ContainLayout
		case strings.EqualFold(value.Text, "paint"):
			out |= ContainPaint
		case strings.EqualFold(value.Text, "size"):
			out |= ContainSize
		case strings.EqualFold(value.Text, "inline-size"):
			out |= ContainInlineSize
		case strings.EqualFold(value.Text, "style"):
			out |= ContainStyle
		case strings.EqualFold(value.Text, "content"):
			out |= ContainContent
		case strings.EqualFold(value.Text, "strict"):
			out |= ContainStrict
		}
	}
	return out
}

func urlValue(values []Value) string {
	for _, value := range values {
		if value.Kind == ValueURL || value.Kind == ValueString {
			return value.Text
		}
	}
	return ""
}

func backgroundRepeat(values []Value) BackgroundRepeat {
	switch {
	case hasKeyword(values, "repeat-x"):
		return BackgroundRepeatX
	case hasKeyword(values, "repeat-y"):
		return BackgroundRepeatY
	case hasKeyword(values, "no-repeat"):
		return BackgroundRepeatNone
	default:
		return BackgroundRepeatBoth
	}
}

func nineSliceRepeat(values []Value) NineSliceRepeat {
	switch {
	case hasKeyword(values, "round"):
		return NineSliceRound
	case hasKeyword(values, "repeat"):
		return NineSliceRepeatTile
	default:
		return NineSliceStretch
	}
}

func applyLengthPair(values []Value, context *evalContext, dst *[2]Length) {
	if len(values) == 0 || len(values) > twoValues {
		return
	}
	first, ok := valueLength(values[0], context.node, context.fontSize)
	if !ok {
		return
	}
	second := first
	if len(values) == twoValues {
		second, ok = valueLength(values[1], context.node, context.fontSize)
		if !ok {
			return
		}
	}
	dst[0], dst[1] = first, second
}

func applyInsets(values []Value, dst *Insets) {
	var numbers [fourValues]float32
	count := 0
	for _, value := range values {
		if value.Kind != ValueNumber && value.Kind != ValueLength {
			continue
		}
		if count == fourValues {
			return
		}
		number := value.Number
		if value.Kind == ValueLength {
			number = value.Length.Value
		}
		numbers[count] = number
		count++
	}
	if count == 0 {
		return
	}
	*dst = Insets{
		Top:    numbers[0],
		Right:  numbers[shorthandIndex(count, rightSide)],
		Bottom: numbers[shorthandIndex(count, bottomSide)],
		Left:   numbers[shorthandIndex(count, leftSide)],
	}
}

func applyBorderImage(values []Value, out *Computed) {
	out.BorderImage.Fill = hasKeyword(values, "fill")
	out.BorderImage.Repeat = nineSliceRepeat(values)
	applyInsets(values, &out.BorderImage.Slice)
}

func applyFont(decl *compiledDecl, values []Value, context *evalContext) {
	out := context.computed
	switch decl.name {
	case "font-size":
		setFontSize(values, context)
	case "font-family":
		if len(values) > 0 {
			out.Font.Family = values[len(values)-1].Text
		}
	case "font-weight":
		if number, ok := numberValue(values); ok {
			out.Font.Weight = int32(number)
		} else if keyword(values, "bold") {
			out.Font.Weight = boldFontWeight
		} else if keyword(values, "normal") {
			out.Font.Weight = defaultFontWeight
		}
	case "font-style":
		if keyword(values, "italic") {
			out.Font.Style = FontStyleItalic
		} else if keyword(values, "oblique") {
			out.Font.Style = FontStyleOblique
		} else {
			out.Font.Style = FontStyleNormal
		}
	case "font":
		applyFontShorthand(values, context)
	}
}

func setFontSize(values []Value, context *evalContext) {
	if len(values) != 1 {
		return
	}
	length, ok := valueLength(values[0], context.node, context.fontSize)
	if !ok || length.Calc != nil || length.Unit == Auto {
		return
	}
	if length.Unit == Percent {
		length.Value *= context.fontSize / percentBase
	}
	context.computed.Font.Size = length.Value
}

func applyFontShorthand(values []Value, context *evalContext) {
	out := context.computed
	for index, value := range values {
		if value.Kind == ValueString {
			out.Font.Family = value.Text
			continue
		}
		if value.Kind == ValueNumber {
			out.Font.Weight = int32(value.Number)
			continue
		}
		if length, ok := valueLength(value, context.node, context.fontSize); ok && length.Unit != Auto {
			setFontSize(values[index:index+1], context)
			continue
		}
		if value.Kind != ValueKeyword {
			continue
		}
		switch {
		case strings.EqualFold(value.Text, "bold"):
			out.Font.Weight = boldFontWeight
		case strings.EqualFold(value.Text, "italic"):
			out.Font.Style = FontStyleItalic
		case strings.EqualFold(value.Text, "oblique"):
			out.Font.Style = FontStyleOblique
		default:
			out.Font.Family = value.Text
		}
	}
}

func applyLineHeight(values []Value, context *evalContext) {
	if number, ok := numberValue(values); ok {
		context.computed.LineHeight = Length{Value: number * context.computed.Font.Size, Unit: Px}
		return
	}
	context.computed.LineHeight = lengthValue(values, context)
}

func textAlign(values []Value) TextAlign {
	switch {
	case keyword(values, "center"):
		return TextAlignCenter
	case keyword(values, "right"):
		return TextAlignRight
	default:
		return TextAlignLeft
	}
}

func applyTextShadow(values []Value, context *evalContext, out *Computed) {
	const blurIndex = 2
	var lengths [threeValues]Length
	count := 0
	for _, value := range values {
		if color, ok := valueColor(value, context.computed); ok {
			out.TextShadow.Color = color
			continue
		}
		if length, ok := valueLength(value, context.node, context.fontSize); ok && count < len(lengths) {
			lengths[count] = length
			count++
		}
	}
	out.TextShadow.OffsetX = lengths[0].Value
	out.TextShadow.OffsetY = lengths[1].Value
	out.TextShadow.Blur = lengths[blurIndex].Value
}

func objectFit(values []Value) ObjectFit {
	switch {
	case keyword(values, "contain"):
		return ObjectFitContain
	case keyword(values, "cover"):
		return ObjectFitCover
	case keyword(values, "none"):
		return ObjectFitNone
	case keyword(values, "scale-down"):
		return ObjectFitScaleDown
	default:
		return ObjectFitFill
	}
}

func applyScale(values []Value, out *Computed) {
	if len(values) == 0 || len(values) > twoValues {
		return
	}
	first, ok := numberValue(values[:1])
	if !ok {
		return
	}
	second := first
	if len(values) == twoValues {
		second, ok = numberValue(values[1:])
		if !ok {
			return
		}
	}
	out.Scale = [2]float32{first, second}
}

func flexDirection(values []Value) FlexDirection {
	switch {
	case keyword(values, "row-reverse"):
		return FlexRowReverse
	case keyword(values, "column"):
		return FlexColumn
	case keyword(values, "column-reverse"):
		return FlexColumnReverse
	default:
		return FlexRow
	}
}

func flexWrap(values []Value) FlexWrap {
	switch {
	case keyword(values, "wrap"):
		return FlexWrapWrap
	case keyword(values, "wrap-reverse"):
		return FlexWrapReverse
	default:
		return FlexNoWrap
	}
}

func justifyContent(values []Value) JustifyContent {
	switch {
	case keyword(values, "center"):
		return JustifyCenter
	case keyword(values, "flex-end"), keyword(values, "end"):
		return JustifyEnd
	case keyword(values, "space-between"):
		return JustifySpaceBetween
	case keyword(values, "space-around"):
		return JustifySpaceAround
	case keyword(values, "space-evenly"):
		return JustifySpaceEvenly
	default:
		return JustifyStart
	}
}

func alignItems(values []Value) AlignItems {
	switch {
	case keyword(values, "flex-start"), keyword(values, "start"):
		return AlignStart
	case keyword(values, "center"):
		return AlignCenter
	case keyword(values, "flex-end"), keyword(values, "end"):
		return AlignEnd
	default:
		return AlignStretch
	}
}

func alignSelf(values []Value) AlignItems {
	if keyword(values, "auto") {
		return AlignAuto
	}
	return alignItems(values)
}

func applyFlex(values []Value, context *evalContext, out *Computed) {
	numbers := 0
	for _, value := range values {
		if value.Kind == ValueNumber {
			if numbers == 0 {
				out.Flex.Grow = value.Number
			} else {
				out.Flex.Shrink = value.Number
			}
			numbers++
			continue
		}
		if length, ok := valueLength(value, context.node, context.fontSize); ok {
			out.Flex.Basis = length
		}
	}
}

func aspectRatio(values []Value) (float32, bool) {
	const denominatorIndex = 2
	if len(values) == 1 && values[0].Kind == ValueNumber && values[0].Number > 0 {
		return values[0].Number, true
	}
	if len(values) != threeValues || values[0].Kind != ValueNumber || values[denominatorIndex].Kind != ValueNumber ||
		!keyword(values[1:twoValues], "/") || values[0].Number <= 0 || values[denominatorIndex].Number <= 0 {
		return 0, false
	}
	return values[0].Number / values[denominatorIndex].Number, true
}

func appendValues(dst, values []Value) []Value {
	return append(dst, values...)
}
