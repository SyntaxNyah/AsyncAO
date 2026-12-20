package theme

import (
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/helper/parse"
)

const (
	skinFontRegularWeight = 400
	skinFontBoldWeight    = 700
)

func (s *Skin) collectFonts() {
	for _, sheet := range s.Sheets {
		for _, face := range sheet.FontFaces {
			font := SkinFont{Style: "normal", Weight: skinFontRegularWeight}
			var sources []string
			for _, decl := range face.Decls {
				switch decl.Prop {
				case "font-family":
					if len(decl.Value) != 0 {
						font.Family = strings.Trim(decl.Value[len(decl.Value)-1].Text, `"'`)
					}
				case "font-style":
					if len(decl.Value) != 0 {
						font.Style = strings.ToLower(decl.Value[len(decl.Value)-1].Text)
					}
				case "font-weight":
					if len(decl.Value) != 0 {
						text := strings.ToLower(decl.Value[len(decl.Value)-1].Text)
						font.Weight = parse.AtoiOr(text, skinFontRegularWeight)
						if text == "bold" {
							font.Weight = skinFontBoldWeight
						}
					}
				case "src":
					sources = skinFontSources(decl.Value, sources)
				}
			}
			if font.Family == "" {
				continue
			}
			for _, source := range sources {
				if data, ok := s.Files[source]; ok {
					font.Data = data
					s.Fonts = append(s.Fonts, font)
				}
			}
		}
	}
}

func skinFontSources(tokens []Token, out []string) []string {
	for index := 0; index+1 < len(tokens) && len(out) < skinFontSourceCap; index++ {
		if tokens[index].Kind != TokenFunction || !strings.EqualFold(tokens[index].Text, "url(") {
			continue
		}
		name, msg := cleanPackageURL(strings.Trim(tokens[index+1].Text, `"'`))
		if msg == "" {
			out = append(out, name)
		}
		index++
	}
	return out
}

const skinFontSourceCap = 16
