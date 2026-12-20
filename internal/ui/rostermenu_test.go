package ui

// Player-row "…" menu pins: which actions a row offers (and how the UI…
// hide-prefs and the spectator rule trim them), plus the popover-layer
// lifetime — including the forced close on a tab switch, so a menu opened
// on one server can never act on another tab's session.

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// menuKinds flattens the open menu's item kinds for assertion.
func menuKinds(a *App) map[rosterMenuKind]bool {
	out := map[rosterMenuKind]bool{}
	for _, it := range a.activeScreen().rosterMenuItems {
		out[it.kind] = true
	}
	return out
}

// TestRosterMenuItems pins the full item set for a rich row (live UID + IPID +
// session), the spectator trims, and the UI…-popup hide prefs.
func TestRosterMenuItems(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.navigation.Go(ScreenCourtroom)
	a.activeState().serverKey = "ws://test"
	a.activeState().sess = courtroom.NewSession(func(p protocol.Packet) error { return nil }, "")
	p := areaPlayer{uid: "7", name: "Phoenix", ipid: "AbCd1234"}

	a.openRosterMenu(&p, false, false, sdl.Point{X: 10, Y: 10})
	if !a.tabLayerOpen(rosterMenuInputID) {
		t.Fatal("a rich row must open the menu")
	}
	got := menuKinds(a)
	for _, want := range []rosterMenuKind{rosterActMessage, rosterActPair, rosterActCopyUID, rosterActCopyIPID, rosterActIgnore} {
		if !got[want] {
			t.Errorf("menu missing kind %d (items=%v)", want, a.activeScreen().rosterMenuItems)
		}
	}
	if got[rosterActPairManual] {
		t.Error("a live-UID row must offer the direct Pair, not the manual popup")
	}
	if got[rosterActFollow] {
		t.Error("Follow must stay out of the menu while the header toggle is off")
	}

	// Spectators: no Message (DM threads key on the character name — ambiguous),
	// no Pair-manual; the UID copy still works when a live UID exists.
	a.closeRosterMenu()
	spec := areaPlayer{uid: "9", name: "Spectator"}
	a.openRosterMenu(&spec, false, true, sdl.Point{})
	got = menuKinds(a)
	if got[rosterActMessage] || got[rosterActPairManual] {
		t.Errorf("spectator rows must not offer Message / manual Pair (items=%v)", a.activeScreen().rosterMenuItems)
	}
	if !got[rosterActCopyUID] {
		t.Error("a spectator with a live UID keeps Copy UID")
	}

	// UI… hide prefs trim menu entries (same ids that hid the old buttons).
	a.closeRosterMenu()
	a.hidden = map[string]bool{rosterBtnPair: true, rosterBtnUID: true, rosterBtnIPID: true, rosterBtnIgnore: true}
	a.openRosterMenu(&p, false, false, sdl.Point{})
	got = menuKinds(a)
	for _, hidden := range []rosterMenuKind{rosterActPair, rosterActCopyUID, rosterActCopyIPID, rosterActIgnore} {
		if got[hidden] {
			t.Errorf("hidden action kind %d still in the menu (items=%v)", hidden, a.activeScreen().rosterMenuItems)
		}
	}
	if !got[rosterActMessage] {
		t.Error("Message has no hide pref and must survive")
	}
}

func TestRosterMenuLayerLifetime(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	c := a.ctx
	a.navigation.Go(ScreenCourtroom)
	a.activeState().serverKey = "ws://test"
	a.activeState().sess = courtroom.NewOfflineSession()
	a.tabs = []*courtTab{{state: a.activeState()}, {state: &sessionState{sess: courtroom.NewOfflineSession()}}}
	a.activeTab = 0
	p := areaPlayer{uid: "3", name: "Edgeworth"}
	a.openRosterMenu(&p, false, false, sdl.Point{X: 5, Y: 5})
	const w, h = int32(1280), int32(720)

	c.Frame.BeginDraw()
	a.rosterMenuFrame(w, h)
	panel := a.rosterMenuRect(w, h)
	pointAt(c, panel.X+1, panel.Y+1)
	if !a.tabLayerOpen(rosterMenuInputID) || !c.Layers.ModalOrPopoverUnderPointer() {
		t.Fatal("the open menu must publish its popover layer")
	}

	a.activateTab(1)
	c.Frame.BeginDraw()
	a.rosterMenuFrame(w, h)
	if a.ctx.Layers.IsOpenIn(a.tabs[0].layerScope(), rosterMenuInputID) {
		t.Fatal("a tab switch must force-close the menu")
	}
	c.Frame.BeginDraw()
	c.Frame.BeginDraw()
	if c.Layers.ModalOrPopoverUnderPointer() {
		t.Fatal("the forced close left its popover layer behind")
	}

	a.activateTab(0)
	a.navigation.Go(ScreenCourtroom)
	a.activeScreen().rosterMenuTab = 0
	a.openRosterMenu(&p, false, false, sdl.Point{X: 5, Y: 5})
	c.Frame.BeginDraw()
	a.rosterMenuFrame(w, h)
	if !c.Layers.ModalOrPopoverUnderPointer() {
		t.Fatal("re-open must publish the popover again")
	}
	a.navigation.Go(ScreenLobby)
	c.Frame.BeginDraw()
	a.rosterMenuFrame(w, h)
	c.Frame.BeginDraw()
	c.Frame.BeginDraw()
	if a.tabLayerOpen(rosterMenuInputID) || c.Layers.ModalOrPopoverUnderPointer() {
		t.Fatal("leaving the courtroom must close the menu and its layer")
	}
}

func TestRosterMenuOutsidePressDoesNotClickThrough(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.navigation.Go(ScreenCourtroom)
	p := areaPlayer{uid: "3", name: "Edgeworth"}
	a.openRosterMenu(&p, false, false, sdl.Point{})
	const w, h = int32(1280), int32(720)
	c := a.ctx
	c.Frame.BeginDraw()
	a.rosterMenuFrame(w, h)

	const baseX, baseY, baseW, baseH = int32(900), int32(600), int32(120), int32(22)
	base := sdl.Rect{X: baseX, Y: baseY, W: baseW, H: baseH}
	pointAt(c, baseX+1, baseY+1)
	click(c)
	c.Frame.BeginDraw()
	a.rosterMenuFrame(w, h)
	clicked := c.Input.Pressable(uikit.ID("roster-menu-outside/base"), base, uikit.PressOpts{}).Clicked
	if a.tabLayerOpen(rosterMenuInputID) || clicked {
		t.Fatal("the outside press must close the menu without clicking the base widget")
	}
}

// TestRosterMenuEscCloses proves the menu's popover consumes Escape.
func TestRosterMenuEscCloses(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.ctx = drawnCtx(t, nil)
	p := areaPlayer{uid: "3", name: "Edgeworth"}
	a.openRosterMenu(&p, false, false, sdl.Point{})
	driveDrawEscape(a.ctx, func() { a.drawRosterMenu(frameHarnessW, frameHarnessH) })
	if a.tabLayerOpen(rosterMenuInputID) {
		t.Fatal("Esc must close the roster menu")
	}
}
