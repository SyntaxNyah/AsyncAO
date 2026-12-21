package ui

import (
	"strconv"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/helper/value"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// musicFilterKey memoizes the music filter so a list of thousands isn't re-lowered every frame. Keyed by the query plus
// a cheap list identity (len, first and last track), which changes when the server resends SM.
type musicFilterKey struct {
	q           string
	n           int
	first, last string
}

// refreshMusicFilter recomputes the matching track indices when the query or list identity changes. It matches the raw
// entry: MusicDisplayName only slices, so the display is a substring, and a directory ("songs/") stays findable.
func (a *App) refreshMusicFilter(query string) {
	scr := a.activeScreen()
	n := len(a.activeState().sess.Music)
	key := musicFilterKey{q: query, n: n}
	if n > 0 {
		key.first, key.last = a.activeState().sess.Music[0], a.activeState().sess.Music[n-1]
	}
	if key == scr.musicFilterMemo {
		return
	}
	scr.musicFilterMemo = key
	scr.musicFiltered = scr.musicFiltered[:0]
	for i, track := range a.activeState().sess.Music {
		if strings.Contains(strings.ToLower(track), query) {
			scr.musicFiltered = append(scr.musicFiltered, i)
		}
	}
}

// musicRow is one row of the Music tab: a category header (a "==Category==" entry with no audio extension, see
// courtroom.HasAudioExt) or a track, by original index into a.activeState().sess.Music.
type musicRow struct {
	ti     int
	header bool
}

// musicGroupKey memoizes the grouped row layout like musicFilterKey, plus musicCollapseGen so a fold invalidates it
// without re-keying on the whole map.
type musicGroupKey struct {
	q           string
	n           int
	first, last string
	collapseGen uint64
}

// refreshMusicGroups rebuilds the Music tab's visible rows when its key changes. A search bypasses collapse state:
// matches always show, with their header for context, and manual state resumes when the query clears.
func (a *App) refreshMusicGroups(query string) {
	scr := a.activeScreen()
	n := len(a.activeState().sess.Music)
	key := musicGroupKey{q: query, n: n, collapseGen: scr.musicCollapseGen}
	if n > 0 {
		key.first, key.last = a.activeState().sess.Music[0], a.activeState().sess.Music[n-1]
	}
	if key == scr.musicGroupMemo && scr.musicRows != nil {
		return
	}
	scr.musicGroupMemo = key
	scr.musicRows = scr.musicRows[:0]

	if query == "" {
		collapsed := false
		for i, entry := range a.activeState().sess.Music {
			if !courtroom.HasAudioExt(entry) {
				collapsed = scr.musicCollapsed[i]
				scr.musicRows = append(scr.musicRows, musicRow{ti: i, header: true})
				continue
			}
			if collapsed {
				continue
			}
			scr.musicRows = append(scr.musicRows, musicRow{ti: i})
		}
		return
	}

	pendingHeader, headerShown := -1, false
	for i, entry := range a.activeState().sess.Music {
		if !courtroom.HasAudioExt(entry) {
			pendingHeader = i
			headerShown = strings.Contains(strings.ToLower(entry), query)
			if headerShown {
				scr.musicRows = append(scr.musicRows, musicRow{ti: i, header: true})
			}
			continue
		}
		if !strings.Contains(strings.ToLower(entry), query) {
			continue
		}
		if pendingHeader >= 0 && !headerShown {
			scr.musicRows = append(scr.musicRows, musicRow{ti: pendingHeader, header: true})
			headerShown = true
		}
		scr.musicRows = append(scr.musicRows, musicRow{ti: i})
	}
}

// setAllMusicCollapsed sets every header's fold state and bumps musicCollapseGen once, not once per category.
func (a *App) setAllMusicCollapsed(collapsed bool) {
	scr := a.activeScreen()
	if !collapsed {
		if len(scr.musicCollapsed) == 0 {
			return // already all-expanded (the default, empty-map state) — no-op
		}
		scr.musicCollapsed = nil
		scr.musicCollapseGen++
		return
	}
	if scr.musicCollapsed == nil {
		scr.musicCollapsed = make(map[int]bool)
	}
	for i, entry := range a.activeState().sess.Music {
		if !courtroom.HasAudioExt(entry) {
			scr.musicCollapsed[i] = true
		}
	}
	scr.musicCollapseGen++
}

// areaFilterKey memoizes the areas filter like musicFilterKey. Not keyed on AreaInfo: it changes on every area packet
// and the name filter doesn't depend on it.
type areaFilterKey struct {
	q           string
	n           int
	first, last string
}

// refreshAreaFilter returns matching original indices into a.activeState().sess.Areas, which parallels a.activeState().sess.AreaInfo; memoized like
// refreshMusicFilter.
// slot names the query source (areaQuerySlotOwn/Themed), not the drawer: panels reading one box share an entry, and two
// boxes can't evict each other.
func (a *App) refreshAreaFilter(query string, slot int) []int {
	scr := a.activeScreen()
	n := len(a.activeState().sess.Areas)
	key := areaFilterKey{q: query, n: n}
	if n > 0 {
		key.first, key.last = a.activeState().sess.Areas[0], a.activeState().sess.Areas[n-1]
	}
	if key == scr.areaFilterMemo[slot] {
		return scr.areaFiltered[slot]
	}
	scr.areaFilterMemo[slot] = key
	out := scr.areaFiltered[slot][:0]
	for i, area := range a.activeState().sess.Areas {
		if strings.Contains(strings.ToLower(area), query) {
			out = append(out, i)
		}
	}
	scr.areaFiltered[slot] = out
	return out
}

// drawMusicVolume is the Music tab's volume view, in place of the track list: Master, the three channels and blip rate.
func (a *App) drawMusicVolume(r sdl.Rect) {
	c := a.ctx
	c.Text.LabelClipped(r.X, r.Y, r.W, "Volume — the IC box stays live below, so adjust and keep chatting.", uikit.ColTextDim)
	y := r.Y + 30
	// Drive the effective (per-server when connected) volumes, like the strip and Settings; a per-server profile
	// overrides the global prefs, so sliders on those would do nothing.
	master, music, sfx, blip := a.effectiveVolumes()
	row := func(id, label string, val int) int {
		c.Text.Label(r.X, y+6, label, uikit.ColText)
		track := sdl.Rect{X: r.X + 80, Y: y + 7, W: r.W - 80 - 56, H: 16}
		nv := int(c.Widgets.Slider(uikit.ID("musicvol:").With(id), track, int32(val), 100))
		c.Text.Label(r.X+r.W-48, y+6, strconv.Itoa(nv)+"%", uikit.ColTextDim)
		y += 40
		return nv
	}
	if nv := row("master", "Master", master); nv != master {
		a.setEffectiveVolumes(nv, music, sfx, blip)
	}
	if nv := row("music", "Music", music); nv != music {
		a.setEffectiveVolumes(master, nv, sfx, blip)
	}
	if nv := row("sfx", "SFX", sfx); nv != sfx {
		a.setEffectiveVolumes(master, music, nv, blip)
	}
	if nv := row("blip", "Blip", blip); nv != blip {
		a.setEffectiveVolumes(master, music, sfx, nv)
	}
	// Blip rate, the same control as the volume strip's "Rate" column and Settings → Blips; left is faster.
	rate, onSpaces := a.d.Prefs.Load().BlipTyping()
	c.Text.Label(r.X, y+6, "Blip rate", uikit.ColText)
	rtrack := sdl.Rect{X: r.X + 80, Y: y + 7, W: r.W - 80 - 56, H: 16}
	nr := value.Clamp(c.Widgets.Slider(uikit.ID("musicvol:rate"), rtrack, int32(rate), int32(config.MaxBlipRate)), int32(config.MinBlipRate), int32(config.MaxBlipRate))
	c.Tips.Tooltip(rtrack, "Blip cadence: 1 blip every N letters (left = faster)")
	c.Text.Label(r.X+r.W-48, y+6, "1/"+strconv.Itoa(int(nr)), uikit.ColTextDim)
	if int(nr) != rate {
		a.d.Prefs.SetBlipTyping(int(nr), onSpaces)
		a.applyTimingTo(a.activeState().room)
	}
}

// themed means this panel draws inside a theme's canvas, whose music_slider / sfx_slider / blip_slider rects win over
// the Volume toggle.
func (a *App) drawMusicList(id uikit.WidgetID, r sdl.Rect, themed, searchExternal, nowPlayingExternal bool) {
	c := a.ctx
	mx, my := c.Input.Mouse()
	scr := a.activeScreen()
	if a.musicPct < config.MinLogScalePercent { // uninit / stale → match the log
		a.musicPct = a.logPct
	}
	// After the zoom is settled and before the volume-mode return, so the sliders are dressed too.
	defer c.Fonts.PopPanel(c.Fonts.PushPanel(a.elemChromeFont(uikit.ElemMusicList, a.musicPct)))
	// Here as well as in the classic log panel, so it works on the themed courtroom; in classic the panel already took
	// the wheel, so no double step.
	a.zoomWheel(r, &a.musicPct, config.MinLogScalePercent, config.MaxLogScalePercent)
	// volMode is forced false, not just its control hidden: musicVolMode persists, so a user who left it on and applied
	// a theme would open to a volume view with no way out.
	volMode := scr.musicVolMode && !themed
	// nowPlayingExternal means the theme's music_display plate already painted the name (courtroom.cpp:171), so only
	// the readout is dropped, not the row.
	now := ""
	if a.activeState().room != nil {
		now = a.activeState().room.Scene.MusicTrack
	}
	nowLabel := musicNothingPlaying
	if now != "" {
		// The short name, matching the list rows and the IC "has played a song" line (AO2 list_music).
		nowLabel = a.activeScreen().musicNowLabel.text(now)
	}
	// The search row is dropped whole when the theme declared music_search or the volume view replaced the track list.
	hideSearchRow := searchExternal || volMode
	total := len(a.activeState().sess.Music)
	// The plan needs the count's width before the field draws, but the field returns this frame's text, so measure with
	// last frame's outcome and evaluate the live query after the draw. Otherwise results trail typing by a frame.
	prevShown := total
	if strings.TrimSpace(scr.musicSearch) != "" {
		prevShown = len(scr.musicFiltered)
	}
	plan := planMusicHeader(r, nowLabel, scr.musicCount.text(prevShown, total), hideSearchRow, nowPlayingExternal, c.Text.Width)

	if br, ok := plan.rect(musicItemStop); ok {
		if a.musicIconButton(br, iconStop, "Stop the current song (also the M hotkey)") {
			a.stopMusic()
		}
	}
	if br, ok := plan.rect(musicItemRandom); ok {
		if a.musicIconButton(br, iconDice, "Play a random song from the current playlist") {
			a.playRandomMusic()
		}
	}
	if br, ok := plan.rect(musicItemExpand); ok {
		if a.musicIconButton(br, iconExpandAll, "Expand all categories") {
			a.setAllMusicCollapsed(false)
		}
	}
	if br, ok := plan.rect(musicItemCollapse); ok {
		if a.musicIconButton(br, iconCollapseAll, "Collapse all categories") {
			a.setAllMusicCollapsed(true)
		}
	}
	if br, ok := plan.rect(musicItemMenu); ok {
		if a.musicIconButton(br, iconKebab, "More: playback options, volume sliders (right-click the list opens this too)") {
			a.openMusicMenu(sdl.Point{X: br.X, Y: br.Y + br.H}, themed, musicMenuFromMusic)
		}
	}
	// "music_name" is AO2's id for this line (courtroom.cpp:1201). elemLabelFont keeps the chrome face when the theme
	// says nothing; real themes set music_name_bold = 1.
	if br, ok := plan.rect(musicItemNowPlaying); ok {
		nameFont := a.elemLabelFont(uikit.ElemMusicName, uikit.DefaultScalePct, nowLabel)
		// "music_name_color"; themed is the canvas flag here.
		nameInk := uikit.ColTextDim
		if now != "" {
			nameInk = a.elemInkOr(uikit.ElemMusicName, themed, uikit.ColAccent)
		}
		ty := br.Y + (br.H-a.ctx.Fonts.FaceHeight(nameFont))/2
		c.Text.LabelClippedFont(nameFont, br.X, ty, br.W, nowLabel, nameInk, a.elemBold(uikit.ElemMusicName))
	}
	// searchExternal means the theme drew the field in its own rect, outside music_list (courtroom.cpp:219-222); the
	// plan then skips this row.
	if br, ok := plan.rect(musicItemSearch); ok {
		scr.musicSearch, _ = c.Fields.TextField(uikit.ID("musicsearch"), sdl.Rect{X: br.X, Y: br.Y, W: br.W, H: fieldH}, scr.musicSearch, "Search music…  (Ctrl+wheel resizes)")
	}
	// After the field, so the filter, count and rows all use the text typed this frame.
	query := strings.ToLower(strings.TrimSpace(scr.musicSearch))
	shown := total
	if query != "" {
		a.refreshMusicFilter(query)
		shown = len(scr.musicFiltered)
	}
	if br, ok := plan.rect(musicItemCount); ok {
		c.Text.Label(br.X, br.Y+plStripLabelOffY, scr.musicCount.text(shown, total), uikit.ColTextDim)
	}
	r.Y += plan.h
	r.H -= plan.h
	if volMode { // pure volume menu in place of the track list
		a.drawMusicVolume(r)
		return
	}

	if !c.Input.Ctrl() { // ctrl+wheel resizes text (musicPct), never scrolls
		scr.musicScroll -= c.Input.WheelIn(r) * uikit.ScrollStepPx
	}
	// The theme's "music_list" size and family, folded with the music zoom.
	font := a.elemFont(uikit.ElemMusicList, a.musicPct)
	musicBold := a.elemBold(uikit.ElemMusicList) // music_list_bold → the row's real bold cut
	// "music_list_color" is the track rows' ink. Category headers keep ColAccent: the [-]/[+] marker is AsyncAO's, not
	// one of AO2's tree items.
	trackInk := a.elemInkOr(uikit.ElemMusicList, themed, uikit.ColText)
	lineH := int32(font.Height()) + 10
	a.refreshMusicGroups(query) // grouped + (search: auto-expanded) row layout — cached, see screens.go
	rows := scr.musicRows
	contentH := int32(len(rows)) * lineH
	bar := sdl.Rect{X: r.X + r.W - uikit.ScrollBarW, Y: r.Y, W: uikit.ScrollBarW, H: r.H}
	scr.musicScroll = c.Widgets.VScrollbar(uikit.ID("musicscroll"), bar, scr.musicScroll, contentH, r.H)
	clipPrev := c.Draw.PushClip(r) // partial top/bottom row stays inside the panel
	defer c.Draw.PopClip(clipPrev)
	y := r.Y - scr.musicScroll
	for _, mr := range rows {
		if y > r.Y+r.H {
			break
		}
		if y >= r.Y-lineH && mr.ti >= 0 && mr.ti < len(a.activeState().sess.Music) {
			entry := a.activeState().sess.Music[mr.ti]
			row := sdl.Rect{X: r.X, Y: y, W: r.W - uikit.ScrollBarW - scrollBarGap, H: lineH - 4}
			hover := c.Input.Hovering(row)
			if mr.header {
				c.Draw.Fill(row, uikit.ColPanelHi) // section header, like drawJukeGroupHeader (music_history.go)
				// ASCII fold marker: Fonts.Log's primary face isn't guaranteed to cover Geometric Shapes.
				glyph := "[-] " // expanded
				if scr.musicCollapsed[mr.ti] {
					glyph = "[+] " // collapsed
				}
				header := glyph + musicCategoryLabel(entry)
				c.Text.LabelClippedFont(font, r.X+4, y+4, row.W-8, header, uikit.ColAccent, musicBold)
				if c.Input.Pressable(id.With("row"), row, uikit.PressOpts{}).Clicked { // toggle just this category, not a track request
					if scr.musicCollapsed == nil {
						scr.musicCollapsed = make(map[int]bool)
					}
					if scr.musicCollapsed[mr.ti] {
						delete(scr.musicCollapsed, mr.ti)
					} else {
						scr.musicCollapsed[mr.ti] = true
					}
					scr.musicCollapseGen++
				}
			} else {
				if hover {
					c.Draw.Fill(row, uikit.ColPanelHi)
				}
				// AO2's display name (courtroom.MusicDisplayName mirrors Courtroom::list_music). The click sends the
				// raw entry: the MC packet and URL are built from it.
				display := courtroom.MusicDisplayName(entry)
				c.Text.LabelClippedFont(font, r.X+20, y+4, row.W-24, display, trackInk, musicBold) // indented under its category, tree-style
				if hover {
					c.Tips.Tooltip(row, entry) // the RAW entry on hover — the full path is still one hover away
				}
				if c.Input.Pressable(id.With("row"), row, uikit.PressOpts{}).Clicked { // press+release in-row: a scrollbar-drag release must not play a track
					a.requestMusicTrack(entry) // wire name byte-exact, plus AO2's showname/flags tail
				}
			}
		}
		y += lineH
	}
	if len(rows) == 0 {
		hint := "Server sent no music list."
		if query != "" {
			hint = "No tracks match your search."
		}
		c.Text.Label(r.X+4, r.Y+6, hint, uikit.ColTextDim)
	}
	// Right-click opens the same menu as the ⋮ button; AO2's entry point is on_music_list_context_menu_requested
	// (courtroom.cpp:5821).
	if c.Input.RightClicked() && c.Input.Hovering(r) {
		a.openMusicMenu(sdl.Point{X: mx, Y: my}, themed, musicMenuFromMusic)
		c.Input.TakeRightClick()
	}
}

// musicCategoryLabel strips a category header's decorative "==" wrapper for display, if the server used it.
func musicCategoryLabel(name string) string {
	trimmed := strings.TrimSpace(name)
	if strings.HasPrefix(trimmed, "==") && strings.HasSuffix(trimmed, "==") && len(trimmed) > 4 {
		return strings.TrimSpace(trimmed[2 : len(trimmed)-2])
	}
	return name
}
