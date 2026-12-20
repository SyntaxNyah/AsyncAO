package layout_test

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	stickyTestViewport         = 100
	stickyTestHeaderH          = 20
	stickyTestContentH         = 100
	stickyTestScroll           = 20
	stickyTestParentH          = 40
	stickyTestParentScroll     = 30
	stickyTestWantParentY      = -10
	stickyTestHorizontalScroll = 15
	stickyTestTopSide          = 0
	stickyTestLeftSide         = 3
)

func stickyTestStyle() style.Computed {
	computed := testComputed()
	computed.Width = style.Length{Value: stickyTestViewport, Unit: style.Px}
	computed.Height = style.Length{Value: stickyTestViewport, Unit: style.Px}
	return computed
}

func TestStickyStaysInsideNearestScrollport(t *testing.T) {
	styles := []style.Computed{stickyTestStyle(), stickyTestStyle(), stickyTestStyle()}
	styles[0].Overflow = style.OverflowScroll
	styles[1].Position = style.PositionSticky
	styles[1].Height = style.Length{Value: stickyTestHeaderH, Unit: style.Px}
	styles[1].Inset[stickyTestTopSide] = style.Length{Unit: style.Px}
	styles[2].Height = style.Length{Value: stickyTestContentH, Unit: style.Px}
	tree := layout.Tree{Boxes: []layout.Box{{Style: &styles[0], Kids: []int32{1, 2}}, {Style: &styles[1]}, {Style: &styles[2]}}}
	scroll := make(layout.Scroll, len(tree.Boxes))
	scroll[0].Y = stickyTestScroll
	layout.Layout(&tree, layout.Rect{W: stickyTestViewport, H: stickyTestViewport}, testMeasurer{}, scroll)
	if got := tree.Boxes[1].Out.Y; got != 0 {
		t.Errorf("sticky Y = %v, want scrollport top 0 (normal Y %v)", got, -stickyTestScroll)
	}
	if got := tree.Boxes[2].Out.Y; got != 0 {
		t.Errorf("following content Y = %v, want 0", got)
	}
}

func TestStickyIsContainedByParent(t *testing.T) {
	styles := []style.Computed{stickyTestStyle(), stickyTestStyle(), stickyTestStyle()}
	styles[0].Overflow = style.OverflowScroll
	styles[1].Height = style.Length{Value: stickyTestParentH, Unit: style.Px}
	styles[2].Position = style.PositionSticky
	styles[2].Height = style.Length{Value: stickyTestHeaderH, Unit: style.Px}
	styles[2].Inset[stickyTestTopSide] = style.Length{Unit: style.Px}
	tree := layout.Tree{Boxes: []layout.Box{{Style: &styles[0], Kids: []int32{1}}, {Style: &styles[1], Kids: []int32{2}}, {Style: &styles[2]}}}
	scroll := make(layout.Scroll, len(tree.Boxes))
	scroll[0].Y = stickyTestParentScroll
	layout.Layout(&tree, layout.Rect{W: stickyTestViewport, H: stickyTestViewport}, testMeasurer{}, scroll)
	if got := tree.Boxes[2].Out.Y; got != stickyTestWantParentY {
		t.Errorf("contained sticky Y = %v, want %v", got, stickyTestWantParentY)
	}
}

func TestOffsetChildrenRecomputesSticky(t *testing.T) {
	styles := []style.Computed{stickyTestStyle(), stickyTestStyle(), stickyTestStyle()}
	styles[0].Overflow = style.OverflowScroll
	styles[1].Position = style.PositionSticky
	styles[1].Height = style.Length{Value: stickyTestHeaderH, Unit: style.Px}
	styles[1].Inset[stickyTestLeftSide] = style.Length{Unit: style.Px}
	styles[2].Width = style.Length{Value: stickyTestContentH, Unit: style.Px}
	tree := layout.Tree{Boxes: []layout.Box{{Style: &styles[0], Kids: []int32{1, 2}}, {Style: &styles[1]}, {Style: &styles[2]}}}
	scroll := make(layout.Scroll, len(tree.Boxes))
	viewport := layout.Rect{W: stickyTestViewport, H: stickyTestViewport}
	layout.Layout(&tree, viewport, testMeasurer{}, scroll)
	scroll[0].X = stickyTestHorizontalScroll
	layout.OffsetChildren(&tree, 0, layout.Point{X: -stickyTestHorizontalScroll})
	if got := tree.Boxes[1].Out.X; got != 0 {
		t.Errorf("sticky X after offset = %v, want 0", got)
	}
	if got := tree.Boxes[2].Out.X; got != -stickyTestHorizontalScroll {
		t.Errorf("ordinary child X after offset = %v, want %v", got, -stickyTestHorizontalScroll)
	}
}
