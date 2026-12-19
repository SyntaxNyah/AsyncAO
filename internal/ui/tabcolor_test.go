package ui

import "testing"

// TestCycleTabColor pins #22 per-tab colour: Ctrl+click cycles a tab's own chip tint through the palette and wraps
// back to none; two tabs on one server keep their colours apart; an out-of-range index is a no-op.
func TestCycleTabColor(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	first := &courtTab{state: &sessionState{serverName: "Same", serverKey: "ws://x:50001"}}
	second := &courtTab{state: &sessionState{serverName: "Same", serverKey: "ws://x:50001"}}
	a.tabs = []*courtTab{first, second}
	a.activeTab = 0
	a.tabs[0].state = first.state

	a.cycleTabColor(0)
	if a.tabRefFor(first).Colour != 1 {
		t.Fatalf("first cycle = %d, want 1", a.tabRefFor(first).Colour)
	}
	if a.tabRefFor(second).Colour != 0 {
		t.Fatalf("the other tab on the same server was coloured too: %d", a.tabRefFor(second).Colour)
	}
	if _, ok := a.tabChipTint(0); !ok {
		t.Error("tabChipTint should report a tint after colouring")
	}
	if _, ok := a.tabChipTint(1); ok {
		t.Error("the other tab on the same server must keep no tint")
	}

	// Cycle through the rest of the palette and back to none.
	for i := 0; i < len(tabPalette)-1; i++ {
		a.cycleTabColor(0)
	}
	if a.tabRefFor(first).Colour != 0 {
		t.Fatalf("cycling back must wrap to none, got %d", a.tabRefFor(first).Colour)
	}
	if _, ok := a.tabChipTint(0); ok {
		t.Error("tabChipTint must report no tint at palette 0")
	}

	// Out-of-range index: no-op.
	a.cycleTabColor(-1)
	a.cycleTabColor(len(a.tabs))
	if _, ok := a.tabChipTint(len(a.tabs)); ok {
		t.Error("an out-of-range chip must have no tint")
	}
}
