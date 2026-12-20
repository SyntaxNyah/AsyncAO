package ui

// Perf HUD (F3, any screen): a live frame-time graph plus the 1 Hz sampler's heap, cache, network, frame-phase and
// SDL-call numbers. It is diagnostics, so per-frame allocations here are acceptable.

import (
	"fmt"
	"slices"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/helper/value"
	"github.com/SyntaxNyah/AsyncAO/internal/metrics"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	// perfHUDFrames is the frame-time ring (≈2 s at 60 fps).
	perfHUDFrames = 120
	// perfHUDBarW is one frame's bar width in the graph.
	perfHUDBarW = 2
	// perfHUDGraphH is the graph height; perfHUDScaleMs is the dt that reaches the top, and anything taller clips.
	perfHUDGraphH  = 48
	perfHUDScaleMs = 33.0
	// frameBudgetMs is the 60 fps line drawn across the graph.
	frameBudgetMs         = 16.7
	perfHUDLineH          = 18
	perfHUDFrameLineCount = 5
	perfHUDBasePanelH     = 114
	perfHUDPresentedLines = 1
	perfHUDP50            = 50
	perfHUDP99            = 99
	perfHUDPercent        = 100
)

// frameMS converts a sampled duration to the milliseconds the HUD prints.
func frameMS(d time.Duration) float64 { return float64(d) / float64(time.Millisecond) }

// frameTimingLines formats the sampler window's frame CPU phases and renderer calls for both performance overlays.
func frameTimingLines(s *metrics.Sample) [perfHUDFrameLineCount]string {
	f := s.Frame
	return [perfHUDFrameLineCount]string{
		fmt.Sprintf("frame CPU ms (p50/p99), frames %d", f.Frames),
		fmt.Sprintf("input+update %.2f/%.2f  layout/draw %.2f/%.2f",
			frameMS(f.InputUpdate.P50), frameMS(f.InputUpdate.P99), frameMS(f.LayoutDraw.P50), frameMS(f.LayoutDraw.P99)),
		fmt.Sprintf("SDL submit %.2f/%.2f  present wait %.2f/%.2f",
			frameMS(f.Submit.P50), frameMS(f.Submit.P99), frameMS(f.PresentWait.P50), frameMS(f.PresentWait.P99)),
		fmt.Sprintf("SDL calls/frame %d/%d", f.SDLCalls.P50, f.SDLCalls.P99),
		fmt.Sprintf("missed refreshes %d  vsync fallbacks %d", f.MissedRefreshes, f.VSyncFallbacks),
	}
}

// recordFrameDt feeds the ring (called every Frame with the real dt).
func (a *App) recordFrameDt(dtMs float32) {
	a.frameDts[a.frameDtIdx] = dtMs
	a.frameDtIdx = (a.frameDtIdx + 1) % perfHUDFrames
}

// NotePresentedFrame records the time between completed presents, rather than the CPU time spent building a frame.
func (a *App) NotePresentedFrame(interval time.Duration, refreshRate float64) {
	a.refreshRate = float32(refreshRate)
	if interval <= 0 {
		return
	}
	a.presentedDts[a.presentedDtIdx] = float32(frameMS(interval))
	a.presentedDtIdx = (a.presentedDtIdx + 1) % perfHUDFrames
	a.presentedDtFill = min(a.presentedDtFill+1, perfHUDFrames)
}

func (a *App) presentedFrameStats() (p50, p99 float32) {
	if a.presentedDtFill == 0 {
		return 0, 0
	}
	values := make([]float32, a.presentedDtFill)
	start := a.presentedDtIdx - a.presentedDtFill
	if start < 0 {
		start += perfHUDFrames
	}
	for index := range values {
		values[index] = a.presentedDts[(start+index)%perfHUDFrames]
	}
	slices.Sort(values)
	percentile := func(percent int) float32 {
		index := (len(values)*percent+perfHUDPercent-1)/perfHUDPercent - 1
		return values[index]
	}
	return percentile(perfHUDP50), percentile(perfHUDP99)
}

