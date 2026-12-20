package uikit

import (
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
)

const (
	aboutPaintURL Field = iota
	aboutPaintLabel
	aboutPaintRowCount = 1
	aboutPaintVersion  = 1
)

type aboutPaintRow struct {
	url   string
	label string
}

type aboutPaintRows struct {
	rows []aboutPaintRow
}

func (r *aboutPaintRows) Len() int        { return len(r.rows) }
func (r *aboutPaintRows) Version() uint64 { return aboutPaintVersion }
func (r *aboutPaintRows) Value(row int, field Field) Value {
	if row < 0 || row >= len(r.rows) {
		return Value{}
	}
	if field == aboutPaintURL {
		return String(r.rows[row].url)
	}
	return String(r.rows[row].label)
}

type aboutPaintFixture struct {
	tree  layout.Tree
	nodes []PaintNode
	pkg   *theme.Package
}

type aboutPaintGoElement struct{}

func (aboutPaintGoElement) Measure(ElementAttrs, layout.Rect) (float32, float32) { return 0, 0 }
func (aboutPaintGoElement) Draw(*Ctx, sdl.FRect, ElementAttrs)                   {}
func (aboutPaintGoElement) Input(*ElementInput, sdl.FRect, ElementAttrs) bool    { return false }
func (aboutPaintGoElement) NextDue(time.Time) (time.Time, bool)                  { return time.Time{}, false }

func buildAboutPaintFixture(t *testing.T) *aboutPaintFixture {
	t.Helper()
	pkg, err := theme.LoadDefaultPackage()
	if err != nil {
		t.Fatalf("load default theme: %v", err)
	}
	version, graphics := "test", "SDL"
	hasGraphics := true
	rows := &aboutPaintRows{rows: make([]aboutPaintRow, aboutPaintRowCount)}
	bindings := []Binding{
		TextValue("about.version", &version),
		TextValue("about.graphics", &graphics),
		BoolValue("about.has_graphics", &hasGraphics),
		Action("about.open", func([]Value) {}, 1),
		Action("about.pet_mayo", func([]Value) {}, 0),
		Element(GoElementSpec{Tag: "mascot", New: func() GoElement { return aboutPaintGoElement{} }}),
	}
	for _, name := range []string{"asyncao", "ao", "art", "go", "native", "font"} {
		bindings = append(bindings, List("about.links."+name, rows, "url", "label"))
	}
	registry, err := NewBindings(bindings)
	if err != nil {
		t.Fatalf("NewBindings: %v", err)
	}
	template, problems := CompileScreen(pkg, "about", registry)
	if len(problems) != 0 {
		t.Fatalf("CompileScreen: %v", problems)
	}
	instance := NewScreenInstance(template, registry, nil, paintMeasurer{})
	ctx := NewBareCtx(nil, nil)
	instance.BeginFrame(ctx, layout.Rect{W: harnessW, H: harnessH}, time.Unix(0, 0))
	return &aboutPaintFixture{tree: instance.tree, nodes: instance.paintNodes, pkg: pkg}
}
