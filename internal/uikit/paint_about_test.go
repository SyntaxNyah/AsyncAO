package uikit

import (
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/render"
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
	aboutPaintHoverHeight    = 10000
	aboutPaintWidthNarrow    = 280
	aboutPaintWidthWide      = 360
	aboutPaintWidthWider     = 400
	aboutPaintHoverNodeCount = 2
	aboutPaintVersionA       = "test"
	aboutPaintVersionB       = "best"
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
	version  *string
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
	return buildAboutPaintFixtureWithPackage(t, pkg)
}

func buildBenchAboutPaintFixture(t testing.TB) *aboutPaintFixture {
	t.Helper()
	return buildAboutPaintFixtureWithPackage(t, loadBenchAboutPackage(t))
}

func buildAboutPaintFixtureWithPackage(t testing.TB, pkg *theme.Package) *aboutPaintFixture {
	t.Helper()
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
	instance.BeginFrame(ctx, layout.Rect{W: harnessW, H: harnessH}, render.PresentedTime(time.Unix(0, 0)))
	return &aboutPaintFixture{tree: instance.tree, nodes: instance.paintNodes, pkg: pkg, instance: instance, version: &version}
}

// BenchmarkAboutRestyleRelayout measures a complete style and layout pass, not instance construction.
func BenchmarkAboutRestyleRelayout(b *testing.B) {
	fixture := buildBenchAboutPaintFixture(b)
	ctx := NewBareCtx(nil, nil)
	viewport := layout.Rect{W: harnessW, H: harnessH}
	for b.Loop() {
		fixture.instance.markDirty(fixture.instance.root)
		fixture.instance.resolveTree(ctx, time.Unix(0, 0))
		layout.Layout(&fixture.instance.tree, viewport, fixture.instance.measurer, fixture.instance.scroll)
		fixture.instance.clearChangedBoxes()
	}
}

// BenchmarkAboutRestyle measures the cascade alone, with every node invalidated.
func BenchmarkAboutRestyle(b *testing.B) {
	fixture := buildBenchAboutPaintFixture(b)
	ctx := NewBareCtx(nil, nil)
	for b.Loop() {
		fixture.instance.markDirty(fixture.instance.root)
		fixture.instance.resolveTree(ctx, time.Unix(0, 0))
		fixture.instance.clearChangedBoxes()
	}
}

// BenchmarkAboutRelayout measures layout alone at an unchanged width.
func BenchmarkAboutRelayout(b *testing.B) {
	fixture := buildBenchAboutPaintFixture(b)
	viewport := layout.Rect{W: harnessW, H: harnessH}
	for b.Loop() {
		layout.Layout(&fixture.instance.tree, viewport, fixture.instance.measurer, fixture.instance.scroll)
	}
}

// BenchmarkAboutResizeDrag measures layout alone while the width keeps changing.
func BenchmarkAboutResizeDrag(b *testing.B) {
	fixture := buildBenchAboutPaintFixture(b)
	widths := [...]float32{harnessW, aboutPaintWidthWide, aboutPaintWidthNarrow, aboutPaintWidthWider}
	viewport := layout.Rect{W: harnessW, H: harnessH}
	index := 0
	for b.Loop() {
		viewport.W = widths[index%len(widths)]
		layout.Layout(&fixture.instance.tree, viewport, fixture.instance.measurer, fixture.instance.scroll)
		index++
	}
}

// BenchmarkAboutBindingChange measures a real frame after an equal-width bound text change.
func BenchmarkAboutBindingChange(b *testing.B) {
	fixture := buildBenchAboutPaintFixture(b)
	ctx := NewBareCtx(nil, nil)
	viewport := layout.Rect{W: harnessW, H: harnessH}
	versions := [...]string{aboutPaintVersionA, aboutPaintVersionB}
	index := 0
	for b.Loop() {
		*fixture.version = versions[index%len(versions)]
		fixture.instance.BeginFrame(ctx, viewport, render.PresentedTime(time.Unix(0, 0)))
		index++
	}
}

