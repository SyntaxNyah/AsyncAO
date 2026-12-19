package ui

// Self-update UI: the launch check and the What's New modal. handleUpdateInput runs before
// the screens draw because the kit has one per-frame click bool a modal must consume first.

import (
	"context"
	"os"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/netproxy"
	"github.com/SyntaxNyah/AsyncAO/internal/platform"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
	"github.com/SyntaxNyah/AsyncAO/internal/update"
)

const (
	// updateModalW/H are the What's New panel's smallest size; it grows with the window up to updateModalMaxW/H.
	updateModalW    int32 = 560
	updateModalH    int32 = 420
	updateModalMaxW int32 = 760
	updateModalMaxH int32 = 640
	// updateModalMargin keeps the panel off the window edges.
	updateModalMargin int32 = 40
	// updateModalInset is the panel's inner margin.
	updateModalInset int32 = 16
	// updateNotesTop is the notes' offset below the panel top, under the title and "What's new:".
	updateNotesTop int32 = 66
	// updateButtonsH is the button row's height plus the gap and status line above it.
	updateButtonsH int32 = 60
	// updateNotesMaxBlocks bounds the patch notes' headings, bullets and paragraphs; the overflow is on the release page.
	updateNotesMaxBlocks = 200
)

// updateCheckResult is one finished check; prerelease says whether it asked for pre-releases, so a toggle mid-check drops it.
type updateCheckResult struct {
	rel        *update.Release
	err        error
	prerelease bool
}

// maybeKickUpdateCheck fires the launch probe once, on the first frame, to keep it off the boot path.
func (a *App) maybeKickUpdateCheck() {
	if a.updateChecked {
		return
	}
	a.updateChecked = true
	// Clear a leftover .old backup off the render thread, even when update checks are disabled.
	go func() {
		if exe, err := os.Executable(); err == nil {
			update.CleanupOldBundle(exe)
		}
	}()
	a.tickPrereleaseOnce(update.Version)
	if a.d.Prefs.Load().UpdateCheck {
		a.startUpdateCheck()
	}
}

// tickPrereleaseOnce ticks "Include pre-releases" on a pre-release build's first launch, so the first check
// doesn't offer the way back to stable; unticking holds until a different pre-release runs.
func (a *App) tickPrereleaseOnce(version string) {
	if !update.IsPrerelease(version) || a.d.Prefs.Load().PrereleaseTickedFor == version {
		return
	}
	a.d.Prefs.Update(func(sn *config.Settings) {
		sn.UpdatePrerelease = true
		sn.PrereleaseTickedFor = version
	})
}

// startUpdateCheck runs one check off-thread; it does nothing while a check or install runs.
func (a *App) startUpdateCheck() {
	if a.updateChecking || a.updateBusy || a.updateStaged {
		return
	}
	a.updateChecking = true
	a.updateCheckErr = ""
	res := a.updateRes
	prerelease := a.d.Prefs.Load().UpdatePrerelease // read on the render thread; the goroutine only captures the bool
	client := a.sockets().Current().Client(netproxy.Web, 0)
	go func() {
		// assetMatch picks this platform's one swappable binary; a bare GOOS match could grab a .zip bundle.
		match := update.SelfUpdateAssetMatch(platform.SystemProbe{}.GOOS())
		out := updateCheckResult{prerelease: prerelease}
		out.rel, out.err = update.Check(context.Background(), client, "", update.Version, match, prerelease)
		res <- out
		uikit.PushWake() // wake the loop so pollUpdate surfaces the result at idle=0
	}()
}

// pollUpdate drains a finished check and opens the modal when a release was found.
func (a *App) pollUpdate() {
	select {
	case out := <-a.updateRes:
		a.updateChecking = false
		a.Scheduler.Invalidate(reasonDamage) // the Updates tab or modal changed: force a redraw at idle=0
		if out.prerelease != a.d.Prefs.Load().UpdatePrerelease {
			a.startUpdateCheck() // the pre-release choice changed mid-check: ask the one now chosen
			break
		}
		a.updateCheckedAt = a.now()
		if out.err != nil {
			a.updateCheckErr = out.err.Error() // the launch check stays silent; only the Updates tab shows it
			break
		}
		a.updateRel = out.rel
		if out.rel == nil {
			a.updateShow = false
			break
		}
		a.updateShow = true
	default:
	}
	select {
	case err := <-a.updateApplyRes:
		a.updateBusy = false
		a.Scheduler.Invalidate(reasonDamage) // download/stage finished ("Restart to apply" or an error): force a redraw so the button updates at idle=0 instead of staying "Downloading…"
		if err != nil {
			a.updateErr = "Update failed: " + err.Error()
		} else {
			a.updateStaged = true // new binary in place; restart to apply
		}
	default:
	}
}

