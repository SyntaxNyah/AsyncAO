package ui

// Painting and input for the Wardrobe window, in the approved mockup's look; the state and actions are in
// wardrobewin.go. Rounded shapes and line icons come from draw_shapes.go.

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/ui/wardrobe"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// Sizes, in logical pixels, taken from the mockup.
const (
	wardBannerH int32 = 46
	// wardTrackH is a pill group's inset track around its segments.
	wardTrackH     int32 = wardSegH + 3*wardOutline
	wardDrawerW    int32 = 200
	wardDrawerMinW int32 = 160
	// wardDrawerShare is the window share the drawer takes before it reaches its full width: a fifth.
	wardDrawerShare int32 = 5
	// wardNameMinW is the narrowest the bottom bar's name block gets before actions move into More.
	wardNameMinW int32 = 90
	// wardNickMinW is the narrowest the nickname field gets.
	wardNickMinW int32 = 100
	wardRowH     int32 = 34
	wardRowGap   int32 = 2
	// wardMinCardPads is how many paddings a grid card's width keeps beside its icon: two each side.
	wardMinCardPads int32 = 4
	// wardOutlineBothSides is the outline's width on the left and the right of a card.
	wardOutlineBothSides int32 = 2 * wardOutline
	wardToolbarH         int32 = 50
	wardBarH             int32 = 52
	wardCardTextH        int32 = 18
	wardGroupHeadH       int32 = 34
	wardIconPx           int32 = 16
	wardToolBtn          int32 = 24
	wardSegH             int32 = 26
	wardSegPad           int32 = 10
	wardToggleW          int32 = 30
	wardBtnH             int32 = 30
	wardFieldH           int32 = 30
	wardCloseW           int32 = 70
	// wardTakeOffW is the X on the courtroom's Wardrobe button.
	wardTakeOffW   int32 = 20
	wardSearchW    int32 = 280
	wardSearchMinW int32 = 140
	wardSortW      int32 = 170
	// wardYouH is the drawer's own-character block without its take-off button.
	wardYouH int32 = iconCell + 2*wardPanelPad
	// wardSortArrowW is the room a sort segment keeps for its direction arrow.
	wardSortArrowW int32 = 14
	wardSwatch     int32 = 22
	wardChoice     int32 = 30
	wardCheckPx    int32 = 18
	wardCheckIcon  int32 = 10
	wardDotPx      int32 = 8
	wardPanelPad   int32 = 8
	wardFolderColW int32 = 160
	wardWornColW   int32 = 96
	wardMenuRowH   int32 = 28
	wardMenuW      int32 = 220
	wardAddW       int32 = 580
	wardAddH       int32 = 560
	wardAddTextH   int32 = 96
	wardAddRowH    int32 = 38
	wardNickFieldW int32 = 220
	wardTagPx      int32 = 12
	wardTagIcon    int32 = 8
	wardOutline    int32 = 2
	wardGhostOffX  int32 = 12
	wardGhostOffY  int32 = 8
	// Corner radii, applied through wardRad; badges use a.wardRad(wardRadBadge) directly and stay round.
	wardRadPanel int32 = 8
	wardRadCard  int32 = 8
	wardRadRow   int32 = 6
	wardRadBadge int32 = 4
	wardRadSeg   int32 = 5
	wardRadDlg   int32 = 10
	// wardSelectedTint / wardSelectedEdge mix a folder's colour into its open row's fill and outline, in percent.
	wardSelectedTint = 16
	wardSelectedEdge = 55
	// wardSelectedMix mixes the highlight colour into a selected card's fill, in percent.
	wardSelectedMix = 22
	// wardMadeHereTint mixes the check disc's green into the drawer, in percent.
	wardMadeHereTint = 16
	// wardDimAlpha covers a card while it is dragged.
	wardDimAlpha uint8 = 150
	// wardTakenAlpha greys out a taken character's icon; the word over it runs up the icon's diagonal.
	wardTakenAlpha uint8   = 190
	wardTakenAngle float64 = -45
	// Seconds in the last-worn steps.
	secondsPerMinute = 60
	secondsPerHour   = 60 * secondsPerMinute
	secondsPerDay    = 24 * secondsPerHour
	secondsPerWeek   = 7 * secondsPerDay
	wardPercent      = 100
)

// The mockup's palette.
var (
	wcPanel      = sdl.Color{R: 36, G: 36, B: 42, A: 255}
	wcDrawer     = sdl.Color{R: 31, G: 31, B: 36, A: 255}
	wcCard       = sdl.Color{R: 43, G: 43, B: 50, A: 255}
	wcHover      = sdl.Color{R: 46, G: 46, B: 53, A: 255}
	wcInset      = sdl.Color{R: 24, G: 24, B: 28, A: 255}
	wcLine       = sdl.Color{R: 52, G: 52, B: 60, A: 255}
	wcButton     = sdl.Color{R: 52, G: 52, B: 60, A: 255}
	wcText       = sdl.Color{R: 235, G: 235, B: 235, A: 255}
	wcSoft       = sdl.Color{R: 208, G: 208, B: 213, A: 255}
	wcDim        = sdl.Color{R: 160, G: 160, B: 166, A: 255}
	wcFaint      = sdl.Color{R: 102, G: 102, B: 108, A: 255}
	wcAccentInk  = sdl.Color{R: 16, G: 20, B: 28, A: 255}
	wcDanger     = sdl.Color{R: 235, G: 80, B: 80, A: 255}
	wcDangerSoft = sdl.Color{R: 240, G: 140, B: 140, A: 255}
	wcDangerLine = sdl.Color{R: 90, G: 52, B: 52, A: 255}
	wcDangerBg   = sdl.Color{R: 42, G: 34, B: 38, A: 255}
	wcGreen      = sdl.Color{R: 111, G: 217, B: 138, A: 255}
	wcYellow     = sdl.Color{R: 230, G: 195, B: 92, A: 255}
	wcYellowInk  = sdl.Color{R: 28, G: 24, B: 16, A: 255}
	wcTaken      = sdl.Color{R: 70, G: 70, B: 76, A: wardTakenAlpha}
	wcOverlay    = sdl.Color{R: 12, G: 12, B: 15, A: 184}
)

// mixColor blends pct percent of top over base, opaque.
func mixColor(base, top sdl.Color, pct int) sdl.Color {
	m := func(b, t uint8) uint8 { return uint8((int(b)*(wardPercent-pct) + int(t)*pct) / wardPercent) }
	return sdl.Color{R: m(base.R, top.R), G: m(base.G, top.G), B: m(base.B, top.B), A: base.A}
}

// wardrobeColor is a folder colour choice.
type wardrobeColor struct {
	id, name string
	col      sdl.Color
}

// wardrobeColors are the folder colours, in swatch order; the first is the default.
var wardrobeColors = [...]wardrobeColor{
	{"blue", "Blue", sdl.Color{R: 120, G: 170, B: 255, A: 255}},
	{"green", "Green", sdl.Color{R: 111, G: 217, B: 138, A: 255}},
	{"yellow", "Yellow", sdl.Color{R: 230, G: 195, B: 92, A: 255}},
	{"orange", "Orange", sdl.Color{R: 240, G: 160, B: 96, A: 255}},
	{"red", "Red", sdl.Color{R: 240, G: 140, B: 140, A: 255}},
	{"pink", "Pink", sdl.Color{R: 240, G: 140, B: 200, A: 255}},
	{"purple", "Purple", sdl.Color{R: 180, G: 156, B: 255, A: 255}},
	{"grey", "Grey", sdl.Color{R: 160, G: 160, B: 166, A: 255}},
}

// wardrobeIcons are the built-in folder icons, in picker order; the first is the default.
var wardrobeIcons = [...]struct {
	id, name string
	shape    uikit.Icon
}{
	{"folder", "Folder", uikit.IconFolder}, {"star", "Star", uikit.IconStar}, {"shield", "Shield", uikit.IconShield},
	{"scales", "Scales", uikit.IconScales}, {"person", "Person", uikit.IconPerson}, {"heart", "Heart", uikit.IconHeart},
}

// wardrobeReservedNames are the drawer's built-in rows; a folder can't take their names.
var wardrobeReservedNames = [...]string{"All favourites", "Unfiled"}

func wardrobeColorOf(id string) sdl.Color {
	for _, c := range wardrobeColors {
		if c.id == id {
			return c.col
		}
	}
	return wardrobeColors[0].col
}

func wardrobeIconShape(id string) uikit.Icon {
	for _, ic := range wardrobeIcons {
		if ic.id == id {
			return ic.shape
		}
	}
	return uikit.IconFolder
}

// wardrobeNameError is why name can't name a folder other than exceptID, or "" when it can.
func (a *App) wardrobeNameError(name, exceptID string) string {
	for _, r := range wardrobeReservedNames {
		if strings.EqualFold(strings.TrimSpace(name), r) {
			return "That name belongs to a built-in list."
		}
	}
	switch err := a.ward.store.CheckFolderName(name, exceptID); {
	case errors.Is(err, config.ErrWardrobeNameEmpty):
		return "Give the folder a name."
	case errors.Is(err, config.ErrWardrobeNameTaken):
		return "You already have a folder with that name."
	}
	return ""
}

// Button looks.
const (
	wbNormal = iota
	wbPrimary
	wbGhost
	wbDanger
	wbDangerSolid
	wbDisabled
)

// wardButton draws a rounded button and reports a click; a disabled one never reports.
func (a *App) wardButton(id uikit.WidgetID, r sdl.Rect, label string, look int) bool {
	c := a.ctx
	hover := c.Input.Hovering(r) && look != wbDisabled
	fill, edge, ink := wcButton, uikit.ColLineHi, wcText
	switch look {
	case wbPrimary:
		fill, edge, ink = a.ward.accent, a.ward.accent, wcAccentInk
	case wbGhost:
		fill, edge, ink = wcPanel, uikit.ColLineHi, wcSoft
	case wbDanger:
		fill, edge, ink = wcPanel, wcDangerLine, wcDangerSoft
	case wbDangerSolid:
		fill, edge, ink = wcDanger, wcDanger, wcText
	case wbDisabled:
		fill, edge, ink = wcButton, wcButton, wcFaint
	}
	if hover {
		fill = mixColor(fill, wcText, wardHoverMix)
	}
	c.Draw.RoundRect(r, a.wardRad(wardRadRow), 1, fill, edge)
	if label != "" {
		c.Text.LabelClipped(r.X+(r.W-min(c.Text.Width(label), r.W))/2, r.Y+(r.H-a.wardLineH())/2, r.W, label, ink)
	}
	return look != wbDisabled && c.Input.Pressable(id.With("r"), r, uikit.PressOpts{}).Clicked
}

// wardLineH is the line height of the face the Wardrobe draws with: its own panel font when one is set.
func (a *App) wardLineH() int32 {
	if f := a.ctx.Fonts.ChromeFace(); f != nil {
		return int32(f.Height())
	}
	return a.fontLineH()
}

// wardHoverMix lightens a hovered button, in percent.
const wardHoverMix = 8

// wardButtonW is a label's button width.
func (a *App) wardButtonW(label string) int32 { return a.ctx.Text.Width(label) + 2*wardSegPad }

// wardSegment draws one segment of a pill group and reports a click; a disabled one never reports.
func (a *App) wardSegment(id uikit.WidgetID, r sdl.Rect, label string, on, enabled bool) bool {
	c := a.ctx
	ink := wcSoft
	switch {
	case !enabled:
		ink = wcFaint
	case on:
		c.Draw.FillRound(r, a.wardRad(wardRadSeg), a.ward.accent)
		ink = wcAccentInk
	case c.Input.Hovering(r):
		c.Draw.FillRound(r, a.wardRad(wardRadSeg), wcLine)
	}
	if label != "" {
		c.Text.Label(r.X+(r.W-c.Text.Width(label))/2, r.Y+(r.H-a.wardLineH())/2, label, ink)
	}
	return enabled && c.Input.Pressable(id.With("r"), r, uikit.PressOpts{}).Clicked
}

