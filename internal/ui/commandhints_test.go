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
		a.sess.Commands = append(a.sess.Commands, courtroom.Command{Name: fmt.Sprintf("c%02d", i)})
	}
	a.ctx.focusID, a.oocInput = "oocmsg", line
	a.cmdHints.panel = sdl.Rect{W: commandHintMinW, H: commandHintRows*commandHintRowH + 2*commandHintPad}
	a.ctx.mouseX, a.ctx.mouseY = -1, -1
	return a
}

func pressHintKey(a *App, key sdl.Keycode, times int) {
	for range times {
		a.ctx.keyPressed = key
		a.handleCommandHints()
	}
}

func TestSwitchedOffHintsLeaveTheKeysAlone(t *testing.T) {
	a := hintApp(t, "/")
	a.d.Prefs.Update(func(s *config.Settings) { s.HideCommandHints = true })
	a.ctx.tabPressed = true
	pressHintKey(a, sdl.K_DOWN, 1)
	if a.updateCommandHints() || !a.ctx.tabPressed || a.ctx.keyPressed != sdl.K_DOWN || a.oocInput != "/" {
		t.Errorf("line %q, tab %v, key %v", a.oocInput, a.ctx.tabPressed, a.ctx.keyPressed)
	}
}

func TestTabTakesTheSelectedCommand(t *testing.T) {
	a := hintApp(t, "/")
	const steps = 12 // past the rows in view
	pressHintKey(a, sdl.K_DOWN, steps)
	pressHintKey(a, sdl.K_UP, 1)
	if h := &a.cmdHints; h.selected < h.top || h.selected >= h.top+h.inView() {
		t.Errorf("the selected row %d is out of view (%d rows from %d)", h.selected, h.inView(), h.top)
	}
	a.ctx.tabPressed = true
	a.handleCommandHints()
	if a.oocInput != "/c11 " || a.ctx.tabPressed || a.ctx.keyPressed != 0 {
		t.Errorf("line %q, tab %v, key %v", a.oocInput, a.ctx.tabPressed, a.ctx.keyPressed)
	}
}

func TestTheWheelReachesEveryCommand(t *testing.T) {
	a := hintApp(t, "/")
	a.handleCommandHints()
	// On the last row in view.
	a.ctx.mouseX, a.ctx.mouseY = commandHintPad+1, commandHintPad+commandHintRows*commandHintRowH-1
	a.ctx.downX, a.ctx.downY = a.ctx.mouseX, a.ctx.mouseY
	for range manyCommands {
		a.ctx.wheelY = -1
		a.handleCommandHints()
	}
	a.ctx.clicked = true
	a.handleCommandHints()
	if a.oocInput != "/c39 " || a.ctx.clicked || a.ctx.wheelY != 0 {
		t.Errorf("line %q, clicked %v, wheel %d", a.oocInput, a.ctx.clicked, a.ctx.wheelY)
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
				a.oocRecallIdx = 0
			}
			pressHintKey(a, sdl.K_UP, 1)
			if a.ctx.keyPressed != sdl.K_UP {
				t.Error("Up must still reach the recall of sent lines")
			}
		})
	}
	a := hintApp(t, "hello")
	a.ctx.tabPressed = true
	a.handleCommandHints()
	if !a.ctx.tabPressed || a.oocInput != "hello" {
		t.Errorf("Tab must move on as always: line %q", a.oocInput)
	}
}
