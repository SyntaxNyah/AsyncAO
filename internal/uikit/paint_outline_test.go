package uikit

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	outlineTestBox        = 20
	outlineTestMargin     = 10
	outlineTestWidth      = 2
	outlineTestOffset     = 2
	outlineTestRadius     = 4
	outlineTestExpansion  = outlineTestWidth + outlineTestOffset
	outlineTestOuter      = outlineTestMargin - outlineTestExpansion
	outlineTestGap        = outlineTestMargin - outlineTestOffset
	outlineTestCentre     = outlineTestMargin + outlineTestBox/2
	outlineTestWantRadius = outlineTestRadius + outlineTestExpansion
)

func TestOutlinePaintOffsetAndRadius(t *testing.T) {
	c := drawnCtx(t)
	c.Scale.SetUI(DefaultScalePct)
	rootStyle := resolvedPaintStyle(t)
	boxStyle := resolvedPaintStyle(t)
	fixedPaintBox(&boxStyle, outlineTestBox)
	for side := 0; side < paintBoxSides; side++ {
		boxStyle.Margin[side] = style.Length{Value: outlineTestMargin, Unit: style.Px}
	}
	boxStyle.Background.Color = style.Color{B: alphaOpaque, A: alphaOpaque}
	boxStyle.Radius = outlineTestRadius
	boxStyle.OutlineWidth = style.Length{Value: outlineTestWidth, Unit: style.Px}
	boxStyle.OutlineOffset = style.Length{Value: outlineTestOffset, Unit: style.Px}
	boxStyle.OutlineStyle = style.BorderSolid
	boxStyle.OutlineColor = style.Color{R: alphaOpaque, A: alphaOpaque}
	tree := layout.Tree{Boxes: []layout.Box{{Style: &rootStyle, Kids: []int32{1}}, {Style: &boxStyle}}}
	layout.Layout(&tree, layout.Rect{W: paintTestViewportW, H: paintTestViewportH}, paintMeasurer{}, nil)
	var list DrawList
	if !list.Build(&tree, nil) {
		t.Fatal("build outline paint list")
	}
	found := false
	for _, op := range list.Ops {
		if op.Node == 1 && op.Kind == DrawBorder && op.Color.R == alphaOpaque {
			found = true
			if op.Rect.X != outlineTestOuter || op.Radius != outlineTestWantRadius {
				t.Errorf("outline op rect %+v radius %v", op.Rect, op.Radius)
			}
		}
	}
	if !found {
		t.Fatal("outline draw op missing")
	}
	_ = c.Ren.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
	_ = c.Ren.SetDrawColor(0, 0, 0, alphaOpaque)
	_ = c.Ren.Clear()
	NewPainter(c, nil, nil).Paint(&list)
	assertPaintChannel(t, "outline ring red", readPaintPixel(t, c.Ren, outlineTestOuter, outlineTestCentre)[0], alphaOpaque)
	assertPaintChannel(t, "outline offset gap red", readPaintPixel(t, c.Ren, outlineTestGap, outlineTestCentre)[0], 0)
	assertPaintChannel(t, "outline interior blue", readPaintPixel(t, c.Ren, outlineTestCentre, outlineTestCentre)[2], alphaOpaque)
	assertPaintChannel(t, "outline follows rounded corner", readPaintPixel(t, c.Ren, outlineTestOuter, outlineTestOuter)[0], 0)
}
