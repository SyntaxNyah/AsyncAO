package ui

import (
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/helper/value"
	"github.com/SyntaxNyah/AsyncAO/internal/media"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/scene"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/tab"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
)

// previewEmote points the hover preview at an emote: its looping pre-animation if any, else the talking sprite.
func (a *App) previewEmote(char string, e *courtroom.Emote) {
	// Caption set here where the *Emote is known; previewNameFor ties it to this base so other setters invalidate it.
	name := e.Comment
	if name == "" {
		name = e.Anim
	}
	if e.Preanim != "" && e.Preanim != "-" { // "-" / "" = no preanim (AO convention)
		a.previewBase = a.activeState().urls.Emote(char, e.Preanim, courtroom.EmotePreanim)
		a.previewName, a.previewNameFor = name, a.previewBase
		a.notePreviewChar(char)
		a.d.Media.Get(assets.ChainKey(a.previewBase, assets.AssetTypeCharSprite), media.Now, 0) // AssetType: CharSprite (preanim preview)
		return
	}
	a.previewBase = a.activeState().urls.Emote(char, e.Anim, courtroom.EmoteTalk)
	a.previewName, a.previewNameFor = name, a.previewBase
	a.notePreviewChar(char)
	a.d.Media.Get(assets.ChainKey(a.previewBase, assets.AssetTypeCharSprite), media.Now, 0, a.activeState().urls.EmoteAlts(char, e.Anim, courtroom.EmoteTalk)...) // AssetType: CharSprite (preview)
}

// followPinnedPreview retargets an open, pinned preview box to the picked emote; others are left alone.
func (a *App) followPinnedPreview(char string, e *courtroom.Emote) {
	if a.previewBase == "" || !a.previewIsPinned() {
		return
	}
	a.previewEmote(char, e)
}

// drawSpritePreviewFallback paints the preview box on passes where the emote grid did not (panel hidden, no
// `emotes` rect, char.ini loading); themed picks the dismissal that layout's grid uses.
func (a *App) drawSpritePreviewFallback(themed bool) {
	if a.previewBase == "" || a.emoteGridDrewPreview {
		return
	}
	// Set before drawing: the flag clears once per frame, so a second call in the frame does not draw the box again.
	a.emoteGridDrewPreview = true
	a.drawSpritePreview(a.winW, a.winH, a.previewedEmoteName())
	if themed {
		a.dismissPreviewOnClick()
		return
	}
	a.closeSpritePreviewOnLeave()
}

// previewedEmoteName returns the name previewEmote cached for the current previewBase, or "" after another setter.
func (a *App) previewedEmoteName() string {
	if a.previewBase == "" || a.previewNameFor != a.previewBase {
		return ""
	}
	return a.previewName
}

func (a *App) drawEmoteRow(r sdl.Rect, vp sdl.Rect) {
	c := a.ctx
	// The grid has no backing panel by default; a set colour adds one.
	if col, ok := a.partPanel(partEmotes); ok {
		c.Fill(r, col)
	}
	if a.activeScreen().charINIBusy {
		c.Label(r.X, r.Y, "Loading emotes...", ColTextDim)
		return
	}
	me := a.activeCharName() // iniswap override drives emotes + buttons
	useImages := a.d.Prefs.Load().EmoteButtonImages
	// Read once per grid draw, keeping the pref lock out of the per-cell loop.
	hoverNamesOn := a.d.Prefs.Load().EmoteHoverNamesOn
	hoverNamesDelay := a.d.Prefs.EmoteHoverNamesDelay()
	a.refreshEmoteView() // build the favourite set + the visible-index list (#77)
	vis := a.activeScreen().emoteVisible

	cellW, cellH := emoteBtnCell, emoteBtnCell
	if !useImages {
		cellW, cellH = emoteTextCellW, btnH
	}
	// Read once and threaded through, never per cell: that would put a pref lock in the per-button path.
	gap := int32(a.d.Prefs.EmoteGridGap())
	cols := (r.W + gap) / (cellW + gap)
	if cols < 1 {
		cols = 1
	}
	// Reserve the arrow row only when paging is needed; reserving only shrinks a page, so the choice cannot oscillate.
	gridH := r.H
	if len(vis) > int(cols*gridRows(gridH, cellH, gap)) {
		gridH = r.H - (btnH + 4)
	}
	// emotescroll.go derives the scroll range, number-key origin and page readout from this.
	a.setEmoteGridMetrics(int(cols), int(gridRows(gridH, cellH, gap)), len(vis))
	perPage := a.activeScreen().emotePerPage
	// Wheel scrolls by row, up = earlier; WheelIn consumes the scroll so nothing else moves.
	if a.emoteGridScrolls() {
		if d := c.WheelIn(r); d != 0 {
			a.scrollEmoteRows(int(-d) * emoteWheelRows)
		}
	}
	start := a.emoteFirstSlot()

	for slot := start; slot < len(vis) && slot < start+perPage; slot++ {
		i := vis[slot] // real index into a.activeScreen().emotes (favs-only filters which show)
		e := &a.activeScreen().emotes[i]
		label := e.Comment
		if label == "" {
			label = e.Anim
		}
		n := int32(slot - start)
		btn := sdl.Rect{
			X: r.X + (n%cols)*(cellW+gap),
			Y: r.Y + (n/cols)*(cellH+gap),
			W: cellW, H: cellH,
		}
		selected := i == a.draftRef().EmoteIdx
		if selected {
			c.Fill(sdl.Rect{X: btn.X - 2, Y: btn.Y - 2, W: btn.W + 4, H: btn.H + 4}, ColAccent)
		}
		var picked bool
		if useImages {
			picked = a.drawEmoteImageButton(btn, me, i, selected, label)
		} else {
			picked = c.Button(btn, label)
		}
		// The favourite star is drawn on top and wins the click over selecting the emote.
		if a.drawEmoteFavStar(btn, i) {
			// star toggled — swallow this cell's select for the frame
		} else if picked {
			a.selectEmote(i)
		}
		// Full-size preview after a 3 s hover; right-click opens it at once.
		if c.rightClicked && c.hovering(btn) {
			a.previewPinned = true // right-click pins the preview open until you close it
			// Pins this box only; the box's own pin button writes the sticky preference.
		}
		if c.HoverPreview("emote:"+e.Anim, btn) {
			a.previewEmote(me, e)
		}
		// Name tooltip, separate from the preview; hovering(btn) first so the id concat runs only for the hovered cell.
		if hoverNamesOn && c.hovering(btn) {
			c.TooltipAfterDelay("emotename:"+e.Anim, btn, label, hoverNamesDelay)
		}
	}
	if len(vis) == 0 && a.d.Prefs.Load().EmoteFavOnly {
		c.Label(r.X, r.Y+4, "No favourite emotes yet — turn off ★ Favs, then click the ★ on an emote.", ColTextDim)
	}

	// "<" and ">" move a whole page, and show only where they can, as AO2's emote arrows (emotes.cpp:110-147); the per-row
	// step belongs to the wheel.
	if a.emoteGridScrolls() {
		cy := r.Y + r.H - btnH
		if a.emoteCanScrollUp() && c.Button(sdl.Rect{X: r.X, Y: cy, W: 30, H: btnH}, "<") {
			a.scrollEmotePages(-1)
		}
		if a.emoteCanScrollDown() && c.Button(sdl.Rect{X: r.X + 34, Y: cy, W: 30, H: btnH}, ">") {
			a.scrollEmotePages(1)
		}
		c.Label(r.X+72, cy+6, a.emotePageCounter(a.emotePageShown(), a.emotePagesShown(), len(vis)), ColTextDim)
	}

	// Default position is the grid's bottom-right corner, but each button can be moved and hidden like any control.
	if !a.panelHidden("ctrl.favsfilter") {
		a.drawEmoteFavToggle(a.slotRect("ctrl.favsfilter", sdl.Rect{X: r.X + r.W - 158, Y: r.Y + r.H - btnH, W: 64, H: btnH}, a.winW, a.winH))
	}
	if !a.panelHidden("ctrl.randchar") {
		rcb := a.slotRect("ctrl.randchar", sdl.Rect{X: r.X + r.W - 92, Y: r.Y + r.H - btnH, W: 92, H: btnH}, a.winW, a.winH)
		if c.Button(rcb, "Rand char") {
			a.randomChar()
		}
	}

	if a.previewBase != "" {
		// Clamp to the window, not the stage: the box is draggable anywhere.
		a.drawSpritePreview(a.winW, a.winH, a.previewedEmoteName()) // ARM 2: caption the emote name
		a.closeSpritePreviewOnLeave()
		a.emoteGridDrewPreview = true // tell drawSpritePreviewFallback to stand down
	}
}

// emoteHasPreanim reports whether an emote has a usable pre-animation ("-" and "" mean none).
func emoteHasPreanim(e *courtroom.Emote) bool {
	return e.Preanim != "" && e.Preanim != "-"
}

// selectEmote picks emote i, warms its art and sprites, refocuses IC input (AO2 focus_ic_input); ignores bad indices.
func (a *App) selectEmote(i int) {
	if i < 0 || i >= len(a.activeScreen().emotes) {
		return
	}
	a.draftRef().SelectEmote(i, emoteHasPreanim(&a.activeScreen().emotes[i]))
	me := a.activeCharName()
	// Warm both states: _on for the selected cell and _off, which it falls back to while _on streams in.
	a.d.Media.Get(assets.ChainKey(a.activeState().urls.EmoteButton(me, i+1, true), assets.AssetTypeEmoteButton), media.Now, 0)  // AssetType: EmoteButton (on)
	a.d.Media.Get(assets.ChainKey(a.activeState().urls.EmoteButton(me, i+1, false), assets.AssetTypeEmoteButton), media.Now, 0) // AssetType: EmoteButton (off fallback)
	a.speculateEmote(me, &a.activeScreen().emotes[i])
	a.followPinnedPreview(me, &a.activeScreen().emotes[i]) // a pinned box follows the pick; a closed one stays closed
	a.ctx.FocusField("ic")
}

// emotePageCounter returns the "page x/y · N emotes" label, memoized so a stable grid draw allocates nothing.
func (a *App) emotePageCounter(page, pages, n int) string {
	if key := [3]int{page, pages, n}; a.activeScreen().emotePageLabel == "" || key != a.activeScreen().emotePageLabelKey {
		a.activeScreen().emotePageLabel = fmt.Sprintf("page %d/%d · %d emotes", page, pages, n)
		a.activeScreen().emotePageLabelKey = key
	}
	return a.activeScreen().emotePageLabel
}

// shownTotalMemo memoizes a list header's "<shown> / <total>" counter to avoid a per-frame allocation.
// Each list owns its own: Music and Areas can be visible at once, and a shared memo would rebuild twice a frame.
type shownTotalMemo struct {
	label        string
	shown, total int
}

