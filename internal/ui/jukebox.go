package ui

// Jukebox: named playlists of music links that /play through OOC, shared across servers (config.Jukebox).
// Render-thread only; the store does the disk I/O off-thread.

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// jukeFilterKey memoizes the song search so a playlist of thousands isn't re-filtered every frame.
type jukeFilterKey struct {
	q   string
	rev int64
	pl  int
}

// pollJukebox lands the off-thread library load once, then drains export/import results onto the toast.
func (a *App) pollJukebox() {
	if a.juke == nil {
		if j, err, ok := a.jukeRes.Take(); ok && err == nil {
			a.juke = j
		}
	}
	if line, err, ok := a.jukeIORes.Take(); ok && err == nil {
		a.toast.Show(clampLine(line), time.Now())
	}
}

// jukeboxExportFileName sits beside the executable, where a friend drops it to click Import.
const jukeboxExportFileName = "jukebox-playlists.json"

func jukeboxExportPath() (string, error) {
	dir, err := exeDataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, jukeboxExportFileName), nil
}

// exportJukeboxAsync writes the library off-thread (hard rule 2); the Jukebox is safe to read concurrently.
func (a *App) exportJukeboxAsync() {
	juke := a.juke
	if juke == nil {
		return
	}
	a.jukeIORes.Start("jukebox export", func(context.Context) (string, error) {
		path, err := jukeboxExportPath()
		if err == nil {
			var data []byte
			if data, err = juke.ExportJSON(); err == nil {
				err = os.WriteFile(path, data, 0o644)
			}
		}
		line := "Playlists exported to " + path + " — share that file; others Import it to merge."
		if err != nil {
			line = "Jukebox export failed: " + err.Error()
		}
		return line, nil
	})
}

// importJukeboxAsync merges a shared export into the library: additive, dedup by URL, your key binds win.
func (a *App) importJukeboxAsync() {
	juke := a.juke
	if juke == nil {
		return
	}
	a.jukeIORes.Start("jukebox import", func(context.Context) (string, error) {
		var line string
		path, err := jukeboxExportPath()
		if err == nil {
			var data []byte
			if data, err = os.ReadFile(path); err == nil {
				var n int
				if n, err = juke.MergeJSON(data); err == nil {
					line = fmt.Sprintf("Merged %d new link(s) from %s", n, path)
				}
			}
		}
		if err != nil {
			line = "Jukebox import failed (put " + jukeboxExportFileName + " beside the exe): " + err.Error()
		}
		return line, nil
	})
}

// CloseJukebox stops the debounce timer and writes any pending change; a no-op until the library has loaded.
func (a *App) CloseJukebox() {
	if a.juke != nil {
		_ = a.juke.Close()
	}
}

// refreshJukeCache re-snapshots on a revision change so the draw reads a local copy instead of deep-copying under lock.
func (a *App) refreshJukeCache() {
	if a.juke == nil {
		return
	}
	if rev := a.juke.Rev(); rev != a.jukeCacheRev || a.jukeCache == nil {
		a.jukeCache = a.juke.Playlists()
		a.jukeCacheRev = rev
	}
}

// jukePlay streams a link to everyone; the server enforces DJ/CM.
func (a *App) jukePlay(url string) {
	if a.activeState().sess == nil {
		a.toast.Show(clampLine("Connect to a server to play music (/play needs DJ/CM rights)."), time.Now())
		return
	}
	a.queueOOCLines([]string{"/play " + url})
	a.toast.Show(clampLine("Playing — /play "+url), time.Now())
}

// jukeShare posts the raw link to OOC as a plain line, through the same paced pipeline as jukePlay.
func (a *App) jukeShare(url string) {
	if a.activeState().sess == nil {
		a.toast.Show(clampLine("Connect to a server first."), time.Now())
		return
	}
	a.queueOOCLines([]string{url})
	a.toast.Show(clampLine("Shared in OOC: "+url), time.Now())
}

// jukePasteMerge merges an export from the clipboard; MergeJSON is in-memory and the flush async, so render-thread
// safe.
func (a *App) jukePasteMerge() {
	if a.juke == nil {
		return
	}
	txt, err := sdl.GetClipboardText()
	if err != nil || strings.TrimSpace(txt) == "" {
		a.toast.Show(clampLine("Clipboard is empty — copy a jukebox export (JSON) first."), time.Now())
		return
	}
	n, err := a.juke.MergeJSON([]byte(txt))
	if err != nil {
		a.toast.Show(clampLine("Clipboard isn't a valid jukebox export."), time.Now())
		return
	}
	a.toast.Show(clampLine(fmt.Sprintf("Merged %d new link(s) from the clipboard.", n)), time.Now())
}

