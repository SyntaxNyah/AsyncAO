package ui

import (
	"github.com/SyntaxNyah/AsyncAO/internal/text/texttest"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// The app-wide menu bar (#14, menubar.go): layer ordering, input grammar and its per-frame allocation budget.

// menuBarUnderRect stands in for a widget a SCREEN draws in the top band — an AO2
// theme's control button, the tab strip, the lobby's utility row — i.e. something
// painted under the strip by a pass that runs after menuBarFrame.
var menuBarUnderRect = sdl.Rect{X: 40, Y: 4, W: 120, H: 14}

func menuIndex(title string) int {
	for i := range menuBarMenus {
		if menuBarMenus[i].title == title {
			return i
		}
	}
	return -1
}

func menuItemIndex(items []menuItem, label string) int {
	for i := range items {
		if items[i].label == label {
			return i
		}
	}
	return -1
}

func menuOpenTitle(a *App) string {
	if mi := a.openMenuIndex(); mi >= 0 {
		return menuBarMenus[mi].title
	}
	return ""
}

func menuSubTitle(a *App) string {
	mi := a.openMenuIndex()
	if si := a.openSubIndex(mi); si >= 0 {
		return menuBarMenus[mi].items[si].label
	}
	return ""
}

// stageMenuBarApp builds the minimal App the bar needs: real prefs (the placeholder
// items read them) and a fontless Ctx, which is enough for every geometry and input
// path — Text.Width returns 0 without a font, so titles are pad-only but present.
func stageMenuBarApp(t *testing.T) *App {
	t.Helper()
	a := newTestApp(t, fullTestApp, nil)
	pointAt(a.ctx, -1, -1) // start with the pointer off every rect
	return a
}

// menuBarFrameFor runs one draw pass.
func menuBarFrameFor(a *App, w, h int32) {
	a.ctx.Frame.ClearDecisions()
	a.ctx.Frame.BeginDraw()
	a.menuBarFrame(w, h)
	a.ctx.Frame.Finish()
}

// TestMenuBarStandsDownUnderALayoutEditor is the top-band ownership rule. Both layout
// editors paint a 26 px banner at Y=0 and put their ENTIRE control row at Y=2..24 —
// Done, Reset all, Snap, Grid/Aspect, Magnet, Profile. drawMenuBar runs AFTER the
// screen dispatch, so an opaque 22 px strip painted there buries almost all of it; the
// chips still answer the mouse (both editors hit-test with raw PointIn, which no fence
// covers) but they are invisible, and Done is the editor's primary exit — reachable in
// one click from the Extras menu's own "Edit layout…" row.
//
// The RESERVED BAND must not move with the paint: it is what every screen and the
// themed layout cache offset content by, so dropping it on entry would shift the very
// widgets the editor exists to place.
func TestMenuBarStandsDownUnderALayoutEditor(t *testing.T) {
	for _, tc := range []struct {
		name string
		set  func(*App)
	}{
		{"classic slot editor", func(a *App) { a.startClassicEdit() }},
		{"themed rect editor", func(a *App) { a.startLayoutEdit() }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := stageMenuBarApp(t)
			c := a.ctx
			const w, h = int32(1280), int32(720)
			band := a.topChromeH()

			a.openMenuBar(0)
			tc.set(a)
			pointAt(c, menuBarUnderRect.X, menuBarUnderRect.Y)
			menuBarFrameFor(a, w, h)

			if a.menuBarDraws {
				t.Error("the editor owns the top band: the strip must not paint over its banner (Done lives at Y=2..24)")
			}
			if !c.Input.Hovering(menuBarUnderRect) {
				t.Error("a strip that paints nothing still blocks the screen beneath it")
			}
			if a.menuBarOpen() {
				t.Error("an editor frame must close the pane")
			}
			if got := a.topChromeH(); got != band {
				t.Errorf("the reserved band became %d (was %d) — the editor would shift the widgets it is placing", got, band)
			}
			if a.menuBarHeight() != menuBarH {
				t.Errorf("menuBarHeight = %d while editing, want the band kept at %d", a.menuBarHeight(), menuBarH)
			}

			// Leaving the editor brings the strip straight back.
			a.stopClassicEdit()
			a.stopLayoutEdit()
			menuBarFrameFor(a, w, h)
			if !a.menuBarDraws {
				t.Error("leaving the editor must bring the strip back")
			}
		})
	}
}

