package ui

import (
	"context"
	"os"

	"github.com/SyntaxNyah/AsyncAO/internal/platform"
)

// Broad-Unicode text fallback fonts. The embedded chat font (goregular) covers only Latin-ish ranges, so Cyrillic,
// Greek, symbols and other scripts rendered as tofu. These system fonts are read off-thread at launch and appended
// after the embedded font, so Latin keeps the embedded look and only runes goregular lacks fall through to a
// covering face. This is whole-message script coverage via pickFont's "first chain font that covers every rune"
// rule, separate from the per-glyph colour-emoji fallback (seguiemj).

// ensureFallbackFontLoad reads the present system fallback fonts once, off-thread, landing their bytes on
// fallbackFontRes. Idempotent (fallbackLoadStarted); eager rather than lazy like the emoji face, since script gaps
// are common.
func (a *App) ensureFallbackFontLoad() {
	if a.fallbackLoadStarted {
		return
	}
	a.fallbackLoadStarted = true
	cands := platform.SystemFonts().Fallback
	if len(cands) == 0 {
		return
	}
	a.fallbackFontRes.Start("fallback font load", func(context.Context) ([][]byte, error) {
		return loadFontFiles(cands), nil
	})
}

// fontWorkPending reports font work the next frame has to start. Finished one-shot loads schedule their own poll.
func (a *App) fontWorkPending() bool {
	if a.ctx != nil && a.ctx.Fonts.WorkPending() {
		return true
	}
	return len(a.censusRes) > 0
}

// loadFontFiles reads the font files that exist off the render thread.
func loadFontFiles(paths []string) [][]byte {
	var data [][]byte
	for _, p := range paths {
		if b, err := os.ReadFile(p); err == nil && len(b) > 0 && len(b) <= fontFileMaxBytes {
			data = append(data, b)
		}
	}
	return data
}

// pollFallbackFont installs the broad fallback faces on the render thread once their bytes land, forcing a chat
// re-raster so a visible message with tofu runes repaints.
func (a *App) pollFallbackFont() {
	if data, err, ok := a.fallbackFontRes.Take(); ok && err == nil && len(data) > 0 {
		a.ctx.Fonts.SetFallbacks(data)
		a.stage().InvalidateChatText() // re-raster the visible message with the broader coverage
	}
}

// firstReadable returns the first path in cands that exists and is a readable file, or "". Split out so cjkFontList's
// ordering is testable with an injected predicate (firstReadableFunc).
func firstReadable(cands []string) string {
	return firstReadableFunc(cands, fileReadable)
}

// firstReadableFunc is firstReadable with an injectable existence predicate.
func firstReadableFunc(cands []string, exists func(string) bool) string {
	for _, p := range cands {
		if exists(p) {
			return p
		}
	}
	return ""
}

// cjkFontList picks the CJK faces to load: the first present Han (+ Kana) face by the Japanese-first order, then a
// distinct Chinese Han face as a CN-coverage backstop, then the first present Korean face. At most two Han faces
// keeps the CJK tier near 50 MB, loaded lazily on a CJK line. os.Stat (disk), so off-thread only.
func cjkFontList() []string {
	fonts := platform.SystemFonts()
	var out []string
	han := firstReadable(fonts.CJKHan)
	if han != "" {
		out = append(out, han)
	}
	// Chinese backstop for the Simplified-only Han Yu Gothic's cmap lacks, unless the Japanese pick is already a
	// Chinese face.
	if cn := firstReadable(fonts.CJKChineseBackstop); cn != "" && cn != han {
		out = append(out, cn)
	}
	if kr := firstReadable(fonts.CJKHangul); kr != "" {
		out = append(out, kr) // Korean Hangul — not in the Han faces
	}
	return out
}

func fileReadable(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}

// ensureCJKFontLoad reads the CJK faces once, off-thread, the first time a CJK rune is drawn. Its guard
// (cjkLoadStarted) is separate from the broad-fallback one: a session usually hits a European non-ASCII name before
// any CJK, and sharing the guard would stop CJK from ever loading.
func (a *App) ensureCJKFontLoad() {
	if a.cjkLoadStarted {
		return
	}
	a.cjkLoadStarted = true
	a.cjkFontRes.Start("CJK font load", func(context.Context) ([][]byte, error) {
		return loadFontFiles(cjkFontList()), nil // cjkFontList stats files, so it runs off-thread too
	})
}

// pollCJKFont installs the CJK faces on the render thread once their bytes land, re-rastering the visible message.
func (a *App) pollCJKFont() {
	if data, err, ok := a.cjkFontRes.Take(); ok && err == nil && len(data) > 0 {
		a.ctx.Fonts.SetCJK(data)
		a.stage().InvalidateChatText()
	}
}