// startSelfUpdate downloads the release asset, verifies it against SHA256SUMS when published, and stages the swap
// off-thread, reporting on updateApplyRes. A bad checksum aborts; with no asset or a read-only install it opens the
// release page.
func (a *App) startSelfUpdate() {
	if a.updateBusy || a.updateStaged || a.updateRel == nil {
		return
	}
	if a.updateRel.AssetURL == "" {
		if a.updateRel.PageURL != "" {
			a.openBrowser(a.updateRel.PageURL)
		}
		a.updateErr = "This release has no downloadable build for your platform — opened the release page."
		return
	}
	exe, err := os.Executable()
	if err != nil || !update.TargetWritable(exe) {
		if a.updateRel.PageURL != "" {
			a.openBrowser(a.updateRel.PageURL)
		}
		a.updateErr = "Can't self-update here (read-only install) — opened the release page."
		return
	}
	a.updateBusy = true
	a.updateErr = ""
	url := a.updateRel.AssetURL
	sumsURL := a.updateRel.SumsURL
	assetName := a.updateRel.AssetName
	res := a.updateApplyRes
	client := a.sockets().Current().Client(netproxy.Web, 0)
	go func() {
		defer uikit.PushWake() // wake the event-driven loop so pollUpdate surfaces the result (Restart-to-apply / error) at idle=0
		layout := platform.UpdateLayoutFor(platform.CurrentOS())
		if layout.Bundle {
			res <- applyBundleUpdate(client, url, sumsURL, assetName, exe, layout.LibSubdir)
			return
		}
		res <- applyBinaryUpdate(client, url, sumsURL, assetName, exe)
	}()
}

// applyBinaryUpdate is the single-binary path (Linux AppImage): download, verify, stage-replace.
func applyBinaryUpdate(client update.Doer, url, sumsURL, assetName, exe string) error {
	staged := update.StagedPath(exe)
	if _, err := update.Download(context.Background(), client, url, staged); err != nil {
		return err
	}
	// A release without a checksum manifest (SumsURL == "") is not verified; one that ships sums must match,
	// otherwise the partial download is deleted and the error shown.
	if sumsURL != "" {
		wantHex, err := update.FetchSums(context.Background(), client, sumsURL, assetName)
		if err != nil {
			_ = os.Remove(staged)
			return err
		}
		if err := update.VerifyChecksum(staged, wantHex); err != nil {
			_ = os.Remove(staged)
			return err
		}
	}
	if err := update.StageReplace(staged, exe, update.BackupPath(exe)); err != nil {
		_ = os.Remove(staged)
		return err
	}
	// Unix unlinks the old exe at once; on Windows it stays locked, so the next launch's CleanupOldBundle finishes.
	update.CleanupOldVersion(exe)
	return nil
}

// applyBundleUpdate is the bundle path (Windows DLL zip, macOS tarball): download, verify, extract, stage-replace the
// binary and every runtime library. libSubdir is "" on Windows and "lib" on macOS.
func applyBundleUpdate(client update.Doer, url, sumsURL, assetName, exe, libSubdir string) error {
	archivePath := update.StagedPath(exe) + ".archive"
	defer os.Remove(archivePath)
	if _, err := update.Download(context.Background(), client, url, archivePath); err != nil {
		return err
	}
	if sumsURL != "" {
		wantHex, err := update.FetchSums(context.Background(), client, sumsURL, assetName)
		if err != nil {
			return err
		}
		if err := update.VerifyChecksum(archivePath, wantHex); err != nil {
			return err
		}
	}
	stagingDir := update.StagedPath(exe) + ".d"
	_ = os.RemoveAll(stagingDir)
	defer os.RemoveAll(stagingDir)
	if err := os.MkdirAll(stagingDir, 0o755); err != nil {
		return err
	}
	if strings.HasSuffix(strings.ToLower(assetName), ".tar.gz") {
		if err := update.ExtractTarGz(archivePath, stagingDir); err != nil {
			return err
		}
	} else {
		if err := update.ExtractZip(archivePath, stagingDir); err != nil {
			return err
		}
	}
	if err := update.StageBundle(stagingDir, exe, libSubdir); err != nil {
		return err
	}
	update.CleanupOldBundle(exe)
	return nil
}

