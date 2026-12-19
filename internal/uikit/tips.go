package uikit

import (
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"time"
)

// Tips owns tooltips and hover previews.
type Tips struct {
	// tipAnchor is what the armed tip describes, unioned with any group rect; Tips.DrawTooltip keeps the box off it. Zero =
	// none.
	tipAnchor sdl.Rect
	// tipGroup is a container's claim on a run of child tooltips; one rect, as one tooltip can be armed per frame.
	tipGroup sdl.Rect
	// Cached word-wrap of the current tooltip, rebuilt only when the text or wrap width changes.
	tipWrapText string
	tipWrapW    int32
	tipWrapLn   []string
	// hover preview tracking
	hoverID    WidgetID
	hoverSince time.Time
	hoverRect  sdl.Rect // the currently-hovered preview trigger's rect (for the close-on-leave travel corridor)
	// Delayed-tooltip dwell (Tips.TooltipAfter), separate from hoverID so sprite-preview and tooltip dwells never clobber
	// each other.
	tipHoverID    WidgetID
	tipHoverSince time.Time
	// tipHoverDelay is the active delayed tooltip's dwell; Tips.NextHoverDue schedules the event-loop wake from it. Zero =
	// tooltipDwell.
	tipHoverDelay time.Duration
	// Hover-preview config, stamped once per frame from prefs, so Tips.HoverPreview is a pure read.
	hoverPreviewOn    bool
	hoverPreviewDelay time.Duration
	draw              *Draw
	input             *Input
	text              *Text
}

func newTips(dr *Draw, in *Input, tx *Text) *Tips {
	return &Tips{draw: dr, input: in, text: tx}
}

func (tp *Tips) beginFrame() {
	// A stale anchor would push a tooltip away from a widget no longer there.
	tp.tipAnchor, tp.tipGroup = sdl.Rect{}, sdl.Rect{}
}

// Tooltip placement from the pointer: right and below by default, flipped left or above on overflow.
const tipRightX = 16

const tipBelowY = 18

const tipLeftX = 8

const tipAboveY = 6

// tooltipMinW keeps a tooltip readable in a narrow window; tooltipBgAlpha is its backdrop.
const tooltipMinW = 40

const tooltipBgAlpha = 235

// Tips.NextHoverDue reports the nearest pending hover deadline, as a resting pointer generates no events.
// Deadlines already reached report ok=false: the reveal drew on the frame the dwell crossed.
func (tp *Tips) NextHoverDue() (time.Duration, bool) {
	due, ok := time.Duration(0), false
	consider := func(d time.Duration) {
		if d > 0 && (!ok || d < due) {
			due, ok = d, true
		}
	}
	if tp.tipHoverID != NoWidget {
		dwell := tp.tipHoverDelay // a custom Tips.TooltipAfterDelay dwell; 0 = the fixed default
		if dwell <= 0 {
			dwell = tooltipDwell
		}
		consider(dwell - time.Since(tp.tipHoverSince))
	}
	if tp.hoverPreviewOn && tp.hoverID != NoWidget {
		consider(tp.hoverPreviewDelay - time.Since(tp.hoverSince))
	}
	return due, ok
}

// Tips.HoverPreviewTrigger is the rect of the widget whose hover preview is armed; false when none is.
func (tp *Tips) HoverPreviewTrigger() (sdl.Rect, bool) { return tp.hoverRect, tp.hoverID != NoWidget }

// Tips.DisarmHoverPreview stops the hover preview's dwell, so a pointer still on its trigger does not open it again.
func (tp *Tips) DisarmHoverPreview() { tp.hoverID = NoWidget }

// Frame.Finish paints deferred overlays (open dropdown lists). Call after every screen draw of the frame. Tooltip arms a
// one-line hover hint for rect r; Tips.DrawTooltip paints it near the cursor at end of frame. It is skipped while a dropdown
// owns the pointer.
func (tp *Tips) Tooltip(r sdl.Rect, text string) {
	if text != "" && tp.input.Hovering(r) {
		tp.input.setTipText(text)
		tp.tipAnchor = UnionRect(r, tp.tipGroup)
	}
}

