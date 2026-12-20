package render

import (
	"time"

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

// EffectDocument is one running effect document owned by the UI and drawn by the viewport.
type EffectDocument interface {
	DrawEffect(ren *sdl.Renderer, vp sdl.Rect)
	EffectLayer() int32
	EffectStopOnMessage() bool
	EffectNextDelay() (time.Duration, bool)
}

// StartEffect adds doc to the viewport's bounded running list. It returns false at the cap.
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

// StopEffect removes doc from the running list.
func (v *Viewport) StopEffect(doc EffectDocument) {
	for index, running := range v.effects {
		if running != doc {
			continue
		}
		copy(v.effects[index:], v.effects[index+1:])
		v.effects = v.effects[:len(v.effects)-1]
		return
	}
}

// ClearEffects removes every running document from the viewport.
func (v *Viewport) ClearEffects() { v.effects = v.effects[:0] }

// StopMessageEffects stops only documents that stay until the next message.
func (v *Viewport) StopMessageEffects() {
	out := v.effects[:0]
	for _, doc := range v.effects {
		if !doc.EffectStopOnMessage() {
			out = append(out, doc)
		}
	}
	v.effects = out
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