// requestRelaunch flags a relaunch and quits via SDL_QUIT; the new binary starts after the main loop exits
// and prefs are flushed, so the two instances never fight over the prefs file.
func (a *App) requestRelaunch() { a.RequestRelaunch(nil, false) }

// RequestRelaunch quits cleanly and restarts with args after state is saved.
// keepTabs saves open tabs even with restore-on-launch off, so a GPU-loss relaunch keeps the user's servers.
func (a *App) RequestRelaunch(args []string, keepTabs bool) {
	a.relaunchOnExit, a.relaunchArgs, a.relaunchKeepTabs = true, args, keepTabs
	_, _ = sdl.PushEvent(&sdl.QuitEvent{Type: sdl.QUIT})
}

// RelaunchRequest says whether the client should start again after it exits, and with which arguments.
func (a *App) RelaunchRequest() ([]string, bool) { return a.relaunchArgs, a.relaunchOnExit }

// updateModalRects lays out the What's New panel, shared by the input pass and the overlay draw.
func updateModalRects(w, h int32) (panel, notes, getBtn, laterBtn sdl.Rect) {
	pw := min(max(w-2*updateModalMargin, updateModalW), updateModalMaxW)
	ph := min(max(h-2*updateModalMargin, updateModalH), updateModalMaxH)
	panel = sdl.Rect{X: (w - pw) / 2, Y: (h - ph) / 2, W: pw, H: ph}
	inner := panel.W - 2*updateModalInset
	notes = sdl.Rect{X: panel.X + updateModalInset, Y: panel.Y + updateNotesTop, W: inner - uikit.ScrollBarW - scrollBarGap,
		H: panel.H - updateNotesTop - updateButtonsH}
	btnY := panel.Y + panel.H - updateModalInset - btnH
	getBtn = sdl.Rect{X: panel.X + updateModalInset, Y: btnY, W: 220, H: btnH}
	laterBtn = sdl.Rect{X: panel.X + panel.W - updateModalInset - 100, Y: btnY, W: 100, H: btnH}
	return panel, notes, getBtn, laterBtn
}

// handleUpdateInput consumes the modal's clicks before the screens see them.
// The modal hit-tests with raw PointIn because updateModalFence makes Hovering() false everywhere, itself included.
func (a *App) handleUpdateInput(w, h int32) {
	if a.updateRel == nil {
		return
	}
	c := a.ctx
	if !a.updateShow {
		return
	}
	panel, notes, getBtn, laterBtn := updateModalRects(w, h)
	// Consume the wheel so the list behind the scrim doesn't also scroll; WheelIn is Hovering()-based and fenced.
	if c.Wheel() != 0 && c.MouseIn(notes) {
		a.updateScroll -= c.Wheel() * uikit.ScrollStepPx
		if a.updateScroll < 0 {
			a.updateScroll = 0
		}
		c.ClearWheel()
	}
	// The persistent fence also covers this input pass, so suspend it only while the modal registers its own widgets.
	modal := c.SuspendModal()
	getPress := c.Pressable(uikit.ID("App.handleUpdateInput/get"), getBtn, uikit.PressOpts{})
	laterPress := c.Pressable(uikit.ID("App.handleUpdateInput/later"), laterBtn, uikit.PressOpts{})
	// The buttons win their presses; this registers only the blank panel around them.
	c.Pressable(uikit.ID("App.handleUpdateInput/panel"), panel, uikit.PressOpts{})
	outside := c.TakePressOutside(panel)
	c.RestoreModal(modal)
	// Esc closes via closeTopOverlay.
	switch {
	case getPress.Clicked:
		if a.updateStaged {
			a.requestRelaunch() // "Restart to apply": relaunch into the new binary
		} else if !a.updateBusy {
			a.startSelfUpdate() // download, verify, staged swap (or degrade)
		}
	case laterPress.Clicked:
		a.updateShow = false
	case outside:
		a.updateShow = false // press off the panel dismisses
	}
}

