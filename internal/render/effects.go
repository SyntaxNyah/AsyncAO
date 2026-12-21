package render

import (
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/scene"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

const (
	MaxRunningEffects = 8

	EffectLayerBottom    = -1 << 30
	EffectLayerBehind    = 1
	EffectLayerCharacter = 3
	EffectLayerOver      = 5
	EffectLayerChat      = 7
	EffectLayerTop       = 1 << 30
)

// EffectDocument is one effect document the viewport runs: it draws it, updates it, reports when it is next due and closes it.
type EffectDocument interface {
	DrawEffect(ren *sdl.Renderer, vp sdl.Rect)
	EffectLayer() int32
	EffectStopOnMessage() bool
	EffectNextDelay() (time.Duration, bool)
	// EffectUpdate advances the document to now and reports whether it has finished.
	EffectUpdate(now PresentedTime, vp sdl.Rect, sc *scene.Scene) bool
	// EffectClose frees what the document holds; the viewport calls it once the document leaves the running list.
	EffectClose()
}

// StartEffect adds doc to the viewport's bounded running list, which then owns closing it. It returns false at the cap.
func (v *Viewport) StartEffect(doc EffectDocument) bool {
	if doc == nil {
		return false
	}
	for _, running := range v.effects {
		if running == doc {
			return true
		}
	}
	if len(v.effects) >= MaxRunningEffects {
		return false
	}
	v.effects = append(v.effects, doc)
	return true
}

// StopEffect removes doc from the running list and closes it; a document that is not running is left alone.
func (v *Viewport) StopEffect(doc EffectDocument) {
	for index, running := range v.effects {
		if running != doc {
			continue
		}
		copy(v.effects[index:], v.effects[index+1:])
		v.effects[len(v.effects)-1] = nil
		v.effects = v.effects[:len(v.effects)-1]
		doc.EffectClose()
		return
	}
}

// ClearEffects removes and closes every running document.
func (v *Viewport) ClearEffects() { v.keepEffects(func(EffectDocument) bool { return false }) }

// StopMessageEffects stops only documents that stay until the next message.
func (v *Viewport) StopMessageEffects() {
	v.keepEffects(func(doc EffectDocument) bool { return !doc.EffectStopOnMessage() })
}

// UpdateEffects advances every running document to now and stops the ones that finished.
func (v *Viewport) UpdateEffects(now PresentedTime, vp sdl.Rect, sc *scene.Scene) {
	v.keepEffects(func(doc EffectDocument) bool { return !doc.EffectUpdate(now, vp, sc) })
}

// keepEffects closes and drops the running documents keep rejects.
func (v *Viewport) keepEffects(keep func(EffectDocument) bool) {
	kept := v.effects[:0]
	for _, doc := range v.effects {
		if keep(doc) {
			kept = append(kept, doc)
		} else {
			doc.EffectClose()
		}
	}
	clear(v.effects[len(kept):])
	v.effects = kept
}

func (v *Viewport) drawEffects(ren *sdl.Renderer, vp sdl.Rect, minLayer, maxLayer int32) {
	for _, doc := range v.effects {
		layer := doc.EffectLayer()
		if layer < minLayer || layer >= maxLayer {
			continue
		}
		previous := ren.GetClipRect()
		v.ovClip = vp
		_ = ren.SetClipRect(&v.ovClip)
		doc.DrawEffect(ren, vp)
		if previous == (sdl.Rect{}) {
			_ = ren.SetClipRect(nil)
		} else {
			_ = ren.SetClipRect(&previous)
		}
	}
}

// RunningEffects reports how many effect documents are on the viewport's running list.
func (v *Viewport) RunningEffects() int { return len(v.effects) }

func (v *Viewport) effectNextDelay() (time.Duration, bool) {
	var earliest time.Duration
	found := false
	for _, doc := range v.effects {
		delay, ok := doc.EffectNextDelay()
		if !ok {
			continue
		}
		if delay < 0 {
			delay = 0
		}
		if !found || delay < earliest {
			earliest, found = delay, true
		}
	}
	return earliest, found
}
