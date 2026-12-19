package uikit

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// The overlay primitive (overlays.go) exists because the kit is
// immediate-mode and single-pass: a widget drawn EARLY cannot know a widget drawn
// LATER covers it, so the later one wins the pixels while BOTH win the click. That
// is issue #26 (a compact-toolbox chip also pressing the AO2 theme's "Call Mod"
// button underneath it) and the general shape of open issue #37.

// underRect is the stand-in for a widget drawn EARLY in a pass — an AO2
// theme's control button, say — that a later overlay lands on top of.
var underRect = sdl.Rect{X: 100, Y: 100, W: 120, H: 30}

// overlayRect is the overlay: it covers the middle of underRect but leaves
// its left edge exposed, so the tests can prove the overlay is rect-scoped and not a
// full-window-modal-style blanket over the whole frame.
var overlayRect = sdl.Rect{X: 140, Y: 90, W: 200, H: 60}

// TestOverlayBlocksWidgetsBeneath pins the three halves of the contract: a
// widget under a published overlay neither hovers nor fires, the overlay OWNER can still
// hit-test itself, and a point outside the overlay rect is untouched.
func TestOverlayBlocksWidgetsBeneath(t *testing.T) {
	c := &Ctx{}
	// Cursor over the overlap: inside both the early widget and the later overlay.
	c.mouseX, c.mouseY = 160, 110
	c.clicked = true
	c.downX, c.downY = c.mouseX, c.mouseY
	underID := ID("under")
	c.capture = underID
	clickUnder := func() bool {
		c.clicked = true
		return c.Pressable(underID, underRect, PressOpts{}).Clicked
	}

	// Baseline: this is the bug. Without a overlay the buried widget hovers and fires.
	if !c.Hovering(underRect) || !clickUnder() {
		t.Fatal("test setup: the cursor must start over the buried widget")
	}

	ownMark := c.OverlayMark() // the depth our own publication will land at
	c.AddOverlay(overlayRect)

	if c.Hovering(underRect) {
		t.Error("a widget under a published overlay must not hover (#26/#37)")
	}
	if clickUnder() {
		t.Error("a widget under a published overlay must not fire")
	}
	// The occluder itself: blocked like everyone else until it claims ownership.
	if c.Hovering(overlayRect) {
		t.Error("the overlay rect blanks by position, so even the owner reads false until it pushes ownership")
	}
	prev := c.PushOverlayOwner(ownMark)
	if !c.Hovering(overlayRect) {
		t.Error("inside pushOverlayOwner the occluder must hit-test its OWN widgets (the dropdown's raw-pointIn precedent)")
	}
	if !c.Hovering(underRect) {
		t.Error("with only the owner's OWN overlay published, suspending it leaves the buried widget live to the owner's own hit tests")
	}
	c.PopOverlayOwner(prev)
	if c.Hovering(overlayRect) {
		t.Error("popOverlayOwner must restore the overlay (it was off before the push)")
	}

	// Rect-scoped, not a blanket: the exposed left edge of the buried widget is
	// still live. This is the whole reason the primitive is not just a full-window modal.
	c.mouseX, c.mouseY = underRect.X+5, 110
	c.downX, c.downY = c.mouseX, c.mouseY
	if !c.Hovering(underRect) {
		t.Error("a point outside every published overlay must stay live — the overlay covers its rect, not the frame")
	}
}

