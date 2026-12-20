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
	aboutPaintGroupCount     = 6
	aboutPaintAORowCount     = 6
	aboutPaintGoRowCount     = 8
	aboutPaintNativeRowCount = 9
	aboutPaintVersion        = 1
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
	tree     layout.Tree
	nodes    []PaintNode
	pkg      *theme.Package
	instance *ScreenInstance
}

type aboutPaintGoElement struct{}

func (aboutPaintGoElement) Measure(ElementAttrs, layout.Rect) (float32, float32) { return 0, 0 }
func (aboutPaintGoElement) Draw(*Ctx, sdl.FRect, ElementAttrs)                   {}
func (aboutPaintGoElement) Input(*ElementInput, sdl.FRect, ElementAttrs) bool    { return false }
func (aboutPaintGoElement) NextDue(time.Time) (time.Time, bool)                  { return time.Time{}, false }

func buildAboutPaintFixture(t testing.TB) *aboutPaintFixture {
	t.Helper()
	pkg, err := theme.LoadDefaultPackage()
	if err != nil {
		t.Fatalf("load default theme: %v", err)
	}
	version, graphics := "test", "SDL"
	hasGraphics := true
	tooltip, angle, caption := "Pet Mayo!", "0deg", "You petted Mayo!"
	petCount := 1
	captionVisible := true
	captionRise, captionOpacity := "0px", "1"
	rowCounts := [aboutPaintGroupCount]int{1, aboutPaintAORowCount, 1, aboutPaintGoRowCount, aboutPaintNativeRowCount, 1}
	rowSets := make([]*aboutPaintRows, aboutPaintGroupCount)
	for group, count := range rowCounts {
		rows := &aboutPaintRows{rows: make([]aboutPaintRow, count)}
		for index := range rows.rows {
			rows.rows[index] = aboutPaintRow{url: "https://example.invalid", label: "link"}
		}
		rowSets[group] = rows
	}
	bindings := []Binding{
		TextValue("about.version", &version),
		TextValue("about.graphics", &graphics),
		BoolValue("about.has_graphics", &hasGraphics),
		TextValue("about.mayo_tooltip", &tooltip),
		IntValue("about.pet_count", &petCount),
		TextValue("about.mayo_angle", &angle),
		TextValue("about.caption", &caption),
		BoolValue("about.caption_visible", &captionVisible),
		TextValue("about.caption_rise", &captionRise),
		TextValue("about.caption_opacity", &captionOpacity),
		Action("about.open", func([]Value) {}, 1),
		Action("about.pet_mayo", func([]Value) {}, 0),
		Element(GoElementSpec{Tag: "mascot", New: func() GoElement { return aboutPaintGoElement{} }}),
	}
	for index, name := range []string{"asyncao", "ao", "art", "go", "native", "font"} {
		bindings = append(bindings, List("about.links."+name, rowSets[index], "url", "label"))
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
	return &aboutPaintFixture{tree: instance.tree, nodes: instance.paintNodes, pkg: pkg, instance: instance}
}

// BenchmarkAboutRestyleRelayout measures a complete style and layout pass, not instance construction.
func BenchmarkAboutRestyleRelayout(b *testing.B) {
	fixture := buildAboutPaintFixture(b)
	ctx := NewBareCtx(nil, nil)
	viewport := layout.Rect{W: harnessW, H: harnessH}
	b.ResetTimer()
	for index := 0; index < b.N; index++ {
		fixture.instance.markDirty(fixture.instance.root)
		fixture.instance.resolveTree(ctx)
		layout.Layout(&fixture.instance.tree, viewport, fixture.instance.measurer, fixture.instance.scroll)
	}
}
