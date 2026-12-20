package theme

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const (
	acceptIndent             = 2
	acceptKeyframeDeclIndent = 4
)

type acceptCase struct {
	meta     map[string]string
	files    map[string]string
	want     string
	problems string
}

func readAcceptCases(t *testing.T) []acceptCase {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join("testdata", "accept"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []acceptCase
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".txt" || entry.Name() == "README.md" {
			continue
		}
		data, err := os.ReadFile(filepath.Join("testdata", "accept", entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		cases = append(cases, parseAcceptCase(string(data)))
	}
	return cases
}

func parseAcceptCase(src string) acceptCase {
	c := acceptCase{meta: make(map[string]string), files: make(map[string]string)}
	var section string
	var lines []string
	flush := func() {
		for len(lines) > 0 && lines[len(lines)-1] == "" {
			lines = lines[:len(lines)-1]
		}
		text := strings.Join(lines, "\n")
		switch section {
		case "case":
			for _, line := range lines {
				key, value, ok := strings.Cut(line, ":")
				if ok {
					c.meta[strings.TrimSpace(key)] = strings.TrimSpace(value)
				}
			}
		case "want":
			c.want = text
		case "problems":
			c.problems = text
		default:
			if section != "" {
				c.files[section] = text
			}
		}
		lines = nil
	}
	for _, line := range strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(line, "-- ") && strings.HasSuffix(line, " --") {
			flush()
			section = strings.TrimSuffix(strings.TrimPrefix(line, "-- "), " --")
			continue
		}
		lines = append(lines, line)
	}
	flush()
	return c
}

func TestAcceptMarkup(t *testing.T) {
	for _, c := range readAcceptCases(t) {
		if c.meta["read"] != "markup" {
			continue
		}
		t.Run(c.meta["name"], func(t *testing.T) {
			for file, src := range c.files {
				root, problems := ReadMarkup(file, []byte(src))
				checkAcceptProblems(t, problems, c.problems)
				if c.want != "" {
					if got := formatAcceptMarkup(root); got != c.want {
						t.Fatalf("tree mismatch\n got:\n%s\nwant:\n%s", got, c.want)
					}
				}
			}
		})
	}
}

func TestAcceptCSS(t *testing.T) {
	for _, c := range readAcceptCases(t) {
		if c.meta["read"] != "css" {
			continue
		}
		t.Run(c.meta["name"], func(t *testing.T) {
			for file, src := range c.files {
				sheet, problems := ReadCSS(file, []byte(src))
				checkAcceptProblems(t, problems, c.problems)
				if c.want != "" {
					if got := formatAcceptCSS(sheet); got != c.want {
						t.Fatalf("sheet mismatch\n got:\n%s\nwant:\n%s", got, c.want)
					}
				}
			}
		})
	}
}

func TestAcceptTheme(t *testing.T) {
	for _, c := range readAcceptCases(t) {
		if c.meta["read"] != "theme" {
			continue
		}
		t.Run(c.meta["name"], func(t *testing.T) {
			dir := t.TempDir()
			for file, src := range c.files {
				writeThemeFile(t, dir, file, []byte(src))
			}
			pkg, err := LoadPackage(dir)
			if pkg == nil {
				t.Fatalf("LoadPackage returned no package: %v", err)
			}
			wantError := strings.Contains(c.problems, ": error:")
			if (err != nil) != wantError {
				t.Fatalf("LoadPackage error = %v, want error = %v; problems = %+v", err, wantError, pkg.Problems)
			}
			checkAcceptProblems(t, pkg.Problems, c.problems)
		})
	}
}

func checkAcceptProblems(t *testing.T, got []Problem, want string) {
	t.Helper()
	var expected []string
	if want != "" {
		expected = strings.Split(want, "\n")
	}
	if len(got) != len(expected) {
		t.Fatalf("got %d problems (%v), want %d (%s)", len(got), got, len(expected), want)
	}
	used := make([]bool, len(expected))
	for _, problem := range got {
		matched := false
		for i, line := range expected {
			if used[i] || !matchAcceptProblem(problem, line) {
				continue
			}
			used[i] = true
			matched = true
			break
		}
		if !matched {
			t.Errorf("unexpected problem %+v; expected %s", problem, want)
		}
	}
}

func matchAcceptProblem(problem Problem, line string) bool {
	file, rest, ok := strings.Cut(line, ":")
	if !ok || problem.Pos.File != file {
		return false
	}
	lineText, rest, ok := strings.Cut(rest, ":")
	if !ok {
		return false
	}
	lineNumber, err := strconv.Atoi(strings.TrimSpace(lineText))
	if err != nil || problem.Pos.Line != lineNumber {
		return false
	}
	kind, message, ok := strings.Cut(rest, ":")
	if !ok {
		return false
	}
	wantKind := ProblemError
	if strings.TrimSpace(kind) == "notice" {
		wantKind = ProblemNotice
	}
	return problem.Kind == wantKind && strings.Contains(problem.Msg, strings.TrimSpace(message))
}

func formatAcceptMarkup(root *Node) string {
	var lines []string
	var walk func(*Node, int)
	walk = func(n *Node, depth int) {
		indent := strings.Repeat(" ", depth*acceptIndent)
		if n.Tag == "" {
			lines = append(lines, indent+"\""+n.Text+"\"")
			return
		}
		var line strings.Builder
		line.WriteString(indent)
		line.WriteByte('<')
		line.WriteString(n.Tag)
		for _, a := range n.Attrs {
			line.WriteByte(' ')
			line.WriteString(a.Name)
			line.WriteString("=\"")
			line.WriteString(a.Value)
			line.WriteByte('"')
		}
		line.WriteByte('>')
		lines = append(lines, line.String())
		for _, kid := range n.Kids {
			walk(kid, depth+1)
		}
	}
	for _, n := range root.Kids {
		walk(n, 0)
	}
	return strings.Join(lines, "\n")
}

func formatAcceptCSS(sheet *Sheet) string {
	var lines []string
	for _, rule := range sheet.Rules {
		lines = appendAcceptRule(lines, rule, 0)
	}
	for _, media := range sheet.Media {
		lines = append(lines, "@media "+media.Query+" {")
		for _, rule := range media.Rules {
			lines = appendAcceptRule(lines, rule, 1)
		}
		lines = append(lines, "}")
	}
	for _, face := range sheet.FontFaces {
		lines = append(lines, "@font-face {")
		lines = appendAcceptDecls(lines, face.Decls, 1)
		lines = append(lines, "}")
	}
	for _, keyframes := range sheet.Keyframes {
		lines = append(lines, "@keyframes "+keyframes.Name+" {")
		for _, frame := range keyframes.Frames {
			lines = append(lines, strings.Repeat(" ", acceptIndent)+strings.Join(frame.Selectors, ", ")+" {")
			lines = appendAcceptDecls(lines, frame.Decls, acceptKeyframeDeclIndent/acceptIndent)
			lines = append(lines, strings.Repeat(" ", acceptIndent)+"}")
		}
		lines = append(lines, "}")
	}
	return strings.Join(lines, "\n")
}

func appendAcceptRule(lines []string, rule Rule, depth int) []string {
	indent := strings.Repeat(" ", depth*acceptIndent)
	lines = append(lines, indent+formatAcceptSelectors(rule.Selectors)+" {")
	lines = appendAcceptDecls(lines, rule.Decls, depth+1)
	return append(lines, indent+"}")
}

func appendAcceptDecls(lines []string, decls []Decl, depth int) []string {
	indent := strings.Repeat(" ", depth*acceptIndent)
	for _, decl := range decls {
		lines = append(lines, indent+decl.Prop+": "+formatAcceptTokens(decl.Value))
	}
	return lines
}

func formatAcceptTokens(tokens []Token) string {
	var out strings.Builder
	for _, tok := range tokens {
		if tok.SpaceBefore && out.Len() > 0 {
			out.WriteByte(' ')
		}
		out.WriteString(tok.Text)
	}
	return strings.TrimSpace(out.String())
}

func formatAcceptSelectors(selectors []Selector) string {
	parts := make([]string, len(selectors))
	for i, selector := range selectors {
		var out strings.Builder
		for partIndex, part := range selector.Parts {
			if partIndex > 0 {
				if part.Combinator == CombinatorChild {
					out.WriteString(" > ")
				} else {
					out.WriteByte(' ')
				}
			}
			for _, item := range part.Items {
				switch item.Kind {
				case SelectorItemTag, SelectorItemUniversal:
					out.WriteString(item.Name)
				case SelectorItemClass:
					out.WriteByte('.')
					out.WriteString(item.Name)
				case SelectorItemID:
					out.WriteByte('#')
					out.WriteString(item.Name)
				case SelectorItemAttr:
					out.WriteByte('[')
					out.WriteString(item.Name)
					if item.HasValue {
						out.WriteByte('=')
						out.WriteString(item.Value)
					}
					out.WriteByte(']')
				case SelectorItemPseudo:
					out.WriteByte(':')
					out.WriteString(item.Name)
				case SelectorItemAmp:
					out.WriteString(item.Name)
				}
			}
		}
		parts[i] = out.String()
	}
	return strings.Join(parts, ", ")
}
