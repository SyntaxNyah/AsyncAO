package ui

// Font-pick readout for the Debug panel's Fonts tab: it resolves the font and colour a live IC log row would,
// through the same calls drawICLogList makes, so a wrong-font row can be diagnosed from a screenshot.
// Only drawDebugFonts reads this; the normal IC and OOC draw calls nothing here.

import (
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	// debugFontRowCap bounds how many recent IC log entries the tab inspects (hard rule 4).
	debugFontRowCap = 24
	// debugFontTextCap bounds how much of a row's text the tab prints; the resolved font and colour are unaffected.
	debugFontTextCap = 48
)

// fontPickRow is one Fonts-tab line: what the real draw resolved for one recent IC log row.
type fontPickRow struct {
	text string // the row text as drawn (stamp + speaker + message), truncated to debugFontTextCap

	// setName, slot and slotOf are setIndexOf's answer for the resolved font;
	// slot and slotOf are -1 and 0 when it belongs to no scaled set.
	setName string
	slot    int
	slotOf  int
	// shared marks the font as the base face, which buildSet aliases across
	// every 100%-scale set with no custom chrome font, so setIndexOf is ambiguous for it.
	shared bool
	// covered is Fonts.CoversFace(font, text); false means this row draws through the per-glyph raster, not the fast path.
	covered bool

	color    sdl.Color
	colorSrc string // which branch of the real colour pipeline produced color
}

// icFontPickRows runs elemFontFor and Fonts.CoversFace, as drawICLogList's row loop does, on the latest IC log entries.
// It does not reproduce icWrapped's word-wrap: a wrapped message is inspected as the single unwrapped string.
func (a *App) icFontPickRows(out []fontPickRow) []fontPickRow {
	out = out[:0]
	ic := a.logs().IC()
	if len(ic) == 0 {
		return out
	}
	c := a.ctx
	showStamps := a.d.Prefs != nil && a.d.Prefs.Load().ICTimestamps
	// True only inside a theme's design canvas, the one case elemInkOr honours the theme's ic_chatlog_color.
	icInk := a.elemInkOr(uikit.ElemICChatlog, a.themeLay.valid, uikit.ColText)
	ghost := a.ghostLogSpan(nil) // the rows argument is unused (ghosttext.go) — nil is what a real caller passes too
	lo := 0
	if len(ic) > debugFontRowCap {
		lo = len(ic) - debugFontRowCap
	}
	for i := lo; i < len(ic); i++ {
		e := &ic[i]
		text := e.Text
		if showStamps && e.Stamp != "" {
			text = e.Stamp + "  " + text
		}
		font := a.elemFontFor(uikit.ElemICChatlog, a.logPct, text) // SAME call as screens.go's IC row loop
		covered := c.Fonts.CoversFace(font, text)                  // SAME gate logRowSplit/Text.LabelEmoji read

		col, src := icInk, "theme ink / default"
		if e.Color > 0 {
			col, src = render.TextColor(e.Color), "explicit \\cN"
		}
		if ghost.ghosted(0, i) {
			col, src = ghostInk(col, uikit.ColPanel), "ghosted (queued, not yet spoken)"
		}
		setName, slot, slotOf, shared := fontSetLabel(c, font)
		out = append(out, fontPickRow{
			text:     clampRunes(text, debugFontTextCap),
			setName:  setName,
			slot:     slot,
			slotOf:   slotOf,
			shared:   shared,
			covered:  covered,
			color:    col,
			colorSrc: src,
		})
	}
	return out
}

// fontSetLabel names the fontSet the kit resolves font to; it makes no pick of its own.
func fontSetLabel(c *uikit.Ctx, font *ttf.Font) (name string, slot, slotOf int, shared bool) {
	kind, elem, slot, slotOf, shared := c.Fonts.SetOf(font)
	switch kind {
	case uikit.FontSetNone:
		name = "(none - chrome/headless)"
	case uikit.FontSetChat:
		name = "chat"
	case uikit.FontSetLog:
		name = "log"
	case uikit.FontSetChrome:
		name = "chrome"
	case uikit.FontSetList:
		name = "list"
	case uikit.FontSetTheme:
		name = theme.FontElements[elem]
	default:
		name = "(unknown set)"
	}
	return name, slot, slotOf, shared
}