// jukeboxCloseW is the Close button's width in the window's title row.
const jukeboxCloseW = 90

var jukeboxLayerID = uikit.ID("App.drawJukeboxPanel/layer")

// drawJukeboxPanel is the Jukebox window: a title row with Close, then the library.
func (a *App) drawJukeboxPanel(w, h int32) {
	c := a.ctx
	// Clear of the app-chrome band: the menu bar and tab strip paint after the screens and would cover the panel's top.
	chromeH := a.topChromeH()
	panel := sdl.Rect{X: pad * 3, Y: chromeH + pad*3, W: w - pad*6, H: h - chromeH - pad*6}
	if _, closed := c.Layers.TakeClosed(jukeboxLayerID); closed {
		a.closeJukebox()
		return
	}
	if !c.Layers.Begin(jukeboxLayerID, panel) {
		return
	}
	defer c.Layers.End()
	c.Draw.Fill(panel, uikit.ColPanel)
	c.Draw.Border(panel, uikit.ColAccent)
	c.Text.Heading(panel.X+pad, panel.Y+8, "Jukebox", uikit.ColText)
	if c.Widgets.Button(uikit.ID("App.drawJukeboxPanel/Close"), sdl.Rect{X: panel.X + panel.W - jukeboxCloseW - pad, Y: panel.Y + 8, W: jukeboxCloseW, H: btnH}, "Close") {
		a.closeJukebox()
		return
	}
	a.drawJukeboxBody(panel, w, h)
}

// openJukebox shows the Jukebox window.
func (a *App) openJukebox() {
	a.ctx.Layers.Open(jukeboxLayerID, uikit.LayerFloating, uikit.CloseOpts{Escape: true})
}

// closeJukebox hides the window and cancels a key capture it armed.
func (a *App) closeJukebox() {
	a.ctx.Layers.Close(jukeboxLayerID)
	a.jukeBindFor = ""
}

func (a *App) drawJukeboxBody(panel sdl.Rect, w, h int32) {
	c := a.ctx
	if a.juke == nil {
		c.Text.Label(panel.X+pad, panel.Y+50, "Loading jukebox…", uikit.ColTextDim)
		return
	}
	a.refreshJukeCache()
	a.refreshJukeFavs() // keep the ★ Favorites count label + list current (memoized, 0-alloc when unchanged)
	left := panel.X + pad
	top := panel.Y + 44
	bottom := panel.Y + panel.H - pad
	wide := panel.W - pad*2
	c.Text.Label(left, top, "Your music library — shared across every server. Play sends /play in OOC (DJ/CM only).", uikit.ColTextDim)

	atTop := a.jukeOpen < 0 || a.jukeOpen >= len(a.jukeCache)
	// Hidden inside a playlist and inside the Favorites sub-view, which have their own back buttons. Labels are
	// cached: 0 allocs.
	if atTop && !a.jukeShowFav {
		bx := left + wide
		favLbl := a.jukeFavLbl
		if favLbl == "" {
			favLbl = "★ Favorites (0)"
		}
		fw := c.Text.Width(favLbl) + 24
		bx -= fw
		if c.Widgets.Button(uikit.ID("App.drawJukeboxBody/Favorites"), sdl.Rect{X: bx, Y: top - 4, W: fw, H: btnH}, favLbl) {
			a.jukeShowFav = true
			a.jukeFavScroll = 0
		}
	}
	top += 22

	if atTop {
		a.jukeOpen = -1
		if a.jukeShowFav {
			a.drawJukeFavorites(left, top, wide, bottom)
		} else {
			a.drawJukeboxPlaylists(left, top, wide, bottom)
		}
		return
	}
	a.drawJukeboxEntries(left, top, wide, bottom)
}