// nowPlayingMemo memoizes the Music header's "Now playing: <track>" label to avoid a per-frame allocation.
type nowPlayingMemo struct {
	track string // the RAW wire entry the label was built from
	label string
}

// musicIconButton is one square icon control of the Music header; the tooltip is its accessible name.
func (a *App) musicIconButton(r sdl.Rect, k iconKind, tip string) bool {
	c := a.ctx
	hover := c.hovering(r)
	if hover {
		c.Fill(r, ColPanelHi)
	}
	c.Border(r, ColAccent)
	drawToolIcon(c, k, r, ColText)
	c.Tooltip(r, tip)
	return hover && c.clicked
}

// playRandomMusic plays a random visible row of the screen's musicRows, excluding collapsed and filtered rows like
// AO2's music_random (courtroom.cpp:5947-5965).
func (a *App) playRandomMusic() {
	if a.activeState().sess == nil {
		return
	}
	rows := a.activeScreen().musicRows
	n := 0
	for _, mr := range rows {
		if !mr.header && mr.ti >= 0 && mr.ti < len(a.activeState().sess.Music) {
			n++
		}
	}
	if n == 0 {
		return
	}
	pick := rand.IntN(n)
	for _, mr := range rows {
		if mr.header || mr.ti < 0 || mr.ti >= len(a.activeState().sess.Music) {
			continue
		}
		if pick == 0 {
			a.requestMusicTrack(a.activeState().sess.Music[mr.ti])
			return
		}
		pick--
	}
}

// requestMusicTrack sends AO2's MC#<song>#<cid>[#<showname>][#<flags>] (courtroom.cpp:5806-5819);
// area jumps keep the bare two-field RequestMusic because AO2 appends nothing there (:6036-6044).
func (a *App) requestMusicTrack(entry string) {
	if a.activeState().sess == nil {
		return
	}
	if t, commit := a.tabForSendState(a.activeState()); t != nil {
		t.SendMusic(entry, a.d.Prefs.Load().MusicFlags())
		commit()
	}
}

// nextRandomEmote picks a random index different from cur without bias, or returns cur when n <= 1.
func nextRandomEmote(n, cur int) int {
	if n <= 1 {
		return cur
	}
	if cur < 0 || cur >= n { // nothing valid selected: any emote will do
		return rand.IntN(n)
	}
	i := rand.IntN(n - 1)
	if i >= cur {
		i++ // skip the current index — guarantees a different emote, no bias
	}
	return i
}

// randomEmoteForSend rolls a new emote among the visible ones (so favs-only rolls within favourites) and scrolls to it.
func (a *App) randomEmoteForSend() {
	a.refreshEmoteView()
	vis := a.activeScreen().emoteVisible
	if len(vis) <= 1 {
		return
	}
	cur := -1 // current selection's slot in the visible list (-1 if not visible)
	for k, idx := range vis {
		if idx == a.draftRef().EmoteIdx {
			cur = k
			break
		}
	}
	slot := nextRandomEmote(len(vis), cur)
	i := vis[slot]
	if i == a.draftRef().EmoteIdx {
		return
	}
	a.selectEmote(i)
	a.revealEmoteSlot(slot) // minimum scroll, not a page snap (emotescroll.go)
}

const (
	// msgCounterCap is the typical AO server IC length cap; past it the counter turns red.
	msgCounterCap     = 256
	msgCounterPad     = int32(6) // px inset of the count from the field's right edge
	msgCounterChipGap = int32(4) // gap kept between the count and the muted chip when both show
)

// drawMsgCounter draws the IC character count inside the input's right edge, left of the muted chip, if it fits.
func (a *App) drawMsgCounter(input sdl.Rect, on bool) {
	if !on {
		return
	}
	c := a.ctx
	col := ColTextDim
	if a.refreshICCount() > msgCounterCap {
		col = ColDanger
	}
	countW := a.icCountBandW()
	rightEdge := input.X + input.W - msgCounterPad - a.icMutedBandW()
	countX := rightEdge - countW
	if countX < input.X+msgCounterPad { // no room left inside the field: drop it (chip/text win)
		return
	}
	c.Label(countX, input.Y+(input.H-14)/2, a.activeScreen().icCountStr, col)
}

// refreshICCount updates the cached count string on a length change and returns the length;
// icFieldTailReserve measures the same string before the field draws, so the two cannot disagree.
func (a *App) refreshICCount() int {
	n := utf8.RuneCountInString(a.draftRef().IC)
	if n != a.activeScreen().icCountN {
		a.activeScreen().icCountN, a.activeScreen().icCountStr = n, strconv.Itoa(n)
	}
	return n
}

// icCountBandW is the count's glyph width plus its inset; width-cached, so a stable count does not allocate.
func (a *App) icCountBandW() int32 {
	return a.ctx.TextWidth(a.activeScreen().icCountStr) + msgCounterPad
}

// icMutedBandW is the width of the input's right edge taken by the muted chip, 0 when not muted.
func (a *App) icMutedBandW() int32 {
	if a.activeState().sess == nil || !a.activeState().sess.Muted {
		return 0
	}
	return a.mutedChipW() + 2 + msgCounterChipGap
}

// mutedChipW is the muted chip's drawn width.
func (a *App) mutedChipW() int32 { return a.ctx.TextWidth(mutedChipLabel) + mutedChipPadPx }

// mutedChipLabel and mutedChipPadPx are shared by the chip draw, the counter maths and the field tail reservation.
const (
	mutedChipLabel = "🔇 muted"
	mutedChipPadPx = int32(12)
)

// icFieldTailReserve is the width at the IC input's right edge owned by the counter and muted chip, given to
// Ctx.ReserveFieldTail before the field draws; it reuses drawMsgCounter's helpers so the two cannot disagree.
func (a *App) icFieldTailReserve(counterOn bool) int32 {
	band := a.icMutedBandW()
	if counterOn {
		a.refreshICCount() // the cached string must be current BEFORE it is measured
		band += a.icCountBandW()
	}
	if band > 0 {
		band += msgCounterPad // the inset the counter keeps from the field's right edge
	}
	return band
}

// randomShowname sets the showname override to a random saved preset (Ctrl+H).
func (a *App) randomShowname() {
	presets := a.d.Prefs.Load().ShownameList()
	if len(presets) == 0 {
		a.warnLine = "No showname presets saved — add some in Settings → General"
		a.warnAt = a.now()
		return
	}
	a.draftRef().Showname = presets[rand.IntN(len(presets))]
	a.warnLine = clampLine("Showname → " + a.draftRef().Showname)
	a.warnAt = a.now()
}

// cycleShowname sets the showname override to the next saved preset, wrapping (Ctrl+B).
func (a *App) cycleShowname() {
	presets := a.d.Prefs.Load().ShownameList()
	if len(presets) == 0 {
		a.warnLine = "No showname presets saved — add some in Settings → General"
		a.warnAt = a.now()
		return
	}
	cur := a.effectiveShowname()
	next := 0
	for i, p := range presets {
		if strings.EqualFold(p, cur) {
			next = (i + 1) % len(presets)
			break
		}
	}
	a.draftRef().Showname = presets[next]
	a.warnLine = clampLine("Showname → " + a.draftRef().Showname)
	a.warnAt = a.now()
}

// cycleEmote steps the selection through the visible list by delta with wrap and scrolls it into view.
func (a *App) cycleEmote(delta int) {
	a.refreshEmoteView()
	vis := a.activeScreen().emoteVisible
	n := len(vis)
	if n == 0 {
		return
	}
	// Walk the visible list; cur -1 (nothing selected) is tolerated by the wrap.
	cur := -1
	for k, idx := range vis {
		if idx == a.draftRef().EmoteIdx {
			cur = k
			break
		}
	}
	slot := ((cur+delta)%n + n) % n
	a.selectEmote(vis[slot])
	a.revealEmoteSlot(slot) // minimum scroll, not a page snap (emotescroll.go)
}

// gridRows is how many cellH-tall rows with gap spacing fit in h, at least 1; gap is a parameter so the caller
// takes the pref lock once.
func gridRows(h, cellH, gap int32) int32 {
	if rows := (h + gap) / (cellH + gap); rows > 1 {
		return rows
	}
	return 1
}

// drawEmoteImageButton draws one emotions/button<N> cell with _off art, then character icon fallbacks; reports clicks.
func (a *App) drawEmoteImageButton(btn sdl.Rect, me string, i int, selected bool, label string) bool {
	c := a.ctx
	pn := a.drawingPane()
	var page *render.TexturePage
	ok := false
	if selected {
		on := a.activeState().urls.EmoteButton(me, i+1, true)
		if page, ok = a.cachedPage(&pn.emoteBtnOn, &pn.emoteBtnOnGen, len(a.activeScreen().emotes), i, on); !ok {
			a.demandAsset(&pn.emoteOnAsk, len(a.activeScreen().emotes), i, on, assets.AssetTypeEmoteButton) // AssetType: EmoteButton
		}
	}
	// A selected button without _on art shows its _off art, as AO2 does (aoemotebutton.cpp:51).
	if !ok {
		off := a.activeState().urls.EmoteButton(me, i+1, false)
		if page, ok = a.cachedPage(&pn.emoteBtnOff, &pn.emoteBtnOffGen, len(a.activeScreen().emotes), i, off); !ok {
			a.demandAsset(&pn.emoteAsk, len(a.activeScreen().emotes), i, off, assets.AssetTypeEmoteButton) // AssetType: EmoteButton
		}
	}
	if ok && len(page.Frames) > 0 {
		// Fills the cell: AO2 scales button art with Qt::IgnoreAspectRatio (aobutton.cpp AOButton::updateIcon).
		c.copy(page.Frames[0], nil, &btn)
	} else {
		// No button art (404 or still streaming): fall back to the character icon, one small image per character.
		iconBase := a.activeState().urls.CharIcon(me)
		if ip, iok := a.cachedPage(&pn.emoteIconPages, &pn.emoteIconGen, 1, 0, iconBase); iok && len(ip.Frames) > 0 {
			c.copy(ip.Frames[0], nil, &btn)
		} else {
			pending := a.demandAsset(&pn.emoteIconAsk, 1, 0, iconBase, assets.AssetTypeCharIcon) // AssetType: CharIcon
			c.Fill(btn, ColPanel)
			c.Border(btn, ColPanelHi)
			if pending {
				// Keep the demand pump alive only while art can still arrive; flagging every blank cell
				// would hold a character with no art at the demand cadence forever.
				a.frameDemandPending = true
			}
		}
		// Name strip over the fallback icon, opt-in.
		if a.d.Prefs.Load().EmoteCaptions {
			strip := sdl.Rect{X: btn.X, Y: btn.Y + btn.H - 15, W: btn.W, H: 15}
			c.Fill(strip, sdl.Color{R: 0, G: 0, B: 0, A: 150})
			c.LabelClipped(btn.X+3, strip.Y+1, btn.W-6, label, ColText)
		}
	}
	return c.ClickedIn(btn)
}

