package ui

import (
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/helper/text"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	// tabLabelToggleGap separates the segment buttons.
	tabLabelToggleGap int32 = 6
	// tabLabelDescH is the description line's height above the toggle row.
	tabLabelDescH int32 = 24
	// tabLabelRowGap separates the control rows and the preview chip.
	tabLabelRowGap int32 = 10
	// tabLabelPreviewX is the preview chip's offset from the card edge, past its caption.
	tabLabelPreviewX int32 = 76
	// tabLabelRowLabelDY centres a row's label beside its control.
	tabLabelRowLabelDY int32 = 4
	// tabLabelDelimiterLabel is the delimiter row's caption; tabLabelDelimiterX is the field's offset from the card
	// edge, past that caption.
	tabLabelDelimiterLabel       = "Separator:"
	tabLabelDelimiterX     int32 = 80
	tabLabelDelimiterW     int32 = 140
	// tabLabelDelimiterFieldID keys the delimiter text field's focus.
	// The sample names the preview chip is built from, so the preview reads like a real tab label.
	tabLabelPreviewServer    = "Server"
	tabLabelPreviewCharacter = "Phoenix"
	tabLabelPreviewArea      = "Lobby"
)

var tabLabelDelimiterFieldID = uikit.ID("tablabeldelimiter")

// tabLabelSegment is one switchable, reorderable part of a server-tab label in Settings.
type tabLabelSegment struct {
	label string
	field func(*config.Settings) *bool
}

var tabLabelSegments = [tabLabelSegmentCount]tabLabelSegment{
	tabLabelSegmentServer:    {label: "Server name", field: func(s *config.Settings) *bool { return &s.TabLabelServer }},
	tabLabelSegmentCharacter: {label: "Character", field: func(s *config.Settings) *bool { return &s.TabLabelCharacter }},
	tabLabelSegmentArea:      {label: "Area", field: func(s *config.Settings) *bool { return &s.TabLabelArea }},
}

// tabLabelButtonRects lays out the segment buttons in the saved order.
func (a *App) tabLabelButtonRects(y int32, order [tabLabelSegmentCount]tabLabelSegmentID) [tabLabelSegmentCount]sdl.Rect {
	c := a.ctx
	var rects [tabLabelSegmentCount]sdl.Rect
	x := a.formX
	for pos, id := range order {
		w := c.Text.Width(tabLabelSegments[id].label) + labelBtnPadX
		rects[pos] = sdl.Rect{X: x, Y: y, W: w, H: btnH}
		x += w + tabLabelToggleGap
	}
	return rects
}

// tabLabelOrderIndex returns the position of id in ids, or -1.
func tabLabelOrderIndex(ids [tabLabelSegmentCount]tabLabelSegmentID, id tabLabelSegmentID) int {
	for i, x := range ids {
		if x == id {
			return i
		}
	}
	return -1
}

// moveTabLabelSegment returns ids with the segment at from moved to to.
func moveTabLabelSegment(ids [tabLabelSegmentCount]tabLabelSegmentID, from, to int) [tabLabelSegmentCount]tabLabelSegmentID {
	if from == to || from < 0 || to < 0 || from >= len(ids) || to >= len(ids) {
		return ids
	}
	id := ids[from]
	if from < to {
		copy(ids[from:to], ids[from+1:to+1])
	} else {
		copy(ids[to+1:from+1], ids[to:from])
	}
	ids[to] = id
	return ids
}

// setTabLabelOrder saves a new segment display order.
func (a *App) setTabLabelOrder(ids [tabLabelSegmentCount]tabLabelSegmentID) {
	order := config.TabLabelOrderString(ids)
	a.d.Prefs.Update(func(sn *config.Settings) { sn.TabLabelOrder = order })
}

// resetTabLabelDrag clears any in-progress settings drag.
func resetTabLabelDrag() {
	settings.tabLabelDragActive, settings.tabLabelDragging = false, false
}

// handleTabLabelDrag runs the segment row's click-or-drag gesture: a press arms the segment under the cursor, crossing
// the drag threshold lifts it and moves it between slots, and a release without a drag is left for the button click.
func (a *App) handleTabLabelDrag(rects [tabLabelSegmentCount]sdl.Rect, order [tabLabelSegmentCount]tabLabelSegmentID) {
	c := a.ctx
	mx, _, dx, dy, dragging := c.Input.Drag(settings.tabLabelDragCapture)
	if c.Input.Pressed() && !settings.tabLabelDragActive {
		for pos, id := range order {
			if c.Input.Hovering(rects[pos]) {
				captureID := uikit.ID("App.drawTabLabelSettings").With(tabLabelSegments[id].label).At(pos)
				settings.tabLabelDragCapture = captureID
				c.Input.Capture(captureID)
				mx, _, dx, dy, dragging = c.Input.Drag(captureID)
				settings.tabLabelDragActive = true
				settings.tabLabelDragID = id
				settings.tabLabelDragging = false
				break
			}
		}
	}
	if !settings.tabLabelDragActive {
		return
	}
	move := func() {
		cur := tabLabelOrderIndex(order, settings.tabLabelDragID)
		if cur < 0 {
			return
		}
		target := dragSlotAt(rects[:], mx, cur)
		if target != cur {
			a.setTabLabelOrder(moveTabLabelSegment(order, cur, target))
		}
	}
	if c.Input.MouseDown() && dragging {
		if !settings.tabLabelDragging {
			if dx*dx+dy*dy > tabDragThreshold*tabDragThreshold {
				settings.tabLabelDragging = true
			}
		}
		if settings.tabLabelDragging {
			move()
		}
		return
	}
	if settings.tabLabelDragging {
		move()
		c.Input.TakeClick() // a drag release must not also toggle the segment
	}
	resetTabLabelDrag()
}