// updateModalFence sets the kit's modal fence while the modal is up so nothing under the scrim reacts.
// It is released the frame after the modal closes; a stuck modalOn would freeze the whole UI.
func (a *App) updateModalFence(c *uikit.Ctx) {
	if a.updateRel != nil && a.updateShow {
		c.SetModal(true)
		a.updateFenceOn = true
	} else if a.updateFenceOn {
		c.SetModal(false) // modal just closed → release the persistent fence
		a.updateFenceOn = false
	}
}

// drawUpdateAvailable paints the What's New modal while it is open.
func (a *App) drawUpdateAvailable(w, h int32) {
	if a.updateRel == nil {
		return
	}
	if !a.updateShow {
		return
	}
	c := a.ctx

	panel, notes, getBtn, laterBtn := updateModalRects(w, h)
	c.Fill(sdl.Rect{X: 0, Y: 0, W: w, H: h}, sdl.Color{A: 150}) // scrim
	c.Fill(panel, sdl.Color{R: 12, G: 12, B: 18, A: 245})
	c.Border(panel, uikit.ColAccent)
	kind := "Update "
	if a.updateRel.Prerelease {
		kind = "Pre-release "
	}
	c.Heading(notes.X, panel.Y+updateModalInset, kind+a.updateRel.Version+" available", uikit.ColText)
	c.Label(notes.X, panel.Y+updateModalInset+30, "What's new:", uikit.ColAccent)

	// The release notes are the changelog's markdown: headings bold, bullets with a hanging indent, bold runs inline.
	blocks := a.updateNotesBlocks()
	contentH := c.MarkdownHeight(blocks, notes.W)
	track := sdl.Rect{X: notes.X + notes.W + scrollBarGap, Y: notes.Y, W: uikit.ScrollBarW, H: notes.H}
	modal := c.SuspendModal()
	a.updateScroll = c.VScrollbar(uikit.ID("updatenotesbar"), track, a.updateScroll, contentH, notes.H)
	c.RestoreModal(modal)
	c.DrawMarkdown(blocks, notes, a.updateScroll)

	statusY := getBtn.Y - 20
	switch {
	case a.updateErr != "":
		c.LabelClipped(notes.X, statusY, panel.W-2*updateModalInset, a.updateErr, uikit.ColDanger)
	case a.updateStaged:
		c.LabelClipped(notes.X, statusY, panel.W-2*updateModalInset, "Installed - restart AsyncAO to finish updating.", uikit.ColAccent)
	case a.updateBusy:
		c.Label(notes.X, statusY, "Downloading and installing...", uikit.ColTextDim)
	}
	getLabel := "Download & Install…"
	switch {
	case a.updateBusy:
		getLabel = "Downloading..."
	case a.updateStaged:
		getLabel = "Restart to apply"
	}
	a.drawUpdateButton(getBtn, getLabel)
	a.drawUpdateButton(laterBtn, "Close")
}

// updateNotesBlocks is the release body as markdown blocks with bold headings, capped at updateNotesMaxBlocks (the rest
// is on the release page), parsed once per release.
func (a *App) updateNotesBlocks() []uikit.MarkdownBlock {
	if a.updateNotesFor == a.updateRel {
		return a.updateNotes
	}
	blocks := uikit.ParseMarkdown(a.updateRel.Notes, uikit.ColText)
	if len(blocks) > updateNotesMaxBlocks {
		blocks = blocks[:updateNotesMaxBlocks]
	}
	for i := range blocks {
		blocks[i].Bold = blocks[i].Level > 0
	}
	a.updateNotes, a.updateNotesFor = blocks, a.updateRel
	return blocks
}

// drawUpdateButton paints one modal button; raw PointIn because Hovering() is false under the modal fence.
func (a *App) drawUpdateButton(r sdl.Rect, label string) {
	c := a.ctx
	bg := uikit.ColPanelHi
	if c.MouseIn(r) {
		bg = uikit.ColAccent
	}
	c.Fill(r, bg)
	c.Border(r, uikit.ColAccent)
	c.Label(r.X+10, r.Y+(r.H-16)/2, label, uikit.ColText)
}
