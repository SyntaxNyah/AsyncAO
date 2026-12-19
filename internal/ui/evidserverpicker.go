package ui

// Server evidence image picker (stream mode): when "Stream from server" is on, the evidence editor's Browse button
// opens this modal grid of the server's evidence/ autoindex. Discovery is one off-thread fetch (hard rule 2), and
// the modal is seeded with the case's own evidence so it is never empty while the index runs.

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/media"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	evidServerCap      = 4096
	evidServerFetchTO  = 15 * time.Second
	evidServerCell     = int32(64)
	evidServerCellGap  = int32(8)
	evidServerNameBand = int32(16)
)

var evidServerPickerLayerID = uikit.ID("App.drawServerEvidencePicker/layer")

// openServerEvidencePicker opens the modal and starts the server-index discovery.
func (a *App) openServerEvidencePicker() {
	if a.activeScreen().evidServerRes == nil {
		a.activeScreen().evidServerRes = make(chan []string, 4)
	}
	if a.activeScreen().evidServerNames == nil {
		// Seed with the case evidence already on hand so the modal is never empty while the index fetch runs.
		seen := map[string]bool{}
		for _, it := range a.activeState().sess.Evidence {
			name := strings.TrimSpace(it.Image)
			if name == "" || seen[strings.ToLower(name)] {
				continue
			}
			seen[strings.ToLower(name)] = true
			a.activeScreen().evidServerNames = append(a.activeScreen().evidServerNames, name)
		}
		a.activeScreen().evidServerLower = make([]string, len(a.activeScreen().evidServerNames))
		for i, n := range a.activeScreen().evidServerNames {
			a.activeScreen().evidServerLower[i] = strings.ToLower(n)
		}
	}
	a.openTabLayer(evidServerPickerLayerID, uikit.LayerModal, uikit.CloseOpts{Escape: true})
	a.activeScreen().evidServerScroll = 0
	a.activeScreen().evidServerSearch = ""
	if !a.activeScreen().evidServerBusy && a.activeState().urls.Origin() != "" {
		a.activeScreen().evidServerBusy = true
		go a.fetchServerEvidenceIndex()
	}
}

func (a *App) closeServerEvidencePicker() {
	a.closeTabLayer(evidServerPickerLayerID)
	a.activeScreen().evidServerScroll = 0
	a.activeScreen().evidServerSearch = ""
}

// fetchServerEvidenceIndex fetches the server's evidence/ autoindex and extracts image filenames,
// bounded by evidServerCap.
func (a *App) fetchServerEvidenceIndex() {
	defer func() {
		if r := recover(); r != nil {
			writeCrashLog("server evidence picker index panic: ", r)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), evidServerFetchTO)
	defer cancel()
	data, err := assets.Raw(ctx, a.d.Media, a.activeState().urls.EvidenceRoot())
	if err != nil {
		a.activeScreen().evidServerRes <- nil
		return
	}
	entries, _ := media.ParseListing(data, evidServerCap)
	var out []string
	for _, e := range entries {
		if e.Dir {
			continue // only image files, not nested folders
		}
		out = append(out, e.Name)
	}
	sort.SliceStable(out, func(i, j int) bool { return strings.ToLower(out[i]) < strings.ToLower(out[j]) })
	a.activeScreen().evidServerRes <- out
}

// pollServerEvidencePicker drains a finished index fetch into the name list.
func (a *App) pollServerEvidencePicker() {
	if a.activeScreen().evidServerRes == nil {
		return
	}
	for {
		select {
		case names := <-a.activeScreen().evidServerRes:
			a.mergeServerEvidenceNames(names)
			a.activeScreen().evidServerBusy = false
		default:
			return
		}
	}
}

// mergeServerEvidenceNames appends discovered names, de-duplicated case-insensitively
// and capped at evidServerCap.
func (a *App) mergeServerEvidenceNames(names []string) {
	have := make(map[string]bool, len(a.activeScreen().evidServerNames))
	for _, n := range a.activeScreen().evidServerNames {
		have[strings.ToLower(n)] = true
	}
	for _, n := range names {
		n = strings.TrimSpace(n)
		if n == "" || len(a.activeScreen().evidServerNames) >= evidServerCap {
			break
		}
		k := strings.ToLower(n)
		if have[k] {
			continue
		}
		have[k] = true
		a.activeScreen().evidServerNames = append(a.activeScreen().evidServerNames, n)
		a.activeScreen().evidServerLower = append(a.activeScreen().evidServerLower, k)
	}
}

// serverEvidenceEmptyLabel picks the empty-grid message: Loading while the fetch is in flight, a no-match message
// when a filter is set, else the plain empty message.
func serverEvidenceEmptyLabel(busy, hasFilter bool) string {
	switch {
	case busy:
		return "Loading server evidence…"
	case hasFilter:
		return "No server evidence images match."
	default:
		return "No server evidence images found."
	}
}

