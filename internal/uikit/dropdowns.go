package uikit

import (
	hvalue "github.com/SyntaxNyah/AsyncAO/internal/helper/value"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"time"
)

// Dropdowns owns open dropdown state and deferred overlay draws.
type Dropdowns struct {
	// One dropdown may be open; its list paints in Frame.Finish above later widgets and hit-tests as a popover layer.
	ddPressRow int // the open list's row the press went down on, ddNoRow for none
	ddScroll   int32
	// Row geometry of the open list, stamped by dropdownEx for Dropdowns.RowRightClicked. ddHitID names the owner, so a
	// stale stamp from a list closed this frame can't answer for another id.
	ddHitID     WidgetID
	ddHitList   sdl.Rect
	ddHitRowH   int32
	ddHitScroll int32
	ddHitRows   int
	ddDraws     []ddDraw // deferred overlay draws this frame (0 or 1)
	// One active wheel pick and one finished pick waiting for its owner; both are bounded slots.
	ddPendingPick  dropdownPick
	ddFinishedPick dropdownPick
	ren            *sdl.Renderer
	draw           *Draw
	fonts          *Fonts
	input          *Input
	layers         *Layers
	scale          *Scale
	text           *Text
	frame          *Frame
}

func newDropdowns(ren *sdl.Renderer, dr *Draw, fo *Fonts, in *Input, ly *Layers, sc *Scale, tx *Text) *Dropdowns {
	return &Dropdowns{ren: ren, draw: dr, fonts: fo, input: in, layers: ly, scale: sc, text: tx}
}

func (dd *Dropdowns) beginFrame() { dd.ddDraws = dd.ddDraws[:0] }

func (dd *Dropdowns) advance(dt time.Duration) {
	if dd.ddPendingPick.id != NoWidget {
		dd.ddPendingPick.elapsed += dt
	}
}

func (dd *Dropdowns) beginDraw(previousPass uint64) {
	dd.ddPendingPick.keepIfDrawn(previousPass)
	dd.ddFinishedPick.keepIfDrawn(previousPass)
}

// Dropdown geometry: text padding, the arrow's lane and position, row padding, the thumbnail's inset and gaps.
const ddTextPadX = 6

const ddArrowLane = 16

const ddArrowX = 14

const ddRowPad = 6

const ddThumbInset = 2

const ddThumbGap = 4

const ddListThumbGap = 8

// ddCurrentAlpha is the open list's fill behind the current pick.
const ddCurrentAlpha = 110

// dropdownWheelSettle is the quiet time after which a closed-dropdown wheel pick is reported.
const dropdownWheelSettle = 400 * time.Millisecond

// Dropdowns.NextPickDue reports the time until the pending closed-dropdown wheel pick settles, or false when none is pending.
func (dd *Dropdowns) NextPickDue() (time.Duration, bool) {
	if dd.ddPendingPick.id == NoWidget {
		return 0, false
	}
	due := dropdownWheelSettle - dd.ddPendingPick.elapsed
	if due < 0 {
		due = 0
	}
	return due, true
}

// Open is the id of the open dropdown, NoWidget for none. The layer list owns the open state.
func (dd *Dropdowns) Open() WidgetID {
	id, _, ok := dd.layers.DropdownOpenID()
	if !ok {
		return NoWidget
	}
	return id
}

// ddDraw is one deferred dropdown overlay: geometry resolves at Dropdown call time, Frame.Finish only paints, so the
// list stacks above later widgets.
type ddDraw struct {
	id      WidgetID
	list    sdl.Rect
	options []string
	cur     int
	scroll  int32
	rowH    int32
	thumbW  int32                     // per-row thumbnail strip width (0 = text-only)
	thumb   func(idx int, r sdl.Rect) // paints the idx-th row's thumbnail (deferred, in Frame.Finish)
}