func (a *App) drawJukeboxPlaylists(x, y, wide, bottom int32) {
	c := a.ctx

	a.jukeNewName, _ = c.Fields.TextField(uikit.ID("jukenew"), sdl.Rect{X: x, Y: y, W: 240, H: fieldH}, a.jukeNewName, "New playlist name…")
	if c.Widgets.Button(uikit.ID("App.drawJukeboxPlaylists/+ Add"), sdl.Rect{X: x + 246, Y: y, W: 90, H: btnH}, "+ Add") {
		if a.juke.AddPlaylist(a.jukeNewName) {
			a.jukeNewName = ""
		} else {
			a.toast.Show(clampLine("Name it first (or you're at the playlist cap)."), time.Now())
		}
	}
	if c.Widgets.Button(uikit.ID("App.drawJukeboxPlaylists/Shuffle all"), sdl.Rect{X: x + wide - 110, Y: y, W: 110, H: btnH}, "Shuffle all") {
		if url, ok := a.juke.ShuffleAll(); ok {
			a.jukePlay(url)
		} else {
			a.toast.Show(clampLine("No songs yet — open a playlist and add some links."), time.Now())
		}
	}
	y += fieldH + 8

	// Export writes the library beside the exe; Import merges one in.
	a.jukeSearch, _ = c.Fields.TextField(uikit.ID("jukesearch"), sdl.Rect{X: x, Y: y, W: 240, H: fieldH}, a.jukeSearch, "Search playlists…")
	c.Text.Label(x+250, y+5, fmt.Sprintf("%d playlists · %d links total", len(a.jukeCache), a.juke.TotalEntries()), uikit.ColTextDim)
	if c.Widgets.Button(uikit.ID("App.drawJukeboxPlaylists/Export…"), sdl.Rect{X: x + wide - 350, Y: y, W: 104, H: btnH}, "Export…") {
		a.exportJukeboxAsync()
	}
	if c.Widgets.Button(uikit.ID("App.drawJukeboxPlaylists/Import file"), sdl.Rect{X: x + wide - 240, Y: y, W: 110, H: btnH}, "Import file") {
		a.importJukeboxAsync()
	}
	if c.Widgets.Button(uikit.ID("App.drawJukeboxPlaylists/Paste & merge"), sdl.Rect{X: x + wide - 124, Y: y, W: 124, H: btnH}, "Paste & merge") {
		a.jukePasteMerge()
	}
	y += fieldH + 8

	query := strings.ToLower(strings.TrimSpace(a.jukeSearch))
	lineH := int32(30)
	listTop := y
	listH := bottom - listTop
	matches := 0
	for _, pl := range a.jukeCache {
		if query == "" || strings.Contains(strings.ToLower(pl.Name), query) {
			matches++
		}
	}
	if ticks := c.Input.WheelIn(sdl.Rect{X: x, Y: listTop, W: wide, H: listH}); ticks != 0 {
		a.jukeScroll -= ticks * uikit.ScrollStepPx
	}
	track := sdl.Rect{X: x + wide - uikit.ScrollBarW, Y: listTop, W: uikit.ScrollBarW, H: listH}
	a.jukeScroll = c.Widgets.VScrollbar(uikit.ID("jukescroll"), track, a.jukeScroll, int32(matches)*lineH, listH)
	rowY := listTop - a.jukeScroll
	rowW := wide - uikit.ScrollBarW - 6
	for i := range a.jukeCache {
		pl := &a.jukeCache[i]
		if query != "" && !strings.Contains(strings.ToLower(pl.Name), query) {
			continue
		}
		if rowY > listTop+listH-lineH {
			break
		}
		if rowY >= listTop-lineH {
			a.drawJukePlaylistRow(uikit.ID("App.drawJukeboxPlaylists/drawJukePlaylistRow").At(i), *pl, i, sdl.Rect{X: x, Y: rowY, W: rowW, H: lineH - 4})
		}
		rowY += lineH
	}
	if matches == 0 {
		c.Text.Label(x, listTop+6, "No playlists yet. Name one above and hit Add.", uikit.ColTextDim)
	}
}

