package ui

// Background picker: a "change background" modal. AO has no packet listing a server's backgrounds (BN carries only
// the current one), so the list comes from the asset host's background/ autoindex; an explicit "/bg" button asks the
// server to change it.

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/media"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	// bgListCap bounds the parsed background list (hard rule 4) against a huge autoindex.
	bgListCap = 4096
	// bgFetchTimeout caps the directory-listing download.
	bgFetchTimeout = 15 * time.Second
	// bgThumbPart is the part rendered as each thumbnail; a miss falls back to the folder name.
	bgThumbPart = "defenseempty"
	// Landscape thumbnail cells (classic 4:3 court aspect).
	bgCellW      int32 = 160
	bgCellH      int32 = 120
	bgCellGap    int32 = 10
	bgCellLabelH int32 = 14
	// bgThumbBudgetBytes caps resident thumbnail textures. Thumbnails are full-resolution backgrounds, so too many
	// thrash T1 and cells flicker black; overflow cells show the name. Byte-based, so small backgrounds all still show.
	bgThumbBudgetBytes int64 = 52 << 20
	// bgThumbEstBytes seeds the per-thumb estimate before any has resolved.
	bgThumbEstBytes int64 = 4 << 20
)

// bgFetch is one directory-listing result, tagged with its server so a fetch landing after a tab switch is ignored.
type bgFetch struct {
	key   string
	names []string
	err   error
}

// bgPicker holds the modal state; the App embeds one as a.activeScreen().bgPick.
type bgPicker struct {
	list     []string // current + remembered + favorites, then the autoindex names
	lower    []string // lowercased, parallel — search filter
	fav      []bool   // parallel to list — starred (favorite) on this server
	favOnly  bool     // grid filter: show only starred backgrounds
	server   []string // names parsed from the host's background/ autoindex
	sel      string   // the selected background (the /bg target + preview)
	listErr  string
	status   string
	busy     bool
	fetched  bool // a fresh autoindex landed this session (gates the one-shot fetch)
	search   string
	scroll   int32
	ask      []time.Time // demand pacing, parallel to list
	pages    []*render.TexturePage
	pagesGen uint64
	thumbMax int64 // largest observed thumbnail footprint (bytes), for the demand budget
	q        loweredCache
	res      chan bgFetch
	forKey   string // serverKey the current list belongs to
}

var bgPickerLayerID = uikit.ID("App.drawBgPanel/layer")

// openBgPicker shows the modal and starts (or reuses) the listing fetch.
func (a *App) openBgPicker() {
	a.openTabLayer(bgPickerLayerID, uikit.LayerFloating, uikit.CloseOpts{Escape: true})
	if a.activeScreen().bgPick.sel == "" && a.activeState().sess != nil {
		a.activeScreen().bgPick.sel = a.activeState().sess.Background // default the /bg target to what's up now
	}
	a.ensureBgList()
}

func (a *App) closeBgPicker() {
	a.closeTabLayer(bgPickerLayerID)
}

