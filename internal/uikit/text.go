package uikit

import (
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/metrics"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
)

// Text owns text measurement, raster and label caches.
const (
	maxPendingTextRasters   = 4096
	maxTextRequestsPerFrame = 32
	maxTextUploadsPerFrame  = 1
	maxTextUploadBytes      = 256 << 10
)

type Text struct {
	// panelWidth memoises Text.Width for a panel face, keyed by face and string, as widthCache belongs to the chrome
	// face.
	panelWidth map[panelWidthKey]int32
	// logDevWidth memoises devTextWidthWeight, the device-face width for log selection; separate from panelWidth, which
	// holds logical widths for the same key. Keyed by the logical font so Text.PurgeCache covers it.
	logDevWidth map[panelWidthKey]int32
	textCache   map[textKey]cachedText
	atlas       []*atlasPage // shared label pages (≤ textAtlasMaxPages)
	// rowLabelRight is the right edge for chrome row labels, 0 = unset, within Text.PushRowLabelLimit / Text.PopRowLabelLimit.
	// rowLabelMemo holds its truncations.
	rowLabelRight int32
	rowLabelMemo  map[rowLabelKey]string
	widthCache    map[string]int32 // chrome-font Text.Width memo
	// devWidthCache memoizes the device-face prefix width at a fractional UI scale. A caret must land on the device
	// glyph boundary, and SDL_ttf quantizes advances per point size, so logical and device widths diverge over a long
	// prefix. Stores device px. Purged wherever widthCache is. nil read and clear(nil) are safe, so test-built Ctx stay
	// valid.
	devWidthCache map[string]int32
	// emojiCache holds multi-font rasters for labels mixing text with colour emoji. Entries own dedicated textures, are
	// bounded, and are destroyed on purge (Text.PurgeCache) and on Fonts.SetEmoji.
	emojiCache map[emojiKey]*render.MessageRaster
	// markdownCache holds rasterized markdown blocks (text_markdown.go); markdownLineH is their line height once one is built.
	markdownCache map[markdownKey]*render.MessageRaster
	markdownLineH int32
	// cgo scratch rects: the address of a stack rect for Ren.Copy forces a heap escape per draw.
	drawSrc, drawDst sdl.Rect
	ren              *sdl.Renderer
	draw             *Draw
	fonts            *Fonts
	scale            *Scale
	worker           RasterWorker
	pending          map[textKey]bool
	results          uint64
	rasterPool       *rasterPixelPool
	rasterGeneration uint64
	rasterStyles     map[*ttf.Font]int
	deferred         TextResult
	hasDeferred      bool
	uploads          int
	uploadBytes      int
	requests         int
	steps            *metrics.FrameSteps
}

func (tx *Text) drawSrcScratch() *sdl.Rect { return &tx.drawSrc }
func (tx *Text) drawDstScratch() *sdl.Rect { return &tx.drawDst }

func newText(ren *sdl.Renderer, dr *Draw, fo *Fonts, sc *Scale) *Text {
	tx := &Text{ren: ren, draw: dr, fonts: fo, scale: sc, textCache: map[textKey]cachedText{}, widthCache: map[string]int32{}}
	if dr != nil && dr.effects != nil {
		tx.rasterPool = &dr.effects.pool
	}
	return tx
}

func (tx *Text) pollTextResults() {
	started := time.Now()
	tx.takeTextResults()
	if tx.steps != nil {
		tx.steps.TextUpload += time.Since(started)
	}
}