// wardPillGroup draws the inset track a run of segments sits in; inner is the segments' area.
func (a *App) wardPillGroup(outer sdl.Rect) {
	a.ctx.Draw.RoundRect(outer, a.wardRad(wardRadPanel), 1, wcInset, wcLine)
}

// wardField is a rounded text field: the kit's field without its frame, inside a box that turns blue while focused.
func (a *App) wardField(id uikit.WidgetID, r sdl.Rect, value, placeholder string) (string, bool) {
	c := a.ctx
	edge := uikit.ColLineHi
	if c.Focus.ID() == id {
		edge = a.ward.accent
	}
	c.Draw.RoundRect(r, a.wardRad(wardRadRow), 1, wcInset, edge)
	return c.Fields.TextFieldBare(id, sdl.Rect{X: r.X + wardRowGap, Y: r.Y + (r.H-fieldH)/2, W: r.W - 2*wardRowGap, H: fieldH}, value, placeholder)
}

// drawWardrobePanel draws the whole Wardrobe, as a window over the courtroom or as the character select screen.
func (a *App) drawWardrobePanel(w, h int32) {
	c := a.ctx
	ward := &a.ward
	chromeH := a.topChromeH()
	panel := sdl.Rect{Y: chromeH, W: w, H: h - chromeH}
	closable := c.Layers.IsOpen(wardrobeLayerID) || a.wardrobeInnerOpen()
	scoped := false
	if closable {
		if _, closed := c.Layers.TakeClosed(wardrobeLayerID); closed {
			a.closeWardrobeTop()
			if a.ward.windowed || a.wardrobeInnerOpen() {
				a.openWardrobeMainLayer()
			}
			return
		}
		scoped = c.Layers.Begin(wardrobeLayerID, panel)
		if !scoped {
			return
		}
		defer c.Layers.End()
	}
	defer c.Fonts.PopPanel(c.Fonts.PushPanel(a.elemChromeFont(uikit.ElemWardrobe, uikit.DefaultScalePct)))
	ward.iconPx = int32(a.d.Prefs.Load().WardrobeIconPx())
	ward.padPx = int32(a.d.Prefs.Load().WardrobePadPx)
	ward.nameAbove = a.d.Prefs.Load().WardrobeNameAbove
	rgb := a.d.Prefs.Load().WardrobeAccentRGB()
	ward.accent = sdl.Color{R: uint8(rgb >> 16), G: uint8(rgb >> 8), B: uint8(rgb), A: 255}
	ward.selected = mixColor(wcPanel, ward.accent, wardSelectedMix)
	if a.charSelectReady() {
		a.fetchWardrobeServerList()
	}
	a.pollPreviewEmotes()
	worn := ""
	if a.activeState().room != nil {
		worn = a.wornIniswap()
	}
	if worn != ward.worn {
		ward.worn, ward.wearNote = worn, "Wearing "+worn
	}
	a.refreshWardrobeView()
	a.updateWardrobeDrag()
	c.Draw.Fill(panel, wcPanel)
	if _, closed := c.Layers.TakeClosed(wardrobeAddLayerID); closed {
		a.closeWardrobeOverlay(wardrobeAddLayerID)
		return
	}
	if _, closed := c.Layers.TakeClosed(wardrobeMoreLayerID); closed {
		a.closeWardrobeOverlay(wardrobeMoreLayerID)
		return
	}
	if _, closed := c.Layers.TakeClosed(wardrobeMoveLayerID); closed {
		a.closeWardrobeOverlay(wardrobeMoveLayerID)
		return
	}
	overlayID := uikit.NoWidget
	switch {
	case c.Layers.IsOpen(wardrobeAddLayerID):
		overlayID = wardrobeAddLayerID
	case c.Layers.IsOpen(wardrobeMoreLayerID):
		overlayID = wardrobeMoreLayerID
	case c.Layers.IsOpen(wardrobeMoveLayerID):
		overlayID = wardrobeMoveLayerID
	}
	overlay := overlayID != uikit.NoWidget
	if a.drawWardrobeBanner(panel) {
		return
	}
	body := sdl.Rect{X: panel.X, Y: panel.Y + wardBannerH, W: panel.W, H: panel.H - wardBannerH}
	c.Draw.Fill(sdl.Rect{X: body.X, Y: body.Y, W: body.W, H: 1}, wcLine)
	drawerW := min(max(body.W/wardDrawerShare, wardDrawerMinW), wardDrawerW) // narrower on small windows
	a.drawWardrobeDrawer(sdl.Rect{X: body.X, Y: body.Y + 1, W: drawerW, H: body.H - 1})
	content := sdl.Rect{X: body.X + drawerW, Y: body.Y + 1, W: body.W - drawerW, H: body.H - 1}
	a.drawWardrobeContent(content)
	if overlay {
		if !c.Layers.Begin(overlayID, panel) {
			return
		}
		switch overlayID {
		case wardrobeAddLayerID:
			a.drawWardrobeAdd(panel)
		case wardrobeMoreLayerID:
			a.drawWardrobeMoreMenu()
		default:
			a.drawWardrobeMoveMenu(content)
		}
		c.Layers.End()
	}
	a.finishWardrobeDrag()
	if ward.dragging && ward.dragID != "" {
		label := ward.dragID
		if ward.dragKind == wardDragFolder {
			label = a.wardrobeFolderName(ward.dragID)
		}
		x, y, _, _, ok := c.Input.Drag(a.wardrobeDragID())
		if ok {
			g := sdl.Rect{X: x + wardGhostOffX, Y: y + wardGhostOffY, W: c.Text.Width(label) + 2*wardPanelPad + wardPanelPad, H: wardMenuRowH}
			c.Draw.RoundRect(g, a.wardRad(wardRadRow), 1, wcInset, a.ward.accent)
			c.Text.Label(g.X+wardPanelPad, g.Y+(g.H-a.wardLineH())/2, label, a.ward.accent)
		}
	}
	if a.previewBase != "" {
		a.drawSpritePreview(w, h, "")
		a.closeSpritePreviewOnLeave()
	}
}

// drawWardrobeBanner draws the title row and reports whether one of its buttons left the Wardrobe.
func (a *App) drawWardrobeBanner(panel sdl.Rect) bool {
	c := a.ctx
	ward := &a.ward
	right := panel.X + panel.W - pad
	midY := panel.Y + wardBannerH/2
	button := func(label string, look int) bool {
		r := sdl.Rect{X: right - a.wardButtonW(label), Y: midY - wardBtnH/2, W: a.wardButtonW(label), H: wardBtnH}
		right = r.X - wardPanelPad
		return a.wardButton(uikit.ID("App.drawWardrobeBanner/wardButton").With(label), r, label, look)
	}
	// Without a courtroom to go back to, character select can only be left by picking, spectating or disconnecting.
	if (c.Layers.IsOpen(wardrobeLayerID) || a.activeState().room != nil) && button("Close", wbNormal) {
		a.closeWardrobe()
		return true
	}
	// Grid / List.
	togTrack := sdl.Rect{X: right - 2*wardToggleW - 3*wardOutline, Y: midY - wardTrackH/2, W: 2*wardToggleW + 3*wardOutline, H: wardTrackH}
	right = togTrack.X - wardPanelPad
	a.wardPillGroup(togTrack)
	gridR := sdl.Rect{X: togTrack.X + wardOutline, Y: midY - wardSegH/2, W: wardToggleW, H: wardSegH}
	listR := sdl.Rect{X: gridR.X + wardToggleW + wardOutline, Y: gridR.Y, W: wardToggleW, H: wardSegH}
	if a.wardIconSegment(gridR, uikit.IconGrid, !ward.listView) {
		ward.listView = false
	}
	c.Tips.Tooltip(gridR, "Grid view")
	if a.wardIconSegment(listR, uikit.IconList, ward.listView) {
		ward.listView = true
	}
	c.Tips.Tooltip(listR, "List view")
	if button("Disconnect", wbDanger) {
		a.requestDisconnect()
		return true
	}
	if a.charSelectReady() && (a.activeState().room == nil || a.myCharName() != "") && button("Spectate", wbNormal) {
		a.closeWardrobe()
		a.spectate()
		return true
	}
	if button("Privacy", wbNormal) {
		a.prevScreen = a.screen
		a.openHelp(1)
		return true
	}
	x := panel.X + pad + wardPanelPad
	textY := midY - a.wardLineH()/2
	if warning := a.toast.Line(time.Now()); warning != "" {
		c.Text.LabelClipped(x, textY, right-x, warning, wcYellow)
		return false
	}
	name := a.activeState().serverName
	if name == "" {
		name = "this server"
	}
	const lead = "THE WARDROBE FOR"
	c.Text.LabelClipped(x, textY, right-x, lead, wcDim)
	x += c.Text.Width(lead) + wardPanelPad
	if x < right {
		c.Text.LabelClippedFont(c.Fonts.ChromeFace(), x, textY, right-x, name, wcText, true)
	}
	return false
}

// drawWardrobeYou is the top of the drawer: who we are, what we wear, and the button that takes it off. It returns the
// y below it.
func (a *App) drawWardrobeYou(r sdl.Rect) int32 {
	c := a.ctx
	ward := &a.ward
	own := a.myCharName()
	name, note := own, "Your character"
	switch {
	case ward.worn != "" && own != "":
		note = ward.wearNote
	case ward.worn != "":
		name, note = ward.worn, "Worn while spectating"
	case own != "":
	case a.activeState().room != nil:
		name, note = "Spectating", "Pick a character to play"
	default:
		name, note = "No character yet", "Pick one to join in"
	}
	x := r.X + wardPanelPad + wardPanelPad/2
	textX := x
	shown := ward.worn
	if shown == "" {
		shown = own
	}
	if shown != "" {
		if shown != ward.youFor {
			ward.youFor, ward.youPages, ward.youAsk = shown, nil, nil
		}
		a.drawWardrobeCharIcon(&ward.youPages, &ward.youPagesGen, &ward.youAsk, 1, 0, shown, sdl.Rect{X: x, Y: r.Y + wardPanelPad, W: iconCell, H: iconCell})
		textX += iconCell + wardPanelPad
	}
	textW := r.X + r.W - wardPanelPad - textX
	names, notes := ward.youName.fit(c, name, textW, wardNameLines), ward.youNote.fit(c, note, textW, wardNameLines)
	lh := a.wardLineH()
	textH := int32(0)
	for i := range wardNameLines {
		if names[i] != "" {
			textH += lh
		}
		if notes[i] != "" {
			textH += lh
		}
	}
	y := r.Y + max((wardYouH-textH)/2, 0)
	for _, l := range names {
		if l != "" {
			c.Text.Label(textX, y, l, wcText)
			y += lh
		}
	}
	for _, l := range notes {
		if l != "" {
			c.Text.Label(textX, y, l, wcDim)
			y += lh
		}
	}
	bottom := max(r.Y+wardYouH, y)
	if ward.worn != "" {
		b := sdl.Rect{X: x, Y: bottom, W: r.W - 3*wardPanelPad, H: wardBtnH}
		if a.wardButton(uikit.ID("App.drawWardrobeYou/wardButton/Take off iniswap"), b, "Take off iniswap", wbPrimary) {
			a.takeOffIniswap()
		}
		if c.Input.Hovering(b) {
			c.Tips.Tooltip(b, a.takeOffTip(ward.worn))
		}
		bottom = b.Y + b.H + wardPanelPad
	}
	c.Draw.Fill(sdl.Rect{X: r.X, Y: bottom, W: r.W, H: 1}, wcLine)
	return bottom + 1
}

// takeOffTip says what taking the worn iniswap off does.
func (a *App) takeOffTip(worn string) string {
	if own := a.myCharName(); own != "" {
		return "You're wearing " + worn + ". Go back to " + own + "."
	}
	return "You're wearing " + worn + ". Take it off."
}