// sendPairOrder issues /pairorder to reorder the active group roster; op is front, back, up or down.
func (a *App) sendPairOrder(uid int, op string) {
	if a.activeState().sess == nil {
		return
	}
	a.activeState().sess.SendOOC(a.oocNameOrDefault(), fmt.Sprintf("/pairorder %d %s", uid, op))
}

func (a *App) drawPairPanel(w, h int32, pressed *bool) {
	c := a.ctx
	wasActive := a.pairWin.dragging || a.pairWin.resizing // detect the drag/resize-end frame for slot persistence
	r := a.pairPanelRect(w, h)
	c.Fill(r, ColPanel)
	c.Border(r, ColAccent)
	// Non-blocking floating box, so the courtroom behind stays live.
	c.Fill(sdl.Rect{X: r.X, Y: r.Y, W: r.W, H: floatTitleH}, ColPanelHi)
	c.Heading(r.X+pad, r.Y+6, "Pairing", ColText)
	if c.Button(sdl.Rect{X: r.X + r.W - 84 - pad, Y: r.Y + 3, W: 84, H: btnH}, "Close") {
		a.activeScreen().showPair = false
		return
	}
	a.floatWinDrag(&a.pairWin, sdl.Rect{X: r.X, Y: r.Y, W: r.W - 94 - pad, H: floatTitleH}, pressed)
	grip := sdl.Rect{X: r.X + r.W - floatGripSz, Y: r.Y + r.H - floatGripSz, W: floatGripSz, H: floatGripSz}
	a.floatWinResize(&a.pairWin, grip, r, pairPanelMinW, pairPanelMinH, pressed)
	a.drawResizeGrip(grip)
	if wasActive && !a.pairWin.dragging && !a.pairWin.resizing { // drag/resize just ended → remember where
		a.persistPanelSlot(slotPanelPair, r, w, h)
	}

	contentTop := r.Y + floatTitleH + pairGapUnderTitle

	// Left: searchable partner list.
	listW := r.W/2 - pad*2
	y := contentTop
	c.LabelClipped(r.X+pad, y, listW, "Partner: "+a.pairLabel(), ColAccent)
	y += 24
	a.activeScreen().pairSearch, _ = c.TextField("pairsearch", sdl.Rect{X: r.X + pad, Y: y, W: listW - 80, H: fieldH}, a.activeScreen().pairSearch, "Search...")
	if c.Button(sdl.Rect{X: r.X + pad + listW - 74, Y: y, W: 74, H: btnH}, "Unpair") {
		a.activeScreen().pairWith = protocol.UnpairedCharID
	}
	y += fieldH + 8

	a.ensureCharLower()
	query := a.activeScreen().pairQ.get(a.activeScreen().pairSearch)
	lineH := int32(22)
	listTop := y
	listH := r.Y + r.H - listTop - pad
	matches := int32(0)
	for i := range a.activeState().sess.Chars {
		if i != a.activeState().sess.MyCharID && (query == "" || strings.Contains(a.activeScreen().charLower[i], query)) {
			matches++
		}
	}
	if c.hovering(sdl.Rect{X: r.X + pad, Y: listTop, W: listW, H: listH}) {
		a.activeScreen().pairScroll -= c.wheelY * scrollStepPx
	}
	track := sdl.Rect{X: r.X + pad + listW - scrollBarW, Y: listTop, W: scrollBarW, H: listH}
	a.activeScreen().pairScroll = c.VScrollbar("pairscroll", track, a.activeScreen().pairScroll, matches*lineH, listH)
	rowY := listTop - a.activeScreen().pairScroll
	for i := range a.activeState().sess.Chars {
		if i == a.activeState().sess.MyCharID { // can't pair with yourself
			continue
		}
		if query != "" && !strings.Contains(a.activeScreen().charLower[i], query) {
			continue
		}
		if rowY > listTop+listH-lineH {
			break
		}
		if rowY >= listTop-lineH {
			row := sdl.Rect{X: r.X + pad, Y: rowY, W: listW - scrollBarW - scrollBarGap, H: lineH - 2}
			hover := c.hovering(row)
			if i == a.activeScreen().pairWith {
				c.Fill(row, ColAccent)
			} else if hover {
				c.Fill(row, ColPanelHi)
			}
			c.LabelClipped(row.X+4, rowY+3, row.W-8, a.activeState().sess.Chars[i].Name, ColText)
			if hover && c.clicked {
				a.activeScreen().pairWith = i
			}
		}
		rowY += lineH
	}

	// Right: placement controls (typed number, -/+ nudge or mouse wheel).
	rx := r.X + r.W/2 + pad
	ry := contentTop
	a.draftRef().PairOffX = a.offsetControl("pairoffx", rx, ry, "Offset X %", a.draftRef().PairOffX, &a.activeScreen().pairOffXText, &a.activeScreen().pairLockX)
	ry += pairOffsetRowStep
	a.draftRef().PairOffY = a.offsetControl("pairoffy", rx, ry, "Offset Y %", a.draftRef().PairOffY, &a.activeScreen().pairOffYText, &a.activeScreen().pairLockY)
	ry += pairOffsetRowStep
	const resetLabel = "Reset Position"
	resetR := sdl.Rect{X: rx, Y: ry, W: c.TextWidth(resetLabel) + 2*pad, H: btnH}
	c.Tooltip(resetR, "Put both Offset X and Offset Y back at 0, even a locked one")
	if c.Button(resetR, resetLabel) {
		a.resetPairOffset()
	}
	ry += pairResetRowH
	a.draftRef().Flip = c.Checkbox(rx, ry, "Flip my sprite", a.draftRef().Flip)
	ry += pairFlipRowH
	// Wire-aware order control: FantaCode sets a.activeScreen().pairOrder for the ^order suffix; in a JSON group the server owns the
	// roster, so the same segments send /pairorder. Wording follows AO2-Client's ui_pair_order_dropdown.
	gp := a.activeState().sess.GroupPair
	inGroup := gp != nil && !gp.Empty()
	myIdx := -1
	if inGroup {
		for i, m := range gp.Members {
			if m.CharID == a.activeState().sess.MyCharID {
				myIdx = i
				break
			}
		}
	}
	c.Label(rx, ry+4, "Order:", ColText)
	const (
		pairOrderLabelW = 44 // "Order:" label lead before the segments
		pairOrderSegW   = 72 // one order segment ("To behind" fits in the chrome font)
		pairOrderSegGap = 4  // gap between the two segments
	)
	// Label, two segments and gap span 192 px, inside the right column even at pairPanelMinW.
	segX := rx + pairOrderLabelW
	orderSeg := func(label string, active bool) bool {
		r := sdl.Rect{X: segX, Y: ry, W: pairOrderSegW, H: btnH}
		segX += pairOrderSegW + pairOrderSegGap
		if active {
			// Accent on every state so it reads as selected, not hoverable; re-selecting is harmless.
			return c.ButtonCol(r, label, ColAccent, ColAccent, ColAccent, ColBackground)
		}
		return c.Button(r, label)
	}
	orderTip := "Pair order rides the classic ^0/^1 suffix (FantaCode): ^0 = you in front, ^1 = you behind. FantaCode can only carry one partner."
	if inGroup {
		orderTip = "Group order (JSON additional_chars): reorders the whole group roster — any member to any position, not just front/behind."
	}
	c.Tooltip(sdl.Rect{X: rx, Y: ry, W: pairOrderLabelW + 2*pairOrderSegW + pairOrderSegGap, H: btnH}, orderTip)

	frontActive := a.activeScreen().pairOrder == protocol.PairSpeakerInFront
	if inGroup {
		frontActive = myIdx == 0
	}
	if orderSeg("To front", frontActive) {
		if inGroup {
			a.sendPairOrder(a.activeState().sess.PlayerID, "front")
		} else {
			a.activeScreen().pairOrder = protocol.PairSpeakerInFront
		}
	}
	if orderSeg("To behind", !frontActive) {
		if inGroup {
			a.sendPairOrder(a.activeState().sess.PlayerID, "back")
		} else {
			a.activeScreen().pairOrder = protocol.PairSpeakerBehind
		}
	}
	ry += pairOrderRowH

	if inGroup {
		// Group roster, front to back; each row moves that member one step with /pairorder.
		c.Label(rx, ry, "Group (front→back):", ColText)
		ry += 20
		for _, m := range gp.Members {
			upR := sdl.Rect{X: rx, Y: ry, W: 22, H: btnH}
			dnR := sdl.Rect{X: rx + 26, Y: ry, W: 22, H: btnH}
			name := m.Name
			if name == "" {
				name = fmt.Sprintf("char %d", m.CharID)
			}
			if m.CharID == a.activeState().sess.MyCharID {
				name += " (you)"
			}
			c.Tooltip(upR, "Move this member toward the front")
			if c.Button(upR, "▲") {
				a.sendPairOrder(m.UID, "up")
			}
			c.Tooltip(dnR, "Move this member toward the back")
			if c.Button(dnR, "▼") {
				a.sendPairOrder(m.UID, "down")
			}
			c.LabelClipped(rx+54, ry+4, r.W/2-2*pad-54, name, ColText)
			ry += 24
		}
		ry += 4
	} else {
		c.Label(rx, ry, "Both sides must pair with each other;", ColTextDim)
		c.Label(rx, ry+18, "applies from your next message.", ColTextDim)
		ry += pairHintRowsH
	}

	// Offset editor: drag your sprite; the partner is a translucent ghost.
	// grip keeps a press on the panel's resize corner from starting a sprite drag.
	pv := sdl.Rect{X: rx, Y: ry, W: r.W/2 - 2*pad, H: r.Y + r.H - pad - ry}
	if pv.H >= ghostMinHeightPx {
		a.drawPairGhost(pv, grip)
	}
}

// pairPanelRect is the Pair menu's floating-window rect, with a default height that follows the window.
func (a *App) pairPanelRect(w, h int32) sdl.Rect {
	defH := value.Clamp(h-120, pairPanelMinH, 560)
	if r, ok := a.seedPanelFromSlot(&a.pairWin, slotPanelPair, pairPanelDefW, defH, pairPanelMinW, pairPanelMinH, w, h); ok {
		return r
	}
	return a.pairWin.rect(pairPanelDefW, defH, pairPanelMinW, pairPanelMinH, w, h)
}

