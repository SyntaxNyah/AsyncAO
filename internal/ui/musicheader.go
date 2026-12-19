package ui

// The Music panel's header row: the planner and the overflow menu.
// One left-to-right cursor, so controls can't overlap: Ctx.Widgets.Button doesn't consume clicks, so one click on two
// overlapped buttons fires both.
// AO2-Client keeps these actions and its playback flags in the music list's right-click menu (courtroom.cpp:5821-5875),
// so here the common actions are icon buttons and the rest moves to an overflow menu that right-clicking the list also
// opens.
// Icons are vector (drawToolIcon), not font glyphs: Fonts.Log's primary face isn't guaranteed to cover Geometric Shapes.

import (
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/helper/value"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	// musicIconPx is one square icon button, equal to plStripRowH so controls on the row share a baseline.
	musicIconPx = plStripRowH
	// musicNameMinPx is the narrowest the now-playing readout is drawn at; below it the planner drops it.
	musicNameMinPx = int32(56)
	// musicSearchMinPx is the narrowest the search field stays usable at.
	musicSearchMinPx = int32(70)
	// musicNothingPlaying is AsyncAO's own empty-state text (AO2 leaves ui_music_name blank), so music_name_color
	// doesn't apply.
	musicNothingPlaying = "Nothing playing"
	// musicNowPrefix fronts the readout when something is playing.
	musicNowPrefix = "Now playing: "

	// musicHeaderMaxLines bounds the header's wrap: the action row and search row. A third would eat the track list.
	musicHeaderMaxLines = 2
)

// The header's drop order, highest first; see planMusicHeader.
const (
	// musicDropOnlyRoute: dropping this control removes the ONLY route to its action.
	musicDropOnlyRoute uint8 = iota + 1
	// musicDropShortcut: the action is also a row of the ⋮ menu.
	musicDropShortcut
	// musicDropSearch: filtering is a convenience over a list that is still readable.
	musicDropSearch
	// musicDropReadout: pure information, no action lost.
	musicDropReadout
)

// fontLineH is a face's line height, or 0 with no face: a *ttf.Font in this package can be nil, as on a headless Ctx.
func fontLineH(f *ttf.Font) int32 {
	if f == nil {
		return 0
	}
	return int32(f.Height())
}

// Header control ids. Ids rather than closures keep a plan a plain value with no allocation.
const (
	musicItemStop = iota + 1
	musicItemRandom
	musicItemExpand
	musicItemCollapse
	musicItemMenu
	musicItemNowPlaying
	musicItemSearch
	musicItemCount
)

// musicHeaderMaxItems is the longest the header can get; fixed so the plan is a stack value.
const musicHeaderMaxItems = 8

// musicHeaderPlan is one frame's header; h is the vertical room it took.
type musicHeaderPlan struct {
	items [musicHeaderMaxItems]plToolbarItem
	n     int
	h     int32
}

func (p *musicHeaderPlan) add(id int, label string, r sdl.Rect) {
	if p.n >= musicHeaderMaxItems {
		return
	}
	p.items[p.n] = plToolbarItem{id: id, label: label, r: r}
	p.n++
}

// rect finds a placed control; ok=false means the panel was too small and the draw must skip it.
func (p *musicHeaderPlan) rect(id int) (sdl.Rect, bool) {
	for i := 0; i < p.n; i++ {
		if p.items[i].id == id {
			return p.items[i].r, true
		}
	}
	return sdl.Rect{}, false
}

