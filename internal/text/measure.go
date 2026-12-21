package text

import "sync"

// metricsCacheCap bounds the cached line metrics; a full cache starts over.
const metricsCacheCap = 1024

// Style is everything a measurement depends on. Size is in device pixels.
type Style struct {
	Font FontRef
	Size int
}

// Metrics is what a style measures. Width is zero for empty text.
type Metrics struct {
	Width, Height float32
	Ascent        float32
	// LineSpacing is the row advance: AO2's Qt message box steps by QFontMetrics::lineSpacing
	// (../AO2-Client/src/courtroom.h:626, src/courtroom.cpp:97), and Height drops the leading.
	LineSpacing float32
}

type reply struct {
	m  Metrics
	ok bool
}

type request struct {
	style Style
	text  string
	reply chan reply
}

var requests = sync.Pool{New: func() any { return &request{reply: make(chan reply, 1)} }}

// Measure returns the metrics of text in style, or the zero value when the font is stale or the System closed.
// Any thread may call it; the measuring happens on the System's own thread, and line metrics (empty text) are cached.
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
	}
	r := s.ask(text, style)
	if r.ok && text == "" {
		s.remember(style, r.m)
	}
	return r.m
}

func (s *System) ask(text string, style Style) reply {
	req := requests.Get().(*request)
	req.style, req.text = style, text
	select {
	case s.measure.queue <- req:
	case <-s.quit:
		requests.Put(req)
		return reply{}
	}
	select {
	case r := <-req.reply:
		req.text = ""
		requests.Put(req)
		return r
	case <-s.quit:
		return reply{}
	}
}

func (s *System) remember(style Style, m Metrics) {
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()
	if len(s.metrics) >= metricsCacheCap {
		clear(s.metrics)
	}
	s.metrics[style] = m
}

// forget drops the cached metrics of a released font.
func (s *System) forget(ref FontRef) {
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()
	for style := range s.metrics {
		if style.Font == ref {
			delete(s.metrics, style)
		}
	}
}
