package ui

import (
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/render"
)

// pane is one visible stage's graphics: its StageView, the chatbox's last-frame diagnostics and the generation-keyed
// texture pages for emote buttons, character icons and player rows, with the pacing stamps that demand them. App keeps
// one for the main stage and one for the pinned stage, and the theme editor preview and replay own their own; a
// background tab owns none. The active pane pointer (App.pane) follows the pass that is drawing, so drawing addresses
// whichever stage is on screen without swapping graphics through sessionState.
type pane struct {
	stage    *render.StageView
	chatDiag chatDiag

	// iconAsk[i] is when char i's icon was last demanded by the visible grid.
	iconAsk []time.Time
	// iconPages / iconPagesGen are the char-select grid's generation-keyed icon cache.
	iconPages    []*render.TexturePage
	iconPagesGen uint64
	// Emote button art (off/on) and the selected character's fallback icon use the same generation-keyed cache; the
	// ask slices pace their demand.
	emoteBtnOff    []*render.TexturePage
	emoteBtnOffGen uint64
	emoteBtnOn     []*render.TexturePage
	emoteBtnOnGen  uint64
	emoteIconPages []*render.TexturePage
	emoteIconGen   uint64
	emoteIconAsk   []time.Time
	emoteAsk       []time.Time
	emoteOnAsk     []time.Time
	// playerIconPages / playerIconPagesGen / playerIconAsk are the player-row icon cache and its demand pacing,
	// keyed by the areaPlayers index.
	playerIconPages    []*render.TexturePage
	playerIconPagesGen uint64
	playerIconAsk      []time.Time
	// Panel preview caches hold background texture pages: the pair ghost, the position dropdown thumbnails and the
	// Style box preview. Their keys stay per tab until step 7; the pages live with the visible stage.
	pairBgPages      []*render.TexturePage
	pairBgGen        uint64
	posBgPages       []*render.TexturePage
	posBgGen         uint64
	posBgAsk         []time.Time
	stylePrevBgPages []*render.TexturePage
	stylePrevBgGen   uint64

	// IC wrapped-rows cache: rebuilt only when the log, query, width or font scale moved.
	icWrap         []icWrapLine
	icWrapSeq      uint64
	icWrapEpoch    uint64
	icWrapQuery    string
	icWrapShowname string
	icWrapPos      string
	icWrapColor    int // colour filter baked into the wrapped-rows cache key (#49)
	icWrapW        int32
	icWrapPct      int
	icWrapGen      int  // font chain generation baked into the wrap
	icWrapStamp    bool // ICTimestamps state baked into the wrap (toggling rewraps)
	// OOC wrapped-lines cache, also keyed by logViewEpoch: rebuilt only when the log, width or font scale moved.
	oocWrap     []string
	oocWrapName []string // parallel to oocWrap: speaker to tint on each entry's FIRST display line ("" otherwise)
	oocWrapSrc  []int    // parallel to oocWrap: the source oocLog entry index of each display line (mirrors icWrapLine.entry)
	// Every URL in a paragraph is separately hoverable. oocWrapLink is the flat table in row order;
	// oocWrapLinkAt has len(rows)+1 entries, so row r's spans are oocWrapLink[oocWrapLinkAt[r]:oocWrapLinkAt[r+1]].
	oocWrapLink   []linkSpan
	oocWrapLinkAt []int32
	oocWrapSeq    uint64
	oocWrapEpoch  uint64
	oocWrapW      int32
	oocWrapPct    int
	oocWrapGen    int // font chain generation baked into the wrap

	// areaWrap caches the word-wrapped ARUP row text; rebuilt only when the ARUP state, query, panel width, zoom or
	// font chain changes. One per query source because the two drawers differ in width as well as query.
	areaWrap [areaQuerySlots]areaWrapCache

	// Pinned-pane chat log: rows cached by width, pinned log seq and pin epoch, so steady frames are 0-alloc. The
	// pinned pane owns its own copy so compact and full pin draws never share the main stage's wrap cache.
	splitWrapW     int32
	splitWrapSeq   uint64
	splitWrapEpoch uint64
	splitWrapRows  []splitLogRow
	// The pinned pane wraps in the log face, so the cache also keys on the log zoom and font chain generation.
	splitWrapPct int
	splitWrapGen int
}

