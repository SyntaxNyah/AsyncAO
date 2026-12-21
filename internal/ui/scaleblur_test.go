package ui

// The "everything above 1345x840 goes blurry" report: autoScaleRefWidth/Height are 1280x800 and the auto scale snaps
// to config.UIScaleStepPercent, so 1344x840 is the first window size that leaves 100%, and from there the renderer
// multiplies every frame by 1.05. The text must be rasterized at that scale, not stretched to it.

import (
	"github.com/SyntaxNyah/AsyncAO/internal/text/texttest"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// autoScaleStepW / autoScaleStepH are the FIRST window size that leaves 100%,
// derived from the production constants rather than typed as 1344x840 — a test that
// hardcoded the tester's numbers would go quiet the day the reference size moved.
// (config.MinAutoUIScalePercent is the auto floor, 100 — NOT MinUIScalePercent,
// which is the 75% floor of the MANUAL slider and never governs this path.)
var (
	autoScaleStepW = int32(autoScaleRefWidth) * (config.MinAutoUIScalePercent + config.UIScaleStepPercent) / config.MinAutoUIScalePercent
	autoScaleStepH = int32(autoScaleRefHeight) * (config.MinAutoUIScalePercent + config.UIScaleStepPercent) / config.MinAutoUIScalePercent
)

// scaleTestApp is a full test App with a REAL Ctx (fonts + renderer), which the device
// font rebuild needs.
func scaleTestApp(t *testing.T) *App {
	t.Helper()
	ren, cleanup := newCaptureHarness(t)
	t.Cleanup(cleanup)
	c, err := uikit.NewCtx(ren, nil, texttest.New(t))
	if err != nil {
		t.Fatalf("NewCtx: %v", err)
	}
	t.Cleanup(c.Destroy)
	a := newTestApp(t, fullTestApp, nil)
	a.ctx = c
	return a
}

func TestAutoScaleStepRerastersTextAtDeviceScale(t *testing.T) {
	a := scaleTestApp(t)
	c := a.ctx
	a.d.Prefs.Update(func(sn *config.Settings) { sn.UIScaleAutoOn = true })

	// One pixel UNDER the step on both axes: still 100%, still 1:1, nothing stretched.
	a.SetAutoScaleFromWindow(autoScaleStepW-1, autoScaleStepH-1)
	if a.detectedScalePct != config.MinAutoUIScalePercent {
		t.Fatalf("window %dx%d detected %d%%, want %d%% — the step moved",
			autoScaleStepW-1, autoScaleStepH-1, a.detectedScalePct, config.MinAutoUIScalePercent)
	}
	if c.Scale.TextDevPct() != int32(config.MinAutoUIScalePercent) {
		t.Fatalf("textDevPct = %d at 100%% UI scale, want %d", c.Scale.TextDevPct(), config.MinAutoUIScalePercent)
	}

	// The step itself. The renderer is about to draw the whole frame at 105%; the
	// fonts MUST be reopened at 105% or every glyph on screen becomes a 100% raster
	// stretched up — which is the reported blur.
	a.SetAutoScaleFromWindow(autoScaleStepW, autoScaleStepH)
	want := config.MinAutoUIScalePercent + config.UIScaleStepPercent
	if a.detectedScalePct != want {
		t.Fatalf("window %dx%d detected %d%%, want %d%%", autoScaleStepW, autoScaleStepH, a.detectedScalePct, want)
	}
	if int(c.Scale.TextDevPct()) != a.detectedScalePct {
		t.Errorf("textDevPct = %d but the frame draws at %d%% — text would rasterize at one scale and blit at another (the #77 wiring is cut)",
			c.Scale.TextDevPct(), a.detectedScalePct)
	}
}

// F1 continued — "blur is still there" after v1.93.0/12d1965. That fix reached
// only Text.LabelEmoji/labelCoveringCentered's RARE emoji/mixed-script raster branch,
// the text field's own emoji-fallback branch, and reaction badges. It never
// touched Text.blitLabel (text_draw.go), the single choke point every plain
// Text.Label/Text.Heading/Text.LabelClipped*/Widgets.Button/Widgets.Checkbox/
// Dropdowns.Show/Tips.Tooltip call in the client draws through — including the
// exact widgets in the report's own screenshot (Settings > WINDOW: a
// Widgets.Checkbox, a Text.Label, a Widgets.Button, a Text.Label). Text.blitLabel
// now carries the same device-exact bracket (Text.blitLabelExact), gated the same way
// MessageRaster/Badge already are (uiDeviceExactAt).
