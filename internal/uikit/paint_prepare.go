package uikit

import (
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
)

const (
	paintPreparePasses         = 2
	paintCurrentPasses         = 1
	maxTextPreparePerFrame     = 48
	initialPrepareWait         = 50 * time.Millisecond
	initialPreparePollInterval = time.Millisecond
)

func (p *Painter) prepare(list *DrawList, textOps []int32) []int32 {
	return p.preparePasses(list, textOps, paintPreparePasses)
}

func (p *Painter) prepareCurrent(list *DrawList, textOps []int32) []int32 {
	return p.preparePasses(list, textOps, paintCurrentPasses)
}

func (p *Painter) preparePasses(list *DrawList, textOps []int32, passes int) []int32 {
	if p == nil || p.ctx == nil || p.ctx.Ren == nil || list == nil {
		return textOps
	}
	textOps = textOps[:0]
	p.prepareVisible = 0
	p.setPaintWindow(list)
	for pass := 0; pass < passes; pass++ {
		p.transform = identityPaintTransform()
		p.transformDepth, p.clipDepth = 0, 0
		cullRect := p.window
		var cullStack [maxPaintDepth]layout.Rect
		for index := range list.Ops {
			op := list.Ops[index]
			applyPaintValues(list, &op)
			visible := true
			if p.cull && p.window.W > 0 && p.window.H > 0 && paintDrawable(op.Kind) {
				visible = paintOpVisible(list, op, transformedHitRect(op.Rect, p.transform), cullRect)
			}
			if pass == 0 && visible || pass == 1 && !visible {
				if op.Kind == DrawText {
					textOps = append(textOps, int32(index))
					if pass == 0 {
						p.prepareVisible++
					}
				} else {
					p.prepareOp(op)
				}
			}
			switch op.Kind {
			case DrawPushTransform:
				p.transformStack[p.transformDepth] = p.transform
				p.transformDepth++
				p.transform = pushPaintTransform(p.transform, op)
			case DrawPopTransform:
				p.transformDepth--
				p.transform = p.transformStack[p.transformDepth]
			case DrawPushClip:
				cullStack[p.clipDepth] = cullRect
				cullRect = intersectPaintRects(cullRect, transformedHitRect(op.Rect, p.transform))
				p.clipDepth++
			case DrawPopClip:
				p.clipDepth--
				cullRect = cullStack[p.clipDepth]
			}
		}
	}
	return textOps
}

// waitForPrepare gives a small screen's first visible frame a bounded chance to finish queued work in parallel.
// Anything still missing is rendered by the synchronous item fallback in Paint.
func (p *Painter) waitForPrepare(list *DrawList, ops []int32, start int) int {
	if p.ctx.Text.worker == nil && p.ctx.Draw.effects.worker == nil {
		return start
	}
	deadline := time.Now().Add(initialPrepareWait)
	for {
		start = p.prepareText(list, ops, start)
		p.ctx.Text.pollTextResults()
		p.ctx.Draw.effects.pollUploads()
		if start >= p.prepareVisible && len(p.ctx.Text.pending) == 0 && len(p.ctx.Draw.effects.pending) == 0 {
			return start
		}
		if !time.Now().Before(deadline) {
			return start
		}
		time.Sleep(initialPreparePollInterval)
		// Each wait round is a new upload/request budget, still bounded by the deadline and the queue caps.
		p.beginRasterFrame()
	}
}

func (p *Painter) prepareOp(op DrawOp) {
	effects := p.ctx.Draw.effects
	switch op.Kind {
	case DrawShadow:
		scale := p.effectScale()
		key, _, _, ok := p.shadowSliceKey(op, scale)
		if ok {
			effects.prepare(&effects.shadows, key, nil)
			return
		}
		key, ok = fullShadowKey(op, scale)
		if ok {
			effects.prepare(&effects.shadows, key, nil)
		}
	case DrawGradient:
		key, ok := makeGradientKey(op, p.effectScale())
		if ok {
			effects.prepare(&effects.gradients, key, op.Gradient)
		}
	}
}

func (p *Painter) prepareText(list *DrawList, ops []int32, start int) int {
	end := min(len(ops), start+maxTextPreparePerFrame)
	for index := start; index < end; index++ {
		if p.ctx.Text.requests >= maxTextRequestsPerFrame {
			return index
		}
		opIndex := ops[index]
		if opIndex < 0 || int(opIndex) >= len(list.Ops) {
			continue
		}
		op := list.Ops[opIndex]
		applyPaintValues(list, &op)
		if op.Kind != DrawText || p.fonts == nil || op.Text < 0 || int(op.Text) >= len(list.Texts) {
			continue
		}
		text := &list.Texts[op.Text]
		face := p.fonts.Face(text.Font, text.Text)
		if face == nil {
			continue
		}
		tint := op.Node >= 0 && int(op.Node) < len(list.values) && list.values[op.Node].Fields&PaintValueText != 0
		p.ctx.Text.preparePaintText(text.Text, paintSDLColor(op.Color), face, text.Font.Weight >= boldFontWeight, tint)
	}
	return end
}