// TestMenuBarPaintDecisionSurvivesAMidFrameEditor is the rule above at the FRAME's
// resolution rather than the predicate's. The bar's two halves straddle the screen
// dispatch, so an editor can be armed or dismissed between them and phase 1's answer
// goes stale in BOTH directions — the reason the decision is re-taken after
// menuBarInput and settled again at the paint site (menuBarPaintsNow).
//
// Measured at 1280x720 before the fix: the Extras → "Edit layout…" row fires INSIDE
// menuBarInput, so the frame it arms an editor ended with menuBar.draws=true,
// menuBarPaints=false and one published fence — the strip painted straight over the
// banner the courtroom pass then drew. The mirror: the classic editor lays out its
// chips, handles their clicks and paints its banner LAST, so the frame Done is pressed
// returned before painting anything, and phase 1's stand-down left the 22 px band EMPTY
// for that frame.
func TestMenuBarPaintDecisionSurvivesAMidFrameEditor(t *testing.T) {
	const w, h = int32(1280), int32(720)

	t.Run("our own Edit layout row arms one", func(t *testing.T) {
		a := stageMenuBarApp(t)
		c := a.ctx
		a.navigation.Go(ScreenCourtroom) // menuInCourtroom gates the row
		a.openMenuBar(menuIndex(menuExtrasTitle))
		ei := menuIndex(menuExtrasTitle)
		ri := menuItemIndex(menuExtrasItems, "Edit layout…")
		if ei < 0 || ri < 0 {
			t.Fatal("fixture: the Extras menu no longer carries an Edit layout row")
		}
		row := menuPaneRowRect(a.menuPaneRect(ei, w, h), menuExtrasItems, ri)
		menuBarFrameFor(a, w, h) // publish the retained pane rect before clicking it
		pointAt(c, row.X+row.W/2, row.Y+row.H/2)
		click(c)
		menuBarFrameFor(a, w, h)

		if !a.layoutEditorArmed() {
			t.Fatal("fixture: the row did not arm an editor, so nothing is being tested")
		}
		if a.menuBarDraws {
			t.Error("the frame our own row armed the editor still recorded a paint — the strip lands on the banner")
		}
		pointAt(c, menuBarUnderRect.X, menuBarUnderRect.Y)
		if !c.Input.Hovering(menuBarUnderRect) {
			t.Error("the strip kept blocking pixels it no longer paints")
		}
		if a.menuBarOpen() {
			t.Error("the pane must be closed on the arm frame")
		}
		// And the editor's banner, painted by the pass below, keeps it down.
		a.editorBannerPainted = true
		if a.menuBarPaintsNow() {
			t.Error("the strip paints over a banner that reached the screen this frame")
		}
	})

	t.Run("something later in the frame arms one", func(t *testing.T) {
		// A hotkey or the compact toolbox's Edit chip arms an editor from INSIDE the
		// courtroom pass, long after phase 1 — and early enough that the editor's own
		// draw site still runs, so the banner is up.
		a := stageMenuBarApp(t)
		a.navigation.Go(ScreenCourtroom)
		menuBarFrameFor(a, w, h)
		if !a.menuBarDraws {
			t.Fatal("fixture: the bar must be painting before the editor arms")
		}
		a.startClassicEdit()
		a.editorBannerPainted = true // what drawClassicEditor publishes when it paints
		if a.menuBarPaintsNow() {
			t.Error("an editor armed after phase 1 still had the strip painted over its banner")
		}
	})

	t.Run("armed after every draw site has run", func(t *testing.T) {
		// The command palette draws AFTER the courtroom pass, so the frame it arms an
		// editor paints no banner at all. Standing the bar down on the armed FLAG would
		// blank the band for that frame — a fresh gap where the other two close one.
		a := stageMenuBarApp(t)
		a.navigation.Go(ScreenCourtroom)
		menuBarFrameFor(a, w, h)
		a.startLayoutEdit() // armed, but nothing drew a banner this frame
		if !a.menuBarPaintsNow() {
			t.Error("the strip vanished on a frame where no editor banner was ever painted")
		}
	})

	t.Run("dismissed before its banner painted", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			stop func(*App)
		}{
			{"classic Done", func(a *App) { a.stopClassicEdit() }},
			{"themed force-stop", func(a *App) { a.stopLayoutEdit() }},
		} {
			t.Run(tc.name, func(t *testing.T) {
				a := stageMenuBarApp(t)
				a.navigation.Go(ScreenCourtroom)
				a.stopClassicEdit()
				a.startLayoutEdit()
				menuBarFrameFor(a, w, h)
				if a.menuBarDraws {
					t.Fatal("fixture: phase 1 must have stood the bar down")
				}
				a.stopClassicEdit()
				a.stopLayoutEdit()
				tc.stop(a)
				if !a.menuBarPaintsNow() {
					t.Error("the editor stopped without painting anything, and the top band was left empty for the frame")
				}
				if a.menuBarStrip.W != w || a.menuBarStrip.H != menuBarH {
					t.Errorf("the recovered strip is %+v, want the full-width band %dx%d", a.menuBarStrip, w, menuBarH)
				}
				// Recovered INERT: no fence was published and no input was taken for it,
				// so it must not offer hover feedback either.
				pointAt(a.ctx, a.menuBarTitleRect(0).X+1, 1)
				if a.menuBarHot(a.menuBarTitleRect(0)) {
					t.Error("the recovered strip highlights a title whose click it already refused")
				}
			})
		}
	})

	t.Run("no band at all", func(t *testing.T) {
		// A full-window mode takes the band away outright, so there is nothing to
		// recover — editorHeld must stay clear or the bar would paint over an export.
		for name, set := range map[string]func(*App){
			"gif export":  func(a *App) { a.gifExporting = true },
			"scene maker": func(a *App) { a.makerOpen = true },
		} {
			a := stageMenuBarApp(t)
			a.startClassicEdit()
			set(a)
			menuBarFrameFor(a, w, h)
			if a.menuBarEditorHeld || a.menuBarPaintsNow() {
				t.Errorf("%s: the strip has no band there, but it recorded one to recover", name)
			}
		}
	})
}