// planMusicHeader lays out the header for one frame, in on-screen order: the four actions, the menu, the flexible
// readout, then the search row.
// hideSearchRow drops row two and its height, for a theme's own music_search rect (courtroom.cpp:219-222) or the volume
// view. nowPlayingExternal means a theme's music_display plate painted the name (courtroom.cpp:171), so only the
// readout goes.
// planChromeRow shrinks, wraps, then drops by priority, since a theme chooses this rect and a squeezed one is normal.
// Priorities follow reachability: ⋮ never drops, its rows have no other route inside a theme canvas; Stop and Random go
// first, also in the menu; Expand and Collapse go last of the four, in no menu; the readout loses no action.
func planMusicHeader(r sdl.Rect, now string, count string, hideSearchRow, nowPlayingExternal bool, measure func(string) int32) musicHeaderPlan {
	// A fixed array and an index, never a closure: this runs every frame and a capturing closure allocates.
	var want [musicHeaderMaxItems]chromeCtl
	n := 0
	want[n] = chromeCtl{id: musicItemStop, w: musicIconPx, min: musicIconPx, prio: musicDropShortcut}
	n++
	want[n] = chromeCtl{id: musicItemRandom, w: musicIconPx, min: musicIconPx, prio: musicDropShortcut}
	n++
	want[n] = chromeCtl{id: musicItemExpand, w: musicIconPx, min: musicIconPx, prio: musicDropOnlyRoute}
	n++
	want[n] = chromeCtl{id: musicItemCollapse, w: musicIconPx, min: musicIconPx, prio: musicDropOnlyRoute}
	n++
	want[n] = chromeCtl{id: musicItemMenu, w: musicIconPx, min: musicIconPx, prio: chromeCtlNeverDrop}
	n++
	if !nowPlayingExternal {
		want[n] = chromeCtl{id: musicItemNowPlaying, w: measure(now), min: musicNameMinPx, prio: musicDropReadout}
		n++
	}
	if !hideSearchRow {
		countW := measure(count)
		want[n] = chromeCtl{
			id: musicItemSearch, w: r.W - countW - plStripItemGapPx*2, min: musicSearchMinPx,
			prio: musicDropSearch, brk: true,
		}
		n++
		want[n] = chromeCtl{id: musicItemCount, w: countW, min: countW, prio: musicDropReadout}
		n++
	}
	plan := planChromeRow(r, want[:n], musicHeaderMaxLines)

	var p musicHeaderPlan
	for i := 0; i < plan.placed(); i++ {
		p.add(plan.slot[i].id, musicHeaderItemLabel(plan.slot[i].id, now, count), plan.slot[i].r)
	}
	p.h = plan.h
	return p
}

// musicHeaderItemLabel is a placed item's text; only the readout and count have any.
func musicHeaderItemLabel(id int, now, count string) string {
	switch id {
	case musicItemNowPlaying:
		return now
	case musicItemCount:
		return count
	}
	return ""
}

// musicMenuKind enumerates the rows of the list panel's overflow menu, shared by Music, Areas and the roster.
type musicMenuKind int

const (
	musicMenuSeparator  musicMenuKind = iota
	musicMenuVolumeView               // swap the track list for the volume sliders
	musicMenuFadeIn                   // MUSIC_EFFECT bits — see config.MusicFlag*
	musicMenuFadeOut
	musicMenuSyncPos
	musicMenuLoop // the INVERSE of NO_REPEAT (KFO spells it "Loop")
	musicMenuStop
	musicMenuRandom
	// The roster half.
	musicMenuRosterRefresh // one area-detail pull (rosterDetailCmd): UIDs, IPIDs, OOC names + Pair/Copy onto the rows
	musicMenuRosterLegacy  // the classic /getarea snapshot instead of the live PR/PU roster
	musicMenuPairStatus    // #20: show each player's current pair (⇄) on their row
	musicMenuFollow        // M3: give each row a Follow button
)

const (
	musicMenuItemH = int32(24)
	musicMenuSepH  = int32(7)
	musicMenuPadX  = int32(10)
	musicMenuMinW  = int32(200)
	// musicMenuGutterW reserves the check-mark column so every label shares a left edge.
	musicMenuGutterW = int32(18)
)

type musicMenuRow struct {
	kind  musicMenuKind
	label string
}

// musicMenuRows is the fixed row model, so opening the menu allocates nothing. Order follows AO2's context menu
// (courtroom.cpp:5822-5875). The roster block sits behind its own separator, and the area block is appended from
// areamenu.go, so adding a music row can't renumber it.
var musicMenuRows = append([]musicMenuRow{
	{musicMenuVolumeView, "Volume sliders"},
	{musicMenuSeparator, ""},
	{musicMenuFadeIn, "Fade in"},
	{musicMenuFadeOut, "Fade out previous"},
	{musicMenuSyncPos, "Synchronize position"},
	{musicMenuLoop, "Loop"},
	{musicMenuSeparator, ""},
	{musicMenuStop, "Stop current song"},
	{musicMenuRandom, "Play random song"},
	{musicMenuSeparator, ""},
	// Labels must explain themselves rather than rely on hover tooltips.
	{musicMenuRosterRefresh, "Refresh roster details"},
	{musicMenuRosterLegacy, "Legacy roster snapshot"},
	{musicMenuPairStatus, "Show each player's pair"},
	{musicMenuFollow, "Follow players"},
}, areaMenuRows[:]...)

