package layout

import "github.com/SyntaxNyah/AsyncAO/internal/uikit/style"

// RepeatRowMetrics returns the column count and vertical pitch of a fixed-size repeat body.
// The parent and body must already have been laid out.
func RepeatRowMetrics(t *Tree, parent, body int32) (columns int, pitch, gap float32, grid bool, ok bool) {
	if t == nil || parent < 0 || body < 0 || int(parent) >= len(t.Boxes) || int(body) >= len(t.Boxes) {
		return 0, 0, 0, false, false
	}
	container := &t.Boxes[parent]
	item := &t.Boxes[body]
	if container.Style == nil || item.Style == nil {
		return 0, 0, 0, false, false
	}
	grid = container.Style.Display == style.DisplayGrid
	switch {
	case grid:
		columns = len(container.scratch.columns)
	case container.Style.Display == style.DisplayBlock:
		columns = 1
	case container.Style.Display == style.DisplayFlex && container.Style.Flex.Direction == style.FlexColumn:
		columns = 1
	default:
		return 0, 0, 0, false, false
	}
	c := context{tree: t}
	gap = c.flexGap(container.Style, vertical, container.Content, true)
	margins := item.scratch.insets.margin[topSide] + item.scratch.insets.margin[bottomSide]
	pitch = item.Out.H + margins + gap
	return columns, pitch, gap, grid, columns > 0 && pitch > 0
}
