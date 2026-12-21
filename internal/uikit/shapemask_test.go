package uikit

import (
	"github.com/SyntaxNyah/AsyncAO/internal/text/texttest"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// shapeTestTier is the rounded radius class the tests resolve at.
const shapeTestTier = 1

// shapeKit is a real Ctx and texture store for the shape-mask build, heal and draw paths.
type shapeKit struct {
	c     *Ctx
	store *render.TextureStore
	cache ShapeCache
	now   time.Time
}

func newShapeKit(t *testing.T) *shapeKit {
	t.Helper()
	ren, cleanup := newCaptureHarness(t)
	t.Cleanup(cleanup)
	c, err := NewCtx(ren, nil, texttest.New(t))
	if err != nil {
		t.Skipf("Ctx unavailable: %v", err)
	}
	t.Cleanup(c.Destroy)
	store, err := render.NewTextureStoreBudget(ren, 0)
	if err != nil {
		t.Skipf("texture store unavailable: %v", err)
	}
	t.Cleanup(store.Purge)
	return &shapeKit{c: c, store: store, now: time.Now()}
}

// refresh is the per-frame hook: resolve shape's masks and hand them to the kit.
func (k *shapeKit) refresh(shape string) {
	k.c.Draw.SetShapeMasks(k.cache.Masks(k.store, shape, shapeTestTier, k.now))
}

// residentMasks probes every tier and role key for kind and counts the resident ones.
func (k *shapeKit) residentMasks(kind string) int {
	n := 0
	for tier := 0; tier < ShapeRadiusTiers; tier++ {
		for _, role := range []string{shapeRoleFill, shapeRoleStroke} {
			if page, ok := k.store.Get(shapeTexKey(kind, role, tier)); ok && page != nil {
				n++
			}
		}
	}
	return n
}

// TestChromeShapeMaskBuildAndBounded: building a shape uploads exactly tiers × 2 roles into the pinned tier and
// nothing past the tier cap (hard rule 4).
func TestChromeShapeMaskBuildAndBounded(t *testing.T) {
	k := newShapeKit(t)
	k.cache.build(k.store, ShapeRounded, k.now)

	want := ShapeRadiusTiers * 2
	if got := k.residentMasks(ShapeRounded); got != want {
		t.Fatalf("rounded masks resident = %d, want %d (tiers×roles)", got, want)
	}
	if _, ok := k.store.Get(shapeTexKey(ShapeRounded, shapeRoleFill, ShapeRadiusTiers)); ok {
		t.Fatalf("a tier beyond ShapeRadiusTiers=%d was uploaded", ShapeRadiusTiers)
	}
	ceiling := len(shapeMaskKinds) * ShapeRadiusTiers * 2
	total := 0
	for _, kind := range shapeMaskKinds {
		total += k.residentMasks(kind)
	}
	if total > ceiling {
		t.Fatalf("total shape masks = %d, exceeds bound %d", total, ceiling)
	}
}

// TestBuildShapeMasksIdempotent: building again replaces the pinned pages, so the resident count stays put.
func TestBuildShapeMasksIdempotent(t *testing.T) {
	k := newShapeKit(t)
	k.cache.build(k.store, ShapePillKey, k.now)
	first := k.residentMasks(ShapePillKey)
	k.cache.build(k.store, ShapePillKey, k.now)
	k.cache.build(k.store, ShapePillKey, k.now)
	second := k.residentMasks(ShapePillKey)
	if first != second || second != ShapeRadiusTiers*2 {
		t.Fatalf("rebuild changed resident count: %d then %d, want %d", first, second, ShapeRadiusTiers*2)
	}
}

// TestSharpDefaultNoShapedPath: sharp leaves the shaped path off and uploads no masks, so every draw site falls
// through to the plain Fill and Border.
func TestSharpDefaultNoShapedPath(t *testing.T) {
	k := newShapeKit(t)
	k.refresh(ShapeSharp)
	if k.c.Draw.shaped() || k.c.Draw.shape.Fill != nil || k.c.Draw.shape.Stroke != nil {
		t.Fatal("sharp must leave the masks unset")
	}
	if n := k.residentMasks(ShapeRounded) + k.residentMasks(ShapePillKey); n != 0 {
		t.Fatalf("sharp uploaded %d masks, want 0", n)
	}
	r := sdl.Rect{W: 40, H: 20}
	k.c.Draw.FillShaped(r, ColPanel)
	k.c.Draw.BorderShaped(r, ColAccent)
	if k.c.Draw.shaped() {
		t.Fatal("sharp FillShaped/BorderShaped must not enable the shaped path")
	}
}

// TestChromeShapeActivates: a pill preset with built masks turns the shaped path on with resident mask pointers.
func TestChromeShapeActivates(t *testing.T) {
	k := newShapeKit(t)
	k.refresh(ShapePillKey)
	if !k.c.Draw.shaped() || k.c.Draw.shape.Fill == nil || k.c.Draw.shape.Stroke == nil {
		t.Fatal("pill must resolve fill and stroke masks and enable the shaped path")
	}
	if !k.c.Draw.shape.Pill {
		t.Fatal("the pill preset must set the pill draw flag")
	}
}

// TestButtonColPillZeroAlloc: a shaped button with resident pill masks allocates nothing per draw.
func TestButtonColPillZeroAlloc(t *testing.T) {
	const runs = 200
	k := newShapeKit(t)
	k.refresh(ShapePillKey)
	if !k.c.Draw.shaped() {
		t.Skip("shape masks not resident headlessly")
	}
	c := k.c
	r := sdl.Rect{X: 20, Y: 20, W: 90, H: 26}
	id := ID("pill-button")
	draw := func() {
		c.Widgets.ButtonCol(id, r, "Play", ColPanel, ColPanelHi, ColAccent, ColText)
		c.Draw.FillShaped(r, ColPanel)
		c.Draw.BorderShaped(r, ColAccent)
	}
	draw() // warm the label cache and lazy renderer state
	if n := testing.AllocsPerRun(runs, draw); n != 0 {
		t.Fatalf("shaped ButtonCol/FillShaped allocates %.1f/op, want 0", n)
	}
}

// TestRefreshShapeMasksZeroAlloc: a settled per-frame resolve allocates nothing, and a store change resolves again
// instead of keeping freed pointers.
func TestRefreshShapeMasksZeroAlloc(t *testing.T) {
	const runs = 200
	k := newShapeKit(t)
	k.refresh(ShapePillKey)
	if !k.c.Draw.shaped() {
		t.Skip("shape masks not resident headlessly")
	}
	if n := testing.AllocsPerRun(runs, func() { k.refresh(ShapePillKey) }); n != 0 {
		t.Fatalf("settled refresh allocates %.1f/op, want 0", n)
	}
	k.cache.build(k.store, ShapePillKey, k.now) // same keys, new pages, new generation
	k.refresh(ShapePillKey)
	if !k.c.Draw.shaped() || k.cache.resolvedGen != k.store.Generation() {
		t.Fatalf("post-rebuild refresh resolved at generation %d, want the store's %d", k.cache.resolvedGen, k.store.Generation())
	}
}