// Tips.TooltipGroup declares the surface a run of child tooltips belongs to, so the hint stays clear of the whole surface.
// Set it before the children and clear it with Tips.TooltipGroup(sdl.Rect{}) after.
func (tp *Tips) TooltipGroup(r sdl.Rect) { tp.tipGroup = r }

// tooltipDwell is how long the pointer must rest on a Tips.TooltipAfter target before its hint shows.
const tooltipDwell = 2 * time.Second

// Tips.TooltipAfter is Tooltip with a dwell: the hint shows after the pointer rests on r (keyed by id) for tooltipDwell.
func (tp *Tips) TooltipAfter(id WidgetID, r sdl.Rect, text string) {
	tp.TooltipAfterDelay(id, r, text, tooltipDwell)
}

// Tips.TooltipAfterDelay is Tips.TooltipAfter with a caller-chosen dwell. One shared timer (tipHoverID/tipHoverSince) backs both;
// moving off r or to another id resets it.
func (tp *Tips) TooltipAfterDelay(id WidgetID, r sdl.Rect, text string, delay time.Duration) {
	if text == "" || !tp.input.Hovering(r) {
		if tp.tipHoverID == id {
			tp.tipHoverID = NoWidget
		}
		return
	}
	if tp.tipHoverID != id {
		tp.tipHoverID = id
		tp.tipHoverSince = time.Now()
		tp.tipHoverDelay = delay // Tips.NextHoverDue schedules the wake off this
		return
	}
	if time.Since(tp.tipHoverSince) >= delay {
		tp.input.setTipText(text)
		tp.tipAnchor = UnionRect(r, tp.tipGroup)
	}
}

const tooltipMargin = 8 // keep the tooltip box this far inside the window edges

const tooltipPad = 6 // inner padding around the text

const tooltipLineH = 18 // wrapped-line pitch

const tooltipMaxLn = 10 // line cap so a huge description can't wallpaper the screen (Text.Wrap ellipsizes)

const tooltipMaxW = 460 // preferred max text width before it word-wraps

// tipBox places a tooltip of size boxW×boxH near the cursor (mx,my): offset to the lower-right, flipped on overflow,
// then clamped so the whole box stays inside the w×h window. Pure. avoid is the armed tip's anchor (Ctx.Tips.tipAnchor).
// tipBox tries the four cursor-relative corners, then two flush placements clear of avoid, and takes the first fully
// on-screen and clear of it. If none qualifies it returns the cursor-relative result, so on-screen always wins. A zero
// avoid gives the cursor-relative placement.
func tipBox(mx, my, boxW, boxH, w, h int32, avoid sdl.Rect) sdl.Rect {
	base := tipBoxDefault(mx, my, boxW, boxH, w, h)
	if avoid.W <= 0 || avoid.H <= 0 {
		return base
	}
	if _, hit := base.Intersect(&avoid); !hit {
		return base
	}
	// Alternatives in order: the other three cursor corners, then flush above and below avoid. The flush ones serve a
	// bottom-corner icon strip, where every cursor-relative corner lands on the strip's neighbours.
	for _, cand := range [...]sdl.Rect{
		tipBoxAt(mx+tipRightX, my-boxH-tipAboveY, boxW, boxH, w, h),
		tipBoxAt(mx-boxW-tipLeftX, my+tipBelowY, boxW, boxH, w, h),
		tipBoxAt(mx-boxW-tipLeftX, my-boxH-tipAboveY, boxW, boxH, w, h),
		tipBoxAt(base.X, avoid.Y-boxH-tooltipMargin, boxW, boxH, w, h),
		tipBoxAt(base.X, avoid.Y+avoid.H+tooltipMargin, boxW, boxH, w, h),
	} {
		if _, hit := cand.Intersect(&avoid); !hit {
			return cand
		}
	}
	return base // nothing dodges it: staying on-screen wins over staying clear
}

// tipBoxDefault is the cursor-relative placement: offset to the lower-right, flip on overflow, then clamp.
func tipBoxDefault(mx, my, boxW, boxH, w, h int32) sdl.Rect {
	x := mx + tipRightX
	if x+boxW > w-tooltipMargin {
		x = mx - boxW - tipLeftX // flip left of the pointer
	}
	if x+boxW > w-tooltipMargin {
		x = w - tooltipMargin - boxW // still over (box wider than the flip room): pin to the right edge
	}
	if x < tooltipMargin {
		x = tooltipMargin
	}
	y := my + tipBelowY
	if y+boxH > h-tooltipMargin {
		y = my - boxH - tipAboveY // flip above the pointer
	}
	if y+boxH > h-tooltipMargin {
		y = h - tooltipMargin - boxH
	}
	if y < tooltipMargin {
		y = tooltipMargin
	}
	return sdl.Rect{X: x, Y: y, W: boxW, H: boxH}
}