func (a *App) drawJukePlaylistRow(id uikit.WidgetID, pl config.Playlist, idx int, r sdl.Rect) {
	c := a.ctx
	c.Draw.Fill(r, uikit.ColPanel)
	if c.Input.Hovering(r) {
		c.Draw.Border(r, uikit.ColAccent)
	}
	bx := r.X + r.W - 30
	if c.Widgets.Button(id.With("×"), sdl.Rect{X: bx, Y: r.Y, W: 28, H: r.H}, "×") {
		a.jukeDelPlaylist = idx
	}
	bx -= 116
	if c.Widgets.Button(id.With("▶ Shuffle"), sdl.Rect{X: bx, Y: r.Y, W: 110, H: r.H}, "▶ Shuffle") {
		if url, ok := a.juke.Shuffle(idx); ok {
			a.jukePlay(url)
		} else {
			a.toast.Show(clampLine("That playlist is empty."), time.Now())
		}
	}
	bx -= 76
	if c.Widgets.Button(id.With("Open"), sdl.Rect{X: bx, Y: r.Y, W: 70, H: r.H}, "Open") {
		a.openJukePlaylist(idx)
	}
	bx -= 50
	a.drawJukeKeyBadge(sdl.Rect{X: bx, Y: r.Y, W: 46, H: r.H}, pl.Key, fmt.Sprintf("p:%d", idx))
	nameHit := sdl.Rect{X: r.X, Y: r.Y, W: bx - r.X - 6, H: r.H}
	c.Text.LabelClipped(r.X+8, r.Y+6, nameHit.W-12, fmt.Sprintf("%s  (%d)", pl.Name, len(pl.Entries)), uikit.ColText)
	if c.Input.Pressable(id.With("nameHit"), nameHit, uikit.PressOpts{}).Clicked {
		a.openJukePlaylist(idx)
	}

	if a.jukeDelPlaylist == idx {
		cf := sdl.Rect{X: r.X + r.W - 240, Y: r.Y, W: 240, H: r.H}
		c.Draw.Fill(cf, uikit.ColPanelHi)
		c.Draw.Border(cf, uikit.ColDanger)
		c.Text.Label(cf.X+6, cf.Y+6, "Delete this playlist?", uikit.ColText)
		if c.Widgets.Button(id.With("Yes"), sdl.Rect{X: cf.X + 150, Y: cf.Y, W: 40, H: r.H}, "Yes") {
			a.juke.RemovePlaylist(idx)
			a.jukeDelPlaylist = -1
		}
		if c.Widgets.Button(id.With("No"), sdl.Rect{X: cf.X + 194, Y: cf.Y, W: 42, H: r.H}, "No") {
			a.jukeDelPlaylist = -1
		}
	}
}

func (a *App) openJukePlaylist(idx int) {
	a.jukeOpen = idx
	a.jukeScroll = 0
	a.jukeSearch = ""
	a.jukeDelPlaylist = -1
}

func (a *App) drawJukeboxEntries(x, y, wide, bottom int32) {
	c := a.ctx
	pl := &a.jukeCache[a.jukeOpen]

	if c.Widgets.Button(uikit.ID("App.drawJukeboxEntries/‹ Playlists"), sdl.Rect{X: x, Y: y, W: 110, H: btnH}, "‹ Playlists") {
		a.jukeOpen = -1
		a.jukeScroll = 0
		a.jukeSearch = ""
		return
	}
	c.Text.LabelClipped(x+120, y+5, wide-360, fmt.Sprintf("%s  (%d songs)", pl.Name, len(pl.Entries)), uikit.ColAccent)
	if c.Widgets.Button(uikit.ID("App.drawJukeboxEntries/▶ Shuffle"), sdl.Rect{X: x + wide - 130, Y: y, W: 130, H: btnH}, "▶ Shuffle") {
		if url, ok := a.juke.Shuffle(a.jukeOpen); ok {
			a.jukePlay(url)
		} else {
			a.toast.Show(clampLine("This playlist is empty — add a link below."), time.Now())
		}
	}
	y += btnH + 8

	a.jukeAddURL, _ = c.Fields.TextField(uikit.ID("jukeurl"), sdl.Rect{X: x, Y: y, W: wide - 360, H: fieldH}, a.jukeAddURL, "Paste a music URL (/play link)…")
	a.jukeAddTitle, _ = c.Fields.TextField(uikit.ID("juketitle"), sdl.Rect{X: x + wide - 354, Y: y, W: 200, H: fieldH}, a.jukeAddTitle, "Title (optional)")
	if c.Widgets.Button(uikit.ID("App.drawJukeboxEntries/+ Add song"), sdl.Rect{X: x + wide - 148, Y: y, W: 148, H: btnH}, "+ Add song") {
		if a.juke.AddEntry(a.jukeOpen, a.jukeAddTitle, a.jukeAddURL) {
			a.jukeAddURL, a.jukeAddTitle = "", ""
		} else {
			a.toast.Show(clampLine("Paste a URL first (or you're at the link cap)."), time.Now())
		}
	}
	y += fieldH + 8

	a.jukeSearch, _ = c.Fields.TextField(uikit.ID("jukesearch"), sdl.Rect{X: x, Y: y, W: 260, H: fieldH}, a.jukeSearch, "Search songs in this playlist…")
	y += fieldH + 8

	query := strings.ToLower(strings.TrimSpace(a.jukeSearch))
	if query != "" {
		a.refreshJukeFilter(a.jukeOpen, pl.Entries, query)
	}
	rows := len(pl.Entries)
	if query != "" {
		rows = len(a.jukeFiltered)
	}

	lineH := int32(28)
	listTop := y
	listH := bottom - listTop
	if ticks := c.Input.WheelIn(sdl.Rect{X: x, Y: listTop, W: wide, H: listH}); ticks != 0 {
		a.jukeScroll -= ticks * uikit.ScrollStepPx
	}
	track := sdl.Rect{X: x + wide - uikit.ScrollBarW, Y: listTop, W: uikit.ScrollBarW, H: listH}
	a.jukeScroll = c.Widgets.VScrollbar(uikit.ID("jukeentscroll"), track, a.jukeScroll, int32(rows)*lineH, listH)
	rowY := listTop - a.jukeScroll
	rowW := wide - uikit.ScrollBarW - 6
	for i := 0; i < rows; i++ {
		if rowY > listTop+listH-lineH {
			break
		}
		if rowY >= listTop-lineH {
			r := sdl.Rect{X: x, Y: rowY, W: rowW, H: lineH - 3}
			if query != "" {
				if ri := a.jukeFiltered[i]; ri >= 0 && ri < len(pl.Entries) {
					a.drawJukeEntryRow(uikit.ID("App.drawJukeboxEntries/drawJukeEntryRow").At(ri), pl.Entries[ri], ri, r)
				}
			} else {
				a.drawJukeEntryRow(uikit.ID("App.drawJukeboxEntries/drawJukeEntryRow").At(i), pl.Entries[i], i, r)
			}
		}
		rowY += lineH
	}
	if rows == 0 {
		hint := "No songs yet — paste a link above."
		if query != "" {
			hint = "No songs match your search."
		}
		c.Text.Label(x, listTop+6, hint, uikit.ColTextDim)
	}
}

