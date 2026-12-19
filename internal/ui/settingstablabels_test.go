package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
)

// TestTabLabelSettingsButtonsAndPreview drives the real Settings section: each segment button flips its own preference
// and the preview chip underneath is drawn from the shortened label.
func TestTabLabelSettingsButtonsAndPreview(t *testing.T) {
	ren, cleanup := newCaptureHarness(t)
	defer cleanup()
	ctx, err := NewCtx(ren, nil)
	if err != nil {
		t.Skipf("Ctx unavailable: %v", err)
	}
	defer ctx.Destroy()

	a := newTestApp(t, fullTestApp, nil)
	a.ctx = ctx
	a.formX = 20
	a.formW = 520
	const sectionY = int32(30)
	// The toggle row sits under the section header and its description line.
	rowY := sectionY + settCardGap + settCardTopPad + settSectionMid + settSectionBot + tabLabelDescH
	rects := a.tabLabelButtonRects(rowY, config.ParseTabLabelOrder(a.d.Prefs.Load().TabLabelOrder))

	ctx.purgeTextCache()
	a.drawTabLabelSettings(sectionY)
	if !textCacheHasLabel(ctx, "Server · Phoenix · Lobby") {
		t.Error("preview with every segment on did not draw the full tab label")
	}

	clickSegment := func(i int) {
		t.Helper()
		clickAt(ctx, rects[i].X+rects[i].W/2, rects[i].Y+rects[i].H/2)
		ctx.purgeTextCache()
		a.drawTabLabelSettings(sectionY)
		ctx.clicked = false
	}

	// Character off: the preference flips and the preview drops Phoenix.
	clickSegment(1)
	if a.d.Prefs.Load().TabLabelCharacter {
		t.Error("clicking Character did not turn that segment off")
	}
	if !textCacheHasLabel(ctx, "Server · Lobby") {
		t.Error("preview after turning Character off did not draw Server · Lobby")
	}
	if textCacheHasLabel(ctx, "Server · Phoenix · Lobby") {
		t.Error("preview still drew the character segment after it was turned off")
	}

	// Server off: only the area remains.
	clickSegment(0)
	if a.d.Prefs.Load().TabLabelServer {
		t.Error("clicking Server name did not turn that segment off")
	}
	if !textCacheHasLabel(ctx, "Lobby") {
		t.Error("preview with only Area on did not draw Lobby")
	}

	// Area off too: the fallback label keeps the preview chip non-empty.
	clickSegment(2)
	if a.d.Prefs.Load().TabLabelArea {
		t.Error("clicking Area did not turn that segment off")
	}
	if !textCacheHasLabel(ctx, "tab") {
		t.Error("preview with every segment off did not draw the fallback label")
	}

	// A second click turns the segment back on; the others stay off.
	clickSegment(2)
	if !a.d.Prefs.Load().TabLabelArea {
		t.Error("clicking Area again did not turn that segment back on")
	}
	if a.d.Prefs.Load().TabLabelServer || a.d.Prefs.Load().TabLabelCharacter {
		t.Error("turning Area back on also changed another segment")
	}
	if !textCacheHasLabel(ctx, "Lobby") {
		t.Error("preview after turning Area back on did not draw Lobby")
	}
}