// courtWardrobeButton draws the courtroom's Wardrobe button. While an iniswap is worn its right end is an X that takes
// it off; the two share r, so the rest of the row stays put.
func (a *App) courtWardrobeButton(id uikit.WidgetID, r sdl.Rect) {
	c := a.ctx
	if worn := a.wornIniswap(); worn != "" {
		offR := sdl.Rect{X: r.X + r.W - wardTakeOffW, Y: r.Y, W: wardTakeOffW, H: r.H}
		r.W -= wardTakeOffW
		if c.Widgets.ButtonCol(id.With("X"), offR, "X", uikit.ColPanel, uikit.ColPanelHi, uikit.ColDanger, uikit.ColDanger) {
			a.takeOffIniswap()
		}
		if c.Input.Hovering(offR) {
			c.Tips.Tooltip(offR, a.takeOffTip(worn))
		}
	}
	if c.Widgets.Button(id.With("Wardrobe"), r, "Wardrobe") {
		a.openWardrobe()
	}
	c.Draw.Border(r, uikit.ColAccent)
	c.Tips.Tooltip(r, "Wardrobe: pick a character, wear an iniswap, or use your saved ones")
}

// wardIconSegment is a segment showing an icon instead of a label.
func (a *App) wardIconSegment(r sdl.Rect, icon uikit.Icon, on bool) bool {
	c := a.ctx
	hit := a.wardSegment(uikit.ID("App.wardIconSegment/wardSegment").At(int(icon)), r, "", on, true)
	ink := wcDim
	if on {
		ink = wcText
		c.Draw.FillRound(r, a.wardRad(wardRadSeg), wcLine)
	}
	c.Draw.Icon(icon, sdl.Rect{X: r.X + (r.W-wardIconPx)/2, Y: r.Y + (r.H-wardIconPx)/2, W: wardIconPx, H: wardIconPx}, ink)
	return hit
}

func (a *App) setWardrobeSource(s wardrobe.Source) {
	ward := &a.ward
	if ward.source == s {
		return
	}
	ward.source, ward.sel, ward.scroll = s, "", 0
	ward.confirmRemove, ward.nickOpen = false, false
	a.closeWardrobeMoveLayer()
	if s != wardrobe.SourceUser && ward.sort != wardrobe.SortName { // a server list has only its own order and by name
		ward.sort, ward.reverse = wardrobe.SortCustom, false
	}
}

// pickWardrobeSort switches to sort s, or flips the direction when s is already the sort; the saved custom order is
// never changed, so Custom brings it back.
func (a *App) pickWardrobeSort(s wardrobe.Sort) {
	ward := &a.ward
	if ward.sort == s {
		ward.reverse = !ward.reverse
	} else {
		ward.sort, ward.reverse = s, false
	}
	ward.scroll = 0
}

// wardSortArrow is the direction arrow's icon: up for a sort's own order, down for reversed.
func (a *App) wardSortArrow() uikit.Icon {
	if a.ward.reverse {
		return uikit.IconArrowDown
	}
	return uikit.IconArrowUp
}

// drawWardrobeFolderIcon paints a folder's image, else its icon in its colour.
func (a *App) drawWardrobeFolderIcon(f config.WardrobeFolder, r sdl.Rect) {
	c := a.ctx
	if page, ok := a.wardrobeImagePage(f.Image); ok {
		c.Draw.Texture(page.Frames[0], r)
		return
	}
	c.Draw.Icon(wardrobeIconShape(f.Icon), r, wardrobeColorOf(f.Color))
}

// wardrobeDrawerRow is one drawer row: a folder, or a built-in list.
type wardrobeDrawerRow struct {
	head     string // the section heading above this row, or ""
	source   wardrobe.Source
	folder   config.WardrobeFolder
	builtin  bool
	dropOK   bool // a dragged character can be filed here
	count    int
	countS   string
	madeHere bool
}

func (a *App) wardrobeDrawerRows() []wardrobeDrawerRow {
	ward := &a.ward
	characters := 0
	if a.charSelectReady() {
		characters = len(a.activeState().sess.Chars)
	}
	rows := []wardrobeDrawerRow{
		{head: "THIS SERVER", source: wardrobe.SourceCharacters, folder: config.WardrobeFolder{Name: "Characters", Icon: "person", Color: "blue"}, builtin: true, count: characters},
		{source: wardrobe.SourceIniswaps, folder: config.WardrobeFolder{Name: "Iniswaps", Icon: "folder", Color: "grey"}, builtin: true, count: len(ward.serverList)},
	}
	counts := map[string]int{}
	for _, e := range ward.entries {
		if len(e.Folders) == 0 {
			counts[wardrobe.Unfiled]++
		}
		for _, f := range e.Folders {
			counts[f]++
		}
	}
	rows = append(rows, wardrobeDrawerRow{head: "MY FOLDERS", folder: config.WardrobeFolder{ID: wardrobe.AllFolders, Name: "All favourites", Icon: "star", Color: "yellow"}, builtin: true, count: len(ward.entries)})
	for _, f := range ward.folders {
		rows = append(rows, wardrobeDrawerRow{folder: f, dropOK: true, count: counts[f.ID], madeHere: f.Server != "" && f.Server == a.activeState().serverKey})
	}
	rows = append(rows, wardrobeDrawerRow{folder: config.WardrobeFolder{ID: wardrobe.Unfiled, Name: "Unfiled", Icon: "folder", Color: "grey"}, builtin: true, dropOK: true, count: counts[wardrobe.Unfiled]})
	for i := range rows {
		rows[i].countS = strconv.Itoa(rows[i].count)
	}
	return rows
}

// drawWardrobeDrawer is the folder list on the left.
func (a *App) drawWardrobeDrawer(r sdl.Rect) {
	c := a.ctx
	ward := &a.ward
	c.Draw.Fill(r, wcDrawer)
	c.Draw.Fill(sdl.Rect{X: r.X + r.W - 1, Y: r.Y, W: 1, H: r.H}, wcLine)
	listTop := a.drawWardrobeYou(sdl.Rect{X: r.X, Y: r.Y, W: r.W - 1})
	footH := wardBtnH + 3*wardPanelPad
	if ward.creating {
		footH = wardFieldH + a.wardLineH() + 4*wardPanelPad + wardBtnH
	}
	if ward.store == nil {
		footH = 0 // no folders to add to yet
	}
	listR := sdl.Rect{X: r.X, Y: listTop, W: r.W - 1, H: r.Y + r.H - footH - listTop}
	ward.drawerScroll = max(ward.drawerScroll-c.Input.WheelIn(listR)*uikit.ScrollStepPx, 0)
	prev := c.Draw.PushClip(listR)
	y := listR.Y - ward.drawerScroll
	for _, row := range ward.rows {
		if row.head != "" {
			c.Text.Label(r.X+2*wardPanelPad, y+wardPanelPad+wardRowGap, row.head, wcDim)
			y += a.wardLineH() + 2*wardPanelPad
		}
		y = a.drawWardrobeDrawerRow(uikit.ID("App.drawWardrobeDrawer/drawWardrobeDrawerRow"), row, sdl.Rect{X: r.X + wardPanelPad, Y: y, W: r.W - 2*wardPanelPad - 1, H: wardRowH}) + wardRowGap
	}
	c.Draw.PopClip(prev)
	if over := y + ward.drawerScroll - listR.Y - listR.H; ward.drawerScroll > max(over, 0) {
		ward.drawerScroll = max(over, 0)
	}
	if ward.store == nil {
		return
	}
	c.Draw.Fill(sdl.Rect{X: r.X, Y: r.Y + r.H - footH, W: r.W - 1, H: 1}, wcLine)
	foot := sdl.Rect{X: r.X + wardPanelPad + wardPanelPad/2, Y: r.Y + r.H - footH + wardPanelPad + wardPanelPad/2, W: r.W - 3*wardPanelPad - 1, H: footH - 2*wardPanelPad}
	a.drawWardrobeNewFolder(foot)
}

// drawWardrobeDrawerRow draws one row and any editor open under it, returning the y below them.
func (a *App) drawWardrobeDrawerRow(id uikit.WidgetID, row wardrobeDrawerRow, r sdl.Rect) int32 {
	c := a.ctx
	ward := &a.ward
	f := row.folder
	if ward.renaming == f.ID && !row.builtin {
		return a.drawWardrobeRename(f, r)
	}
	col := wardrobeColorOf(f.Color)
	active := ward.source == row.source && (row.source != wardrobe.SourceUser || ward.folder == f.ID)
	hover := c.Input.Hovering(r)
	canDrop := (ward.dragKind == wardDragChar && row.dropOK) || (ward.dragKind == wardDragFolder && !row.builtin && ward.dragID != f.ID)
	dropping := canDrop && a.offerWardrobeDrop(r, wardDragFolder, f.ID)
	switch {
	case dropping:
		c.Draw.RoundRect(r, a.wardRad(wardRadRow), wardOutline, mixColor(wcDrawer, col, wardSelectedTint), col)
	case active:
		c.Draw.RoundRect(r, a.wardRad(wardRadRow), 1, mixColor(wcDrawer, col, wardSelectedTint), mixColor(wcDrawer, col, wardSelectedEdge))
	case hover && !(ward.dragging && ward.dragKind == wardDragFolder && ward.dragID == f.ID):
		c.Draw.FillRound(r, a.wardRad(wardRadRow), wcHover)
	}
	if ward.dragging && ward.dragKind == wardDragFolder && ward.dragID == f.ID {
		c.Draw.FillRound(r, a.wardRad(wardRadRow), sdl.Color{R: wcDrawer.R, G: wcDrawer.G, B: wcDrawer.B, A: wardDimAlpha})
	}
	if !row.builtin && hover && c.Input.Dropped() != "" {
		a.importWardrobeImage(f.ID, c.Input.Dropped())
		c.Input.TakeDrop()
	}
	icon := sdl.Rect{X: r.X + wardPanelPad + wardOutline, Y: r.Y + (r.H-wardIconPx)/2, W: wardIconPx, H: wardIconPx}
	a.drawWardrobeFolderIcon(f, icon)
	textX := icon.X + icon.W + wardPanelPad + wardOutline
	right := r.X + r.W - wardPanelPad - wardOutline
	tools := !row.builtin && hover && !ward.dragging
	if tools {
		right -= 2*wardToolBtn + wardPanelPad
	} else {
		right -= c.Text.Width(row.countS)
		c.Text.Label(right, r.Y+(r.H-a.wardLineH())/2, row.countS, wcDim)
		right -= wardPanelPad
	}
	if row.madeHere {
		right -= wardCheckPx
		chk := sdl.Rect{X: right, Y: r.Y + (r.H-wardCheckPx)/2, W: wardCheckPx, H: wardCheckPx}
		c.Draw.FillRound(chk, wardCheckPx/2, mixColor(wcDrawer, wcGreen, wardMadeHereTint))
		c.Draw.Icon(uikit.IconCheck, sdl.Rect{X: chk.X + (chk.W-wardCheckIcon)/2, Y: chk.Y + (chk.H-wardCheckIcon)/2, W: wardCheckIcon, H: wardCheckIcon}, wcGreen)
		c.Tips.Tooltip(chk, "Made on this server: its characters are known to load here")
		right -= wardPanelPad / 2
	}
	ink := wcSoft
	if active {
		ink = wcText
	}
	c.Text.LabelClipped(textX, r.Y+(r.H-a.wardLineH())/2, right-textX, f.Name, ink)
	toolsHit := tools && a.drawWardrobeRowTools(f, r)
	rowPress := c.Input.Pressable(id.At(int(row.source)).At(len(f.ID)).With(f.ID).At(len(f.Name)).With(f.Name).With("row"), r, uikit.PressOpts{})
	if toolsHit {
		return r.Y + r.H
	}
	if rowPress.Hover && !ward.dragging {
		switch {
		case !row.builtin && (c.Input.DoubleClicked() || (c.Focus.ID() == uikit.NoWidget && c.Input.Key() == sdl.K_F2)):
			ward.renaming, ward.renameText, ward.lookFor, ward.deleting = f.ID, f.Name, "", ""
			c.Focus.Request(uikit.ID("wardrename"))
		case rowPress.Clicked:
			a.setWardrobeSource(row.source)
			if row.source == wardrobe.SourceUser {
				ward.folder = f.ID
			}
			ward.sel, ward.scroll = "", 0
			ward.confirmRemove, ward.nickOpen = false, false
		}
		if !row.builtin && rowPress.Pressed && c.Input.Pressed() {
			a.startWardrobeDrag(wardDragFolder, f.ID)
		}
		if !row.builtin {
			c.Tips.Tooltip(r, "Double-click or F2 to rename · drag to reorder · drop an image here to use it as the icon")
		}
	}
	y := r.Y + r.H
	switch {
	case row.builtin:
	case ward.deleting == f.ID:
		y = a.drawWardrobeDeleteConfirm(f, row.count, sdl.Rect{X: r.X, Y: y + wardRowGap*2, W: r.W})
	case ward.lookFor == f.ID:
		y = a.drawWardrobeLookPanel(f, sdl.Rect{X: r.X, Y: y + wardRowGap*2, W: r.W})
	}
	return y
}