const (
	pairPanelDefW = 580 // default width
	// pairPanelMinW is the floor: the right column, which ends pad short of the panel, has to hold a whole offset row.
	pairPanelMinW = 2 * (offsetRowW + 2*pad)
	// pairPanelMinH is the floor: every row above the stage, and the stage at its least height, so the preview is still
	// shown. It is never lower than pairListMinH, the height the partner list needs.
	pairPanelMinH = max(pairListMinH, pairRowsAboveStageH+pairStageRoomH)
)

// ghostMinHeightPx is the smallest useful ghost stage; below it the panel shows only the numeric controls.
const ghostMinHeightPx = 70

// ghostAlpha is the partner ghost's translucency.
const ghostAlpha = 110

// drawPairGhost renders the live offset editor: the partner translucent at their offsets, your idle sprite at yours.
// grip is the panel's resize corner, which overlaps the stage; a press there must not also start a drag.
func (a *App) drawPairGhost(pv, grip sdl.Rect) {
	c := a.ctx
	// Clip the stage: a sprite is fitted to stage height with its aspect ratio (animationlayer.cpp:229-260), so it can
	// be wider than this column; AO2's child widgets clip, ours must. pushClip so hovering() honours the same rect.
	prevClip, hadClip := c.pushClip(pv)
	defer c.popClip(prevClip, hadClip)
	// Real background behind the ghosts, from your own position; a flat fill until it streams in.
	scenery := a.activeState().urls.PositionScenery(a.activeState().sess.Background, a.mySide(), nil)
	base := scenery.Background
	pn := a.drawingPane()
	if base != a.activeScreen().pairBgKey {
		pn.pairBgPages, a.activeScreen().pairBgKey = nil, base
	}
	if page, ok := a.cachedPage(&pn.pairBgPages, &pn.pairBgGen, 1, 0, base); ok && len(page.Frames) > 0 {
		c.copy(page.Frames[0], nil, &pv)
	} else {
		c.Fill(pv, sdl.Color{R: 12, G: 12, B: 16, A: 255})
		if a.activeState().sess.Background != "" {
			a.d.Media.Get(assets.ChainKey(base, assets.AssetTypeBackground), media.Now, 0, scenery.Alts...) // AssetType: Background (pair preview)
		}
	}
	c.Border(pv, ColPanelHi)

	// Partner ghost first (behind), then me.
	if a.activeScreen().pairWith >= 0 && a.activeScreen().pairWith < len(a.activeState().sess.Chars) {
		name := a.activeState().sess.Chars[a.activeScreen().pairWith].Name
		// The scene's pair layer has their real offsets and idle sprite once a paired message arrived; before that use
		// their char.ini's first [Emotions] anim (AO2's emote 1), already fetched for blips, so no extra probe.
		gx, gy := 0, 0
		anim := a.iniIdleAnimFor(name, ghostFallbackEmote)
		base := a.activeState().urls.Emote(name, anim, courtroom.EmoteIdle)
		alts := a.activeState().urls.EmoteAlts(name, anim, courtroom.EmoteIdle)
		if sc := &a.activeState().room.Scene; sc.PairActive && strings.EqualFold(sc.Pair.Name, name) {
			gx, gy = sc.Pair.OffsetX, sc.Pair.OffsetY
			if sc.Pair.IdleBase != "" {
				base, alts = sc.Pair.IdleBase, nil // the exact sprite on stage — already resolved
			}
		}
		a.drawGhostSprite(pv, name, base, alts, gx, gy, false, ghostAlpha)
	}
	if me := a.activeCharName(); me != "" { // iniswap-aware: preview the folder that actually renders
		// The selected emote's idle is what the next message shows; many packs have no normal.* sprite.
		anim := ghostFallbackEmote
		if a.draftRef().EmoteIdx >= 0 && a.draftRef().EmoteIdx < len(a.activeScreen().emotes) {
			anim = a.activeScreen().emotes[a.draftRef().EmoteIdx].Anim
		}
		base := a.activeState().urls.Emote(me, anim, courtroom.EmoteIdle)
		alts := a.activeState().urls.EmoteAlts(me, anim, courtroom.EmoteIdle)
		a.drawGhostSprite(pv, me, base, alts, a.draftRef().PairOffX, a.draftRef().PairOffY, a.draftRef().Flip, 255)
	}
	c.Label(pv.X+4, pv.Y+2, "drag your sprite to place — arrow keys nudge 1%", ColTextDim)

	// Drag anywhere in the stage moves your sprite, the only thing being edited.
	pressed := c.mouseDown && !a.ghostPrev
	a.ghostPrev = c.mouseDown
	// Except on the resize corner: floatWinResize already consumed the chrome's pressed flag, so exclude it by rect.
	if pressed && c.hovering(pv) && !pointIn(c.mouseX, c.mouseY, grip) {
		a.ghostDrag = true
		a.ghostStart = [2]int32{c.mouseX, c.mouseY}
		a.ghostBase = [2]int{a.draftRef().PairOffX, a.draftRef().PairOffY}
	}
	if a.pairWin.resizing { // a resize that started outside pv must not capture it mid-gesture either
		a.ghostDrag = false
	}
	if !c.mouseDown {
		a.ghostDrag = false
	}
	if a.ghostDrag && pv.W > 0 && pv.H > 0 {
		a.setPairOffset(a.ghostBase[0]+int(c.mouseX-a.ghostStart[0])*offsetLimit/int(pv.W), a.ghostBase[1]+int(c.mouseY-a.ghostStart[1])*offsetLimit/int(pv.H))
		a.refreshPairOffsetBufs() // a focused numeric row must follow the drag live
	}
	// Arrow keys nudge 1%, only with no text field focused (they would move the caret); up lowers Y, matching the drag.
	if c.focusID == "" {
		x, y := a.draftRef().PairOffX, a.draftRef().PairOffY
		switch c.keyPressed {
		case sdl.K_LEFT:
			a.setPairOffset(x-1, y)
		case sdl.K_RIGHT:
			a.setPairOffset(x+1, y)
		case sdl.K_UP:
			a.setPairOffset(x, y-1)
		case sdl.K_DOWN:
			a.setPairOffset(x, y+1)
		}
	}
}

// ghostFallbackEmote is AO's conventional default idle, guessed while a character's real sprite is unknown.
const ghostFallbackEmote = "normal"

// drawGhostSprite draws a sprite at offset% of the stage at full stage height; the alpha-mod is restored
// because pages are shared with the live viewport.
func (a *App) drawGhostSprite(pv sdl.Rect, name, base string, alts []string, offX, offY int, flip bool, alpha uint8) {
	c := a.ctx
	page, ok := a.d.Store.Get(base)
	if !ok || len(page.Frames) == 0 || page.H == 0 {
		// Warm once per (character, base); a changed base re-warms with the table full, only new characters are capped.
		if a.activeScreen().ghostWarm[name] != base {
			if a.activeScreen().ghostWarm == nil {
				a.activeScreen().ghostWarm = map[string]string{}
			}
			_, known := a.activeScreen().ghostWarm[name]
			if known || len(a.activeScreen().ghostWarm) < ghostWarmCap {
				a.activeScreen().ghostWarm[name] = base
				a.d.Media.Get(assets.ChainKey(base, assets.AssetTypeCharSprite), media.Now, 0, alts...) // AssetType: CharSprite (ghost editor)
			}
		}
		c.Label(pv.X+pv.W/2-c.TextWidth(name)/2, pv.Y+pv.H/2, name, ColTextDim)
		return
	}
	dst := ghostSpriteRect(pv, page.W, page.H, offX, offY)
	if len(page.Frames) > 1 {
		a.NoteAnimating() // the editor ghost loops: keep frames coming through the static skip
	}
	tex := page.Frames[pageFrameLoop(page, a.themeElapsed())]
	_ = tex.SetAlphaMod(alpha)
	if flip {
		c.copyFlip(tex, nil, &dst, sdl.FLIP_HORIZONTAL)
	} else {
		c.copy(tex, nil, &dst)
	}
	_ = tex.SetAlphaMod(255)
}

// ghostSpriteRect scales the sprite to stage height, centres it and slides it by the offsets; the caller clips.
// Not shared with render.splashFitRect: in AO2 only the character has an offset (courtroom.cpp on_pair_offset_changed).
func ghostSpriteRect(pv sdl.Rect, srcW, srcH int32, offX, offY int) sdl.Rect {
	if srcH <= 0 {
		return sdl.Rect{X: pv.X, Y: pv.Y}
	}
	dst := sdl.Rect{H: pv.H, W: pv.H * srcW / srcH}
	dst.X = pv.X + (pv.W-dst.W)/2 + int32(offX)*pv.W/100
	dst.Y = pv.Y + int32(offY)*pv.H/100
	return dst
}

// ghostWarmCap bounds the ghost editor's prefetch dedupe table.
const ghostWarmCap = 16

const offsetStep = 5

// The pair-offset row's layout: label, typed field, the - and + buttons and the lock button.
const (
	offsetLabelW   int32 = 86
	offsetFieldW   int32 = 56
	offsetFieldGap int32 = 6
	offsetBtnPx    int32 = 24
	offsetBtnGap   int32 = 4
	offsetRowH     int32 = 26
	// offsetBtnCount is how many buttons end a row: minus, plus and the lock.
	offsetBtnCount int32 = 3
	// offsetLockIconPx is the lock drawn inside its button.
	offsetLockIconPx int32 = 14
	// offsetRowW is the width of a whole row, which the Pair panel's minimum width has to hold in its right column.
	offsetRowW = offsetLabelW + offsetFieldW + offsetFieldGap + offsetBtnCount*offsetBtnPx + (offsetBtnCount-1)*offsetBtnGap
	// pairResetRowH is the room the Reset Position button takes under the offset rows.
	pairResetRowH = btnH + pad
)

// The heights of the rows in the Pair panel's right column, from the top down to the stage preview. The panel's minimum
// height is built from them, so the stage keeps room whatever they are.
const (
	pairGapUnderTitle int32 = 10 // between the title bar and the first row
	pairOffsetRowStep int32 = 34 // one Offset row, with the space below it
	pairOffsetRows    int32 = 2  // Offset X and Offset Y
	pairFlipRowH      int32 = 28
	pairOrderRowH     int32 = 36
	pairHintRowsH     int32 = 42 // the two lines under the order row when there is no group
	// pairStageRoomH is what the list and the controls need besides these rows: the room under the last row, and the
	// stage preview at its least height.
	pairStageRoomH = pad + ghostMinHeightPx
	// pairListMinH is the least height the partner list needs on the left.
	pairListMinH = 320
	// pairRowsAboveStageH is every row above the stage preview, outside a group.
	pairRowsAboveStageH = floatTitleH + pairGapUnderTitle + pairOffsetRows*pairOffsetRowStep + pairResetRowH +
		pairFlipRowH + pairOrderRowH + pairHintRowsH
)

