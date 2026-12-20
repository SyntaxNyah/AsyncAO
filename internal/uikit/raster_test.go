package uikit

import (
	"runtime"
	"sync"
)

const syncRasterResultCap = 8192

const (
	asyncRasterRequestCap = 8192
	asyncRasterResultCap  = 64
)

type asyncRasterKind uint8

const (
	asyncRasterEffect asyncRasterKind = iota
	asyncRasterText
)

type asyncRasterRequest struct {
	kind   asyncRasterKind
	effect EffectRequest
	text   TextRequest
}

type asyncRasterWorker struct {
	requests   chan asyncRasterRequest
	effects    chan EffectResult
	text       chan TextResult
	done       chan struct{}
	workerDone chan struct{}
	closeOnce  sync.Once
}

func newAsyncRasterWorker() *asyncRasterWorker {
	w := &asyncRasterWorker{
		requests: make(chan asyncRasterRequest, asyncRasterRequestCap), effects: make(chan EffectResult, asyncRasterResultCap),
		text: make(chan TextResult, asyncRasterResultCap), done: make(chan struct{}), workerDone: make(chan struct{}),
	}
	go w.run()
	return w
}

func (w *asyncRasterWorker) run() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(w.workerDone)
	rasterizer := NewTextRasterizer()
	defer rasterizer.Close()
	for {
		select {
		case <-w.done:
			return
		case request := <-w.requests:
			if request.kind == asyncRasterEffect {
				result := RasterEffect(request.effect)
				select {
				case w.effects <- result:
				case <-w.done:
					result.Release()
					return
				}
				continue
			}
			result := rasterizer.RasterText(request.text)
			select {
			case w.text <- result:
			case <-w.done:
				result.Release()
				return
			}
		}
	}
}

func (w *asyncRasterWorker) QueueEffect(request EffectRequest) bool {
	select {
	case w.requests <- asyncRasterRequest{kind: asyncRasterEffect, effect: request}:
		return true
	default:
		return false
	}
}

func (w *asyncRasterWorker) TakeEffect() (EffectResult, bool) {
	select {
	case result := <-w.effects:
		return result, true
	default:
		return EffectResult{}, false
	}
}

func (w *asyncRasterWorker) QueueText(request TextRequest) bool {
	select {
	case w.requests <- asyncRasterRequest{kind: asyncRasterText, text: request}:
		return true
	default:
		return false
	}
}

func (w *asyncRasterWorker) TakeText() (TextResult, bool) {
	select {
	case result := <-w.text:
		return result, true
	default:
		return TextResult{}, false
	}
}

func (w *asyncRasterWorker) close() {
	w.closeOnce.Do(func() {
		close(w.done)
		<-w.workerDone
		for {
			select {
			case result := <-w.effects:
				result.Release()
			default:
				goto effectsDrained
			}
		}
	effectsDrained:
		for {
			select {
			case result := <-w.text:
				result.Release()
			default:
				return
			}
		}
	})
}

type syncRasterWorker struct {
	effects    []EffectResult
	text       []TextResult
	rasterizer *TextRasterizer
	closed     bool
}

func newSyncRasterWorker() *syncRasterWorker {
	runtime.LockOSThread()
	return &syncRasterWorker{rasterizer: NewTextRasterizer()}
}

func (w *syncRasterWorker) QueueEffect(request EffectRequest) bool {
	if len(w.effects) >= syncRasterResultCap {
		return false
	}
	w.effects = append(w.effects, RasterEffect(request))
	return true
}

func (w *syncRasterWorker) TakeEffect() (EffectResult, bool) {
	if len(w.effects) == 0 {
		return EffectResult{}, false
	}
	result := w.effects[0]
	w.effects[0] = EffectResult{}
	w.effects = w.effects[1:]
	return result, true
}

func (w *syncRasterWorker) QueueText(request TextRequest) bool {
	if len(w.text) >= syncRasterResultCap {
		return false
	}
	w.text = append(w.text, w.rasterizer.RasterText(request))
	return true
}

func (w *syncRasterWorker) TakeText() (TextResult, bool) {
	if len(w.text) == 0 {
		return TextResult{}, false
	}
	result := w.text[0]
	w.text[0] = TextResult{}
	w.text = w.text[1:]
	return result, true
}

func (w *syncRasterWorker) close() {
	if w.closed {
		return
	}
	w.closed = true
	for index := range w.effects {
		w.effects[index].Release()
	}
	for index := range w.text {
		w.text[index].Release()
	}
	w.effects = nil
	w.text = nil
	w.rasterizer.Close()
	runtime.UnlockOSThread()
}
