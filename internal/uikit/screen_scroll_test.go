package uikit

import (
	"strconv"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
)

const (
	scrollTestBoxW       = 200
	scrollTestBoxH       = 100
	scrollTestContentW   = 100
	scrollTestTallH      = 300
	scrollTestShortH     = 50
	scrollTestSmoothHalf = 60 * time.Millisecond
	scrollTestDragY      = 40
	scrollTestTrackInset = 5
)

const scrollTestMarkup = `<screen name="about"><div id="scroll"><div id="content"></div></div></screen>`

func newScrollTestHarness(t *testing.T, overflow, extra string, contentH int, contentW string) *screenHarness {
	t.Helper()
	css := `#scroll { width: ` + strconv.Itoa(scrollTestBoxW) + `px; height: ` + strconv.Itoa(scrollTestBoxH) +
		`px; overflow: ` + overflow + `; background: #ffffff; ` + extra + ` }
		#content { width: ` + contentW + `; height: ` + strconv.Itoa(contentH) + `px; background: #ffffff; }`
	return newScreenHarness(t, scrollTestMarkup, css, nil, paintMeasurer{})
}

func scrollTestContentRect(h *screenHarness) sdl.Rect {
	rect, ok := h.instance.RectForID("content")
	if !ok {
		panic("scroll content missing")
	}
	return rect
}

func scrollTestBars(h *screenHarness) []DrawOp {
	var bars []DrawOp
	for _, op := range h.instance.draw.Ops {
		if op.Kind == DrawScrollbar {
			bars = append(bars, op)
		}
	}
	return bars
}

func scrollTestPointer(h *screenHarness, x, y int32) {
	h.instance.HandleEvent(h.ctx, &sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: x, Y: y})
}

func scrollTestWheel(h *screenHarness, event *sdl.MouseWheelEvent) {
	h.ctx.Frame.Begin(frameHarnessDt)
	scrollTestPointer(h, scrollTestBoxW/2, scrollTestBoxH/2)
	h.instance.HandleEvent(h.ctx, event)
}

func scrollTestKey(h *screenHarness, key sdl.Keycode) {
	h.ctx.Frame.Begin(frameHarnessDt)
	scrollTestPointer(h, scrollTestBoxW/2, scrollTestBoxH/2)
	h.instance.HandleEvent(h.ctx, &sdl.KeyboardEvent{Type: sdl.KEYDOWN, Keysym: sdl.Keysym{Sym: key}})
}

func scrollTestAdvance(h *screenHarness, now time.Time) {
	h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(now))
}

func TestScrollbarOverflowModes(t *testing.T) {
	tests := []struct {
		name     string
		overflow string
		height   int
		wantBars int
	}{
		{name: "auto fits", overflow: "auto", height: scrollTestShortH, wantBars: 0},
		{name: "auto overflows", overflow: "auto", height: scrollTestTallH, wantBars: 1},
		{name: "scroll always", overflow: "scroll", height: scrollTestShortH, wantBars: 2},
		{name: "hidden never", overflow: "hidden", height: scrollTestTallH, wantBars: 0},
		{name: "clip never", overflow: "clip", height: scrollTestTallH, wantBars: 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h := newScrollTestHarness(t, test.overflow, "", test.height, strconv.Itoa(scrollTestContentW)+"px")
			if got := len(scrollTestBars(h)); got != test.wantBars {
				t.Fatalf("scrollbar ops = %d, want %d", got, test.wantBars)
			}
		})
	}
}

func TestScrollOverflowInputModes(t *testing.T) {
	for _, test := range []struct {
		name         string
		overflow     string
		height       int
		wantConsumed bool
	}{
		{name: "auto fits falls through", overflow: "auto", height: scrollTestShortH},
		{name: "hidden does not wheel", overflow: "hidden", height: scrollTestTallH},
		{name: "clip does not wheel", overflow: "clip", height: scrollTestTallH},
		{name: "scroll consumes at clamp", overflow: "scroll", height: scrollTestShortH, wantConsumed: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			h := newScrollTestHarness(t, test.overflow, "", test.height, strconv.Itoa(scrollTestContentW)+"px")
			h.ctx.Frame.Begin(frameHarnessDt)
			scrollTestPointer(h, scrollTestBoxW/2, scrollTestBoxH/2)
			consumed := h.instance.HandleEvent(h.ctx, &sdl.MouseWheelEvent{Type: sdl.MOUSEWHEEL, Y: -1})
			if consumed != test.wantConsumed {
				t.Fatalf("wheel consumed = %v, want %v", consumed, test.wantConsumed)
			}
			if test.overflow == "clip" {
				h.instance.SetScroll("scroll", layout.Point{Y: scrollTestBoxH})
				if got := scrollTestContentRect(h).Y; got != 0 {
					t.Fatalf("clip programmatic content Y = %d, want top", got)
				}
			}
		})
	}
}