func (dd *Dropdowns) finish() {
	for i := range dd.ddDraws {
		d := &dd.ddDraws[i]
		if !dd.layers.Begin(d.id, d.list) {
			continue
		}
		dd.draw.Fill(d.list, ColPanel)
		dd.draw.Border(d.list, ColAccent)
		y := d.list.Y - d.scroll
		for idx, opt := range d.options {
			row := sdl.Rect{X: d.list.X, Y: y, W: d.list.W, H: d.rowH}
			y += d.rowH
			if row.Y+row.H <= d.list.Y || row.Y >= d.list.Y+d.list.H {
				continue
			}
			switch {
			case idx == d.cur:
				dd.draw.Fill(row, sdl.Color{R: ColAccent.R, G: ColAccent.G, B: ColAccent.B, A: ddCurrentAlpha})
			case dd.input.Hovering(row):
				dd.draw.Fill(row, ColPanelHi)
			}
			labelX := row.X + ddTextPadX
			if d.thumbW > 0 && d.thumb != nil { // thumbnail strip down the left; text shifts past it
				d.thumb(idx, sdl.Rect{X: row.X + ddThumbInset, Y: row.Y + ddThumbInset, W: d.thumbW, H: d.rowH - 2*ddThumbInset})
				labelX = row.X + d.thumbW + ddListThumbGap
			}
			// Same as the closed control: an open row can show a saved showname or server name, so it must not box.
			dd.text.labelCoveringCentered(labelX, row.Y, d.rowH, row.X+row.W-labelX-ddTextPadX, opt, ColText)
		}
		dd.layers.End()
	}
	dd.ddDraws = dd.ddDraws[:0]
}

// ddMaxVisibleRows caps an open dropdown list's height; longer lists wheel-scroll.
const ddMaxVisibleRows = 12

// ddNoRow is "the press was not on a row of the open list".
const ddNoRow = -1

// Show is a click-to-open selector. Closed, it shows the current or pending wheel pick and a chevron; open, the list
// paints and hit-tests in the popover layer. Returns the (possibly new) index and whether it changed.
func (dd *Dropdowns) Show(id WidgetID, r sdl.Rect, options []string, cur int) (int, bool) {
	return dd.dropdownEx(id, r, options, cur, 0, 0, nil)
}

// ShowThumbs is Dropdown with a thumbnail strip on each open row: rowHWant is the open-row height, thumbW the strip
// width, and thumb paints the idx-th image in Frame.Finish on the render thread, so on-demand cachedPage/Prefetch is
// safe.
func (dd *Dropdowns) ShowThumbs(id WidgetID, r sdl.Rect, options []string, cur int, rowHWant, thumbW int32, thumb func(idx int, r sdl.Rect)) (int, bool) {
	return dd.dropdownEx(id, r, options, cur, rowHWant, thumbW, thumb)
}

// dropdownPick is one closed-dropdown wheel pick; id == NoWidget means the slot is empty.
type dropdownPick struct {
	id        WidgetID
	index     int
	elapsed   time.Duration
	drawnPass uint64 // the draw pass in which its dropdown was drawn
}

// keepIfDrawn empties the slot when its dropdown missed the last draw pass, so a pick never applies on a later screen.
func (p *dropdownPick) keepIfDrawn(previousPass uint64) {
	if p.id != NoWidget && p.drawnPass != previousPass {
		*p = dropdownPick{}
	}
}

// takeDropdownPick returns a finished or settled pick for id once, leaving a newer pending pick intact.
func (dd *Dropdowns) takeDropdownPick(id WidgetID, cur, optionCount int) (int, bool, bool) {
	if id != NoWidget && dd.ddFinishedPick.id == id {
		next := hvalue.Clamp(dd.ddFinishedPick.index, 0, optionCount-1)
		dd.ddFinishedPick = dropdownPick{}
		return next, next != cur, true
	}
	if id != NoWidget && dd.ddPendingPick.id == id && dd.ddPendingPick.elapsed >= dropdownWheelSettle {
		next := hvalue.Clamp(dd.ddPendingPick.index, 0, optionCount-1)
		dd.ddPendingPick = dropdownPick{}
		return next, next != cur, true
	}
	return cur, false, false
}

// finishDropdownPick moves the active pick to the single finished slot.
func (dd *Dropdowns) finishDropdownPick() {
	if dd.ddPendingPick.id == NoWidget {
		return
	}
	dd.ddFinishedPick = dd.ddPendingPick
	dd.ddFinishedPick.elapsed = 0
	dd.ddFinishedPick.drawnPass = dd.frame.drawPass // its owner may already have drawn this pass
	dd.ddPendingPick = dropdownPick{}
}

