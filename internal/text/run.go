package text

import "unsafe"

// Caps on shaping. A run longer than maxRunGlyphs keeps its first glyphs only; a full cache starts over.
const (
	maxRunGlyphs      = 4096
	shapeCacheEntries = 4096
	shapeCacheBytes   = 16 << 20
)

// glyphKey names one rasterised glyph: the face (a font, size and style) and the glyph's index in it.
type glyphKey struct {
	font         FontRef
	size         int32
	bold, italic bool
	index        uint32
}

type runGlyph struct {
	key        glyphKey
	x, y, w, h int32
	rune       int32
}

// Run is shaped text: glyph IDs with their positions, the advance after each rune, and line metrics. It is
// immutable once shaped and may be shared; it owns no face and no texture.
type Run struct {
	text    string
	glyphs  []runGlyph
	advance []int32
	metrics Metrics

	// atlas, generation, entries and pages are the draw thread's record of where the glyphs sit.
	atlas      *atlas
	generation uint64
	entries    []*atlasEntry
	pages      uint64
}

// Metrics returns the run's size and line metrics.
func (r *Run) Metrics() Metrics { return r.metrics }

// Runes is the number of runes shaped.
func (r *Run) Runes() int { return len(r.advance) - 1 }

// Advance is the width of the first n runes, kerning included; n is clamped to the text.
func (r *Run) Advance(n int) int32 {
	n = max(0, min(n, r.Runes()))
	return r.advance[n]
}

func (r *Run) bytes() int {
	return len(r.text) + len(r.glyphs)*int(unsafe.Sizeof(runGlyph{})) + len(r.advance)*int(unsafe.Sizeof(int32(0))) + int(unsafe.Sizeof(Run{}))
}

type shapeKey struct {
	style Style
	text  string
}

// Shape returns the glyph run of text in style, shaped once on the worker thread and then served from a capped
// cache. It returns nil when the font is stale or the System closed.
func (s *System) Shape(text string, style Style) *Run {
	if s == nil {
		return nil
	}
	key := shapeKey{style: style, text: text}
	s.cacheMu.RLock()
	run := s.runs[key]
	s.cacheMu.RUnlock()
	if run != nil {
		return run
	}
	req := requests.Get().(*request)
	req.kind, req.style, req.text = kindShape, style, text
	r := s.ask(req)
	if !r.ok {
		return nil
	}
	s.rememberRun(key, r.run)
	return r.run
}

func (s *System) rememberRun(key shapeKey, run *Run) {
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()
	if len(s.runs) >= shapeCacheEntries || s.runBytes+run.bytes() > shapeCacheBytes {
		clear(s.runs)
		s.runBytes = 0
	}
	s.runs[key] = run
	s.runBytes += run.bytes()
}