// drawWardrobeRowTools draws the edit and delete buttons on a hovered folder and reports a click on one.
func (a *App) drawWardrobeRowTools(f config.WardrobeFolder, r sdl.Rect) bool {
	c := a.ctx
	ward := &a.ward
	del := sdl.Rect{X: r.X + r.W - wardPanelPad/2 - wardToolBtn, Y: r.Y + (r.H-wardToolBtn)/2, W: wardToolBtn, H: wardToolBtn}
	edit := sdl.Rect{X: del.X - wardToolBtn - wardRowGap*2, Y: del.Y, W: wardToolBtn, H: wardToolBtn}
	iconIn := func(b sdl.Rect) sdl.Rect {
		return sdl.Rect{X: b.X + (b.W-wardCheckIcon-wardOutline)/2, Y: b.Y + (b.H-wardCheckIcon-wardOutline)/2, W: wardCheckIcon + wardOutline, H: wardCheckIcon + wardOutline}
	}
	editFill, delFill := wcButton, wcDangerBg
	if c.Input.Hovering(edit) {
		editFill = uikit.ColLineHi
	}
	if c.Input.Hovering(del) {
		delFill = wcDangerLine
	}
	c.Draw.RoundRect(edit, a.wardRad(wardRadSeg), 1, editFill, uikit.ColLineHi)
	c.Draw.Icon(uikit.IconPencil, iconIn(edit), wcSoft)
	c.Tips.Tooltip(edit, "Name, icon and colour")
	c.Draw.RoundRect(del, a.wardRad(wardRadSeg), 1, delFill, wcDangerLine)
	c.Draw.Icon(uikit.IconCross, iconIn(del), wcDangerSoft)
	c.Tips.Tooltip(del, "Delete folder")
	switch {
	case c.Input.Pressable(uikit.ID("App.drawWardrobeRowTools/edit").With(f.ID), edit, uikit.PressOpts{}).Clicked:
		if ward.lookFor == f.ID {
			ward.lookFor = ""
		} else {
			ward.lookFor, ward.lookName, ward.deleting, ward.renaming = f.ID, f.Name, "", ""
		}
		return true
	case c.Input.Pressable(uikit.ID("App.drawWardrobeRowTools/del").With(f.ID), del, uikit.PressOpts{}).Clicked:
		ward.deleting, ward.lookFor, ward.renaming = f.ID, "", ""
		return true
	}
	return false
}

// wardNameField is a folder-name field with its error line, Save/Create and Cancel; it reports ok or cancel.
func (a *App) wardNameField(id uikit.WidgetID, r sdl.Rect, text *string, exceptID, okLabel string) (bottom int32, ok, cancel bool) {
	c := a.ctx
	var enter bool
	*text, enter = a.wardField(id, sdl.Rect{X: r.X, Y: r.Y, W: r.W, H: wardFieldH}, *text, "Folder name")
	msg := a.wardrobeNameError(*text, exceptID)
	y := r.Y + wardFieldH + wardRowGap*2
	if msg != "" && strings.TrimSpace(*text) != "" {
		c.Text.LabelClipped(r.X, y, r.W, msg, wcDangerSoft)
		y += a.wardLineH() + wardRowGap
	}
	half := (r.W - wardRowGap*2) / 2
	look := wbPrimary
	if msg != "" {
		look = wbDisabled
	}
	okHit := a.wardButton(id.With("ok"), sdl.Rect{X: r.X, Y: y, W: half, H: wardBtnH - wardPanelPad/2}, okLabel, look)
	cancelHit := a.wardButton(id.With("cancel"), sdl.Rect{X: r.X + half + wardRowGap*2, Y: y, W: half, H: wardBtnH - wardPanelPad/2}, "Cancel", wbGhost)
	return y + wardBtnH, (okHit || enter) && msg == "", cancelHit
}

// drawWardrobeRename replaces a row with its name field while renaming.
func (a *App) drawWardrobeRename(f config.WardrobeFolder, r sdl.Rect) int32 {
	ward := &a.ward
	box := sdl.Rect{X: r.X, Y: r.Y, W: r.W, H: wardFieldH + wardBtnH + 3*wardPanelPad}
	a.ctx.Draw.RoundRect(box, a.wardRad(wardRadRow), 1, wcCard, uikit.ColLineHi)
	bottom, ok, cancel := a.wardNameField(uikit.ID("wardrename"), sdl.Rect{X: r.X + wardPanelPad, Y: r.Y + wardPanelPad, W: r.W - 2*wardPanelPad}, &ward.renameText, f.ID, "Save")
	switch {
	case ok:
		_ = ward.store.RenameFolder(f.ID, ward.renameText)
		ward.renaming = ""
	case cancel:
		ward.renaming = ""
	}
	return max(bottom, box.Y+box.H) + wardPanelPad/2
}

// drawWardrobeDeleteConfirm asks how to delete a folder, under its row.
func (a *App) drawWardrobeDeleteConfirm(f config.WardrobeFolder, count int, r sdl.Rect) int32 {
	c := a.ctx
	ward := &a.ward
	btnH := wardBtnH - wardPanelPad/2
	h := a.wardLineH() + 3*btnH + 5*wardPanelPad
	box := sdl.Rect{X: r.X + wardRowGap, Y: r.Y, W: r.W - 2*wardRowGap, H: h}
	c.Draw.RoundRect(box, a.wardRad(wardRadRow), 1, wcDangerBg, wcDangerLine)
	in := sdl.Rect{X: box.X + wardPanelPad + wardRowGap, Y: box.Y + wardPanelPad + wardRowGap, W: box.W - 2*wardPanelPad - 2*wardRowGap}
	c.Text.LabelClipped(in.X, in.Y, in.W, "Delete "+f.Name+"?", wcText)
	y := in.Y + a.wardLineH() + wardPanelPad
	withLabel := "Delete folder"
	if count > 0 {
		withLabel = "Delete with its " + strconv.Itoa(count) + " characters"
	}
	if a.wardButton(uikit.ID("App.drawWardrobeDeleteConfirm/wardButton"), sdl.Rect{X: in.X, Y: y, W: in.W, H: btnH}, withLabel, wbDangerSolid) {
		ward.store.DeleteFolder(f.ID, false)
		ward.deleting = ""
	}
	y += btnH + wardPanelPad/2 + 1
	if a.wardButton(uikit.ID("App.drawWardrobeDeleteConfirm/wardButton/Keep characters, move to Unfiled"), sdl.Rect{X: in.X, Y: y, W: in.W, H: btnH}, "Keep characters, move to Unfiled", wbNormal) {
		ward.store.DeleteFolder(f.ID, true)
		ward.deleting = ""
	}
	y += btnH + wardPanelPad/2 + 1
	if a.wardButton(uikit.ID("App.drawWardrobeDeleteConfirm/wardButton/Cancel"), sdl.Rect{X: in.X, Y: y, W: in.W, H: btnH}, "Cancel", wbGhost) {
		ward.deleting = ""
	}
	return box.Y + box.H + wardPanelPad
}

// drawWardrobeLookPanel edits a folder's name, icon and colour, under its row.
func (a *App) drawWardrobeLookPanel(f config.WardrobeFolder, r sdl.Rect) int32 {
	c := a.ctx
	ward := &a.ward
	lh := a.wardLineH()
	btnH := wardBtnH - wardPanelPad/2
	h := 3*lh + wardFieldH + wardChoice + wardSwatch + 2*btnH + 9*wardPanelPad
	box := sdl.Rect{X: r.X + wardRowGap, Y: r.Y, W: r.W - 2*wardRowGap, H: h}
	c.Draw.RoundRect(box, a.wardRad(wardRadRow), 1, wcCard, uikit.ColLineHi)
	in := sdl.Rect{X: box.X + wardPanelPad + wardRowGap, Y: box.Y + wardPanelPad + wardRowGap, W: box.W - 2*wardPanelPad - 2*wardRowGap}
	y := in.Y
	c.Text.Label(in.X, y, "NAME", wcDim)
	y += lh + wardRowGap
	var enter bool
	ward.lookName, enter = a.wardField(uikit.ID("wardlookname"), sdl.Rect{X: in.X, Y: y, W: in.W, H: wardFieldH}, ward.lookName, "Folder name")
	msg := a.wardrobeNameError(ward.lookName, f.ID)
	y += wardFieldH + wardPanelPad
	if msg != "" {
		c.Text.LabelClipped(in.X, y-wardPanelPad/2, in.W, msg, wcDangerSoft)
		y += lh
	}
	c.Text.Label(in.X, y, "ICON", wcDim)
	y += lh + wardRowGap
	x := in.X
	fcol := wardrobeColorOf(f.Color)
	for _, ic := range wardrobeIcons {
		b := sdl.Rect{X: x, Y: y, W: wardChoice, H: wardChoice}
		on := f.Image == "" && (f.Icon == ic.id || (f.Icon == "" && ic.id == wardrobeIcons[0].id))
		switch {
		case on:
			c.Draw.RoundRect(b, a.wardRad(wardRadSeg), wardOutline, mixColor(wcCard, fcol, wardSelectedTint), fcol)
		case c.Input.Hovering(b):
			c.Draw.RoundRect(b, a.wardRad(wardRadSeg), 1, wcHover, uikit.ColLineHi)
		default:
			c.Draw.RoundRect(b, a.wardRad(wardRadSeg), 1, wcDrawer, uikit.ColLineHi)
		}
		ink := wcSoft
		if on {
			ink = fcol
		}
		c.Draw.Icon(ic.shape, sdl.Rect{X: b.X + (b.W-wardIconPx)/2, Y: b.Y + (b.H-wardIconPx)/2, W: wardIconPx, H: wardIconPx}, ink)
		if c.Input.Pressable(uikit.ID("App.drawWardrobeLookPanel/icon").With(ic.id), b, uikit.PressOpts{}).Clicked {
			ward.store.SetFolderLook(f.ID, ic.id, f.Color)
		}
		c.Tips.Tooltip(b, ic.name)
		x += wardChoice + wardRowGap*2
	}
	y += wardChoice + wardPanelPad/2
	imgLook := wbNormal
	if f.Image != "" {
		imgLook = wbPrimary
	}
	imgR := sdl.Rect{X: in.X, Y: y, W: in.W, H: btnH}
	if a.wardButton(uikit.ID("App.drawWardrobeLookPanel/wardButton/Image…"), imgR, "Image…", imgLook) {
		a.browseWardrobeImage(f.ID)
	}
	c.Tips.Tooltip(imgR, "Use your own PNG, WebP or GIF, or drop one onto the folder")
	y += btnH + wardPanelPad
	c.Text.Label(in.X, y, "COLOUR", wcDim)
	y += lh + wardRowGap
	x = in.X
	n := int32(len(wardrobeColors))
	gap := wardPanelPad - wardOutline
	swatch := min(wardSwatch, (in.W-(n-1)*gap-2*wardOutline)/n)
	for _, sw := range wardrobeColors {
		b := sdl.Rect{X: x + wardOutline, Y: y + wardOutline, W: swatch, H: swatch}
		if f.Color == sw.id || (f.Color == "" && sw.id == wardrobeColors[0].id) {
			c.Draw.FillRound(sdl.Rect{X: b.X - wardOutline, Y: b.Y - wardOutline, W: b.W + 2*wardOutline, H: b.H + 2*wardOutline}, wardSwatch, wcText)
		}
		c.Draw.FillRound(b, wardSwatch/2, sw.col)
		if c.Input.Pressable(uikit.ID("App.drawWardrobeLookPanel/color").With(sw.id), b, uikit.PressOpts{}).Clicked {
			ward.store.SetFolderColor(f.ID, sw.id)
		}
		c.Tips.Tooltip(b, sw.name)
		x += swatch + gap
	}
	y += wardSwatch + wardPanelPad
	look := wbNormal
	if msg != "" {
		look = wbDisabled
	}
	if (a.wardButton(uikit.ID("App.drawWardrobeLookPanel/wardButton/Done"), sdl.Rect{X: in.X, Y: y, W: in.W, H: btnH}, "Done", look) || enter) && msg == "" {
		_ = ward.store.RenameFolder(f.ID, ward.lookName)
		ward.lookFor = ""
	}
	return box.Y + box.H + wardPanelPad
}