func TestScrollbarGutterAndWidthReserveContent(t *testing.T) {
	tests := []struct {
		name     string
		extra    string
		height   int
		wantW    int32
		wantBars int
	}{
		{name: "auto no gutter", height: scrollTestShortH, wantW: scrollTestBoxW},
		{name: "stable gutter", extra: "scrollbar-gutter: stable;", height: scrollTestShortH, wantW: scrollTestBoxW - ScrollBarW},
		{name: "thin stable gutter", extra: "scrollbar-gutter: stable; scrollbar-width: thin;", height: scrollTestShortH, wantW: scrollTestBoxW - layout.ScrollbarThinWidthPx},
		{name: "none removes lane", extra: "scrollbar-width: none;", height: scrollTestTallH, wantW: scrollTestBoxW, wantBars: 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h := newScrollTestHarness(t, "auto", test.extra, test.height, "100%")
			if got := scrollTestContentRect(h).W; got != test.wantW {
				t.Errorf("content width = %d, want %d", got, test.wantW)
			}
			if got := len(scrollTestBars(h)); got != test.wantBars {
				t.Errorf("scrollbar ops = %d, want %d", got, test.wantBars)
			}
		})
	}
}

func TestSmoothScrollReachesExactTarget(t *testing.T) {
	h := newScrollTestHarness(t, "auto", "", scrollTestTallH, strconv.Itoa(scrollTestContentW)+"px")
	start := time.Unix(10, 0)
	scrollTestAdvance(h, start)
	scrollTestWheel(h, &sdl.MouseWheelEvent{Type: sdl.MOUSEWHEEL, Y: -1})
	scrollTestAdvance(h, start.Add(scrollTestSmoothHalf))
	if got := scrollTestContentRect(h).Y; got >= 0 || got <= -ScrollStepPx {
		t.Fatalf("mid-scroll content Y = %d, want an intermediate offset", got)
	}
	scrollTestAdvance(h, start.Add(SmoothScrollDuration))
	if got := scrollTestContentRect(h).Y; got != -ScrollStepPx {
		t.Fatalf("settled content Y = %d, want %d", got, -ScrollStepPx)
	}
}

func TestPreciseScrollUsesExactPixelsWithoutAnimation(t *testing.T) {
	h := newScrollTestHarness(t, "auto", "", scrollTestTallH, strconv.Itoa(scrollTestContentW)+"px")
	start := time.Unix(10, 0)
	scrollTestAdvance(h, start)
	scrollTestWheel(h, &sdl.MouseWheelEvent{Type: sdl.MOUSEWHEEL, PreciseY: -0.25})
	if got := scrollTestContentRect(h).Y; got != -ScrollStepPx/4 {
		t.Fatalf("precise content Y = %d, want %d", got, -ScrollStepPx/4)
	}
	scrollTestAdvance(h, start.Add(scrollTestSmoothHalf))
	if got := scrollTestContentRect(h).Y; got != -ScrollStepPx/4 {
		t.Fatalf("precise scroll animated to %d", got)
	}
}

func TestScrollbarThumbDragMapsToOffset(t *testing.T) {
	h := newScrollTestHarness(t, "auto", "", scrollTestTallH, strconv.Itoa(scrollTestContentW)+"px")
	bars := scrollTestBars(h)
	if len(bars) != 1 {
		t.Fatalf("scrollbars = %d, want one", len(bars))
	}
	track := bars[0].Rect
	x := int32(track.X + track.W/2)
	y := int32(track.Y + scrollTestTrackInset)
	scrollTestPointer(h, x, y)
	h.instance.HandleEvent(h.ctx, &sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONDOWN, Button: sdl.BUTTON_LEFT, X: x, Y: y})
	scrollTestPointer(h, x, y+scrollTestDragY)
	h.instance.HandleEvent(h.ctx, &sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONUP, Button: sdl.BUTTON_LEFT, X: x, Y: y + scrollTestDragY})
	thumbH := track.H * scrollTestBoxH / scrollTestTallH
	span := track.H - thumbH
	want := float32(scrollTestDragY) * (scrollTestTallH - scrollTestBoxH) / span
	if got := -float32(scrollTestContentRect(h).Y); got < want-1 || got > want+1 {
		t.Fatalf("drag offset = %v, want %v (thumb %v, span %v)", got, want, thumbH, span)
	}
}

