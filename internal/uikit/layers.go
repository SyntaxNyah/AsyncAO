package uikit

import (
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// Layers owns pointer-input layers.
type Layers struct {
	// Layer lists use fixed backing arrays and swap slice headers in Frame.BeginDraw; the stack names the current layer.
	layerBuffers  [2][layerCap]layerEntry
	layerSeq      []layerEntry
	drawnLayerSeq []layerEntry
	layerStack    [layerCap]layerEntry
	layerStackN   int
	layerOverflow int
	drawPassOpen  bool // raw pointer reads are layer-filtered only between Frame.BeginDraw and Frame.Finish
	input         *Input
}

func newLayers(in *Input) *Layers { return &Layers{input: in} }

func (ly *Layers) beginFrame() { ly.drawPassOpen = false }
func (ly *Layers) openPass()   { ly.drawPassOpen = true }
func (ly *Layers) finish()     { ly.drawPassOpen = false }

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

// Push makes what follows belong to id's layer covering r.
func (ly *Layers) Push(l Layer, id WidgetID, r sdl.Rect) {
	// Past the cap a layer is not recorded and blocks nothing; the list never outgrows its fixed array.
	if ly.layerStackN >= layerCap || len(ly.layerSeq) >= layerCap {
		ly.layerOverflow++
		return
	}
	e := layerEntry{kind: l, id: id, rect: r, fresh: !ly.layerDrawn(layerEntry{kind: l, id: id})}
	ly.layerSeq = append(ly.layerSeq, e)
	ly.layerStack[ly.layerStackN] = e
	ly.layerStackN++
}

// Pop returns to the enclosing layer.
func (ly *Layers) Pop() {
	if ly.layerOverflow > 0 {
		ly.layerOverflow--
		return
	}
	if ly.layerStackN > 0 {
		ly.layerStackN--
	}
}

// beginLayerPass publishes last pass's list and opens an empty one.
func (ly *Layers) beginLayerPass() {
	if ly.layerSeq == nil {
		ly.layerSeq = ly.layerBuffers[0][:0]
		ly.drawnLayerSeq = ly.layerBuffers[1][:0]
	}
	ly.drawnLayerSeq, ly.layerSeq = ly.layerSeq, ly.drawnLayerSeq[:0]
	ly.layerStackN, ly.layerOverflow = 0, 0
}

// currentLayer returns the open layer, or the implicit base screen.
func (ly *Layers) currentLayer() layerEntry {
	if ly.layerStackN == 0 {
		return layerEntry{kind: layerBase}
	}
	return ly.layerStack[ly.layerStackN-1]
}

// layerDrawn reports whether the same layer was in last pass's list.
func (ly *Layers) layerDrawn(want layerEntry) bool {
	for _, e := range ly.drawnLayerSeq {
		if !e.closed && e.kind == want.kind && e.id == want.id {
			return true
		}
	}
	return false
}

// layerIterator walks last pass's entries, then entries first published this pass.
type layerIterator struct {
	c       *Layers
	index   int
	current bool
}

func (ly *Layers) layers() layerIterator { return layerIterator{c: ly} }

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
func (ly *Layers) layerTop(x, y int32) (layerEntry, bool) {
	top, covered := layerEntry{}, false
	it := ly.layers()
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
func (ly *Layers) layerHit(x, y int32) bool {
	cur := ly.currentLayer()
	if cur.kind == layerBase {
		it := ly.layers()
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
	top, covered := ly.layerTop(x, y)
	if covered && top.kind == cur.kind && top.id == cur.id {
		return true
	}
	if ly.layerDrawn(cur) {
		return false
	}
	it := ly.layers()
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
func (ly *Layers) pointerBelowModal() bool {
	if !ly.drawPassOpen {
		return false
	}
	cur := ly.currentLayer()
	if cur.kind >= LayerPopover {
		return false
	}
	top, covered := layerEntry{}, false
	it := ly.layers()
	for {
		e, ok := it.next()
		if !ok {
			break
		}
		if e.kind == LayerModal && PointIn(ly.input.mouseX, ly.input.mouseY, e.rect) {
			top, covered = e, true
		}
	}
	if !covered {
		return false
	}
	return cur.kind != LayerModal || cur.id != top.id
}

// Layers.ModalOpen reports whether a modal layer is open in the last or current draw pass.
func (ly *Layers) ModalOpen() bool {
	it := ly.layers()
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

// Layers.PopoverOpen reports whether a popover layer is open in the last or current draw pass.
func (ly *Layers) PopoverOpen() bool {
	it := ly.layers()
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

// Layers.ModalOrPopoverUnderPointer reports whether a modal or popover layer covers the real pointer.
func (ly *Layers) ModalOrPopoverUnderPointer() bool {
	it := ly.layers()
	for {
		e, ok := it.next()
		if !ok {
			return false
		}
		if e.kind >= LayerModal && PointIn(ly.input.mouseX, ly.input.mouseY, e.rect) {
			return true
		}
	}
}

// escLayer returns the topmost layer that asked for Escape in the last pass.
func (ly *Layers) escLayer() (layerEntry, bool) {
	top, found := layerEntry{}, false
	for _, e := range ly.drawnLayerSeq {
		if e.esc && !e.closed && (!found || e.kind >= top.kind) {
			top, found = e, true
		}
	}
	return top, found
}

// Retire stops id from blocking input in the current and next pass.
func (ly *Layers) Retire(id WidgetID) {
	for i := range ly.drawnLayerSeq {
		if ly.drawnLayerSeq[i].id == id {
			ly.drawnLayerSeq[i].closed = true
		}
	}
	for i := range ly.layerSeq {
		if ly.layerSeq[i].id == id {
			ly.layerSeq[i].closed = true
		}
	}
	for i := 0; i < ly.layerStackN; i++ {
		if ly.layerStack[i].id == id {
			ly.layerStack[i].closed = true
		}
	}
}

// Layers.EscFor reports and takes Escape when id is the topmost layer that called Layers.EscFor in the last pass.
func (ly *Layers) EscFor(id WidgetID) bool {
	if ly.layerStackN == 0 {
		return false
	}
	cur := &ly.layerStack[ly.layerStackN-1]
	if cur.id != id || cur.closed {
		return false
	}
	cur.esc = true
	for i := len(ly.layerSeq) - 1; i >= 0; i-- {
		e := &ly.layerSeq[i]
		if e.kind == cur.kind && e.id == cur.id && !e.closed {
			e.esc = true
			break
		}
	}
	top, ok := ly.escLayer()
	if !ly.input.escPressed || !ok || top.kind != cur.kind || top.id != cur.id {
		return false
	}
	ly.input.TakeEsc()
	ly.Retire(id)
	return true
}

// Layers.EscGoesToLayer reports that Escape was pressed and a layer called Layers.EscFor in the last pass.
func (ly *Layers) EscGoesToLayer() bool {
	if !ly.input.escPressed {
		return false
	}
	_, ok := ly.escLayer()
	return ok
}
