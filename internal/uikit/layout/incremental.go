package layout

import (
	"slices"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

// ManageLayout marks a tree as using explicit dirty-box invalidation.
func (t *Tree) ManageLayout() {
	if t != nil {
		t.managed = true
	}
}

// MarkLayoutDirty schedules one box for an incremental layout pass.
func (t *Tree) MarkLayoutDirty(index int32) {
	if t == nil || index < 0 || int(index) >= len(t.Boxes) {
		return
	}
	b := &t.Boxes[index]
	if b.scratch.layoutDirty {
		return
	}
	b.scratch.layoutDirty = true
	t.managed = true
	t.dirty = append(t.dirty, index)
}

// MarkPostLayoutDirty requests absolute and sticky positioning after an incremental pass.
func (t *Tree) MarkPostLayoutDirty() {
	if t != nil {
		t.postDirty = true
	}
}

// ClearLayoutDirty clears pending incremental work.
func (t *Tree) ClearLayoutDirty() {
	if t == nil {
		return
	}
	for _, index := range t.dirty {
		if index >= 0 && int(index) < len(t.Boxes) {
			t.Boxes[index].scratch.layoutDirty = false
		}
	}
	t.dirty = t.dirty[:0]
	t.postDirty = false
}

// LayoutBoundary reports whether changes below index cannot invalidate its parent.
func (t *Tree) LayoutBoundary(index int32) bool {
	if t == nil || index < 0 || int(index) >= len(t.Boxes) {
		return false
	}
	b := &t.Boxes[index]
	if b.Style == nil {
		return false
	}
	if b.Style.Contain&(style.ContainLayout|style.ContainPaint|style.ContainSize) != 0 {
		return true
	}
	if b.Style.Contain&style.ContainInlineSize != 0 && b.scratch.heightDefinite {
		return true
	}
	return b.scratch.widthDefinite && b.scratch.heightDefinite
}

func rootFrame(viewport Rect) frame {
	return frame{
		x: viewport.X, y: viewport.Y,
		containing: Rect{X: viewport.X, Y: viewport.Y, W: viewport.W, H: viewport.H},
		definiteH:  true, forcedW: viewport.W, forcedH: viewport.H,
		hasForcedW: true, hasForcedH: true, forcedHDefinite: true,
	}
}

func (t *Tree) dirtyNeedsPost() bool {
	if t.postDirty {
		return true
	}
	for _, index := range t.dirty {
		b := &t.Boxes[index]
		if b.scratch.subtreeSticky || b.scratch.subtreeAbsolute {
			return true
		}
	}
	return false
}

// InvalidateLayoutCaches forces the next layout to recompute every box.
func (t *Tree) InvalidateLayoutCaches() {
	for index := range t.Boxes {
		t.Boxes[index].scratch.layoutCache = [layoutCacheWays]layoutCacheEntry{}
	}
}

func (c *context) cachedLayout(index int32, f frame) bool {
	b := &c.tree.Boxes[index]
	if b.Revision == 0 {
		return false
	}
	scroll := c.offset(index)
	for _, entry := range b.scratch.layoutCache {
		if entry.valid && entry.revision == b.Revision && entry.frame == f && entry.scroll == scroll {
			return true
		}
	}
	return false
}

func (c *context) layoutDirtyBoxes() bool {
	slices.Sort(c.tree.dirty)
	for _, index := range c.tree.dirty {
		if !c.tree.Boxes[index].scratch.lastFrameValid {
			return false
		}
	}
	for _, index := range c.tree.dirty {
		b := &c.tree.Boxes[index]
		c.layoutBox(index, b.scratch.lastFrame)
	}
	return true
}
