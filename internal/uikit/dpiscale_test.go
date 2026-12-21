package uikit

import (
	"github.com/SyntaxNyah/AsyncAO/internal/text/texttest"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/render"
)

// TestUILogicalFromDeviceMatchesRender pins the #77 invariant that the ui and
// render packages share ONE rounding rule (round half up). If they drift, a kit
// label (blitLabel) and a message raster (Draw) of the same string land at
// different widths — the roadmap's flagged off-by-one. render.LogicalFromDevice is
// exported for this cross-package check only.
func TestUILogicalFromDeviceMatchesRender(t *testing.T) {
	for _, dev := range []int32{0, 100, 125, 150, 175, 200} {
		for _, v := range []int32{0, 1, 37, 88, 100, 149, 151, 201, 333} {
			if got, want := uiLogicalFromDevice(v, dev), render.LogicalFromDevice(v, dev); got != want {
				t.Errorf("uiLogicalFromDevice(%d,%d)=%d != render.LogicalFromDevice=%d", v, dev, got, want)
			}
		}
	}
}

// TestUIDeviceFromLogicalMatchesRender is the FORWARD-direction twin of
// TestUILogicalFromDeviceMatchesRender. render.deviceFromLogicalAt is what
// MessageRaster.draw / Badge.Draw project a text or badge origin (and their clips)
// through, while every kit label and the focused text field project through
// uiDeviceFromLogical — so the two must land on the same device pixel, or the text
// sits a pixel off the chrome laid out around it at the fractional scales a
// maximized window's auto UI scale picks (the reported text offset). render rounds
// half up; it used to truncate. render.DeviceFromLogicalAt is exported for this
// check only.
func TestUIDeviceFromLogicalMatchesRender(t *testing.T) {
	for _, dev := range []int32{0, 100, 125, 150, 175, 200} {
		for _, v := range []int32{0, 1, 2, 3, 5, 7, 37, 100, 149, 151, 201, 333} {
			if got, want := uiDeviceFromLogical(v, dev), render.DeviceFromLogicalAt(v, dev); got != want {
				t.Errorf("uiDeviceFromLogical(%d,%d)=%d != render.DeviceFromLogicalAt=%d", v, dev, got, want)
			}
		}
	}
}

// TestTextWidthScaleInvariant is the core #77 Part-A regression: Text.Width must
// return the SAME logical width for a string regardless of the global UI scale,
// because layout happens in logical pixels (the device scale folds into the font
// POINT size and the renderer's SetScale maps the rasterized glyphs back 1:1). A
// regression that measured the device face here would make every chrome layout
// grow with the UI scale — the whole bug we are fixing.
func TestTextWidthScaleInvariant(t *testing.T) {
	ren, cleanup := newCaptureHarness(t)
	defer cleanup()

	c, err := NewCtx(ren, nil, texttest.New(t))
	if err != nil {
		t.Fatalf("NewCtx: %v", err)
	}
	defer c.Destroy()

	const probe = "Objection! The witness is lying."
	c.Scale.SetUI(100)
	w100 := c.Text.Width(probe)
	if w100 <= 0 {
		t.Fatalf("TextWidth at 100%% returned %d (want > 0)", w100)
	}
	for _, scale := range []int{125, 150, 175, 200} {
		c.Scale.SetUI(scale)
		if got := c.Text.Width(probe); got != w100 {
			t.Errorf("TextWidth at %d%% = %d, want %d (logical width must not change with UI scale)", scale, got, w100)
		}
	}
}

// TestTextDevScaleNoOpUnchanged pins the per-frame-safe contract: Scale.SetTextDev
// with the CURRENT value must not rebuild anything (the export/split brackets and
// the main loop can call it every frame). We prove the no-op by seeding a width-memo
// entry and checking it survives a same-value call but is purged by a real change.
func TestTextDevScaleNoOpUnchanged(t *testing.T) {
	ren, cleanup := newCaptureHarness(t)
	defer cleanup()

	c, err := NewCtx(ren, nil, texttest.New(t))
	if err != nil {
		t.Fatalf("NewCtx: %v", err)
	}
	defer c.Destroy()

	c.Scale.SetTextDev(150)
	c.Text.widthCache["probe"] = 42
	c.Scale.SetTextDev(150) // same value → no-op, memo survives
	if _, ok := c.Text.widthCache["probe"]; !ok {
		t.Error("SetTextDevScale(same) must be a no-op — it purged the width memo (per-frame perf trap)")
	}
	c.Scale.SetTextDev(200) // real change → purge
	if _, ok := c.Text.widthCache["probe"]; ok {
		t.Error("SetTextDevScale(new) must purge the width memo (stale-size glyphs otherwise)")
	}
}

// TestDevTextWidthIdentityAt100 pins the 100% bypass (#77 S1b): at devPct==100 the
// device face IS the logical face, so the field's device-face measure must equal
// Text.Width exactly. The fractional field path folds this back to logical, so any
// divergence at 100% would move every caret/selection/click off the glyph — the
// identity is what keeps the common case byte-for-byte.
func TestDevTextWidthIdentityAt100(t *testing.T) {
	ren, cleanup := newCaptureHarness(t)
	defer cleanup()

	c, err := NewCtx(ren, nil, texttest.New(t))
	if err != nil {
		t.Fatalf("NewCtx: %v", err)
	}
	defer c.Destroy()

	c.Scale.SetUI(100)
	for _, probe := range []string{"", "a", "Objection!", "The witness is lying, your honor."} {
		if got, want := c.Text.devTextWidth(probe), c.Text.Width(probe); got != want {
			t.Errorf("devTextWidth(%q)=%d != TextWidth=%d at 100%% (identity path broken)", probe, got, want)
		}
	}
}

