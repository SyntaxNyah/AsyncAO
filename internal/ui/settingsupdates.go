package ui

import (
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
	"github.com/SyntaxNyah/AsyncAO/internal/update"
)

const (
	// updBtnW is the width of the tab's buttons.
	updBtnW int32 = 190
	// updDateLayout shows the compile time in the viewer's zone, and updCheckedLayout the time of the last check.
	updDateLayout    = "2006-01-02 15:04"
	updCheckedLayout = "15:04"
)

func (a *App) drawSettingsUpdates(y, _ int32) int32 {
	c := a.ctx
	pad := a.formX
	w := a.formW2()
	build := update.Current()

	y = a.settingsSection(y, w, "Version")
	if update.IsDev() {
		c.Text.Heading(pad, y, "Development build", uikit.ColText)
	} else {
		a.versionHeading(y, build.Version, update.IsPrerelease(build.Version))
	}
	y += settHeadingH + settDetailGap
	y = a.settingsDesc(pad, y, buildDetails(build), uikit.ColTextDim)
	if text, col := a.updateStatus(); text != "" {
		y = a.settingsDesc(pad, y, text, col)
	}
	y += settDetailGap
	x := pad
	if !update.IsDev() {
		label := "Check for updates"
		if a.updateChecking {
			label = "Checking…"
		}
		if c.Widgets.Button(uikit.ID("App.drawSettingsUpdates").With(label), sdl.Rect{X: x, Y: y, W: updBtnW, H: btnH}, label) {
			a.startUpdateCheck()
		}
		x += updBtnW + settBtnGap
	}
	if c.Widgets.Button(uikit.ID("App.drawSettingsUpdates/Copy version info"), sdl.Rect{X: x, Y: y, W: updBtnW, H: btnH}, "Copy version info") {
		_ = sdl.SetClipboardText(versionReport(build))
		settings.statusLine = "Version info copied."
	}
	y += btnH + settBtnGap

	if rel := a.updateRel; rel != nil && !update.IsDev() {
		c.Draw.Fill(sdl.Rect{X: pad, Y: y, W: a.formW, H: 1}, uikit.ColPanelHi)
		y += settBtnGap + settDetailGap
		shown := rel.Tag
		if shown == "" {
			shown = rel.Version
		}
		a.versionHeading(y, shown, rel.Prerelease)
		y += settHeadingH + settDetailGap
		y = a.settingsDesc(pad, y, "New version available", uikit.ColTextDim)
		y += settDetailGap
		if c.Widgets.Button(uikit.ID("App.drawSettingsUpdates/Patch notes & install…"), sdl.Rect{X: pad, Y: y, W: updBtnW, H: btnH}, "Patch notes & install…") {
			a.openUpdateModal()
		}
		y += btnH + settBtnGap
	}
	y += settSectionGap

	y = a.settingsSection(y, w, "Options")
	upd := a.d.Prefs.Load().UpdateCheck
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsUpdates/Check for updates on launch"), pad, y, "Check for updates on launch", upd); next != upd {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.UpdateCheck = next })
	}
	y += settRowH
	pre := a.d.Prefs.Load().UpdatePrerelease
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsUpdates/Include pre-releases"), pad, y, "Include pre-releases", pre); next != pre {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.UpdatePrerelease = next })
		// Drop a stale offer; a check in flight is redone by pollUpdate.
		a.updateRel = nil
		a.closeUpdateModal()
		a.updateCheckedAt = time.Time{}
		a.updateCheckErr = ""
		a.startUpdateCheck()
	}
	y += settRowH
	y = a.settingsDesc(pad, y, "Off: stable releases only.", uikit.ColTextDim)
	y += settSectionGap
	return y
}

// buildDetails is the secondary line under the version: commit and compile time, or what is unknown.
func buildDetails(b update.Build) string {
	commit := b.ShortCommit()
	switch {
	case commit == "":
		commit = "commit unknown"
	case b.Modified:
		commit += " (modified)"
	}
	compiled := "build date unknown"
	if !b.BuiltAt.IsZero() {
		compiled = "built " + b.BuiltAt.Local().Format(updDateLayout)
	}
	return commit + "  ·  " + compiled
}

// versionHeading draws a version in the Text.Heading face with its Release or Pre-release pill.
func (a *App) versionHeading(y int32, version string, prerelease bool) {
	kind, bg := "Release", uikit.ColAccent
	if prerelease {
		kind, bg = "Pre-release", uikit.ColTierYellow
	}
	a.badgeHeading(y, version, kind, bg)
}

// updateStatus is the dim line under the build details; "" while an offer is shown below the divider.
func (a *App) updateStatus() (string, sdl.Color) {
	checked := ""
	if !a.updateCheckedAt.IsZero() {
		checked = "  ·  checked " + a.updateCheckedAt.Format(updCheckedLayout)
	}
	switch {
	case update.IsDev():
		return "Development builds don't update.", uikit.ColTextDim
	case a.updateChecking:
		return "Checking for updates…", uikit.ColTextDim
	case a.updateRel != nil:
		return "", uikit.ColTextDim
	case a.updateCheckErr != "":
		return "Check failed: " + a.updateCheckErr, uikit.ColDanger
	case a.updateCheckedAt.IsZero():
		return "Not checked yet", uikit.ColTextDim
	default:
		return "Up to date" + checked, uikit.ColTextDim
	}
}

// versionReport is the one-line build description for bug reports.
func versionReport(b update.Build) string {
	s := "AsyncAO " + b.Version
	if c := b.ShortCommit(); c != "" {
		s += ", commit " + c
		if b.Modified {
			s += " (modified)"
		}
	}
	if !b.BuiltAt.IsZero() {
		s += ", built " + b.BuiltAt.UTC().Format(time.RFC3339)
	}
	return s
}