// drawWardrobeNewFolder is the drawer's footer: the New folder button, or its name field while creating.
func (a *App) drawWardrobeNewFolder(r sdl.Rect) {
	c := a.ctx
	ward := &a.ward
	if !ward.creating {
		b := sdl.Rect{X: r.X, Y: r.Y, W: r.W, H: wardBtnH}
		fill := wcDrawer
		if c.Input.Hovering(b) {
			fill = wcHover
		}
		c.Draw.RoundRect(b, a.wardRad(wardRadRow), 1, fill, uikit.ColLineHi)
		label := "New folder"
		lw := c.Text.Width(label)
		ix := b.X + (b.W-lw-wardIconPx-wardPanelPad)/2
		c.Draw.Icon(uikit.IconPlus, sdl.Rect{X: ix, Y: b.Y + (b.H-wardCheckIcon-wardOutline*2)/2, W: wardCheckIcon + wardOutline*2, H: wardCheckIcon + wardOutline*2}, wcText)
		c.Text.Label(ix+wardIconPx+wardPanelPad/2, b.Y+(b.H-a.wardLineH())/2, label, wcText)
		if c.Input.Pressable(uikit.ID("App.drawWardrobeNewFolder/b"), b, uikit.PressOpts{}).Clicked {
			ward.creating, ward.newName = true, ""
			ward.renaming, ward.lookFor, ward.deleting = "", "", ""
			c.Focus.Request(uikit.ID("wardnewfolder"))
		}
		return
	}
	_, ok, cancel := a.wardNameField(uikit.ID("wardnewfolder"), r, &ward.newName, "", "Create")
	switch {
	case ok:
		color := wardrobeColors[(len(ward.folders)+1)%len(wardrobeColors)].id
		if id, err := ward.store.AddFolder(ward.newName, a.activeState().serverKey, wardrobeIcons[0].id, color); err == nil {
			a.setWardrobeSource(wardrobe.SourceUser)
			ward.folder, ward.sel, ward.scroll = id, "", 0
		}
		ward.creating = false
	case cancel:
		ward.creating = false
	}
}

// drawWardrobeContent is the toolbar, the grid or list, and the bottom bar.
func (a *App) drawWardrobeContent(r sdl.Rect) {
	c := a.ctx
	ward := &a.ward
	a.drawWardrobeToolbar(sdl.Rect{X: r.X, Y: r.Y, W: r.W, H: wardToolbarH})
	listR := sdl.Rect{X: r.X + 2*wardPanelPad, Y: r.Y + wardToolbarH, W: r.W - 4*wardPanelPad + wardPanelPad, H: r.H - wardToolbarH - wardBarH - wardPanelPad}
	a.drawWardrobeItems(listR)
	a.drawWardrobeBar(sdl.Rect{X: r.X, Y: r.Y + r.H - wardBarH, W: r.W, H: wardBarH})
	// Enter on a selection with no field focused does what a double-click does.
	if ward.sel != "" && c.Focus.ID() == uikit.NoWidget && c.Input.Key() == sdl.K_RETURN && !c.Layers.IsOpen(wardrobeAddLayerID) {
		if it, ok := a.wardrobeSelected(); ok {
			a.wardrobeUse(it)
		}
	}
}

// wardrobeSortChoices are the sorts a list offers: segs label the pill buttons and menu the dropdown's entries.
type wardrobeSortChoices struct {
	sorts      []wardrobe.Sort
	segs, menu []string
}

var (
	wardrobeUserSorts = wardrobeSortChoices{
		sorts: []wardrobe.Sort{wardrobe.SortCustom, wardrobe.SortName, wardrobe.SortLastWorn, wardrobe.SortFolder},
		segs:  []string{"Custom", "Name", "Last worn", "Folder"},
		menu:  []string{"Sort: Custom", "Sort: Name", "Sort: Last worn", "Sort: Folder"},
	}
	wardrobeServerSorts = wardrobeSortChoices{
		sorts: []wardrobe.Sort{wardrobe.SortCustom, wardrobe.SortName},
		segs:  []string{"Server order", "Name"},
		menu:  []string{"Sort: Server order", "Sort: Name"},
	}
)

func (a *App) drawWardrobeToolbar(r sdl.Rect) {
	c := a.ctx
	ward := &a.ward
	y := r.Y + (r.H-wardBtnH)/2
	// After the search box comes Add or Import…, or the Show taken tick on the server's characters.
	const takenLabel = "Show taken"
	label := "Add"
	if ward.source == wardrobe.SourceIniswaps {
		label = "Import…"
	}
	addW := c.Text.Width(label) + 2*wardSegPad + wardIconPx
	switch {
	case ward.source == wardrobe.SourceCharacters:
		addW = wardCheckPx + wardPanelPad + c.Text.Width(takenLabel)
	case ward.store == nil:
		addW = 0
	}
	// Right to left: the sort buttons (a dropdown when they don't fit), then that control and the count; the search
	// takes what's left.
	sortR := a.drawWardrobeSort(r, r.X+2*wardPanelPad+wardSearchMinW+addW+3*wardPanelPad)
	countW := c.Text.Width(ward.countLabel)
	x := r.X + 2*wardPanelPad
	searchW := min(wardSearchW, sortR.X-x-3*wardPanelPad-addW-countW-2*wardPanelPad)
	if searchW < wardSearchMinW {
		searchW, countW = min(wardSearchW, sortR.X-x-3*wardPanelPad-addW), 0 // too narrow: drop the count first
	}
	box := sdl.Rect{X: x, Y: y, W: searchW, H: wardBtnH}
	edge := wcLine
	if c.Focus.ID() == uikit.ID("wardsearch") {
		edge = a.ward.accent
	}
	c.Draw.RoundRect(box, a.wardRad(wardRadRow), 1, wcInset, edge)
	c.Draw.Icon(uikit.IconSearch, sdl.Rect{X: box.X + wardPanelPad + wardRowGap, Y: box.Y + (box.H-wardCheckIcon-wardOutline*2)/2, W: wardCheckIcon + wardOutline*2, H: wardCheckIcon + wardOutline*2}, wcDim)
	fieldX := box.X + wardPanelPad*3 + wardOutline
	ward.search, _ = c.Fields.TextFieldBare(uikit.ID("wardsearch"), sdl.Rect{X: fieldX, Y: box.Y + (box.H-fieldH)/2, W: box.X + box.W - fieldX - wardPanelPad/2, H: fieldH}, ward.search, "Search characters")
	x += searchW + wardPanelPad + wardRowGap
	addR := sdl.Rect{X: x, Y: y, W: addW, H: wardBtnH}
	if countW > 0 {
		c.Text.Label(x+addW+wardPanelPad+wardRowGap, y+(wardBtnH-a.wardLineH())/2, ward.countLabel, wcDim)
	}
	if ward.source == wardrobe.SourceCharacters {
		scr := a.activeScreen()
		a.wardCheck(x, y+(wardBtnH-wardCheckPx)/2, scr.charShowTaken)
		c.Text.Label(x+wardCheckPx+wardPanelPad, y+(wardBtnH-a.wardLineH())/2, takenLabel, wcText)
		if c.Input.Pressable(uikit.ID("App.drawWardrobeToolbar/addR"), addR, uikit.PressOpts{}).Clicked {
			scr.charShowTaken, ward.scroll = !scr.charShowTaken, 0
		}
		return
	}
	if addW == 0 {
		return
	}
	fill := wcButton
	if c.Input.Hovering(addR) {
		fill = uikit.ColLineHi
	}
	c.Draw.RoundRect(addR, a.wardRad(wardRadRow), 1, fill, uikit.ColLineHi)
	c.Draw.Icon(uikit.IconPlus, sdl.Rect{X: addR.X + wardSegPad - wardRowGap, Y: addR.Y + (addR.H-wardCheckIcon-wardOutline)/2, W: wardCheckIcon + wardOutline, H: wardCheckIcon + wardOutline}, wcText)
	c.Text.LabelClippedFont(c.Fonts.ChromeFace(), addR.X+wardSegPad+wardIconPx-wardRowGap, addR.Y+(addR.H-a.wardLineH())/2, addR.W, label, wcText, true)
	if c.Input.Pressable(uikit.ID("App.drawWardrobeToolbar/addR"), addR, uikit.PressOpts{}).Clicked {
		a.openWardrobeAdd(ward.source == wardrobe.SourceIniswaps)
	}
}

// wardCheck draws a tick box.
func (a *App) wardCheck(x, y int32, ticked bool) {
	c := a.ctx
	box := sdl.Rect{X: x, Y: y, W: wardCheckPx, H: wardCheckPx}
	if !ticked {
		c.Draw.RoundRect(box, a.wardRad(wardRadBadge), 1, wcInset, uikit.ColLineHi)
		return
	}
	c.Draw.FillRound(box, a.wardRad(wardRadBadge), a.ward.accent)
	c.Draw.Icon(uikit.IconCheck, sdl.Rect{X: box.X + (box.W-wardCheckIcon)/2, Y: box.Y + (box.H-wardCheckIcon)/2, W: wardCheckIcon, H: wardCheckIcon}, wcAccentInk)
}

// drawWardrobeSort draws the sort control at the toolbar's right, as pill buttons when they fit right of minLeft and
// as a dropdown otherwise, and returns the space it took.
func (a *App) drawWardrobeSort(r sdl.Rect, minLeft int32) sdl.Rect {
	c := a.ctx
	ward := &a.ward
	choices := &wardrobeServerSorts
	if ward.source == wardrobe.SourceUser {
		choices = &wardrobeUserSorts
	}
	const lead = "Sort"
	groupW := c.Text.Width(lead) + 2*wardPanelPad + int32(len(choices.segs)+1)*wardOutline
	for _, l := range choices.segs {
		groupW += a.wardButtonW(l) + wardSortArrowW
	}
	right := r.X + r.W - 2*wardPanelPad
	if right-groupW >= minLeft {
		track := sdl.Rect{X: right - groupW, Y: r.Y + (r.H-wardTrackH)/2, W: groupW, H: wardTrackH}
		a.wardPillGroup(track)
		c.Text.Label(track.X+wardPanelPad+wardOutline, track.Y+(track.H-a.wardLineH())/2, lead, wcDim)
		x := track.X + c.Text.Width(lead) + 2*wardPanelPad
		for i, l := range choices.segs {
			s := choices.sorts[i]
			seg := sdl.Rect{X: x, Y: track.Y + (track.H-wardSegH)/2, W: a.wardButtonW(l) + wardSortArrowW, H: wardSegH}
			if ward.sort != s {
				if a.wardSegment(uikit.ID("App.drawWardrobeSort/wardSegment").At(i), seg, l, false, true) {
					a.pickWardrobeSort(s)
				}
			} else {
				if a.wardSegment(uikit.ID("App.drawWardrobeSort/wardSegment").At(i), seg, "", true, true) {
					a.pickWardrobeSort(s)
				}
				lx := seg.X + (seg.W-c.Text.Width(l)-wardSortArrowW)/2
				c.Text.Label(lx, seg.Y+(seg.H-a.wardLineH())/2, l, wcAccentInk)
				arrow := sdl.Rect{X: lx + c.Text.Width(l) + wardSortArrowW - wardCheckIcon, Y: seg.Y + (seg.H-wardCheckIcon)/2, W: wardCheckIcon, H: wardCheckIcon}
				c.Draw.Icon(a.wardSortArrow(), arrow, wcAccentInk)
				c.Tips.Tooltip(seg, "Click again to reverse the order")
			}
			x += seg.W + wardOutline
		}
		return track
	}
	sortR := sdl.Rect{X: right - wardSortW, Y: r.Y + (r.H-btnH)/2, W: wardSortW, H: btnH}
	dirR := sdl.Rect{X: sortR.X - wardRowGap - wardToggleW, Y: sortR.Y, W: wardToggleW, H: btnH}
	if a.wardButton(uikit.ID("App.drawWardrobeSort/wardButton/"), dirR, "", wbNormal) {
		ward.reverse, ward.scroll = !ward.reverse, 0
	}
	c.Draw.Icon(a.wardSortArrow(), sdl.Rect{X: dirR.X + (dirR.W-wardCheckIcon)/2, Y: dirR.Y + (dirR.H-wardCheckIcon)/2, W: wardCheckIcon, H: wardCheckIcon}, wcText)
	c.Tips.Tooltip(dirR, "Reverse the order")
	cur := max(slices.Index(choices.sorts, ward.sort), 0)
	if next, changed := c.Dropdowns.Show(uikit.ID("wardsort"), sortR, choices.menu, cur); changed {
		a.pickWardrobeSort(choices.sorts[next])
	}
	return sdl.Rect{X: dirR.X, Y: sortR.Y, W: sortR.X + sortR.W - dirR.X, H: sortR.H}
}

