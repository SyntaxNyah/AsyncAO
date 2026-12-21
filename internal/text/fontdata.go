package text

import (
	"sync"
	"unsafe"
)

// Caps on the font files a System keeps, so a runaway caller cannot pin memory.
const (
	maxFontFiles = 512
	maxFontBytes = 512 << 20
)

// FontRef names one font file registered with a System. Its generation changes when the slot is reused, so a
// reference kept past ReleaseFont never answers for another font. The zero value names nothing.
type FontRef struct{ id, gen uint32 }

// dataKey identifies a registered slice by identity: the same bytes registered twice share one entry.
type dataKey struct {
	first *byte
	n     int
}

type fontSlot struct {
	data []byte
	key  dataKey
	gen  uint32
	// adds counts AddFont calls not yet matched by ReleaseFont; faces counts open faces reading data.
	adds, faces int
	live        bool
}

// fontTable holds the font bytes. The bytes stay until every face made from them closes, because a face reads them.
type fontTable struct {
	mu    sync.Mutex
	slots []fontSlot
	free  []uint32
	byKey map[dataKey]uint32
	bytes int
	// maxBytes is the byte cap; tests lower it.
	maxBytes int
}

func newFontTable() *fontTable {
	return &fontTable{byKey: map[dataKey]uint32{}, maxBytes: maxFontBytes}
}

func (t *fontTable) add(data []byte) FontRef {
	if len(data) == 0 {
		return FontRef{}
	}
	key := dataKey{first: unsafe.SliceData(data), n: len(data)}
	t.mu.Lock()
	defer t.mu.Unlock()
	if id, ok := t.byKey[key]; ok {
		t.slots[id].adds++
		return FontRef{id: id, gen: t.slots[id].gen}
	}
	if len(t.slots)-len(t.free) >= maxFontFiles || t.bytes+len(data) > t.maxBytes {
		return FontRef{}
	}
	var id uint32
	if n := len(t.free); n > 0 {
		id = t.free[n-1]
		t.free = t.free[:n-1]
	} else {
		id = uint32(len(t.slots))
		t.slots = append(t.slots, fontSlot{})
	}
	slot := &t.slots[id]
	slot.gen++
	slot.data, slot.key, slot.adds, slot.faces, slot.live = data, key, 1, 0, true
	t.byKey[key] = id
	t.bytes += len(data)
	return FontRef{id: id, gen: slot.gen}
}

// slot returns ref's slot while ref is current and registered; the caller holds mu.
func (t *fontTable) slot(ref FontRef) *fontSlot {
	if int(ref.id) >= len(t.slots) {
		return nil
	}
	slot := &t.slots[ref.id]
	if !slot.live || slot.gen != ref.gen {
		return nil
	}
	return slot
}

// release undoes one add and reports whether the font stopped being registered.
func (t *fontTable) release(ref FontRef) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	slot := t.slot(ref)
	if slot == nil {
		return false
	}
	slot.adds--
	if slot.adds > 0 {
		return false
	}
	slot.live = false
	delete(t.byKey, slot.key)
	t.freeIfIdle(ref.id)
	return true
}

// freeIfIdle drops the bytes of a released font once no face reads them; the caller holds mu.
func (t *fontTable) freeIfIdle(id uint32) {
	slot := &t.slots[id]
	if slot.live || slot.faces > 0 || slot.data == nil {
		return
	}
	t.bytes -= len(slot.data)
	slot.data, slot.key = nil, dataKey{}
	t.free = append(t.free, id)
}

func (t *fontTable) data(ref FontRef) []byte {
	t.mu.Lock()
	defer t.mu.Unlock()
	if slot := t.slot(ref); slot != nil {
		return slot.data
	}
	return nil
}

// acquire counts a face about to read ref's bytes; the caller closes it with faceClosed.
func (t *fontTable) acquire(ref FontRef) []byte {
	t.mu.Lock()
	defer t.mu.Unlock()
	slot := t.slot(ref)
	if slot == nil {
		return nil
	}
	slot.faces++
	return slot.data
}

func (t *fontTable) faceClosed(ref FontRef) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if int(ref.id) >= len(t.slots) || t.slots[ref.id].gen != ref.gen {
		return
	}
	t.slots[ref.id].faces--
	t.freeIfIdle(ref.id)
}

// registered reports whether ref still names a registered font.
func (t *fontTable) registered(ref FontRef) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.slot(ref) != nil
}

func (t *fontTable) openFaces() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	n := 0
	for i := range t.slots {
		n += t.slots[i].faces
	}
	return n
}

// clear forgets every font; the workers have closed their faces by now.
func (t *fontTable) clear() {
	t.mu.Lock()
	defer t.mu.Unlock()
	clear(t.slots)
	t.slots, t.free, t.bytes = nil, nil, 0
	clear(t.byKey)
}