func TestMenuBarPaneBlocksBaseOnFirstFrame(t *testing.T) {
	a := stageMenuBarApp(t)
	c := a.ctx
	const w, h = int32(1280), int32(720)
	const paneInset = int32(2)
	a.openMenuBar(0)
	pane := a.menuPaneRect(menuIndex(menuOpenTitle(a)), w, h)
	base := sdl.Rect{X: pane.X + 1, Y: pane.Y + 1, W: pane.W - paneInset, H: pane.H - paneInset}
	pointAt(c, base.X+1, base.Y+1)
	click(c)
	menuBarFrameFor(a, w, h)
	if c.Input.Pressable(uikit.ID("menu-bar-first-frame/base"), base, uikit.PressOpts{}).Clicked {
		t.Fatal("the base widget received the pane's first-frame click")
	}
}

func TestMenuPaneClickDoesNotReachTabStrip(t *testing.T) {
	a, cleanup := stageFrameDrivenApp(t)
	defer cleanup()
	second := *a.activeState()
	second.serverName = "second session"
	a.tabs = []*courtTab{{state: a.activeState()}, {state: &second}}
	a.activeTab = 0
	a.openMenuBar(menuIndex(menuHelpTitle))
	mi := menuIndex(menuOpenTitle(a))
	pane := a.menuPaneRect(mi, frameHarnessW, frameHarnessH)
	row := menuPaneRowRect(pane, menuHelpItems, 0)
	// Put the background chip under the menu row; the stock centred strip is far to its right.
	strip := sdl.Rect{X: row.X - a.tabChipW(0) - tabChipGapX, Y: menuBarH, W: a.tabStripTotalW(), H: tabBarH}
	a.classicOv = map[string][4]float64{slotTabBar: rectToFrac(strip, frameHarnessW, frameHarnessH)}
	a.classicOvLoaded = true
	pointAt(a.ctx, -1, -1)
	driveFrame(a) // publish the pane for the next pass's hit tests

	rects, _ := a.tabBarRects(frameHarnessW, frameHarnessH)
	if len(rects) <= 1 {
		t.Fatal("fixture: the tab strip needs a background tab to click")
	}
	tab := rects[1]
	x0, x1 := max(row.X, tab.X), min(row.X+row.W, tab.X+tab.W)
	y0, y1 := max(row.Y, tab.Y), min(row.Y+row.H, tab.Y+tab.H)
	if x0 >= x1 || y0 >= y1 {
		t.Fatalf("fixture: menu row %+v does not overlap tab %+v", row, tab)
	}
	activeBefore, hotkeysBefore := a.activeTab, a.ctx.Layers.IsOpen(hotkeyLayerID)
	driveClickAt(a, (x0+x1)/2, (y0+y1)/2)
	if a.activeTab != activeBefore {
		t.Errorf("the menu click also activated tab %d, want tab %d to stay active", a.activeTab, activeBefore)
	}
	if a.ctx.Layers.IsOpen(hotkeyLayerID) == hotkeysBefore {
		t.Fatal("test setup: the menu row itself did not fire")
	}
}

// TestMenuPaneCullAndHitTestAgree pins that a row past a CLAMPED pane's bottom edge is
// neither painted nor clickable. The draw stopped at the first row whose bottom passed
// the clamp while the hit test accepted any point inside both the pane and the row — so
// the last, undrawn row stayed clickable through its few visible pixels.
func TestMenuPaneCullAndHitTestAgree(t *testing.T) {
	a := stageMenuBarApp(t)
	const w = int32(1280)
	mi := menuIndex(menuServersTitle)
	items := menuBarMenus[mi].items

	// A window with room for two and a half rows: the third is cut mid-row, which is
	// exactly the case that produced a clickable sliver.
	h := menuBarH + menuPanePadY + 2*menuPaneRowH + menuPaneRowH/2 + menuPaneEdgePad
	pane := a.menuPaneRect(mi, w, h)
	culled, sliverY := -1, int32(0)
	for i := range items {
		r := menuPaneRowRect(pane, items, i)
		if menuPaneRowFits(pane, r) || items[i].kind == menuItemSeparator {
			continue
		}
		if r.Y < pane.Y+pane.H { // a visible sliver of an unpainted row
			culled, sliverY = i, pane.Y+pane.H-1
			break
		}
	}
	if culled < 0 {
		t.Fatalf("fixture: the %d-tall window must cut a row mid-row (pane %+v)", h, pane)
	}
	c := a.ctx
	c.Frame.BeginDraw()
	paneLayer := uikit.ID("TestMenuPaneCullAndHitTestAgree/pane")
	c.Layers.Open(paneLayer, uikit.LayerPopover, uikit.CloseOpts{})
	if !c.Layers.Begin(paneLayer, pane) {
		t.Fatal("the menu pane did not open")
	}
	row := menuPaneRowRect(pane, items, culled)
	pointAt(c, row.X+row.W/2, sliverY)
	if got := a.menuPaneRowAt(pane, items); got >= 0 {
		t.Errorf("row %d is culled by the draw but hit-tested as row %d — a menu must never fire a command it did not paint", culled, got)
	}
	// The rows that DO fit are still reachable, i.e. the fix culls and nothing more.
	first := menuPaneRowRect(pane, items, 0)
	pointAt(c, first.X+first.W/2, first.Y+first.H/2)
	if got := a.menuPaneRowAt(pane, items); got != 0 {
		t.Errorf("the first row must still hit, got %d", got)
	}
	c.Layers.End()
	c.Frame.Finish()
}

