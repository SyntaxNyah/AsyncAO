package ui

import (
	"context"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/platform"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// Broad-Unicode text fallback faces are resolved by family through FontDatabase and read off-thread after the first
// non-ASCII rune. They join the per-size sets after the embedded font, so Latin keeps the embedded look.
func (a *App) ensureFallbackFontLoad() {
	if a.fallbackLoadStarted {
		return
	}
	a.fallbackLoadStarted = true
	families := platform.SystemFonts().FallbackFamilies
	if len(families) == 0 {
		return
	}
	db := a.d.FontDatabase
	a.fallbackFontRes.Start("fallback font load", func(context.Context) ([][]byte, error) {
		return loadFontFamilies(db, families), nil
	})
}

// fontWorkPending reports font work the next frame has to start. Finished one-shot loads schedule their own poll.
func (a *App) fontWorkPending() bool {
	if a.ctx != nil && a.ctx.Fonts.WorkPending() {
		return true
	}
	return len(a.discoveryRes) > 0
}

// pollFallbackFont installs the broad fallback faces on the render thread once their bytes land, forcing a chat
// re-raster so a visible message with tofu runes repaints.
func (a *App) pollFallbackFont() {
	if data, err, ok := a.fallbackFontRes.Take(); ok && err == nil && len(data) > 0 {
		a.ctx.Fonts.SetFallbacks(data)
		a.stage().InvalidateChatText() // re-raster the visible message with the broader coverage
	}
}

// cjkFontFamilies picks the first available Han (+ Kana) family by the Japanese-first order, then a distinct Chinese
// Han family as a CN-coverage backstop, then the first Korean family. At most two Han faces keeps the CJK tier bounded.
// It waits for the index, so the caller must be off the render thread.
func cjkFontFamilies(db *uikit.FontDatabase) []string {
	fonts := platform.SystemFonts()
	families := make([]string, 0, len(fonts.CJKHanFamilies)+len(fonts.CJKChineseBackstopFamilies)+len(fonts.CJKHangulFamilies))
	families = append(families, fonts.CJKHanFamilies...)
	families = append(families, fonts.CJKChineseBackstopFamilies...)
	families = append(families, fonts.CJKHangulFamilies...)
	return cjkFontFamiliesFromFaces(fonts, resolveFontFaces(db, families, nil))
}

func cjkFontFamiliesFromFaces(fonts platform.Fonts, faces map[string]uikit.FontFace) []string {
	var out []string
	han := firstResolvedFontFamily(fonts.CJKHanFamilies, faces)
	if han != "" {
		out = append(out, han)
	}
	if cn := firstResolvedFontFamily(fonts.CJKChineseBackstopFamilies, faces); cn != "" && cn != han {
		out = append(out, cn)
	}
	if kr := firstResolvedFontFamily(fonts.CJKHangulFamilies, faces); kr != "" {
		out = append(out, kr)
	}
	return out
}

func firstResolvedFontFamily(families []string, faces map[string]uikit.FontFace) string {
	for _, family := range families {
		if _, ok := faces[strings.TrimSpace(family)]; ok {
			return strings.TrimSpace(family)
		}
	}
	return ""
}

// ensureCJKFontLoad reads the CJK faces once, off-thread, the first time a CJK rune is drawn. Its guard is separate
// from the broad-fallback one so a European non-ASCII name cannot consume the CJK request.
func (a *App) ensureCJKFontLoad() {
	if a.cjkLoadStarted {
		return
	}
	a.cjkLoadStarted = true
	db := a.d.FontDatabase
	a.cjkFontRes.Start("CJK font load", func(context.Context) ([][]byte, error) {
		return loadFontFamilies(db, cjkFontFamilies(db)), nil
	})
}

// pollCJKFont installs the CJK faces on the render thread once their bytes land, re-rastering the visible message.
func (a *App) pollCJKFont() {
	if data, err, ok := a.cjkFontRes.Take(); ok && err == nil && len(data) > 0 {
		a.ctx.Fonts.SetCJK(data)
		a.stage().InvalidateChatText()
	}
}
