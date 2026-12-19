package uikit

import (
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
)

// truncateEllipsisASCII is the fallback marker for a face with no U+2026: three full stops.
const truncateEllipsisASCII = "..."

// Text.EllipsisFor returns the marker f can draw: U+2026, else three periods, else none.
// Empty is valid: a face with neither cannot mark a cut, and cutting silently beats drawing a box.
// A nil f, or a face in no built set, keeps U+2026.
// It asks f's own cmap, not the set's: every set ends with the embedded goregular, which covers both runes,
// while the draw uses the one face with no per-rune fallback. One cmap probe, only when a label did not fit.
func (tx *Text) EllipsisFor(f *ttf.Font) string {
	cov := tx.fonts.faceCover(f)
	if cov == nil {
		return TruncateEllipsis
	}
	return ellipsisForCoverage(
		coverHasRune(cov, &tx.fonts.sfntBuf, ellipsisRune),
		coverHasRune(cov, &tx.fonts.sfntBuf, fullStopRune),
	)
}

// ellipsisForCoverage is the ladder given the two cmap answers. No bundled face lacks only U+2026, so tests with
// real faces cannot reach the middle rung through Text.EllipsisFor.
func ellipsisForCoverage(hasEllipsis, hasFullStop bool) string {
	switch {
	case hasEllipsis:
		return TruncateEllipsis
	case hasFullStop:
		return truncateEllipsisASCII
	default:
		return ""
	}
}

// ellipsisRune / fullStopRune are the code points Text.EllipsisFor probes (hard rule 9).
const (
	ellipsisRune = '…' // U+2026 HORIZONTAL ELLIPSIS — AO2's marker
	fullStopRune = '.' // U+002E FULL STOP — the degrade target
)
