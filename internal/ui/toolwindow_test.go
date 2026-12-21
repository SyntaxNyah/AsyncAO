package ui

import (
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/platform/host"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// A tool window opens, takes its own events only, draws through its own Ctx and closes by its X.
func TestToolWindow(t *testing.T) {
	var sent []string
	a := settingsApp(t, &sent, `{"name":"document","type":"url","command":["doc"]}`)
	a.d.OpenWindow = host.OpenExtraWindow
	defer a.CloseToolWindows()
	tool, main := &a.tools[toolSettings], a.ctx

	a.BeginToolFrames(frameHarnessDt)
	if tool.win == nil {
		t.Fatal("no window")
	}
	if a.HandleToolEvent(&sdl.MouseWheelEvent{Type: sdl.MOUSEWHEEL, WindowID: tool.id + 1, Y: 1}, tool.id+1) {
		t.Error("took the event of another window")
	}
	if !a.HandleToolEvent(&sdl.MouseWheelEvent{Type: sdl.MOUSEWHEEL, WindowID: tool.id, Y: 1}, tool.id) {
		t.Error("left its own event")
	}
	const reach = int32(1 << 20)
	everywhere := sdl.Rect{X: -reach, Y: -reach, W: 2 * reach, H: 2 * reach}
	if mainTicks, toolTicks := main.Input.WheelIn(everywhere), tool.ctx.Input.WheelIn(everywhere); mainTicks != 0 || toolTicks == 0 {
		t.Errorf("wheel: main %d, tool %d", mainTicks, toolTicks)
	}
	a.DrawToolWindows()
	if a.ctx != main || tool.drawnAt.IsZero() || a.toolWakeCap() != toolAwakeRate {
		t.Error("not drawn, or the main Ctx is gone")
	}
	a.HandleToolEvent(&sdl.WindowEvent{Type: sdl.WINDOWEVENT, Event: sdl.WINDOWEVENT_CLOSE, WindowID: tool.id}, tool.id)
	a.BeginToolFrames(frameHarnessDt)
	if tool.win != nil || tool.isShown || a.toolWakeCap() != 0 {
		t.Error("still open")
	}
}

func TestToolWindowFollowsIdleSetting(t *testing.T) {
	now := time.Now()
	drawn := now.Add(-time.Hour)
	tool := &toolWindow{drawnAt: drawn}
	if tool.isDue(now, toolIdle{isOff: true, mainDrawn: drawn}) {
		t.Error("idle off: a window drew with nothing new and no main frame")
	}
	if !tool.isDue(now, toolIdle{isOff: true, mainDrawn: now}) {
		t.Error("idle off: a window missed a main frame")
	}
	if tool.isDue(now, toolIdle{gap: 2 * time.Hour}) {
		t.Error("idle gap not elapsed: window drew")
	}
	if !tool.isDue(now, toolIdle{gap: time.Minute}) {
		t.Error("idle gap elapsed: window did not draw")
	}
}
