package uikit

import (
	hvalue "github.com/SyntaxNyah/AsyncAO/internal/helper/value"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
)

// ScrollStepPx is one wheel notch for kit and markup scroll areas, in logical pixels.
const ScrollStepPx = 32

// ScrollBarW is the scrollbar lane beside scrolling lists and text areas.
const ScrollBarW int32 = layout.ScrollbarWidthPx

// scrollThumbMinPx keeps the scrollbar thumb grabbable on long lists.
const scrollThumbMinPx = 24

// scrollGrabSlopPx widens the scrollbar's hit zone so drags don't drop when the cursor drifts.
const scrollGrabSlopPx = 6

// pressedShadePct darkens a control's hover colour while the mouse button holds it down.
const pressedShadePct = 75

// faceColor is a clickable control's fill: idle, hovered, or held down over it.
func faceColor(p PressResult, idle, hover sdl.Color) sdl.Color {
	switch {
	case !p.Hover:
		return idle
	case p.Pressed:
		return ScaleColor(hover, pressedShadePct)
	}
	return hover
}

// thumbHover reports the pointer over a scrollbar or slider that no other widget holds.
func (wg *Widgets) thumbHover(grab sdl.Rect) bool {
	return wg.input.capture == NoWidget && wg.input.Hovering(grab)
}

// Button draws a clickable button; returns true on click. The optional press options default to release activation.
func (wg *Widgets) Button(id WidgetID, r sdl.Rect, label string, opts ...PressOpts) bool {
	return wg.ButtonCol(id, r, label, ColPanel, ColPanelHi, ColAccent, ColText, opts...)
}

// Widgets.ButtonCol is Button in explicit colours (bg, hover bg, border, label) — so a
// themed panel can colour its own buttons. Same look, click semantics and cost
// as Button; Button is just Widgets.ButtonCol in the stock palette.
func (wg *Widgets) ButtonCol(id WidgetID, r sdl.Rect, label string, bg, hoverBg, border, text sdl.Color, opts ...PressOpts) bool {
	opt := PressOpts{}
	if len(opts) > 0 {
		opt = opts[0]
	}
	p := wg.input.Pressable(id, r, opt)
	col := faceColor(p, bg, hoverBg)
	// A non-sharp chrome shape draws 9-sliced alpha masks and insets the label by shapeLabelInset so glyphs avoid the
	// corner curve. Sharp, or before the masks are resident, draws plain Fill+Border+label.
	shaped := wg.draw.shaped()
	if shaped {
		wg.draw.FillShaped(r, col)
		wg.draw.BorderShaped(r, border)
	} else {
		wg.draw.Fill(r, col)
		wg.draw.Border(r, border)
	}
	if t, ok := wg.text.textTexture(label, text, wg.fonts.ChromeFace()); ok {
		// Clip to the button so tiny themed rects cannot leak the label over neighbours.
		lw, lh := t.logicalW(), uiLogicalFromDevice(t.h, t.devPct)
		w, x := lw, r.X+(r.W-lw)/2
		// A shaped button reserves shapeLabelInset extra px on each side.
		const labelMargin, labelEdge = 8, 4
		clampMargin, edge := int32(labelMargin), int32(labelEdge)
		if shaped {
			clampMargin = labelMargin + 2*shapeLabelInset
			edge = labelEdge + shapeLabelInset
		}
		if maxW := r.W - clampMargin; w > maxW && maxW > 0 {
			w, x = maxW, r.X+edge
		}
		wg.text.blitLabel(t, x, r.Y+(r.H-lh)/2, w)
	}
	return p.Clicked
}

// Checkbox draws a toggle; returns the (possibly flipped) value. CheckboxBoxPx is the tick box side, CheckboxLabelGapPx
// the gap to the label, checkboxTickInsetPx the tick inset. They are named so Widgets.CheckboxWidth can measure without
// drawing.
const CheckboxBoxPx = int32(16)

const CheckboxLabelGapPx = int32(6)

const checkboxTickInsetPx = int32(4)

// Widgets.CheckboxWidth is the total width Checkbox(x, y, label, …) will occupy, box and
// label together. Alloc-free (Text.Width is memoized), so a layout pass may call it.
func (wg *Widgets) CheckboxWidth(label string) int32 {
	return checkboxWidthFor(label, wg.text.Width)
}