// TestOverlayOwnerSuspendComposes is the composability contract: the owner
// suspend is MARK-scoped, not a switch that turns the whole registry off. An
// occluder must stop being blocked by ITS OWN rect without becoming immune to
// everyone else's — otherwise a piece of chrome that brackets its own draw (the
// compact toolbox) keeps hit-testing its chips normally UNDERNEATH an app-wide menu
// bar's open dropdown, which is the same click-through bug one level up.
//
// Registry order is paint order (a overlay is published immediately before the
// widgets it covers are drawn), so "published earlier" means "painted under me".
func TestOverlayOwnerSuspendComposes(t *testing.T) {
	c := &Ctx{}
	// An EARLIER publisher — the menu bar's open dropdown, say — overlapping the
	// LEFT half of where the later occluder will sit, so the two cases (covered by
	// someone else / covered only by myself) are both reachable in one fixture.
	earlier := sdl.Rect{X: 100, Y: 80, W: 120, H: 90}
	c.AddOverlay(earlier)

	// The later occluder publishes its own, smaller strip and brackets its draw.
	ownMark := c.OverlayMark()
	c.AddOverlay(overlayRect)
	if c.overlayN != 2 {
		t.Fatalf("test setup: want two published overlays, got %d", c.overlayN)
	}

	// Cursor inside BOTH rects.
	c.mouseX, c.mouseY = 160, 110
	prev := c.PushOverlayOwner(ownMark)
	if c.Hovering(overlayRect) {
		t.Error("an EARLIER overlay must still occlude a later owner — that overlay paints above it")
	}
	if !c.UnderOverlay(c.mouseX, c.mouseY) {
		t.Error("the raw query must agree with hovering(): the earlier overlay is still in force")
	}
	c.PopOverlayOwner(prev)

	// Now the same owner where only ITS OWN overlay covers the cursor: suspended.
	c.mouseX, c.mouseY = overlayRect.X+overlayRect.W-5, overlayRect.Y+overlayRect.H-5
	if PointIn(c.mouseX, c.mouseY, earlier) {
		t.Fatal("test setup: this corner must be outside the earlier overlay")
	}
	if c.Hovering(overlayRect) {
		t.Fatal("test setup: unowned, the occluder's own overlay must blank it")
	}
	prev = c.PushOverlayOwner(ownMark)
	if !c.Hovering(overlayRect) {
		t.Error("an owner must never be blocked by its OWN published rect")
	}
	c.PopOverlayOwner(prev)

	// Nesting: an inner owner draws inside (above) the outer one, so it can only
	// ever ignore MORE than the outer already does — never fewer. Pushing with a
	// LATER mark must not resurrect the outer owner's own overlay.
	c.mouseX, c.mouseY = 160, 110
	outer := c.PushOverlayOwner(0) // outer suspends everything
	inner := c.PushOverlayOwner(c.overlayN)
	if !c.Hovering(overlayRect) {
		t.Error("a nested owner must inherit the outer owner's suspend, not narrow it")
	}
	c.PopOverlayOwner(inner)
	if !c.Hovering(overlayRect) {
		t.Error("popping the inner owner must restore the OUTER owner's suspend, not clear it")
	}
	c.PopOverlayOwner(outer)
	if c.Hovering(overlayRect) {
		t.Error("popping the outer owner must restore the overlays")
	}

	// An occluder that publishes NOTHING passes the live depth and suspends nothing:
	// it has no rect of its own, and must still yield to what paints above it.
	prev = c.PushOverlayOwner(c.OverlayMark())
	if c.Hovering(overlayRect) {
		t.Error("an owner with no published rect must still be occluded by every live overlay")
	}
	c.PopOverlayOwner(prev)
}

// TestOverlayResetsPerFrame pins the reset discipline that keeps this from
// becoming the stale-overlay failure mode (an unreleased overlay FREEZES the UI):
// BeginFrame zeroes the registry unconditionally, and within a frame a pass releases
// exactly its own publications back to a mark.
func TestOverlayResetsPerFrame(t *testing.T) {
	_, cleanup := newCaptureHarness(t) // BeginFrame reads live SDL mouse/mod state
	defer cleanup()
	c := &Ctx{}

	// Pass scoping: mark → publish → release restores the previous depth exactly.
	c.AddOverlay(sdl.Rect{X: 0, Y: 0, W: 10, H: 10}) // an outer publisher (a menu bar, say)
	mark := c.OverlayMark()
	c.AddOverlay(overlayRect)
	if c.overlayN != mark+1 {
		t.Fatalf("AddOverlay must publish exactly one rect: depth %d, want %d", c.overlayN, mark+1)
	}
	c.ReleaseOverlays(mark)
	if c.overlayN != mark {
		t.Errorf("ReleaseOverlays(mark) must drop only this pass's overlays: depth %d, want %d", c.overlayN, mark)
	}
	c.ReleaseOverlays(mark) // stale/duplicate release: only ever shrinks, never panics
	if c.overlayN != mark {
		t.Errorf("a repeated release must be inert: depth %d, want %d", c.overlayN, mark)
	}

	// Cross-frame: a publisher that returns without releasing (the freeze scenario)
	// must not leak into the next frame.
	c.AddOverlay(overlayRect)
	c.overlayOwner, c.overlayOwnerMark = true, 0
	c.BeginFrame(0)
	c.mouseX, c.mouseY = 160, 110 // BeginFrame reseeds the cursor from SDL; put it back
	if c.overlayN != 0 {
		t.Errorf("BeginFrame must zero the overlay registry, got depth %d — an unreleased overlay would freeze the UI", c.overlayN)
	}
	if c.overlayOwner || c.overlayOwnerMark != 0 {
		t.Errorf("BeginFrame must clear the owner suspend (on=%v mark=%d), or a panic mid-draw disables the overlay forever",
			c.overlayOwner, c.overlayOwnerMark)
	}
	if !c.Hovering(underRect) {
		t.Error("last frame's overlay must not survive into this frame")
	}
}

