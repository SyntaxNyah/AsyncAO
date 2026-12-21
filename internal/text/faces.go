package text

// facesPerThread bounds the faces one thread keeps open; the least recently used one closes first.
const facesPerThread = 64

type openFace struct {
	face face
	used uint64
}

// faceSet is the faces one thread opened. Only that thread may touch it.
type faceSet struct {
	sys   *System
	faces map[Style]*openFace
	clock uint64
}

func newFaceSet(s *System) *faceSet {
	return &faceSet{sys: s, faces: make(map[Style]*openFace, facesPerThread)}
}

// get returns the face for style, opening it on the calling thread; nil when a font is stale or will not open.
func (fs *faceSet) get(style Style) face {
	fs.clock++
	if of, ok := fs.faces[style]; ok {
		if fs.stale(style) {
			fs.closeFace(style)
			return nil
		}
		of.used = fs.clock
		return of.face
	}
	if style.Size <= 0 {
		return nil
	}
	spec := faceSpec{size: style.Size, bold: style.Bold, italic: style.Italic}
	if spec.data = fs.sys.fonts.acquire(style.Font); spec.data == nil {
		return nil
	}
	if style.Fallback != (FontRef{}) {
		if spec.fallback = fs.sys.fonts.acquire(style.Fallback); spec.fallback == nil {
			fs.sys.fonts.faceClosed(style.Font)
			return nil
		}
	}
	if len(fs.faces) >= facesPerThread {
		fs.evictOldest()
	}
	f, err := fs.sys.bind.open(spec)
	if err != nil {
		fs.release(style)
		return nil
	}
	fs.faces[style] = &openFace{face: f, used: fs.clock}
	return f
}

// release gives back the byte holds a face of style took.
func (fs *faceSet) release(style Style) {
	fs.sys.fonts.faceClosed(style.Font)
	if style.Fallback != (FontRef{}) {
		fs.sys.fonts.faceClosed(style.Fallback)
	}
}

func (fs *faceSet) evictOldest() {
	var oldest Style
	var found bool
	for style, of := range fs.faces {
		if !found || of.used < fs.faces[oldest].used {
			oldest, found = style, true
		}
	}
	if found {
		fs.closeFace(oldest)
	}
}

// dropStale closes the faces whose font was released.
func (fs *faceSet) dropStale() {
	for style := range fs.faces {
		if fs.stale(style) {
			fs.closeFace(style)
		}
	}
}

func (fs *faceSet) stale(style Style) bool {
	return !fs.sys.fonts.registered(style.Font) || (style.Fallback != (FontRef{}) && !fs.sys.fonts.registered(style.Fallback))
}

func (fs *faceSet) closeAll() {
	for style := range fs.faces {
		fs.closeFace(style)
	}
}

func (fs *faceSet) closeFace(style Style) {
	fs.faces[style].face.close()
	delete(fs.faces, style)
	fs.release(style)
}