// offsetControl draws one pair-offset row: a typed field that commits only on a valid parse, -/+ buttons, the wheel and
// a lock. While *isLocked is set the value stays as it is: typing, the buttons and the wheel change nothing.
func (a *App) offsetControl(id string, x, y int32, label string, val int, buf *string, isLocked *bool) int {
	c := a.ctx
	c.Label(x, y+4, label, ColText)
	fx := x + offsetLabelW
	if c.focusID != id || *isLocked {
		*buf = strconv.Itoa(val) // not editing, or locked: mirror the canonical value
	}
	next, _ := c.TextField(id, sdl.Rect{X: fx, Y: y, W: offsetFieldW, H: fieldH}, *buf, "0")
	if next != *buf && !*isLocked {
		*buf = next
		if n, err := strconv.Atoi(strings.TrimSpace(next)); err == nil {
			val = clampOffset(n)
		}
	}
	typed := val // the value as of the typed commit — any change below is a mouse edit
	bx := fx + offsetFieldW + offsetFieldGap
	minus := sdl.Rect{X: bx, Y: y, W: offsetBtnPx, H: offsetBtnPx}
	plus := sdl.Rect{X: minus.X + offsetBtnPx + offsetBtnGap, Y: y, W: offsetBtnPx, H: offsetBtnPx}
	lock := sdl.Rect{X: plus.X + offsetBtnPx + offsetBtnGap, Y: y, W: offsetBtnPx, H: offsetBtnPx}
	if *isLocked {
		// Greyed out and not clickable; only the lock button reacts.
		c.ButtonCol(minus, "-", ColPanel, ColPanel, ColPanelHi, ColTextDim)
		c.ButtonCol(plus, "+", ColPanel, ColPanel, ColPanelHi, ColTextDim)
	} else {
		if c.Button(minus, "-") {
			val = clampOffset(val - offsetStep)
		}
		if c.Button(plus, "+") {
			val = clampOffset(val + offsetStep)
		}
		row := sdl.Rect{X: x, Y: y, W: lock.X - x, H: offsetRowH}
		if c.hovering(row) && c.wheelY != 0 {
			val = clampOffset(val + int(c.wheelY)*offsetStep)
		}
	}
	if a.offsetLockButton(lock, *isLocked) {
		*isLocked = !*isLocked
	}
	// While focused the field shows the edit buffer, so a mouse edit must refresh it; typing keeps its partial input.
	if val != typed && c.focusID == id {
		*buf = strconv.Itoa(val) // textField clamps the caret to the new length
	}
	return val
}

// offsetLockButton draws an axis's lock: a closed lock in the highlight colour while locked, an open one while not. It
// reports a click.
func (a *App) offsetLockButton(r sdl.Rect, isLocked bool) bool {
	c := a.ctx
	icon, tip := iconShapeUnlock, "Lock this axis: keep it where it is"
	bg, hoverBg, border, ink := ColPanel, ColPanelHi, ColAccent, ColText
	if isLocked {
		icon, tip = iconShapeLock, "This axis is locked. Click to unlock it"
		bg, hoverBg, border, ink = ColAccent, ColAccent, ColAccent, ColBackground
	}
	clicked := c.ButtonCol(r, "", bg, hoverBg, border, ink)
	inset := (r.W - offsetLockIconPx) / 2
	c.Icon(icon, sdl.Rect{X: r.X + inset, Y: r.Y + (r.H-offsetLockIconPx)/2, W: offsetLockIconPx, H: offsetLockIconPx}, ink)
	c.Tooltip(r, tip)
	return clicked
}

// setPairOffset moves the pair offset to (x, y), clamped, leaving a locked axis where it is. The stage drag and the
// arrow keys go through it.
func (a *App) setPairOffset(x, y int) {
	d, s := a.draftRef(), a.activeScreen()
	if !s.pairLockX {
		d.PairOffX = clampOffset(x)
	}
	if !s.pairLockY {
		d.PairOffY = clampOffset(y)
	}
}

// resetPairOffset puts both axes back at zero. A lock does not hold against it: it only guards the other controls.
func (a *App) resetPairOffset() {
	a.draftRef().PairOffX, a.draftRef().PairOffY = 0, 0
	a.refreshPairOffsetBufs()
}

// offsetLimit is the largest pair offset in either direction, in percent of the stage.
const offsetLimit = 100

func clampOffset(v int) int {
	return min(max(v, -offsetLimit), offsetLimit)
}

// refreshPairOffsetBufs re-syncs a focused offset field's buffer after the value changed by stage drag or arrow nudge.
func (a *App) refreshPairOffsetBufs() {
	switch a.ctx.focusID {
	case "pairoffx":
		a.activeScreen().pairOffXText = strconv.Itoa(a.draftRef().PairOffX)
	case "pairoffy":
		a.activeScreen().pairOffYText = strconv.Itoa(a.draftRef().PairOffY)
	}
}

func (a *App) pairLabel() string {
	if a.activeScreen().pairWith <= protocol.UnpairedCharID || a.activeState().sess == nil || a.activeScreen().pairWith >= len(a.activeState().sess.Chars) {
		return "(unpaired)"
	}
	return fmt.Sprintf("%d — %s", a.activeScreen().pairWith, a.activeState().sess.Chars[a.activeScreen().pairWith].Name)
}

// funColor applies the outgoing colour modes, rainbow first: \cr markup, a random palette index, or customRGB >= 0 as
// \c#RRGGBB markup with the nearest standard index on the wire; blank and space sends are left alone.
func funColor(text string, color, ext, customRGB int, rainbow, random bool, randIdx int) (string, int) {
	if text == "" || text == " " {
		return text, color
	}
	switch {
	case rainbow:
		return "\\cr" + text, color
	case random:
		return text, randIdx
	case customRGB >= 0:
		return fmt.Sprintf("\\c#%06x%s", customRGB&0xFFFFFF, text),
			render.NearestTextColorIndex(uint8(customRGB>>16), uint8(customRGB>>8), uint8(customRGB))
	case ext >= 0 && ext < render.ExtColorCount():
		// Exact colour rides as inline markup; the wire text_color is the nearest standard index for stock AO2 clients.
		e := render.ExtColorAt(ext)
		return "\\c" + string(e.Code) + text, e.Wire
	}
	return text, color
}

// midEmoteResolver resolves a :stem: shortcode against the emote list (Anim or Comment, case-insensitive);
// the wire's silence sentinels "", "0" and "1" read as no sound.
func (a *App) midEmoteResolver(stem string) (courtroom.MidEmote, bool) {
	for i := range a.activeScreen().emotes {
		e := &a.activeScreen().emotes[i]
		if strings.EqualFold(e.Anim, stem) || strings.EqualFold(e.Comment, stem) {
			sfx := e.SFXName
			if sfx == "" || sfx == "0" || sfx == "1" {
				sfx = ""
			}
			return courtroom.MidEmote{Pre: e.Preanim, Emote: e.Anim, SFX: sfx}, true
		}
	}
	return courtroom.MidEmote{}, false
}