// musicMenuSource is the list view whose ⋮ or right-click opened the shared menu.
type musicMenuSource uint8

var musicMenuInputID = uikit.ID("App.drawMusicMenu")

const (
	musicMenuFromMusic musicMenuSource = iota
	musicMenuFromAreas
	musicMenuFromRoster
)

// isRosterMenuKind reports whether k belongs to the roster block.
func isRosterMenuKind(k musicMenuKind) bool {
	return k >= musicMenuRosterRefresh && k <= musicMenuFollow
}

// musicMenuRowLive reports whether a row is offered this frame: each view's menu holds only its own block (#85). The
// volume view isn't offered in a theme's canvas, whose slider rects win.
func (a *App) musicMenuRowLive(k musicMenuKind, themed bool) bool {
	switch {
	case k == musicMenuSeparator:
		return true
	case isAreaMenuKind(k):
		return a.activeScreen().musicMenuFrom == musicMenuFromAreas && a.areaMenuRowLive(k) // areamenu.go owns the AREA block
	case isRosterMenuKind(k):
		return a.activeScreen().musicMenuFrom == musicMenuFromRoster
	case a.activeScreen().musicMenuFrom != musicMenuFromMusic:
		return false
	case k == musicMenuVolumeView:
		return !themed
	}
	return true
}

// musicMenuRowDrawn reports whether row i paints: it is live and, if a separator, live items lie on both sides of it.
// A separator has no kind of its own, so this takes a block's divider down with the block.
func (a *App) musicMenuRowDrawn(i int, themed bool) bool {
	row := musicMenuRows[i]
	if !a.musicMenuRowLive(row.kind, themed) {
		return false
	}
	if row.kind != musicMenuSeparator {
		return true
	}
	itemAbove := false
	for _, prev := range musicMenuRows[:i] {
		if prev.kind != musicMenuSeparator && a.musicMenuRowLive(prev.kind, themed) {
			itemAbove = true
			break
		}
	}
	if !itemAbove {
		return false // a divider never opens the menu
	}
	for _, next := range musicMenuRows[i+1:] {
		if next.kind == musicMenuSeparator {
			return false // the run to this divider's right is empty; the next one owns it
		}
		if a.musicMenuRowLive(next.kind, themed) {
			return true
		}
	}
	return false
}

// musicMenuRowEnabled reports whether a live row can be acted on. The playback flags ride an outgoing MC's last field,
// which AO2 appends only if the server advertised `effects` (courtroom.cpp:5806-5819), so they grey out otherwise.
func (a *App) musicMenuRowEnabled(k musicMenuKind) bool {
	if isAreaMenuKind(k) {
		return a.areaMenuRowEnabled(k) // areamenu.go owns the AREA block
	}
	switch k {
	case musicMenuFadeIn, musicMenuFadeOut, musicMenuSyncPos, musicMenuLoop:
		return a.musicEffectsSupported()
	case musicMenuRosterRefresh:
		// The pull is an OOC command, so it needs a session.
		return a.activeState().sess != nil
	}
	return true
}

// musicMenuRowChecked reports a toggle row's state. Loop is the inverse of NO_REPEAT.
func (a *App) musicMenuRowChecked(k musicMenuKind) bool {
	if isAreaMenuKind(k) {
		return a.areaMenuRowChecked(k) // areamenu.go owns the AREA block
	}
	scr := a.activeScreen()
	switch k {
	case musicMenuVolumeView:
		return scr.musicVolMode
	case musicMenuRosterLegacy:
		return scr.rosterLegacy
	case musicMenuPairStatus:
		return a.d.Prefs.Load().ShowPairStatus
	case musicMenuFollow:
		return a.d.Prefs.Load().FollowEnabled
	}
	flags := a.d.Prefs.Load().MusicFlags()
	switch k {
	case musicMenuFadeIn:
		return flags&config.MusicFlagFadeIn != 0
	case musicMenuFadeOut:
		return flags&config.MusicFlagFadeOut != 0
	case musicMenuSyncPos:
		return flags&config.MusicFlagSyncPos != 0
	case musicMenuLoop:
		return flags&config.MusicFlagNoRepeat == 0
	}
	return false
}

