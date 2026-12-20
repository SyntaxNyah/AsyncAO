package uikit

import (
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

// AttrSpec declares one attribute accepted by a Go-drawn element.
type AttrSpec struct {
	Name     string
	Kind     ValueKind
	Required bool
	Allowed  []string
}

// PropSpec declares one custom property accepted by a Go-drawn element.
type PropSpec struct {
	Name    string
	Kind    style.ValueKind
	Default style.Value
}

// ElementAttrs is the resolved attribute and custom-property input for a Go-drawn element.
type ElementAttrs struct {
	Values     []Value
	Props      []style.Value
	Color      style.Color
	Font       style.FontKey
	Opacity    float32
	TextAlign  style.TextAlign
	LineHeight style.Length
	ViewportW  float32
	ViewportH  float32
}

// ElementInput is one event routed to a Go-drawn element's own box. Point is in device pixels, like the rectangle
// passed to Input separately.
type ElementInput struct {
	Event   sdl.Event
	Point   layout.Point
	Inside  bool
	Focused bool
}

// GoElement draws and handles the inside of an element the theme placed and styled.
type GoElement interface {
	// Measure returns the intrinsic size, or 0, 0 to take the size layout gives.
	Measure(attrs ElementAttrs, avail layout.Rect) (w, h float32)
	// Draw draws inside r in device pixels.
	Draw(c *Ctx, r sdl.FRect, attrs ElementAttrs)
	// Input receives only events routed to the element and reports whether it consumed one.
	Input(in *ElementInput, r sdl.FRect, attrs ElementAttrs) bool
	// NextDue reports when the element next needs a frame without input.
	NextDue(now time.Time) (time.Time, bool)
}

// GoElementSpec declares a Go-drawn element's tag, attributes, properties and events.
type GoElementSpec struct {
	Tag    string
	Attrs  []AttrSpec
	Props  []PropSpec
	Events []string
	New    func() GoElement
}
