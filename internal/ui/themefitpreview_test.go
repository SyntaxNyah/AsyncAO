package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// TestThemeFitPreviewHintOnlyWithADesign: a theme without courtroom_design.ini shows its notice alone, not the
// drag-to-pan hint on top of it (#153).
func TestThemeFitPreviewHintOnlyWithADesign(t *testing.T) {
	const (
		boxW, boxH = 560, 340
		// hintBand is the box's top rows, above where the no-design notice starts and where the hint draws.
		hintBand = 7
		// noticeInset is where the no-design notice starts inside the box.
		noticeInset = 8
	)
	a, cleanup := stageThemedCourtroom(t)
	defer cleanup()
	box := sdl.Rect{W: boxW, H: boxH}
	band := sdl.Rect{X: box.X + 1, Y: box.Y + 1, W: box.W - 2, H: hintBand}
	notice := sdl.Rect{X: box.X + noticeInset, Y: box.Y + noticeInset, W: box.W - 2*noticeInset, H: uikit.UIFontSize}
	clearAndDraw := func() []byte {
		_ = a.ctx.Ren.SetDrawColor(0, 0, 0, 255)
		_ = a.ctx.Ren.Clear()
		a.drawThemeFitPreview(box)
		return readRegion(t, a.ctx.Ren, band)
	}

	delete(a.themeRects, ao2CanvasKey)
	noDesign := clearAndDraw()
	if blankRegion(readRegion(t, a.ctx.Ren, notice)) {
		t.Fatal("no notice for a theme without a design")
	}
	if !blankRegion(noDesign) {
		t.Error("the drag-to-pan hint is drawn over the no-design notice")
	}

	a.themeRects[ao2CanvasKey] = a.themeRectsOrig[ao2CanvasKey]
	if blankRegion(clearAndDraw()) {
		t.Error("the drag-to-pan hint is missing for a theme with a design")
	}
}

// blankRegion reports every pixel of an RGBA readback black.
func blankRegion(pix []byte) bool {
	const rgba = 4
	for i := 0; i < len(pix); i += rgba {
		if pix[i] != 0 || pix[i+1] != 0 || pix[i+2] != 0 {
			return false
		}
	}
	return true
}