// chatDiag is the last frame's chatbox geometry, shown in Debug → Session.
type chatDiag struct {
	vpH, boxY, boxH     int32
	textY, wrapW        int32
	lines, lineH        int32
	devScale, renderPct int32
	visible, total      int32
	grew                bool
}

func newPane(store *render.TextureStore, flushLayers bool) *pane {
	return &pane{stage: render.NewStageView(store, flushLayers)}
}

func paneForStage(st *render.StageView) *pane {
	return &pane{stage: st}
}

// drawingPane is the pane the current pass draws through; outside a special pass that is the main stage.
func (a *App) drawingPane() *pane {
	if a.pane != nil {
		return a.pane
	}
	return a.mainDrawingPane()
}

// mainDrawingPane returns the main stage's pane, creating it on first use for App values built outside NewApp.
func (a *App) mainDrawingPane() *pane {
	if a.mainPane == nil {
		if a.d.Viewport != nil {
			a.mainPane = paneForStage(a.d.Viewport)
		} else {
			a.mainPane = newPane(a.d.Store, a.d.FlushLayers)
		}
	}
	return a.mainPane
}

// replayDrawingPane returns the replay stage's pane, creating it on first use.
func (a *App) replayDrawingPane() *pane {
	if a.replayPane == nil {
		a.replayPane = newPane(a.d.Store, a.d.FlushLayers)
	}
	return a.replayPane
}

// makerDrawingPane returns the scene maker preview's own pane, creating it on first use.
func (a *App) makerDrawingPane() *pane {
	if a.makerPane == nil {
		a.makerPane = newPane(a.d.Store, a.d.FlushLayers)
	}
	return a.makerPane
}

// exportGraphPane returns an export job's own pane, creating it on first use. Tests that build a job by hand get
// one too; production creates it lazily at the first capture.
func (a *App) exportGraphPane(j *gifExportJob) *pane {
	if j.pane == nil {
		j.pane = newPane(a.d.Store, a.d.FlushLayers)
	}
	return j.pane
}

// releaseExportGraph frees the export job's stage graphics when the job ends or is cancelled.
func (a *App) releaseExportGraph(j *gifExportJob) {
	if j == nil || j.pane == nil {
		return
	}
	j.pane.stage.Rebind()
	j.pane.stage.PurgeChat()
	j.pane.clearAllPageCaches()
	j.pane = nil
}

// clearIconPages drops the character-icon cache and its demand stamps; a same-length new roster or tab must
// re-resolve every cell.
func (p *pane) clearIconPages() {
	p.iconPages, p.iconAsk = nil, nil
	p.emoteIconPages, p.emoteIconAsk = nil, nil
	p.playerIconPages, p.playerIconAsk = nil, nil
}

// clearEmotePages drops the emote button/icon caches and their demand stamps; a character or theme change must
// re-resolve them.
func (p *pane) clearEmotePages() {
	p.emoteBtnOff, p.emoteBtnOn, p.emoteIconPages = nil, nil, nil
	p.emoteAsk, p.emoteOnAsk, p.emoteIconAsk = nil, nil, nil
}

// clearEmoteDemand re-arms emote button demands while keeping the cached pages.
func (p *pane) clearEmoteDemand() { p.emoteAsk, p.emoteOnAsk = nil, nil }

// clearPlayerIconPages drops the player-row icon cache and its demand stamps.
func (p *pane) clearPlayerIconPages() { p.playerIconPages, p.playerIconAsk = nil, nil }

// clearAllPageCaches drops every icon/emote/player texture-page cache the pane holds; a stage that leaves the
// screen (tab park, unpin, new session) owns no images, as R51 requires.
func (p *pane) clearAllPageCaches() {
	p.clearIconPages()
	p.clearEmotePages()
	p.clearPlayerIconPages()
	p.pairBgPages, p.posBgPages, p.posBgAsk = nil, nil, nil
	p.stylePrevBgPages = nil
}

// stage is the drawing pane's StageView — the viewport plus its cached chat text.
func (a *App) stage() *render.StageView { return a.drawingPane().stage }

// chatRaster returns the current pass's cached chat raster, nil when none.
func (a *App) chatRaster() *render.MessageRaster { return a.stage().Raster() }

// chatAnim returns the current pass's animated chat text, nil when none.
func (a *App) chatAnim() *render.AnimatedText { return a.stage().Animated() }

// glyphCache returns the current pass's white-glyph cache, nil until an animated message creates it.
func (a *App) glyphCache() *render.GlyphCache { return a.stage().GlyphCache() }