// wheelDropdownPick applies ticks to a closed dropdown, flushing a different dropdown's active pick first.
func (dd *Dropdowns) wheelDropdownPick(id WidgetID, base, optionCount int, ticks int32) {
	if id == NoWidget {
		return
	}
	if dd.ddPendingPick.id != NoWidget && dd.ddPendingPick.id != id {
		dd.finishDropdownPick()
	}
	base = hvalue.Clamp(base, 0, optionCount-1)
	next := hvalue.Clamp(base-int(ticks), 0, optionCount-1)
	if dd.ddPendingPick.id == id {
		dd.ddPendingPick.index = next
		dd.ddPendingPick.elapsed = 0
		return
	}
	if next != base {
		dd.ddPendingPick = dropdownPick{id: id, index: next, drawnPass: dd.frame.drawPass}
	}
}

func (dd *Dropdowns) dropdownEx(id WidgetID, r sdl.Rect, options []string, cur int, rowHWant, thumbW int32, thumb func(idx int, r sdl.Rect)) (int, bool) {
	if len(options) == 0 {
		if dd.ddPendingPick.id == id {
			dd.ddPendingPick = dropdownPick{}
		}
		if dd.ddFinishedPick.id == id {
			dd.ddFinishedPick = dropdownPick{}
		}
		return cur, false
	}
	if cur < 0 || cur >= len(options) {
		cur = 0
	}
	dd.layers.TakeClosed(id)
	open := dd.layers.IsOpen(id)
	if open && dd.layers.pointerBelowModal() {
		dd.Close()
		open = false
	}
	var control PressResult
	if !open {
		control = dd.input.Pressable(id, r, PressOpts{})
	}
	next, changed, reported := dd.takeDropdownPick(id, cur, len(options))
	if dd.ddPendingPick.id == id {
		dd.ddPendingPick.drawnPass = dd.frame.drawPass
	}
	if dd.ddFinishedPick.id == id {
		dd.ddFinishedPick.drawnPass = dd.frame.drawPass
	}
	shown := cur
	if reported {
		shown = next
	}
	if dd.ddPendingPick.id == id {
		shown = hvalue.Clamp(dd.ddPendingPick.index, 0, len(options)-1)
	}
	if !open {
		if ticks := dd.input.takeWheel(dd.input.Hovering(r)); ticks != 0 {
			dd.wheelDropdownPick(id, shown, len(options), ticks)
			if dd.ddPendingPick.id == id {
				shown = dd.ddPendingPick.index
			}
		}
		if control.Clicked && dd.ddPendingPick.id == id {
			dd.finishDropdownPick()
		}
	}

	// Closed control: button chrome with the pick and a chevron.
	bg := ColPanel
	if control.Hover || open {
		bg = ColPanelHi
	}
	if !dd.draw.bareBox {
		dd.draw.Fill(r, bg)
		dd.draw.Border(r, ColAccent)
	}
	labelX := r.X + ddTextPadX
	if thumbW > 0 && thumb != nil { // a thumbnail of the CURRENT pick on the closed control, sized to its height
		const aspectW, aspectH = 4, 3
		tw := (r.H - 2*ddThumbInset) * aspectW / aspectH
		thumb(shown, sdl.Rect{X: r.X + ddThumbInset, Y: r.Y + ddThumbInset, W: tw, H: r.H - 2*ddThumbInset})
		labelX = r.X + ddThumbInset + tw + ddThumbGap
	}
	// The pick can be server or user text, so it goes through the covering path; plain ASCII keeps the texture blit.
	dd.text.labelCoveringCentered(labelX, r.Y, r.H, r.X+r.W-ddArrowLane-labelX, options[shown], ColText)
	if !dd.draw.bareBox {
		dd.text.Label(r.X+r.W-ddArrowX, r.Y+(r.H-int32(dd.fonts.ChromeFace().Height()))/2, "▾", ColTextDim)
	}

	if !open {
		if control.Clicked {
			dd.open(id)
			dd.ddScroll = 0
		}
		return next, changed
	}

	// Open geometry: as wide as the widest option, below the control, flipped above at the window bottom, shifted left
	// at the right edge.
	rowH := r.H
	rowH = max(rowH, int32(dd.fonts.ChromeFace().Height())+ddRowPad)
	if rowHWant > rowH { // thumbnail rows want to be taller than the closed control
		rowH = rowHWant
	}
	visible := int32(len(options))
	if visible > ddMaxVisibleRows {
		visible = ddMaxVisibleRows
	}
	listW := r.W
	for _, o := range options {
		if w := dd.text.Width(o) + ddArrowLane + thumbW; w > listW { // leave room for the thumbnail strip
			listW = w
		}
	}
	list := sdl.Rect{X: r.X, Y: r.Y + r.H, W: listW, H: visible * rowH}
	if outW, outH, err := dd.ren.GetOutputSize(); err == nil {
		if limit := dd.scale.toLogical(outH); list.Y+list.H > limit && r.Y-list.H >= 0 {
			list.Y = r.Y - list.H
		}
		if limit := dd.scale.toLogical(outW); list.X+list.W > limit {
			list.X = limit - list.W
		}
	}

	if !dd.layers.Begin(id, list) {
		dd.layers.Close(id)
		return next, changed
	}
	defer dd.layers.End()

	// Wheel scrolls long lists; raw hit tests keep the open list's own input independent of other fences.
	contentH := int32(len(options)) * rowH
	if ticks := dd.input.takeWheel(PointIn(dd.input.mouseX, dd.input.mouseY, list)); ticks != 0 {
		dd.ddScroll -= ticks * rowH
	}
	if max := contentH - list.H; dd.ddScroll > max {
		dd.ddScroll = max
	}
	if dd.ddScroll < 0 {
		dd.ddScroll = 0
	}

	// Interaction resolves now; painting defers. The open list takes every new press, so its release clicks nothing
	// else. A press on the control or away from the list closes it; a row is picked by a press and release on it.
	// Raw hit tests keep row selection independent of the other pointer fences.
	if dd.input.Pressed() && dd.input.capture != id {
		dd.input.Capture(id)
		dd.ddPressRow = ddNoRow
		if PointIn(dd.input.downX, dd.input.downY, list) {
			dd.ddPressRow = int((dd.input.downY - list.Y + dd.ddScroll) / rowH)
		} else {
			dd.Close()
		}
	}
	if dd.input.clickPending() && dd.input.capture == id && dd.Open() == id {
		dd.input.TakeClick()
		idx := int((dd.input.mouseY - list.Y + dd.ddScroll) / rowH)
		if PointIn(dd.input.mouseX, dd.input.mouseY, list) && idx == dd.ddPressRow && idx >= 0 && idx < len(options) {
			next, changed = idx, idx != cur
			dd.Close()
		}
	}
	dd.ddDraws = append(dd.ddDraws, ddDraw{
		id: id, list: list, options: options, cur: next, scroll: dd.ddScroll, rowH: rowH,
		thumbW: thumbW, thumb: thumb,
	})
	dd.ddHitID, dd.ddHitList, dd.ddHitRowH, dd.ddHitScroll, dd.ddHitRows = id, list, rowH, dd.ddScroll, len(options)
	return next, changed
}