func TestScrollbarTrackClickPages(t *testing.T) {
	h := newScrollTestHarness(t, "auto", "", scrollTestTallH, strconv.Itoa(scrollTestContentW)+"px")
	start := time.Unix(10, 0)
	scrollTestAdvance(h, start)
	track := scrollTestBars(h)[0].Rect
	x := int32(track.X + track.W/2)
	y := int32(track.Y + track.H - scrollTestTrackInset)
	scrollTestPointer(h, x, y)
	h.instance.HandleEvent(h.ctx, &sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONDOWN, Button: sdl.BUTTON_LEFT, X: x, Y: y})
	scrollTestAdvance(h, start.Add(SmoothScrollDuration))
	h.instance.HandleEvent(h.ctx, &sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONUP, Button: sdl.BUTTON_LEFT, X: x, Y: y})
	if got := scrollTestContentRect(h).Y; got != -scrollTestBoxH {
		t.Fatalf("track page content Y = %d, want %d", got, -scrollTestBoxH)
	}
}

func TestScrollbarHoverHighlightsThumb(t *testing.T) {
	h := newScrollTestHarness(t, "auto", "", scrollTestTallH, strconv.Itoa(scrollTestContentW)+"px")
	h.ctx = drawnCtx(t)
	scrollTestAdvance(h, time.Unix(10, 0))
	bars := scrollTestBars(h)
	if len(bars) != 1 {
		t.Fatalf("scrollbars = %d, want one", len(bars))
	}
	track := bars[0].Rect
	x := int32(track.X + track.W/2)
	y := int32(track.Y + scrollTestTrackInset)
	painter := NewPainter(h.ctx, nil, nil)
	paint := func() [paintTestBytesPerPixel]byte {
		_ = h.ctx.Ren.SetDrawColor(0, 0, 0, alphaOpaque)
		_ = h.ctx.Ren.Clear()
		h.instance.Paint(painter)
		return readPaintPixel(t, h.ctx.Ren, x, y)
	}
	pointAt(h.ctx, -1, -1)
	idle := paint()
	pointAt(h.ctx, x, y)
	hover := paint()
	if hover == idle {
		t.Fatal("scrollbar thumb pixel did not change on hover")
	}
}

func TestSetScrollHonorsScrollBehavior(t *testing.T) {
	for _, test := range []struct {
		name   string
		css    string
		smooth bool
	}{
		{name: "auto", css: "scroll-behavior: auto;"},
		{name: "smooth", css: "scroll-behavior: smooth;", smooth: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			h := newScrollTestHarness(t, "auto", test.css, scrollTestTallH, strconv.Itoa(scrollTestContentW)+"px")
			start := time.Unix(10, 0)
			scrollTestAdvance(h, start)
			if !h.instance.SetScroll("scroll", layout.Point{Y: scrollTestBoxH}) {
				t.Fatal("scroll element missing")
			}
			if !test.smooth {
				if got := scrollTestContentRect(h).Y; got != -scrollTestBoxH {
					t.Fatalf("auto scroll content Y = %d, want %d", got, -scrollTestBoxH)
				}
				return
			}
			if got := scrollTestContentRect(h).Y; got != 0 {
				t.Fatalf("smooth scroll jumped to %d", got)
			}
			scrollTestAdvance(h, start.Add(SmoothScrollDuration))
			if got := scrollTestContentRect(h).Y; got != -scrollTestBoxH {
				t.Fatalf("smooth programmatic content Y = %d, want %d", got, -scrollTestBoxH)
			}
		})
	}
}

func TestScrollKeyboard(t *testing.T) {
	h := newScrollTestHarness(t, "auto", "", scrollTestTallH, strconv.Itoa(scrollTestContentW)+"px")
	start := time.Unix(10, 0)
	scrollTestAdvance(h, start)
	scrollTestKey(h, sdl.K_PAGEDOWN)
	scrollTestAdvance(h, start.Add(SmoothScrollDuration))
	if got := scrollTestContentRect(h).Y; got != -scrollTestBoxH {
		t.Fatalf("PageDown content Y = %d, want %d", got, -scrollTestBoxH)
	}
	scrollTestKey(h, sdl.K_HOME)
	scrollTestAdvance(h, start.Add(2*SmoothScrollDuration))
	if got := scrollTestContentRect(h).Y; got != 0 {
		t.Fatalf("Home content Y = %d, want top", got)
	}
	scrollTestKey(h, sdl.K_END)
	scrollTestAdvance(h, start.Add(3*SmoothScrollDuration))
	if got := scrollTestContentRect(h).Y; got != scrollTestBoxH-scrollTestTallH {
		t.Fatalf("End content Y = %d, want bottom", got)
	}
}