// checkboxWidthFor is Widgets.CheckboxWidth with the measurement injected, for layout passes without a renderer.
func checkboxWidthFor(label string, measure func(string) int32) int32 {
	return CheckboxBoxPx + CheckboxLabelGapPx + measure(label)
}

func (wg *Widgets) Checkbox(id WidgetID, x, y int32, label string, value bool) bool {
	if wg.onRow != nil {
		wg.onRow(label, y) // settings-search collect pass (#26 gather): record and draw as normal — the FULL label, so search still matches text the row had to shorten
	}
	const box = CheckboxBoxPx
	// A muted row is overruled by a master toggle upstream: draw it dim and return the value untouched.
	frame, tick, text := ColAccent, ColAccent, ColText
	if wg.draw.muted {
		frame, tick, text = ColPanelHi, ColPanelHi, ColTextDim
	}
	labelX := x + box + CheckboxLabelGapPx
	// Honour the container's right edge; unbracketed callers get the label back verbatim.
	shown, fit := wg.text.fitRowLabel(labelX, label)
	w := wg.text.Label(labelX, y, shown, text)
	hit := sdl.Rect{X: x, Y: y, W: box + CheckboxLabelGapPx + w, H: box}
	r := sdl.Rect{X: x, Y: y, W: box, H: box}
	face := ColPanel
	var p PressResult
	if !wg.draw.muted {
		p = wg.input.Pressable(id, hit, PressOpts{})
		face = faceColor(p, ColPanel, ColPanelHi)
	}
	wg.draw.Fill(r, face)
	wg.draw.Border(r, frame)
	if value {
		inner := sdl.Rect{
			X: x + checkboxTickInsetPx, Y: y + checkboxTickInsetPx,
			W: box - 2*checkboxTickInsetPx, H: box - 2*checkboxTickInsetPx,
		}
		wg.draw.Fill(inner, tick)
	}
	if !fit {
		wg.tips.Tooltip(hit, label) // the sentence the row could not fit is one hover away
	}
	if p.Clicked {
		return !value
	}
	return value
}

// truncateChopRunes and TruncateEllipsis mirror AO2's truncation: chop two characters, append one ellipsis, netting one
// character per pass (courtroom.cpp:6750-6754).
const truncateChopRunes = 2

const TruncateEllipsis = "…"

// Widgets.CheckboxLabelAvail is the label width inside an AO2 design rect after the tick box and gap.
func (wg *Widgets) CheckboxLabelAvail(r sdl.Rect) int32 {
	return r.W - CheckboxBoxPx - CheckboxLabelGapPx
}

// checkboxBoxY vertically centres the tick box in a design rect, floored at the rect's top: ThemeFitNative can shrink
// the rect below the 16 px box.
func checkboxBoxY(r sdl.Rect) int32 {
	if off := (r.H - CheckboxBoxPx) / 2; off > 0 {
		return r.Y + off
	}
	return r.Y
}

// Widgets.CheckboxIn is Checkbox fitted to a design rect (AO2 set_size_and_pos), for toggles narrower than their label. The box
// is centred vertically (floored at zero) and the label is clipped to the rest.
func (wg *Widgets) CheckboxIn(id WidgetID, r sdl.Rect, label string, value bool) bool {
	if wg.onRow != nil {
		wg.onRow(label, r.Y) // settings-search collect pass, as Checkbox does
	}
	box := CheckboxBoxPx
	b := sdl.Rect{X: r.X, Y: checkboxBoxY(r), W: box, H: box}
	// The hit area is the theme's rect, not the ink, so a truncated label does not shrink the click target. AO2 design
	// rects can overlap (aceattorney2x guard and additive overlap by 58 px); only the first one drawn takes the press.
	p := wg.input.Pressable(id, r, PressOpts{})
	wg.draw.Fill(b, faceColor(p, ColPanel, ColPanelHi))
	wg.draw.Border(b, ColAccent)
	if value {
		inner := sdl.Rect{
			X: b.X + checkboxTickInsetPx, Y: b.Y + checkboxTickInsetPx,
			W: box - 2*checkboxTickInsetPx, H: box - 2*checkboxTickInsetPx,
		}
		wg.draw.Fill(inner, ColAccent)
	}
	if avail := wg.CheckboxLabelAvail(r); avail > 0 {
		wg.text.LabelClipped(r.X+box+CheckboxLabelGapPx, b.Y, avail, label, ColText)
	}
	if p.Clicked {
		return !value
	}
	return value
}

