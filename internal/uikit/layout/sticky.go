package layout

import "github.com/SyntaxNyah/AsyncAO/internal/uikit/style"

type stickyContext struct {
	scrollRect    Rect
	parentContent Rect
	hasScroll     bool
	hasParent     bool
}

func restoreNormal(t *Tree) {
	c := context{tree: t}
	c.restoreNormalBox(0)
}

func (c *context) restoreNormalBox(index int32) {
	b := &c.tree.Boxes[index]
	if !b.scratch.subtreeSticky && b.applied == (Point{}) {
		return
	}
	if b.normalValid && b.applied != (Point{}) {
		delta := Point{X: -b.applied.X, Y: -b.applied.Y}
		c.offsetBox(index, delta.X, delta.Y)
		c.shiftApplied(index, delta)
	}
	for _, kid := range b.Kids {
		if kid >= 0 && int(kid) < len(c.tree.Boxes) {
			c.restoreNormalBox(kid)
		}
	}
}

func clearNormal(t *Tree) {
	for index := range t.Boxes {
		t.Boxes[index].normalValid = false
		t.Boxes[index].applied = Point{}
	}
}

func (c *context) shiftApplied(index int32, delta Point) {
	b := &c.tree.Boxes[index]
	b.applied.X += delta.X
	b.applied.Y += delta.Y
	for _, kid := range b.Kids {
		if kid >= 0 && int(kid) < len(c.tree.Boxes) {
			c.shiftApplied(kid, delta)
		}
	}
}

func (c *context) snapshotNormal(index int32) {
	b := &c.tree.Boxes[index]
	b.normal = b.Out
	b.applied = Point{}
	b.normalValid = true
	if b.Style != nil && b.Style.Position == style.PositionSticky {
		c.tree.hasSticky = true
	}
	for _, kid := range b.Kids {
		if kid >= 0 && int(kid) < len(c.tree.Boxes) {
			c.snapshotNormal(kid)
		}
	}
}

func (c *context) placeSticky(index int32, parentDelta Point, inherited stickyContext) {
	b := &c.tree.Boxes[index]
	if !b.scratch.subtreeSticky && parentDelta == (Point{}) && b.applied == (Point{}) {
		return
	}
	if b.Style == nil || b.Style.Display == style.DisplayNone {
		return
	}
	c.moveApplied(index, parentDelta)
	ownDelta := parentDelta
	if b.Style.Position == style.PositionSticky && inherited.hasScroll {
		extra := c.stickyOffset(b, inherited)
		if extra != (Point{}) {
			c.offsetBox(index, extra.X, extra.Y)
			c.shiftApplied(index, extra)
			ownDelta.X += extra.X
			ownDelta.Y += extra.Y
		}
	}
	next := inherited
	next.parentContent = b.Content
	next.hasParent = true
	if b.Style.Overflow != style.OverflowVisible {
		next.scrollRect = b.Clip
		next.hasScroll = true
	}
	for _, kid := range b.Kids {
		if kid >= 0 && int(kid) < len(c.tree.Boxes) {
			c.placeSticky(kid, ownDelta, next)
		}
	}
}

func (c *context) moveApplied(index int32, delta Point) {
	b := &c.tree.Boxes[index]
	change := Point{X: delta.X - b.applied.X, Y: delta.Y - b.applied.Y}
	if change == (Point{}) {
		return
	}
	c.offsetBox(index, change.X, change.Y)
	c.shiftApplied(index, change)
}

func (c *context) stickyOffset(b *Box, inherited stickyContext) Point {
	s := b.Style
	left, hasLeft := c.resolveLength(s.Inset[leftSide], inherited.scrollRect.W, inherited.scrollRect, true, s.Font)
	right, hasRight := c.resolveLength(s.Inset[rightSide], inherited.scrollRect.W, inherited.scrollRect, true, s.Font)
	top, hasTop := c.resolveLength(s.Inset[topSide], inherited.scrollRect.H, inherited.scrollRect, true, s.Font)
	bottom, hasBottom := c.resolveLength(s.Inset[bottomSide], inherited.scrollRect.H, inherited.scrollRect, true, s.Font)
	x := b.Out.X
	y := b.Out.Y
	if hasLeft || hasRight {
		x = stickyAxis(x, b.Out.W, inherited.scrollRect.X, inherited.scrollRect.W, left, right, hasLeft, hasRight)
	}
	if hasTop || hasBottom {
		y = stickyAxis(y, b.Out.H, inherited.scrollRect.Y, inherited.scrollRect.H, top, bottom, hasTop, hasBottom)
	}
	if inherited.hasParent {
		x = constrainStickyParent(x, b.Out.W, inherited.parentContent.X, inherited.parentContent.W)
		y = constrainStickyParent(y, b.Out.H, inherited.parentContent.Y, inherited.parentContent.H)
	}
	return Point{X: x - b.Out.X, Y: y - b.Out.Y}
}

func stickyAxis(position, size, scrollStart, scrollSize, before, after float32, hasBefore, hasAfter bool) float32 {
	minimum := scrollStart + before
	maximum := scrollStart + scrollSize - after - size
	if hasBefore && hasAfter && minimum <= maximum {
		return min(max(position, minimum), maximum)
	}
	if hasBefore {
		return max(position, minimum)
	}
	if hasAfter {
		return min(position, maximum)
	}
	return position
}

func constrainStickyParent(position, size, parentStart, parentSize float32) float32 {
	maximum := parentStart + parentSize - size
	if maximum < parentStart {
		return parentStart
	}
	return min(max(position, parentStart), maximum)
}

func offsetNormal(t *Tree, index int32, delta Point) {
	b := &t.Boxes[index]
	if b.normalValid {
		b.normal.X += delta.X
		b.normal.Y += delta.Y
		b.applied.X -= delta.X
		b.applied.Y -= delta.Y
	}
	b.scratch.layoutCache = [layoutCacheWays]layoutCacheEntry{}
	for _, kid := range b.Kids {
		if kid >= 0 && int(kid) < len(t.Boxes) {
			offsetNormal(t, kid, delta)
		}
	}
}
