package text

import "fmt"

// threadChecked wraps a binding so each face remembers the thread that opened it and panics when another thread
// calls it. Tests build a System over it; production never pays the extra thread query.
type threadChecked struct{ binding }

var _ binding = threadChecked{}

func (c threadChecked) open(spec faceSpec) (face, error) {
	f, err := c.binding.open(spec)
	if err != nil {
		return nil, err
	}
	return &checkedFace{face: f, bind: c.binding, owner: c.binding.thread()}, nil
}

type checkedFace struct {
	face
	bind  binding
	owner uint64
}

func (f *checkedFace) check(call string) {
	if now := f.bind.thread(); now != f.owner {
		panic(fmt.Sprintf("text: %s on thread %d; the face was opened on thread %d", call, now, f.owner))
	}
}

func (f *checkedFace) height() int {
	f.check("height")
	return f.face.height()
}

func (f *checkedFace) ascent() int {
	f.check("ascent")
	return f.face.ascent()
}

func (f *checkedFace) lineSkip() int {
	f.check("lineSkip")
	return f.face.lineSkip()
}

func (f *checkedFace) size(text string) (w, h int, err error) {
	f.check("size")
	return f.face.size(text)
}

func (f *checkedFace) shape(text string, out []glyphOp) ([]glyphOp, error) {
	f.check("shape")
	return f.face.shape(text, out)
}

func (f *checkedFace) prefixWidths(text string, ends, out []int32) error {
	f.check("prefixWidths")
	return f.face.prefixWidths(text, ends, out)
}

func (f *checkedFace) glyphImage(index uint32) (glyphImage, error) {
	f.check("glyphImage")
	return f.face.glyphImage(index)
}

func (f *checkedFace) close() {
	f.check("close")
	f.face.close()
}
