package ui

import (
	"slices"
	"strconv"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// The controls of the server settings form, one per type of setting, in the Wardrobe's look.

const (
	setControlMax int32 = 340
	setPillMax          = 4 // choices that show as buttons next to each other
	setDropW      int32 = 200
	setNumberW    int32 = 132
	setHexW       int32 = 92
	setSwatchW    int32 = 40
	setStepW      int32 = 26
	setSwitchW    int32 = 40
	setSwitchH    int32 = 22
	setKnobInset  int32 = 3
	setTagH       int32 = 24
	setTagGap     int32 = 6
	setTagPad     int32 = 10
	setTagCross   int32 = 8
	setTagFieldW  int32 = 120 // what the field for a new entry needs, else it goes to the next line
	setTextMin          = 2   // lines of a long text
	setTextMax          = 8
	setTextLead   int32 = 4 // what Fields.TextArea adds to a line of the font
	setTextInset  int32 = 6
	setColorCell  int32 = 24
	setHues             = 12
	setShades           = 4
)

// setFieldID holds the server settings' fields apart from every other widget.
var setFieldID = uikit.ID("srvset")

// settingControlW is the room a control takes at the right of its row, 0 for one in its own line below the description.
func (a *App) settingControlW(s *courtroom.Setting) int32 {
	switch s.Type {
	case courtroom.SettingYesNo:
		return setSwitchW
	case courtroom.SettingNumber, courtroom.SettingDecimal, courtroom.SettingTime:
		return setNumberW
	case courtroom.SettingColor:
		return setSwatchW + setGap + setHexW
	case courtroom.SettingChoice:
		if w := a.settingPillW(s); w > 0 {
			return w
		}
		return setDropW
	}
	return 0
}

// settingLowH is the height of what stands below the description, 0 for nothing.
func (a *App) settingLowH(item settingItem, w int32) int32 {
	value, _ := a.settingDraft(item)
	switch {
	case item.s.Type == courtroom.SettingColor:
		if a.activeScreen().srvSettings.colorOpen == item.key() {
			return setShades * setColorCell
		}
		return 0
	case a.settingControlW(item.s) > 0:
		return 0
	case item.s.Type == courtroom.SettingList && !item.s.Secret:
		_, _, h := a.settingTags(listEntries(value), w)
		return h
	case item.s.Type == courtroom.SettingLongText && !item.s.Secret:
		lines := len(a.ctx.Fields.LayoutTextArea(value, w-2*setTextInset-uikit.ScrollBarW))
		return int32(min(max(lines, setTextMin), setTextMax))*(a.wardLineH()+setTextLead) + 2*setTextInset
	}
	return wardFieldH
}

// drawSettingLow draws what stands below the description.
func (a *App) drawSettingLow(item settingItem, value string, r sdl.Rect) {
	switch {
	case item.s.Type == courtroom.SettingColor:
		a.drawSettingColors(item, colorValue(value), r)
	case item.s.Type == courtroom.SettingList && !item.s.Secret:
		a.drawSettingList(item, value, r)
	case item.s.Type == courtroom.SettingLongText && !item.s.Secret:
		a.drawSettingLongText(item, value, r)
	default:
		a.drawSettingText(item, value, r)
	}
}

// drawSettingControl draws the control at the right of a row, centred on middleY.
func (a *App) drawSettingControl(item settingItem, value string, x, middleY, w int32) {
	place := func(h int32) sdl.Rect { return sdl.Rect{X: x, Y: middleY - h/2, W: w, H: h} }
	switch item.s.Type {
	case courtroom.SettingYesNo:
		a.drawSettingSwitch(item, value == courtroom.SettingYes, place(setSwitchH))
	case courtroom.SettingNumber, courtroom.SettingDecimal:
		a.drawSettingNumber(item, value, place(wardTrackH))
	case courtroom.SettingTime:
		next, enter := a.settingBox(item, value, "Off", place(wardFieldH))
		a.takeSettingInput(item, value, next, enter)
	case courtroom.SettingColor:
		a.drawSettingColor(item, value, place(wardFieldH))
	case courtroom.SettingChoice:
		a.drawSettingChoice(item, value, place(wardTrackH))
	}
}

// settingPillW is the width of a setting's choices as buttons next to each other, 0 when a list is better.
func (a *App) settingPillW(s *courtroom.Setting) int32 {
	if len(s.Choices) > setPillMax {
		return 0
	}
	w := a.wardPillsW(choiceLabels(s.Choices))
	if w > setControlMax {
		return 0
	}
	return w
}

func (a *App) drawSettingSwitch(item settingItem, isOn bool, r sdl.Rect) {
	c := a.ctx
	knob := r.H - 2*setKnobInset
	x, fill, edge, ink, value := r.X+setKnobInset, wcInset, uikit.ColLineHi, wcDim, courtroom.SettingYes
	if isOn {
		x, fill, edge, ink, value = r.X+r.W-setKnobInset-knob, a.ward.accent, a.ward.accent, wcAccentInk, courtroom.SettingNo
	}
	if c.Input.Hovering(r) {
		fill = mixColor(fill, wcText, wardHoverMix)
	}
	c.Draw.RoundRect(r, r.H/2, 1, fill, edge)
	c.Draw.FillRound(sdl.Rect{X: x, Y: r.Y + setKnobInset, W: knob, H: knob}, knob/2, ink)
	if c.Input.Pressable(uikit.ID("App.drawSettingSwitch/r"), r, uikit.PressOpts{}).Clicked {
		a.sendSetting(item, value)
	}
}

func (a *App) drawSettingChoice(item settingItem, value string, r sdl.Rect) {
	choices := item.s.Choices
	if a.settingPillW(item.s) == 0 {
		labels := choiceLabels(choices)
		if next, changed := a.wardDropdown(setFieldID.With(item.key()), r, labels, slices.Index(choices, value)); changed {
			a.sendSetting(item, choices[next])
		}
		return
	}
	if next := a.wardPills(r, choiceLabels(choices), slices.Index(choices, value)); next >= 0 && choices[next] != value {
		a.sendSetting(item, choices[next])
	}
}

func choiceLabels(choices []string) []string {
	labels := make([]string, len(choices))
	for i := range choices {
		labels[i] = choiceLabel(choices[i])
	}
	return labels
}

// wardPills draws buttons next to each other and returns the one that was clicked, or -1.
func (a *App) wardPills(r sdl.Rect, labels []string, on int) int {
	a.wardPillGroup(r)
	clicked := -1
	seg := sdl.Rect{X: r.X + wardOutline, Y: r.Y + (r.H-wardSegH)/2, H: wardSegH}
	for i, label := range labels {
		seg.W = a.wardButtonW(label)
		if a.wardSegment(uikit.ID("App.wardPills/wardSegment").At(i), seg, label, i == on, true) {
			clicked = i
		}
		seg.X += seg.W + wardOutline
	}
	return clicked
}

func (a *App) wardPillsW(labels []string) int32 {
	w := wardOutline
	for _, label := range labels {
		w += a.wardButtonW(label) + wardOutline
	}
	return w
}

// wardDropdown is the kit's dropdown with the Wardrobe's rounded look while it is closed.
func (a *App) wardDropdown(id uikit.WidgetID, r sdl.Rect, options []string, current int) (int, bool) {
	c := a.ctx
	fill, edge := wcInset, uikit.ColLineHi
	if c.Dropdowns.Open() == id {
		edge = a.ward.accent
	} else if c.Input.Hovering(r) {
		fill = wcHover
	}
	c.Draw.RoundRect(r, a.wardRad(wardRadRow), 1, fill, edge)
	mark := sdl.Rect{X: r.X + r.W - wardCheckIcon - setGap, Y: r.Y + (r.H-wardCheckIcon)/2, W: wardCheckIcon, H: wardCheckIcon}
	c.Draw.Icon(uikit.IconChevron, mark, wcDim)
	c.Draw.SetBareBox(true)
	next, changed := c.Dropdowns.Show(id, r, options, current)
	c.Draw.SetBareBox(false)
	return next, changed
}

func (a *App) drawSettingNumber(item settingItem, value string, r sdl.Rect) {
	next, enter := a.wardNumber(setFieldID.With(item.key()), r, value, "", a.settingEdge(item, value, wcLine), item.s)
	a.takeSettingInput(item, value, next, enter)
}

// wardNumber is a field with - and + around it; s has the type and the limits.
func (a *App) wardNumber(id uikit.WidgetID, r sdl.Rect, value, hint string, edge sdl.Color, s *courtroom.Setting) (next string, enter bool) {
	c := a.ctx
	c.Draw.RoundRect(r, a.wardRad(wardRadPanel), 1, wcInset, edge)
	field := sdl.Rect{X: r.X + setStepW + 2*wardOutline, Y: r.Y + (r.H-fieldH)/2, W: r.W - 2*setStepW - 4*wardOutline, H: fieldH}
	next, enter = c.Fields.TextFieldBare(id, field, value, hint)
	less := sdl.Rect{X: r.X + wardOutline, Y: r.Y + (r.H-wardSegH)/2, W: setStepW, H: wardSegH}
	more := less
	more.X = r.X + r.W - wardOutline - setStepW
	for _, b := range [...]struct {
		at        sdl.Rect
		icon      uikit.Icon
		direction float64
	}{{less, uikit.IconMinus, -1}, {more, uikit.IconPlus, 1}} {
		stepped, ink := stepSetting(s, value, b.direction), wcSoft
		if stepped == value {
			ink = wcFaint
		}
		if a.wardSegment(uikit.ID("App.wardNumber/wardSegment/"), b.at, "", false, stepped != value) {
			next = stepped
		}
		c.Draw.Icon(b.icon, sdl.Rect{X: b.at.X + (b.at.W-wardCheckIcon)/2, Y: b.at.Y + (b.at.H-wardCheckIcon)/2, W: wardCheckIcon, H: wardCheckIcon}, ink)
	}
	return next, enter
}

// settingEdge is the color of a field's frame.
func (a *App) settingEdge(item settingItem, value string, plain sdl.Color) sdl.Color {
	if _, typed := a.activeScreen().srvSettings.drafts[item.key()]; typed && settingProblem(item.s, value) != "" {
		return wcDanger
	}
	if a.ctx.Focus.ID() == setFieldID.With(item.key()) {
		return a.ward.accent
	}
	return plain
}

// settingBox is a rounded field of one line.
func (a *App) settingBox(item settingItem, value, hint string, r sdl.Rect) (next string, enter bool) {
	c, id := a.ctx, setFieldID.With(item.key())
	c.Draw.RoundRect(r, a.wardRad(wardRadRow), 1, wcInset, a.settingEdge(item, value, uikit.ColLineHi))
	return c.Fields.TextFieldBare(id, sdl.Rect{X: r.X + wardRowGap, Y: r.Y + (r.H-fieldH)/2, W: r.W - 2*wardRowGap, H: fieldH}, value, hint)
}

func (a *App) drawSettingText(item settingItem, value string, r sdl.Rect) {
	if item.s.Secret {
		next, enter := a.wardSecretField(setFieldID.With(item.key()), r, value, settingText(item.s))
		a.takeSettingInput(item, value, next, enter)
		return
	}
	next, enter := a.settingBox(item, value, "Empty", r)
	a.takeSettingInput(item, value, next, enter)
}

// wardSecretField is wardField with stars for what is typed.
func (a *App) wardSecretField(id uikit.WidgetID, r sdl.Rect, value, hint string) (string, bool) {
	c, edge := a.ctx, uikit.ColLineHi
	if c.Focus.ID() == id {
		edge = a.ward.accent
	}
	c.Draw.RoundRect(r, a.wardRad(wardRadRow), 1, wcInset, edge)
	return c.Fields.PasswordFieldBare(id, sdl.Rect{X: r.X + wardRowGap, Y: r.Y + (r.H-fieldH)/2, W: r.W - 2*wardRowGap, H: fieldH}, value, hint)
}

// takeSettingInput keeps what was typed; Enter saves.
func (a *App) takeSettingInput(item settingItem, value, next string, enter bool) {
	if next != value {
		a.typeSetting(item, next)
	}
	if enter {
		a.saveSettingDrafts()
	}
}

func (a *App) drawSettingLongText(item settingItem, value string, r sdl.Rect) {
	c, id := a.ctx, setFieldID.With(item.key())
	c.Draw.RoundRect(r, a.wardRad(wardRadRow), 1, wcInset, a.settingEdge(item, value, uikit.ColLineHi))
	c.Draw.SetBareBox(true)
	next := c.Fields.TextArea(id, sdl.Rect{X: r.X, Y: r.Y + 2, W: r.W, H: r.H - 4}, value, "Empty")
	c.Draw.SetBareBox(false)
	a.takeSettingInput(item, value, next, false)
}

// settingTags places the entries of a list, and the field for a new one behind them.
func (a *App) settingTags(entries []string, w int32) (tags []sdl.Rect, field sdl.Rect, h int32) {
	x, y, right := setTagGap, setTagGap, w-setTagGap
	for _, entry := range entries {
		tagW := min(a.ctx.Text.Width(entry)+3*setTagPad+setTagCross, right-setTagGap)
		if x > setTagGap && x+tagW > right {
			x, y = setTagGap, y+setTagH+setTagGap
		}
		tags = append(tags, sdl.Rect{X: x, Y: y, W: tagW, H: setTagH})
		x += tagW + setTagGap
	}
	if x > setTagGap && x+setTagFieldW > right {
		x, y = setTagGap, y+setTagH+setTagGap
	}
	return tags, sdl.Rect{X: x, Y: y, W: right - x, H: setTagH}, y + setTagH + setTagGap
}

func (a *App) drawSettingList(item settingItem, value string, r sdl.Rect) {
	c, state, id := a.ctx, &a.activeScreen().srvSettings, setFieldID.With(item.key())
	c.Draw.RoundRect(r, a.wardRad(wardRadRow), 1, wcInset, a.settingEdge(item, value, uikit.ColLineHi))
	entries := listEntries(value)
	tags, field, _ := a.settingTags(entries, r.W)
	removed := -1
	for i, tag := range tags {
		tag.X, tag.Y = tag.X+r.X, tag.Y+r.Y
		c.Draw.RoundRect(tag, a.wardRad(wardRadSeg), 1, wcHover, uikit.ColLineHi)
		c.Text.LabelClipped(tag.X+setTagPad, tag.Y+(tag.H-a.wardLineH())/2, tag.W-3*setTagPad-setTagCross+1, entries[i], wcText)
		cross := sdl.Rect{X: tag.X + tag.W - 2*setTagPad - setTagCross + setTagPad/2, Y: tag.Y, W: setTagCross + setTagPad + setTagPad/2, H: tag.H}
		ink := wcDim
		if c.Input.Hovering(cross) {
			ink = wcDangerSoft
		}
		c.Draw.Icon(uikit.IconCross, sdl.Rect{X: cross.X + (cross.W-setTagCross)/2, Y: cross.Y + (cross.H-setTagCross)/2, W: setTagCross, H: setTagCross}, ink)
		if c.Input.Pressable(uikit.ID("App.drawSettingList/cross").At(i), cross, uikit.PressOpts{}).Clicked {
			removed = i
		}
	}
	adding := ""
	if state.addingTo == item.key() {
		adding = state.adding
	}
	field.X, field.Y = field.X+r.X, field.Y+r.Y+(field.H-fieldH)/2
	field.H = fieldH
	next, enter := c.Fields.TextFieldBare(id, field, adding, "Type and press Enter")
	if next != adding {
		state.adding, state.addingTo = next, item.key()
	}
	switch {
	case removed >= 0:
		a.typeSetting(item, strings.Join(slices.Delete(entries, removed, removed+1), settingListComma))
	case next != "" && (enter || c.Focus.ID() != id || strings.Contains(next, settingListComma)):
		a.addListEntry(item, value)
	case enter:
		a.saveSettingDrafts()
	}
}

// drawSettingColor draws the swatch that opens the colors, and the color as hex digits.
func (a *App) drawSettingColor(item settingItem, value string, r sdl.Rect) {
	c, state, rgb := a.ctx, &a.activeScreen().srvSettings, colorValue(value)
	box := sdl.Rect{X: r.X, Y: r.Y, W: setSwatchW, H: r.H}
	edge := uikit.ColLineHi
	if c.Input.Hovering(box) || state.colorOpen == item.key() {
		edge = a.ward.accent
	}
	c.Draw.RoundRect(box, a.wardRad(wardRadRow), 1, wcInset, edge)
	c.Draw.FillRound(sdl.Rect{X: box.X + setKnobInset, Y: box.Y + setKnobInset, W: box.W - 2*setKnobInset, H: box.H - 2*setKnobInset}, a.wardRad(wardRadSeg), rgbColor(rgb))
	if c.Input.Pressable(uikit.ID("App.drawSettingColor/box"), box, uikit.PressOpts{}).Clicked {
		state.form.isDone = false
		if state.colorOpen == item.key() {
			state.colorOpen = ""
		} else {
			state.colorOpen = item.key()
		}
	}
	text := colorHex(rgb)
	if c.Focus.ID() == setFieldID.With(item.key()) && state.hexOf == item.key() {
		text = state.hex
	}
	next, enter := a.settingBox(item, text, "", sdl.Rect{X: r.X + setSwatchW + setGap, Y: r.Y, W: setHexW, H: r.H})
	if next != text {
		state.hexOf = item.key()
		a.typeSettingColor(item, next)
	}
	if enter {
		a.saveSettingDrafts()
	}
}

func rgbColor(rgb int) sdl.Color {
	return sdl.Color{R: uint8(rgb >> 16), G: uint8(rgb >> 8), B: uint8(rgb), A: 255}
}

// settingShade is a color of the open swatch: the hues next to each other, from light to dark, and greys at the end.
func settingShade(hue, shade int) int {
	tints := [setShades][2]float64{{0.35, 1}, {0.65, 0.95}, {0.85, 0.8}, {0.9, 0.5}} // saturation and brightness
	if hue == setHues {
		return packRGB(hsvToRGB(0, 0, 1-float64(shade)/setShades))
	}
	return packRGB(hsvToRGB(float64(hue)/setHues, tints[shade][0], tints[shade][1]))
}

func (a *App) drawSettingColors(item settingItem, rgb int, r sdl.Rect) {
	c := a.ctx
	for hue := range setHues + 1 {
		for shade := range setShades {
			cell := sdl.Rect{X: r.X + int32(hue)*(setColorCell+setTagGap), Y: r.Y + int32(shade)*setColorCell, W: setColorCell, H: setColorCell - 2*wardOutline}
			col := settingShade(hue, shade)
			edge := rgbColor(col)
			if col == rgb || c.Input.Hovering(cell) {
				edge = wcText
			}
			c.Draw.RoundRect(cell, a.wardRad(wardRadSeg), 2, rgbColor(col), edge)
			if c.Input.Pressable(uikit.ID("App.drawSettingColors/cell").At(hue).At(shade), cell, uikit.PressOpts{}).Clicked {
				c.Focus.Blur()
				a.typeSetting(item, strconv.Itoa(col))
			}
		}
	}
}
