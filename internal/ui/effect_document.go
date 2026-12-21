package ui

import (
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/scene"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	effectVariableBehind = iota
	effectVariableCharacter
	effectVariableOver
	effectVariableChat
	effectVariableSpeakerX
	effectVariableSpeakerFlip
	effectVariableCount
)

// effectDocument is one running effect and its animation clocks.
type effectDocument struct {
	app          *App
	doc          *chatboxDocument
	effect       *theme.Effect
	trigger      scene.SceneEffect
	viewport     *render.Viewport
	images       *effectImageSource
	variables    [effectVariableCount]uikit.DocumentVariable
	values       [effectVariableCount][]style.Value
	soundBase    string
	sound        func(base string, repeats int)
	soundPending bool
	lastRepeats  uint64
	now          render.PresentedTime
	sticky       bool
	finished     bool
}

func newEffectDocument(app *App, asset *effectAsset, trigger scene.SceneEffect) *effectDocument {
	d := &effectDocument{app: app, effect: asset.effect, trigger: trigger, soundPending: true, sticky: true}
	d.doc = &chatboxDocument{
		app: app, label: "effect", skin: asset.doc.skin, bindings: asset.doc.bindings,
		template: asset.doc.template, status: chatboxDocumentReady,
	}
	d.doc.fonts = newChatboxFontSource(app.d.Markup, asset.doc.skin.Fonts)
	d.doc.screen = uikit.NewScreenInstance(asset.doc.template, asset.doc.bindings, nil, d.doc.fonts)
	d.images = &effectImageSource{base: app.d.ThemeImages, animations: make(map[string]*effectImageAnimation), loop: asset.effect.Loop}
	d.doc.painter = uikit.NewPainter(app.ctx, d.images, d.doc.fonts)
	d.initVariables()
	return d
}

func (d *effectDocument) initVariables() {
	names := [effectVariableCount]string{"--behind", "--character", "--over", "--chat", "--speaker-x", "--speaker-flip"}
	for index, name := range names {
		d.variables[index].Name = name
		d.values[index] = make([]style.Value, 1)
		d.variables[index].Values = d.values[index]
	}
	d.values[effectVariableBehind][0] = style.Value{Kind: style.ValueNumber, Number: render.EffectLayerBehind}
	d.values[effectVariableCharacter][0] = style.Value{Kind: style.ValueNumber, Number: render.EffectLayerCharacter}
	d.values[effectVariableOver][0] = style.Value{Kind: style.ValueNumber, Number: render.EffectLayerOver}
	d.values[effectVariableChat][0] = style.Value{Kind: style.ValueNumber, Number: render.EffectLayerChat}
	d.values[effectVariableSpeakerFlip][0] = style.Value{Kind: style.ValueNumber, Number: 1}
}

func (d *effectDocument) update(now render.PresentedTime, vp sdl.Rect, sc *scene.Scene) (string, int, bool) {
	if d.doc.status != chatboxDocumentReady || d.finished {
		return "", 0, d.finished
	}
	d.now = now
	d.values[effectVariableSpeakerX][0] = style.Value{Kind: style.ValueLength, Length: style.Length{Value: float32(sc.Speaker.OffsetX), Unit: style.Cqw}}
	flip := float32(1)
	if sc.Speaker.Flip {
		flip = -1
	}
	d.values[effectVariableSpeakerFlip][0] = style.Value{Kind: style.ValueNumber, Number: flip}
	d.doc.screen.SetRootVariables(d.variables[:])
	rect := layout.Rect{X: float32(vp.X), Y: float32(vp.Y), W: float32(vp.W), H: float32(vp.H)}
	d.doc.screen.BeginFrame(d.app.ctx, rect, now)
	d.images.update(now)
	active, configured, infinite := d.doc.screen.MotionStatus()
	d.sticky = d.effect.Loop || infinite || !configured && !d.images.hasAnimated()
	cssDone := !configured || !active
	d.finished = !d.sticky && cssDone && d.images.done()
	sound := ""
	soundRepeats := 0
	if d.soundPending {
		d.soundPending = false
		d.lastRepeats = d.doc.screen.MotionRepeats()
		sound = d.soundBase
		soundRepeats = 1
	} else {
		repeats := d.doc.screen.MotionRepeats()
		soundRepeats = d.images.takeRepeat()
		if infinite && repeats > d.lastRepeats {
			soundRepeats += int(repeats - d.lastRepeats)
		}
		if soundRepeats != 0 {
			sound = d.soundBase
		}
		d.lastRepeats = repeats
	}
	if sound == "" {
		soundRepeats = 0
	}
	return sound, soundRepeats, d.finished
}