// ensureBgList rebuilds the list from local seeds at once and fetches background/ once via assets.Raw (cached).
func (a *App) ensureBgList() {
	if a.activeScreen().bgPick.forKey != a.activeState().serverKey {
		// New server: seed from last session's cached discovery, then refresh. Cloned so prefs stay unmutated.
		a.activeScreen().bgPick.server = append([]string(nil), a.d.Prefs.Load().ServerWarmInfoFor(a.activeState().serverKey).Backgrounds...)
		a.activeScreen().bgPick.fetched = false
		a.activeScreen().bgPick.listErr = ""
		a.activeScreen().bgPick.forKey = a.activeState().serverKey
	}
	a.rebuildBgList()
	if a.activeScreen().bgPick.res == nil {
		a.activeScreen().bgPick.res = make(chan bgFetch, 1)
	}
	// Fetch once per server per session, gated on fetched, not on the seeded list.
	if a.activeScreen().bgPick.fetched || a.activeScreen().bgPick.busy || a.activeState().urls.Origin() == "" {
		return
	}
	a.activeScreen().bgPick.busy = true
	a.activeScreen().bgPick.listErr = ""
	listURL := a.activeState().urls.BackgroundsRoot()
	key := a.activeState().serverKey
	ch := a.activeScreen().bgPick.res
	mgr := a.d.Media
	go func() {
		// Off the main thread, so no caller recovers a panic here: log it and show no listing.
		defer func() {
			if r := recover(); r != nil {
				writeCrashLog("background list goroutine panic: ", r)
				ch <- bgFetch{key: key, err: fmt.Errorf("background list failed: %v", r)}
			}
		}()
		ctx, cancel := context.WithTimeout(context.Background(), bgFetchTimeout)
		defer cancel()
		data, err := assets.Raw(ctx, mgr, listURL)
		if err != nil {
			ch <- bgFetch{key: key, err: err}
			return
		}
		ch <- bgFetch{key: key, names: parseAutoindexDirs(data)}
	}()
}

// pollBgList drains a finished fetch (key-guarded against tab switches), then rebuilds the merged list.
func (a *App) pollBgList() {
	select {
	case res := <-a.activeScreen().bgPick.res:
		if res.key != a.activeState().serverKey {
			return // landed after a tab switch: not this server's list
		}
		a.activeScreen().bgPick.busy = false
		a.activeScreen().bgPick.fetched = true // one fetch per server per session
		if res.err != nil {
			// Keep any cached seed; flag an error only when there is nothing to show.
			if len(a.activeScreen().bgPick.server) == 0 {
				a.activeScreen().bgPick.listErr = "no directory listing (" + res.err.Error() + ") — type/preview a known name or use the current one"
			}
		} else {
			a.activeScreen().bgPick.server = res.names
			a.d.Prefs.RememberServerBackgrounds(a.activeState().serverKey, res.names) // cache for next session
		}
		a.rebuildBgList()
	default:
	}
}

// rebuildBgList merges the menu: current background, last remembered, starred favorites, then autoindex names
// (case-insensitive dedup). fav is parallel to the list for the per-cell star.
func (a *App) rebuildBgList() {
	favList := a.d.Prefs.Load().FavBackgroundList(a.activeState().serverKey)
	favSet := make(map[string]struct{}, len(favList))
	for _, n := range favList {
		favSet[strings.ToLower(strings.TrimSpace(n))] = struct{}{}
	}
	seen := make(map[string]struct{}, len(a.activeScreen().bgPick.server)+len(favList)+2)
	names := make([]string, 0, len(a.activeScreen().bgPick.server)+len(favList)+2)
	add := func(n string) {
		n = strings.TrimSpace(n)
		if n == "" {
			return
		}
		k := strings.ToLower(n)
		if _, dup := seen[k]; dup {
			return
		}
		seen[k] = struct{}{}
		names = append(names, n)
	}
	if a.activeState().sess != nil { // nil when the Scene Maker is opened offline (Settings → Studio → Edit)
		add(a.activeState().sess.Background)
	}
	add(a.d.Prefs.Load().ServerWarmInfoFor(a.activeState().serverKey).Background)
	for _, n := range favList {
		add(n)
	}
	for _, n := range a.activeScreen().bgPick.server {
		add(n)
	}
	a.activeScreen().bgPick.list = names
	a.activeScreen().bgPick.lower = make([]string, len(names))
	a.activeScreen().bgPick.fav = make([]bool, len(names))
	for i, n := range names {
		a.activeScreen().bgPick.lower[i] = strings.ToLower(n)
		_, a.activeScreen().bgPick.fav[i] = favSet[a.activeScreen().bgPick.lower[i]]
	}
	a.activeScreen().bgPick.ask = nil
	// Starring reorders at the same length and cachedPage keys by index without re-checking the URL, so drop the
	// idx-to-page cache or a reorder shows the previous name's thumbnail.
	a.activeScreen().bgPick.pages = nil
}