// TestMenuBarShowsNoHoverFeedbackWhileInert: under a blocking window modal the strip
// paints but refuses input, so it must not light up under the cursor either.
func TestMenuBarShowsNoHoverFeedbackWhileInert(t *testing.T) {
	a := stageMenuBarApp(t)
	c := a.ctx
	const w, h = int32(1280), int32(720)

	title := a.menuBarTitleRect(0)
	pointAt(c, title.X+title.W/2, title.Y+title.H/2)
	menuBarFrameFor(a, w, h)
	c.Frame.BeginDraw()
	c.Layers.Open(menuBarStripLayerID, uikit.LayerFloating, uikit.CloseOpts{})
	if !c.Layers.Begin(menuBarStripLayerID, a.menuBarStrip) {
		t.Fatal("the menu strip did not open")
	}
	hot := a.menuBarHot(title)
	c.Layers.End()
	c.Frame.Finish()
	if !hot {
		t.Fatal("fixture: an ordinary frame must highlight the title under the cursor")
	}

	a.openQuitConfirm()
	c.Frame.ClearDecisions()
	c.Frame.BeginDraw()
	if !c.Layers.Begin(quitConfirmLayerID, sdl.Rect{W: w, H: h}) {
		t.Fatal("the quit confirmation did not open")
	}
	c.Layers.End()
	a.menuBarFrame(w, h)
	c.Frame.Finish()
	if !a.menuBarDraws {
		t.Fatal("the strip still paints under a modal — it just goes inert")
	}
	if !a.menuBarInert {
		t.Fatal("the decision must record the inert frame, so phase 2 replays phase 1's answer")
	}
	if a.menuBarHot(title) {
		t.Error("a title that cannot be opened must not light up under the cursor")
	}
}

// TestMenuBarFrameLayersAcceptToolboxAndSpare proves ordinary chrome and a later pass can publish together.
func TestMenuBarFrameLayersAcceptToolboxAndSpare(t *testing.T) {
	a := stageMenuBarApp(t)
	c := a.ctx
	const w, h = int32(1280), int32(720)

	mi := menuIndex("View")
	a.openMenuBar(mi)
	for i, it := range menuBarMenus[mi].items {
		if it.kind == menuItemSubmenu {
			a.openMenuSub(mi, i)
			break
		}
	}
	menuBarFrameFor(a, w, h)
	if a.menuBarSubRow < 0 {
		t.Fatal("fixture: the submenu must be open")
	}
	toolbox := sdl.Rect{X: 900, Y: 600, W: 160, H: 22}
	toolboxLayer := uikit.ID("TestMenuBarFrameLayersAcceptToolboxAndSpare/toolbox")
	c.Layers.Open(toolboxLayer, uikit.LayerFloating, uikit.CloseOpts{})
	if c.Layers.Begin(toolboxLayer, toolbox) {
		c.Layers.End()
	}
	pointAt(c, toolbox.X+1, toolbox.Y+1)
	if c.Input.Hovering(toolbox) {
		t.Error("the toolbox layer did not block the base screen")
	}
	spare := sdl.Rect{X: 0, Y: 700, W: 10, H: 10}
	spareLayer := uikit.ID("TestMenuBarFrameLayersAcceptToolboxAndSpare/spare")
	c.Layers.Open(spareLayer, uikit.LayerFloating, uikit.CloseOpts{})
	if c.Layers.Begin(spareLayer, spare) {
		c.Layers.End()
	}
	pointAt(c, spare.X+1, spare.Y+1)
	if c.Input.Hovering(spare) {
		t.Error("an additional ordinary layer did not block the base screen")
	}
}

// TestMenuBarLayerOutlivesTheScreenPass proves the app-level strip still blocks after another pass publishes.
func TestMenuBarLayerOutlivesTheScreenPass(t *testing.T) {
	a := stageMenuBarApp(t)
	c := a.ctx
	const w, h = int32(1280), int32(720)

	// Cursor over the buried widget, which is under the strip band. Baseline: this
	// is the bug — with no fence the buried widget hovers and would fire.
	pointAt(c, menuBarUnderRect.X+10, menuBarUnderRect.Y+2)
	press(c)
	click(c)
	if !c.Input.Hovering(menuBarUnderRect) || !c.Input.Pressable(uikit.ID("TestMenuBarFenceOutlivesTheScreenPass/menuBarUnderRect"), menuBarUnderRect, uikit.PressOpts{}).Clicked {
		t.Fatal("test setup: the cursor must start over the buried widget")
	}
	c.Input.TakeClick()

	menuBarFrameFor(a, w, h)
	if !a.menuBarDraws || !a.menuBarLive {
		t.Fatalf("the bar must draw and be live on a plain lobby frame (draws=%v live=%v)", a.menuBarDraws, a.menuBarLive)
	}
	if c.Input.Hovering(menuBarUnderRect) {
		t.Error("a widget a screen draws under the menu bar must be inert (#14/#26): the strip paints over it")
	}

	toolboxLayer := uikit.ID("TestMenuBarLayerOutlivesTheScreenPass/toolbox")
	toolboxRect := sdl.Rect{X: 900, Y: 600, W: 120, H: 22}
	c.Layers.Open(toolboxLayer, uikit.LayerFloating, uikit.CloseOpts{})
	if c.Layers.Begin(toolboxLayer, toolboxRect) {
		c.Layers.End()
	}
	if c.Input.Hovering(menuBarUnderRect) {
		t.Error("another pass's layer retired the app-level menu bar layer")
	}

	// Outside the strip the frame is untouched: this is a rect fence, not a window layer.
	below := sdl.Rect{X: 40, Y: menuBarH + 40, W: 120, H: 20}
	pointAt(c, below.X+5, below.Y+5)
	if !c.Input.Hovering(below) {
		t.Error("a widget clear of the strip must stay live — the bar fences its rect, not the frame")
	}
}

