package uikit

import (
	"github.com/SyntaxNyah/AsyncAO/internal/helper/value"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
)

// Palette: dark chrome, AO-flavored accents, and the lobby tier colors.
//
//nolint:mnd // a named colour table (rule 9)
var (
	ColBackground = sdl.Color{R: 24, G: 24, B: 28, A: 255}
	ColPanel      = sdl.Color{R: 36, G: 36, B: 42, A: 255}
	ColPanelHi    = sdl.Color{R: 52, G: 52, B: 60, A: 255}
	ColAccent     = sdl.Color{R: 120, G: 170, B: 255, A: 255}
	ColText       = sdl.Color{R: 235, G: 235, B: 235, A: 255}
	ColTextDim    = sdl.Color{R: 150, G: 150, B: 155, A: 255}
	ColDanger     = sdl.Color{R: 235, G: 80, B: 80, A: 255}

	// Lobby security tiers.
	ColTierGreen  = sdl.Color{R: 70, G: 200, B: 90, A: 255}  // wss: fastest & secure
	ColTierYellow = sdl.Color{R: 222, G: 205, B: 58, A: 255} // ws only: insecure
	ColTierBlack  = sdl.Color{R: 10, G: 10, B: 10, A: 255}   // legacy: unsupported
	ColStar       = sdl.Color{R: 255, G: 215, B: 0, A: 255}  // favorites
)

// DefaultColors snapshots the stock palette so a theme switch or picking none restores it exactly.
var DefaultColors = [...]sdl.Color{
	ColBackground, ColPanel, ColPanelHi, ColAccent, ColText, ColTextDim, ColDanger,
}

// ActiveColors is the base palette ApplyThemePalette restores to: stock dark or the user's chrome preset.
// Set on the render thread, so no lock.
var ActiveColors = DefaultColors

// Derivation ratios for colours QSS does not define, keeping the kit's depth cues under theme colours.
const (
	paletteBackgroundPct = 70  // background = panel × 70%
	paletteRaisePct      = 130 // derived PanelHi = panel × 130%
	PaletteDimPct        = 64  // dim text = text × 64%
)

// ScaleColor multiplies a color's channels by pct/100, clamped.
func ScaleColor(c sdl.Color, pct int) sdl.Color {
	mul := func(v uint8) uint8 { return uint8(min(int(v)*pct/percent, alphaOpaque)) }
	return sdl.Color{R: mul(c.R), G: mul(c.G), B: mul(c.B), A: c.A}
}

// BlendColor linearly mixes two colors (t=0 → a, t=1 → b), alpha from a.
func BlendColor(a, b sdl.Color, t float64) sdl.Color {
	mix := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t) }
	return sdl.Color{R: mix(a.R, b.R), G: mix(a.G, b.G), B: mix(a.B, b.B), A: a.A}
}

// CardColor is the Settings/About card surface, between page background and panel so panel widgets read on it.
func CardColor() sdl.Color { return BlendColor(ColBackground, ColPanel, cardBlend) }

// cardBlend is how far the card surface sits from the page background towards the panel.
const cardBlend = 0.55

// PaletteDarkText is the dark ink the readability floor falls back to on light theme panels.
//
//nolint:mnd // a named colour (rule 9)
var PaletteDarkText = sdl.Color{R: 20, G: 20, B: 24, A: 255}

// PaletteLightPanelLuma splits dark panels (light text) from light panels (dark text) in the readability floor.
const PaletteLightPanelLuma = 128

// sliderIdleThumbColor is the un-hovered thumb fill for sliders and scrollbars.
// ColPanelHi fails MinInkContrast on ColPanel for every preset, so this uses ApplyThemePalette's floor and inks.
func sliderIdleThumbColor() sdl.Color {
	if value.Abs(Luma(ColPanelHi)-Luma(ColPanel)) >= MinInkContrast {
		return ColPanelHi // already clears the floor — untouched, today and for any future palette that does too
	}
	if Luma(ColPanel) < PaletteLightPanelLuma {
		return DefaultColors[4] // stock light ink (ColText's slot), safe on a dark track
	}
	return PaletteDarkText // dark ink, safe on a light track
}

// ApplyThemePalette restores the stock palette and lays the theme's courtroom_stylesheets.css colours over it.
// Undefined colours keep stock or derive from defined ones, so partial stylesheets stay coherent.
func ApplyThemePalette(p theme.Palette) {
	ColBackground, ColPanel, ColPanelHi, ColAccent, ColText, ColTextDim, ColDanger =
		ActiveColors[0], ActiveColors[1], ActiveColors[2],
		ActiveColors[3], ActiveColors[4], ActiveColors[5],
		ActiveColors[6]
	if p.Empty() {
		return
	}
	if p.Panel != nil {
		ColPanel = opaque(p.Panel)
		ColBackground = ScaleColor(ColPanel, paletteBackgroundPct)
		// Raised surfaces brighten the panel unless the sheet styles buttons itself.
		ColPanelHi = ScaleColor(ColPanel, paletteRaisePct)
	}
	if p.PanelHi != nil {
		ColPanelHi = opaque(p.PanelHi)
	}
	if p.Text != nil {
		ColText = opaque(p.Text)
		ColTextDim = ScaleColor(ColText, PaletteDimPct)
	}
	if p.Accent != nil {
		ColAccent = opaque(p.Accent)
	}
	if p.Danger != nil {
		ColDanger = opaque(p.Danger)
	}
	// Readability floor: text must clear contrast on panel and raised surface, else derive ink from panel lightness.
	textL := Luma(ColText)
	if value.Abs(textL-Luma(ColPanel)) < MinInkContrast ||
		value.Abs(textL-Luma(ColPanelHi)) < MinInkContrast {
		if Luma(ColPanel) < PaletteLightPanelLuma {
			ColText = DefaultColors[4] // stock light ink on dark panels
		} else {
			ColText = PaletteDarkText
		}
		ColTextDim = ScaleColor(ColText, PaletteDimPct)
	}
}

// MinInkContrast is the minimum |ink - skin| luma gap (0..255); below it text is declared unreadable.
const MinInkContrast = 48

// Luma is Rec. 601 perceptual luma on the 0..255 scale.
func Luma(c sdl.Color) int {
	const red, green, blue, whole = 299, 587, 114, 1000
	return (red*int(c.R) + green*int(c.G) + blue*int(c.B)) / whole
}

// ColLineHi is the line colour of the borderless (bare) widgets: a bare scrollbar thumb and the Wardrobe's edges.
//
//nolint:mnd // a named colour (rule 9)
var ColLineHi = sdl.Color{R: 68, G: 68, B: 77, A: 255}

// opaque is a theme colour as an opaque SDL colour.
func opaque(c *theme.RGB) sdl.Color { return sdl.Color{R: c.R, G: c.G, B: c.B, A: alphaOpaque} }

// selectionColor is the fill behind selected text.
func selectionColor() sdl.Color {
	const selectionAlpha = 90
	return sdl.Color{R: ColAccent.R, G: ColAccent.G, B: ColAccent.B, A: selectionAlpha}
}
