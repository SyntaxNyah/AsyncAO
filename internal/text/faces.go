package text

// facesPerThread bounds the faces one thread keeps open; the least recently used one closes first.
const facesPerThread = 64

type faceKey struct {
	font FontRef
	size int
}

type openFace struct {
	face face
	used uint64
}

// faceSet is the faces one thread opened. Only that thread may touch it.
type faceSet struct {
	sys   *System
	faces map[faceKey]*openFace
	clock uint64
}

func newFaceSet(s *System) *faceSet {
	return &faceSet{sys: s, faces: make(map[faceKey]*openFace, facesPerThread)}
}

// get returns the face for style, opening it on the calling thread; nil when the font is stale or will not open.
func (fs *faceSet) get(style Style) face {
	key := faceKey{font: style.Font, size: style.Size}
	fs.clock++
	if of, ok := fs.faces[key]; ok {
		of.used = fs.clock
		return of.face
	}
	if style.Size <= 0 {
		return nil
	}
	data := fs.sys.fonts.acquire(style.Font)
	if data == nil {
		return nil
	}
	if len(fs.faces) >= facesPerThread {
		fs.evictOldest()
	}
	f, err := fs.sys.bind.open(data, style.Size)
	if err != nil {
		fs.sys.fonts.faceClosed(style.Font)
		return nil
	}
	fs.faces[key] = &openFace{face: f, used: fs.clock}
	return f
}

func (fs *faceSet) evictOldest() {
	var oldest faceKey
	var found bool
	for key, of := range fs.faces {
		if !found || of.used < fs.faces[oldest].used {
			oldest, found = key, true
		}
	}
	if found {
		fs.closeFace(oldest)
	}
}

// dropStale closes the faces whose font was released.
func (fs *faceSet) dropStale() {
	for key := range fs.faces {
		if !fs.sys.fonts.registered(key.font) {
			fs.closeFace(key)
		}
	}
}

func (fs *faceSet) closeAll() {
	for key := range fs.faces {
		fs.closeFace(key)
	}
}

func (fs *faceSet) closeFace(key faceKey) {
	fs.faces[key].face.close()
	delete(fs.faces, key)
	fs.sys.fonts.faceClosed(key.font)
}