// TestTabLabelSettingsDragReorderAndDelimiter drives a real press-drag-release on the segment row and an edit of the
// delimiter field: the order and delimiter save, the preview follows both, and a drag release does not also toggle.
func TestTabLabelSettingsDragReorderAndDelimiter(t *testing.T) {
	ren, cleanup := newCaptureHarness(t)
	defer cleanup()
	ctx, err := NewCtx(ren, nil)
	if err != nil {
		t.Skipf("Ctx unavailable: %v", err)
	}
	defer ctx.Destroy()
	t.Cleanup(func() {
		settings.tabLabelDragActive, settings.tabLabelDragging = false, false
	})

	a := newTestApp(t, fullTestApp, nil)
	a.ctx = ctx
	a.formX = 20
	a.formW = 520
	const sectionY = int32(30)
	rowY := sectionY + settCardGap + settCardTopPad + settSectionMid + settSectionBot + tabLabelDescH
	rects := a.tabLabelButtonRects(rowY, config.ParseTabLabelOrder(a.d.Prefs.Load().TabLabelOrder))

	// Press on Server name, drag past the right edge, release: the order moves Server name to the end.
	ctx.mouseX, ctx.mouseY = rects[0].X+rects[0].W/2, rects[0].Y+rects[0].H/2
	ctx.downX, ctx.downY = ctx.mouseX, ctx.mouseY
	ctx.mouseDown, ctx.prevMouseDown = true, false
	a.drawTabLabelSettings(sectionY)
	if !settings.tabLabelDragActive {
		t.Fatal("pressing a segment button did not arm the reorder drag")
	}
	ctx.prevMouseDown = true
	ctx.mouseX, ctx.mouseY = a.formX+a.formW-1, rowY
	ctx.purgeTextCache()
	a.drawTabLabelSettings(sectionY)
	if got := a.d.Prefs.Load().TabLabelOrder; got != "character,area,server" {
		t.Fatalf("order after drag = %q, want character,area,server", got)
	}
	if !textCacheHasLabel(ctx, "Phoenix · Lobby · Server") {
		t.Error("preview after reorder did not draw Phoenix · Lobby · Server")
	}
	ctx.mouseDown, ctx.prevMouseDown, ctx.clicked = false, true, true
	ctx.purgeTextCache()
	a.drawTabLabelSettings(sectionY)
	if got := a.d.Prefs.Load().TabLabelOrder; got != "character,area,server" {
		t.Errorf("order after release = %q, want the drag result kept", got)
	}
	if !a.d.Prefs.Load().TabLabelServer || !a.d.Prefs.Load().TabLabelCharacter || !a.d.Prefs.Load().TabLabelArea {
		t.Error("releasing a reorder drag also toggled a segment")
	}
	if settings.tabLabelDragActive || settings.tabLabelDragging {
		t.Error("drag state stayed armed after release")
	}

	// The delimiter field writes through to prefs and the preview uses it with the new order.
	ctx.mouseX, ctx.mouseY = -1000, -1000
	ctx.mouseDown, ctx.prevMouseDown, ctx.clicked = false, false, false
	ctx.focusID = tabLabelDelimiterFieldID
	a.drawTabLabelSettings(sectionY) // focus frame: the field seeds its caret and selection state
	ctx.selAnchor, ctx.caret = 0, 999
	ctx.typed = " | "
	ctx.purgeTextCache()
	a.drawTabLabelSettings(sectionY)
	ctx.typed = ""
	if got := a.d.Prefs.Load().TabLabelDelimiter; got != " | " {
		t.Fatalf("delimiter after typing = %q, want %q", got, " | ")
	}
	if !textCacheHasLabel(ctx, "Phoenix | Lobby | Server") {
		t.Error("preview after delimiter edit did not draw Phoenix | Lobby | Server")
	}

	// A press-and-release on a segment without dragging still toggles it.
	clickedRect := a.tabLabelButtonRects(rowY, config.ParseTabLabelOrder(a.d.Prefs.Load().TabLabelOrder))[0] // Character
	ctx.focusID, ctx.typed = "", ""
	ctx.mouseX, ctx.mouseY = clickedRect.X+clickedRect.W/2, clickedRect.Y+clickedRect.H/2
	ctx.downX, ctx.downY = ctx.mouseX, ctx.mouseY
	ctx.mouseDown, ctx.prevMouseDown, ctx.clicked = true, false, false
	a.drawTabLabelSettings(sectionY)
	ctx.prevMouseDown = true
	ctx.mouseDown, ctx.clicked = false, true
	a.drawTabLabelSettings(sectionY)
	if a.d.Prefs.Load().TabLabelCharacter {
		t.Error("a press-and-release without dragging did not toggle the segment")
	}
	if got := a.d.Prefs.Load().TabLabelOrder; got != "character,area,server" {
		t.Errorf("clicking a segment changed the order to %q", got)
	}
}
