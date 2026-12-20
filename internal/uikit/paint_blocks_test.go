package uikit

import (
	"slices"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	blockTestWindowW     = 200
	blockTestWindowH     = 100
	blockTestParentW     = 100
	blockTestParentH     = 40
	blockTestLeafW       = 50
	blockTestLeafH       = 20
	blockTestSiblingY    = 50
	blockTestPointX      = 5
	blockTestPointY      = 55
	blockTestAllocRuns   = 100
	blockTestParentNode  = 1
	blockTestSiblingNode = 3
)

func blockTestFixture(t *testing.T) (*layout.Tree, []PaintNode, *DrawList, *DrawList) {
	t.Helper()
	styles := []style.Computed{resolvedPaintStyle(t), resolvedPaintStyle(t), resolvedPaintStyle(t), resolvedPaintStyle(t)}
	for index := range styles {
		styles[index].Background.Color = style.Color{R: uint8(index + 1), A: alphaOpaque}
	}
	window := layout.Rect{W: blockTestWindowW, H: blockTestWindowH}
	parent := layout.Rect{W: blockTestParentW, H: blockTestParentH}
	leaf := layout.Rect{W: blockTestLeafW, H: blockTestLeafH}
	sibling := layout.Rect{Y: blockTestSiblingY, W: blockTestLeafW, H: blockTestLeafH}
	tree := &layout.Tree{Boxes: []layout.Box{
		{Style: &styles[0], Kids: []int32{1, 3}, Out: window, Content: window, Clip: window},
		{Style: &styles[1], Kids: []int32{2}, Out: parent, Content: parent},
		{Style: &styles[2], Out: leaf, Content: leaf, Lines: []layout.Line{{Text: "leaf", Out: leaf, Width: blockTestLeafW, Height: blockTestLeafH}}},
		{Style: &styles[3], Out: sibling, Content: sibling},
	}}
	styles[1].Background.Layers = make([]style.BackgroundLayer, 1)
	styles[1].Background.LayerCount = 1
	tree.Boxes[blockTestParentNode].Backgrounds = make([]layout.ResolvedBackground, 1)
	nodes := []PaintNode{{}, {}, {Image: "leaf.png"}, {Image: "sibling.png"}}
	list := &DrawList{}
	if !list.Build(tree, nodes) {
		t.Fatal("initial build")
	}
	return tree, nodes, list, &DrawList{}
}

func setBlockTestBackground(tree *layout.Tree, image string) {
	tree.Boxes[blockTestParentNode].Style.Background.Layers[0].Image = image
	tree.Boxes[blockTestParentNode].Backgrounds[0].Image = image
}

func TestUpdateBlocksMatchesFullSubtreeBuild(t *testing.T) {
	tree, nodes, list, scratch := blockTestFixture(t)
	setBlockTestBackground(tree, "parent.png")
	tree.Boxes[blockTestParentNode].Revision++
	if !list.UpdateBlocks(tree, nodes, []int32{blockTestParentNode}, scratch) {
		t.Fatal("incremental subtree update fell back to a full build")
	}
	var full DrawList
	if !full.Build(tree, nodes) {
		t.Fatal("reference build")
	}
	if !slices.Equal(list.Ops, full.Ops) || !slices.Equal(list.Images, full.Images) || !slices.Equal(list.Texts, full.Texts) {
		t.Fatalf("updated draw data differs\nops: %+v\nwant: %+v\nimages: %+v\nwant: %+v", list.Ops, full.Ops, list.Images, full.Images)
	}
	if !slices.Equal(list.subtreeOps, full.subtreeOps) || !slices.Equal(list.leafOps, full.leafOps) || !slices.Equal(list.childOps, full.childOps) {
		t.Fatalf("updated ranges differ\nsubtree: %+v\nwant: %+v\nleaf: %+v\nwant: %+v\nchildren: %+v\nwant: %+v",
			list.subtreeOps, full.subtreeOps, list.leafOps, full.leafOps, list.childOps, full.childOps)
	}
	point := layout.Point{X: blockTestPointX, Y: blockTestPointY}
	gotNode, gotOK := list.HitTest(point)
	wantNode, wantOK := full.HitTest(point)
	if gotNode != wantNode || gotOK != wantOK {
		t.Fatalf("HitTest = %d, %v; want %d, %v", gotNode, gotOK, wantNode, wantOK)
	}
	gotRect, gotOK := list.NodeRect(blockTestSiblingNode)
	wantRect, wantOK := full.NodeRect(blockTestSiblingNode)
	if gotRect != wantRect || gotOK != wantOK {
		t.Fatalf("sibling NodeRect = %v, %v; want %v, %v", gotRect, gotOK, wantRect, wantOK)
	}
	setBlockTestBackground(tree, "")
	tree.Boxes[blockTestParentNode].Revision++
	if !list.UpdateBlocks(tree, nodes, []int32{blockTestParentNode}, scratch) {
		t.Fatal("incremental subtree removal fell back to a full build")
	}
	var removed DrawList
	if !removed.Build(tree, nodes) {
		t.Fatal("removal reference build")
	}
	if !slices.Equal(list.Ops, removed.Ops) || !slices.Equal(list.Images, removed.Images) ||
		!slices.Equal(list.subtreeOps, removed.subtreeOps) || !slices.Equal(list.leafOps, removed.leafOps) || !slices.Equal(list.childOps, removed.childOps) {
		t.Fatal("subtree removal differs from a full build")
	}
}

func TestUpdateSubtreeWarmAllocs(t *testing.T) {
	tree, nodes, list, scratch := blockTestFixture(t)
	allocs := testing.AllocsPerRun(blockTestAllocRuns, func() {
		computed := tree.Boxes[blockTestParentNode].Style
		if computed.Background.Layers[0].Image == "" {
			setBlockTestBackground(tree, "parent.png")
		} else {
			setBlockTestBackground(tree, "")
		}
		tree.Boxes[blockTestParentNode].Revision++
		if !list.UpdateBlocks(tree, nodes, []int32{blockTestParentNode}, scratch) {
			t.Fatal("incremental subtree update fell back to a full build")
		}
	})
	if allocs != 0 {
		t.Fatalf("warm subtree update allocated %v times", allocs)
	}
}