// TestOverlayHasHeadroomForEveryLivePublisher pins that the cap is not exactly
// the live publisher count. A publication past the cap is dropped SILENTLY, and the
// one that loses is whoever publishes LAST — which is a courtroom-pass publisher,
// because those run inside the pass while the menu bar publishes App-level, above the
// screen dispatch. With zero headroom the next occluder anyone adds re-opens issue
// #26's click-through with no test failing.
func TestOverlayHasHeadroomForEveryLivePublisher(t *testing.T) {
	// The menu bar strip, its open pane, that pane's open submenu, the toolbox strip,
	// and the sprite-preview box (#37).
	const livePublishers = 5
	if overlayCap <= livePublishers {
		t.Fatalf("overlayCap = %d with %d publishers that can all be up at once — no headroom, and the drop is silent",
			overlayCap, livePublishers)
	}
}

// TestOverlayBounded pins hard rule 4: the registry is a fixed array, so
// publishing past overlayCap drops the extra rect instead of growing anything.
// The degraded behaviour is a click leaking through (today's behaviour), never a
// runaway allocation or a panic.
func TestOverlayBounded(t *testing.T) {
	c := &Ctx{}
	const overshoot = 3
	for i := 0; i < overlayCap+overshoot; i++ {
		c.AddOverlay(sdl.Rect{X: int32(i) * 10, Y: 0, W: 10, H: 10})
	}
	if c.overlayN != overlayCap {
		t.Errorf("registry depth = %d, want the cap %d — publication must be bounded", c.overlayN, overlayCap)
	}
	// The drop must be COUNTED. It is invisible otherwise: the occluder still paints,
	// only the input protection under it silently disappears.
	if c.overlayDrops != overshoot {
		t.Errorf("dropped-publication count = %d, want %d — an overflow that nothing records can never be noticed", c.overlayDrops, overshoot)
	}
	c.overlayDrops = 0
	// An empty rect paints nothing, so fencing it would only eat live clicks.
	c.overlayN = 0
	c.AddOverlay(sdl.Rect{X: 5, Y: 5, W: 0, H: 20})
	c.AddOverlay(sdl.Rect{X: 5, Y: 5, W: 20, H: 0})
	if c.overlayN != 0 {
		t.Errorf("an empty rect must not be published, got depth %d", c.overlayN)
	}
}

// TestOverlayZeroAlloc pins the primitive on the render hot path: publish,
// query and release run every courtroom frame, so a fixed array + count must cost
// nothing (hard rule 4 / the whole-screen gates).
func TestOverlayZeroAlloc(t *testing.T) {
	c := &Ctx{}
	c.mouseX, c.mouseY = 160, 110
	cycle := func() {
		mark := c.OverlayMark()
		c.AddOverlay(overlayRect)
		_ = c.Hovering(underRect)
		prev := c.PushOverlayOwner(mark)
		_ = c.Hovering(overlayRect)
		c.PopOverlayOwner(prev)
		c.ReleaseOverlays(mark)
	}
	cycle()
	if n := testing.AllocsPerRun(500, cycle); n != 0 {
		t.Fatalf("the overlay cycle allocates %.1f/op, want 0 — it runs every frame", n)
	}
}