// drawJukeEntryRow draws one song: play (button or row click), open, share, remove.
func (a *App) drawJukeEntryRow(id uikit.WidgetID, e config.JukeboxEntry, idx int, r sdl.Rect) {
	c := a.ctx
	c.Draw.Fill(r, uikit.ColPanel)
	bx := r.X + r.W - 28
	if c.Widgets.Button(id.With("×"), sdl.Rect{X: bx, Y: r.Y, W: 26, H: r.H}, "×") {
		a.juke.RemoveEntry(a.jukeOpen, idx)
		return
	}
	bx -= 70
	if c.Widgets.Button(id.With("Share"), sdl.Rect{X: bx, Y: r.Y, W: 66, H: r.H}, "Share") {
		a.jukeShare(e.URL)
	}
	bx -= 64
	if c.Widgets.Button(id.With("Open"), sdl.Rect{X: bx, Y: r.Y, W: 60, H: r.H}, "Open") {
		a.openBrowser(schemeForOpen(e.URL)) // a bare "www." link saved from a log opens with https://
	}
	bx -= 50
	a.drawJukeKeyBadge(sdl.Rect{X: bx, Y: r.Y, W: 46, H: r.H}, e.Key, fmt.Sprintf("e:%d:%d", a.jukeOpen, idx))
	// A labelled button because a play glyph is missing from fonts without Geometric Shapes.
	bx -= 60
	if c.Widgets.Button(id.With("Play"), sdl.Rect{X: bx, Y: r.Y, W: 56, H: r.H}, "Play") {
		a.jukePlay(e.URL)
	}
	bx -= 28
	sr := sdl.Rect{X: bx, Y: r.Y, W: 26, H: r.H}
	starCol := uikit.ColTextDim
	if e.Fav {
		starCol = uikit.ColStar
	}
	c.Draw.Fill(sr, uikit.ColPanelHi)
	c.Text.IconLabel(sr, "★", starCol)
	c.Tips.Tooltip(sr, "Favorite this song (★) — find it fast in the Favorites view")
	if c.Input.Pressable(id.With("sr"), sr, uikit.PressOpts{}).Clicked {
		a.juke.SetEntryFav(a.jukeOpen, idx, !e.Fav)
	}
	label := e.Title
	if label == "" {
		label = e.URL
	}
	titleHit := sdl.Rect{X: r.X, Y: r.Y, W: bx - r.X - 6, H: r.H}
	if c.Input.Hovering(titleHit) {
		c.Draw.Border(titleHit, uikit.ColPanelHi)
		c.Tips.Tooltip(titleHit, "Click to /play this song (autoplays for everyone)")
	}
	c.Text.LabelClipped(r.X+8, r.Y+5, titleHit.W-12, label, uikit.ColText)
	if c.Input.Pressable(id.With("titleHit"), titleHit, uikit.PressOpts{}).Clicked {
		a.jukePlay(e.URL)
	}
}

