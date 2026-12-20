package style

import "strings"

const (
	defaultFontWeight        = 400
	boldFontWeight           = 700
	fullOpacity              = 1
	defaultFlexShrink        = 1
	defaultObjectPositionPct = 50
)

// Resolve runs the cascade for one node in one state. Vars and out are reused
// by the caller; after their capacities have grown, Resolve does not allocate.
func (s *Sheet) Resolve(cands []RuleID, n NodeInfo, st State, parent *Computed, vars *Vars, out *Computed) {
	var local Vars
	if vars == nil {
		vars = &local
	}
	columns := out.Grid.Columns[:0]
	rows := out.Grid.Rows[:0]
	areas := out.Grid.Areas[:0]
	area := out.Grid.Area[:0]
	row := out.Grid.Row[:0]
	column := out.Grid.Column[:0]
	transforms := out.Transform[:0]
	shadows := out.Shadows[:0]
	backgroundLayers := out.Background.Layers[:0]
	content := out.Content[:0]
	*out = initialFor(n.Tag)
	out.Shadows = shadows
	out.Background.Layers = backgroundLayers
	out.Background.LayerCount = 0
	out.Content = content
	if n.Pseudo != "" {
		out.Display = DisplayInline
	}
	out.Grid.Columns = columns
	out.Grid.Rows = rows
	out.Grid.Areas = areas
	out.Grid.Area = area
	out.Grid.Row = row
	out.Grid.Column = column
	out.Transform = transforms
	inherit(out, parent)
	vars.reset()

	context := evalContext{sheet: s, vars: vars, node: n, computed: out, fontSize: out.Font.Size}
	if parent != nil {
		context.fontSize = parent.Font.Size
	}
	for _, id := range cands {
		if id < 0 || int(id) >= len(s.rules) {
			continue
		}
		rule := &s.rules[id]
		if !rule.dynamicMatch(&n, st) {
			continue
		}
		vars.matched = append(vars.matched, id)
		for index := rule.declFrom; index < rule.declTo; index++ {
			decl := &s.decls[index]
			if isCustomProperty(decl.name) {
				vars.set(decl.name, decl.expr)
			}
		}
	}
	context.resolveVars()

	for _, pass := range []bool{true, false} {
		context.fontSize = out.Font.Size
		if pass && parent != nil {
			context.fontSize = parent.Font.Size
		}
		for _, id := range vars.matched {
			rule := &s.rules[id]
			for index := rule.declFrom; index < rule.declTo; index++ {
				decl := &s.decls[index]
				if isCustomProperty(decl.name) || isFontProperty(decl.name) != pass {
					continue
				}
				s.applyDecl(decl, &context)
			}
		}
	}
	if n.Pseudo != "" && !out.contentSet {
		out.Display = DisplayNone
	}
}

func initialFor(_ string) Computed {
	computed := Computed{
		Display:     DisplayBlock,
		Position:    PositionStatic,
		Width:       Length{Unit: Auto},
		Height:      Length{Unit: Auto},
		MinW:        Length{Unit: Px},
		MinH:        Length{Unit: Px},
		MaxW:        Length{Unit: Auto},
		MaxH:        Length{Unit: Auto},
		Opacity:     fullOpacity,
		Color:       Color{A: opaque},
		Font:        FontKey{Family: "sans-serif", Size: defaultFontSize, Weight: defaultFontWeight},
		BorderColor: Color{A: opaque},
		Background:  Background{Size: [2]Length{{Unit: Auto}, {Unit: Auto}}},
		Flex: FlexStyle{
			Direction: FlexRow,
			Shrink:    defaultFlexShrink,
			Basis:     Length{Unit: Auto},
			Justify:   JustifyStart,
			Align:     AlignStretch,
			AlignSelf: AlignAuto,
		},
		Overflow:        OverflowVisible,
		LineHeight:      Length{Unit: Auto},
		TextAlign:       TextAlignLeft,
		WhiteSpace:      WhiteSpaceNormal,
		CaretColor:      Color{A: opaque},
		AccentColor:     Color{A: opaque},
		ObjectFit:       ObjectFitFill,
		ObjectPosition:  [2]Length{{Value: defaultObjectPositionPct, Unit: Percent}, {Value: defaultObjectPositionPct, Unit: Percent}},
		ImageRendering:  ImageRenderingAuto,
		Scale:           [2]float32{1, 1},
		TransformOrigin: [2]Length{{Value: defaultObjectPositionPct, Unit: Percent}, {Value: defaultObjectPositionPct, Unit: Percent}},
	}
	for side := 0; side < boxSides; side++ {
		computed.Margin[side] = Length{Unit: Px}
		computed.Padding[side] = Length{Unit: Px}
		computed.Border[side] = Length{Unit: Px}
		computed.BorderColors[side] = computed.BorderColor
		computed.Inset[side] = Length{Unit: Auto}
		computed.BorderImage.Width[side] = Length{Unit: Auto}
		computed.BorderImage.Outset[side] = Length{Unit: Px}
	}
	computed.Grid.AutoRows = Length{Unit: Auto}
	computed.Grid.AutoColumns = Length{Unit: Auto}
	return computed
}

func inherit(out *Computed, parent *Computed) {
	if parent == nil {
		return
	}
	out.Color = parent.Color
	out.Font = parent.Font
	out.TextAlign = parent.TextAlign
	out.WhiteSpace = parent.WhiteSpace
}

func isCustomProperty(name string) bool {
	return strings.HasPrefix(name, "--")
}

func isFontProperty(name string) bool {
	switch name {
	case "font", "font-family", "font-size", "font-weight", "font-style", "font-stretch", "font-variant":
		return true
	default:
		return false
	}
}
