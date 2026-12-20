package uikit

import (
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

func (b *drawBuilder) outline(index int32, box *layout.Box) {
	s := box.Style
	if box.OutlineWidth <= 0 || s.OutlineStyle == style.BorderNone || s.OutlineColor.A == 0 {
		return
	}
	expansion := box.OutlineOffset + box.OutlineWidth
	r := box.Out
	r.X -= expansion
	r.Y -= expansion
	r.W += 2 * expansion
	r.H += 2 * expansion
	width := box.OutlineWidth
	b.emit(DrawOp{
		Kind: DrawBorder, Node: index, Rect: r, Color: s.OutlineColor,
		Radius: max(0, s.Radius+expansion), BorderStyle: s.OutlineStyle,
		Border: style.Insets{Top: width, Right: width, Bottom: width, Left: width},
	})
}
