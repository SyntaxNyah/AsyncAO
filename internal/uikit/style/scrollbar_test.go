package style_test

import (
	"strings"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

func TestScrollbarCSSResolves(t *testing.T) {
	parsed, problems := readTestSheet(t, "scrollbar.css", `.a {
		overflow: auto;
		scrollbar-width: thin;
		scrollbar-color: #112233 #445566;
		scrollbar-gutter: stable;
		scroll-behavior: smooth;
	}`)
	if len(problems) != 0 {
		t.Fatalf("ReadCSS problems = %v", problems)
	}
	sheet, problems := style.Compile([]*theme.Sheet{parsed}, style.Scopes{})
	if len(problems) != 0 {
		t.Fatalf("Compile problems = %v", problems)
	}
	node := style.NodeInfo{Tag: "div", Classes: []string{"a"}}
	var vars style.Vars
	var computed style.Computed
	sheet.Resolve(sheet.Candidates(node, nil), node, 0, nil, &vars, &computed)
	if computed.Overflow != style.OverflowAuto || computed.ScrollbarWidth != style.ScrollbarWidthThin ||
		computed.ScrollbarGutter != style.ScrollbarGutterStable || computed.ScrollBehavior != style.ScrollBehaviorSmooth {
		t.Fatalf("scrollbar computed style = %+v", computed)
	}
	if !computed.ScrollbarColor.ThumbSet || !computed.ScrollbarColor.TrackSet ||
		computed.ScrollbarColor.Thumb != (style.Color{R: 0x11, G: 0x22, B: 0x33, A: 0xff}) ||
		computed.ScrollbarColor.Track != (style.Color{R: 0x44, G: 0x55, B: 0x66, A: 0xff}) {
		t.Fatalf("scrollbar colours = %+v", computed.ScrollbarColor)
	}
}

func TestScrollbarColorOneValueSetsBothParts(t *testing.T) {
	parsed, problems := readTestSheet(t, "scrollbar.css", `.a { scrollbar-color: #112233; }`)
	if len(problems) != 0 {
		t.Fatalf("ReadCSS problems = %v", problems)
	}
	sheet, problems := style.Compile([]*theme.Sheet{parsed}, style.Scopes{})
	if len(problems) != 0 {
		t.Fatalf("Compile problems = %v", problems)
	}
	node := style.NodeInfo{Tag: "div", Classes: []string{"a"}}
	var vars style.Vars
	var computed style.Computed
	sheet.Resolve(sheet.Candidates(node, nil), node, 0, nil, &vars, &computed)
	if !computed.ScrollbarColor.ThumbSet || !computed.ScrollbarColor.TrackSet || computed.ScrollbarColor.Thumb != computed.ScrollbarColor.Track {
		t.Fatalf("one-value scrollbar colours = %+v", computed.ScrollbarColor)
	}
}

func TestUnsupportedScrollbarCSSGivesNotice(t *testing.T) {
	for _, source := range []string{
		`.a { scrollbar-face-color: red; }`,
		`.a { scrollbar-width: wide; }`,
		`.a { scrollbar-color: red blue green; }`,
	} {
		parsed, problems := readTestSheet(t, "scrollbar.css", source)
		if len(problems) == 0 {
			_, problems = style.Compile([]*theme.Sheet{parsed}, style.Scopes{})
		}
		found := false
		for _, problem := range problems {
			found = found || problem.Kind == theme.ProblemNotice && strings.Contains(problem.Msg, "scrollbar")
		}
		if !found {
			t.Errorf("%s produced problems %v, want a scrollbar notice", source, problems)
		}
	}
}