// tipBoxAt clamps one candidate top-left inside the window; every alternative shares it so none can escape the window.
func tipBoxAt(x, y, boxW, boxH, w, h int32) sdl.Rect {
	if x+boxW > w-tooltipMargin {
		x = w - tooltipMargin - boxW
	}
	if x < tooltipMargin {
		x = tooltipMargin
	}
	if y+boxH > h-tooltipMargin {
		y = h - tooltipMargin - boxH
	}
	if y < tooltipMargin {
		y = tooltipMargin
	}
	return sdl.Rect{X: x, Y: y, W: boxW, H: boxH}
}

// Tips.DrawTooltip paints the armed hover hint near the cursor. Long text word-wraps to a capped width (cached in
// tipWrapText/W) and the box is clamped on-screen. Called last in the frame.
func (tp *Tips) DrawTooltip(w, h int32) {
	if tp.input.tipTextValue() == "" {
		return
	}
	// Wrap to the smaller of the preferred max and the window width (minus margins/pad).
	maxW := int32(tooltipMaxW)
	if lim := w - 2*tooltipMargin - 2*tooltipPad; maxW > lim {
		maxW = lim
	}
	maxW = max(maxW, tooltipMinW)
	if tp.tipWrapText != tp.input.tipTextValue() || tp.tipWrapW != maxW { // re-wrap only when the text or width changed
		tp.tipWrapLn = tp.text.Wrap(tp.input.tipTextValue(), maxW, tooltipMaxLn)
		tp.tipWrapText, tp.tipWrapW = tp.input.tipTextValue(), maxW
	}
	lines := tp.tipWrapLn
	if len(lines) == 0 {
		return
	}
	boxW := int32(0)
	for _, ln := range lines {
		if tw := tp.text.Width(ln); tw > boxW {
			boxW = tw
		}
	}
	boxW += 2 * tooltipPad
	boxH := int32(len(lines))*tooltipLineH + 2*tooltipPad
	box := tipBox(tp.input.mouseX, tp.input.mouseY, boxW, boxH, w, h, tp.tipAnchor)
	tp.draw.Fill(box, sdl.Color{A: tooltipBgAlpha})
	tp.draw.Border(box, ColAccent)
	ty := box.Y + tooltipPad
	for _, ln := range lines {
		tp.text.Label(box.X+tooltipPad, ty, ln, ColText)
		ty += tooltipLineH
	}
}

// Tips.HoverPreview tracks dwell time on a widget id and returns true when the full-size preview should show: after the
// hover dwell, or instantly on right-click. The Settings previews toggle gates only the dwell path.
func (tp *Tips) HoverPreview(id WidgetID, r sdl.Rect) bool {
	if !tp.input.Hovering(r) {
		if tp.hoverID == id {
			tp.hoverID = NoWidget
		}
		return false
	}
	tp.hoverRect = r // remember the hovered trigger's rect for the close-on-leave corridor
	if tp.input.RightClicked() {
		tp.hoverID = id // pin it so close-on-leave keeps the box up after an instant open
		return true
	}
	if !tp.hoverPreviewOn {
		// Dwell disabled: never start a preview from hover. hoverID is left alone so a right-click-opened box keeps its
		// trigger (close-on-leave); each trigger clears its own id when the cursor leaves.
		return false
	}
	if tp.hoverID != id {
		tp.hoverID = id
		tp.hoverSince = time.Now()
		return false
	}
	return time.Since(tp.hoverSince) >= tp.hoverPreviewDelay
}

// Tips.SetHoverPreview stamps the per-frame sprite-preview config (enabled + dwell); App.Frame calls it before any screen.
func (tp *Tips) SetHoverPreview(on bool, delay time.Duration) {
	tp.hoverPreviewOn = on
	tp.hoverPreviewDelay = delay
}
