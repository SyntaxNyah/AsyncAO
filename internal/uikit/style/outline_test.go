package style_test

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	outlineTestWidth  = 2
	outlineTestOffset = 4
	outlineTestThick  = 5
	outlineTestMedium = 3
)

func TestOutlineCascadeAndCurrentColor(t *testing.T) {
	sheet := mustCompile(t, `.a { color: #123456; outline: 2px dashed; outline-offset: 4px; }`)
	got := resolveSelectorNode(sheet, style.NodeInfo{Tag: "div", Classes: []string{"a"}})
	wantColor := style.Color{R: 0x12, G: 0x34, B: 0x56, A: 0xff}
	if got.OutlineWidth.Value != outlineTestWidth || got.OutlineOffset.Value != outlineTestOffset || got.OutlineStyle != style.BorderDashed || got.OutlineColor != wantColor {
		t.Fatalf("outline = width %+v offset %+v style %v colour %+v", got.OutlineWidth, got.OutlineOffset, got.OutlineStyle, got.OutlineColor)
	}
	explicit := mustCompile(t, `.a { outline: thick solid #ff0000; }`)
	got = resolveSelectorNode(explicit, style.NodeInfo{Tag: "div", Classes: []string{"a"}})
	if got.OutlineWidth.Value != outlineTestThick || got.OutlineStyle != style.BorderSolid || got.OutlineColor != (style.Color{R: 0xff, A: 0xff}) || got.OutlineCurrentColor {
		t.Fatalf("explicit outline = %+v", got)
	}
	reset := mustCompile(t, `.a { color: #123456; outline-color: #ff0000; outline: solid; }`)
	got = resolveSelectorNode(reset, style.NodeInfo{Tag: "div", Classes: []string{"a"}})
	if got.OutlineColor != wantColor || !got.OutlineCurrentColor || got.OutlineWidth.Value != outlineTestMedium {
		t.Fatalf("outline shorthand did not reset omitted values: %+v", got)
	}
}