// drawTabLabelSettings draws the "Tab labels" section: segment toggles in their saved order (click to show or hide,
// drag to reorder), a delimiter field and a preview chip built by the same formatter the tab strip uses.
func (a *App) drawTabLabelSettings(y int32) int32 {
	c := a.ctx
	pad := a.formX
	w := a.formW2()
	y = a.settingsSection(y, w, "Tab labels")
	c.Text.LabelClipped(pad, y+tabLabelRowLabelDY, a.formW, "Click a part to show or hide it; drag parts to reorder them. Choose what sits between the shown parts.", uikit.ColTextDim)
	y += tabLabelDescH
	prefs := a.d.Prefs.Load()
	order := config.ParseTabLabelOrder(prefs.TabLabelOrder)
	rects := a.tabLabelButtonRects(y, order)
	a.handleTabLabelDrag(rects, order)
	prefs = a.d.Prefs.Load()
	order = config.ParseTabLabelOrder(prefs.TabLabelOrder)
	rects = a.tabLabelButtonRects(y, order)
	for pos, id := range order {
		seg := tabLabelSegments[id]
		on := *seg.field(prefs)
		bg, fg := uikit.ColPanel, uikit.ColTextDim
		if on {
			bg, fg = uikit.ColAccent, uikit.ColBackground
		}
		border := uikit.ColAccent
		if settings.tabLabelDragging && id == settings.tabLabelDragID {
			border = uikit.ColTierYellow // the lifted segment
		}
		if c.Input.Hovering(rects[pos]) || (settings.tabLabelDragging && id == settings.tabLabelDragID) {
			c.Window.SetCursor(sdl.CursorResizeWidth)
		}
		if c.Widgets.ButtonCol(uikit.ID("App.drawTabLabelSettings").With(seg.label).At(pos), rects[pos], seg.label, bg, uikit.ColPanelHi, border, fg) {
			a.d.Prefs.Update(func(sn *config.Settings) { *seg.field(sn) = !on })
		}
		c.Tips.Tooltip(rects[pos], "Click to show or hide · drag to reorder")
	}
	y += btnH + tabLabelRowGap
	c.Text.Label(pad, y+tabLabelRowLabelDY, tabLabelDelimiterLabel, uikit.ColText)
	delim := prefs.TabLabelDelimiter
	if next, _ := c.Fields.TextField(tabLabelDelimiterFieldID, sdl.Rect{X: pad + tabLabelDelimiterX, Y: y, W: tabLabelDelimiterW, H: fieldH}, delim, config.DefaultTabLabelDelimiter); next != delim {
		delim = text.Truncate(next, config.MaxTabLabelDelimiterRunes)
		a.d.Prefs.Update(func(sn *config.Settings) { sn.TabLabelDelimiter = delim })
	}
	hintX := tabLabelDelimiterX + tabLabelDelimiterW + tabLabelRowGap
	c.Text.LabelClipped(pad+hintX, y+tabLabelRowLabelDY, a.formW-hintX, "shown between enabled parts (blank joins them directly)", uikit.ColTextDim)
	y += fieldH + tabLabelRowGap
	c.Text.Label(pad, y+tabChipLabelY, "Preview:", uikit.ColTextDim)
	label := a.tabLabelPreview()
	pr := sdl.Rect{X: pad + tabLabelPreviewX, Y: y, W: c.Text.Width(label) + tabChipTextPadX, H: tabBarH}
	drawTabChip(c, pr, uikit.ColPanelHi, uikit.ColPanelHi, sdl.Color{}, false, label, uikit.ColText)
	return y + tabBarH + tabLabelRowGap
}

// tabLabelPreview is the sample tab label the settings preview chip shows for the current format.
func (a *App) tabLabelPreview() string {
	return buildTabChipLabel(tabChipKey{
		name: tabLabelPreviewServer, char: tabLabelPreviewCharacter, area: tabLabelPreviewArea,
		active: true, format: a.tabLabelFormat(),
	})
}