// drawPerfHUD renders the overlay (top-left, under the tab strip).
func (a *App) drawPerfHUD(w, h int32) {
	c := a.ctx
	const x0, y0 = 8, 30
	graphW := int32(perfHUDFrames * perfHUDBarW)
	panel := sdl.Rect{X: x0 - 4, Y: y0 - 4, W: graphW + 8,
		H: perfHUDGraphH + perfHUDBasePanelH + (perfHUDFrameLineCount+perfHUDPresentedLines)*perfHUDLineH}
	c.Draw.Fill(panel, sdl.Color{R: 0, G: 0, B: 0, A: 200})
	c.Draw.Border(panel, uikit.ColPanelHi)

	// Frame-time graph, oldest to newest left to right: green under the 60 fps budget, amber to 33 ms, red above.
	var sum, worst float32
	for i := 0; i < perfHUDFrames; i++ {
		dt := a.frameDts[(a.frameDtIdx+i)%perfHUDFrames]
		sum += dt
		if dt > worst {
			worst = dt
		}
		hPx := int32(float32(perfHUDGraphH) * dt / perfHUDScaleMs)
		hPx = value.Clamp(hPx, 1, perfHUDGraphH)
		col := uikit.ColTierGreen
		switch {
		case dt > perfHUDScaleMs:
			col = uikit.ColDanger
		case dt > frameBudgetMs:
			col = uikit.ColTierYellow
		}
		c.Draw.Fill(sdl.Rect{X: x0 + int32(i*perfHUDBarW), Y: y0 + perfHUDGraphH - hPx, W: perfHUDBarW, H: hPx}, col)
	}
	// The 60 fps line.
	budgetFrac := float32(frameBudgetMs) / float32(perfHUDScaleMs) // variable: constant conversion would be lossy
	lineY := y0 + perfHUDGraphH - int32(float32(perfHUDGraphH)*budgetFrac)
	c.Draw.Fill(sdl.Rect{X: x0, Y: lineY, W: graphW, H: 1}, uikit.ColTextDim)

	avg := sum / perfHUDFrames
	ty := int32(y0 + perfHUDGraphH + 6)
	fps := float32(0)
	if avg > 0 {
		fps = 1000 / avg
	}
	c.Text.Label(x0, ty, fmt.Sprintf("frame %5.2fms avg (%4.0f fps)  worst %5.1fms", avg, fps, worst), uikit.ColText)
	ty += perfHUDLineH
	c.Text.Label(x0, ty, a.d.GraphicsName, uikit.ColText)
	ty += perfHUDLineH
	p50, p99 := a.presentedFrameStats()
	if a.presentedDtFill > 0 {
		c.Text.Label(x0, ty, fmt.Sprintf("presented ms p50/p99 %.2f/%.2f · refresh %.1f Hz", p50, p99, a.refreshRate), uikit.ColText)
	} else {
		c.Text.Label(x0, ty, "presented ms warming up…", uikit.ColTextDim)
	}
	ty += perfHUDLineH

	// The 1 Hz sampler's numbers (nil before its first tick / in tests).
	if a.d.Profiler != nil {
		if s := a.d.Profiler.Latest(); s != nil {
			heapMiB := float64(s.HeapBytes) / (1 << 20)
			c.Text.Label(x0, ty, fmt.Sprintf("heap %5.1f MiB   gc p99 %s", heapMiB, s.GCPauseP99), uikit.ColText)
			ty += perfHUDLineH
			c.Text.Label(x0, ty, fmt.Sprintf("cache hit %3.0f%%   probes %d   cached 404s %d",
				s.CacheHitRate*100, s.Probes, s.Cached404s), uikit.ColText)
			ty += perfHUDLineH
			if s.Frame.Frames > 0 {
				for _, line := range frameTimingLines(s) {
					c.Text.Label(x0, ty, line, uikit.ColText)
					ty += perfHUDLineH
				}
			} else {
				c.Text.Label(x0, ty, "frame CPU warming up…", uikit.ColTextDim)
				ty += perfHUDLineH
			}
		}
	}
	c.Text.Label(x0, ty, "F3 hides", uikit.ColTextDim)
}
