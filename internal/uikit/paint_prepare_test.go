package uikit

import (
	"fmt"
	"runtime"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
	"golang.org/x/image/font/gofont/goregular"
)

const (
	prepareTestLabelCount      = 48
	prepareTestAsyncWait       = 5 * time.Second
	textRasterTestLabels       = 64
	textRasterTestSizeVariants = 10
)

func TestAsyncRasterWorkerPaintsLabel(t *testing.T) {
	c := drawnCtx(t)
	worker := newAsyncRasterWorker()
	defer worker.close()
	c.SetRasterWorker(worker)
	list := &DrawList{
		Ops:   []DrawOp{{Kind: DrawText, Node: -1, Text: 0, Rect: layout.Rect{W: 100, H: 20}, Color: style.Color{R: alphaOpaque, G: alphaOpaque, B: alphaOpaque, A: alphaOpaque}}},
		Texts: []PaintText{{Text: "async label", Font: style.FontKey{Size: 16}}}, window: layout.Rect{W: 100, H: 20},
	}
	painter := NewPainter(c, nil, fontSourceFunc(func(_ style.FontKey, text string) *ttf.Font { return c.Fonts.ChromeFaceFor(text) }))
	deadline := time.Now().Add(prepareTestAsyncWait)
	for len(c.Text.textCache) == 0 && time.Now().Before(deadline) {
		painter.Paint(list)
		time.Sleep(time.Millisecond)
	}
	if len(c.Text.textCache) == 0 {
		t.Fatalf("async label did not arrive: pending=%d requests=%d results=%d", len(c.Text.pending), len(worker.requests), len(worker.text))
	}
}

type waitingRasterWorker struct{}

func (waitingRasterWorker) QueueEffect(EffectRequest) bool   { return true }
func (waitingRasterWorker) TakeEffect() (EffectResult, bool) { return EffectResult{}, false }
func (waitingRasterWorker) QueueText(TextRequest) bool       { return true }
func (waitingRasterWorker) TakeText() (TextResult, bool)     { return TextResult{}, false }

func TestScreenPaintDoesNotShowMissingTextBare(t *testing.T) {
	c := drawnCtx(t)
	c.SetRasterWorker(waitingRasterWorker{})
	instance := &ScreenInstance{prepareNeeded: true, prepareWait: true}
	instance.draw.Ops = []DrawOp{{Kind: DrawText, Node: -1, Text: 0, Rect: layout.Rect{W: 100, H: 20}, Color: style.Color{R: alphaOpaque, G: alphaOpaque, B: alphaOpaque, A: alphaOpaque}}}
	instance.draw.Texts = []PaintText{{Text: "ready on the first frame", Font: style.FontKey{Size: 16}}}
	instance.draw.window = layout.Rect{W: 100, H: 20}
	painter := NewPainter(c, nil, fontSourceFunc(func(_ style.FontKey, text string) *ttf.Font { return c.Fonts.ChromeFaceFor(text) }))
	instance.Paint(painter)
	if len(c.Text.textCache) == 0 {
		t.Fatal("the screen presented a label without rasterizing its missing text")
	}
}

func TestScreenPaintDoesNotShowMissingShadowBare(t *testing.T) {
	const (
		shadowSize   = 64
		shadowRadius = 6
		shadowBlur   = 8
		shadowSpread = 1
	)
	c := drawnCtx(t)
	c.SetRasterWorker(waitingRasterWorker{})
	instance := &ScreenInstance{prepareNeeded: true, prepareWait: true}
	instance.draw.Ops = []DrawOp{{Kind: DrawShadow, Node: -1, Rect: layout.Rect{W: shadowSize, H: shadowSize}, Radius: shadowRadius, Blur: shadowBlur, Spread: shadowSpread, Color: style.Color{A: alphaOpaque}}}
	instance.draw.window = layout.Rect{W: 100, H: 100}
	painter := NewPainter(c, nil, nil)
	instance.Paint(painter)
	if len(c.Draw.effects.shadows.entries) == 0 {
		t.Fatal("the screen presented a box without rasterizing its missing shadow")
	}
}

func TestScreenPaintKeepsLaterMissingTextAsync(t *testing.T) {
	const (
		labelW        = 100
		labelH        = 20
		labelFontSize = 16
	)
	c := drawnCtx(t)
	c.SetRasterWorker(waitingRasterWorker{})
	instance := &ScreenInstance{prepareNeeded: true}
	instance.draw.Ops = []DrawOp{{Kind: DrawText, Node: -1, Text: 0, Rect: layout.Rect{W: labelW, H: labelH}, Color: style.Color{R: alphaOpaque, G: alphaOpaque, B: alphaOpaque, A: alphaOpaque}}}
	instance.draw.Texts = []PaintText{{Text: "later label", Font: style.FontKey{Size: labelFontSize}}}
	instance.draw.window = layout.Rect{W: labelW, H: labelH}
	painter := NewPainter(c, nil, fontSourceFunc(func(_ style.FontKey, text string) *ttf.Font { return c.Fonts.ChromeFaceFor(text) }))
	instance.Paint(painter)
	if len(c.Text.textCache) != 0 {
		t.Fatal("a later scroll frame rasterized missing text on the render thread")
	}
	if len(c.Text.pending) != 1 || painter.Missing != 1 {
		t.Fatalf("pending = %d, missing = %d, want one queued label", len(c.Text.pending), painter.Missing)
	}
}