// musicMenuRowIsToggle reports whether acting on a row leaves the menu open. Qt closes on every click; we don't,
// because setting several playback flags in a row is what this menu is for.
func musicMenuRowIsToggle(k musicMenuKind) bool {
	if isAreaMenuKind(k) {
		return areaMenuRowIsToggle(k) // areamenu.go owns the AREA block
	}
	switch k {
	case musicMenuVolumeView, musicMenuFadeIn, musicMenuFadeOut, musicMenuSyncPos, musicMenuLoop,
		musicMenuRosterLegacy, musicMenuPairStatus, musicMenuFollow:
		return true
	}
	return false
}

// musicEffectsSupported reports whether this server can carry the MUSIC_EFFECT bitmask.
func (a *App) musicEffectsSupported() bool {
	return a.activeState().sess != nil && a.activeState().sess.Features.Has(protocol.FeatureEffects)
}

// openMusicMenu opens from's menu at `at` (the draw clamps it). The tab is stored so a popup can't survive a tab
// switch, and themed because the menu paints after the panel has returned.
func (a *App) openMusicMenu(at sdl.Point, themed bool, from musicMenuSource) {
	a.activeScreen().musicMenuAt = at
	a.activeScreen().musicMenuTab = a.activeTab
	a.activeScreen().musicMenuThemed = themed
	a.activeScreen().musicMenuFrom = from
	a.activeScreen().musicMenuOpen = true
}

// musicMenuFrame publishes the open menu before the screen and keeps an outside press from clicking through.
func (a *App) musicMenuFrame(w, h int32) {
	s := a.activeScreen()
	live := a.screen == ScreenCourtroom && !a.gifExporting && !a.replaying &&
		!a.makerOpen && a.activeTab == s.musicMenuTab
	if s.musicMenuOpen && !live {
		s.musicMenuOpen = false
	}
	if !s.musicMenuOpen {
		return
	}
	c := a.ctx
	if c.Layers.ModalOpen() {
		s.musicMenuOpen = false
		return
	}
	panel := a.musicMenuRect(w, h, s.musicMenuThemed)
	c.Layers.Push(uikit.LayerPopover, musicMenuInputID, panel)
	defer c.Layers.Pop()
	if c.Input.TakePressOutside(panel) {
		s.musicMenuOpen = false
		c.Input.TakeClick()
	}
	if c.Input.RightClicked() && !c.Input.Hovering(panel) {
		s.musicMenuOpen = false
		c.Input.TakeRightClick()
	}
}

func (a *App) musicMenuHeight(themed bool) int32 {
	h := int32(8)
	for i, row := range musicMenuRows {
		if !a.musicMenuRowDrawn(i, themed) {
			continue
		}
		if row.kind == musicMenuSeparator {
			h += musicMenuSepH
			continue
		}
		h += musicMenuItemH
	}
	return h
}

func (a *App) musicMenuRect(w, h int32, themed bool) sdl.Rect {
	c := a.ctx
	mw := musicMenuMinW
	for i, row := range musicMenuRows {
		if row.kind == musicMenuSeparator || !a.musicMenuRowDrawn(i, themed) {
			continue
		}
		if lw := c.Text.Width(row.label) + musicMenuGutterW + 2*musicMenuPadX; lw > mw {
			mw = lw
		}
	}
	mh := a.musicMenuHeight(themed)
	x := value.Clamp(a.activeScreen().musicMenuAt.X, pad, max(pad, w-mw-pad))
	y := value.Clamp(a.activeScreen().musicMenuAt.Y, pad, max(pad, h-mh-pad))
	return sdl.Rect{X: x, Y: y, W: mw, H: mh}
}

