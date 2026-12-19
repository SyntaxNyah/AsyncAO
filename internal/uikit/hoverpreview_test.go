package uikit

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// TestHoverPreviewToggleGatesOnlyDwell pins the playtest regression: turning
// hover-previews OFF must disable ONLY the dwell pop-up — an explicit
// right-click on a trigger still opens the preview.
func TestHoverPreviewToggleGatesOnlyDwell(t *testing.T) {
	trigger := sdl.Rect{X: 10, Y: 10, W: 50, H: 50}
	c := NewBareCtx(nil, nil)
	c.Input.mouseX, c.Input.mouseY = 20, 20
	c.Tips.SetHoverPreview(false, 0) // previews toggle OFF

	if c.Tips.HoverPreview(ID("emote:a"), trigger) {
		t.Fatal("hover with the toggle off must never open a preview")
	}
	rightClick(c)
	if !c.Tips.HoverPreview(ID("emote:a"), trigger) {
		t.Fatal("right-click must open the preview even with the toggle off")
	}
	if c.Tips.hoverID != ID("emote:a") {
		t.Fatal("the right-click open must register the trigger (close-on-leave contract)")
	}
	// Subsequent frames (no right-click) keep the trigger alive while hovered…
	c.Input.TakeRightClick()
	if c.Tips.HoverPreview(ID("emote:a"), trigger) {
		t.Fatal("no dwell may start while the toggle is off")
	}
	if c.Tips.hoverID != ID("emote:a") {
		t.Fatal("an open right-click preview's trigger must stay registered while hovered")
	}
	// …and clear the moment the cursor leaves the trigger.
	pointAt(c, 500, 500)
	if c.Tips.HoverPreview(ID("emote:a"), trigger) {
		t.Fatal("off-trigger must not preview")
	}
	if hoverArmed(c) {
		t.Fatal("leaving the trigger must clear its id")
	}

	// Toggle ON: the dwell path arms (first frame registers, no instant open).
	c.Tips.SetHoverPreview(true, 0)
	pointAt(c, 20, 20)
	if c.Tips.HoverPreview(ID("emote:a"), trigger) {
		t.Fatal("the first hovered frame only arms the dwell")
	}
	if !c.Tips.HoverPreview(ID("emote:a"), trigger) {
		t.Fatal("with a zero dwell, the second frame must open")
	}
}
