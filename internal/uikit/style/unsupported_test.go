package style_test

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

func TestUnsupportedFormsProduceLoadProblems(t *testing.T) {
	tests := []string{
		`.a { width: calc(10px * 2px); }`,
		`.a { width: calc(1 + 2); }`,
		`.a { width: min(1, 2); }`,
		`.a { filter: blur(2px); }`,
		`.a { backdrop-filter: blur(2px); }`,
		`.a { outline-style: auto; }`,
		`.a { outline: bogus; }`,
		`@media (width: var(--w)) { .a { width: 10px; } }`,
		`@media (width: 10ch) { .a { width: 10px; } }`,
	}
	for _, source := range tests {
		parsed, problems := readTestSheet(t, "fixture.css", source)
		if len(problems) == 0 {
			_, problems = style.Compile([]*theme.Sheet{parsed}, style.Scopes{})
		}
		if len(problems) == 0 {
			t.Errorf("%s produced no load problem", source)
		}
	}
}

func TestRelativeAndFixedPositionProduceLoadProblems(t *testing.T) {
	for _, value := range []string{"relative", "fixed"} {
		_, problems := readTestSheet(t, "fixture.css", `.a { position: `+value+`; }`)
		if len(problems) == 0 {
			t.Errorf("position %s produced no load problem", value)
		}
	}
}
