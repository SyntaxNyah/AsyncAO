package ui

import (
	_ "embed"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/helper/value"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
	"github.com/SyntaxNyah/AsyncAO/internal/update"
)

// The built-in What's New / version-history screen. It renders an embedded CHANGELOG.md, so every build ships its
// history offline; the entry matching update.Version is tagged installed. Wrapped lines are cached by width.

//go:embed assets/CHANGELOG.md
var changelogMD string

const (
	// changelogVersionGap is the larger space above a "## version" header.
	changelogVersionGap int32 = 20
	// changelogInstalledTag flags the running build's entry in the history.
	changelogInstalledTag = "    • installed"
	// changelogBackW is the Back button's width.
	changelogBackW int32 = 90
)

// buildChangelogBlocks styles the embedded changelog's blocks: "## " is a version header (tagged when it names the
// running build), "### " a sub-header, the "# " title is dropped (the screen shows its own). The file is shipped, not
// server input, so it needs no cap.
func buildChangelogBlocks() []uikit.MarkdownBlock {
	cur := strings.TrimPrefix(strings.TrimSpace(update.Version), "v")
	markInstalled := !update.IsDev()
	src := uikit.ParseMarkdown(changelogMD, uikit.ColText)
	out := make([]uikit.MarkdownBlock, 0, len(src))
	for _, b := range src {
		switch b.Level {
		case uikit.MarkdownTitle:
			continue
		case uikit.MarkdownSection:
			if markInstalled && changelogHeaderMatches(b.Text, cur) {
				b.Text += changelogInstalledTag
			}
			b.Color, b.Gap = uikit.ColAccent, changelogVersionGap
			if len(out) == 0 {
				b.Gap = 0 // a header opening the screen hugs the top hairline
			}
		case uikit.MarkdownSub:
			b.Color = uikit.ColTextDim
		}
		out = append(out, b)
	}
	return out
}

// changelogHeaderMatches reports whether a "## " header names the running
// version: its first whitespace-separated token, minus a leading "v", equals cur
// (already v-stripped). So "## v1.0.0 — 2026-06-27" matches cur "1.0.0".
func changelogHeaderMatches(title, cur string) bool {
	if cur == "" {
		return false
	}
	fields := strings.Fields(title)
	if len(fields) == 0 {
		return false
	}
	return strings.TrimPrefix(fields[0], "v") == cur
}

// markChangelogSeen records the current build version as seen when the What's New screen opens.
// Nothing shows "unread" any more; the stamp is the only record of which notes were seen.
func (a *App) markChangelogSeen() {
	{
		pv1 := strings.TrimSpace(update.Version)
		a.d.Prefs.Update(func(sn *config.Settings) {
			sn.ChangelogSeen = pv1
		})
	}
}

func (a *App) drawChangelog(w, h int32) {
	c := a.ctx
	c.Draw.Fill(sdl.Rect{X: 0, Y: 0, W: w, H: h}, uikit.ColBackground)

	// One text column; the header row sits on the same margins so the title, the text and Back line up.
	colW := w - 2*pad - uikit.ScrollBarW - 2*pad
	colW = value.Clamp(colW, 200, readingColumnMaxWidth)
	x0 := (w - uikit.ScrollBarW - colW) / 2
	if x0 < pad {
		x0 = pad
	}

	// Content starts below the app-chrome band.
	hdrY := a.topChromeH() + pad
	c.Text.Heading(x0, hdrY, "What's New — Version History", uikit.ColText)
	sub := "You're running AsyncAO " + strings.TrimSpace(update.Version)
	if update.IsDev() {
		sub = "You're running a development build"
	}
	c.Text.Label(x0, hdrY+30, sub, uikit.ColTextDim)
	if c.Widgets.Button(uikit.ID("App.drawChangelog/Back"), sdl.Rect{X: x0 + colW - changelogBackW, Y: hdrY, W: changelogBackW, H: btnH}, "Back") {
		a.navigation.Back()
		return
	}
	top := hdrY + 56
	c.Draw.Fill(sdl.Rect{X: x0, Y: top - 10, W: colW, H: 1}, uikit.ColPanelHi) // hairline under the header, column wide
	viewH := h - top - pad

	if a.changelogBlocks == nil {
		a.changelogBlocks = buildChangelogBlocks()
	}
	view := sdl.Rect{X: x0, Y: top, W: colW, H: viewH}
	contentH := c.Text.MarkdownHeight(a.changelogBlocks, colW) + pad

	a.changelogScroll -= c.Input.WheelIn(sdl.Rect{X: 0, Y: top, W: w, H: viewH}) * uikit.ScrollStepPx
	track := sdl.Rect{X: w - uikit.ScrollBarW - pad, Y: top, W: uikit.ScrollBarW, H: viewH}
	a.changelogScroll = c.Widgets.VScrollbar(uikit.ID("changelogbar"), track, a.changelogScroll, contentH, viewH)

	c.Text.DrawMarkdown(a.changelogBlocks, view, a.changelogScroll)
}