// TestMenuBarPaneOccludesAnOccluder proves a popover still blocks a later floating toolbox.
func TestMenuBarPaneOccludesAnOccluder(t *testing.T) {
	a := stageMenuBarApp(t)
	c := a.ctx
	const w, h = int32(1280), int32(720)

	a.openMenuBar(0)
	menuBarFrameFor(a, w, h)
	pane := a.menuBarPane
	if pane.W <= 0 || pane.H <= 0 {
		t.Fatal("an open menu must resolve a pane rect")
	}
	strip := sdl.Rect{X: pane.X + 4, Y: pane.Y + 4, W: 80, H: 20}
	pointAt(c, strip.X+5, strip.Y+5)
	toolboxLayer := uikit.ID("TestMenuBarPaneOccludesAnOccluder/toolbox")
	c.Layers.Open(toolboxLayer, uikit.LayerFloating, uikit.CloseOpts{})
	if !c.Layers.Begin(toolboxLayer, strip) {
		t.Fatal("the floating toolbox did not open")
	}
	if c.Input.Hovering(strip) {
		t.Error("the later floating toolbox saw through the menu's higher popover")
	}
	c.Layers.End()
}

func TestMenuBarPopoverLayerHeldAndReleased(t *testing.T) {
	a := stageMenuBarApp(t)
	c := a.ctx
	const w, h = int32(1280), int32(720)
	pointAt(c, 1, 1)

	menuBarFrameFor(a, w, h)
	if c.Layers.ModalOrPopoverUnderPointer() {
		t.Fatal("a closed menu bar must not publish a popover")
	}

	a.openMenuBar(1)
	menuBarFrameFor(a, w, h)
	pane := a.menuBarPane
	pointAt(c, pane.X+1, pane.Y+1)
	if !c.Layers.ModalOrPopoverUnderPointer() || c.Layers.ModalOpen() {
		t.Fatal("an open pane must publish a popover, not a modal")
	}

	a.closeMenuBar()
	menuBarFrameFor(a, w, h)
	menuBarFrameFor(a, w, h)
	if c.Layers.ModalOrPopoverUnderPointer() {
		t.Fatal("the closed pane left its popover layer behind")
	}

	a.openMenuBar(1)
	menuBarFrameFor(a, w, h)
	a.gifExporting = true
	menuBarFrameFor(a, w, h)
	menuBarFrameFor(a, w, h)
	if c.Layers.ModalOrPopoverUnderPointer() || a.menuBarOpen() {
		t.Fatal("hiding the bar must close the pane and its layer")
	}
}

// TestMenuBarEscapeClosesPane proves the open pane consumes Escape before the screen fallback.
func TestMenuBarEscapeClosesPane(t *testing.T) {
	a := stageMenuBarApp(t)
	a.openMenuBar(0)
	driveDrawEscape(a.ctx, func() { a.menuBarFrame(frameHarnessW, frameHarnessH) })
	if a.menuBarOpen() {
		t.Fatal("Escape did not close the open pane")
	}
}

// TestMenuBarClickOpensTogglesAndSwitches walks the standard menu-bar grammar:
// click to open, click the same title to close, and — once ANY pane is open —
// hover-to-switch without a second click.
func TestMenuBarClickOpensTogglesAndSwitches(t *testing.T) {
	a := stageMenuBarApp(t)
	c := a.ctx
	const w, h = int32(1280), int32(720)

	first := a.menuBarTitleRect(0)
	second := a.menuBarTitleRect(1)

	pointAt(c, first.X+first.W/2, first.Y+first.H/2)
	click(c)
	menuBarFrameFor(a, w, h)
	if menuOpenTitle(a) != menuBarMenus[0].title {
		t.Fatalf("a click on a title must open its menu, got %q", menuOpenTitle(a))
	}
	if clickReachesBelow(c) {
		t.Error("the bar must consume the click it acted on")
	}

	// Hover-to-switch: no click, just the cursor on a neighbouring title.
	pointAt(c, second.X+second.W/2, second.Y+second.H/2)
	menuBarFrameFor(a, w, h)
	if menuOpenTitle(a) != menuBarMenus[1].title {
		t.Fatalf("hovering another title while a pane is open must switch to it, got %q", menuOpenTitle(a))
	}

	// Clicking the OPEN title toggles it shut.
	click(c)
	menuBarFrameFor(a, w, h)
	if a.menuBarOpen() {
		t.Fatal("clicking the open menu's own title must close it")
	}
}

