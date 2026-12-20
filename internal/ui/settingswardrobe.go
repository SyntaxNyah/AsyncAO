package ui

// Settings ▸ General ▸ Wardrobe: the Wardrobe window's font, text size, icon size, spacing, padding, opening list, name placement, click and
// highlight colour. Font and text size are the "wardrobe" panel font, so they also show in Theme ▸ Font and size per panel.

import (
	"fmt"
	"strconv"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/helper/parse"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// wardrobePanelFontID is the Wardrobe's key in the per-panel font settings.
const wardrobePanelFontID = "wardrobe"

// wardrobePadTip explains the padding slider.
const wardrobePadTip = "The space inside each character's card in the Grid view and inside each row in the List view. With less of it more characters fit on the screen."

// wardrobeIconChoices are the default and whole multiples of the 40 px char_icon convention, which scale evenly.
var wardrobeIconChoices = [...]struct {
	px    int
	label string
}{
	{config.WardrobeIconMinPx, "Small (40)"},
	{config.WardrobeIconDefaultPx, "Medium (64)"},
	{2 * config.WardrobeIconMinPx, "Large (80)"},
	{config.WardrobeIconMaxPx, "Huge (120)"},
}

// Settings row geometry.
const (
	wardSetChoiceW int32 = 140
	wardSetGap     int32 = 6
	wardSetRowGap  int32 = 8
	wardSetLabelY  int32 = 4
	// wardSetHexW is the highlight colour's hex field, and wardSetHexY where it sits beside the wheel's swatch.
	wardSetHexW int32 = 100
	wardSetHexY int32 = 42
	// wardSetDefaultW is the highlight colour's Default button.
	wardSetDefaultW int32 = 100
	// wardHexID is the highlight colour's hex field.
)

var wardHexID = uikit.ID("wardaccenthex")

func (a *App) drawWardrobeSettings(y, w int32) int32 {
	c := a.ctx
	pad := a.formX
	y = a.settingsDesc(pad, y, "How the Wardrobe window looks. Leave the font and the text size empty to use the theme's or the client's own.", uikit.ColTextDim)
	y += wardSetGap
	cur := a.d.Prefs.Load().PanelFontFor(wardrobePanelFontID)

	c.Text.Label(pad, y+wardSetLabelY, "Font", uikit.ColText)
	famRect := sdl.Rect{X: pad + panelFontLabelW, Y: y, W: panelFontFamilyW, H: fieldH}
	next, below := a.fontFamilyField(uikit.ID("wardsetfont"), famRect, cur.Family, a.panelFontPlaceholder(uikit.ElemWardrobe))
	if next != cur.Family {
		cur.Family = next
		a.d.Prefs.SetPanelFont(wardrobePanelFontID, cur)
		a.applyPanelFontPrefs()
	}
	c.Tips.Tooltip(famRect, "Type to see matching fonts, or give the full path to a .ttf or .otf file")
	y += fieldH + wardSetRowGap + below

	c.Text.Label(pad, y+wardSetLabelY, "Text size", uikit.ColText)
	sizeID := uikit.ID("wardsetsize")
	sizeRect := sdl.Rect{X: pad + panelFontLabelW, Y: y, W: panelFontSizeW, H: fieldH}
	shown := a.panelSizeText(sizeID, wardrobePanelFontID, cur.SizePx)
	if next, _ := c.Fields.TextField(sizeID, sizeRect, shown, strconv.Itoa(a.currentPanelSizePx(uikit.ElemWardrobe))); next != shown {
		a.commitPanelSize(sizeID, wardrobePanelFontID, cur, next)
	}
	c.Text.Label(sizeRect.X+sizeRect.W+wardSetGap, y+wardSetLabelY, "px", uikit.ColTextDim)
	y += fieldH + wardSetRowGap

	y = a.drawWardrobeIconSize(y)
	c.Text.Label(pad, y+wardSetLabelY, "Spacing", uikit.ColText)
	gap := a.d.Prefs.Load().WardrobeGapPx
	if next := a.pixelSlider(uikit.ID("wardsetgap"), pad+panelFontLabelW, y, gap, config.WardrobeGapMaxPx); next != gap {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.WardrobeGapPx = next })
	}
	c.Tips.Tooltip(sdl.Rect{X: pad, Y: y, W: 2 * panelFontLabelW, H: btnH}, "The space between the characters in the Grid view. With less of it, more of them fit into a row.")
	y += btnH + wardSetRowGap
	c.Text.Label(pad, y+wardSetLabelY, "Padding", uikit.ColText)
	cardPad := a.d.Prefs.Load().WardrobePadPx
	if next := a.pixelSlider(uikit.ID("wardsetpad"), pad+panelFontLabelW, y, cardPad, config.WardrobePadMaxPx); next != cardPad {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.WardrobePadPx = next })
	}
	c.Tips.Tooltip(sdl.Rect{X: pad, Y: y, W: 2 * panelFontLabelW, H: btnH}, wardrobePadTip)
	y += btnH + wardSetRowGap
	y = a.drawWardrobeChoice(uikit.ID("App.drawWardrobeSettings/drawWardrobeChoice/Opens on"), y, "Opens on", "Server characters", "Favourites",
		"The list you see when you join a server or open the character list. A theme's own character select screen isn't affected.",
		func(sn *config.Settings) *bool { return &sn.WardrobeOpenFavourites })
	y = a.drawWardrobeChoice(uikit.ID("App.drawWardrobeSettings/drawWardrobeChoice/Name"), y, "Name", "Below icon", "Above icon",
		"Where a card's name sits in the Grid view; the List view always shows it beside the icon.",
		func(sn *config.Settings) *bool { return &sn.WardrobeNameAbove })
	y = a.drawWardrobeChoice(uikit.ID("App.drawWardrobeSettings/drawWardrobeChoice/Click"), y, "Click", "Selects", "Wears",
		"What one click on a character does. Wears: it switches to the character, or wears it as an iniswap when its slot is taken, as double-click does. A free character in the server's list always takes one click.",
		func(sn *config.Settings) *bool { return &sn.WardrobeSingleClick })
	return a.drawWardrobeAccentPicker(y)
}