func TestScreenPaintSkipsSyncRasterForLargeItem(t *testing.T) {
	const (
		largeItemSize = 1000
		largeFontSize = 16
	)
	c := drawnCtx(t)
	c.SetRasterWorker(waitingRasterWorker{})
	instance := &ScreenInstance{prepareNeeded: true, prepareWait: true}
	instance.draw.Ops = []DrawOp{{Kind: DrawText, Node: -1, Text: 0, Rect: layout.Rect{W: largeItemSize, H: largeItemSize}, Color: style.Color{R: alphaOpaque, G: alphaOpaque, B: alphaOpaque, A: alphaOpaque}}}
	instance.draw.Texts = []PaintText{{Text: "large label", Font: style.FontKey{Size: largeFontSize}}}
	instance.draw.window = layout.Rect{W: largeItemSize, H: largeItemSize}
	painter := NewPainter(c, nil, fontSourceFunc(func(_ style.FontKey, text string) *ttf.Font { return c.Fonts.ChromeFaceFor(text) }))
	instance.Paint(painter)
	if len(c.Text.textCache) != 0 {
		t.Fatal("an over-budget item used the synchronous first-frame fallback")
	}
}

func TestPrepareTextDoesNotSkipRequestBudgetRemainder(t *testing.T) {
	c := drawnCtx(t)
	instance := &ScreenInstance{prepareText: make([]int32, prepareTestLabelCount)}
	instance.draw.window = layout.Rect{W: 200, H: prepareTestLabelCount * 20}
	for index := 0; index < prepareTestLabelCount; index++ {
		instance.prepareText[index] = int32(index)
		instance.draw.Ops = append(instance.draw.Ops, DrawOp{Kind: DrawText, Node: -1, Text: int32(index), Rect: layout.Rect{Y: float32(index * 20), W: 180, H: 20}, Color: style.Color{R: alphaOpaque, G: alphaOpaque, B: alphaOpaque, A: alphaOpaque}})
		instance.draw.Texts = append(instance.draw.Texts, PaintText{Text: fmt.Sprintf("label-%d", index), Font: style.FontKey{Size: 16}})
	}
	painter := NewPainter(c, nil, fontSourceFunc(func(_ style.FontKey, text string) *ttf.Font {
		return c.Fonts.ChromeFaceFor(text)
	}))
	painter.cull = false
	for frame := 0; frame < prepareTestLabelCount && instance.Preparing(c); frame++ {
		instance.Paint(painter)
	}
	if instance.Preparing(c) {
		t.Fatal("text preparation did not finish")
	}
	if len(c.Text.textCache) != prepareTestLabelCount {
		t.Fatalf("cached labels = %d, want %d", len(c.Text.textCache), prepareTestLabelCount)
	}
}

func TestTextRasterizerCapsOpenFaces(t *testing.T) {
	if err := ttf.Init(); err != nil {
		t.Skipf("SDL_ttf unavailable: %v", err)
	}
	defer ttf.Quit()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rasterizer := NewTextRasterizer()
	defer rasterizer.Close()
	fonts := [][]byte{goregular.TTF, dyslexicFace(t)}
	color := sdl.Color{R: alphaOpaque, G: alphaOpaque, B: alphaOpaque, A: alphaOpaque}
	for index := 0; index < textRasterTestLabels; index++ {
		request := TextRequest{
			key: textKey{text: fmt.Sprintf("label-%d", index)}, color: color,
			primary: textRasterFont{data: fonts[index%len(fonts)], size: UIFontSize + index%textRasterTestSizeVariants, style: ttf.STYLE_NORMAL},
			devPct:  DefaultScalePct, generation: 1,
		}
		result := rasterizer.RasterText(request)
		if !result.ok {
			result.Release()
			t.Fatalf("label %d did not rasterize", index)
		}
		result.Release()
		if count := len(rasterizer.faces); count > maxTextRasterFaces {
			t.Fatalf("open faces = %d, cap %d", count, maxTextRasterFaces)
		}
	}
	if count := len(rasterizer.faces); count != maxTextRasterFaces {
		t.Fatalf("open faces after evictions = %d, want cap %d", count, maxTextRasterFaces)
	}
}
