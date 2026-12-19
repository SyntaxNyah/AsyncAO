package uikit

import (
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"golang.org/x/image/font/sfnt"
)

// faceCover is the cmap of the one face f, or nil (don't guess) when f is nil, in no built set, or failed to parse.
// The index of f in its set picks its cover because buildSet appends fonts and covers in lockstep.
func (fo *Fonts) faceCover(f *ttf.Font) *sfnt.Font {
	if f == nil {
		return nil
	}
	s := fo.setOf(f)
	if s == nil {
		return nil
	}
	for i, cand := range s.fonts {
		if cand == f {
			return coverAt(s.cover, i)
		}
	}
	return nil
}
