package style

import "strings"

const maxBackgroundLayers = 16

func defaultBackgroundLayer() BackgroundLayer {
	return BackgroundLayer{Repeat: BackgroundRepeatBoth, Size: [2]Length{{Unit: Auto}, {Unit: Auto}}}
}

func growBackgroundLayers(out *Computed, count int) {
	for len(out.Background.Layers) < count {
		out.Background.Layers = append(out.Background.Layers, defaultBackgroundLayer())
	}
}

func resizeBackgroundLayers(out *Computed, count int) {
	growBackgroundLayers(out, count)
	out.Background.LayerCount = count
}

func syncBackgroundLegacy(out *Computed) {
	if len(out.Background.Layers) == 0 {
		out.Background.Image = ""
		return
	}
	first := &out.Background.Layers[0]
	out.Background.Image = first.Image
	out.Background.Repeat = first.Repeat
	out.Background.Size = first.Size
	out.Background.Position = first.Position
}

func applyBackgroundDeclaration(name string, values []Value, context *evalContext, out *Computed) {
	if len(out.Background.Layers) == 0 {
		out.Background.Layers = append(out.Background.Layers, defaultBackgroundLayer())
	}
	if out.Background.LayerCount == 0 {
		out.Background.LayerCount = 1
	}
	switch name {
	case "background-color":
		out.Background.Color = colorValue(values, out)
	case "background-image":
		applyBackgroundImages(values, context, out)
	case "background":
		applyBackgroundShorthand(values, context, out)
	case "background-repeat":
		parts := context.vars.splitValues(values)
		growBackgroundLayers(out, len(parts))
		for index := range out.Background.Layers {
			out.Background.Layers[index].Repeat = backgroundRepeat(parts[index%len(parts)])
		}
	case "background-size":
		parts := context.vars.splitValues(values)
		growBackgroundLayers(out, len(parts))
		for index := range out.Background.Layers {
			applyLengthPair(parts[index%len(parts)], context, &out.Background.Layers[index].Size)
		}
	case "background-position":
		parts := context.vars.splitValues(values)
		growBackgroundLayers(out, len(parts))
		for index := range out.Background.Layers {
			applyLengthPair(parts[index%len(parts)], context, &out.Background.Layers[index].Position)
		}
	}
	syncBackgroundLegacy(out)
}

func applyBackgroundImages(values []Value, context *evalContext, out *Computed) {
	parts := context.vars.splitValues(values)
	if len(parts) > maxBackgroundLayers {
		parts = parts[:maxBackgroundLayers]
	}
	resizeBackgroundLayers(out, len(parts))
	for index := range out.Background.Layers {
		out.Background.Layers[index].Image = ""
		out.Background.Layers[index].Gradient = nil
	}
	for index, part := range parts {
		layer := &out.Background.Layers[index]
		if len(part) == 1 && part[0].Kind == ValueKeyword && strings.EqualFold(part[0].Text, "none") {
			continue
		}
		if len(part) != 1 {
			continue
		}
		switch part[0].Kind {
		case ValueURL:
			layer.Image = part[0].Text
		case ValueGradient:
			layer.Gradient = part[0].Gradient
		}
	}
}

func applyBackgroundShorthand(values []Value, context *evalContext, out *Computed) {
	parts := context.vars.splitValues(values)
	if len(parts) > maxBackgroundLayers {
		parts = parts[:maxBackgroundLayers]
	}
	resizeBackgroundLayers(out, len(parts))
	for index := range out.Background.Layers {
		out.Background.Layers[index] = defaultBackgroundLayer()
	}
	for index, part := range parts {
		layer := &out.Background.Layers[index]
		slash := -1
		for valueIndex, value := range part {
			if value.Kind == ValueKeyword && value.Text == "/" {
				slash = valueIndex
				break
			}
		}
		main := part
		var size []Value
		if slash >= 0 {
			main = part[:slash]
			size = part[slash+1:]
		}
		var position [2]Value
		positionCount := 0
		for _, value := range main {
			switch value.Kind {
			case ValueURL:
				layer.Image = value.Text
			case ValueGradient:
				layer.Gradient = value.Gradient
			case ValueColor:
				out.Background.Color = value.Color
			case ValueKeyword:
				if color, ok := valueColor(value, out); ok {
					out.Background.Color = color
				}
			case ValueLength:
				if positionCount < len(position) {
					position[positionCount] = value
					positionCount++
				}
			}
		}
		layer.Repeat = backgroundRepeat(main)
		if positionCount > 0 {
			applyLengthPair(position[:positionCount], context, &layer.Position)
		}
		if len(size) > 0 {
			applyLengthPair(size, context, &layer.Size)
		}
	}
}
