package uikit

import "github.com/SyntaxNyah/AsyncAO/internal/sdl"

// Layer is a pointer-input layer above the implicit base screen.
type Layer uint8

const (
	layerBase Layer = iota
	LayerFloating
	LayerPopover
)

// layerCap holds every floating window and popover with headroom for repeated torn-off windows.
const layerCap = 64

// layerEntry is one layer rectangle published during a draw pass.
type layerEntry struct {
	kind Layer
	id   WidgetID
	rect sdl.Rect
}

// PushLayer makes what follows belong to id's layer covering r.
func (c *Ctx) PushLayer(l Layer, id WidgetID, r sdl.Rect) {
	// Past the cap a layer is not recorded and blocks nothing; the list never outgrows its fixed array.
	if c.layerStackN >= layerCap || len(c.layerSeq) >= layerCap {
		c.layerOverflow++
		return
	}
	e := layerEntry{kind: l, id: id, rect: r}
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
		if e.kind == want.kind && e.id == want.id {
			return true
		}
	}
	return false
}

// layerHit reports whether x,y belongs to the current layer under last pass's stacking.
func (c *Ctx) layerHit(x, y int32) bool {
	cur := c.currentLayer()
	if cur.kind == layerBase {
		for _, e := range c.drawnLayerSeq {
			if PointIn(x, y, e.rect) {
				return false
			}
		}
		return true
	}
	if !PointIn(x, y, cur.rect) {
		return false
	}
	top, covered := layerEntry{}, false
	for _, e := range c.drawnLayerSeq {
		if PointIn(x, y, e.rect) && (!covered || e.kind >= top.kind) {
			top, covered = e, true
		}
	}
	if covered && top.kind == cur.kind && top.id == cur.id {
		return true
	}
	if c.layerDrawn(cur) {
		return false
	}
	for _, e := range c.drawnLayerSeq {
		if e.kind > cur.kind && PointIn(x, y, e.rect) {
			return false
		}
	}
	return true
}
