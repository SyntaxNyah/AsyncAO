package ui

import (
	"fmt"
	"runtime"
	"strconv"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// drawDebugOverlay paints the bounded failure log plus a one-line session health readout over the active screen.
// It answers "what failed?" (the ring) and "is the server misbehaving?" (phase stuck before ready with a rising
// last-packet age). It is opt-in, so its fmt allocations are accepted and never run while the toggle is off.
func (a *App) drawDebugOverlay(w, h int32) {
	c := a.ctx
	const (
		lineH    = 16 // matches the small UI font row height
		panelPad = 4
	)
	lines := a.debugLog
	if len(lines) > debugOverlayLines {
		lines = lines[len(lines)-debugOverlayLines:]
	}
	// Header and lines anchor bottom-left; 55% width leaves the right column readable.
	panelH := int32(len(lines)+3)*lineH + 2*panelPad // 3 header lines (health + diag + cold-load)
	panel := sdl.Rect{X: 0, Y: h - panelH, W: w * 55 / 100, H: panelH}
	c.Draw.Fill(panel, sdl.Color{R: 0, G: 0, B: 0, A: 200})
	y := panel.Y + panelPad
	c.Text.LabelClipped(panel.X+6, y, panel.W-12, a.debugHealthLine(), uikit.ColAccent)
	y += lineH
	c.Text.LabelClipped(panel.X+6, y, panel.W-12, a.debugDiagLine(), uikit.ColAccent)
	y += lineH
	c.Text.LabelClipped(panel.X+6, y, panel.W-12, a.debugColdLoadLine(), uikit.ColAccent)
	y += lineH
	for _, e := range lines {
		c.Text.LabelClipped(panel.X+6, y, panel.W-12, e.text, uikit.ColTextDim)
		y += lineH
	}
}

// debugHealthLine summarizes the live session: handshake phase, announced server software, and the age of the
// last incoming packet.
func (a *App) debugHealthLine() string {
	if a.activeState().sess == nil {
		return "debug · no session (lobby) · log " +
			fmt.Sprintf("%d/%d", len(a.debugLog), debugLogCap)
	}
	age := "none yet"
	if !a.lastPktAt.IsZero() {
		age = fmt.Sprintf("%q %.0fs ago", a.lastPktHdr, time.Since(a.lastPktAt).Seconds())
	}
	software := a.activeState().sess.Software
	if software == "" {
		software = "(unannounced)"
	}
	wire := "fanta"
	if a.activeState().conn != nil && a.activeState().conn.JSONMode() {
		wire = "json"
	}
	return fmt.Sprintf("debug · phase %s · server %s · wire %s · last pkt %s · log %d/%d",
		a.activeState().sess.Phase(), software, wire, age, len(a.debugLog), debugLogCap)
}

// debugDiagLine is the second readout: structural counts that reveal leaks and stuck state (open tabs, area, IC
// play-queue depth, scrollback sizes, goroutine count). Cheap fields only.
func (a *App) debugDiagLine() string {
	area := a.activeState().curArea
	if area == "" {
		area = "—"
	}
	queue := 0
	if a.activeState().room != nil {
		queue = a.activeState().room.QueueLen()
	}
	logs := a.logs()
	return fmt.Sprintf("diag · tabs %d · area %s · queue %d · ic %d · ooc %d · goroutines %d",
		len(a.tabs), area, queue, len(logs.IC()), len(logs.OOC()), runtime.NumGoroutine())
}

// debugColdLoadLine is the cold-load readout: per-stage averages of an uncached asset (network fetch, decode and
// downscale, GPU upload); the largest is the bottleneck. A stage with no samples reads "â€”".
func (a *App) debugColdLoadLine() string {
	fetch, decode := a.d.Client.AvgTTFB(), a.d.Decoder.Stats().AvgDecode
	up := a.d.Store.AvgUpload()
	ms := func(d time.Duration) string {
		if d <= 0 {
			return "—"
		}
		return strconv.FormatFloat(float64(d)/float64(time.Millisecond), 'f', 1, 64) + "ms"
	}
	return "cold-load · fetch " + ms(fetch) + " · decode " + ms(decode) + " · upload " + ms(up) +
		"  (EWMAs; the big one is the bottleneck)"
}
