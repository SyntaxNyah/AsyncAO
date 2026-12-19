package ui

import (
	"strings"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/helper/value"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// The compact bottom-right toolbox and its per-piece hide/show panel draw in normal play and in the layout editor.

// Collapsed it is a slim grip; on hover it expands left into icon chips with tooltips. It draws every frame, so chips
// are a fixed slice with constant labels, and the reveal is pure hover state that can't wake the render loop when idle.

const (
	// compactGripW/H size the collapsed grip; its height matches a chip so the expanded strip shares a baseline.
	compactGripW = int32(18)
	compactGripH = int32(22)
	// compactChipH / compactChipPad size an expanded icon chip and its inner text pad.
	compactChipH   = int32(22)
	compactChipPad = int32(8)
	// compactToolboxMargin insets the strip from the window's bottom-right corner.
	compactToolboxMargin = int32(4)
	// compactHoverPad grows the grip's hover target so the strip doesn't collapse when the cursor grazes a chip's edge.
	compactHoverPad = int32(6)
	// toolboxIconPad keeps the icon off the chip border.
	toolboxIconPad = int32(5)
	// toolboxRingAlpha is the grip's accent ring until first expanded (!ToolboxSeen); static so it never wakes the
	// loop.
	toolboxRingAlpha = uint8(90)
	// toolboxPiecesRowPitch is the per-piece checkbox row pitch.
	toolboxPiecesRowPitch = int32(26)
	// toolboxPiecesMaxH clamps the panel's height for a short window; the body scrolls inside it.
	toolboxPiecesMaxH = int32(360)
	// toolboxPiecesW is the panel's fixed width.
	toolboxPiecesW = int32(300)
	// toolboxPiecesCols is the column count of the panel's control/roster button grids.
	toolboxPiecesCols = int32(2)
)

// iconKind selects a glyph drawToolIcon composes from axis-aligned rects, since no glyph font can be relied on.
type iconKind int

const (
	iconEdit   iconKind = iota // a diagonal-stepped 3-rect pencil
	iconEyeOff                 // a horizontal lens bar with a slash
	iconPin                    // a head rect over a vertical stem
	iconGrid                   // a 2×2 block of small rects
	// The Music panel's header row: AO2 uses Qt pixmaps here, and a font glyph can show as a missing-character box.
	iconStop        // an inset filled square (matches KFO's stop button)
	iconDice        // a bordered square with five pips — "play a random song"
	iconExpandAll   // a bordered box with a plus bar
	iconCollapseAll // a bordered box with a minus bar
	iconKebab       // three stacked squares — the overflow menu
	// iconPopOut is the sprite preview's pop-out toggle: a window outline with a smaller filled one up and to the
	// right.
	iconPopOut
)

// drawToolIcon paints the glyph for k inside r using only c.Draw.Fill rects, so it stays allocation-free.
func drawToolIcon(c *uikit.Ctx, k iconKind, r sdl.Rect, col sdl.Color) {
	// The chip rect inset by toolboxIconPad on every side.
	ix, iy := r.X+toolboxIconPad, r.Y+toolboxIconPad
	iw, ih := r.W-2*toolboxIconPad, r.H-2*toolboxIconPad
	if iw <= 0 || ih <= 0 {
		return
	}
	switch k {
	case iconEdit:
		// A pencil: three stepped squares along the diagonal plus a nib square.
		step := iw / 4
		if step < 2 {
			step = 2
		}
		th := step
		for i := int32(0); i < 3; i++ {
			bx := ix + i*step
			by := iy + ih - th - i*step
			if by < iy {
				by = iy
			}
			c.Draw.Fill(sdl.Rect{X: bx, Y: by, W: th, H: th}, col)
		}
		c.Draw.Fill(sdl.Rect{X: ix, Y: iy + ih - th/2, W: th, H: th / 2}, col)
	case iconEyeOff:
		// A lens bar with a thin bar crossing it: an eye struck through.
		lensH := ih / 3
		lensY := iy + (ih-lensH)/2
		c.Draw.Fill(sdl.Rect{X: ix, Y: lensY, W: iw, H: lensH}, col)
		// The slash is two offset segments.
		slashH := ih / 5
		if slashH < 2 {
			slashH = 2
		}
		c.Draw.Fill(sdl.Rect{X: ix, Y: iy + ih - slashH, W: iw / 2, H: slashH}, col)
		c.Draw.Fill(sdl.Rect{X: ix + iw/2, Y: iy, W: iw / 2, H: slashH}, col)
	case iconPin:
		// A pushpin: a wide head over a narrow stem.
		headH := ih / 3
		c.Draw.Fill(sdl.Rect{X: ix, Y: iy, W: iw, H: headH}, col)
		stemW := iw / 4
		if stemW < 2 {
			stemW = 2
		}
		c.Draw.Fill(sdl.Rect{X: ix + (iw-stemW)/2, Y: iy + headH, W: stemW, H: ih - headH}, col)
	case iconGrid:
		// A 2x2 block of small squares.
		gap := iw / 8
		if gap < 1 {
			gap = 1
		}
		cw := (iw - gap) / 2
		ch := (ih - gap) / 2
		c.Draw.Fill(sdl.Rect{X: ix, Y: iy, W: cw, H: ch}, col)
		c.Draw.Fill(sdl.Rect{X: ix + cw + gap, Y: iy, W: cw, H: ch}, col)
		c.Draw.Fill(sdl.Rect{X: ix, Y: iy + ch + gap, W: cw, H: ch}, col)
		c.Draw.Fill(sdl.Rect{X: ix + cw + gap, Y: iy + ch + gap, W: cw, H: ch}, col)
	case iconStop:
		// One filled square, inset so it reads as a symbol.
		in := iw / 6
		c.Draw.Fill(sdl.Rect{X: ix + in, Y: iy + in, W: iw - 2*in, H: ih - 2*in}, col)
	case iconDice:
		// A bordered square with five pips, the smallest die face readable at 22 px.
		box := sdl.Rect{X: ix, Y: iy, W: iw, H: ih}
		c.Draw.Border(box, col)
		pip := iw / 5
		if pip < 2 {
			pip = 2
		}
		cx, cy := ix+(iw-pip)/2, iy+(ih-pip)/2
		off := iw / 4
		for _, p := range [...]sdl.Point{
			{X: cx, Y: cy},
			{X: cx - off, Y: cy - off}, {X: cx + off, Y: cy - off},
			{X: cx - off, Y: cy + off}, {X: cx + off, Y: cy + off},
		} {
			c.Draw.Fill(sdl.Rect{X: p.X, Y: p.Y, W: pip, H: pip}, col)
		}
	case iconExpandAll, iconCollapseAll:
		// A bordered box with a minus bar, plus a vertical bar for expand: the same language as the "[+]" / "[-]"
		// markers.
		box := sdl.Rect{X: ix, Y: iy, W: iw, H: ih}
		c.Draw.Border(box, col)
		th := ih / 5
		if th < 2 {
			th = 2
		}
		barW := iw / 2
		c.Draw.Fill(sdl.Rect{X: ix + (iw-barW)/2, Y: iy + (ih-th)/2, W: barW, H: th}, col)
		if k == iconExpandAll {
			barH := ih / 2
			c.Draw.Fill(sdl.Rect{X: ix + (iw-th)/2, Y: iy + (ih-barH)/2, W: th, H: barH}, col)
		}
	case iconKebab:
		// Three stacked squares down the centre.
		sq := iw / 4
		if sq < 2 {
			sq = 2
		}
		gap := (ih - 3*sq) / 4
		if gap < 1 {
			gap = 1
		}
		x := ix + (iw-sq)/2
		for i := int32(0); i < 3; i++ {
			c.Draw.Fill(sdl.Rect{X: x, Y: iy + gap + i*(sq+gap), W: sq, H: sq}, col)
		}
	case iconPopOut:
		small := iw * 3 / 5
		if small < 2 {
			small = 2
		}
		smallH := ih * 3 / 5
		if smallH < 2 {
			smallH = 2
		}
		c.Draw.Border(sdl.Rect{X: ix, Y: iy + ih - smallH, W: small, H: smallH}, col)
		// The popped-out window is filled so the two read as distinct without a third colour.
		c.Draw.Fill(sdl.Rect{X: ix + iw - small, Y: iy, W: small, H: smallH}, col)
	}
}

// compactChip is one icon chip: its tooltip carries the full word, and run is a method value so nothing allocates.
type compactChip struct {
	icon iconKind
	tip  string
	run  func(a *App)
}

// Dwell-tooltip ids are stable values: Tips.TooltipAfter keys its timer on the id, and deriving one must not allocate.
var (
	toolboxTipIDCollapsed = uikit.ID("toolbox:collapsed")
	toolboxTipIDGrip      = uikit.ID("toolbox:grip")
	toolboxChipTipID      = uikit.ID("toolbox:chip")
)

// compactToolboxChips is the fixed chip set, right to left from the grip: Pin, Edit layout, Hide-UI.
var compactToolboxChips = []compactChip{
	{iconPin, "Pin the toolbox open (press again or the grip to unpin)", (*App).compactTogglePin},
	{iconEdit, "Edit layout — drag & resize every box", (*App).compactEditLayout},
	{iconEyeOff, "Hide UI pieces — per-piece show/hide list", (*App).compactHideUI},
}

func (a *App) compactEditLayout() { a.openLayoutEditor() }

// compactTogglePin pins the flyout; unpinning also closes the per-piece panel so a later hover doesn't reveal it.
func (a *App) compactTogglePin() {
	a.toolboxPinned = !a.toolboxPinned
	if !a.toolboxPinned {
		a.closeToolboxPieces()
	}
}

var toolboxPiecesLayerID = floatID{layer: floatPieces}.widgetID()

func (a *App) openToolboxPieces() {
	a.toolboxPinned = true
	a.ctx.Layers.Open(toolboxPiecesLayerID, uikit.LayerFloating, uikit.CloseOpts{Escape: true})
}

func (a *App) closeToolboxPieces() {
	a.ctx.Layers.Close(toolboxPiecesLayerID)
	a.toolboxFilter = ""
	a.toolboxFilterLower = ""
}

// compactHideUI toggles the per-piece panel. Opening also pins, because the panel only shows while pinned.
func (a *App) compactHideUI() {
	if a.ctx.Layers.IsOpen(toolboxPiecesLayerID) {
		a.closeToolboxPieces()
		return
	}
	a.openToolboxPieces()
}

// drawCompactToolboxInPass paints what fenceCompactToolbox decided this frame, so blocking and pixels can't disagree.
func (a *App) drawCompactToolboxInPass() {
	if !a.toolboxFence.set {
		return
	}
	a.drawCompactToolbox(uikit.ID("App.drawCompactToolboxInPass/drawCompactToolbox"), a.toolboxFence)
}

// drawCompactToolboxOverEditor draws post-courtroom over an armed editor, inside its layer, force-expanded.
// It stands down if the in-pass site already drew: a hotkey can arm the editor mid-pass (handleHotkeys), and drawing
// twice would hit-test the chips twice on one click, toggling the pin straight back.
func (a *App) drawCompactToolboxOverEditor(w, h int32) {
	if a.toolboxFence.set {
		return
	}
	a.drawCompactToolbox(uikit.ID("App.drawCompactToolboxOverEditor/drawCompactToolbox"), a.decideCompactToolbox(w, h))
}

// drawCompactToolbox paints the grip and, while hovered or pinned, the chips, from an already-decided answer. Not drawn
// when hidden via panelToolbox. While a layout editor is armed it draws post-courtroom.
func (a *App) drawCompactToolbox(id uikit.WidgetID, state compactToolboxFrameState) {
	if !state.draws {
		return
	}
	c := a.ctx
	// From state, not a fresh compactToolboxStripRect call: the blocked rect is the painted rect. A moved toolbox carries
	// its grip, which derives from the strip.
	strip := state.strip
	grip := compactToolboxGripRect(strip)
	hoverArea := compactToolboxHoverRect(grip)
	if !a.layoutEditorArmed() && c.Layers.Begin(compactToolboxLayerID, strip) {
		defer c.Layers.End()
	}
	expanded := state.expanded

	if expanded && !a.d.Prefs.Load().ToolboxSeen {
		// First expand stops the ring. The setter is idempotent, so no per-frame markDirty once seen.
		a.d.Prefs.Update(func(sn *config.Settings) { sn.ToolboxSeen = true })
	}

	if !expanded {
		// A drawn hamburger rather than a glyph, so it renders on any font.
		c.Draw.Fill(grip, sdl.Color{R: 0, G: 0, B: 0, A: 120})
		barW := grip.W - 8
		for i := int32(0); i < 3; i++ {
			bar := sdl.Rect{X: grip.X + 4, Y: grip.Y + 5 + i*5, W: barW, H: 2}
			c.Draw.Fill(bar, sdl.Color{R: 200, G: 200, B: 210, A: 180})
		}
		if !a.d.Prefs.Load().ToolboxSeen {
			// Static, not a pulse, so it never registers an animating frame and wakes the loop.
			ring := sdl.Rect{X: grip.X - 1, Y: grip.Y - 1, W: grip.W + 2, H: grip.H + 2}
			c.Draw.Border(ring, sdl.Color{R: uikit.ColAccent.R, G: uikit.ColAccent.G, B: uikit.ColAccent.B, A: toolboxRingAlpha})
		}
		c.Tips.TooltipAfter(toolboxTipIDCollapsed, hoverArea, "Toolbox — hover or click for Edit layout & Hide UI")
		return
	}

	// The strip stays sharp-cornered because the grip overlaps its right end and a rounded strip would show corner
	// nubs.
	c.Draw.Fill(strip, sdl.Color{R: 0, G: 0, B: 0, A: 205})
	c.Draw.Border(strip, uikit.ColAccent)
	x := grip.X // chips fan LEFT from the grip's left edge (grip is derived from the strip)
	// Accent colours show where the strip folds back to and whether it is pinned.
	gripCol := uikit.ColPanelHi
	if a.toolboxPinned {
		gripCol = uikit.ColAccent
	}
	c.Draw.Fill(grip, gripCol)
	for i := int32(0); i < 3; i++ {
		bar := sdl.Rect{X: grip.X + 4, Y: grip.Y + 5 + i*5, W: grip.W - 8, H: 2}
		c.Draw.Fill(bar, uikit.ColText)
	}
	// Clicking the grip toggles the pin, except while a layout editor is armed: there it is the drag handle, and the
	// same press already grabbed the toolbox, so a toggle would double-fire.
	editing := a.classicEdit || a.layoutEdit
	// Overlay blocking keeps widgets drawn under us from the press. The one double-fire is closed by
	// drawCompactToolboxOverEditor's check.
	if !editing && c.Input.Pressable(id.With("grip"), grip, uikit.PressOpts{}).Clicked {
		a.compactTogglePin()
	}
	gripTip := "Toolbox — click to pin/unpin"
	if editing {
		gripTip = "Toolbox — drag this grip to move it"
	}
	// The strip sits on the theme's bottom-right buttons, so an instant hint would cover them as the cursor sweeps
	// past: Tips.TooltipAfter makes it deliberate, and Tips.TooltipGroup keeps the box off the strip and its neighbouring chips.
	c.Tips.TooltipGroup(strip)
	c.Tips.TooltipAfter(toolboxTipIDGrip, grip, gripTip)
	for i, ch := range compactToolboxChips {
		cw := compactChipH // square icon chip
		x -= cw + 4
		chip := sdl.Rect{X: x, Y: grip.Y + (compactGripH-compactChipH)/2, W: cw, H: compactChipH}
		press := c.Input.Pressable(id.With("chip").At(i), chip, uikit.PressOpts{})
		hover := press.Hover
		bg := uikit.ColPanel
		if hover {
			bg = uikit.ColPanelHi
		}
		// The Pin and Hide-UI chips show their state, so both read as toggles.
		if (ch.icon == iconPin && a.toolboxPinned) || (ch.icon == iconEyeOff && a.ctx.Layers.IsOpen(toolboxPiecesLayerID)) {
			bg = uikit.ColAccent
		}
		// The background follows the chrome shape; the icon stays sharp, like a shaped button's text.
		c.Draw.FillShaped(chip, bg)
		c.Draw.BorderShaped(chip, uikit.ColAccent)
		iconCol := uikit.ColText
		if !hover {
			iconCol = uikit.ColTextDim
		}
		drawToolIcon(c, ch.icon, chip, iconCol)
		if press.Clicked {
			ch.run(a)
		}
		c.Tips.TooltipAfter(toolboxChipTipID.At(i), chip, ch.tip)
	}
	c.Tips.TooltipGroup(sdl.Rect{}) // the strip's claim ends with its chips
	// The per-piece panel draws post-courtroom (drawToolboxPieces), reachable by hotkey when the grip is hidden.
}

// compactToolboxDefaultWidth is the expanded strip's intrinsic width: the grip plus one spaced square chip per chip.
func compactToolboxDefaultWidth() int32 {
	stripW := compactGripW
	for range compactToolboxChips {
		stripW += compactChipH + 4
	}
	return stripW
}

// compactToolboxDefaultRect is the slotToolbox default: bottom-right, inset by compactToolboxMargin.
func (a *App) compactToolboxDefaultRect(w, h int32) sdl.Rect {
	stripW := compactToolboxDefaultWidth()
	gripY := h - compactGripH - compactToolboxMargin
	return sdl.Rect{X: w - stripW - compactToolboxMargin, Y: gripY, W: stripW, H: compactGripH}
}

// compactToolboxGripRect is the grip at the strip's right end, the drag handle in the editor (like a title bar).
func compactToolboxGripRect(strip sdl.Rect) sdl.Rect {
	return sdl.Rect{X: strip.X + strip.W - compactGripW, Y: strip.Y, W: compactGripW, H: compactGripH}
}

// compactToolboxHoverRect pads the grip's hover target on the left, top and bottom but not the right: X moves left by
// the pad and W grows by it, so X+W is unchanged. The reveal test and the collapsed tooltip share it.
func compactToolboxHoverRect(grip sdl.Rect) sdl.Rect {
	return sdl.Rect{X: grip.X - compactHoverPad, Y: grip.Y - compactHoverPad,
		W: grip.W + compactHoverPad, H: grip.H + 2*compactHoverPad}
}

// compactToolboxExpanded reports whether the chip strip paints; an armed layout editor forces it. Evaluated once, by
// decideCompactToolbox: at draw time handleHotkeys may have flipped classicEdit / layoutEdit, and the answers would
// differ.
func (a *App) compactToolboxExpanded(strip, grip sdl.Rect) bool {
	c := a.ctx
	return a.classicEdit || a.layoutEdit || a.toolboxPinned ||
		c.Input.Hovering(compactToolboxHoverRect(grip)) || c.Input.Hovering(strip)
}

// compactToolboxFrameState is the one answer blocking and draw share for a frame. Blocking is published at the top of the
// pass and painting happens at the bottom, and handleHotkeys and drawCourtroomModals sit between; disagreeing would eat
// clicks over pixels nothing painted.
type compactToolboxFrameState struct {
	// set means the in-pass site owns the toolbox this frame; false means the post-courtroom site does.
	set bool
	// draws is false when hidden via panelToolbox or a modal took the screen before the draw.
	draws bool
	// expanded means the chip strip paints, which is also when blocking was published.
	expanded bool
	// strip is the one rect published and painted.
	strip sdl.Rect
}

var compactToolboxLayerID = uikit.ID("App.compactToolbox/layer")

// decideCompactToolbox computes that answer. It must run inside the pass, below the theme dispatch, because
// a.toolboxThemeRectOn is cleared every frame by drawCourtroom and re-armed only by drawCourtroomThemed.
func (a *App) decideCompactToolbox(w, h int32) compactToolboxFrameState {
	state := compactToolboxFrameState{set: true}
	if a.panelHidden(panelToolbox) {
		return state // drawCompactToolbox early-returns; nothing is painted, so nothing is fenced
	}
	// In normal play the commands live on the Extras menu, the palette and the hotkeys; the strip draws only under an
	// armed layout editor, where the menu bar stands down.
	if !a.classicEdit && !a.layoutEdit {
		return state
	}
	state.draws = true
	state.strip = a.compactToolboxStripRect(w, h)
	state.expanded = a.compactToolboxExpanded(state.strip, compactToolboxGripRect(state.strip))
	return state
}

// fenceCompactToolbox records this frame's answer and publishes the painted strip as an overlay, so a press on a chip
// doesn't also fire the theme button under it, which drew earlier in the same pass. Called inside the courtroom pass.
// Publishes nothing unless the expanded strip paints: with an armed editor (the answer stays unset, so the
// post-courtroom site draws), a return-to-top modal open, hidden, or collapsed, it would eat clicks over empty pixels.
func (a *App) fenceCompactToolbox(w, h int32) {
	c := a.ctx
	a.toolboxFence = compactToolboxFrameState{}
	if a.classicEdit || a.layoutEdit {
		return
	}
	if a.courtroomModalUp() {
		// set with draws=false: the in-pass site still owns it but never gets there.
		a.toolboxFence.set = true
		return
	}
	a.toolboxFence = a.decideCompactToolbox(w, h)
	if !a.toolboxFence.expanded {
		return
	}
	if c.Layers.Begin(compactToolboxLayerID, a.toolboxFence.strip) {
		c.Layers.End()
	}
}

// compactToolboxStripRect is the strip's footprint (grip + chips), routed through the slotToolbox override.
// The editor's over-toolbox test shares it; it stays allocation-free.
func (a *App) compactToolboxStripRect(w, h int32) sdl.Rect {
	def := a.compactToolboxDefaultRect(w, h)
	// A theme's "asyncao_toolbox" rect wins over the classic slot, as asyncao_ic_fx does over slotICFx. Keep W/H;
	// clamp.
	if a.toolboxThemeRectOn {
		cur := def
		cur.X = value.Clamp(a.toolboxThemeRect.X, compactToolboxMargin, w-def.W-compactToolboxMargin)
		cur.Y = value.Clamp(a.toolboxThemeRect.Y, compactToolboxMargin, h-def.H-compactToolboxMargin)
		return cur
	}
	cur := def
	if ov, ok := a.classicOv[slotToolbox]; ok {
		cur = a.anchoredRect(slotToolbox, ov, w, h) // fracToRect unless the slot is window-pinned
		// Move-only: the override's fraction would scale W/H on a resized window, so keep only X/Y and the intrinsic
		// size. Clamped so a moved toolbox can't end up off a smaller window, where it could not be grabbed.
		cur.W, cur.H = def.W, def.H
		cur.X = value.Clamp(cur.X, compactToolboxMargin, w-def.W-compactToolboxMargin)
		cur.Y = value.Clamp(cur.Y, compactToolboxMargin, h-def.H-compactToolboxMargin)
	}
	// Registered inline, not via slotRect, so the editor's drag base gets the normalized W/H.
	if a.classicEdit {
		a.regSlot(slotToolbox, cur, def)
	}
	return cur
}

// editOverToolbox reports the cursor over the strip or the open pieces panel, so the editors leave that press to it.
func (a *App) editOverToolbox(w, h int32) bool {
	c := a.ctx
	// The chips stay live buttons, so suppress a slot move over them. The grip is excluded: it is the drag handle, and
	// a press there must reach the editor. With the themed rect on, the themed editor owns the whole strip as a normal
	// box.
	if !a.toolboxThemeRectOn && !a.panelHidden(panelToolbox) {
		strip := a.compactToolboxStripRect(w, h)
		grip := compactToolboxGripRect(strip)
		if c.Input.Hovering(strip) && !c.Input.Hovering(grip) {
			return true // over a chip, not the grip
		}
	}
	// The pieces panel takes its own input post-courtroom, so a press under it must not grab a box.
	if a.toolboxPinned && a.ctx.Layers.IsOpen(toolboxPiecesLayerID) && c.Input.Hovering(a.toolboxPiecesRect(w, h)) {
		return true
	}
	return false
}

// toolboxPiecesMinW / toolboxPiecesMinH bound a resized panel: filter box and Close side by side; header, row, footer.
const (
	toolboxPiecesMinW = 200
	toolboxPiecesMinH = toolboxPiecesHeaderH + toolboxPiecesFooterH + toolboxPiecesRowPitch
)

// toolboxPiecesRect is wherever the user last dragged the panel (a floatWin), or bottom-right the first time.
// The courtroom's pointer fence and the draw share it, as a mismatch leaks a click through the panel.
func (a *App) toolboxPiecesRect(w, h int32) sdl.Rect {
	panelH := a.toolboxPiecesContentH() + toolboxPiecesHeaderH + toolboxPiecesFooterH
	if panelH > toolboxPiecesMaxH {
		panelH = toolboxPiecesMaxH
	}
	// Leave the toolbox strip and a small margin below.
	maxH := h - (compactGripH + 2*compactToolboxMargin) - toolboxPiecesTopGap
	panelH = value.Clamp(panelH, toolboxPiecesMinH, maxH)
	pw := toolboxPiecesW
	if pw > w-2*compactToolboxMargin {
		pw = w - 2*compactToolboxMargin
	}
	// Never placed and nothing saved: keep the original corner.
	if !a.piecesWin.placed {
		if r, ok := a.seedPanelFromSlot(&a.piecesWin, slotPanelPieces, pw, panelH, toolboxPiecesMinW, toolboxPiecesMinH, w, h); ok {
			return r
		}
		x := w - pw - compactToolboxMargin
		y := h - compactGripH - compactToolboxMargin - toolboxPiecesTopGap - panelH
		if y < compactToolboxMargin {
			y = compactToolboxMargin
		}
		return sdl.Rect{X: x, Y: y, W: pw, H: panelH}
	}
	return a.piecesWin.rect(pw, panelH, toolboxPiecesMinW, toolboxPiecesMinH, w, h)
}

const (
	// toolboxPiecesHeaderH holds the title and filter box, outside the scroll body so the filter never scrolls away.
	toolboxPiecesHeaderH = int32(56)
	// toolboxPiecesFooterH is the fixed footer (Close button).
	toolboxPiecesFooterH = int32(34)
	// toolboxPiecesTopGap separates the panel from the toolbox strip.
	toolboxPiecesTopGap = int32(6)
	// toolboxFilterH / toolboxFilterY size and place the filter box in the header; its width is panel.W - 2*pad.
	toolboxFilterH = int32(22)
	toolboxFilterY = int32(28)
)

// toolboxPieceSearch maps each hideable id to its lowered searchable text, built once, so per-row matching allocates
// nothing. The query is lowered only when it changes.
var toolboxPieceSearch = buildToolboxPieceSearch()

func buildToolboxPieceSearch() map[string]string {
	m := make(map[string]string, len(hideablePanels)+len(hideableButtons)+len(hideableRosterButtons))
	for _, p := range hideablePanels {
		m[p.id] = strings.ToLower(p.label + " " + p.short)
	}
	for _, b := range hideableButtons {
		m[b.id] = strings.ToLower(b.label)
	}
	for _, b := range hideableRosterButtons {
		m[b.id] = strings.ToLower(b.label)
	}
	return m
}

// toolboxPieceMatches: an empty query matches everything; both operands are already lowered.
func toolboxPieceMatches(id, queryLower string) bool {
	if queryLower == "" {
		return true
	}
	return strings.Contains(toolboxPieceSearch[id], queryLower)
}

// toolboxPiecesContentH is the unfiltered scroll height: chrome list, control-button grid (new default only), roster.
func (a *App) toolboxPiecesContentH() int32 {
	rows := int32(len(hideablePanels))
	if !a.d.Prefs.Load().LegacyDevTheme {
		btnRows := (int32(len(hideableButtons)) + toolboxPiecesCols - 1) / toolboxPiecesCols
		rows += 1 + btnRows // +1 sub-heading row
	}
	rosterRows := (int32(len(hideableRosterButtons)) + toolboxPiecesCols - 1) / toolboxPiecesCols
	rows += 1 + rosterRows // +1 sub-heading row
	return rows*toolboxPiecesRowPitch + 8
}

// mouseLifelines are a mouse user's routes back to the client's controls; hiding the last one is refused. Three,
// because ctrlSettingsSlot draws only on the classic path, so a themed user has just the other two.
var mouseLifelines = [...]string{panelToolbox, ctrlSettingsSlot, panelMenuBar}

// toggleChromePanel flips a piece from the keyboard and says which way: these binds exist for when you can't see the
// panel. Goes through setPanelHiddenGuarded because a hotkey that strands you is worse than none.
func (a *App) toggleChromePanel(id, label string) {
	hide := !a.panelHidden(id)
	a.setPanelHiddenGuarded(id, hide)
	if a.panelHidden(id) != hide {
		return // refused by the guard, which has set its own explanatory toast
	}
	a.warnLine = label + " shown"
	if hide {
		a.warnLine = label + " hidden"
	}
	a.warnAt = time.Now()
}

// setPanelHiddenGuarded refuses to hide the last mouse lifeline, with a toast. Wholesale hidden-set writes normalize
// the same rule in seedHiddenFromPrefs.
func (a *App) setPanelHiddenGuarded(id string, hide bool) {
	if hide && a.lastMouseLifeline(id) {
		a.warnLine = "Kept: that's the last mouse route back to the client's controls. (Ctrl+F reopens this panel.)"
		a.warnAt = time.Now()
		return
	}
	a.setPanelHidden(id, hide)
}

// lastMouseLifeline reports whether hiding id would hide every lifeline; a non-lifeline is never refused.
func (a *App) lastMouseLifeline(id string) bool {
	isLifeline := false
	for _, l := range mouseLifelines {
		if l == id {
			isLifeline = true
			break
		}
	}
	if !isLifeline {
		return false
	}
	for _, l := range mouseLifelines {
		if l != id && !a.panelHidden(l) {
			return false // something else still gets them back
		}
	}
	return true
}

// drawToolboxPieces paints the per-piece panel while its retained layer is open and the toolbox is pinned, not
// panelHidden(panelToolbox), so a user who hid the toolbox can still reach it by hotkey.
func (a *App) drawToolboxPieces(id uikit.WidgetID, w, h int32) {
	if !a.toolboxPinned || !a.ctx.Layers.IsOpen(toolboxPiecesLayerID) {
		return
	}
	// Must match floatAtCursor, which skips this panel without extrasSurfaceLive, or a blocking modal would leak a click.
	if !a.extrasSurfaceLive() {
		return
	}
	// The palette draws on top but neither is modal, and this panel polls input first and would eat clicks under the
	// palette's rows. floatAtCursor reads the same flag.
	if a.ctx.Layers.IsOpen(paletteLayerID) {
		return
	}
	c := a.ctx
	panel := a.toolboxPiecesRect(w, h)
	if !a.layoutEditorArmed() {
		if _, closed := c.Layers.TakeClosed(toolboxPiecesLayerID); closed {
			a.closeToolboxPieces()
			return
		}
		if c.Layers.Begin(toolboxPiecesLayerID, panel) {
			defer c.Layers.End()
		}
	}
	c.Draw.Fill(panel, uikit.ColPanel)
	c.Draw.Border(panel, uikit.ColAccent)
	c.Text.Heading(panel.X+pad, panel.Y+6, "Hide UI pieces", uikit.ColText)

	// The title strip above the filter box is the drag handle, so it can't swallow a filter click. piecesPressed is
	// this panel's own press edge: it draws over other surfaces and can't share the frame's click.
	piecesPressed := c.Input.MouseDown() && !a.piecesPrevDown
	a.piecesPrevDown = c.Input.MouseDown()
	wasManip := a.piecesWin.dragging
	a.floatWinDrag(&a.piecesWin, sdl.Rect{X: panel.X, Y: panel.Y, W: panel.W, H: toolboxFilterY}, &piecesPressed)
	if wasManip && !a.piecesWin.dragging {
		a.persistPanelSlot(slotPanelPieces, panel, w, h) // remember where, across sessions
	}
	if !c.Input.MouseDown() && wasManip {
		c.Input.TakeClick() // a finished drag is not a click on whatever is underneath
	}

	// In the header, outside the scroll body, so it can't displace Close. The lowered text is re-derived only on a
	// change.
	filterRect := sdl.Rect{X: panel.X + pad, Y: panel.Y + toolboxFilterY, W: panel.W - 2*pad, H: toolboxFilterH}
	if next, _ := c.Fields.TextField(uikit.ID("toolboxfilter"), filterRect, a.toolboxFilter, "Filter pieces…"); next != a.toolboxFilter {
		a.toolboxFilter = next
		a.toolboxFilterLower = strings.ToLower(strings.TrimSpace(next)) // lowered ONCE per edit, not per frame
	}
	q := a.toolboxFilterLower

	// The legacy/themed row draws fixed inline buttons that ignore the hidden set, so a chip there would do nothing.
	showBtnGrid := !a.d.Prefs.Load().LegacyDevTheme

	body := sdl.Rect{X: panel.X, Y: panel.Y + toolboxPiecesHeaderH,
		W: panel.W, H: panel.H - toolboxPiecesHeaderH - toolboxPiecesFooterH}
	// Height tracks the filtered rows so no dead scroll space; panel size uses the unfiltered content so it doesn't
	// resize.
	contentH := a.toolboxPiecesFilteredContentH(q, showBtnGrid)
	needsBar := contentH > body.H
	barReserve := int32(0)
	if needsBar {
		barReserve = uikit.ScrollBarW + scrollBarGap
	}
	if !c.Input.Ctrl() {
		a.toolboxPiecesScroll -= c.Input.WheelIn(body) * uikit.ScrollStepPx
	}
	if needsBar {
		track := sdl.Rect{X: body.X + body.W - uikit.ScrollBarW - pad, Y: body.Y, W: uikit.ScrollBarW, H: body.H}
		a.toolboxPiecesScroll = c.Widgets.VScrollbar(uikit.ID("toolboxpieces"), track, a.toolboxPiecesScroll, contentH, body.H)
	} else {
		a.toolboxPiecesScroll = 0
	}
	// Clipped and input-aware so a label tail can't leak a click past the body edge or over the scrollbar.
	clipBody := body
	if needsBar {
		clipBody.W -= barReserve
	}
	clipPrev := c.Draw.PushClip(clipBody)
	rowW := panel.W - 2*pad - barReserve
	colW := rowW / toolboxPiecesCols
	y := body.Y - a.toolboxPiecesScroll
	for _, p := range hideablePanels {
		if !toolboxPieceMatches(p.id, q) {
			continue
		}
		hidden := a.panelHidden(p.id)
		if next := c.Widgets.Checkbox(id.With("panel").With(p.id), panel.X+pad, y, "Hide "+p.short, hidden); next != hidden {
			a.setPanelHiddenGuarded(p.id, next)
		}
		y += toolboxPiecesRowPitch
	}
	if showBtnGrid {
		// Text.Heading only with a visible row, so a filter leaves no stranded heading.
		if toolboxButtonsHaveMatch(q) {
			c.Text.Label(panel.X+pad, y+4, "Control buttons (tick to hide):", uikit.ColTextDim)
			y += toolboxPiecesRowPitch
			// vis is the visible-row index, keeping the grid gapless under a filter.
			vis := int32(0)
			for _, b := range hideableButtons {
				if !toolboxPieceMatches(b.id, q) {
					continue
				}
				cx := panel.X + pad + vis%toolboxPiecesCols*colW
				cy := y + vis/toolboxPiecesCols*toolboxPiecesRowPitch
				hidden := a.panelHidden(b.id)
				if next := c.Widgets.Checkbox(id.With("button").With(b.id), cx, cy, b.label, hidden); next != hidden {
					a.setPanelHiddenGuarded(b.id, next)
				}
				vis++
			}
			y += toolboxGridRows(vis) * toolboxPiecesRowPitch
		}
	}
	if toolboxRosterHaveMatch(q) {
		c.Text.Label(panel.X+pad, y+4, "Players-list row actions (tick to hide):", uikit.ColTextDim)
		y += toolboxPiecesRowPitch
		vis := int32(0)
		for _, b := range hideableRosterButtons {
			if !toolboxPieceMatches(b.id, q) {
				continue
			}
			cx := panel.X + pad + vis%toolboxPiecesCols*colW
			cy := y + vis/toolboxPiecesCols*toolboxPiecesRowPitch
			hidden := a.panelHidden(b.id)
			if next := c.Widgets.Checkbox(id.With("roster").With(b.id), cx, cy, b.label, hidden); next != hidden {
				a.setPanelHiddenGuarded(b.id, next)
			}
			vis++
		}
	}
	c.Draw.PopClip(clipPrev)

	// Close is outside the scroll body and the filter, so a hotkey-opened panel is never stranded.
	footerY := panel.Y + panel.H - btnH - 8
	if c.Widgets.Button(id.With("Close"), sdl.Rect{X: panel.X + panel.W - 84 - pad, Y: footerY, W: 84, H: btnH}, "Close") {
		a.closeToolboxPieces()
	}
}

// toolboxGridRows is the ceil division shared by the draw and the filtered height; screens.go has its own gridRows.
func toolboxGridRows(n int32) int32 {
	return (n + toolboxPiecesCols - 1) / toolboxPiecesCols
}

// toolboxButtonsHaveMatch / toolboxRosterHaveMatch suppress a heading whose section is filtered out. The registries
// are anonymous structs, so these iterate the concrete slices.
func toolboxButtonsHaveMatch(queryLower string) bool {
	if queryLower == "" {
		return true
	}
	for _, b := range hideableButtons {
		if toolboxPieceMatches(b.id, queryLower) {
			return true
		}
	}
	return false
}

func toolboxRosterHaveMatch(queryLower string) bool {
	if queryLower == "" {
		return true
	}
	for _, b := range hideableRosterButtons {
		if toolboxPieceMatches(b.id, queryLower) {
			return true
		}
	}
	return false
}

// toolboxPanelsVisible / toolboxButtonsVisible / toolboxRosterVisible count the rows each section draws under the
// filter.
func toolboxPanelsVisible(queryLower string) int32 {
	if queryLower == "" {
		return int32(len(hideablePanels))
	}
	n := int32(0)
	for _, p := range hideablePanels {
		if toolboxPieceMatches(p.id, queryLower) {
			n++
		}
	}
	return n
}

func toolboxButtonsVisible(queryLower string) int32 {
	if queryLower == "" {
		return int32(len(hideableButtons))
	}
	n := int32(0)
	for _, b := range hideableButtons {
		if toolboxPieceMatches(b.id, queryLower) {
			n++
		}
	}
	return n
}

func toolboxRosterVisible(queryLower string) int32 {
	if queryLower == "" {
		return int32(len(hideableRosterButtons))
	}
	n := int32(0)
	for _, b := range hideableRosterButtons {
		if toolboxPieceMatches(b.id, queryLower) {
			n++
		}
	}
	return n
}

// toolboxPiecesFilteredContentH is toolboxPiecesContentH over the filtered counts, so the scrollbar matches the rows.
func (a *App) toolboxPiecesFilteredContentH(queryLower string, showBtnGrid bool) int32 {
	rows := toolboxPanelsVisible(queryLower)
	if showBtnGrid && toolboxButtonsHaveMatch(queryLower) {
		rows += 1 + toolboxGridRows(toolboxButtonsVisible(queryLower)) // +1 heading row
	}
	if toolboxRosterHaveMatch(queryLower) {
		rows += 1 + toolboxGridRows(toolboxRosterVisible(queryLower)) // +1 heading row
	}
	return rows*toolboxPiecesRowPitch + 8
}
