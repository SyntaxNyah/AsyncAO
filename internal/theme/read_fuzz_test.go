package theme

import (
	"strings"
	"testing"
)

const (
	fuzzMaxProblems      = 200
	fuzzMaxMarkupDepth   = 64
	fuzzMaxSelectorParts = 32
)

type fuzzPosChecker struct {
	lines int
}

func newFuzzPosChecker(raw string) *fuzzPosChecker {
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	return &fuzzPosChecker{lines: strings.Count(normalized, "\n") + 1}
}

func (c *fuzzPosChecker) check(t *testing.T, pos Pos) {
	t.Helper()
	if pos.Line < 1 || pos.Col < 1 {
		t.Fatalf("invalid position %+v", pos)
	}
	if pos.Line > c.lines+1 {
		t.Fatalf("position %+v is outside %d-line input", pos, c.lines)
	}
}

func FuzzReadMarkup(f *testing.F) {
	seeds := []string{
		"<!doctype html><title>Case</title><meta name=format content=2><screen name=about></screen>",
		"<div><span>one</div><div>two</div>",
		"<textarea/> <div>after</div>",
		"<img src=a.png/>",
		"<div>",
		"</span>",
		"<!-- unterminated",
		"",
	}
	for _, seed := range seeds {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		checker := newFuzzPosChecker(raw)
		for _, file := range []string{"fuzz.html", "layout.html"} {
			root, problems := ReadMarkup(file, []byte(raw))
			if len(problems) > fuzzMaxProblems {
				t.Fatalf("got %d problems, cap is %d", len(problems), fuzzMaxProblems)
			}
			checker.check(t, root.Pos)
			var walk func(*Node, int)
			walk = func(n *Node, depth int) {
				if depth > fuzzMaxMarkupDepth {
					t.Fatalf("tree depth %d exceeds cap", depth)
				}
				checker.check(t, n.Pos)
				for _, a := range n.Attrs {
					checker.check(t, a.Pos)
				}
				for _, kid := range n.Kids {
					kidDepth := depth
					if kid.Tag != "" {
						kidDepth++
					}
					walk(kid, kidDepth)
				}
			}
			for _, n := range root.Kids {
				walk(n, 1)
			}
			for _, problem := range problems {
				checker.check(t, problem.Pos)
			}
		}
	})
}

func FuzzReadCSS(f *testing.F) {
	seeds := []string{
		".a, #b > span { color: red; margin: 0 4px }",
		".p { & .q { color: blue; } &:hover { color: green; } }",
		"@media (max-width: 560px) { .a { display: none; } }",
		"@font-face { font-family: \"Inter\"; src: url(\"inter.ttf\"); }",
		"@keyframes blink { to { opacity: 1; } }",
		"/* unterminated",
		".a { color: \"unterminated }",
		"}",
		"",
	}
	for _, seed := range seeds {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		checker := newFuzzPosChecker(raw)
		sheet, problems := ReadCSS("fuzz.css", []byte(raw))
		if len(problems) > fuzzMaxProblems {
			t.Fatalf("got %d problems, cap is %d", len(problems), fuzzMaxProblems)
		}
		for _, problem := range problems {
			checker.check(t, problem.Pos)
		}
		for _, rule := range sheet.Rules {
			checkFuzzRule(t, rule, checker)
		}
		for _, media := range sheet.Media {
			checker.check(t, media.Pos)
			for _, rule := range media.Rules {
				checkFuzzRule(t, rule, checker)
			}
		}
		for _, face := range sheet.FontFaces {
			checker.check(t, face.Pos)
			checkFuzzDecls(t, face.Decls, checker)
		}
		for _, keyframes := range sheet.Keyframes {
			checker.check(t, keyframes.Pos)
			for _, frame := range keyframes.Frames {
				checker.check(t, frame.Pos)
				checkFuzzDecls(t, frame.Decls, checker)
			}
		}
	})
}

func checkFuzzRule(t *testing.T, rule Rule, checker *fuzzPosChecker) {
	t.Helper()
	checker.check(t, rule.Pos)
	for _, selector := range rule.Selectors {
		checker.check(t, selector.Pos)
		if len(selector.Parts) > fuzzMaxSelectorParts {
			t.Fatalf("selector has %d parts, cap is %d", len(selector.Parts), fuzzMaxSelectorParts)
		}
		for _, part := range selector.Parts {
			checker.check(t, part.Pos)
			for _, item := range part.Items {
				checker.check(t, item.Pos)
			}
		}
	}
	checkFuzzDecls(t, rule.Decls, checker)
}

func checkFuzzDecls(t *testing.T, decls []Decl, checker *fuzzPosChecker) {
	t.Helper()
	for _, decl := range decls {
		checker.check(t, decl.Pos)
		for _, tok := range decl.Value {
			checker.check(t, tok.Pos)
		}
	}
}