func (d *effectDocument) EffectUpdate(now render.PresentedTime, vp sdl.Rect, sc *scene.Scene) bool {
	sound, repeats, finished := d.update(now, vp, sc)
	if d.sound != nil {
		d.sound(sound, repeats)
	}
	return finished
}

func (d *effectDocument) DrawEffect(_ *sdl.Renderer, _ sdl.Rect) {
	if d.doc.status == chatboxDocumentReady {
		d.doc.screen.Paint(d.doc.painter)
	}
}

func (d *effectDocument) EffectLayer() int32        { return d.doc.screen.RootZIndex() }
func (d *effectDocument) EffectStopOnMessage() bool { return d.sticky }

func (d *effectDocument) EffectNextDelay() (time.Duration, bool) {
	if d.finished {
		return 0, false
	}
	var earliest time.Duration
	found := false
	offer := func(delay time.Duration, ok bool) {
		if !ok {
			return
		}
		if delay < 0 {
			delay = 0
		}
		if !found || delay < earliest {
			earliest, found = delay, true
		}
	}
	if due, ok := d.doc.screen.NextDue(d.now.Time()); ok {
		offer(due.Sub(d.now.Time()), true)
	}
	offer(d.images.nextDelay())
	return earliest, found
}

func (d *effectDocument) close() { d.doc.close() }

func (d *effectDocument) EffectClose() { d.close() }

type effectImageAnimation struct {
	image   uikit.PaintImage
	frame   int
	elapsed time.Duration
	last    render.PresentedTime
	done    bool
	repeats int
}

// effectImageSource selects animated frames without allocating in steady draws.
type effectImageSource struct {
	base       uikit.ImageSource
	page       render.TexturePage
	animations map[string]*effectImageAnimation
	loop       bool
	now        render.PresentedTime
}

func (s *effectImageSource) Page(image uikit.PaintImage) *render.TexturePage {
	if s.base == nil {
		return nil
	}
	page := s.base.Page(image)
	if page == nil || len(page.Frames) <= 1 {
		return page
	}
	state := s.animations[image.Key]
	if state == nil {
		state = &effectImageAnimation{last: s.now}
		s.animations[image.Key] = state
	}
	state.image = image
	s.page = *page
	s.page.Frame = state.frame
	return &s.page
}

// resolve returns the animation's current page from the store, or nil while it is evicted or not yet loaded.
func (s *effectImageSource) resolve(state *effectImageAnimation) *render.TexturePage {
	if s.base == nil || state.image.Key == "" {
		return nil
	}
	return s.base.Page(state.image)
}

func (s *effectImageSource) update(now render.PresentedTime) {
	s.now = now
	for _, state := range s.animations {
		page := s.resolve(state)
		if page == nil || state.done || state.last.IsZero() {
			state.last = now
			continue
		}
		state.elapsed += now.Sub(state.last)
		state.last = now
		state.repeats = 0
		for {
			delays := page.Delays
			if len(delays) == 0 || len(page.Frames) <= 1 {
				state.done = true
				break
			}
			delay := delays[clampEffectFrame(state.frame, len(delays))]
			if delay <= 0 {
				state.done = true
				break
			}
			if state.elapsed < delay {
				break
			}
			state.elapsed -= delay
			if state.frame+1 >= len(page.Frames) {
				if s.loop {
					state.frame = 0
					state.repeats++
					continue
				}
				state.frame = len(page.Frames) - 1
				state.done = true
				break
			}
			state.frame++
		}
	}
}

func (s *effectImageSource) hasAnimated() bool { return len(s.animations) != 0 }
func (s *effectImageSource) done() bool {
	for _, state := range s.animations {
		if !state.done {
			return false
		}
	}
	return true
}
func (s *effectImageSource) takeRepeat() int {
	repeats := 0
	for _, state := range s.animations {
		repeats += state.repeats
		state.repeats = 0
	}
	return repeats
}
func clampEffectFrame(frame, count int) int {
	if frame < 0 {
		return 0
	}
	if frame >= count {
		return count - 1
	}
	return frame
}

func (s *effectImageSource) nextDelay() (time.Duration, bool) {
	var earliest time.Duration
	found := false
	for _, state := range s.animations {
		if state.done {
			continue
		}
		page := s.resolve(state)
		if page == nil || len(page.Delays) == 0 {
			continue
		}
		delay := page.Delays[clampEffectFrame(state.frame, len(page.Delays))]
		if delay <= 0 {
			continue
		}
		remaining := delay - state.elapsed
		if remaining < 0 {
			remaining = 0
		}
		if !found || remaining < earliest {
			earliest, found = remaining, true
		}
	}
	return earliest, found
}