// wardrobeReorderable reports whether cards can be dragged to reorder right now.
func (a *App) wardrobeReorderable() bool {
	ward := &a.ward
	return ward.source == wardrobe.SourceUser && ward.sort == wardrobe.SortCustom
}

// wardCardH is a grid card's height: the icon, two lines of name and the padding. With little padding it is still high
// enough for the icon, the gap between icon and name, and the outline.
func (a *App) wardCardH() int32 {
	pad := a.ward.padPx
	return a.ward.iconPx + max(2*pad+pad/2, pad+wardNameGap(pad)+wardOutline) + wardNameLines*a.wardLineH()
}

// wardMinCardW is the narrowest a grid card may be: the icon and its padding.
func (a *App) wardMinCardW() int32 {
	return a.ward.iconPx + max(wardMinCardPads*a.ward.padPx, wardOutlineBothSides)
}

// wardEdgeInset is the space a card or row keeps at its sides: the padding, but never less than the outline on both
// sides.
func wardEdgeInset(pad int32) int32 { return max(pad, wardOutlineBothSides) }

// wardListRowH is a list row's height including the gap below it. A row is never lower than its icon and that gap,
// so with almost no padding the icon still fits inside the row.
func (a *App) wardListRowH() int32 {
	return a.ward.iconPx + max(2*a.ward.padPx, wardRowGap)
}

// wardNameGap is the space between a card's icon and its name: the padding less the small gap a line of text already
// has.
func wardNameGap(pad int32) int32 { return max(pad-wardRowGap, 0) }

// wardGridIconY is the top of a grid card's icon: below the padding, or, with the name above, at the bottom of the
// card.
func wardGridIconY(cardY, cardH, iconPx, pad int32, nameAbove bool) int32 {
	if nameAbove {
		return cardY + cardH - pad - wardOutline - iconPx
	}
	return cardY + pad + wardOutline
}

// wardGridTextY is the top of a grid card's name: under the icon, or, with the name above, high enough that its lines
// end above the icon. The second line only counts when there is one.
func wardGridTextY(iconY, iconPx, pad, lineH int32, nameAbove, hasSecondLine bool) int32 {
	if !nameAbove {
		return iconY + iconPx + wardNameGap(pad)
	}
	y := iconY - wardNameGap(pad) - lineH
	if hasSecondLine {
		y -= lineH - wardRowGap
	}
	return y
}

// drawWardrobeItems lays the groups out as cards or rows inside r, scrolling.
func (a *App) drawWardrobeItems(r sdl.Rect) {
	c := a.ctx
	ward := &a.ward
	connecting := a.activeState().room == nil && !a.charSelectReady() // nothing can be picked yet, saved characters included
	if connecting || len(ward.flat) == 0 {
		msg := "No characters match."
		switch {
		case connecting && a.activeState().sess == nil:
			msg = "Loading…"
		case connecting:
			msg = "Handshaking with server…"
		case ward.source == wardrobe.SourceCharacters && (a.activeState().sess == nil || len(a.activeState().sess.Chars) == 0):
			msg = "This server has no characters. You can still spectate."
		case ward.source == wardrobe.SourceIniswaps && ward.serverBusy:
			msg = "Loading this server's iniswaps.ini…"
		case ward.source == wardrobe.SourceIniswaps && len(ward.serverList) == 0:
			msg = "This server publishes no iniswaps.ini."
		case ward.source == wardrobe.SourceUser && ward.store == nil:
			msg = "Loading your Wardrobe…"
		case ward.source == wardrobe.SourceUser && len(ward.entries) == 0:
			msg = "Your Wardrobe is empty. Use Add to save characters, or import them from the server."
		case ward.source == wardrobe.SourceUser && ward.search == "":
			msg = "This folder is empty. Drag characters onto it, or use Add."
		}
		mw := min(c.Text.Width(msg), r.W)
		c.Text.LabelClipped(r.X+(r.W-mw)/2, r.Y+wardBannerH/2, r.W, msg, wcDim)
		return
	}
	trackR := sdl.Rect{X: r.X + r.W - uikit.ScrollBarW, Y: r.Y, W: uikit.ScrollBarW, H: r.H}
	inner := sdl.Rect{X: r.X, Y: r.Y, W: r.W - uikit.ScrollBarW - scrollBarGap, H: r.H}
	cardH := a.wardCardH()
	minCardW, listRowH := a.wardMinCardW(), a.wardListRowH()
	gap := int32(a.d.Prefs.Load().WardrobeGapPx)
	cols := max((inner.W+gap)/(minCardW+gap), 1)
	cardW := (inner.W - (cols-1)*gap) / cols // cards stretch to fill the row, as the mockup's grid does
	rowH := cardH + gap
	contentH := int32(0)
	for _, g := range ward.groups {
		if g.Titled {
			contentH += wardGroupHeadH
		}
		n := int32(len(g.Items))
		if ward.listView {
			contentH += n * listRowH
		} else {
			contentH += (n + cols - 1) / cols * rowH
		}
	}
	ward.scroll -= c.Input.WheelIn(r) * uikit.ScrollStepPx
	ward.scroll = c.Widgets.VScrollbar(uikit.ID("wardscroll"), trackR, ward.scroll, contentH, r.H)
	prev := c.Draw.PushClip(r)
	y := r.Y + wardRowGap - ward.scroll
	idx := 0
	for gi, g := range ward.groups {
		if g.Titled {
			a.drawWardrobeGroupHead(g, ward.groupHeads[gi], sdl.Rect{X: inner.X, Y: y, W: inner.W, H: wardGroupHeadH})
			y += wardGroupHeadH
		}
		for i, it := range g.Items {
			var cell sdl.Rect
			if ward.listView {
				cell = sdl.Rect{X: inner.X, Y: y + int32(i)*listRowH, W: inner.W, H: listRowH - wardRowGap}
			} else {
				col, row := int32(i)%cols, int32(i)/cols
				cell = sdl.Rect{X: inner.X + col*(cardW+gap), Y: y + row*rowH, W: cardW, H: cardH}
			}
			if cell.Y+cell.H > r.Y && cell.Y < r.Y+r.H {
				itemID := uikit.ID("App.drawWardrobeItem/input").At(int(ward.source)).At(len(g.Folder)).With(g.Folder).At(len(it.Char)).With(it.Char)
				a.drawWardrobeItem(idx, itemID, it, cell)
			}
			idx++
		}
		n := int32(len(g.Items))
		if ward.listView {
			y += n * listRowH
		} else {
			y += (n + cols - 1) / cols * rowH
		}
	}
	c.Draw.PopClip(prev)
}

func (a *App) drawWardrobeGroupHead(g wardrobe.Group, title string, r sdl.Rect) {
	c := a.ctx
	col := wcDim
	if i := a.wardrobeFolderIndex(g.Folder); i >= 0 {
		col = wardrobeColorOf(a.ward.folders[i].Color)
	}
	mid := r.Y + r.H/2
	c.Draw.FillRound(sdl.Rect{X: r.X, Y: mid - wardDotPx/2, W: wardDotPx, H: wardDotPx}, wardDotPx, col)
	x := r.X + wardDotPx + wardPanelPad
	c.Text.Label(x, mid-a.wardLineH()/2, title, wcSoft)
	x += c.Text.Width(title) + wardPanelPad
	c.Draw.Fill(sdl.Rect{X: x, Y: mid, W: r.X + r.W - x, H: 1}, wcLine)
}

// drawWardrobeItem draws one card or row; idx indexes the icon cache.
func (a *App) drawWardrobeItem(idx int, id uikit.WidgetID, it wardrobe.Item, r sdl.Rect) {
	c := a.ctx
	ward := &a.ward
	selected := ward.sel == it.Char
	hover := c.Input.Hovering(r) && !ward.dragging
	dropping := a.wardrobeReorderable() && ward.dragKind == wardDragChar && ward.dragID != it.Char && a.offerWardrobeDrop(r, wardDragChar, it.Char)
	if dropping {
		c.Draw.FillRound(sdl.Rect{X: r.X - wardOutline*2, Y: r.Y - wardOutline*2, W: r.W + 4*wardOutline, H: r.H + 4*wardOutline}, a.wardRad(wardRadCard)+wardOutline, a.ward.accent)
		c.Draw.FillRound(sdl.Rect{X: r.X - wardOutline, Y: r.Y - wardOutline, W: r.W + 2*wardOutline, H: r.H + 2*wardOutline}, a.wardRad(wardRadCard), wcPanel)
	}
	var icon sdl.Rect
	lh, pad := a.wardLineH(), ward.padPx
	if ward.listView {
		switch {
		case selected:
			c.Draw.RoundRect(r, a.wardRad(wardRadRow), 1, a.ward.selected, a.ward.accent)
		case hover:
			c.Draw.FillRound(r, a.wardRad(wardRadRow), wcHover)
		}
		icon = sdl.Rect{X: r.X + pad + wardOutline, Y: r.Y + (r.H-ward.iconPx)/2, W: ward.iconPx, H: ward.iconPx}
	} else {
		fill, edge := wcCard, wcLine
		switch {
		case selected:
			fill, edge = a.ward.selected, a.ward.accent
		case hover:
			fill = wcHover
		}
		c.Draw.RoundRect(r, a.wardRad(wardRadCard), wardOutline, fill, edge)
		iconY := wardGridIconY(r.Y, r.H, ward.iconPx, pad, ward.nameAbove)
		icon = sdl.Rect{X: r.X + (r.W-ward.iconPx)/2, Y: iconY, W: ward.iconPx, H: ward.iconPx}
	}
	a.drawWardrobeCharIcon(&ward.pages, &ward.pagesGen, &ward.ask, len(ward.flat), idx, it.Char, icon)
	a.drawWardrobeIconMarks(it, icon)
	card := &ward.cards[idx]
	fromServer := ward.source != wardrobe.SourceUser
	star := sdl.Rect{X: r.X + r.W - charCellStarPx - wardOutline - wardRowGap, Y: r.Y + wardOutline + wardRowGap, W: charCellStarPx, H: charCellStarPx}
	if ward.listView {
		sideInset := wardEdgeInset(2 * pad)
		star.X, star.Y = r.X+r.W-charCellStarPx-sideInset, r.Y+(r.H-charCellStarPx)/2
		textX := icon.X + icon.W + pad + pad/2
		textW := r.X + r.W - wardFolderColW - wardWornColW - 2*sideInset - textX
		textY := r.Y + (r.H-lh)/2
		if it.HasNickname {
			textY = r.Y + r.H/2 - lh + wardRowGap
			c.Text.Label(textX, textY+lh-wardRowGap, card.char.fit(c, it.Char, textW, 1)[0], wcDim)
		}
		c.Text.Label(textX, textY, card.name.fit(c, it.Name, textW, 1)[0], wcText)
		c.Text.LabelClipped(r.X+r.W-wardWornColW-wardFolderColW-sideInset, r.Y+(r.H-lh)/2, wardFolderColW, ward.folderLabels[it.Char], wcDim)
		if !fromServer {
			worn := wardrobeWornLabel(it.LastWorn, a.now().Unix())
			c.Text.Label(r.X+r.W-sideInset-c.Text.Width(worn), r.Y+(r.H-lh)/2, worn, wcDim)
		}
	} else {
		textW := r.W - wardEdgeInset(pad)
		lines, second := card.name.lines, wcText
		if it.HasNickname { // one line each for the nickname and the real name
			lines = [...]string{card.name.fit(c, it.Name, textW, 1)[0], card.char.fit(c, it.Char, textW, 1)[0]}
			second = wcDim
		} else {
			lines = card.name.fit(c, it.Name, textW, wardNameLines)
		}
		textY := wardGridTextY(icon.Y, ward.iconPx, pad, lh, ward.nameAbove, lines[1] != "")
		c.Text.Label(r.X+(r.W-c.Text.Width(lines[0]))/2, textY, lines[0], wcText)
		c.Text.Label(r.X+(r.W-c.Text.Width(lines[1]))/2, textY+lh-wardRowGap, lines[1], second)
	}
	if ward.dragging && ward.dragKind == wardDragChar && ward.dragID == it.Char {
		rad := a.wardRad(wardRadCard)
		if ward.listView {
			rad = a.wardRad(wardRadRow)
		}
		c.Draw.FillRound(r, rad, sdl.Color{R: wcPanel.R, G: wcPanel.G, B: wcPanel.B, A: wardDimAlpha})
	}
	starHit := fromServer && ward.store != nil && a.drawSaveStar(id.With("star"), it.Char, it.Saved, star)
	if card.hoverID == "" {
		card.hoverID = wardHoverIDPrefix + it.Char
	}
	if !starHit && c.Tips.HoverPreview(id.With("preview").With(card.hoverID), r) && !ward.dragging {
		// AssetType: CharSprite (preview)
		a.ensurePreviewEmotes(it.Char)
		a.beginHoverPreview()
		a.setCharPortraitPreview(it.Char)
	}
	a.wardrobeItemInput(it, r, id)
}