func (a *App) drawWardrobeIconSize(y int32) int32 {
	c, x := a.ctx, a.formX+panelFontLabelW
	c.Text.Label(a.formX, y+wardSetLabelY, "Icon size", uikit.ColText)
	cur := a.d.Prefs.Load().WardrobeIconPx()
	const choices = int32(len(wardrobeIconChoices))
	w := min(wardSetChoiceW, (a.formW-panelFontLabelW)/choices-wardSetGap) // a narrow window shrinks them to fit
	for _, ch := range wardrobeIconChoices {
		bg, fg := uikit.ColPanel, uikit.ColText
		if ch.px == cur {
			bg, fg = uikit.ColAccent, uikit.ColBackground
		}
		if c.Widgets.ButtonCol(uikit.ID("App.drawWardrobeIconSize").With(ch.label), sdl.Rect{X: x, Y: y, W: w, H: btnH}, ch.label, bg, uikit.ColPanelHi, uikit.ColAccent, fg) && ch.px != cur {
			a.d.Prefs.Update(func(sn *config.Settings) { sn.WardrobeIconPxVal = ch.px })
		}
		x += w + wardSetGap
	}
	c.Tips.Tooltip(sdl.Rect{X: a.formX + panelFontLabelW, Y: y, W: x - a.formX - panelFontLabelW, H: btnH},
		"The size of the characters in the Wardrobe. Most icons are made at 40 × 40, so Small is the sharpest.")
	return y + btnH + wardSetRowGap
}

// drawWardrobeChoice is a row of two buttons for a yes/no setting, off then on.
func (a *App) drawWardrobeChoice(id uikit.WidgetID, y int32, label, off, on, tip string, field func(*config.Settings) *bool) int32 {
	c := a.ctx
	pad := a.formX
	c.Text.Label(pad, y+wardSetLabelY, label, uikit.ColText)
	cur := *field(a.d.Prefs.Load())
	x := pad + panelFontLabelW
	for _, ch := range [...]struct {
		value bool
		label string
	}{{false, off}, {true, on}} {
		r := sdl.Rect{X: x, Y: y, W: wardSetChoiceW, H: btnH}
		bg, fg := uikit.ColPanel, uikit.ColText
		if ch.value == cur {
			bg, fg = uikit.ColAccent, uikit.ColBackground
		}
		if c.Widgets.ButtonCol(id.With(ch.label), r, ch.label, bg, uikit.ColPanelHi, uikit.ColAccent, fg) && ch.value != cur {
			a.d.Prefs.Update(func(sn *config.Settings) { *field(sn) = ch.value })
		}
		x += wardSetChoiceW + wardSetGap
	}
	c.Tips.Tooltip(sdl.Rect{X: pad + panelFontLabelW, Y: y, W: x - pad - panelFontLabelW, H: btnH}, tip)
	return y + btnH + wardSetRowGap
}

// drawWardrobeAccentPicker is the Wardrobe's highlight colour: selections, the active buttons, focused fields and
// drop outlines. It reuses the log highlight's wheel, slider and hex field.
func (a *App) drawWardrobeAccentPicker(y int32) int32 {
	c := a.ctx
	pad := a.formX
	set := func(rgb int) { a.d.Prefs.Update(func(sn *config.Settings) { sn.WardrobeAccentVal = rgb }) }
	cur := a.d.Prefs.Load().WardrobeAccentRGB()
	c.Text.Label(pad, y, "Highlight colour: selections, active buttons, focused fields and drop outlines", uikit.ColText)
	wy := y + fieldH
	nextY, hx := a.drawWheelPicker(uikit.ID("App.drawWardrobeAccentPicker"), pad, wy, cur, set)
	if c.Focus.ID() != wardHexID {
		settings.wardHex = fmt.Sprintf("%06x", cur) // follow the wheel while the field isn't being typed in
	}
	if next, _ := c.Fields.TextField(wardHexID, sdl.Rect{X: hx, Y: wy + wardSetHexY, W: wardSetHexW, H: fieldH}, settings.wardHex, "RRGGBB"); next != settings.wardHex {
		settings.wardHex = next
		if col, ok := parse.HexColor(next); ok {
			set(packRGB(col.R, col.G, col.B))
		}
	}
	defR := sdl.Rect{X: hx, Y: wy + wardSetHexY + fieldH + wardSetRowGap, W: wardSetDefaultW, H: btnH}
	if c.Widgets.Button(uikit.ID("App.drawWardrobeAccentPicker/Default"), defR, "Default") {
		set(0)
	}
	c.Tips.Tooltip(defR, "Back to the client's own blue")
	return nextY
}