// Widgets.SetRowCollector makes every labelled settings row report its label and y to collect; nil stops it.
func (wg *Widgets) SetRowCollector(collect func(label string, y int32)) { wg.onRow = collect }

// Widgets.CollectRow reports a labelled row to the row collector, if one is set.
func (wg *Widgets) CollectRow(label string, y int32) {
	if wg.onRow != nil {
		wg.onRow(label, y)
	}
}

const (
	editNone editOp = iota
	editLeft
	editRight
	editHome
	editEnd
	editDelete
	// Word-granular jumps (Ctrl+Left / Ctrl+Right) are ops so textField's one shift-extend rule covers them.
	editWordLeft
	editWordRight
)

// thumbDrag is a slider's or scrollbar's geometry along the axis its thumb moves on.
type thumbDrag struct {
	track, thumb int32 // the track's start and the thumb's length
	span         int32 // how far the thumb can travel
	vertical     bool
}

// dragThumb returns the value after this frame's drag. Only a press that began on the control takes it. A press on the
// thumb moves it from where it is; one on the bare track brings the thumb's centre there first.
func (wg *Widgets) dragThumb(id WidgetID, grab sdl.Rect, value, maxVal int32, d thumbDrag) int32 {
	if !wg.input.MouseDown() || d.span <= 0 {
		return value
	}
	took := wg.input.takePress(id, grab)
	x, y, dx, dy, ok := wg.input.Drag(id)
	if !ok {
		return value
	}
	pos, move := x, dx
	if d.vertical {
		pos, move = y, dy
	}
	press := pos - move
	if took {
		wg.dragFrom = value
		if at := press - d.track - value*d.span/maxVal; at < 0 || at >= d.thumb {
			wg.dragFrom = hvalue.Clamp(press-d.track-d.thumb/2, 0, d.span) * maxVal / d.span
		}
	}
	return hvalue.Clamp(wg.dragFrom+move*maxVal/d.span, 0, maxVal)
}

// Widgets.VScrollbar draws a proportional vertical scrollbar and returns the offset to draw the content at. scroll is
// where the caller wants it (scrolling moves it); the offset eases there through Scrolls and is clamped to [0,
// content-visible]. Dragging the thumb moves it directly; pressing the bare track scrolls a page toward the press. Draws
// nothing when everything fits.
func (wg *Widgets) VScrollbar(id WidgetID, track sdl.Rect, scroll, content, visible int32) int32 {
	logicalTrack := layout.Rect{X: float32(track.X), Y: float32(track.Y), W: float32(track.W), H: float32(track.H)}
	geometry := makeScrollbarGeometry(logicalTrack, float32(scroll), float32(content), float32(visible), false, true)
	if !geometry.visible {
		wg.scrolls.Jump(id, 0)
		return 0
	}
	maxScroll := int32(geometry.maxOffset)
	scroll = hvalue.Clamp(scroll, 0, maxScroll)
	grab := sdl.Rect{X: track.X - scrollGrabSlopPx, Y: track.Y, W: track.W + 2*scrollGrabSlopPx, H: track.H}
	entry := wg.scrolls.entry(id)
	if !wg.input.MouseDown() {
		entry.dragging = false
	}
	if wg.input.MouseDown() && geometry.span > 0 {
		took := wg.input.takePress(id, grab)
		_, y, _, dy, ok := wg.input.Drag(id)
		if ok && took {
			entry.dragStart = float32(scroll)
			entry.dragging = scrollbarPointIn(layout.Point{X: float32(track.X), Y: float32(y - dy)}, geometry.thumb)
			if !entry.dragging {
				scroll = hvalue.Clamp(scroll+scrollPageToward(float32(y-dy), geometry.thumb.Y, visible), 0, maxScroll)
			}
		}
		if ok && entry.dragging {
			scroll = hvalue.Clamp(int32(entry.dragStart+thumbDragOffset(geometry, float32(dy))), 0, maxScroll)
		}
	}
	scroll = wg.scrolls.follow(id, scroll, wg.scrolls.smooth() && !entry.dragging)
	scroll = hvalue.Clamp(scroll, 0, maxScroll)

	if !wg.draw.bareBox {
		wg.draw.Fill(track, ColPanel)
	}
	geometry = makeScrollbarGeometry(logicalTrack, float32(scroll), float32(content), float32(visible), false, true)
	col := sliderIdleThumbColor()
	if wg.draw.bareBox {
		col = ColLineHi
	}
	if wg.input.capture == id || wg.thumbHover(grab) {
		col = ColAccent
	}
	wg.draw.Fill(sdl.Rect{X: track.X, Y: int32(geometry.thumb.Y), W: track.W, H: int32(geometry.thumb.H)}, col)
	return scroll
}