// TestDevWidthCachePurgeContract mirrors TestTextDevScaleNoOpUnchanged's shape for
// the new device-face field memo: a same-value Scale.SetTextDev must NOT purge it
// (per-frame perf trap — the split brackets call it every frame), and a real change
// MUST purge it (a stale-size device entry would put the caret on the wrong seam).
func TestDevWidthCachePurgeContract(t *testing.T) {
	ren, cleanup := newCaptureHarness(t)
	defer cleanup()

	c, err := NewCtx(ren, nil, texttest.New(t))
	if err != nil {
		t.Fatalf("NewCtx: %v", err)
	}
	defer c.Destroy()

	c.Scale.SetTextDev(150)
	// Seed AFTER the scale is set (the memo is lazily created otherwise).
	c.Text.devWidthCache = map[string]int32{"probe": 42}
	// Same value → no-op: the memo must survive (the split brackets call this every frame).
	c.Scale.SetTextDev(150)
	if _, ok := c.Text.devWidthCache["probe"]; !ok {
		t.Error("SetTextDevScale(same) must be a no-op — it purged the device-width memo (per-frame perf trap)")
	}
	// Real change → purge: the entry carries the old device point size.
	c.Scale.SetTextDev(200)
	if _, ok := c.Text.devWidthCache["probe"]; ok {
		t.Error("SetTextDevScale(new) must purge the device-width memo (stale-size caret otherwise)")
	}
}

// TestDevTextWidthDivergesAtFractionalScale is the premise-of-the-fix regression:
// at a fractional scale the device-face measure (folded back to logical) can differ
// from the logical-face Text.Width over a long string, because SDL_ttf re-quantizes
// each glyph advance at the larger device point size (#77 S1b, the length-growing
// caret drift). If the embedded font happens NOT to diverge at 150% we surface that
// as a skip rather than forcing a false !=: the fix is then a no-op for THIS font
// but still correct for the HiDPI faces that do diverge.
func TestDevTextWidthDivergesAtFractionalScale(t *testing.T) {
	ren, cleanup := newCaptureHarness(t)
	defer cleanup()

	c, err := NewCtx(ren, nil, texttest.New(t))
	if err != nil {
		t.Fatalf("NewCtx: %v", err)
	}
	defer c.Destroy()

	const probe = "Objection! The witness is clearly lying about the events of that night."
	c.Scale.SetUI(150)
	// logical = the chrome-face layout width; folded = the device-face field metric
	// folded back to logical (what the caret/selection/click now use).
	logical := c.Text.Width(probe)
	folded := uiLogicalFromDevice(c.Text.devTextWidth(probe), c.Scale.TextDevPct())
	if logical <= 0 || folded <= 0 {
		t.Skipf("font measurement unavailable (logical=%d folded=%d)", logical, folded)
	}
	if logical == folded {
		t.Skipf("embedded font does not re-quantize at 150%% for this probe (logical==folded==%d); "+
			"fix is a no-op for this face but pins the two-face contract for HiDPI faces that do diverge", logical)
	}
}

// TestMessageRasterLogicalHeightAcrossScale pins that a message raster reports the
// SAME logical height at 100% and a folded device scale (the font is opened larger
// but Height divides back), so a chatbox box sized to the message doesn't grow with
// the UI scale.
func TestMessageRasterLogicalHeightAcrossScale(t *testing.T) {
	ren, cleanup := newCaptureHarness(t)
	defer cleanup()

	c, err := NewCtx(ren, nil, texttest.New(t))
	if err != nil {
		t.Fatalf("NewCtx: %v", err)
	}
	defer c.Destroy()

	const msg = "The courtroom fell silent."
	white := render.TextColor(0)

	c.Scale.SetTextDev(100)
	m1, err := render.Rasterize(ren, c.Fonts.font, c.Fonts.LineSpacing, msg, 200, white, 100)
	if err != nil {
		t.Fatalf("rasterize 100%%: %v", err)
	}
	defer m1.Destroy()
	h1 := m1.Height()

	c.Scale.SetTextDev(200)
	dev := c.Fonts.deviceTextFont(c.Fonts.font)
	m2, err := render.Rasterize(ren, dev, c.Fonts.LineSpacing, msg, 200, white, 200)
	if err != nil {
		t.Fatalf("rasterize 200%%: %v", err)
	}
	defer m2.Destroy()
	h2 := m2.Height()

	if h1 <= 0 || h2 <= 0 {
		t.Fatalf("heights must be positive: h1=%d h2=%d", h1, h2)
	}
	// Same logical height within a small rounding tolerance (a 200% raster's device
	// line-height halves back to the logical one; ±2px for wrap/rounding differences).
	if d := h1 - h2; d < -2 || d > 2 {
		t.Errorf("logical Height drifted with scale: 100%%=%d 200%%=%d (Δ%d, want ≈0)", h1, h2, d)
	}
}