// RowRightClicked reports the row index under the pointer when the open list for id was right-clicked, and
// consumes the click so it cannot leak to a widget under the list. Row hit-testing lives in dropdownEx, so this is the
// only way to get a per-row secondary action. Call it in the same frame, right after Dropdown/Dropdowns.ShowThumbs.
func (dd *Dropdowns) RowRightClicked(id WidgetID) (int, bool) {
	if !dd.input.RightClicked() || id == NoWidget || dd.ddHitID != id || dd.Open() != id {
		return 0, false
	}
	if !PointIn(dd.input.mouseX, dd.input.mouseY, dd.ddHitList) { // raw hit test: the open list owns the pointer
		return 0, false
	}
	if dd.ddHitRowH <= 0 {
		return 0, false
	}
	idx := int((dd.input.mouseY - dd.ddHitList.Y + dd.ddHitScroll) / dd.ddHitRowH)
	if idx < 0 || idx >= dd.ddHitRows {
		return 0, false
	}
	dd.input.TakeRightClick()
	return idx, true
}

func (dd *Dropdowns) open(id WidgetID) {
	if openID, scope, ok := dd.layers.DropdownOpenID(); ok && openID != id {
		dd.layers.CloseIn(scope, openID)
	}
	dd.layers.OpenDropdown(id, CloseOpts{Escape: true, OutsidePress: true})
}

// Close closes the open dropdown.
func (dd *Dropdowns) Close() {
	if id, scope, ok := dd.layers.DropdownOpenID(); ok {
		dd.layers.CloseIn(scope, id)
	}
}