// drawWardrobeIconMarks draws what an icon says about its character: taken, ours, worn, or an iniswap.
func (a *App) drawWardrobeIconMarks(it wardrobe.Item, r sdl.Rect) {
	c := a.ctx
	ward := &a.ward
	badge := ""
	switch {
	case ward.worn != "" && strings.EqualFold(it.Char, ward.worn):
		badge = "Wearing"
	case a.wardrobeMine(it):
		badge = "You"
	case a.wardrobeTaken(it):
		c.Draw.FillRound(r, a.wardRad(wardRadBadge), wcTaken)
		c.Text.LabelRotated(r.X+r.W/2, r.Y+r.H/2, "Taken", wcText, wardTakenAngle)
		return
	}
	if badge != "" {
		h := a.wardLineH()
		strip := sdl.Rect{X: r.X, Y: r.Y + r.H - h, W: r.W, H: h}
		c.Draw.FillRound(strip, a.wardRad(wardRadBadge), ward.accent)
		c.Text.LabelClipped(strip.X+(strip.W-min(c.Text.Width(badge), strip.W))/2, strip.Y, strip.W, badge, wcAccentInk)
		return
	}
	if !it.Iniswap {
		return
	}
	tag := sdl.Rect{X: r.X + r.W - wardTagPx + wardOutline + 1, Y: r.Y + r.H - wardTagPx + wardOutline + 1, W: wardTagPx, H: wardTagPx}
	c.Draw.FillRound(tag, wardOutline+1, wcYellow)
	c.Draw.Icon(uikit.IconSwap, sdl.Rect{X: tag.X + (tag.W-wardTagIcon)/2, Y: tag.Y + (tag.H-wardTagIcon)/2, W: wardTagIcon, H: wardTagIcon}, wcYellowInk)
}

// wardrobeItemInput selects on click, uses on double-click (or on click with single click on), and arms a drag on press.
// Among the server's characters one click takes a free one. ids carries the group-qualified identity when a character
// appears in more than one folder group.
func (a *App) wardrobeItemInput(it wardrobe.Item, r sdl.Rect, ids ...uikit.WidgetID) {
	c := a.ctx
	ward := &a.ward
	id := uikit.ID("App.wardrobeItemInput/r").With(it.Char)
	if len(ids) > 0 {
		id = ids[0]
	}
	press := c.Input.Pressable(id, r, uikit.PressOpts{})
	if !press.Hover {
		return
	}
	a.warmCharINI(it.Char) // using it is then a memory hit
	takes := ward.source == wardrobe.SourceCharacters && a.wardrobeFree(it)
	tip := it.Char
	switch {
	case it.Iniswap:
		tip += " — iniswap: worn without taking a server slot"
	case a.wardrobeTaken(it):
		tip += " — taken: double-click wears it as an iniswap"
	}
	switch {
	case ward.store == nil:
	case a.wardrobeReorderable():
		tip += " · drag to reorder or onto a folder"
	default:
		tip += " · drag onto a folder to file it"
	}
	c.Tips.Tooltip(r, tip)
	if ward.dragging {
		return
	}
	if press.Pressed && c.Input.Pressed() && ward.store != nil {
		a.startWardrobeDrag(wardDragChar, it.Char)
	}
	single := a.d.Prefs.Load().WardrobeSingleClick
	switch {
	case c.Input.DoubleClicked() && !single && !takes:
		c.Input.TakeDoubleClick()
		a.wardrobeUse(it)
	case press.Clicked:
		if ward.sel != it.Char {
			ward.sel, ward.confirmRemove, ward.nickOpen = it.Char, false, false
			a.closeWardrobeMoveLayer()
		}
		// Only a streak's first click uses it: the second of a double-click would use it again, or wear it.
		if (single || takes) && c.Input.ClickCount() == 1 {
			a.wardrobeUse(it)
		}
		c.Input.TakeDoubleClick()
	}
}

// drawWardrobeCharIcon draws character char's char_icon, or its initials until it loads. pages, gen and ask are an icon
// cache of n entries, and idx is char's place in it.
func (a *App) drawWardrobeCharIcon(pages *[]*render.TexturePage, gen *uint64, ask *[]time.Time, n, idx int, char string, r sdl.Rect) {
	c := a.ctx
	c.Draw.FillRound(r, a.wardRad(wardRadBadge), wcInset)
	base := a.activeState().urls.CharIcon(char)
	if page, ok := a.cachedPage(pages, gen, n, idx, base); ok && len(page.Frames) > 0 {
		c.Draw.Texture(page.Frames[0], r)
		return
	}
	a.demandAsset(ask, n, idx, base, assets.AssetTypeCharIcon) // AssetType: CharIcon (wardrobe)
	initials := char
	if len(initials) > 2 {
		initials = initials[:2]
	}
	c.Text.LabelClippedFont(c.Fonts.ChromeFace(), r.X+(r.W-c.Text.Width(initials))/2, r.Y+(r.H-a.wardLineH())/2, r.W, initials, wcFaint, true)
}

// wardrobeWornLabel is "5 min ago" style text for a last-worn time, "Never" for none.
func wardrobeWornLabel(worn, now int64) string {
	if worn == 0 {
		return "Never"
	}
	d := max(now-worn, 0)
	switch {
	case d < secondsPerMinute:
		return "Just now"
	case d < secondsPerHour:
		return strconv.FormatInt(d/secondsPerMinute, 10) + " min ago"
	case d < secondsPerDay:
		return strconv.FormatInt(d/secondsPerHour, 10) + " h ago"
	case d < secondsPerWeek:
		return strconv.FormatInt(d/secondsPerDay, 10) + " d ago"
	}
	return strconv.FormatInt(d/secondsPerWeek, 10) + " wk ago"
}

// Bottom-bar actions, in the order they give up their place to More when the bar is too narrow (last first).
const (
	wardActSwitch = iota
	wardActWear
	wardActTakeOff
	wardActFolders
	wardActNickname
	wardActRemove
	wardActCount
)

// wardBarAction is one bottom-bar button.
type wardBarAction struct {
	id    int
	label string
	look  int
}

// wardrobeBarActions lists what the selection can do, into dst, so it never allocates.
func (a *App) wardrobeBarActions(it wardrobe.Item, dst *[wardActCount]wardBarAction) []wardBarAction {
	ward := &a.ward
	out := dst[:0]
	worn := a.wornIniswap()
	wearLook := wbPrimary
	if a.wardrobeFree(it) {
		label := "Switch to character"
		if a.myCharName() == "" {
			label = "Pick character"
		}
		out = append(out, wardBarAction{wardActSwitch, label, wbPrimary})
		wearLook = wbNormal
	}
	switch {
	case worn != "" && strings.EqualFold(it.Char, worn):
		out = append(out, wardBarAction{wardActTakeOff, "Take off", wearLook})
	case !a.wardrobeMine(it):
		out = append(out, wardBarAction{wardActWear, "Wear as iniswap", wearLook})
	case worn != "":
		out = append(out, wardBarAction{wardActTakeOff, "Back to this character", wearLook})
	}
	if ward.store == nil {
		return out
	}
	if !it.Saved {
		return append(out, wardBarAction{wardActFolders, "Add to a folder…", wbNormal})
	}
	folders := "Move to folder…"
	if a.wardrobeFolderChecklist(it) {
		folders = "Folders…"
	}
	out = append(out, wardBarAction{wardActFolders, folders, wbNormal})
	if ward.source == wardrobe.SourceUser {
		out = append(out, wardBarAction{wardActNickname, "Nickname…", wbNormal})
	}
	return append(out, wardBarAction{wardActRemove, "Remove…", wbDanger})
}

// doWardrobeAction runs a bottom-bar action on the selection.
func (a *App) doWardrobeAction(id int, it wardrobe.Item) {
	ward := &a.ward
	a.closeWardrobeMoreLayer()
	switch id {
	case wardActSwitch:
		a.wardrobeTake(it.Slot)
	case wardActWear:
		a.wardrobeWear(it.Char)
	case wardActTakeOff:
		a.takeOffIniswap()
	case wardActFolders:
		a.openWardrobeMoveLayer()
	case wardActNickname:
		ward.nickOpen, ward.nickText = true, ""
		if it.HasNickname {
			ward.nickText = it.Name
		}
		a.ctx.Focus.Request(uikit.ID("wardnick"))
	case wardActRemove:
		ward.confirmRemove = true
	}
}

