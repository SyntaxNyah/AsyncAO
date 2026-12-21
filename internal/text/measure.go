package text

import "sync"

// metricsCacheCap bounds the cached line metrics; a full cache starts over.
const metricsCacheCap = 1024

// Style is everything shaping and measuring depend on. Size is in device pixels. Fallback, when set, supplies the
// glyphs Font lacks; it is drawn on Font's baseline.
type Style struct {
	Font         FontRef
	Size         int
	Bold, Italic bool
	Fallback     FontRef
}

// Metrics is what a style measures. Width is zero for empty text.
type Metrics struct {
	Width, Height float32
	Ascent        float32
	// LineSpacing is the row advance: AO2's Qt message box steps by QFontMetrics::lineSpacing
	// (../AO2-Client/src/courtroom.h:626, src/courtroom.cpp:97), and Height drops the leading.
	LineSpacing float32
}

type kind uint8

const (
	kindMeasure kind = iota
	kindShape
	kindRaster
)

type reply struct {
	m      Metrics
	ok     bool
	run    *Run
	images []rasterised
}

type request struct {
	kind  kind
	style Style
	text  string
	keys  []glyphKey
	reply chan reply
}

var requests = sync.Pool{New: func() any { return &request{reply: make(chan reply, 1)} }}

// Measure returns the metrics of text in style, or the zero value when the font is stale or the System closed.
// Any thread may call it. Line metrics (empty text) and shaped text are cached, so a repeated call does not wait for the
// worker thread.
func (s *System) Measure(text string, style Style) Metrics {
	if s == nil {
		return Metrics{}
	}
	if text == "" {
		s.cacheMu.RLock()
		m, ok := s.metrics[style]
		s.cacheMu.RUnlock()
		if ok {
			return m
		}
		req := requests.Get().(*request)
		req.kind, req.style, req.text = kindMeasure, style, ""
		r := s.ask(req)
		if r.ok {
			s.remember(style, r.m)
		}
		return r.m
	}
	if run := s.Shape(text, style); run != nil {
		return run.Metrics()
	}
	return Metrics{}
}

// ask answers req on the calling thread when it is the main one, and otherwise sends it to the worker and waits for the
// answer; req goes back to the pool.
func (s *System) ask(req *request) reply {
	if s.bind.thread() == s.mainThread {
		select {
		case <-s.quit:
			recycle(req)
			return reply{}
		default:
		}
		if s.mainSweep.Swap(false) {
			s.main.faces.dropStale()
		}
		r := s.main.serve(req)
		recycle(req)
		return r
	}
	select {
	case s.measure.queue <- req:
	case <-s.quit:
		recycle(req)
		return reply{}
	}
	select {
	case r := <-req.reply:
		recycle(req)
		return r
	case <-s.quit:
		return reply{}
	}
}

func recycle(req *request) {
	req.text, req.keys = "", nil
	requests.Put(req)
}

func (s *System) remember(style Style, m Metrics) {
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()
	if len(s.metrics) >= metricsCacheCap {
		clear(s.metrics)
	}
	s.metrics[style] = m
}

// forget drops the cached metrics and runs of a released font.
func (s *System) forget(ref FontRef) {
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()
	for style := range s.metrics {
		if style.Font == ref || style.Fallback == ref {
			delete(s.metrics, style)
		}
	}
	for key, run := range s.runs {
		if key.style.Font == ref || key.style.Fallback == ref {
			s.runBytes -= run.bytes()
			delete(s.runs, key)
		}
	}
}
