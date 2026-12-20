package uikit

// FloatingLayerIterator walks the live floating layers in their retained order without allocating.
type FloatingLayerIterator struct {
	layers  *Layers
	order   uint64
	reverse bool
	started bool
}

// Floating returns an iterator from the bottom floating layer to the top.
func (ly *Layers) Floating() FloatingLayerIterator {
	return FloatingLayerIterator{layers: ly}
}

// FloatingReverse returns an iterator from the top floating layer to the bottom.
func (ly *Layers) FloatingReverse() FloatingLayerIterator {
	return FloatingLayerIterator{layers: ly, reverse: true}
}

// Next returns the next floating layer's id and scope.
func (it *FloatingLayerIterator) Next() (WidgetID, Scope, bool) {
	var best *layerEntry
	for i := range it.layers.entries {
		e := &it.layers.entries[i]
		if !e.open || e.kind != LayerFloating || !it.layers.isLive(e.key.scope) {
			continue
		}
		if !it.started {
			if best == nil || it.better(e, best) {
				best = e
			}
			continue
		}
		if it.reverse && e.order < it.order || !it.reverse && e.order > it.order {
			if best == nil || it.better(e, best) {
				best = e
			}
		}
	}
	if best == nil {
		return NoWidget, GlobalScope, false
	}
	it.order, it.started = best.order, true
	return best.key.id, best.key.scope, true
}

// better reports whether candidate belongs before current in this iterator's direction.
func (it *FloatingLayerIterator) better(candidate, current *layerEntry) bool {
	if it.reverse {
		return candidate.order > current.order
	}
	return candidate.order < current.order
}