// drawWardrobeBar is the bottom bar: what the selection can do, the nickname editor, or the remove confirmation.
// When the bar is too narrow the name block shrinks first, then actions move into a More menu from the last one back.
func (a *App) drawWardrobeBar(r sdl.Rect) {
	c := a.ctx
	ward := &a.ward
	c.Draw.Fill(r, wcDrawer)
	c.Draw.Fill(sdl.Rect{X: r.X, Y: r.Y, W: r.W, H: 1}, wcLine)
	it, ok := a.wardrobeSelected()
	lh := a.wardLineH()
	y := r.Y + (r.H-wardBtnH)/2
	x := r.X + 2*wardPanelPad
	right := r.X + r.W - 2*wardPanelPad
	ward.moreN = 0
	if !ok {
		hint := "Select a character to see what you can do with it. Double-click wears it."
		switch {
		case ward.source == wardrobe.SourceCharacters:
			hint = "Click a free character to play it. Double-click a taken one to wear it as an iniswap."
		case a.d.Prefs.Load().WardrobeSingleClick:
			hint = "Click a character to wear it; what else you can do with it shows here."
		}
		c.Text.LabelClipped(x, r.Y+(r.H-lh)/2, r.W-4*wardPanelPad, hint, wcDim)
		return
	}
	switch {
	case ward.nickOpen:
		a.drawWardrobeNickname(it, r)
		return
	case ward.confirmRemove:
		keepR := sdl.Rect{X: right - wardCloseW, Y: y, W: wardCloseW, H: wardBtnH}
		removeR := sdl.Rect{X: keepR.X - wardPanelPad - wardCloseW, Y: y, W: wardCloseW, H: wardBtnH}
		c.Text.LabelClipped(x, r.Y+(r.H-lh)/2, removeR.X-x-wardPanelPad, "Remove "+it.Name+" from your favourites? Its folders forget it too.", wcText)
		if a.wardButton(uikit.ID("App.drawWardrobeBar/wardButton/Remove"), removeR, "Remove", wbDangerSolid) {
			ward.store.Remove(it.Char)
			ward.sel, ward.confirmRemove = "", false
		}
		if a.wardButton(uikit.ID("App.drawWardrobeBar/wardButton/Keep"), keepR, "Keep", wbNormal) {
			ward.confirmRemove = false
		}
		return
	}
	var buf [wardActCount]wardBarAction
	acts := a.wardrobeBarActions(it, &buf)
	gap := wardPanelPad + wardRowGap
	need := int32(0)
	for _, act := range acts {
		need += a.wardButtonW(act.label) + gap
	}
	nameW := min(max(c.Text.Width(it.Name), c.Text.Width("characters/"+it.Char)), wardFolderColW)
	nameW = max(min(nameW, right-x-2*wardPanelPad-need), wardNameMinW)
	shown := len(acts)
	moreW := a.wardButtonW("More…")
	for shown > 0 && x+nameW+2*wardPanelPad+need > right {
		if shown == len(acts) {
			need += moreW + gap // More takes a place once anything overflows
		}
		shown--
		need -= a.wardButtonW(acts[shown].label) + gap
	}
	c.Text.LabelClippedFont(c.Fonts.ChromeFace(), x, r.Y+r.H/2-lh+wardRowGap, nameW, it.Name, wcText, true)
	c.Text.LabelClipped(x, r.Y+r.H/2+wardRowGap, nameW, "characters/"+it.Char, wcDim)
	x += nameW + 2*wardPanelPad
	for i, act := range acts[:shown] {
		b := sdl.Rect{X: x, Y: y, W: a.wardButtonW(act.label), H: wardBtnH}
		if act.id == wardActRemove && i == len(acts)-1 {
			b.X = right - b.W // Remove sits at the far right when everything fits
		}
		x += b.W + gap
		if a.wardButton(uikit.ID("App.drawWardrobeBar/wardButton").At(act.id), b, act.label, act.look) {
			a.doWardrobeAction(act.id, it)
			return
		}
	}
	for _, act := range acts[shown:] {
		ward.moreIDs[ward.moreN], ward.moreLabels[ward.moreN] = act.id, act.label
		ward.moreN++
	}
	if ward.moreN > 0 {
		ward.moreAt = sdl.Rect{X: x, Y: y, W: moreW, H: wardBtnH}
		if a.wardButton(uikit.ID("App.drawWardrobeBar/wardButton/More…"), ward.moreAt, "More…", wbNormal) {
			a.openWardrobeMoreLayer()
		}
	}
}

// drawWardrobeMoreMenu lists the bottom-bar actions that didn't fit, above the More button.
func (a *App) drawWardrobeMoreMenu() {
	c := a.ctx
	ward := &a.ward
	it, ok := a.wardrobeSelected()
	if !ok || ward.moreN == 0 {
		a.closeWardrobeMoreLayer()
		return
	}
	h := int32(ward.moreN)*wardMenuRowH + wardPanelPad
	menu := sdl.Rect{X: max(ward.moreAt.X+ward.moreAt.W-wardMenuW, 0), Y: ward.moreAt.Y - h - wardRowGap*2, W: wardMenuW, H: h}
	c.Draw.RoundRect(menu, a.wardRad(wardRadRow), 1, wcCard, uikit.ColLineHi)
	for i := range ward.moreN {
		row := sdl.Rect{X: menu.X + wardPanelPad/2, Y: menu.Y + wardPanelPad/2 + int32(i)*wardMenuRowH, W: menu.W - wardPanelPad, H: wardMenuRowH}
		if c.Input.Hovering(row) {
			c.Draw.FillRound(row, a.wardRad(wardRadSeg), wcLine)
		}
		ink := wcText
		if ward.moreIDs[i] == wardActRemove {
			ink = wcDangerSoft
		}
		c.Text.LabelClipped(row.X+wardPanelPad, row.Y+(row.H-a.wardLineH())/2, row.W-2*wardPanelPad, ward.moreLabels[i], ink)
		if c.Input.Pressable(uikit.ID("App.drawWardrobeMoreMenu/row").At(ward.moreIDs[i]), row, uikit.PressOpts{}).Clicked {
			a.doWardrobeAction(ward.moreIDs[i], it)
			return
		}
	}
}

// drawWardrobeNickname is the bar while editing a nickname; the real folder name is still what gets worn. The field
// and the label shrink to fit a narrow window.
func (a *App) drawWardrobeNickname(it wardrobe.Item, r sdl.Rect) {
	c := a.ctx
	ward := &a.ward
	lh := a.wardLineH()
	y := r.Y + (r.H-wardBtnH)/2
	x := r.X + 2*wardPanelPad
	right := r.X + r.W - 2*wardPanelPad
	cancelR := sdl.Rect{X: right - wardCloseW, Y: y, W: wardCloseW, H: wardBtnH}
	clearR := sdl.Rect{X: cancelR.X - wardPanelPad - wardCloseW, Y: y, W: wardCloseW, H: wardBtnH}
	saveR := sdl.Rect{X: clearR.X - wardPanelPad - wardCloseW, Y: y, W: wardCloseW, H: wardBtnH}
	if !it.HasNickname {
		saveR = clearR
	}
	label := "Nickname for " + it.Char
	if x+c.Text.Width(label)+wardNickMinW+2*wardPanelPad > saveR.X {
		label = "Nickname"
	}
	c.Text.Label(x, r.Y+(r.H-lh)/2, label, wcSoft)
	x += c.Text.Width(label) + wardPanelPad + wardRowGap
	fieldW := min(max(saveR.X-wardPanelPad-x, wardNickMinW), wardNickFieldW)
	var enter bool
	ward.nickText, enter = a.wardField(uikit.ID("wardnick"), sdl.Rect{X: x, Y: r.Y + (r.H-wardFieldH)/2, W: fieldW, H: wardFieldH}, ward.nickText, it.Char)
	x += fieldW + wardPanelPad + wardRowGap
	if note := "Only you see it; the real name is still sent."; x+c.Text.Width(note) < saveR.X-wardPanelPad {
		c.Text.Label(x, r.Y+(r.H-lh)/2, note, wcDim)
	}
	switch {
	case a.wardButton(uikit.ID("App.drawWardrobeNickname/wardButton/Save"), saveR, "Save", wbPrimary) || enter:
		ward.store.SetNickname(it.Char, ward.nickText)
		ward.nickOpen = false
	case it.HasNickname && a.wardButton(uikit.ID("App.drawWardrobeNickname/wardButton/Clear"), clearR, "Clear", wbGhost):
		ward.store.SetNickname(it.Char, "")
		ward.nickOpen = false
	case a.wardButton(uikit.ID("App.drawWardrobeNickname/wardButton/Cancel"), cancelR, "Cancel", wbNormal):
		ward.nickOpen = false
	}
}

// wardrobeFolderChecklist reports whether the folder menu ticks folders on and off for it, rather than moving it out of
// the folder being viewed or saving it.
func (a *App) wardrobeFolderChecklist(it wardrobe.Item) bool {
	ward := &a.ward
	return it.Saved && (ward.source != wardrobe.SourceUser || ward.folder == wardrobe.AllFolders || ward.folder == wardrobe.Unfiled)
}

// wardrobeMenuRow is one row of the folder menu: a folder id (Unfiled for none) and whether it is ticked.
type wardrobeMenuRow struct {
	folder string
	name   string
	ticked bool
}

// wardrobeMenuRows are the folder menu's rows for the selected item: every folder with ticks in the checklist, or the
// move targets (Unfiled first, without the folder being viewed), or for a server item where to save it.
func (a *App) wardrobeMenuRows(it wardrobe.Item) []wardrobeMenuRow {
	ward := &a.ward
	rows := make([]wardrobeMenuRow, 0, len(ward.folders)+1)
	checklist := a.wardrobeFolderChecklist(it)
	if !checklist {
		rows = append(rows, wardrobeMenuRow{folder: wardrobe.Unfiled, name: "Unfiled"})
	}
	for _, f := range ward.folders {
		if !checklist && ward.source == wardrobe.SourceUser && f.ID == ward.folder {
			continue
		}
		rows = append(rows, wardrobeMenuRow{folder: f.ID, name: f.Name, ticked: checklist && wardrobe.InFolder(it.Folders, f.ID)})
	}
	return rows
}

// drawWardrobeMoveMenu lists folders above the bar: ticking folders on and off, moving a saved character, or saving
// a server one. The checklist stays open while you tick.
func (a *App) drawWardrobeMoveMenu(content sdl.Rect) {
	c := a.ctx
	ward := &a.ward
	it, ok := a.wardrobeSelected()
	if !ok {
		a.closeWardrobeMoveLayer()
		return
	}
	checklist := a.wardrobeFolderChecklist(it)
	rows := a.wardrobeMenuRows(it)
	if len(rows) == 0 {
		rows = append(rows, wardrobeMenuRow{name: "Make a folder first"})
	}
	h := int32(len(rows))*wardMenuRowH + wardPanelPad
	menu := sdl.Rect{X: content.X + 2*wardPanelPad + wardFolderColW + 2*wardPanelPad, Y: content.Y + content.H - wardBarH - h - wardRowGap*2, W: wardMenuW, H: h}
	menu.Y = max(menu.Y, content.Y)
	c.Draw.RoundRect(menu, a.wardRad(wardRadRow), 1, wcCard, uikit.ColLineHi)
	for i, mr := range rows {
		row := sdl.Rect{X: menu.X + wardPanelPad/2, Y: menu.Y + wardPanelPad/2 + int32(i)*wardMenuRowH, W: menu.W - wardPanelPad, H: wardMenuRowH}
		if c.Input.Hovering(row) {
			c.Draw.FillRound(row, a.wardRad(wardRadSeg), wcLine)
		}
		x := row.X + wardPanelPad
		if checklist {
			a.wardCheck(x, row.Y+(row.H-wardCheckPx)/2, mr.ticked)
			x += wardCheckPx + wardPanelPad
		}
		c.Text.LabelClipped(x, row.Y+(row.H-a.wardLineH())/2, row.X+row.W-x-wardPanelPad, mr.name, wcText)
		if !c.Input.Pressable(uikit.ID("App.drawWardrobeMoveMenu/row").At(len(mr.folder)).With(mr.folder).At(len(mr.name)).With(mr.name), row, uikit.PressOpts{}).Clicked || (mr.folder == "" && mr.name != "Unfiled") {
			continue
		}
		switch {
		case !it.Saved:
			ward.store.Add([]string{it.Char}, mr.folder)
		case checklist && mr.ticked:
			ward.store.RemoveFromFolder(it.Char, mr.folder)
		case checklist:
			ward.store.AddToFolder(it.Char, mr.folder)
		default:
			ward.store.MoveToFolder(it.Char, ward.folder, mr.folder)
		}
		if !checklist {
			a.closeWardrobeMoveLayer()
		}
		return
	}
}

// wardRad is a Wardrobe corner radius under the chrome shape: square corners under Sharp.
func (a *App) wardRad(r int32) int32 {
	if !a.chromeShaped {
		return 0
	}
	return r
}
