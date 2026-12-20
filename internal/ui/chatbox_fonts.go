package ui

import (
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

// chatboxFontSource adds a skin's memory-resident @font-face files to the shared font pipeline.
type chatboxFontSource struct {
	*MarkupServices
	fonts []theme.SkinFont
	faces map[style.FontKey]*ttf.Font
}

var _ uikit.FontSource = (*chatboxFontSource)(nil)
var _ layout.TextMeasurer = (*chatboxFontSource)(nil)
var _ uikit.ImageMeasurer = (*chatboxFontSource)(nil)

func newChatboxFontSource(services *MarkupServices, fonts []theme.SkinFont) *chatboxFontSource {
	return &chatboxFontSource{MarkupServices: services, fonts: fonts, faces: make(map[style.FontKey]*ttf.Font)}
}

func (s *chatboxFontSource) Face(font style.FontKey, text string) *ttf.Font {
	face, _ := s.customFace(font)
	if face != nil {
		return face
	}
	return s.MarkupServices.Face(font, text)
}

func (s *chatboxFontSource) customFace(font style.FontKey) (*ttf.Font, bool) {
	candidate, ok := s.bestFont(font)
	if !ok {
		return nil, false
	}
	if face, cached := s.faces[font]; cached {
		return face, true
	}
	if len(s.faces) >= markupFontCacheCap {
		return nil, true
	}
	face, err := openMarkupFont(s.MarkupServices, candidate.Data, markupFontPixelSize(font.Size, markupPercent, markupMaxFontSize), font.Style != style.FontStyleNormal)
	if err != nil {
		s.faces[font] = nil
		return nil, true
	}
	s.faces[font] = face
	return face, true
}

func (s *chatboxFontSource) bestFont(font style.FontKey) (theme.SkinFont, bool) {
	best := theme.SkinFont{}
	bestStyle, bestWeight := 0, 0
	found := false
	for _, candidate := range s.fonts {
		if !strings.EqualFold(candidate.Family, font.Family) {
			continue
		}
		styleDistance := fontStyleDistance(candidate.Style, font.Style)
		weightDistance := candidate.Weight - int(font.Weight)
		if weightDistance < 0 {
			weightDistance = -weightDistance
		}
		if !found || styleDistance < bestStyle || styleDistance == bestStyle && weightDistance < bestWeight {
			best, bestStyle, bestWeight, found = candidate, styleDistance, weightDistance, true
		}
	}
	return best, found
}

func fontStyleDistance(candidate string, wanted style.FontStyle) int {
	italic := wanted != style.FontStyleNormal
	if italic && (candidate == "italic" || candidate == "oblique") || !italic && candidate == "normal" {
		return 0
	}
	return 1
}

func (s *chatboxFontSource) Measure(font style.FontKey, text string, wrapW float32) (float32, float32) {
	return measureMarkupText(s, s.MarkupServices.ctx, font, text, wrapW)
}

func (s *chatboxFontSource) MinContent(font style.FontKey, text string) float32 {
	return minContentMarkupText(s, s.MarkupServices.ctx, font, text)
}

func (s *chatboxFontSource) LineHeight(font style.FontKey) float32 {
	if face, custom := s.customFace(font); custom && face != nil {
		return float32(face.Height())
	}
	return s.MarkupServices.LineHeight(font)
}

func (s *chatboxFontSource) close() {
	for _, face := range s.faces {
		if face != nil {
			s.MarkupServices.closeFont(face)
		}
	}
	s.faces = nil
}