// TestMenuBarDoesNotStealClicksItDidNotConsume is the other half of the input
// contract: while nothing is open, a click anywhere off the strip belongs to the
// screen underneath and must reach it untouched.
func TestMenuBarDoesNotStealClicksItDidNotConsume(t *testing.T) {
	a := stageMenuBarApp(t)
	c := a.ctx
	const w, h = int32(1280), int32(720)

	pointAt(c, 400, 400)
	click(c)
	menuBarFrameFor(a, w, h)
	if !clickReachesBelow(c) {
		t.Fatal("a closed menu bar must not swallow a click that landed on the screen")
	}

	// With a pane open, the dismissing click IS ours: it closes the menu and is
	// swallowed, so the raw-PointIn sites underneath can't also act on it.
	a.openMenuBar(0)
	click(c)
	menuBarFrameFor(a, w, h)
	if a.menuBarOpen() {
		t.Fatal("a click outside the strip and pane must close the open menu")
	}
	if clickReachesBelow(c) {
		t.Error("the dismissing click must be swallowed — the user meant 'put the menu away', not 'press what's under it'")
	}
}

// TestMenuBarSubmenuOpensAndFences pins the submenu: hovering its parent row opens
// the child pane, the child publishes its own fence, and moving to an ordinary row
// closes it again. The content stage needs exactly this for "Theme fit ▸".
func TestMenuBarSubmenuOpensAndFences(t *testing.T) {
	a := stageMenuBarApp(t)
	c := a.ctx
	const w, h = int32(1280), int32(720)

	mi := menuIndex("View")
	if mi < 0 {
		t.Fatal("the View menu is the fixture: it is the one carrying a submenu")
	}
	items := menuBarMenus[mi].items
	si := -1
	for i := range items {
		if items[i].kind == menuItemSubmenu {
			si = i
			break
		}
	}
	if si < 0 {
		t.Fatal("the View menu must carry a submenu row")
	}

	a.openMenuBar(mi)
	menuBarFrameFor(a, w, h)
	pane := a.menuBarPane
	row := menuPaneRowRect(pane, items, si)

	pointAt(c, row.X+row.W/2, row.Y+row.H/2)
	menuBarFrameFor(a, w, h)
	if menuSubTitle(a) != items[si].label {
		t.Fatalf("hovering a submenu row must open it, got %q", menuSubTitle(a))
	}
	if a.menuBarSub.W <= 0 || a.menuBarSub.H <= 0 {
		t.Fatal("an open submenu must resolve a pane rect")
	}
	pointAt(c, a.menuBarSub.X+1, a.menuBarSub.Y+1)
	if !c.Layers.ModalOrPopoverUnderPointer() {
		t.Error("the open submenu did not publish its popover layer")
	}
	// The submenu must not sit under the strip or off the window.
	if a.menuBarSub.Y < menuBarH || a.menuBarSub.X+a.menuBarSub.W > w {
		t.Errorf("the submenu must stay on-window and below the strip: %+v", a.menuBarSub)
	}

	// Input.Hovering an ordinary row of the parent pane closes the child.
	for i := range items {
		if items[i].kind == menuItemAction || items[i].kind == menuItemCheck {
			r := menuPaneRowRect(pane, items, i)
			pointAt(c, r.X+r.W/2, r.Y+r.H/2)
			break
		}
	}
	menuBarFrameFor(a, w, h)
	if menuSubTitle(a) != "" {
		t.Errorf("hovering a non-submenu row must close the child pane, got %q", menuSubTitle(a))
	}
}

// menuRow resolves a row BY LABEL, failing the test when the model no longer carries
// it. The fixtures below used to index the tables positionally, which was fine while
// they were placeholders but pinned row ORDER — a thing no assertion here is about —
// the moment the tables carried real content.
func menuRow(t *testing.T, menuTitle, label string) *menuItem {
	t.Helper()
	mi := menuIndex(menuTitle)
	if mi < 0 {
		t.Fatalf("no %q menu", menuTitle)
	}
	items := menuBarMenus[mi].items
	ri := menuItemIndex(items, label)
	if ri < 0 {
		t.Fatalf("the %q menu has no %q row", menuTitle, label)
	}
	return &items[ri]
}

// TestMenuBarItemActionFiresAndCloses pins the item contract: an enabled row runs
// its action and closes the menu, and a disabled row does neither.
func TestMenuBarItemActionFiresAndCloses(t *testing.T) {
	a := stageMenuBarApp(t)

	// Enabled + checkable: the View menu's performance-overlay toggle.
	viewTitle := menuBarMenus[menuIndex("View")].title
	perf := menuRow(t, "View", "Performance overlay")
	a.openMenuBar(menuIndex(viewTitle))
	before := a.perfHUD
	a.fireMenuItem(perf)
	if a.perfHUD == before {
		t.Error("an enabled item's action must fire")
	}
	if a.menuBarOpen() {
		t.Error("firing an item must close the menu (the roster-menu discipline)")
	}

	// A separator is never a target.
	viewItems := menuBarMenus[menuIndex("View")].items
	sep := -1
	for i := range viewItems {
		if viewItems[i].kind == menuItemSeparator {
			sep = i
			break
		}
	}
	if sep < 0 {
		t.Fatal("the View menu must carry a separator (the decoration fixture)")
	}
	a.openMenuBar(menuIndex(viewTitle))
	a.fireMenuItem(&viewItems[sep])
	if !a.menuBarOpen() {
		t.Error("a separator must not fire and must not close the menu")
	}

	// Disabled: Servers → Disconnect with no session.
	disc := menuRow(t, menuServersTitle, "Disconnect")
	a.activeState().sess = nil
	if a.menuItemEnabled(disc) {
		t.Fatal("Disconnect must be disabled with no session (the enabled-predicate fixture)")
	}
	a.openMenuBar(menuIndex(menuServersTitle))
	a.fireMenuItem(disc)
	if !a.menuBarOpen() {
		t.Error("a disabled item must neither fire nor close the menu")
	}
}

