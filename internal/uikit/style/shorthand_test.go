package style_test

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

func TestShorthandsKeepIndependentComponents(t *testing.T) {
	sheet := mustCompile(t, `.a {
		border: none 1px red;
		background: url("x.png") repeat-x #112233;
	}`)
	var vars style.Vars
	got := resolveTestNode(sheet, style.NodeInfo{Tag: "div", Classes: []string{"a"}}, nil, &vars)
	for _, borderStyle := range got.BorderStyles {
		if borderStyle != style.BorderNone {
			t.Errorf("border style = %v, want none regardless of term order", borderStyle)
		}
	}
	if got.Border[0].Value != 1 || got.BorderColor != (style.Color{R: 0xff, A: 0xff}) {
		t.Errorf("border width/colour = %+v %+v", got.Border[0], got.BorderColor)
	}
	if got.Background.Layers[0].Image != "x.png" || got.Background.Layers[0].Repeat != style.BackgroundRepeatX || got.Background.Color != (style.Color{R: 0x11, G: 0x22, B: 0x33, A: 0xff}) {
		t.Errorf("background = %+v", got.Background)
	}
}