// refreshJukeFilter recomputes matching song indices; only called with a query, so q never collides with the zero key.
func (a *App) refreshJukeFilter(pl int, entries []config.JukeboxEntry, query string) {
	key := jukeFilterKey{q: query, rev: a.jukeCacheRev, pl: pl}
	if key == a.jukeFilteredKey {
		return
	}
	a.jukeFilteredKey = key
	a.jukeFiltered = a.jukeFiltered[:0]
	for i, e := range entries {
		if strings.Contains(strings.ToLower(e.Title), query) || strings.Contains(strings.ToLower(e.URL), query) {
			a.jukeFiltered = append(a.jukeFiltered, i)
		}
	}
}

// handleJukeboxKeys fires a bind on Alt+<key> via bareBindKey: an entry key /plays that song, a playlist key a random
// one. Ordered between macros and char/emote keys, so it shadows those on purpose. Returns true if it fired.
func (a *App) handleJukeboxKeys() bool {
	k := a.bareBindKey()
	if a.juke == nil || k == 0 {
		return false
	}
	if url, ok := a.juke.ResolveKey(strings.ToLower(sdl.GetKeyName(k))); ok {
		a.jukePlay(url)
		return true
	}
	return false
}

// pollJukeBind completes an armed key capture; it runs before handleHotkeys and consumes the key, so binding a song
// never also plays it the same frame.
func (a *App) pollJukeBind() {
	if a.jukeBindFor == "" || a.juke == nil {
		return
	}
	c := a.ctx
	if c.Input.Key() == 0 {
		return
	}
	a.applyJukeKey(a.jukeBindFor, strings.ToLower(sdl.GetKeyName(c.Input.Key())))
	a.jukeBindFor = ""
	c.Input.TakeKey() // consume: don't let the just-bound key also fire this frame
}

// applyJukeKey sets (or clears, with "") the bind named by target: "p:<i>" is a playlist, "e:<pl>:<i>" a song.
func (a *App) applyJukeKey(target, key string) {
	parts := strings.Split(target, ":")
	switch {
	case len(parts) == 2 && parts[0] == "p":
		if i, err := strconv.Atoi(parts[1]); err == nil {
			a.juke.SetPlaylistKey(i, key)
		}
	case len(parts) == 3 && parts[0] == "e":
		pl, e1 := strconv.Atoi(parts[1])
		e, e2 := strconv.Atoi(parts[2])
		if e1 == nil && e2 == nil {
			a.juke.SetEntryKey(pl, e, key)
		}
	}
}

// drawJukeKeyBadge draws a bind chip: click arms a capture, right-click clears. It prints bareBindLabel because a bare
// letter would advertise a press that only types into the IC box.
func (a *App) drawJukeKeyBadge(r sdl.Rect, bound, target string) {
	c := a.ctx
	armed := a.jukeBindFor == target
	label, col := bindChipLabel(bound, armed, "press…", "key"), uikit.ColAccent
	if bound == "" && !armed {
		col = uikit.ColTextDim // an empty chip is a hint, not a value
	}
	c.Draw.Fill(r, uikit.ColPanelHi)
	c.Text.LabelClipped(r.X+4, r.Y+(r.H-14)/2, r.W-6, label, col)
	c.Tips.Tooltip(r, "Bind a key (click, then press a key) — it fires on "+bareBindChordPrefix+"that key. Right-click clears.")
	press := c.Input.Pressable(uikit.ID("App.drawJukeKeyBadge").With(target), r, uikit.PressOpts{})
	if press.Clicked {
		a.jukeBindFor = target
		c.Focus.Blur() // the capture owns the next keypress
	} else if c.Input.Hovering(r) && c.Input.RightClicked() && bound != "" {
		a.applyJukeKey(target, "")
	}
}