// drawMusicMenu paints the open menu and resolves its input.
func (a *App) drawMusicMenu(w, h int32) {
	if !a.activeScreen().musicMenuOpen {
		return
	}
	c := a.ctx
	if c.Layers.ModalOpen() {
		return
	}
	themed := a.activeScreen().musicMenuThemed
	panel := a.musicMenuRect(w, h, themed)
	c.Layers.Push(uikit.LayerPopover, musicMenuInputID, panel)
	defer c.Layers.Pop()
	if c.Layers.EscFor(musicMenuInputID) {
		a.activeScreen().musicMenuOpen = false
		return
	}
	c.Draw.Fill(panel, uikit.ColBackground)
	c.Draw.Border(panel, uikit.ColAccent)
	y := panel.Y + 4
	for i, row := range musicMenuRows {
		if !a.musicMenuRowDrawn(i, themed) {
			continue
		}
		if row.kind == musicMenuSeparator {
			c.Draw.Fill(sdl.Rect{X: panel.X + musicMenuPadX, Y: y + musicMenuSepH/2, W: panel.W - 2*musicMenuPadX, H: 1}, uikit.ColPanelHi)
			y += musicMenuSepH
			continue
		}
		r := sdl.Rect{X: panel.X + 2, Y: y, W: panel.W - 4, H: musicMenuItemH - 2}
		press := c.Input.Pressable(musicMenuInputID.With("row").At(i), r, uikit.PressOpts{})
		enabled := a.musicMenuRowEnabled(row.kind)
		ink := uikit.ColText
		if !enabled {
			ink = uikit.ColTextDim
		}
		if enabled && press.Hover {
			c.Draw.Fill(r, uikit.ColPanelHi)
		}
		if enabled && press.Clicked {
			a.musicMenuAct(row.kind)
			c.Input.TakeClick()
			if !musicMenuRowIsToggle(row.kind) {
				a.activeScreen().musicMenuOpen = false
				return
			}
		}
		if a.musicMenuRowChecked(row.kind) {
			c.Text.Label(r.X+musicMenuPadX-4, r.Y+3, menuBarCheckGlyph, ink)
		}
		c.Text.LabelClipped(r.X+musicMenuPadX-4+musicMenuGutterW, r.Y+3, r.W-musicMenuGutterW-2*musicMenuPadX+8, row.label, ink)
		y += musicMenuItemH
	}
	c.Input.Pressable(musicMenuInputID.With("panel"), panel, uikit.PressOpts{})
	// Click-away or a fresh right-click closes. The opening press belongs to the button that raised the menu.
	if c.Input.TakePressOutside(panel) {
		a.activeScreen().musicMenuOpen = false
		c.Input.TakeClick()
	}
	if c.Input.RightClicked() && !c.Input.Hovering(panel) {
		a.activeScreen().musicMenuOpen = false
		c.Input.TakeRightClick()
	}
}

func (a *App) musicMenuAct(k musicMenuKind) {
	if isAreaMenuKind(k) {
		a.areaMenuAct(k) // areamenu.go owns the AREA block
		return
	}
	scr := a.activeScreen()
	switch k {
	case musicMenuVolumeView:
		scr.musicVolMode = !scr.musicVolMode
		mode := scr.musicVolMode
		a.d.Prefs.Update(func(sn *config.Settings) {
			sn.MusicVolMode = mode
		})

	case musicMenuFadeIn:
		a.toggleMusicFlag(config.MusicFlagFadeIn)
	case musicMenuFadeOut:
		a.toggleMusicFlag(config.MusicFlagFadeOut)
	case musicMenuSyncPos:
		a.toggleMusicFlag(config.MusicFlagSyncPos)
	case musicMenuLoop:
		// "Loop" is the inverse of NO_REPEAT. It drives the outgoing bit only; a UI toggle must not reach local
		// playback, whose default is Loop=true.
		a.toggleMusicFlag(config.MusicFlagNoRepeat)
	case musicMenuStop:
		a.stopMusic()
	case musicMenuRandom:
		a.playRandomMusic()
	case musicMenuRosterRefresh:
		// rosterDetailCmd, not a hardcoded /getarea: that spelling is unknown on Athena, Nyathena and Whisker
		// (liveroster.go). The toast names the command so a mis-detected server can be driven by hand.
		cmd := a.rosterDetailCmd()
		a.activeScreen().pairAreaReset = true
		a.queueOOCLines([]string{cmd})
		a.warnLine = clampLine("Fetching UIDs / IPIDs for this area (" + cmd + ")…")
		a.warnAt = a.now()
	case musicMenuRosterLegacy:
		a.setRosterLegacy(!scr.rosterLegacy) // drops the index-keyed icon cache, rebuilds live
	case musicMenuPairStatus:
		next := !a.d.Prefs.Load().ShowPairStatus
		a.d.Prefs.Update(func(sn *config.Settings) { sn.ShowPairStatus = next })
		a.activeScreen().pairStatusShow = next
	case musicMenuFollow:
		next := !a.d.Prefs.Load().FollowEnabled
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				FollowEnabled =

				next

		})

		a.activeScreen().followShow = next
		if !next {
			a.activeScreen().followUID = "" // turning it off stops any active trailing
		}
	}
}

func (a *App) toggleMusicFlag(bit int) {
	flags := a.d.Prefs.Load().MusicFlags() ^ bit
	a.d.Prefs.Update(func(sn *config.Settings) {
		sn.MusicFlagsVal = flags
	})

}