// requestBackground applies a pick: a live session asks the server via /bg; without one it applies locally.
func (a *App) requestBackground(name string) {
	if name == "" {
		return
	}
	if a.activeState().sess == nil {
		if a.activeState().room != nil {
			a.activeState().room.HandleEvent(courtroom.Event{Kind: courtroom.EventBackground, Text: name})
		}
		a.activeScreen().bgPick.status = "Background set locally: " + name
		return
	}
	a.activeState().sess.SendOOC(a.oocNameOrDefault(), "/bg "+name)
	a.activeScreen().bgPick.status = "Requested /bg " + name + " — the server applies it if your area is unlocked (or you're a mod)."
}

func (a *App) drawBgPanel(w, h int32) {
	c := a.ctx
	if _, closed := a.takeTabLayerClosed(bgPickerLayerID); closed {
		a.closeBgPicker()
		return
	}
	if !a.tabLayerOpen(bgPickerLayerID) {
		return
	}
	a.pollBgList()
	// Kept clear of the app-chrome band (chrometop.go), which paints after the screens.
	top := a.topChromeH()
	panel := sdl.Rect{X: pad * 3, Y: top + pad*3, W: w - pad*6, H: h - top - pad*6}
	if !a.beginTabLayer(bgPickerLayerID, panel) {
		return
	}
	defer c.Layers.End()
	c.Draw.Fill(panel, uikit.ColPanel)
	c.Draw.Border(panel, uikit.ColAccent)
	c.Text.Heading(panel.X+pad, panel.Y+8, "Backgrounds — preview & change", uikit.ColText)
	if c.Widgets.Button(uikit.ID("App.drawBgPanel/Close"), sdl.Rect{X: panel.X + panel.W - 90 - pad, Y: panel.Y + 8, W: 90, H: btnH}, "Close") {
		a.closeBgPicker()
		return
	}

	y := panel.Y + 44
	cur := a.activeState().sess.Background
	if cur == "" {
		cur = "(none)"
	}
	c.Text.LabelClipped(panel.X+pad, y+4, 300, "Current: "+cur, uikit.ColAccent)
	if a.activeScreen().bgPick.sel != "" {
		label := "Change to '" + clampLine(a.activeScreen().bgPick.sel) + "' (/bg)"
		bw := c.Text.Width(label) + 24
		if c.Widgets.Button(uikit.ID("App.drawBgPanel").With(label), sdl.Rect{X: panel.X + panel.W - pad - bw, Y: y, W: bw, H: btnH}, label) {
			a.requestBackground(a.activeScreen().bgPick.sel)
		}
	}
	y += 32

	a.activeScreen().bgPick.search, _ = c.Fields.TextField(uikit.ID("bgsearch"), sdl.Rect{X: panel.X + pad, Y: y, W: 230, H: fieldH}, a.activeScreen().bgPick.search, "Search...")
	// Favorites-only filter: stars are per server, so this works even on a host with no listing.
	a.activeScreen().bgPick.favOnly = c.Widgets.Checkbox(uikit.ID("App.drawBgPanel/Favorites only"), panel.X+pad+244, y+(fieldH-16)/2, "Favorites only", a.activeScreen().bgPick.favOnly)
	statusX := panel.X + pad + 380
	switch {
	case a.activeScreen().bgPick.busy:
		c.Text.Label(statusX, y+4, "Fetching background list...", uikit.ColTextDim)
	case a.activeScreen().bgPick.status != "":
		c.Text.LabelClipped(statusX, y+4, panel.X+panel.W-statusX-pad, a.activeScreen().bgPick.status, uikit.ColAccent)
	case a.activeScreen().bgPick.listErr != "":
		c.Text.LabelClipped(statusX, y+4, panel.X+panel.W-statusX-pad, a.activeScreen().bgPick.listErr, uikit.ColTextDim)
	default:
		c.Text.Label(statusX, y+4, fmt.Sprintf("%d backgrounds — hover to preview, click to select", len(a.activeScreen().bgPick.list)), uikit.ColTextDim)
	}
	y += 36

	// Grid of landscape thumbnails.
	gridTop := y
	gridW := panel.W - 2*pad - uikit.ScrollBarW - scrollBarGap
	cols := gridW / (bgCellW + bgCellGap)
	if cols < 1 {
		cols = 1
	}
	query := a.activeScreen().bgPick.q.get(a.activeScreen().bgPick.search)
	// No search and no favorites filter: every entry matches, so skip the full-list scan.
	matches := int32(len(a.activeScreen().bgPick.list))
	if query != "" || a.activeScreen().bgPick.favOnly {
		matches = 0
		for i := range a.activeScreen().bgPick.list {
			if query != "" && !strings.Contains(a.activeScreen().bgPick.lower[i], query) {
				continue
			}
			if a.activeScreen().bgPick.favOnly && !a.activeScreen().bgPick.fav[i] {
				continue
			}
			matches++
		}
	}
	cellStride := bgCellH + bgCellGap + bgCellLabelH
	contentH := (matches + cols - 1) / cols * cellStride
	visibleH := panel.Y + panel.H - gridTop - pad

	a.activeScreen().bgPick.scroll -= c.Input.WheelIn(sdl.Rect{X: panel.X, Y: gridTop, W: panel.W, H: visibleH}) * uikit.ScrollStepPx
	track := sdl.Rect{X: panel.X + panel.W - pad - uikit.ScrollBarW, Y: gridTop, W: uikit.ScrollBarW, H: visibleH}
	a.activeScreen().bgPick.scroll = c.Widgets.VScrollbar(uikit.ID("bgscroll"), track, a.activeScreen().bgPick.scroll, contentH, visibleH)

	// Clip the grid so a partially scrolled row stays inside the panel.
	// Texture budget for this frame's visible thumbnails; once spent, cells show their name. See bgThumbBudgetBytes.
	thumbBudget := bgThumbBudgetBytes
	clipPrev := c.Draw.PushClip(sdl.Rect{X: panel.X, Y: gridTop, W: panel.W, H: visibleH})
	col, row := int32(0), int32(0)
	for i := range a.activeScreen().bgPick.list {
		if query != "" && !strings.Contains(a.activeScreen().bgPick.lower[i], query) {
			continue
		}
		if a.activeScreen().bgPick.favOnly && !a.activeScreen().bgPick.fav[i] {
			continue
		}
		x := panel.X + pad + col*(bgCellW+bgCellGap)
		yy := gridTop + row*cellStride - a.activeScreen().bgPick.scroll
		if yy > gridTop-bgCellH && yy < panel.Y+panel.H {
			a.drawBgCell(uikit.ID("App.drawBgPanel/drawBgCell").At(i), i, sdl.Rect{X: x, Y: yy, W: bgCellW, H: bgCellH}, &thumbBudget)
		}
		col++
		if col >= cols {
			col = 0
			row++
		}
	}
	c.Draw.PopClip(clipPrev)

	if a.previewBase != "" {
		a.drawSpritePreview(w, h, "") // background preview: no emote-name caption
		a.dismissPreviewOnPress()     // pin-aware, and disarms the trigger's dwell id
	}
}

