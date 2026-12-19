package ui

import (
	"slices"
	"strconv"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// The server settings window (toolwindow.go), in the Wardrobe's look and with its parts (wardrobedraw.go). What it
// shows and what a change does is in settingsform.go, the controls are in settingscontrols.go.

const (
	setSearchW   int32 = 240
	setPad       int32 = 24 // around the form
	setFormMaxW  int32 = 760
	setCardPad   int32 = 16
	setHeadH     int32 = 64 // icon, title and where we are
	setHeadIcon  int32 = 36
	setHeadMark  int32 = 18
	setNoteH     int32 = 34
	setGap       int32 = 8
	setCardGap   int32 = 16
	setLineH     int32 = 17
	setTextMaxH        = 6 // lines of a description
	setBadge     int32 = 16
	setBadgeMark int32 = 10
	setLockRowH  int32 = 28
	setDraftRail int32 = 3
	setNoteTint        = 12 // percent of yellow in the restart note
	setHeadTint        = 18 // percent of the page's colour behind the icon
)

// What a block of the form is.
const (
	setBlockHead = iota
	setBlockNote
	setBlockCard // the surface behind the rows that follow
	setBlockRow
	setBlockLocked // why the rows that follow can't be changed
	setBlockLockedRow
	setBlockTableRow
	setBlockEmpty
)

// settingBlock is one thing in the form, at y from its top.
type settingBlock struct {
	kind    int
	section settingSection
	item    settingItem
	lines   []string
	y, h    int32
	isFirst bool  // of its card or table
	lowH    int32 // of what stands below the description
	tag     bool  // says that the change counts after a restart
}

// settingForm is where everything stands, measured once per section, search, width and list of settings.
type settingForm struct {
	isDone  bool
	section string
	search  string
	width   int32
	blocks  []settingBlock
	height  int32
}

func (a *App) hasServerSettings() bool {
	return a.activeState().sess != nil && a.activeState().sess.Features.Has(protocol.FeatureSettingsList)
}

func (a *App) toggleServerSettings() {
	if a.tools[toolSettings].isShown || a.hasServerSettings() {
		a.toggleTool(toolSettings)
	}
}

// settingIcons are the pictures a server can name for a group.
var settingIcons = map[string]uikit.Icon{
	"gear": uikit.IconGear, "person": uikit.IconPerson, "chat": uikit.IconChat, "dice": uikit.IconDice, "page": uikit.IconPage,
	"lock": uikit.IconLock, "shield": uikit.IconShield, "list": uikit.IconList, "disk": uikit.IconDisk, "globe": uikit.IconGlobe,
	"picture": uikit.IconPicture, "scales": uikit.IconScales, "note": uikit.IconNote, "grid": uikit.IconGrid,
	"star": uikit.IconStar, "heart": uikit.IconHeart, "folder": uikit.IconFolder, "home": uikit.IconHome,
	"hammer": uikit.IconHammer, "gag": uikit.IconGag,
}

func settingSectionIcon(s *settingSection) uikit.Icon {
	if icon, ok := settingIcons[s.icon]; ok {
		return icon
	}
	if strings.HasPrefix(s.page, settingPluginPrefix) {
		return uikit.IconGrid
	}
	return uikit.IconGear
}

// settingSectionColor tells the area, the server and the plugins apart.
func settingSectionColor(s *settingSection) sdl.Color {
	switch {
	case s.page == courtroom.SettingPageArea:
		return wardrobeColorOf("green")
	case strings.HasPrefix(s.page, settingPluginPrefix):
		return wardrobeColorOf("purple")
	}
	return wardrobeColorOf("blue")
}

// drawServerSettings draws the whole window.
func (a *App) drawServerSettings(w, h int32) {
	c := a.ctx
	if c.Input.Esc() && !c.Layers.EscGoesToLayer() && c.Dropdowns.Open() == uikit.NoWidget {
		a.leaveServerSettings()
	}
	a.ward.accent = rgbColor(a.d.Prefs.Load().WardrobeAccentRGB())
	c.Draw.Fill(sdl.Rect{W: w, H: h}, wcPanel)
	if !a.hasServerSettings() {
		c.Text.Label(setPad, setPad, "This server does not send its settings.", wcDim)
		return
	}
	a.refreshSettingSections()
	search, _ := a.drawToolBanner(sdl.Rect{W: w, H: wardBannerH}, "THE SETTINGS OF", setFieldID.With("search"), a.activeScreen().srvSettings.search, "Search all settings")
	if search != a.activeScreen().srvSettings.search {
		a.activeScreen().srvSettings.search, a.activeScreen().srvSettings.scroll = search, 0
	}
	drawer, form, bar := toolRects(w, h)
	a.drawSettingDrawer(drawer)
	a.drawSettingForm(form)
	a.drawSettingBar(bar)
}

// toolRects splits a window below its banner into the drawer, the form that scrolls and the bar at the bottom.
func toolRects(w, h int32) (drawer, form, bar sdl.Rect) {
	drawerW := min(max(w/wardDrawerShare, wardDrawerMinW), wardDrawerW)
	top := wardBannerH + 1
	return sdl.Rect{Y: top, W: drawerW, H: h - top},
		sdl.Rect{X: drawerW, Y: top, W: w - drawerW, H: h - top - wardBarH},
		sdl.Rect{X: drawerW, Y: h - wardBarH, W: w - drawerW, H: wardBarH}
}

// leaveServerSettings is Escape: the field first, then the search, then the window.
func (a *App) leaveServerSettings() {
	c := a.ctx
	switch {
	case c.Focus.ID() != uikit.NoWidget:
		c.Focus.Blur()
	case a.activeScreen().srvSettings.search != "":
		a.activeScreen().srvSettings.search, a.activeScreen().srvSettings.scroll = "", 0
	default:
		a.tools[toolSettings].isShown = false
	}
}

// drawToolBanner draws the top of a window, "THE SETTINGS OF <server>" and a search, and returns what is searched.
func (a *App) drawToolBanner(r sdl.Rect, lead string, searchID uikit.WidgetID, search, hint string) (string, bool) {
	c := a.ctx
	c.Draw.Fill(sdl.Rect{X: r.X, Y: r.Y + r.H, W: r.W, H: 1}, wcLine)
	midY := r.Y + r.H/2
	box := sdl.Rect{X: r.X + r.W - pad - setSearchW, Y: midY - wardBtnH/2, W: setSearchW, H: wardBtnH}
	search, enter := a.drawToolSearch(box, searchID, search, hint)
	x, y := r.X+pad+setGap, midY-a.wardLineH()/2
	c.Text.Label(x, y, lead, wcDim)
	x += c.Text.Width(lead) + setGap
	name := a.activeState().serverName
	if name == "" {
		name = "this server"
	}
	c.Text.LabelClippedFont(c.Fonts.ChromeFace(), x, y, box.X-x-setGap, name, wcText, true)
	return search, enter
}

func (a *App) drawToolSearch(box sdl.Rect, id uikit.WidgetID, search, hint string) (next string, enter bool) {
	c, midY := a.ctx, box.Y+box.H/2
	edge := wcLine
	if c.Focus.ID() == id {
		edge = a.ward.accent
	}
	c.Draw.RoundRect(box, a.wardRad(wardRadRow), 1, wcInset, edge)
	const mark = wardCheckIcon + 2*wardOutline
	c.Draw.Icon(uikit.IconSearch, sdl.Rect{X: box.X + setGap + wardOutline, Y: midY - mark/2, W: mark, H: mark}, wcDim)
	fieldX := box.X + 3*setGap + wardOutline
	return c.Fields.TextFieldBare(id, sdl.Rect{X: fieldX, Y: midY - fieldH/2, W: box.X + box.W - fieldX - setGap/2, H: fieldH}, search, hint)
}

// settingDrawerHead is the heading above a section, "" when the one before stands under the same.
func (a *App) settingDrawerHead(i int) string {
	head := func(page string) string {
		switch {
		case page == courtroom.SettingPageArea:
			return "THIS AREA"
		case page == settingPageServer:
			return "SERVER"
		}
		return "PLUGINS"
	}
	sections := a.activeScreen().srvSettings.sections
	if i > 0 && head(sections[i-1].page) == head(sections[i].page) {
		return ""
	}
	return head(sections[i].page)
}

func (a *App) drawSettingDrawer(r sdl.Rect) {
	state := &a.activeScreen().srvSettings
	a.drawToolDrawer(r, &state.navScroll, func(row func(drawerRow) bool) {
		for i := range state.sections {
			section := &state.sections[i]
			if row(drawerRow{
				head: a.settingDrawerHead(i), title: section.title, icon: settingSectionIcon(section), col: settingSectionColor(section),
				count: len(section.items), hasDraft: a.sectionHasDraft(section), isOpen: state.section == section.key() && state.search == "",
			}) {
				state.section, state.search, state.scroll = section.key(), "", 0
			}
		}
	})
}

// drawerRow is an entry of the drawer at the left, below a heading when it has one.
type drawerRow struct {
	head, title      string
	icon             uikit.Icon
	col              sdl.Color
	count            int
	hasDraft, isOpen bool
}

// drawToolDrawer draws the rows that list calls row for; row tells whether it was clicked.
func (a *App) drawToolDrawer(r sdl.Rect, scroll *int32, list func(row func(drawerRow) bool)) {
	c := a.ctx
	c.Draw.Fill(r, wcDrawer)
	c.Draw.Fill(sdl.Rect{X: r.X + r.W - 1, Y: r.Y, W: 1, H: r.H}, wcLine)
	if c.Dropdowns.Open() == uikit.NoWidget {
		*scroll = max(*scroll-c.Input.WheelIn(r)*uikit.ScrollStepPx, 0)
	}
	clipPrev := c.Draw.PushClip(r)
	defer c.Draw.PopClip(clipPrev)
	top := r.Y + setGap - *scroll
	y := top
	list(func(b drawerRow) bool {
		if b.head != "" {
			c.Text.Label(r.X+2*setGap, y+setGap+wardRowGap, b.head, wcDim)
			y += a.wardLineH() + 2*setGap
		}
		at := sdl.Rect{X: r.X + setGap, Y: y, W: r.W - 2*setGap - 1, H: wardRowH}
		y += wardRowH + wardRowGap
		return a.drawToolDrawerRow(uikit.ID("App.drawToolDrawer/drawToolDrawerRow"), b, at)
	})
	*scroll = min(*scroll, max(y-top+2*setGap-r.H, 0))
}

func (a *App) drawToolDrawerRow(id uikit.WidgetID, b drawerRow, r sdl.Rect) bool {
	c, ink := a.ctx, wcSoft
	switch {
	case b.isOpen:
		c.Draw.RoundRect(r, a.wardRad(wardRadRow), 1, mixColor(wcDrawer, b.col, wardSelectedTint), mixColor(wcDrawer, b.col, wardSelectedEdge))
		ink = wcText
	case c.Input.Hovering(r):
		c.Draw.FillRound(r, a.wardRad(wardRadRow), wcHover)
	}
	icon := sdl.Rect{X: r.X + setGap + wardOutline, Y: r.Y + (r.H-wardIconPx)/2, W: wardIconPx, H: wardIconPx}
	c.Draw.Icon(b.icon, icon, b.col)
	x, right, y := icon.X+icon.W+setGap+wardOutline, r.X+r.W-setGap-wardOutline, r.Y+(r.H-a.wardLineH())/2
	if b.hasDraft {
		right -= wardDotPx
		c.Draw.FillRound(sdl.Rect{X: right, Y: r.Y + (r.H-wardDotPx)/2, W: wardDotPx, H: wardDotPx}, wardDotPx, a.ward.accent)
	} else {
		count := strconv.Itoa(b.count)
		right -= c.Text.Width(count)
		c.Text.Label(right, y, count, wcDim)
	}
	c.Text.LabelClipped(x, y, right-x-setGap, b.title, ink)
	return c.Input.Pressable(id.With("r"), r, uikit.PressOpts{}).Clicked
}

func (a *App) sectionHasDraft(section *settingSection) bool {
	return len(a.activeScreen().srvSettings.drafts) > 0 && slices.ContainsFunc(section.items, func(item settingItem) bool {
		_, typed := a.activeScreen().srvSettings.drafts[item.key()]
		return typed
	})
}

// settingFormFor measures the form for a width, when something about it changed.
func (a *App) settingFormFor(width int32) *settingForm {
	state := &a.activeScreen().srvSettings
	form := &state.form
	if form.isDone && form.width == width && form.search == state.search && form.section == state.section {
		return form
	}
	*form = settingForm{isDone: true, section: state.section, search: state.search, width: width}
	add := func(b settingBlock) *settingBlock {
		b.y = form.height
		form.blocks = append(form.blocks, b)
		form.height += b.h
		return &form.blocks[len(form.blocks)-1]
	}
	for _, section := range a.shownSections() {
		add(settingBlock{kind: setBlockHead, section: section, h: setHeadH})
		var open []settingItem
		var refusals []string
		restarts := 0
		for _, item := range section.items {
			switch {
			case item.s.Refusal == "":
				open = append(open, item)
				if item.s.Restart {
					restarts++
				}
			case !slices.Contains(refusals, item.s.Refusal):
				refusals = append(refusals, item.s.Refusal)
			}
		}
		allRestart := len(open) > 1 && restarts == len(open)
		if allRestart {
			add(settingBlock{kind: setBlockNote, lines: []string{"What you change here counts after a restart."}, h: setNoteH})
			form.height += setCardGap
		}
		if len(open) > 0 {
			card := len(form.blocks)
			add(settingBlock{kind: setBlockCard})
			top := form.height
			for i, item := range open {
				a.addSettingRow(add, item, width, i == 0, item.s.Restart && !allRestart)
			}
			form.blocks[card].h = form.height - top
			form.height += setCardGap
		}
		for _, refusal := range refusals {
			card := len(form.blocks)
			add(settingBlock{kind: setBlockCard})
			top := form.height
			lines := a.ctx.Text.Wrap(refusal, width-3*setCardPad-wardIconPx, setTextMaxH)
			add(settingBlock{kind: setBlockLocked, lines: lines, h: int32(len(lines))*setLineH + 2*setCardPad - setGap})
			for _, item := range section.items {
				if item.s.Refusal == refusal {
					add(settingBlock{kind: setBlockLockedRow, item: item, h: setLockRowH})
					if item.s.Type == courtroom.SettingTable {
						for i, row := range settingTable(item.s.Value) {
							add(settingBlock{kind: setBlockTableRow, lines: row, h: setLockRowH, isFirst: i == 0})
						}
					}
				}
			}
			form.height += setGap
			form.blocks[card].h = form.height - top
			form.height += setCardGap
		}
	}
	if len(form.blocks) == 0 && len(state.sections) > 0 {
		add(settingBlock{kind: setBlockEmpty, h: setHeadH})
	}
	return form
}

func (a *App) addSettingRow(add func(settingBlock) *settingBlock, item settingItem, width int32, isFirst, tag bool) {
	textW := width - 2*setCardPad
	lowH := a.settingLowH(item, textW)
	if w := a.settingControlW(item.s); w > 0 {
		textW -= w + setPad
	}
	lines := a.ctx.Text.Wrap(item.s.Description, textW, setTextMaxH)
	h := 2*setCardPad + a.wardLineH() + setGap/2 + int32(len(lines))*setLineH
	if lowH > 0 {
		h += setGap + lowH
	}
	add(settingBlock{kind: setBlockRow, item: item, lines: lines, h: h, isFirst: isFirst, tag: tag, lowH: lowH})
}

func (a *App) drawSettingForm(r sdl.Rect) {
	c, state := a.ctx, &a.activeScreen().srvSettings
	if len(state.sections) == 0 {
		c.Text.Label(r.X+setPad, r.Y+setPad, "Waiting for the server…", wcDim)
		return
	}
	form := a.settingFormFor(min(r.W-2*setPad, setFormMaxW))
	state.scroll = a.toolScroll(uikit.ID("srvsettings"), r, state.scroll, form.height+setGap)
	clipPrev := c.Draw.PushClip(r)
	defer c.Draw.PopClip(clipPrev)
	for i := range form.blocks {
		b := &form.blocks[i]
		at := sdl.Rect{X: r.X + setPad, Y: r.Y + b.y - state.scroll, W: form.width, H: b.h}
		if at.Y+at.H < r.Y || at.Y > r.Y+r.H {
			continue
		}
		a.drawSettingBlock(b, at)
	}
}

func (a *App) drawSettingBlock(b *settingBlock, r sdl.Rect) {
	c, lh := a.ctx, a.wardLineH()
	switch b.kind {
	case setBlockHead:
		a.drawToolHead(r, settingSectionIcon(&b.section), settingSectionColor(&b.section), b.section.title, b.section.where)
	case setBlockNote:
		c.Draw.RoundRect(r, a.wardRad(wardRadRow), 1, mixColor(wcPanel, wcYellow, setNoteTint), mixColor(wcPanel, wcYellow, wardSelectedMix+setNoteTint))
		c.Text.LabelClipped(r.X+setCardPad, r.Y+(r.H-lh)/2, r.W-2*setCardPad, b.lines[0], wcYellow)
	case setBlockCard:
		c.Draw.RoundRect(r, a.wardRad(wardRadCard), 1, wcCard, wcLine)
	case setBlockRow:
		a.drawSettingRow(b, r)
	case setBlockLocked:
		c.Draw.Icon(uikit.IconLock, sdl.Rect{X: r.X + setCardPad, Y: r.Y + setCardPad - wardOutline, W: wardIconPx, H: wardIconPx}, wcDim)
		for i, line := range b.lines {
			c.Text.Label(r.X+setCardPad+wardIconPx+setGap, r.Y+setCardPad+int32(i)*setLineH, line, wcDim)
		}
	case setBlockLockedRow:
		a.drawLockedSetting(b.item, r)
	case setBlockTableRow:
		a.drawSettingTableRow(b, r)
	case setBlockEmpty:
		c.Text.Label(r.X, r.Y+setPad, "No setting matches your search.", wcDim)
	}
}

// drawToolHead draws the head of a section: its icon, its title and a line below.
func (a *App) drawToolHead(r sdl.Rect, icon uikit.Icon, col sdl.Color, title, below string) {
	c := a.ctx
	box := sdl.Rect{X: r.X, Y: r.Y + (r.H-setHeadIcon)/2, W: setHeadIcon, H: setHeadIcon}
	c.Draw.FillRound(box, a.wardRad(wardRadCard), mixColor(wcPanel, col, setHeadTint))
	c.Draw.Icon(icon, sdl.Rect{X: box.X + (box.W-setHeadMark)/2, Y: box.Y + (box.H-setHeadMark)/2, W: setHeadMark, H: setHeadMark}, col)
	x := box.X + box.W + setGap + setGap/2
	c.Text.Heading(x, box.Y-wardOutline, title, wcText)
	c.Text.LabelClipped(x, box.Y+box.H-a.wardLineH(), r.W, below, wcDim)
}

// toolScroll moves the content of r with the wheel and the bar at its right, and returns the new offset.
func (a *App) toolScroll(id uikit.WidgetID, r sdl.Rect, scroll, height int32) int32 {
	c := a.ctx
	if !c.Input.Ctrl() && c.Dropdowns.Open() == uikit.NoWidget {
		scroll -= c.Input.WheelIn(r) * uikit.ScrollStepPx
	}
	c.Draw.SetBareBox(true)
	defer c.Draw.SetBareBox(false)
	return c.Widgets.VScrollbar(id, sdl.Rect{X: r.X + r.W - uikit.ScrollBarW, Y: r.Y, W: uikit.ScrollBarW, H: r.H}, scroll, height, r.H)
}

func (a *App) drawSettingTableRow(b *settingBlock, r sdl.Rect) {
	c := a.ctx
	x := r.X + setCardPad + wardIconPx + setGap
	w := r.X + r.W - setCardPad - x
	cellW, ink := w/int32(len(b.lines)), wcSoft
	if b.isFirst {
		ink = wcDim
	}
	for i, cell := range b.lines {
		c.Text.LabelClipped(x+int32(i)*cellW, r.Y+(r.H-a.wardLineH())/2, cellW-setGap, cell, ink)
	}
	c.Draw.Fill(sdl.Rect{X: x, Y: r.Y + r.H - 1, W: w, H: 1}, wcLine)
}

func (a *App) drawLockedSetting(item settingItem, r sdl.Rect) {
	c, y := a.ctx, r.Y+(r.H-a.wardLineH())/2
	x := r.X + setCardPad + wardIconPx + setGap
	titleW := c.Text.Width(item.s.Title)
	c.Text.Label(x, y, item.s.Title, wcSoft)
	c.Tips.Tooltip(r, item.s.Description)
	if item.s.Type == courtroom.SettingTable && settingTable(item.s.Value) != nil {
		return
	}
	text, right := settingText(item.s), r.X+r.W-setCardPad
	room := right - x - titleW - setPad
	c.Text.LabelClipped(right-min(c.Text.Width(text), room), y, room, text, wcDim)
}

func (a *App) drawSettingRow(b *settingBlock, r sdl.Rect) {
	c, s, lh := a.ctx, b.item.s, a.wardLineH()
	draft, typed := a.settingDraft(b.item)
	if !b.isFirst {
		c.Draw.Fill(sdl.Rect{X: r.X + setCardPad, Y: r.Y, W: r.W - 2*setCardPad, H: 1}, wcLine)
	}
	if typed {
		c.Draw.FillRound(sdl.Rect{X: r.X + setGap/2, Y: r.Y + setCardPad, W: setDraftRail, H: r.H - 2*setCardPad}, setDraftRail/2, a.ward.accent)
	}
	x, y, controlW := r.X+setCardPad, r.Y+setCardPad, a.settingControlW(s)
	textW := r.W - 2*setCardPad
	if controlW > 0 {
		textW -= controlW + setPad
	}
	c.Text.LabelClippedFont(c.Fonts.ChromeFace(), x, y, textW, s.Title, wcText, true)
	titleW, _ := c.Text.FontWidth(c.Fonts.ChromeFace(), s.Title, true)
	after := x + titleW + setGap
	saved, message := a.settingNews(b.item)
	switch {
	case saved:
		badge := sdl.Rect{X: after, Y: y + (lh-setBadge)/2, W: setBadge, H: setBadge}
		c.Draw.FillRound(badge, setBadge/2, mixColor(wcCard, wcGreen, wardSelectedMix))
		c.Draw.Icon(uikit.IconCheck, sdl.Rect{X: badge.X + (setBadge-setBadgeMark)/2, Y: badge.Y + (setBadge-setBadgeMark)/2, W: setBadgeMark, H: setBadgeMark}, wcGreen)
		c.Text.LabelClipped(after+setBadge+setGap/2, y, x+textW-after-setBadge, "Saved", wcGreen)
	case b.tag:
		c.Text.LabelClipped(after, y, x+textW-after, "after a restart", wcYellow)
	}
	if typed {
		if problem := settingProblem(s, draft); problem != "" {
			message = problem
		}
	}
	y += lh + setGap/2
	if message != "" {
		c.Text.LabelClipped(x, y, textW, message, wcDangerSoft)
		c.Tips.Tooltip(sdl.Rect{X: x, Y: y, W: textW, H: setLineH}, message)
	} else {
		for i, line := range b.lines {
			c.Text.Label(x, y+int32(i)*setLineH, line, wcDim)
		}
	}
	topH := r.H
	if b.lowH > 0 {
		a.drawSettingLow(b.item, draft, sdl.Rect{X: x, Y: r.Y + r.H - setCardPad - b.lowH, W: r.W - 2*setCardPad, H: b.lowH})
		topH -= b.lowH + setGap
	}
	if controlW > 0 {
		a.drawSettingControl(b.item, draft, r.X+r.W-setCardPad-controlW, r.Y+topH/2, controlW)
	}
}

// drawSettingBar is the bar at the bottom: what is not saved yet, and the buttons for it.
func (a *App) drawSettingBar(r sdl.Rect) {
	c, lh := a.ctx, a.wardLineH()
	c.Draw.Fill(r, wcDrawer)
	c.Draw.Fill(sdl.Rect{X: r.X, Y: r.Y, W: r.W, H: 1}, wcLine)
	x, right := r.X+setPad, r.X+r.W-setPad
	items, allFine := a.settingDrafts()
	if len(items) == 0 {
		c.Text.LabelClipped(x, r.Y+(r.H-lh)/2, right-x, "Switches and choices change at once. What you type waits here until you save it.", wcDim)
		return
	}
	look, label := wbPrimary, "Save"
	if len(items) > 1 {
		label = "Save all"
	}
	if !allFine {
		look = wbDisabled
	}
	b := sdl.Rect{X: right - a.wardButtonW(label) - setGap, Y: r.Y + (r.H-wardBtnH)/2, W: a.wardButtonW(label) + setGap, H: wardBtnH}
	if a.wardButton(uikit.ID("App.drawSettingBar/wardButton"), b, label, look) {
		a.saveSettingDrafts()
		c.Focus.Blur()
	}
	b.W = a.wardButtonW("Undo")
	b.X -= b.W + setGap
	if a.wardButton(uikit.ID("App.drawSettingBar/wardButton/Undo"), b, "Undo", wbGhost) {
		a.undoSettingDrafts()
	}
	text, names := "1 change is not saved", items[0].s.Title
	if len(items) > 1 {
		text = strconv.Itoa(len(items)) + " changes are not saved"
		for _, item := range items[1:] {
			names += ", " + item.s.Title
		}
	}
	c.Text.LabelClippedFont(c.Fonts.ChromeFace(), x, r.Y+r.H/2-lh+wardRowGap, b.X-x-setGap, text, wcText, true)
	c.Text.LabelClipped(x, r.Y+r.H/2+wardRowGap, b.X-x-setGap, names, wcDim)
}
