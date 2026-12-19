package uikit

import "github.com/SyntaxNyah/AsyncAO/internal/sdl"

// Layer is a pointer-input layer above the implicit base screen.
type Layer uint8

const (
	layerBase Layer = iota
	LayerFloating
	LayerModal
	LayerPopover
)

// layerCap holds every floating window and popover with headroom for repeated torn-off windows.
const layerCap = 64

// layerEntry is one layer rectangle published during a draw pass.
type layerEntry struct {
	kind   Layer
	id     WidgetID
	rect   sdl.Rect
	fresh  bool
	esc    bool
	closed bool
}

// PushLayer makes what follows belong to id's layer covering r.
func (c *Ctx) PushLayer(l Layer, id WidgetID, r sdl.Rect) {
	// Past the cap a layer is not recorded and blocks nothing; the list never outgrows its fixed array.
	if c.layerStackN >= layerCap || len(c.layerSeq) >= layerCap {
		c.layerOverflow++
		return
	}
	e := layerEntry{kind: l, id: id, rect: r, fresh: !c.layerDrawn(layerEntry{kind: l, id: id})}
	c.layerSeq = append(c.layerSeq, e)
	c.layerStack[c.layerStackN] = e
	c.layerStackN++
}

// PopLayer returns to the enclosing layer.
func (c *Ctx) PopLayer() {
	if c.layerOverflow > 0 {
		c.layerOverflow--
		return
	}
	if c.layerStackN > 0 {
		c.layerStackN--
	}
}

// beginLayerPass publishes last pass's list and opens an empty one.
func (c *Ctx) beginLayerPass() {
	if c.layerSeq == nil {
		c.layerSeq = c.layerBuffers[0][:0]
		c.drawnLayerSeq = c.layerBuffers[1][:0]
	}
	c.drawnLayerSeq, c.layerSeq = c.layerSeq, c.drawnLayerSeq[:0]
	c.layerStackN, c.layerOverflow = 0, 0
}

// currentLayer returns the open layer, or the implicit base screen.
func (c *Ctx) currentLayer() layerEntry {
	if c.layerStackN == 0 {
		return layerEntry{kind: layerBase}
	}
	return c.layerStack[c.layerStackN-1]
}

// layerDrawn reports whether the same layer was in last pass's list.
func (c *Ctx) layerDrawn(want layerEntry) bool {
	for _, e := range c.drawnLayerSeq {
		if !e.closed && e.kind == want.kind && e.id == want.id {
			return true
		}
	}
	return false
}

// layerIterator walks last pass's entries, then entries first published this pass.
type layerIterator struct {
	c       *Ctx
	index   int
	current bool
}

func (c *Ctx) layers() layerIterator { return layerIterator{c: c} }

func (it *layerIterator) next() (layerEntry, bool) {
	for it.index < len(it.c.drawnLayerSeq) {
		e := it.c.drawnLayerSeq[it.index]
		it.index++
		if !e.closed {
			return e, true
		}
	}
	if !it.current {
		it.current, it.index = true, 0
	}
	for it.index < len(it.c.layerSeq) {
		e := it.c.layerSeq[it.index]
		it.index++
		if e.fresh && !e.closed {
			return e, true
		}
	}
	return layerEntry{}, false
}

// layerTop returns the top layer at x,y, including layers first published this pass after last pass's list.
func (c *Ctx) layerTop(x, y int32) (layerEntry, bool) {
	top, covered := layerEntry{}, false
	it := c.layers()
	for {
		e, ok := it.next()
		if !ok {
			break
		}
		if PointIn(x, y, e.rect) && (!covered || e.kind >= top.kind) {
			top, covered = e, true
		}
	}
	return top, covered
}

