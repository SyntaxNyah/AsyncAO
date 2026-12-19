package ui

import (
	"strings"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// TestBanActionSummary pins the human-readable ban/kick summary (the "ban someone 6 hours for
// disrespect" feedback): a ban names the duration + reason, a kick omits the duration, and an
// empty reason reads "no reason given".
func TestBanActionSummary(t *testing.T) {
	ban := banActionSummary(true, "[12] Phoenix", courtroom.BanDurationLabel(courtroom.Ban1Day), "trolling")
	for _, want := range []string{"Ban", "Phoenix", "trolling", " for "} {
		if !strings.Contains(ban, want) {
			t.Errorf("ban summary %q missing %q", ban, want)
		}
	}
	kick := banActionSummary(false, "[12] Phoenix", courtroom.BanDurationLabel(courtroom.Ban1Day), "")
	if !strings.Contains(kick, "Kick") {
		t.Errorf("kick summary should say Kick: %q", kick)
	}
	if strings.Contains(kick, " for ") {
		t.Errorf("kick summary must not mention a duration: %q", kick)
	}
	if !strings.Contains(kick, "no reason") {
		t.Errorf("empty reason should read 'no reason given': %q", kick)
	}
}

// TestBanBoxLayerBlocksOnlyItsFootprint pins the non-blocking moderation box through real clicks.
func TestBanBoxLayerBlocksOnlyItsFootprint(t *testing.T) {
	a := floatLayerProbeApp(t)
	const w, h = int32(1000), int32(800)
	a.activeScreen().banBoxKind = 1
	if a.courtModalOpen() {
		t.Error("the ban/kick box must NOT be a blocking modal — the courtroom stays live behind it")
	}
	r := a.banBoxRect(w, h)
	if floatProbeClick(a, w, h, floatProbeRect(r, true)) {
		t.Error("the widget beneath the ban box received its click")
	}
	if !floatProbeClick(a, w, h, floatProbeRect(r, false)) {
		t.Error("the ban box blocked a widget outside its footprint")
	}
	a.activeScreen().banBoxKind = 0
	if !floatProbeClick(a, w, h, floatProbeRect(r, true)) {
		t.Error("the closed ban box still blocked input")
	}
}

// TestBanBoxHidesDashboard proves the hidden dashboard publishes no input layer while its ban box is open.
func TestBanBoxHidesDashboard(t *testing.T) {
	a := floatLayerProbeApp(t)
	const w, h = int32(1000), int32(800)
	a.activeScreen().showModDash = true
	a.activeScreen().banBoxKind = 2
	dr := a.modDashRect(w, h)
	br := a.banBoxRect(w, h)
	probe := sdl.Rect{X: dr.X + 4, Y: dr.Y + 4, W: floatProbeW, H: floatProbeH}
	if uikit.PointIn(probe.X+1, probe.Y+1, br) {
		t.Skip("ban box overlaps the probed dashboard corner on this geometry")
	}
	if !floatProbeClick(a, w, h, probe) {
		t.Error("the hidden dashboard still blocked input while its ban box was open")
	}
}