func (a *App) drawBgCell(id uikit.WidgetID, idx int, cell sdl.Rect, budget *int64) {
	c := a.ctx
	name := a.activeScreen().bgPick.list[idx]
	c.Draw.Fill(cell, uikit.ColBackground)
	base := a.activeState().urls.Background(name, bgThumbPart)
	if page, ok := a.cachedPage(&a.activeScreen().bgPick.pages, &a.activeScreen().bgPick.pagesGen, len(a.activeScreen().bgPick.list), idx, base); ok && len(page.Frames) > 0 {
		// Resident: always draw it and bill its footprint.
		c.Draw.Texture(page.Frames[0], cell)
		b := int64(page.W) * int64(page.H) * 4
		*budget -= b
		if b > a.activeScreen().bgPick.thumbMax {
			a.activeScreen().bgPick.thumbMax = b // learn the real per-thumb size for the estimate
		}
	} else if est := max(a.activeScreen().bgPick.thumbMax, bgThumbEstBytes); *budget >= est {
		// Not resident and budget remains: demand it, billing the estimate to avoid over-committing.
		*budget -= est
		a.demandAsset(&a.activeScreen().bgPick.ask, len(a.activeScreen().bgPick.list), idx, base, assets.AssetTypeBackground) // AssetType: Background (picker thumb)
		c.Text.LabelClipped(cell.X+4, cell.Y+cell.H/2-8, cell.W-8, name, uikit.ColTextDim)
	} else {
		// Budget spent: show the name (scrolling brings it into budget) without demanding a texture.
		c.Text.LabelClipped(cell.X+4, cell.Y+cell.H/2-8, cell.W-8, name, uikit.ColTextDim)
	}
	c.Draw.Border(cell, uikit.ColPanelHi)

	// The selected cell gets the accent ring; the live background gets a "current" tag.
	if strings.EqualFold(name, a.activeScreen().bgPick.sel) {
		c.Draw.Border(sdl.Rect{X: cell.X - 2, Y: cell.Y - 2, W: cell.W + 4, H: cell.H + 4}, uikit.ColAccent)
	}
	if strings.EqualFold(name, a.activeState().sess.Background) {
		tag := sdl.Rect{X: cell.X + 1, Y: cell.Y + 1, W: c.Text.Width("current") + 8, H: 16}
		c.Draw.Fill(tag, sdl.Color{R: 0, G: 0, B: 0, A: 190})
		c.Text.Label(tag.X+4, tag.Y+1, "current", uikit.ColAccent)
	}
	c.Text.LabelClipped(cell.X, cell.Y+cell.H+1, cell.W, name, uikit.ColTextDim)

	// Favorite star: pins this background on this server (persisted); starred ones float to the top.
	starred := idx < len(a.activeScreen().bgPick.fav) && a.activeScreen().bgPick.fav[idx]
	star := sdl.Rect{X: cell.X + cell.W - 22, Y: cell.Y + 2, W: 20, H: 18}
	c.Draw.Fill(star, sdl.Color{R: 0, G: 0, B: 0, A: 150}) // backing: the star must read over busy thumbnails
	starCol := uikit.ColTextDim
	if starred {
		starCol = uikit.ColStar
	}
	c.Text.IconLabel(star, "★", starCol)
	c.Tips.Tooltip(star, "Favorite this background (saved per server)")
	if c.Input.Pressable(id.With("star"), star, uikit.PressOpts{}).Clicked {
		if starred {
			a.d.Prefs.RemoveFavBackground(a.activeState().serverKey, name)
		} else {
			a.d.Prefs.AddFavBackground(a.activeState().serverKey, name)
		}
		a.rebuildBgList()
		return // the star claimed the click; don't also select this background
	}

	// Hover shows the large preview at high priority; click selects the /bg target.
	if c.Tips.HoverPreview(uikit.ID("bg:").With(name), cell) {
		a.showHoverSource(spriteSource{base: base, kind: assets.AssetTypeBackground}, "")
	}
	if c.Input.Pressable(id.With("cell"), cell, uikit.PressOpts{}).Clicked {
		a.activeScreen().bgPick.sel = name
		a.activeScreen().bgPick.status = ""
		a.setSource(spriteSource{base: base, kind: assets.AssetTypeBackground}, "")
	}
}

// parseAutoindexDirs is the picker's discovery list: sorted, de-duplicated folder names from a listing.
func parseAutoindexDirs(data []byte) []string {
	entries, _ := media.ParseListing(data, bgListCap)
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.Dir {
			names = append(names, e.Name)
		}
	}
	sort.SliceStable(names, func(i, j int) bool {
		return strings.ToLower(names[i]) < strings.ToLower(names[j])
	})
	return names
}