// sendIC builds and sends the MS; the interjection is armed state (the draft's ICShout, AO2's objection_state) read
// here, as in on_chat_return_pressed (courtroom.cpp:2136-2147), so a shout button is not a send button.
func (a *App) sendIC() {
	d := a.draftRef()
	shout := d.ICShout
	text := strings.TrimSpace(d.IC)
	if cmdHandled := a.handleChatCommand(text); cmdHandled {
		d.IC = "" // commands clear instantly — the field's undo history catches it (Ctrl+Z)
		return
	}
	// Typed :emote: shortcodes become the internal <e:...> marker, readable to non-AsyncAO clients.
	text = courtroom.ExpandMidTextShortcodes(text, a.midEmoteResolver)
	// Blankpost: empty input sends AO's single-space message, since servers reject truly empty ones.
	if text == "" && shout == 0 {
		text = " "
	}
	if a.activeState().sess.MyCharID < 0 {
		return
	}
	// Muted (AO2 set_mute; on_chat_return_pressed returns early): refuse but keep the line, as no echo will clear it.
	if a.activeState().sess.Muted {
		a.pushOOC("[SERVER] You're muted — that message wasn't sent.", "", false)
		return
	}
	// AO2-Client chat_ratelimit parity: drop sends inside the window.
	if _, _, rateMs := a.d.Prefs.Load().Timing(); rateMs > 0 &&
		time.Since(a.activeState().lastICSend) < time.Duration(rateMs)*time.Millisecond {
		return
	}
	// Auto-random emote; placed after the command, blankpost and rate-limit guards so a dropped send does not roll.
	if a.d.Prefs.Load().RandomEmote {
		a.randomEmoteForSend()
	}
	emote := courtroom.Emote{Anim: "normal", Preanim: "-", DeskMod: protocol.DeskShow}
	if d.EmoteIdx >= 0 && d.EmoteIdx < len(a.activeScreen().emotes) {
		emote = a.activeScreen().emotes[d.EmoteIdx]
	}
	hasPre := emoteHasPreanim(&emote)
	// The emote's sound accompanies the preanim only, so a line with Pre unticked carries the silence sentinel.
	sfxName := outgoingSFXName(&emote, d.ICPreanim, d.SFXChoice, a.activeScreen().sfxChoices)
	// AO2's sfx_on_idle rewrite (courtroom.cpp:2102-2116): a picked sound on an idle or zoom line promotes the mod,
	// blanks the pre name and zeroes the delay so receivers play it with no animation.
	emoteMod := protocol.NormalizeOutgoingEmoteMod(emote.Mod, hasPre, d.ICPreanim, false, a.activeState().sess.Features)
	preEmote, sfxDelay := emote.Preanim, emote.SFXDelay
	if m, promoted := sfxIdlePromotion(emoteMod, d.SFXChoice, a.d.Prefs.Load().SFXOnIdle, a.activeState().sess.Features.Has(protocol.FeaturePrezoom)); promoted {
		emoteMod, preEmote, sfxDelay = m, "", 0
	}
	// Per-emote blip override (2.9.1 custom_blips), else the character's.
	blip := emote.Blip
	if blip == "" {
		blip = a.activeScreen().charBlips
	}
	// Sticky FX wraps the message, then ParseTextEffects pulls the markup into display-indexed spans in an invisible
	// frame, so AO2/webAO show plain text. A markup-only message falls back to a blankpost.
	text = a.applyStickyEffect(text)
	text, effectSpans := courtroom.ParseTextEffects(text)
	if strings.TrimSpace(text) == "" && shout == 0 {
		text, effectSpans = " ", nil
	}
	// The tab path needs the evidence id on the draft before SendIC builds the MS.
	if idx := a.activeScreen().evidIdx; d.EvidencePresent && idx >= 0 && idx < len(a.activeState().sess.Evidence) {
		d.EvidenceID = idx + 1
	} else {
		d.EvidenceID = 0
	}
	curStyle := a.mySpriteStyle()
	mex, hidden := a.styleTravels()
	needHiddenMarkers := false
	if hidden {
		// Hidden style/effects trailers are appended after funColor/parse; route that uncommon case through the
		// direct builder so the clean tab.SendIC path never mutates the recall/pending draft with markers.
		needHiddenMarkers = courtroom.EncodeStyleChangeMarker(curStyle, a.activeState().lastSentStyle) != "" || len(effectSpans) > 0
	}
	if !needHiddenMarkers && a.activeState().sess != nil {
		customRGB := -1
		if d.ICCustomOn {
			customRGB = d.ICCustomRGB
		}
		colored, wireColor := funColor(text, d.ICColor, d.ICExtColor-1, customRGB,
			a.d.Prefs.Load().RainbowMessages, a.d.Prefs.Load().RandomMessageColor, rand.IntN(render.TextColorCount))
		markup := colored[:len(colored)-len(text)]
		opts := tab.SendICOptions{
			Emote:           emote,
			SFXChoices:      a.activeScreen().sfxChoices,
			Blip:            a.activeScreen().charBlips,
			SavedShowname:   a.d.Prefs.Load().Showname,
			PairWith:        a.activeScreen().pairWith,
			PairOrder:       a.activeScreen().pairOrder,
			Effects:         a.outgoingEffectsField(),
			ColorMarkup:     markup,
			WireColor:       wireColor,
			ResolveMidEmote: a.midEmoteResolver,
			SFXOnIdle:       a.d.Prefs.Load().SFXOnIdle,
			Reset:           a.postSendOptions(),
		}
		if shout == protocol.ShoutCustom && a.activeScreen().customIdx >= 0 && a.activeScreen().customIdx < len(a.activeScreen().customShouts) {
			opts.CustomShoutFile = a.activeScreen().customShouts[a.activeScreen().customIdx].File
		}
		if mex {
			spans := make([]scene.TextEffectSpan, len(effectSpans))
			copy(spans, effectSpans)
			if d.ICAdditive && courtroom.AdditiveWantsLeadingSpace(text) {
				for i := range spans {
					spans[i].Start++
				}
			}
			wireText := colored
			if d.ICAdditive {
				wireText = courtroom.AdditiveOutgoingLeadingSpace(wireText)
			}
			opts.Look = courtroom.StyleLook(curStyle)
			opts.TextEffects = courtroom.WriteTextEffects(wireText, courtroom.SentSpans(wireText, spans))
		}
		if t, commit := a.tabForSendState(a.activeState()); t != nil {
			origColor := d.ICColor
			if markup == "" && wireColor != t.Draft.ICColor {
				t.Draft.ICColor = wireColor
			}
			sent := t.SendIC(opts)
			commit()
			d.ICColor = origColor
			if hidden {
				a.activeState().lastSentStyle = curStyle
			} else {
				a.activeState().lastSentStyle = scene.SpriteStyle{}
			}
			if sent {
				a.activeState().lastICSend = time.Now()
			}
			return
		}
	}
	customRGB := -1
	if d.ICCustomOn {
		customRGB = d.ICCustomRGB
	}
	text, msgColor := funColor(text, d.ICColor, d.ICExtColor-1, customRGB, a.d.Prefs.Load().RainbowMessages, a.d.Prefs.Load().RandomMessageColor, rand.IntN(render.TextColorCount))
	// The style and the effects go in a MEX. Servers without it get them as hidden characters at the end of the text
	// if the player wants that: only on change for the style, as other clients blip for each hidden character.
	if hidden {
		text += courtroom.EncodeStyleChangeMarker(curStyle, a.activeState().lastSentStyle)
		a.activeState().lastSentStyle = curStyle
	} else {
		a.activeState().lastSentStyle = scene.SpriteStyle{} // so the style goes out again once hidden characters are back
	}
	// The additive prepend below shifts visible runes right by one but spans were indexed without it, so shift before
	// EncodeEffectsMarker bakes them. Same predicate as the prepend; the first visible rune is unchanged until there.
	if d.ICAdditive && courtroom.AdditiveWantsLeadingSpace(text) {
		for i := range effectSpans {
			effectSpans[i].Start++
		}
	}
	// Effect spans: same channel, appended last; unlike the style they belong to this message only.
	if hidden {
		text += courtroom.EncodeEffectsMarker(effectSpans)
	}
	// AO2 additive parity (courtroom.cpp:2320-2326, 6563-6573): prepend the separating space at packet build, not the
	// field, so the IC draft stays clean. Applied last: markers ride the tail, and the helper sees past funColor markup.
	if d.ICAdditive {
		text = courtroom.AdditiveOutgoingLeadingSpace(text)
	}
	look, textEffects := "", ""
	if mex {
		look, textEffects = courtroom.StyleLook(curStyle), courtroom.WriteTextEffects(text, courtroom.SentSpans(text, effectSpans))
	}
	out := protocol.OutgoingMS{
		Look:        look,
		TextEffects: textEffects,
		DeskMod:     emote.DeskMod,      // the emote's char.ini desk_mod (was hardcoded 1, so no-desk emotes never hid the desk)
		PreEmote:    preEmote,           // blanked by the sfx_on_idle promotion above, else the emote's own
		CharName:    a.activeCharName(), // iniswap: the wire carries the custom folder
		Emote:       emote.Anim,
		Message:     text,
		SFXName:     sfxName,
		SFXDelay:    sfxDelay, // zeroed by the sfx_on_idle promotion above, else the emote's own
		LoopingSFX:  emote.SFXLoop,
		// char.ini [<emote>_Frame*] in AO2's wire format; an IC-bar SFX pick leaves the per-frame map alone, like AO2.
		FrameShake:   emote.FrameShake,
		FrameRealize: emote.FrameRealize,
		FrameSFX:     emote.FrameSFX,
		Blipname:     blip,
		Side:         a.mySide(),
		// Never ship raw char.ini emote mods: legacy 2/3/4 values make schema-strict clients drop the message.
		// Pre unticked forces idle, and the echo re-runs this through scenemaker, so local staging matches.
		EmoteMod:    emoteMod, // normalized + possibly sfx_on_idle-promoted above
		CharID:      a.activeState().sess.MyCharID,
		Objection:   shout,
		TextColor:   msgColor, // swatch cycler, or M61 random-per-message colour
		Showname:    a.effectiveShowname(),
		PairWith:    a.activeScreen().pairWith,
		PairOrder:   a.activeScreen().pairOrder,
		OffsetX:     d.PairOffX,
		OffsetY:     d.PairOffY,
		Flip:        d.Flip,
		Immediate:   d.OutgoingImmediate(),            // non-interrupting preanim — only ships when Pre is also on; AO2's pre_no_interrupt rides ui_pre
		Additive:    d.ICAdditive,                     // #14 2.8: this message appends to your last (gated to the additive server + pref in the IC row)
		Slide:       d.ICSlide,                        // #21: slide into position instead of cutting (AO2 ui_slide)
		Realization: d.ICRealize,                      // #21: white flash + sound on this message (AO2 realization_state)
		Screenshake: d.ICShake,                        // #21: shake the courtroom on this message (AO2 screenshake_state)
		KFOCompat:   a.activeState().sess.KFOCompat(), // KFO-Server only: fill empty frame/effect fields (its MS validator rejects them)
		// AO2 ui_effects_dropdown: "<name>|<folder>|<sound>", "" for None (courtroom.cpp:2296-2308).
		Effects: a.outgoingEffectsField(),
	}
	// Named custom interjection (2.10): the wire carries "4&<stem>"
	// (formatObjection assembles it; courtroom.cpp:2142).
	if shout == protocol.ShoutCustom && a.activeScreen().customIdx >= 0 && a.activeScreen().customIdx < len(a.activeScreen().customShouts) {
		out.CustomShout = a.activeScreen().customShouts[a.activeScreen().customIdx].File
	}
	// Armed evidence rides this message; the wire shifts ids by 1 because
	// 0 means "no evidence" (legacy standard, courtroom.cpp:2160).
	if idx := a.activeScreen().evidIdx; d.EvidencePresent && idx >= 0 && idx < len(a.activeState().sess.Evidence) {
		d.EvidenceID = idx + 1
	} else {
		d.EvidenceID = 0
	}
	out.EvidenceID = d.OutgoingEvidenceID()
	a.activeState().sess.SendChat(out)
	a.activeState().lastICSend = time.Now()
	// Keep-until-echo (AO2 handle_chatmessage, courtroom.cpp): tsuserver-family servers silently swallow an MS inside
	// another's delay window (area.set_next_msg_delay), so the echo clears the input; evidence stays armed too.
	// One-shot arms clear optimistically where AO2 does (courtroom.cpp:2327-2329, :2362), and the sticky picks
	// reset where AO2's reset_ui does (courtroom.cpp:2340-2359).
	d.SendIC(a.postSendOptions())
}

// postSendOptions resolves the sticky picks a send drops from the player's preferences and the picked overlay effect.
func (a *App) postSendOptions() tab.SendOptions {
	d := a.draftRef()
	p := a.d.Prefs.Load()
	return tab.SendOptions{
		ResetPreanim: !p.StickyPreanims,
		ResetSFX:     !p.StickySounds && (p.SFXOnIdle || d.ICPreanim),
		ResetOverlay: !p.StickyEffects && a.overlayClearsAfterSend(),
	}
}

// overlayClearsAfterSend is courtroom.cpp:2348-2354 without the global sticky switch: the pick clears only when one
// is picked and the effect does not declare itself sticky.
func (a *App) overlayClearsAfterSend() bool {
	d := a.draftRef()
	choices := a.overlayChoices()
	if d.OverlayChoice <= 0 || d.OverlayChoice >= len(choices) {
		return false
	}
	fx, ok := a.overlayRosterFXFor(a.myOverlayFolder(), choices[d.OverlayChoice])
	return !ok || !fx.Sticky
}

// noteOwnICEcho handles the server's echo of our own IC message (AO2 handle_chatmessage): consumes the evidence state
// and strips the sent line from the start of the box, keeping anything typed during the round trip.
func (s *sessionState) noteOwnICEcho() {
	// An empty pending snapshot or a draft that no longer opens with the sent text leaves the box untouched;
	// the field's undo history records the clear at its next draw, so Ctrl+Z restores it.
	s.draftRef().NoteICEcho()
}

// recallIC walks the IC sent history on Up/Down when the IC field is focused.
func (a *App) recallIC() {
	c := a.ctx
	if c.focusID != "ic" || (c.keyPressed != sdl.K_UP && c.keyPressed != sdl.K_DOWN) {
		return
	}
	if a.draftRef().RecallIC(c.keyPressed == sdl.K_UP) {
		c.keyPressed = 0
	}
}

