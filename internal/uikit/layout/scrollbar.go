package layout

import "github.com/SyntaxNyah/AsyncAO/internal/uikit/style"

// scrollbarReservation is the space classic scrollbars take from a box's content and clip rectangles.
type scrollbarReservation struct {
	vertical   float32
	horizontal float32
}

func (c *context) scrollbarReservation(index int32) scrollbarReservation {
	if c.tree == nil || index < 0 || int(index) >= len(c.tree.scrollbars) {
		return scrollbarReservation{}
	}
	return c.tree.scrollbars[index]
}

func (c *context) contentRect(index int32, out Rect, insets boxInsets) Rect {
	content := contentRect(out, insets)
	reservation := c.scrollbarReservation(index)
	content.W = max(0, content.W-reservation.vertical)
	content.H = max(0, content.H-reservation.horizontal)
	return content
}

func (c *context) setScrollbarGeometry(index int32, b *Box, insets boxInsets) {
	b.Scrollbar = Rect{}
	b.HorizontalScrollbar = Rect{}
	reservation := c.scrollbarReservation(index)
	paddingW := max(0, b.Out.W-insets.border[leftSide]-insets.border[rightSide])
	paddingH := max(0, b.Out.H-insets.border[topSide]-insets.border[bottomSide])
	if reservation.vertical > 0 {
		b.Scrollbar = Rect{
			X: b.Out.X + b.Out.W - insets.border[rightSide] - reservation.vertical,
			Y: b.Out.Y + insets.border[topSide],
			W: reservation.vertical,
			H: max(0, paddingH-reservation.horizontal),
		}
	}
	if reservation.horizontal > 0 {
		b.HorizontalScrollbar = Rect{
			X: b.Out.X + insets.border[leftSide],
			Y: b.Out.Y + b.Out.H - insets.border[bottomSide] - reservation.horizontal,
			W: max(0, paddingW-reservation.vertical),
			H: reservation.horizontal,
		}
	}
}

func hasScrollOffset(s *style.Computed) bool {
	return s != nil && s.Overflow != style.OverflowVisible && s.Overflow != style.OverflowClip
}

func scrollbarLaneWidth(s *style.Computed) float32 {
	if s == nil || s.ScrollbarWidth == style.ScrollbarWidthNone {
		return 0
	}
	if s.ScrollbarWidth == style.ScrollbarWidthThin {
		return ScrollbarThinWidthPx
	}
	return ScrollbarWidthPx
}

// updateScrollbarReservations measures overflow and applies classic scrollbar space. A changed reservation
// invalidates layout caches so the next pass lays children out against the reduced content box.
func (t *Tree) updateScrollbarReservations() bool {
	if t == nil || len(t.Boxes) == 0 {
		return false
	}
	for len(t.scrollbars) < len(t.Boxes) {
		t.scrollbars = append(t.scrollbars, scrollbarReservation{})
	}
	changed := false
	for index := range t.Boxes {
		b := &t.Boxes[index]
		var next scrollbarReservation
		if b.Style != nil && b.Style.Display != style.DisplayNone {
			width := scrollbarLaneWidth(b.Style)
			switch b.Style.Overflow {
			case style.OverflowScroll:
				next.vertical, next.horizontal = width, width
			case style.OverflowAuto:
				if b.ScrollSize.Y > b.Content.H || b.Style.ScrollbarGutter == style.ScrollbarGutterStable {
					next.vertical = width
				}
				if b.ScrollSize.X > b.Content.W {
					next.horizontal = width
				}
			}
		}
		if t.scrollbars[index] != next {
			t.scrollbars[index] = next
			changed = true
		}
	}
	return changed
}