// layerHit reports whether x,y belongs to the current layer under last pass's stacking.
func (c *Ctx) layerHit(x, y int32) bool {
	cur := c.currentLayer()
	if cur.kind == layerBase {
		it := c.layers()
		for {
			e, ok := it.next()
			if !ok {
				return true
			}
			if PointIn(x, y, e.rect) {
				return false
			}
		}
	}
	if !PointIn(x, y, cur.rect) {
		return false
	}
	top, covered := c.layerTop(x, y)
	if covered && top.kind == cur.kind && top.id == cur.id {
		return true
	}
	if c.layerDrawn(cur) {
		return false
	}
	it := c.layers()
	for {
		e, ok := it.next()
		if !ok {
			return true
		}
		if e.kind > cur.kind && PointIn(x, y, e.rect) {
			return false
		}
	}
}

// pointerBelowModal reports that raw pointer reads belong below the top modal during a draw pass.
func (c *Ctx) pointerBelowModal() bool {
	if !c.drawPassOpen {
		return false
	}
	cur := c.currentLayer()
	if cur.kind >= LayerPopover {
		return false
	}
	top, covered := layerEntry{}, false
	it := c.layers()
	for {
		e, ok := it.next()
		if !ok {
			break
		}
		if e.kind == LayerModal && PointIn(c.mouseX, c.mouseY, e.rect) {
			top, covered = e, true
		}
	}
	if !covered {
		return false
	}
	return cur.kind != LayerModal || cur.id != top.id
}

// ModalOpen reports whether a modal layer is open in the last or current draw pass.
func (c *Ctx) ModalOpen() bool {
	it := c.layers()
	for {
		e, ok := it.next()
		if !ok {
			return false
		}
		if e.kind == LayerModal {
			return true
		}
	}
}

// PopoverOpen reports whether a popover layer is open in the last or current draw pass.
func (c *Ctx) PopoverOpen() bool {
	it := c.layers()
	for {
		e, ok := it.next()
		if !ok {
			return false
		}
		if e.kind == LayerPopover {
			return true
		}
	}
}

// ModalOrPopoverUnderPointer reports whether a modal or popover layer covers the real pointer.
func (c *Ctx) ModalOrPopoverUnderPointer() bool {
	it := c.layers()
	for {
		e, ok := it.next()
		if !ok {
			return false
		}
		if e.kind >= LayerModal && PointIn(c.mouseX, c.mouseY, e.rect) {
			return true
		}
	}
}

// escLayer returns the topmost layer that asked for Escape in the last pass.
func (c *Ctx) escLayer() (layerEntry, bool) {
	top, found := layerEntry{}, false
	for _, e := range c.drawnLayerSeq {
		if e.esc && !e.closed && (!found || e.kind >= top.kind) {
			top, found = e, true
		}
	}
	return top, found
}

// RetireLayer stops id from blocking input in the current and next pass.
func (c *Ctx) RetireLayer(id WidgetID) {
	for i := range c.drawnLayerSeq {
		if c.drawnLayerSeq[i].id == id {
			c.drawnLayerSeq[i].closed = true
		}
	}
	for i := range c.layerSeq {
		if c.layerSeq[i].id == id {
			c.layerSeq[i].closed = true
		}
	}
	for i := 0; i < c.layerStackN; i++ {
		if c.layerStack[i].id == id {
			c.layerStack[i].closed = true
		}
	}
}

// EscFor reports and takes Escape when id is the topmost layer that called EscFor in the last pass.
func (c *Ctx) EscFor(id WidgetID) bool {
	if c.layerStackN == 0 {
		return false
	}
	cur := &c.layerStack[c.layerStackN-1]
	if cur.id != id || cur.closed {
		return false
	}
	cur.esc = true
	for i := len(c.layerSeq) - 1; i >= 0; i-- {
		e := &c.layerSeq[i]
		if e.kind == cur.kind && e.id == cur.id && !e.closed {
			e.esc = true
			break
		}
	}
	top, ok := c.escLayer()
	if !c.escPressed || !ok || top.kind != cur.kind || top.id != cur.id {
		return false
	}
	c.escPressed = false
	c.RetireLayer(id)
	return true
}

// EscGoesToLayer reports that Escape was pressed and a layer called EscFor in the last pass.
func (c *Ctx) EscGoesToLayer() bool {
	if !c.escPressed {
		return false
	}
	_, ok := c.escLayer()
	return ok
}