// recallOOC walks the OOC sent history on Up/Down when any OOC field is focused.
func (a *App) recallOOC() {
	c := a.ctx
	if !isOOCField(c.focusID) || (c.keyPressed != sdl.K_UP && c.keyPressed != sdl.K_DOWN) {
		return
	}
	d := a.draftRef()
	up := c.keyPressed == sdl.K_UP
	if up && !a.activeScreen().oocRecalling {
		a.activeScreen().oocRecallDraft = d.OOC
	}
	if !d.RecallOOC(up) {
		return
	}
	c.keyPressed = 0
	if up {
		a.activeScreen().oocRecalling = true
	} else if a.activeScreen().oocRecalling && d.OOC == a.activeScreen().oocRecallDraft {
		a.activeScreen().oocRecalling = false
	}
}

// Area card fills: locked dark red with a brighter outline, current area a dim accent.
var (
	areaLockedBg     = sdl.Color{R: 96, G: 32, B: 32, A: 255}
	areaLockedBorder = sdl.Color{R: 170, G: 64, B: 64, A: 255}
	areaCurrentBg    = sdl.Color{R: 40, G: 56, B: 96, A: 255}
)

// areaCardGap is the vertical space between area cards so each reads as a separate button.
const areaCardGap = 5

// areaStatusColor keys the area row color to the tsuserver status set.
func areaStatusColor(status string) sdl.Color {
	switch strings.ToUpper(status) {
	case "LOOKING-FOR-PLAYERS", "LFP":
		return sdl.Color{R: 110, G: 230, B: 110, A: 255} // recruiting: green
	case "CASING", "RP", "GAMING":
		return sdl.Color{R: 250, G: 190, B: 80, A: 255} // busy: amber
	case "RECESS":
		return sdl.Color{R: 120, G: 180, B: 255, A: 255} // paused: blue
	case "IDLE":
		return ColTextDim
	default:
		return ColText
	}
}

// defaultSide is the side AO assumes when nothing has set one — the same
// fallback AO2-Client's current_or_default_side() ends on.
const defaultSide = "wit"

// mySide is our position (char.ini side or /pos), never the last speaker's: strict receivers such as LemmyAO
// reject custom side strings.
func (a *App) mySide() string {
	return a.draftRef().SideOrDefault()
}

// handleChatCommand implements /pair <id>, /unpair, /offset <x> [y] and /pos <side>.
func (a *App) handleChatCommand(text string) bool {
	switch {
	case strings.HasPrefix(text, "/pos "):
		// applySide lowercases, trims and forwards /pos to the server.
		a.applySide(strings.TrimPrefix(text, "/pos "))
		return true
	case strings.HasPrefix(text, "/pair "):
		if id, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(text, "/pair "))); err == nil {
			a.activeScreen().pairWith = id
		}
		return true
	case text == "/unpair":
		a.activeScreen().pairWith = protocol.UnpairedCharID
		return true
	case strings.HasPrefix(text, "/offset "):
		parts := strings.Fields(strings.TrimPrefix(text, "/offset "))
		x, y := a.draftRef().PairOffX, a.draftRef().PairOffY
		if len(parts) >= 1 {
			if n, err := strconv.Atoi(parts[0]); err == nil {
				x = n
			}
		}
		if len(parts) >= 2 {
			if n, err := strconv.Atoi(parts[1]); err == nil {
				y = n
			}
		}
		a.setPairOffset(x, y)     // a locked axis keeps its value
		a.refreshPairOffsetBufs() // pair panel rows mirror the command
		return true
	}
	return false
}

// renderRaster rasterizes the current message; comicInk forces the default colour dark for the comic's white bubble.
func renderRaster(a *App, sc *scene.Scene, wrapW int32, skinned bool, pct int, comicInk bool) (*render.MessageRaster, error) {
	col := chatBaseColor(a, sc, skinned, comicInk)
	// The theme's "message" family when declared, else the first covering font; the export passes a frame-fitted size.
	logFont := a.messageFontFor(pct, sc.MessageText)
	// Device-scaled face keeps the live chatbox crisp; exports bracket textDevPct to 100, so UI scale cannot leak in.
	dev := a.ctx.textDevPct
	font := a.ctx.deviceFontFor(logFont, pct)
	// AO2's row advance for the theme's message face in device pixels; 0 with no family or no OS/2 value in the face.
	pitch := a.themeRowPitchDevice(elemMessage, pct)
	// Per-glyph fallback for emoji or mixed scripts no single face covers; plain messages stay on the fast paths below.
	needEmoji := render.NeedsEmojiFallback(sc.MessageText)
	if needEmoji || !a.ctx.coversFace(logFont, sc.MessageText) {
		if needEmoji {
			a.ensureEmojiFontLoad() // kick off the one off-thread system-emoji read
		}
		var spans []render.ColorSpan
		if sceneNeedsStyled(sc.MessageStyles) {
			spans = buildColorSpans(sc.MessageStyles, col)
		} else {
			spans = []render.ColorSpan{{Len: len([]rune(sc.MessageText)), Color: col}}
		}
		textFonts := a.ctx.deviceCoverRunes(logFont, pct, []rune(sc.MessageText))
		m, err := render.RasterizeFallback(a.ctx.Ren, textFonts, a.ctx.emojiDeviceFont(pct), sc.MessageText, spans, wrapW, dev)
		return centerRaster(m, err, sc, wrapW, pitch)
	}
	// Inline \cN colours take the span raster; plain messages the single-colour path.
	if sceneNeedsStyled(sc.MessageStyles) {
		m, err := render.RasterizeStyled(a.ctx.Ren, font, sc.MessageText, buildColorSpans(sc.MessageStyles, col), wrapW, dev)
		return centerRaster(m, err, sc, wrapW, pitch)
	}
	m, err := render.Rasterize(a.ctx.Ren, font, sc.MessageText, wrapW, col, dev)
	return centerRaster(m, err, sc, wrapW, pitch)
}

// centerRaster applies webAO "~~" centring (Scene.Centered) and the theme's row pitch to a freshly built raster.
func centerRaster(m *render.MessageRaster, err error, sc *scene.Scene, wrapW int32, rowPitch int32) (*render.MessageRaster, error) {
	if err != nil || m == nil {
		return m, err
	}
	if sc.Centered {
		m.Center(wrapW)
	}
	// Applied here, not at the three build sites, so they cannot disagree on row spacing; a no-op without a row pitch.
	m.UseRowPitch(rowPitch)
	return m, err
}

// chatBaseColor resolves a message's default colour: the theme's "message" colour replaces only code 0, and only while
// the theme's own skin is drawn (its colours assume that skin); comicInk forces dark ink.
func chatBaseColor(a *App, sc *scene.Scene, skinned, comicInk bool) sdl.Color {
	col := render.TextColor(sc.TextColor)
	switch {
	case sc.TextColor != 0:
		// an explicit message colour always wins (reads on either background)
	case comicInk:
		col = comicBubbleInk
	case skinned && sc.ChatSkinMsgHas:
		// The speaker's own chatbox ink wins: AO2's get_design_element resolves the chatbox folder first (set_font).
		col = sdl.Color{R: sc.ChatSkinMsgColor.R, G: sc.ChatSkinMsgColor.G, B: sc.ChatSkinMsgColor.B, A: 255}
	case skinned && a.themeHasMsg:
		col = a.themeMsgCol
	}
	return col
}

// glyphCacheCap bounds the shared white-glyph cache, enough for a 256-char message's glyphs across a couple of sizes.
const glyphCacheCap = 512

// renderAnimated builds the per-glyph layout for an effects message and returns it with the glyph cache's face.
func renderAnimated(a *App, sc *scene.Scene, wrapW int32, skinned bool, pct int) (*render.AnimatedText, *ttf.Font) {
	col := chatBaseColor(a, sc, skinned, false)
	// Logical face: pen positions and effect offsets are not scale-aware, so this path draws 1:1, soft above 100%.
	font := a.messageFontFor(pct, sc.MessageText) // #39: the theme's "message" family, if it names one
	// Resolves each rune's face as a plain message does (CJK, emoji); built once per message so Draw stays zero-alloc.
	resolve := a.animFontResolver(font, pct, sc.MessageText)
	at := render.RasterizeAnimated(font, sc.MessageText, toRenderEffectSpans(sc.MessageEffects), animColors(sc, col), wrapW, resolve, a.ctx.fontChainGen)
	// Same AO2 row advance as the plain raster, in the logical pixels this path lays out in.
	at.UseRowPitch(a.themeRowPitchLogical(elemMessage, pct))
	return at, font
}

// animColors flattens inline-colour runs into a per-rune slice; an unstyled message returns one element that
// RasterizeAnimated clamps to. Bold and italic do not compose with effects.
func animColors(sc *scene.Scene, base sdl.Color) []sdl.Color {
	if !sceneNeedsStyled(sc.MessageStyles) {
		return []sdl.Color{base}
	}
	spans := buildColorSpans(sc.MessageStyles, base)
	n := 0
	for _, s := range spans {
		n += s.Len
	}
	out := make([]sdl.Color, 0, n)
	for _, s := range spans {
		for k := 0; k < s.Len; k++ {
			out = append(out, s.Color)
		}
	}
	return out
}

// toRenderEffectSpans maps courtroom spans to render spans; effect ids are equal, so this is a straight copy.
func toRenderEffectSpans(spans []scene.TextEffectSpan) []render.EffectSpan {
	if len(spans) == 0 {
		return nil
	}
	out := make([]render.EffectSpan, len(spans))
	for i, s := range spans {
		out[i] = render.EffectSpan{Start: s.Start, Len: s.Len, Effect: s.Effect}
	}
	return out
}

// effectsSig folds effect spans into a cache key because the effects frame is stripped from MessageRaw.
func effectsSig(spans []scene.TextEffectSpan) uint64 {
	const fnvOffset, fnvPrime = 1469598103934665603, 1099511628211
	h := uint64(fnvOffset)
	for _, s := range spans {
		h = (h ^ uint64(uint32(s.Start))) * fnvPrime
		h = (h ^ uint64(uint32(s.Len))) * fnvPrime
		h = (h ^ uint64(s.Effect)) * fnvPrime
	}
	return h
}

// sceneNeedsStyled reports whether any style run has a non-default colour, bold or italic (multi-span raster).
func sceneNeedsStyled(styles []scene.StyleRun) bool {
	for _, s := range styles {
		if s.Color != courtroom.ColorDefault || s.Bold || s.Italic {
			return true
		}
	}
	return false
}

