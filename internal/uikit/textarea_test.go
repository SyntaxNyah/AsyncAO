package uikit

import (
	"github.com/SyntaxNyah/AsyncAO/internal/text/texttest"
	"strings"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// TestTextAreaScrollBelongsToOneArea: a text area scrolled down by its caret leaves another one drawn from the top, so
// a click on that one's first visible line lands on its first line.
func TestTextAreaScrollBelongsToOneArea(t *testing.T) {
	const (
		areaLines = 40
		areaH     = 60
		areaW     = 200
		gap       = 10
		frame     = time.Millisecond
		inset     = 8 // inside the area's padding, on its first line
	)
	ren, cleanup := newCaptureHarness(t)
	defer cleanup()
	c, err := NewCtx(ren, nil, texttest.New(t))
	if err != nil {
		t.Skipf("kit unavailable: %v", err)
	}
	long := strings.TrimSuffix(strings.Repeat("line\n", areaLines), "\n")
	first := sdl.Rect{X: 0, Y: 0, W: areaW, H: areaH}
	second := sdl.Rect{X: 0, Y: areaH + gap, W: areaW, H: areaH}
	firstVal, secondVal := long, long
	firstID, secondID := ID("first"), ID("second")
	draw := func() {
		c.Frame.BeginDraw()
		firstVal = c.Fields.TextArea(firstID, first, firstVal, "")
		secondVal = c.Fields.TextArea(secondID, second, secondVal, "")
		c.Frame.Finish()
	}

	c.Frame.Begin(frame)
	c.Focus.Request(firstID) // the caret goes to the end, scrolling the first area down
	draw()
	draw()

	x, y := second.X+inset, second.Y+inset
	c.Frame.Begin(frame)
	c.Input.HandleEvent(&sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONDOWN, Button: sdl.BUTTON_LEFT, X: x, Y: y})
	draw()
	c.Frame.Begin(frame)
	c.Input.HandleEvent(&sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONUP, Button: sdl.BUTTON_LEFT, X: x, Y: y})
	draw()
	c.Frame.Begin(frame)
	c.Input.HandleEvent(&sdl.KeyboardEvent{Type: sdl.KEYDOWN, Keysym: sdl.Keysym{Sym: sdl.K_RETURN}})
	draw()

	if !strings.HasPrefix(secondVal, "\n") {
		t.Fatalf("Enter after a click on the second area's top line must break its first line; the newline went to rune %d",
			strings.Index(secondVal, "\n\n"))
	}
	if firstVal != long {
		t.Fatal("the first area must be left unchanged")
	}
}
