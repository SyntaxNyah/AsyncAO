package style

import "strings"

const (
	defaultFontWeight        = 400
	boldFontWeight           = 700
	fullOpacity              = 1
	defaultFlexShrink        = 1
	defaultObjectPositionPct = 50
	defaultOutlineWidth      = 3
)

// Resolve runs the cascade for one node in one state. Vars and out are reused
// by the caller; after their capacities have grown, Resolve does not allocate.
// A generation reuses matched declarations while that style input is unchanged.
func (s *Sheet) Resolve(cands []RuleID, n NodeInfo, st State, parent *Computed, vars *Vars, out *Computed, generations ...uint64) {
	var local Vars
	if vars == nil {
		vars = &local
	}
	var generation uint64
	hasGeneration := len(generations) != 0
	if hasGeneration {
		generation = generations[0]
	}
	cached := hasGeneration && vars.cacheValid && vars.cacheGeneration == generation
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
	initialFor(out)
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
	if cached {
		vars.resetValues()
	} else {
		vars.reset()
	}

	context := evalContext{sheet: s, vars: vars, node: n, computed: out, fontSize: out.Font.Size}
	if parent != nil {
		context.fontSize = parent.Font.Size
	}
	if !cached {
		for _, id := range cands {
			if id < 0 || int(id) >= len(s.rules) {
				continue
			}
			rule := &s.rules[id]
			if !rule.dynamicMatch(&n, st) {
				continue
			}
			for index := rule.declFrom; index < rule.declTo; index++ {
				decl := &s.decls[index]
				switch {
				case decl.custom:
					vars.set(decl.name, decl.variable, decl.expr)
				case decl.motion:
					vars.motionDecls = append(vars.motionDecls, index)
				case decl.font:
					vars.fontDecls = append(vars.fontDecls, index)
				default:
					vars.plainDecls = append(vars.plainDecls, index)
				}
			}
		}
	}
	context.resolveVars()
	if !cached && hasGeneration {
		vars.cacheGeneration = generation
		vars.cacheValid = true
	}

	context.fontSize = out.Font.Size
	if parent != nil {
		context.fontSize = parent.Font.Size
	}
	for _, index := range vars.fontDecls {
		s.applyDecl(&s.decls[index], &context)
	}
	context.fontSize = out.Font.Size
	for _, index := range vars.plainDecls {
		s.applyDecl(&s.decls[index], &context)
	}
	if out.OutlineCurrentColor {
		out.OutlineColor = out.Color
	}
	if n.Pseudo != "" && !out.contentSet {
		out.Display = DisplayNone
	}
}

func initialFor(out *Computed) {
	*out = Computed{}
	out.Width = Length{Unit: Auto}
	out.Height = Length{Unit: Auto}
	out.MaxW = Length{Unit: Auto}
	out.MaxH = Length{Unit: Auto}
	out.Opacity = fullOpacity
	out.Color = Color{A: opaque}
	out.OutlineWidth = Length{Value: defaultOutlineWidth, Unit: Px}
	out.OutlineCurrentColor = true
	out.Font = FontKey{Family: "sans-serif", Size: defaultFontSize, Weight: defaultFontWeight}
	out.BorderColor = Color{A: opaque}
	out.Flex = FlexStyle{
		Direction: FlexRow,
		Shrink:    defaultFlexShrink,
		Basis:     Length{Unit: Auto},
		Justify:   JustifyStart,
		Align:     AlignStretch,
		AlignSelf: AlignAuto,
	}
	out.LineHeight = Length{Unit: Auto}
	out.CaretColor = Color{A: opaque}
	out.AccentColor = Color{A: opaque}
	out.ObjectPosition = [2]Length{{Value: defaultObjectPositionPct, Unit: Percent}, {Value: defaultObjectPositionPct, Unit: Percent}}
	out.Scale = [2]float32{1, 1}
	out.TransformOrigin = [2]Length{{Value: defaultObjectPositionPct, Unit: Percent}, {Value: defaultObjectPositionPct, Unit: Percent}}
	for side := 0; side < boxSides; side++ {
		out.BorderColors[side] = out.BorderColor
		out.Inset[side] = Length{Unit: Auto}
		out.BorderImage.Width[side] = Length{Unit: Auto}
		out.BorderImage.Outset[side] = Length{Unit: Px}
	}
	out.Grid.AutoRows = Length{Unit: Auto}
	out.Grid.AutoColumns = Length{Unit: Auto}
}

func inherit(out *Computed, parent *Computed) {
	if parent == nil {
		return
	}
	out.Color = parent.Color
	out.ScrollbarColor = parent.ScrollbarColor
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