// icColorChoices is the IC colour dropdown: wire palette, extended AsyncAO colours, then the fun modes;
// built at init because the IC row reads it every frame and must not allocate.
var (
	extColorFirst     = len(render.TextColorNames())
	icColorRainbowIdx = extColorFirst + render.ExtColorCount()
	icColorRandomIdx  = icColorRainbowIdx + 1
	icColorCustomIdx  = icColorRandomIdx + 1
	icColorChoices    = buildICColorChoices()
)

// buildICColorChoices assembles the dropdown labels: palette names, extended names, then Rainbow/Random/Custom.
func buildICColorChoices() []string {
	out := append([]string{}, render.TextColorNames()...)
	for i := 0; i < render.ExtColorCount(); i++ {
		out = append(out, render.ExtColorAt(i).Name)
	}
	return append(out, "Rainbow", "Random", "Custom…")
}

// applyICColorChoice routes a dropdown pick; the kinds are exclusive and only a standard 0..8 pick touches the draft's ICColor,
// the wire text_color, because extended colours ship as markup.
func (a *App) applyICColorChoice(next int) {
	a.draftRef().ICCustomOn = false // every non-Custom pick turns the free hex off (mutual exclusion)
	switch {
	case next == icColorCustomIdx:
		// Seed from the last saved custom colour and open the wheel.
		a.draftRef().ICCustomOn = true
		a.draftRef().ICCustomRGB = a.d.Prefs.Load().ICCustomColorRGB()
		a.activeScreen().showICColorWheel = true
		a.d.Prefs.Update(func(sn *config.Settings) { sn.RainbowMessages = false })
		a.d.Prefs.Update(func(sn *config.Settings) { sn.RandomMessageColor = false })
		a.draftRef().ICExtColor = 0
	case next == icColorRainbowIdx:
		a.d.Prefs.Update(func(sn *config.Settings) { sn.RainbowMessages = true })
		a.d.Prefs.Update(func(sn *config.Settings) { sn.RandomMessageColor = false })
		a.draftRef().ICExtColor = 0
	case next == icColorRandomIdx:
		a.d.Prefs.Update(func(sn *config.Settings) { sn.RandomMessageColor = true })
		a.d.Prefs.Update(func(sn *config.Settings) { sn.RainbowMessages = false })
		a.draftRef().ICExtColor = 0
	case next >= extColorFirst && next < extColorFirst+render.ExtColorCount():
		a.draftRef().ICExtColor = next - extColorFirst + 1 // 1-based; 0 = none
		a.d.Prefs.Update(func(sn *config.Settings) { sn.RainbowMessages = false })
		a.d.Prefs.Update(func(sn *config.Settings) { sn.RandomMessageColor = false })
	default: // standard palette 0..8
		a.draftRef().ICColor = next
		a.draftRef().ICExtColor = 0
		a.d.Prefs.Update(func(sn *config.Settings) { sn.RainbowMessages = false })
		a.d.Prefs.Update(func(sn *config.Settings) { sn.RandomMessageColor = false })
	}
}

// icColorSelected returns the active dropdown row and its swatch colour, shared by both layouts.
func (a *App) icColorSelected() (sel int, swatch sdl.Color) {
	switch {
	case a.d.Prefs.Load().RainbowMessages:
		return icColorRainbowIdx, chatRainbow[0]
	case a.d.Prefs.Load().RandomMessageColor:
		return icColorRandomIdx, ColTextDim
	case a.draftRef().ICCustomOn:
		return icColorCustomIdx, sdl.Color{R: uint8(a.draftRef().ICCustomRGB >> 16), G: uint8(a.draftRef().ICCustomRGB >> 8), B: uint8(a.draftRef().ICCustomRGB), A: 255}
	case a.draftRef().ICExtColor > 0 && a.draftRef().ICExtColor <= render.ExtColorCount():
		return extColorFirst + a.draftRef().ICExtColor - 1, render.ExtColorAt(a.draftRef().ICExtColor - 1).Color
	default:
		return a.draftRef().ICColor, render.TextColor(a.draftRef().ICColor)
	}
}

// icFieldID is the immediate-mode id of the main IC field in both rows.
const icFieldID = "ic"

// icColorDDID is the immediate-mode id of the IC colour dropdown in both rows.
const icColorDDID = "colordd"

// icColorSel is a snapshot of the IC field's [lo,hi) rune selection, kept for the dropdown after focus is lost.
type icColorSel struct {
	lo, hi int
	active bool
}

// captureICColorSel snapshots the IC selection; call it every frame right before c.Dropdown("colordd", …) in both rows.
// The colour strip draws before the field, so the field is still focused here; the dropdown's open-click then
// reaches the field and unfocuses it before the pick lands next frame.
func (a *App) captureICColorSel() {
	c := a.ctx
	if lo, hi, ok := c.selectionFor(icFieldID, a.draftRef().IC); ok {
		a.activeScreen().icColorSel = icColorSel{lo: lo, hi: hi, active: true} // focused + non-empty: track live
		return
	}
	if c.focusID == icFieldID || c.ddOpen != icColorDDID {
		// Any other unfocus (a click on another widget) makes the snapshot stale; never wrap old rune indices.
		a.activeScreen().icColorSel.active = false
		return
	}
	// Unfocused while the colour dropdown is open: keep the frozen pre-open selection.
}

// applyICColorPick is Courtroom::on_text_color_changed (courtroom.cpp:6364-6403) for both IC bars: wrap a selection
// in its colour's markup (:6366-6389, none for c0), else set the message colour (:6391-6401), then focus_ic_input.
// AsyncAO-only extras have no AO2 markup, so they always set the whole-message colour.
func (a *App) applyICColorPick(next int) {
	sel := a.activeScreen().icColorSel
	a.activeScreen().icColorSel.active = false // consume the snapshot: the next open re-captures
	if sel.active && next >= 0 && next < extColorFirst {
		if start, end, ok := courtroom.AO2MarkupFor(next); ok {
			a.wrapICSelection(sel.lo, sel.hi, start, end)
		}
		// AO2 leaves the whole-message text_color untouched on a selection.
	} else {
		// No snapshot, or an AsyncAO-only colour with no AO2 markup.
		a.applyICColorChoice(next)
	}
	// Safe after a wrap: the open-click cleared caretField, so refocus cannot bring back the consumed selection.
	if !icColorPickOpensWheel(next) {
		a.bounceFocusToIC()
	}
}

// icColorPickOpensWheel reports whether row next opens the colour wheel, the one pick that must not refocus IC input.
// Diverges from courtroom.cpp:6402: AO2 has no Custom… row, and the IC field's Enter would send under the open wheel.
func icColorPickOpensWheel(next int) bool { return next == icColorCustomIdx }

// wrapICSelection splices the AO2 delimiters around the [lo,hi) rune range of the IC draft; field undo history catches it.
func (a *App) wrapICSelection(lo, hi int, start, end rune) {
	rs := []rune(a.draftRef().IC)
	if lo < 0 || hi > len(rs) || lo > hi { // stale snapshot vs a value edited since: ignore
		return
	}
	out := make([]rune, 0, len(rs)+2)
	out = append(out, rs[:lo]...)
	out = append(out, start)
	out = append(out, rs[lo:hi]...)
	out = append(out, end)
	out = append(out, rs[hi:]...)
	a.draftRef().IC = string(out)
}

// chatRainbow is the palette inline rainbow (\cr) cycles through, per rune.
var chatRainbow = []sdl.Color{
	{R: 255, G: 80, B: 80, A: 255},   // red
	{R: 255, G: 165, B: 0, A: 255},   // orange
	{R: 250, G: 235, B: 60, A: 255},  // yellow
	{R: 90, G: 220, B: 90, A: 255},   // green
	{R: 80, G: 200, B: 255, A: 255},  // blue
	{R: 185, G: 120, B: 255, A: 255}, // violet
}

// buildColorSpans resolves style runs into render spans; rainbow expands into per-rune spans across the message.
func buildColorSpans(styles []scene.StyleRun, def sdl.Color) []render.ColorSpan {
	out := make([]render.ColorSpan, 0, len(styles))
	rb := 0
	for _, s := range styles {
		switch {
		case s.Color == courtroom.ColorRainbow:
			for k := 0; k < s.Len; k++ {
				out = append(out, render.ColorSpan{Len: 1, Color: chatRainbow[rb%len(chatRainbow)], Bold: s.Bold, Italic: s.Italic})
				rb++
			}
		case s.Color == courtroom.ColorDefault:
			out = append(out, render.ColorSpan{Len: s.Len, Color: def, Bold: s.Bold, Italic: s.Italic})
		case s.Color >= courtroom.ColorHexBase: // exact transmitted hex: unpack 0xRRGGBB
			rgb := s.Color - courtroom.ColorHexBase
			col := sdl.Color{R: uint8(rgb >> 16), G: uint8(rgb >> 8), B: uint8(rgb), A: 255}
			out = append(out, render.ColorSpan{Len: s.Len, Color: col, Bold: s.Bold, Italic: s.Italic})
		case s.Color >= courtroom.ColorExtBase: // extended AsyncAO color (#98): resolve by inline letter
			col, ok := render.ExtColorByCode(byte(s.Color - courtroom.ColorExtBase))
			if !ok {
				col = def // unknown code → the message's own colour
			}
			out = append(out, render.ColorSpan{Len: s.Len, Color: col, Bold: s.Bold, Italic: s.Italic})
		default:
			out = append(out, render.ColorSpan{Len: s.Len, Color: render.TextColor(s.Color), Bold: s.Bold, Italic: s.Italic})
		}
	}
	return out
}

// emoteDropdownLabelSep separates the ordinal from the comment, matching AO2's QString::number(n + 1) + ": " + comment.
const emoteDropdownLabelSep = ": "

// ensureEmoteChoices rebuilds the emote_dropdown list on a character or count change (AO2-Client emotes.cpp:176);
// it walks a.activeScreen().emotes, not a.activeScreen().emoteVisible, because the row index is the one selectEmote takes.
func (a *App) ensureEmoteChoices() {
	name := a.activeCharName()
	if a.activeScreen().emoteChoicesForName == name && a.activeScreen().emoteChoicesForCount == len(a.activeScreen().emotes) {
		return
	}
	a.activeScreen().emoteChoicesForName, a.activeScreen().emoteChoicesForCount = name, len(a.activeScreen().emotes)
	a.activeScreen().emoteChoices = a.activeScreen().emoteChoices[:0]
	for i := range a.activeScreen().emotes {
		// Deliberate divergence: AO2 shows a bare "2: " for an empty comment; fall back to the anim name like the grid.
		label := a.activeScreen().emotes[i].Comment
		if label == "" {
			label = a.activeScreen().emotes[i].Anim
		}
		a.activeScreen().emoteChoices = append(a.activeScreen().emoteChoices,
			strconv.Itoa(i+1)+emoteDropdownLabelSep+label)
	}
}