// Slider draws a horizontal value slider over [0, maxVal] and returns the value. Like Widgets.VScrollbar it is drag-captured by
// id and hover-gated, and mouse-down on the track jumps the thumb. Any int in range. sliderWheelDivisor sets the wheel
// step to 1/100 of the range (at least 1), so percent sliders step by 1.
const sliderWheelDivisor = 100

func (wg *Widgets) Slider(id WidgetID, track sdl.Rect, value, maxVal int32) int32 {
	if maxVal <= 0 {
		return 0
	}
	value = hvalue.Clamp(value, 0, maxVal)
	const sliderThumbW = 10
	span := track.W - sliderThumbW
	if span < 0 {
		span = 0
	}
	grab := sdl.Rect{X: track.X - scrollGrabSlopPx, Y: track.Y - scrollGrabSlopPx, W: track.W + 2*scrollGrabSlopPx, H: track.H + 2*scrollGrabSlopPx}
	value = wg.dragThumb(id, grab, value, maxVal, thumbDrag{track: track.X, thumb: sliderThumbW, span: span})
	// Wheel over the track nudges the value by 1/sliderWheelDivisor of the range, at least 1. Claiming the wheel keeps
	// the page beneath from scrolling.
	if ticks := wg.input.takeWheel(wg.input.Hovering(grab)); ticks != 0 {
		step := maxVal / sliderWheelDivisor
		if step < 1 {
			step = 1
		}
		value += ticks * step
		value = hvalue.Clamp(value, 0, maxVal)
	}
	wg.draw.Fill(track, ColPanel)
	thumbX := track.X
	if span > 0 {
		thumbX = track.X + value*span/maxVal
	}
	if thumbX > track.X { // filled portion left of the thumb reads as "level"
		wg.draw.Fill(sdl.Rect{X: track.X, Y: track.Y, W: thumbX - track.X, H: track.H}, ColPanelHi)
	}
	col := sliderIdleThumbColor()
	if wg.input.capture == id || wg.thumbHover(grab) {
		col = ColAccent
	}
	wg.draw.Fill(sdl.Rect{X: thumbX, Y: track.Y, W: sliderThumbW, H: track.H}, col)
	return value
}

// Resize grip geometry: gripDots dots of gripDot px, gripDotStep apart, the first gripDotFirst px in from the corner.
const gripDots = 3

const gripDot = int32(2)

const gripDotStep = int32(4)

const gripDotFirst = int32(3)

// Widgets.ResizeGrip paints a bottom-right resize handle, a plate with accent dots up the diagonal, and shows the corner
// resize cursor over it.
func (wg *Widgets) ResizeGrip(grip sdl.Rect) {
	if wg.input.Hovering(grip) {
		wg.window.SetCursor(sdl.CursorResizeCorner)
	}
	wg.draw.Fill(grip, ColPanelHi)
	for i := range int32(gripDots) {
		d := gripDotFirst + i*gripDotStep
		wg.draw.Fill(sdl.Rect{X: grip.X + grip.W - d - gripDot, Y: grip.Y + grip.H - d - gripDot, W: gripDot, H: gripDot}, ColAccent)
	}
}

// Widgets owns shared widget state.
type Widgets struct {
	// onRow, when non-nil, receives every Checkbox's label and y for the settings search; nil in normal play.
	onRow    func(label string, y int32)
	dragFrom int32 // a slider's value when its drag began
	scrolls  *Scrolls
	draw     *Draw
	fonts    *Fonts
	input    *Input
	text     *Text
	tips     *Tips
	window   *Window
}

func newWidgets(dr *Draw, fo *Fonts, in *Input, tx *Text, tp *Tips, wn *Window, sc *Scrolls) *Widgets {
	return &Widgets{draw: dr, fonts: fo, input: in, text: tx, tips: tp, window: wn, scrolls: sc}
}
