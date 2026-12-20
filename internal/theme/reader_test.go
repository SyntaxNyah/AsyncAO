package theme

import (
	"strings"
	"testing"
)

func TestReadMarkupAcceptsTemplateShapes(t *testing.T) {
	src := `<template name="panel" params="title">
<div class="panel"><span>{title}</span><slot></slot></div>
</template>
<shout-button shout="objection"></shout-button>
<chat-log source="ic" on-name-click="ic.open"></chat-log>`
	root, problems := ReadMarkup("templates.html", []byte(src))
	if len(problems) != 0 {
		t.Fatalf("unexpected problems: %v", problems)
	}
	if len(root.Kids) != 3 || root.Kids[0].Tag != "template" || root.Kids[1].Tag != "shout-button" || root.Kids[2].Tag != "chat-log" {
		t.Fatalf("unexpected root children: %+v", root.Kids)
	}
}

func TestReadMarkupKeepsHeadMetadataBeforeExplicitBody(t *testing.T) {
	src := `<!doctype html><html><title>Case</title><body><screen name="about"></screen></body></html>`
	root, problems := ReadMarkup("layout.html", []byte(src))
	if len(problems) != 0 {
		t.Fatalf("unexpected problems: %v", problems)
	}
	htmlNode := root.Kids[0]
	if htmlNode.Kids[0].Tag != "head" || htmlNode.Kids[0].Kids[0].Tag != "title" {
		t.Fatalf("title is not in the implied head: %+v", htmlNode.Kids)
	}
	if htmlNode.Kids[1].Tag != "body" || htmlNode.Kids[1].Kids[0].Tag != "screen" {
		t.Fatalf("screen is not in the body: %+v", htmlNode.Kids)
	}
}

func TestReadMarkupRejectsInvalidVocabulary(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"script", `<script>x()</script>`, "script"},
		{"event", `<div onclick="x"></div>`, "onclick"},
		{"attribute", `<div bogus="x"></div>`, "bogus"},
		{"image sound", `<img sound="x">`, "sound"},
		{"url", `<img src="https://example.com/x.png">`, "scheme"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, problems := ReadMarkup("fragment.html", []byte(test.src))
			if !hasProblemContaining(problems, test.want) {
				t.Fatalf("problems %v do not contain %q", problems, test.want)
			}
		})
	}
}

func TestReadMarkupAttributePosition(t *testing.T) {
	root, problems := ReadMarkup("fragment.html", []byte("<div\n  class=\"x\"></div>"))
	if len(problems) != 0 {
		t.Fatalf("unexpected problems: %v", problems)
	}
	attr := root.Kids[0].Attrs[0]
	if attr.Pos.Line != 2 {
		t.Fatalf("attribute line = %d, want 2", attr.Pos.Line)
	}
}

func TestReadCSSAcceptsSubsetValuesAndSelectors(t *testing.T) {
	src := `:root { --side-width: 41.5%; }
screen[server="Night Court RP"][area="3"] > .side {
  width: clamp(10px, 50%, 100px);
  margin: calc(100% - 2px);
}`
	sheet, problems := ReadCSS("theme.css", []byte(src))
	if len(problems) != 0 {
		t.Fatalf("unexpected problems: %v", problems)
	}
	if len(sheet.Rules) != 2 {
		t.Fatalf("got %d rules, want 2", len(sheet.Rules))
	}
	selector := sheet.Rules[1].Selectors[0]
	if len(selector.Parts) != 2 || selector.Parts[1].Combinator != CombinatorChild {
		t.Fatalf("unexpected selector: %+v", selector)
	}
	minusFound := false
	for _, tok := range sheet.Rules[1].Decls[1].Value {
		if tok.Text == "-" {
			minusFound = tok.Kind == TokenDelim
		}
	}
	if !minusFound {
		t.Fatal("calc minus is not a delimiter token")
	}
}

func TestReadCSSRejectsWrongContexts(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"font descriptor in style", `.a { src: url("x.ttf"); }`, "src"},
		{"style property in font face", `@font-face { color: red; }`, "color"},
		{"image animation", `@keyframes x { to { background-image: linear-gradient(red, blue); } }`, "background-image"},
		{"inline block", `.a { display: inline-block; }`, "display"},
		{"content box", `.a { box-sizing: content-box; }`, "box-sizing"},
		{"bad selector", `.a > { color: red; }`, "selector"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, problems := ReadCSS("theme.css", []byte(test.src))
			if !hasProblemContaining(problems, test.want) {
				t.Fatalf("problems %v do not contain %q", problems, test.want)
			}
		})
	}
}

func TestReadMarkupFileCapBoundary(t *testing.T) {
	const fileCap = 1 << 20
	_, problems := ReadMarkup("fragment.html", []byte(strings.Repeat(" ", fileCap)))
	if len(problems) != 0 {
		t.Fatalf("file at the cap was refused: %v", problems)
	}
	_, problems = ReadMarkup("fragment.html", []byte(strings.Repeat(" ", fileCap+1)))
	if !hasProblemContaining(problems, "maxThemeFileBytes") {
		t.Fatalf("file above the cap was not refused: %v", problems)
	}
}

func hasProblemContaining(problems []Problem, text string) bool {
	for _, problem := range problems {
		if strings.Contains(problem.Msg, text) {
			return true
		}
	}
	return false
}
