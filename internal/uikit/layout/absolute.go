package layout

import "github.com/SyntaxNyah/AsyncAO/internal/uikit/style"

type absoluteContext struct {
	index    int32
	rect     Rect
	content  Rect
	scroll   Point
	definite bool
	valid    bool
}

func (c *context) placeAbsolutes(index int32, inherited absoluteContext) {
	b := &c.tree.Boxes[index]
	if !b.scratch.subtreeAbsolute {
		return
	}
	if b.Style == nil || b.Style.Display == style.DisplayNone {
		return
	}
	next := inherited
	if index == 0 || b.Style.Position == style.PositionAbsolute {
		insets := b.scratch.insets
		reservation := c.scrollbarReservation(index)
		next = absoluteContext{
			index: index,
			rect: Rect{
				X: b.Out.X + insets.border[leftSide], Y: b.Out.Y + insets.border[topSide],
				W: max(0, b.Out.W-insets.border[leftSide]-insets.border[rightSide]-reservation.vertical),
				H: max(0, b.Out.H-insets.border[topSide]-insets.border[bottomSide]-reservation.horizontal),
			},
			content:  c.contentRect(index, b.Out, insets),
			definite: b.scratch.heightDefinite,
			valid:    true,
		}
		if hasScrollOffset(b.Style) {
			next.scroll = c.offset(index)
			next.rect.X -= next.scroll.X
			next.rect.Y -= next.scroll.Y
		}
	}
	for _, kid := range b.Kids {
		if kid < 0 || int(kid) >= len(c.tree.Boxes) {
			continue
		}
		child := &c.tree.Boxes[kid]
		if child.Style == nil || child.Style.Display == style.DisplayNone {
			c.hideBox(kid)
			continue
		}
		if child.Style.Position == style.PositionAbsolute {
			c.layoutAbsolute(kid, next)
		} else {
			c.placeAbsolutes(kid, next)
		}
	}
}

func (c *context) layoutAbsolute(index int32, ancestor absoluteContext) {
	b := &c.tree.Boxes[index]
	s := b.Style
	insets := c.resolveInsets(index, s, ancestor.rect)
	b.scratch.insets = insets
	left, leftOK := c.resolveLength(s.Inset[leftSide], ancestor.rect.W, ancestor.rect, true, s.Font)
	right, rightOK := c.resolveLength(s.Inset[rightSide], ancestor.rect.W, ancestor.rect, true, s.Font)
	top, topOK := c.resolveLength(s.Inset[topSide], ancestor.rect.H, ancestor.rect, ancestor.definite, s.Font)
	bottom, bottomOK := c.resolveLength(s.Inset[bottomSide], ancestor.rect.H, ancestor.rect, ancestor.definite, s.Font)
	marginW := insets.margin[leftSide] + insets.margin[rightSide]
	marginH := insets.margin[topSide] + insets.margin[bottomSide]
	availableW := ancestor.rect.W - marginW
	if leftOK {
		availableW -= left
	}
	if rightOK {
		availableW -= right
	}
	width, widthDefinite := c.resolveLength(s.Width, ancestor.rect.W, ancestor.rect, true, s.Font)
	if leftOK && rightOK && !widthDefinite {
		width, widthDefinite = availableW, true
	} else if !widthDefinite {
		width = min(c.intrinsic(index, horizontal, false), max(0, availableW))
		widthDefinite = true
	}
	width = c.clampDimension(s, horizontal, width, ancestor.rect, ancestor.definite)
	x := b.scratch.staticPos.X + insets.margin[leftSide]
	if leftOK {
		x = ancestor.rect.X + left + insets.margin[leftSide]
	} else if rightOK {
		x = ancestor.rect.X + ancestor.rect.W - right - insets.margin[rightSide] - width
	}
	availableH := ancestor.rect.H - marginH
	if topOK {
		availableH -= top
	}
	if bottomOK {
		availableH -= bottom
	}
	height, heightDefinite := c.resolveLength(s.Height, ancestor.rect.H, ancestor.rect, ancestor.definite, s.Font)
	if topOK && bottomOK && !heightDefinite {
		height, heightDefinite = availableH, true
	} else if !heightDefinite {
		height = min(c.intrinsic(index, vertical, false), max(0, availableH))
	}
	height = c.clampDimension(s, vertical, height, ancestor.rect, ancestor.definite)
	y := b.scratch.staticPos.Y + insets.margin[topSide]
	if topOK {
		y = ancestor.rect.Y + top + insets.margin[topSide]
	} else if bottomOK {
		y = ancestor.rect.Y + ancestor.rect.H - bottom - insets.margin[bottomSide] - height
	}
	f := frame{
		x: x, y: y, containing: ancestor.rect, definiteH: ancestor.definite,
		forcedW: width, hasForcedW: true, forcedH: height,
		hasForcedH: heightDefinite, forcedHDefinite: heightDefinite,
	}
	c.layoutBox(index, f)
	if bottomOK && !topOK && !heightDefinite {
		y = ancestor.rect.Y + ancestor.rect.H - bottom - insets.margin[bottomSide] - b.Out.H
		c.offsetBox(index, 0, y-b.Out.Y)
	}
	c.expandScroll(ancestor, b.Out)
	c.placeAbsolutes(index, absoluteContext{})
}

func (c *context) expandScroll(ancestor absoluteContext, out Rect) {
	if !ancestor.valid || ancestor.index < 0 || int(ancestor.index) >= len(c.tree.Boxes) {
		return
	}
	b := &c.tree.Boxes[ancestor.index]
	right := out.X + ancestor.scroll.X + out.W - ancestor.content.X
	bottom := out.Y + ancestor.scroll.Y + out.H - ancestor.content.Y
	b.ScrollSize.X = max(b.ScrollSize.X, right)
	b.ScrollSize.Y = max(b.ScrollSize.Y, bottom)
}