// TestMenuBarHeightIsZeroWhenHidden pins the accessor the layout stage offsets every
// screen by: it must report ZERO whenever the bar is not shown, so the offset can be
// applied unconditionally without the caller re-deriving the visibility rule.
func TestMenuBarHeightIsZeroWhenHidden(t *testing.T) {
	a := stageMenuBarApp(t)
	if got := a.menuBarHeight(); got != menuBarH {
		t.Fatalf("a plain frame reserves menuBarH (%d), got %d", menuBarH, got)
	}
	for _, tc := range []struct {
		name string
		set  func()
		undo func()
	}{
		{"gif export", func() { a.gifExporting = true }, func() { a.gifExporting = false }},
		{"scene maker", func() { a.makerOpen = true }, func() { a.makerOpen = false }},
	} {
		tc.set()
		if got := a.menuBarHeight(); got != 0 {
			t.Errorf("%s takes the whole window, so the bar reserves nothing — got %d", tc.name, got)
		}
		tc.undo()
	}
	if got := a.menuBarHeight(); got != menuBarH {
		t.Fatalf("the height must come back once the overlay closes, got %d", got)
	}
}

// TestMenuBarSuppressedUnderBlockingModal pins that the bar stands down under a full-window modal.
func TestMenuBarSuppressedUnderBlockingModal(t *testing.T) {
	a := stageMenuBarApp(t)
	c := a.ctx
	const w, h = int32(1280), int32(720)

	a.openMenuBar(0)
	a.openQuitConfirm()
	c.Frame.BeginDraw()
	if !c.Layers.Begin(quitConfirmLayerID, sdl.Rect{W: w, H: h}) {
		t.Fatal("the quit confirmation did not open")
	}
	c.Layers.End()
	a.menuBarFrame(w, h)
	c.Frame.Finish()
	if a.menuBarOpen() {
		t.Error("a blocking modal must force the pane closed")
	}
	if !c.Layers.ModalOpen() || !a.menuBarInert {
		t.Error("the bar did not become inert under the published modal")
	}
	if !a.menuBarDraws {
		t.Error("the strip still PAINTS under a modal — it just goes inert")
	}
}

func TestMenuBarStandsDownUnderModalLayer(t *testing.T) {
	a := stageMenuBarApp(t)
	c := a.ctx
	const w, h = int32(1280), int32(720)

	a.openQuitConfirm()
	c.Frame.BeginDraw()
	if !c.Layers.Begin(quitConfirmLayerID, sdl.Rect{W: w, H: h}) {
		t.Fatal("the quit confirmation did not open")
	}
	c.Layers.End()
	a.menuBarFrame(w, h)
	c.Frame.Finish()
	if !c.Layers.ModalOpen() {
		t.Fatal("fixture: the modal layer is not published")
	}
	if a.menuBarLive {
		t.Error("the decision must record that the bar is inert this frame")
	}
}

// TestMenuBarModelWellFormed pins the invariants the content stage must keep when it
// replaces the tables: a submenu carries rows, a separator carries no behaviour, and
// a checkable carries a predicate (else it is an action wearing a check gutter).
func TestMenuBarModelWellFormed(t *testing.T) {
	var walk func(t *testing.T, path string, items []menuItem)
	walk = func(t *testing.T, path string, items []menuItem) {
		for i := range items {
			it := &items[i]
			switch it.kind {
			case menuItemSeparator:
				if it.act != nil || it.checked != nil || it.sub != nil || it.label != "" {
					t.Errorf("%s row %d: a separator is decoration — no label, no action, no children", path, i)
				}
			case menuItemSubmenu:
				if len(it.sub) == 0 {
					t.Errorf("%s row %d (%q): a submenu with no rows opens an empty box", path, i, it.label)
				}
				walk(t, path+" > "+it.label, it.sub)
			case menuItemCheck:
				if it.checked == nil {
					t.Errorf("%s row %d (%q): a checkable needs a checked predicate", path, i, it.label)
				}
			}
			if it.kind != menuItemSeparator && it.label == "" {
				t.Errorf("%s row %d: every drawable row needs a label", path, i)
			}
		}
	}
	seen := map[string]bool{}
	for i := range menuBarMenus {
		m := &menuBarMenus[i]
		if m.title == "" {
			t.Fatalf("menu %d has no title — menuIndex keys on it", i)
		}
		if seen[m.title] {
			t.Fatalf("duplicate menu title %q: the open pane is remembered BY TITLE", m.title)
		}
		seen[m.title] = true
		if len(m.items) == 0 {
			t.Errorf("menu %q has no rows", m.title)
		}
		walk(t, m.title, m.items)
	}
}

