package style_test

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

func TestMediaRangesOrientationAndReducedMotion(t *testing.T) {
	tests := []struct {
		query    string
		width    float32
		height   float32
		reduced  bool
		wantNone bool
	}{
		{query: `(width >= 600px)`, width: testWideWidth, height: testMediaHeight, wantNone: true},
		{query: `(width >= 600px)`, width: testMediaWidth, height: testMediaHeight, wantNone: false},
		{query: `(400px <= width <= 600px)`, width: testMediaWidth, height: testMediaHeight, wantNone: true},
		{query: `(400px <= width <= 600px)`, width: testWideWidth, height: testMediaHeight, wantNone: false},
		{query: `(height < 700px)`, width: testMediaWidth, height: testMediaHeight, wantNone: false},
		{query: `(orientation: portrait)`, width: testMediaWidth, height: testMediaHeight, wantNone: true},
		{query: `(orientation: landscape)`, width: testMediaWidth, height: testMediaHeight, wantNone: false},
		{query: `(prefers-reduced-motion: reduce)`, width: testMediaWidth, height: testMediaHeight, reduced: true, wantNone: true},
		{query: `(prefers-reduced-motion: reduce)`, width: testMediaWidth, height: testMediaHeight, reduced: false, wantNone: false},
		{query: `(prefers-reduced-motion: no-preference)`, width: testMediaWidth, height: testMediaHeight, reduced: false, wantNone: true},
	}
	for _, test := range tests {
		sheet := mustCompile(t, `@media `+test.query+` { .a { display: none; } }`)
		node := style.NodeInfo{Tag: "div", Classes: []string{"a"}, WindowWidth: test.width, WindowHeight: test.height, ReducedMotion: test.reduced}
		got := resolveSelectorNode(sheet, node).Display == style.DisplayNone
		if got != test.wantNone {
			t.Errorf("@media %s at %vx%v reduced %v matched %v, want %v", test.query, test.width, test.height, test.reduced, got, test.wantNone)
		}
	}
}

func TestSupportsConditions(t *testing.T) {
	tests := []struct {
		condition string
		wantNone  bool
	}{
		{condition: `(display: grid)`, wantNone: true},
		{condition: `(display: bogus)`, wantNone: false},
		{condition: `not (display: bogus)`, wantNone: true},
		{condition: `(unknown: 1px)`, wantNone: false},
		{condition: `(width: 10bogus)`, wantNone: false},
		{condition: `(display: grid) and (width: calc(1px + 2px))`, wantNone: true},
		{condition: `(display: bogus) or (display: grid)`, wantNone: true},
	}
	for _, test := range tests {
		sheet := mustCompile(t, `@supports `+test.condition+` { .a { display: none; } }`)
		got := resolveSelectorNode(sheet, style.NodeInfo{Tag: "div", Classes: []string{"a"}}).Display == style.DisplayNone
		if got != test.wantNone {
			t.Errorf("@supports %s matched %v, want %v", test.condition, got, test.wantNone)
		}
	}
}