// drawServerEvidencePicker draws the "Choose evidence image" modal: a search field above a thumbnail grid.
// A click fills Image file and closes.
func (a *App) drawServerEvidencePicker(w, h int32) {
	c := a.ctx
	if _, closed := a.takeTabLayerClosed(evidServerPickerLayerID); closed {
		a.closeServerEvidencePicker()
		return
	}
	if !a.beginTabLayer(evidServerPickerLayerID, sdl.Rect{W: w, H: h}) {
		return
	}
	defer c.Layers.End()
	c.Draw.Fill(sdl.Rect{X: 0, Y: 0, W: w, H: h}, sdl.Color{R: 0, G: 0, B: 0, A: 160})
	const mw, mh = 520, 440
	m := sdl.Rect{X: (w - mw) / 2, Y: (h - mh) / 2, W: mw, H: mh}
	c.Draw.Fill(m, uikit.ColPanel)
	c.Draw.Border(m, uikit.ColAccent)
	c.Text.Heading(m.X+pad, m.Y+pad, "Choose evidence image — server", uikit.ColText)
	if c.Widgets.Button(uikit.ID("App.drawServerEvidencePicker/Close"), sdl.Rect{X: m.X + mw - 80 - pad, Y: m.Y + pad - 4, W: 80, H: btnH}, "Close") {
		a.closeServerEvidencePicker()
		return
	}
	y := m.Y + pad + 40
	a.activeScreen().evidServerSearch, _ = c.Fields.TextField(uikit.ID("evidserverpickersearch"), sdl.Rect{X: m.X + pad, Y: y, W: mw - 2*pad, H: fieldH}, a.activeScreen().evidServerSearch, "filter server images…")
	y += fieldH + 10

	grid := sdl.Rect{X: m.X + pad, Y: y, W: mw - 2*pad, H: m.Y + mh - pad - y}
	cellW := grid.W - uikit.ScrollBarW
	cols := cellW / (evidServerCell + evidServerCellGap)
	if cols < 1 {
		cols = 1
	}
	q := strings.ToLower(a.activeScreen().evidServerSearch)
	names := make([]string, 0, len(a.activeScreen().evidServerNames))
	for i, n := range a.activeScreen().evidServerNames {
		if q == "" || strings.Contains(a.activeScreen().evidServerLower[i], q) {
			names = append(names, n)
		}
	}
	if len(names) == 0 {
		c.Text.LabelClipped(grid.X, grid.Y+4, grid.W, serverEvidenceEmptyLabel(a.activeScreen().evidServerBusy, a.activeScreen().evidServerSearch != ""), uikit.ColTextDim)
		return
	}
	rows := (int32(len(names)) + cols - 1) / cols
	rowPitch := evidServerCell + evidServerCellGap + evidServerNameBand
	contentH := rows*rowPitch - evidServerCellGap
	a.activeScreen().evidServerScroll -= c.Input.WheelIn(grid) * rowPitch
	track := sdl.Rect{X: grid.X + grid.W - uikit.ScrollBarW, Y: grid.Y, W: uikit.ScrollBarW, H: grid.H}
	a.activeScreen().evidServerScroll = c.Widgets.VScrollbar(uikit.ID("evidserverpicker"), track, a.activeScreen().evidServerScroll, contentH, grid.H)
	// Clip after the wheel/scrollbar resolve, like the other icon grids: Input.Hovering() honours clipOn, and the scrollbar's
	// grab slop extends past the grid's right edge, so an earlier clip leaves the wheel band and thumb un-hoverable.
	clipPrev := c.Draw.PushClip(grid)
	for i, name := range names {
		col, row := int32(i)%cols, int32(i)/cols
		cx := grid.X + col*(evidServerCell+evidServerCellGap)
		cy := grid.Y + row*rowPitch - a.activeScreen().evidServerScroll
		if cy+evidServerCell+evidServerNameBand <= grid.Y || cy >= grid.Y+grid.H {
			continue
		}
		rc := sdl.Rect{X: cx, Y: cy, W: evidServerCell, H: evidServerCell}
		url := a.activeState().urls.Evidence(name)
		if page, ok := a.d.Store.Get(url); ok && len(page.Frames) > 0 {
			c.Draw.Texture(page.Frames[0], rc)
		} else {
			c.Draw.Fill(rc, uikit.ColPanelHi)
			a.d.Media.Get(assets.ExactKey(url, assets.AssetTypeMisc), media.Later, 0) // AssetType: Misc (server evidence picker thumbnail)
		}
		c.Draw.Border(rc, uikit.ColPanelHi)
		c.Text.LabelClipped(cx, cy+evidServerCell+2, evidServerCell, name, uikit.ColTextDim)
		if c.Input.Pressable(uikit.ID("App.drawServerEvidencePicker/rc").At(i), rc, uikit.PressOpts{}).Clicked {
			a.activeScreen().evidImage = name
			a.closeServerEvidencePicker()
		}
	}
	c.Draw.PopClip(clipPrev)
}