// BenchmarkAboutHover measures pointer hit-testing, restyle and a real frame as hover moves between cards.
func BenchmarkAboutHover(b *testing.B) {
	fixture := buildBenchAboutPaintFixture(b)
	ctx := NewBareCtx(nil, nil)
	viewport := layout.Rect{W: harnessW, H: aboutPaintHoverHeight}
	fixture.instance.BeginFrame(ctx, viewport, render.PresentedTime(time.Unix(0, 0)))
	var points [aboutPaintHoverNodeCount]sdl.Point
	var nodes [aboutPaintHoverNodeCount]*instanceNode
	var events [aboutPaintHoverNodeCount]sdl.MouseMotionEvent
	count := 0
	for _, node := range fixture.instance.nodes {
		if node.template.tag != "button" {
			continue
		}
		rect := fixture.instance.nodeRect(node)
		point := sdl.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}
		if fixture.instance.hitNode(layout.Point{X: float32(point.X), Y: float32(point.Y)}) != node {
			continue
		}
		if count == 1 && node.parent == nodes[0].parent {
			continue
		}
		points[count] = point
		nodes[count] = node
		events[count] = sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: point.X, Y: point.Y}
		count++
		if count == len(points) {
			break
		}
	}
	if count != len(points) {
		b.Fatalf("found %d visible buttons, want %d", count, len(points))
	}
	index := 0
	for b.Loop() {
		fixture.instance.HandleEvent(ctx, &events[index%len(events)])
		fixture.instance.BeginFrame(ctx, viewport, render.PresentedTime(time.Unix(0, 0)))
		index++
	}
}

func TestAboutScrollbarStartsBelowHeader(t *testing.T) {
	const (
		smallW, smallH   = 1280, 720
		mediumW, mediumH = 1920, 1080
		largeW, largeH   = 2582, 1390
		scrolledY        = 1500
		topChrome        = 20
		stableFrames     = 3
	)
	fixture := buildAboutPaintFixture(t)
	ctx := NewBareCtx(nil, nil)
	scrollBox := int32(-1)
	for _, node := range fixture.instance.nodes {
		if node.template.id == "about-scroll" {
			scrollBox = node.box
			break
		}
	}
	if scrollBox < 0 {
		t.Fatal("About scroll area missing")
	}
	for _, size := range []struct {
		w, h float32
	}{{smallW, smallH}, {mediumW, mediumH}, {largeW, largeH}} {
		for _, offset := range []float32{0, scrolledY} {
			viewport := layout.Rect{Y: topChrome, W: size.w, H: size.h - topChrome}
			fixture.instance.SetScroll("about-scroll", layout.Point{Y: offset})
			for range stableFrames {
				fixture.instance.BeginFrame(ctx, viewport, render.PresentedTime(time.Unix(0, 0)))
			}
			header, ok := fixture.instance.RectForID("about-header")
			if !ok {
				t.Fatal("About header missing")
			}
			var track layout.Rect
			found := false
			for _, op := range fixture.instance.draw.Ops {
				if op.Kind == DrawScrollbar && op.Node == scrollBox && op.ScrollVertical {
					track, found = op.Rect, true
				}
			}
			if !found {
				box := fixture.instance.tree.Boxes[scrollBox]
				t.Errorf("size %vx%v scroll %v: vertical scrollbar missing (box %d, track %+v, out %+v, content %+v, scroll size %+v, ops %d)",
					size.w, size.h, offset, scrollBox, box.Scrollbar, box.Out, box.Content, box.ScrollSize, len(fixture.instance.draw.Ops))
				continue
			}
			if headerBottom := float32(header.Y + header.H); track.Y < headerBottom {
				t.Errorf("size %vx%v scroll %v: scrollbar track top = %v, header bottom = %v (track %+v, header %+v)",
					size.w, size.h, offset, track.Y, headerBottom, track, header)
			}
		}
	}
}

func TestAboutLinkLayoutMatchesFreshInstance(t *testing.T) {
	const (
		viewportW = 1920
		viewportH = 1080
		scrollY   = 1500
	)
	fixture := buildAboutPaintFixture(t)
	viewport := layout.Rect{W: viewportW, H: viewportH}
	ctx := NewBareCtx(nil, nil)
	fixture.instance.BeginFrame(ctx, viewport, render.PresentedTime(time.Unix(0, 0)))
	fresh := NewScreenInstance(fixture.instance.template, fixture.instance.bindings, nil, fixture.instance.measurer)
	freshCtx := NewBareCtx(nil, nil)
	fresh.BeginFrame(freshCtx, viewport, render.PresentedTime(time.Unix(0, 0)))
	assertSameLinkRect := func() {
		t.Helper()
		got, gotOK := fixture.instance.RectForID("link-asyncao")
		want, wantOK := fresh.RectForID("link-asyncao")
		if !gotOK || !wantOK || got != want {
			t.Fatalf("incremental link rect = %+v, %v; fresh = %+v, %v", got, gotOK, want, wantOK)
		}
	}
	assertSameLinkRect()
	fixture.instance.SetScroll("about-scroll", layout.Point{Y: scrollY})
	fresh.SetScroll("about-scroll", layout.Point{Y: scrollY})
	fixture.instance.BeginFrame(ctx, viewport, render.PresentedTime(time.Unix(0, 0)))
	fresh.BeginFrame(freshCtx, viewport, render.PresentedTime(time.Unix(0, 0)))
	assertSameLinkRect()
}