// TestMenuBarThemeFitSubmenuMirrorsSettings pins that the submenu is DERIVED from
// themeFitOptions rather than hand-copied: the mode constants are persisted on disk
// and append-only, so a second hand-maintained ordering would eventually reinterpret
// somebody's saved mode.
func TestMenuBarThemeFitSubmenuMirrorsSettings(t *testing.T) {
	if len(menuThemeFitItems) != len(themeFitOptions) {
		t.Fatalf("the submenu has %d rows, the settings table %d", len(menuThemeFitItems), len(themeFitOptions))
	}
	a := stageMenuBarApp(t)
	for i := range menuThemeFitItems {
		it := &menuThemeFitItems[i]
		if it.arg != themeFitOptions[i].mode || it.label != themeFitOptions[i].label {
			t.Fatalf("row %d diverged from themeFitOptions: %q/%d vs %q/%d",
				i, it.label, it.arg, themeFitOptions[i].label, themeFitOptions[i].mode)
		}
		a.themeLay.Valid = true
		a.fireMenuItem(it)
		if got := a.d.Prefs.Load().ThemeFit; got != it.arg {
			t.Fatalf("row %d must apply mode %d through SetThemeFit, got %d", i, it.arg, got)
		}
		if a.themeLay.Valid {
			t.Fatalf("row %d must invalidate the layout cache, like every other fit mutation", i)
		}
		if !it.checked(a, it.arg) {
			t.Fatalf("row %d must read as checked once it is the active mode", i)
		}
	}
}

// stageMenuBarDrawApp builds a real-Ctx App on a software renderer for the alloc
// gates below — the bar draws on EVERY screen, so it shares TestDrawLobbyZeroAlloc's
// budget and must cost nothing per frame.
func stageMenuBarDrawApp(t *testing.T) (*App, func()) {
	t.Helper()
	ren, cleanup := newCaptureHarness(t)
	ctx, err := uikit.NewCtx(ren, nil, texttest.New(t))
	if err != nil {
		cleanup()
		t.Skipf("Ctx unavailable: %v", err)
	}
	a := newTestApp(t, fullTestApp, nil)
	a.ctx = ctx
	a.uiScalePct = 100
	a.navigation.Go(ScreenLobby)
	return a, cleanup
}

// TestDrawLobbyWithMenuBarZeroAlloc is the always-on gate: the closed bar rides every
// screen, so a settled lobby frame WITH it must still allocate nothing. It mirrors
// TestDrawLobbyZeroAlloc's fixture on purpose — that gate deliberately draws a lobby
// with no menu bar, so without this one the bar would ship unmeasured.
func TestDrawLobbyWithMenuBarZeroAlloc(t *testing.T) {
	a, cleanup := stageMenuBarDrawApp(t)
	defer cleanup()

	const w, h = int32(1280), int32(720)
	pointAt(a.ctx, a.menuBarTitleRect(0).X+2, 6) // parked on a title: the hover highlight is measured too
	draw := func() {
		menuBarFrameFor(a, w, h)
		a.noteScreenTransition()
		a.drawLobby(w, h)
		a.drawMenuBar(w, h)
	}
	// Prove the fixture really painted the bar before measuring anything: a silently
	// hidden strip would make this a duplicate of TestDrawLobbyZeroAlloc and leave
	// the widget uncovered again.
	draw()
	if !a.menuBarDraws || !a.menuBarLive {
		t.Fatalf("the fixture must draw a live menu bar (draws=%v live=%v)", a.menuBarDraws, a.menuBarLive)
	}

	if n := gateZeroAlloc(draw); n != 0 {
		t.Fatalf("a settled lobby frame with the menu bar allocates %.1f/op, want 0 — a per-frame allocation shipped (fix the alloc, don't loosen the gate)", n)
	}
}

// TestDrawMenuBarOpenPaneZeroAlloc is the same gate with a pane AND its submenu open,
// so the pane measure/place/paint path and the per-row checked/enabled predicates are
// measured too — the part of the widget the closed-bar gate above never reaches.
func TestDrawMenuBarOpenPaneZeroAlloc(t *testing.T) {
	a, cleanup := stageMenuBarDrawApp(t)
	defer cleanup()

	const w, h = int32(1280), int32(720)
	mi := menuIndex("View")
	a.openMenuBar(mi)
	items := menuBarMenus[mi].items
	for i := range items {
		if items[i].kind == menuItemSubmenu {
			a.openMenuSub(mi, i)
			break
		}
	}
	// Park the cursor inside the OPEN SUBMENU: that keeps the state fixed (no
	// hover-switch on the strip, no parent-row hover closing the child) while still
	// exercising a hovered row's highlight.
	menuBarFrameFor(a, w, h)
	if a.menuBarSub.W <= 0 {
		t.Fatal("the fixture must open a submenu")
	}
	pointAt(a.ctx, a.menuBarSub.X+a.menuBarSub.W/2, a.menuBarSub.Y+menuPanePadY+menuPaneRowH/2)

	draw := func() {
		menuBarFrameFor(a, w, h)
		a.noteScreenTransition()
		a.drawLobby(w, h)
		a.drawMenuBar(w, h)
	}
	draw()
	if !a.menuBarOpen() || a.menuBarSubRow < 0 {
		t.Fatal("the fixture must stay open across a drawn frame — a state flip would make the gate measure a different frame")
	}

	if n := gateZeroAlloc(draw); n != 0 {
		t.Fatalf("a settled frame with an open menu pane allocates %.1f/op, want 0 — a per-frame allocation shipped (fix the alloc, don't loosen the gate)", n)
	}
}
