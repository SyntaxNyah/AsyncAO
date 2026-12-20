package uikit

import (
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

func (b *drawBuilder) scrollbars(index int32, box *layout.Box) {
	if box.Style == nil {
		return
	}
	for _, vertical := range [...]bool{true, false} {
		track := scrollbarTrack(box, vertical)
		always := box.Style.Overflow == style.OverflowScroll
		geometry := makeScrollbarGeometry(track, 0, box.ScrollSize.Y, box.Content.H, always, vertical)
		if !vertical {
			geometry = makeScrollbarGeometry(track, 0, box.ScrollSize.X, box.Content.W, always, vertical)
		}
		if !geometry.visible {
			continue
		}
		b.emit(DrawOp{
			Kind: DrawScrollbar, Node: index, Rect: track,
			ScrollContent: box.ScrollSize, ScrollVisible: layout.Point{X: box.Content.W, Y: box.Content.H},
			ScrollAlways: always, ScrollVertical: vertical, ScrollbarColor: box.Style.ScrollbarColor,
		})
	}
}

func (p *Painter) scrollbar(op DrawOp) {
	offset := op.ScrollOffset
	if p.scroll != nil && op.Node >= 0 && int(op.Node) < len(*p.scroll) {
		offset = (*p.scroll)[op.Node]
	}
	content, visible := op.ScrollContent.Y, op.ScrollVisible.Y
	position := offset.Y
	if !op.ScrollVertical {
		content, visible = op.ScrollContent.X, op.ScrollVisible.X
		position = offset.X
	}
	geometry := makeScrollbarGeometry(op.Rect, position, content, visible, op.ScrollAlways, op.ScrollVertical)
	if !geometry.visible {
		return
	}
	hover := false
	if p.ctx != nil && p.ctx.Input != nil {
		x, y := p.ctx.Input.Mouse()
		point := layout.Point{X: float32(x), Y: float32(y)}
		id := NoWidget
		if op.Node >= 0 && int(op.Node) < len(p.scrollIDs) {
			id = p.scrollIDs[op.Node]
		}
		capture := scrollbarWidgetID(id, op.ScrollVertical)
		hover = p.ctx.Input.capture == capture || p.ctx.Input.capture == NoWidget && scrollbarPointIn(point, scrollbarGrabRect(geometry.track, op.ScrollVertical))
	}
	trackColor, thumbColor := scrollbarColors(op.ScrollbarColor, hover)
	p.ctx.Draw.Fill(p.projectRect(geometry.track, p.transform), trackColor)
	p.ctx.Draw.Fill(p.projectRect(geometry.thumb, p.transform), thumbColor)
}
