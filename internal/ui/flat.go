package ui

import "github.com/SyntaxNyah/AsyncAO/internal/sdl"

// readingColumnMaxWidth is the widest prose column on the hand-drawn reading screens.
const readingColumnMaxWidth = 760

// wrappedLine is one wrapped line in a hand-drawn reading screen.
type wrappedLine struct {
	text   string
	indent int32
	col    sdl.Color
	gap    int32
}
