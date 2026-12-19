package ui

import (
	"fmt"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

const manyCommands = 40

// hintApp has an OOC field in focus on a server with commands c00, c01 and so on, and the help drawn last frame.
func hintApp(t *testing.T, line string) *App {
	t.Helper()
	a := froomApp(t)
	for i := range manyCommands {
		a.activeState().sess.Commands = append(a.activeState().sess.Commands, courtroom.Command{Name: fmt.Sprintf("c%02d", i)})
	}
	a.ctx.Focus.Set(oocBoxFieldID)
	a.draftRef().OOC = line
	a.activeScreen().cmdHints.panel = sdl.Rect{W: commandHintMinW, H: commandHintRows*commandHintRowH + 2*commandHintPad}
	pointAt(a.ctx, -1, -1)
	return a
}

func pressHintKey(a *App, key sdl.Keycode, times int) {
	for range times {
		keyDown(a.ctx, key, 0)
		a.handleCommandHints()
	}
}

func TestSwitchedOffHintsLeaveTheKeysAlone(t *testing.T) {
	a := hintApp(t, "/")
	a.d.Prefs.Update(func(s *config.Settings) { s.HideCommandHints = true })
	keyDown(a.ctx, sdl.K_TAB, 0)
	pressHintKey(a, sdl.K_DOWN, 1)
	if a.updateCommandHints() || !tabPressed(a.ctx) || a.ctx.Input.Key() != sdl.K_DOWN || a.draftRef().OOC != "/" {
		t.Errorf("line %q, tab %v, key %v", a.draftRef().OOC, tabPressed(a.ctx), a.ctx.Input.Key())
	}
}

func TestTabTakesTheSelectedCommand(t *testing.T) {
	a := hintApp(t, "/")
	const steps = 12 // past the rows in view
	pressHintKey(a, sdl.K_DOWN, steps)
	pressHintKey(a, sdl.K_UP, 1)
	if h := &a.activeScreen().cmdHints; h.selected < h.top || h.selected >= h.top+h.inView() {
		t.Errorf("the selected row %d is out of view (%d rows from %d)", h.selected, h.inView(), h.top)
	}
	keyDown(a.ctx, sdl.K_TAB, 0)
	a.handleCommandHints()
	if a.draftRef().OOC != "/c11 " || tabPressed(a.ctx) || a.ctx.Input.Key() != 0 {
		t.Errorf("line %q, tab %v, key %v", a.draftRef().OOC, tabPressed(a.ctx), a.ctx.Input.Key())
	}
}

func TestTheWheelReachesEveryCommand(t *testing.T) {
	a := hintApp(t, "/")
	a.handleCommandHints()
	// On the last row in view.
	pointAt(a.ctx, commandHintPad+1, commandHintPad+commandHintRows*commandHintRowH-1)
	press(a.ctx)
	for range manyCommands {
		a.ctx.Frame.Begin(frameHarnessDt)
		a.ctx.Frame.BeginDraw()
		pointAt(a.ctx, commandHintPad+1, commandHintPad+commandHintRows*commandHintRowH-1)
		wheelBy(a.ctx, -1)
		a.handleCommandHints()
	}
	const logSize = int32(1000)
	logRect := sdl.Rect{W: logSize, H: logSize}
	ticks := a.ctx.Input.WheelIn(logRect)
	click(a.ctx)
	a.handleCommandHints()
	leaked := clickReachesBelow(a.ctx)
	if a.draftRef().OOC != "/c39 " || leaked || ticks != 0 {
		t.Errorf("line %q, click leaked %v, log wheel ticks %d", a.draftRef().OOC, leaked, ticks)
	}
}

func TestHintsLeaveOtherKeysAlone(t *testing.T) {
	for _, tc := range []struct {
		name, line string
		recalling  bool
	}{
		{"no command", "hello", false},
		{"recalling sent lines", "/c", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := hintApp(t, tc.line)
			if tc.recalling {
				a.draftRef().OOC = tc.line
				a.draftRef().SendOOC() // seed the sent ring and reset to a fresh draft
				a.draftRef().OOC = "typing"
				keyDown(a.ctx, sdl.K_UP, 0)
				a.recallOOC() // enter history: command hints must now leave Up/Down to recall
				a.draftRef().OOC = tc.line
			}
			pressHintKey(a, sdl.K_UP, 1)
			if a.ctx.Input.Key() != sdl.K_UP {
				t.Error("Up must still reach the recall of sent lines")
			}
		})
	}
	a := hintApp(t, "hello")
	keyDown(a.ctx, sdl.K_TAB, 0)
	a.handleCommandHints()
	if !tabPressed(a.ctx) || a.draftRef().OOC != "hello" {
		t.Errorf("Tab must move on as always: line %q", a.draftRef().OOC)
	}
}
