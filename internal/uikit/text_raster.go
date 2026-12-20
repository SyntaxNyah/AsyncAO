package uikit

import (
	"errors"
	"runtime"
	"unsafe"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
)

const (
	maxTextRasterDimension  = 4096
	maxTextRasterBytes      = 16 << 20
	textRasterBytesPerPixel = 4
	maxTextRasterFaces      = 8
)

type textRasterFont struct {
	data  []byte
	size  int
	style int
}

type textRasterRun struct {
	font textRasterFont
	text string
}

type textRasterFaceKey struct {
	data   *byte
	length int
	size   int
	style  int
}

type textRasterFace struct {
	font *ttf.Font
	data []byte
}

// TextRasterizer owns open faces for one OS-locked worker thread.
type TextRasterizer struct {
	faces  map[textRasterFaceKey]textRasterFace
	order  []textRasterFaceKey
	closed bool
}

// NewTextRasterizer returns an empty worker-thread face cache.
func NewTextRasterizer() *TextRasterizer {
	return &TextRasterizer{faces: make(map[textRasterFaceKey]textRasterFace, maxTextRasterFaces), order: make([]textRasterFaceKey, 0, maxTextRasterFaces)}
}

// Close closes every cached face on the owning worker thread.
func (r *TextRasterizer) Close() {
	if r == nil || r.closed {
		return
	}
	for _, entry := range r.faces {
		entry.font.Close()
	}
	clear(r.faces)
	r.order = nil
	r.closed = true
}

// TextRequest is one immutable markup label raster job for the theme worker.
type TextRequest struct {
	key        textKey
	primary    textRasterFont
	runs       []textRasterRun
	color      sdl.Color
	bold       bool
	devPct     int32
	generation uint64
	pool       *rasterPixelPool
}

// TextResult is one finished label pixel buffer awaiting a render-thread upload.
type TextResult struct {
	key               textKey
	pixels            []byte
	w, h, pitch       int32
	inkTop, inkBottom int32
	devPct            int32
	generation        uint64
	pool              *rasterPixelPool
	ok                bool
}

// Release returns the pixel buffer to its bounded pool.
func (r *TextResult) Release() {
	if r == nil {
		return
	}
	r.pool.put(r.pixels)
	r.pixels = nil
}

func (tx *Text) newTextRequest(key textKey, bold bool) (TextRequest, bool) {
	request := TextRequest{key: key, color: key.color, bold: bold, devPct: tx.scale.textDevPct, generation: tx.rasterGeneration, pool: tx.rasterPool}
	dev := tx.fonts.deviceTextFont(key.font)
	primary, ok := tx.rasterFont(dev)
	if !ok {
		return TextRequest{}, false
	}
	request.primary = primary
	runs := tx.labelRuns(key.font, key.text, true)
	if runs == nil {
		return request, true
	}
	request.runs = make([]textRasterRun, len(runs))
	for index, run := range runs {
		font, ok := tx.rasterFont(run.face)
		if !ok {
			return TextRequest{}, false
		}
		request.runs[index] = textRasterRun{font: font, text: run.text}
	}
	return request, true
}

func (tx *Text) rasterFont(face *ttf.Font) (textRasterFont, bool) {
	data, ok := tx.fonts.rasterDataFor(face)
	if !ok {
		return textRasterFont{}, false
	}
	style, ok := tx.rasterStyles[face]
	if !ok {
		style = face.GetStyle()
		if len(tx.rasterStyles) < maxFontRasterData {
			if tx.rasterStyles == nil {
				tx.rasterStyles = make(map[*ttf.Font]int)
			}
			tx.rasterStyles[face] = style
		}
	}
	return textRasterFont{data: data.data, size: data.size, style: style}, true
}

func (tx *Text) setWorker(worker RasterWorker) {
	if tx.worker == worker {
		return
	}
	tx.rasterGeneration++
	clear(tx.pending)
	clear(tx.rasterStyles)
	if tx.hasDeferred {
		tx.deferred.Release()
		tx.deferred = TextResult{}
		tx.hasDeferred = false
	}
	tx.worker = worker
	if worker != nil && tx.pending == nil {
		tx.pending = make(map[textKey]bool, maxPendingTextRasters)
	}
}

func (tx *Text) beginRasterFrame() {
	tx.uploads = 0
	tx.uploadBytes = 0
	tx.requests = 0
}

func (tx *Text) takeTextResults() {
	if tx.worker == nil {
		return
	}
	for tx.uploads < maxTextUploadsPerFrame {
		var result TextResult
		var ok bool
		if tx.hasDeferred {
			result = tx.deferred
			tx.deferred = TextResult{}
			tx.hasDeferred = false
		} else {
			result, ok = tx.worker.TakeText()
			if !ok {
				return
			}
			tx.results++
		}
		if result.generation != tx.rasterGeneration {
			result.Release()
			continue
		}
		if !result.ok || len(result.pixels) == 0 || !tx.pending[result.key] {
			delete(tx.pending, result.key)
			result.Release()
			continue
		}
		size := len(result.pixels)
		if tx.uploads > 0 && tx.uploadBytes+size > maxTextUploadBytes {
			tx.deferred = result
			tx.hasDeferred = true
			return
		}
		surf, err := sdl.CreateRGBSurfaceWithFormatFrom(unsafe.Pointer(&result.pixels[0]), result.w, result.h, 0, result.pitch, uint32(sdl.PIXELFORMAT_ARGB8888))
		uploaded := false
		if err == nil {
			_, uploaded = tx.cacheTextSurface(result.key, surf, result.devPct, result.inkTop, result.inkBottom)
			surf.Free()
		}
		delete(tx.pending, result.key)
		result.Release()
		if uploaded {
			tx.uploads++
			tx.uploadBytes += size
		}
		if tx.uploadBytes >= maxTextUploadBytes {
			return
		}
	}
}

func (r *TextRasterizer) face(source textRasterFont) (*ttf.Font, error) {
	if r.closed {
		return nil, errors.New("uikit: text rasterizer is closed")
	}
	if len(source.data) == 0 {
		return nil, errors.New("uikit: empty raster font")
	}
	key := textRasterFaceKey{data: unsafe.SliceData(source.data), length: len(source.data), size: source.size, style: source.style}
	if entry, ok := r.faces[key]; ok {
		r.touch(key)
		return entry.font, nil
	}
	if len(r.faces) >= maxTextRasterFaces {
		oldest := r.order[0]
		entry := r.faces[oldest]
		entry.font.Close()
		runtime.KeepAlive(entry.data)
		delete(r.faces, oldest)
		copy(r.order, r.order[1:])
		r.order[len(r.order)-1] = textRasterFaceKey{}
		r.order = r.order[:len(r.order)-1]
	}
	face, err := memFont(source.data, source.size)
	if err != nil {
		return nil, err
	}
	face.SetStyle(source.style)
	r.faces[key] = textRasterFace{font: face, data: source.data}
	r.order = append(r.order, key)
	return face, nil
}

func (r *TextRasterizer) touch(key textRasterFaceKey) {
	for index, candidate := range r.order {
		if candidate != key {
			continue
		}
		copy(r.order[index:], r.order[index+1:])
		r.order[len(r.order)-1] = key
		return
	}
}

// RasterText renders one markup label with faces opened on the caller's locked worker thread.
func (r *TextRasterizer) RasterText(request TextRequest) TextResult {
	result := TextResult{key: request.key, devPct: request.devPct, generation: request.generation, pool: request.pool}
	primary, err := r.face(request.primary)
	if err != nil {
		return result
	}
	var surf *sdl.Surface
	if len(request.runs) == 0 {
		surf, err = renderStyled(primary, request.key.text, request.color, request.bold)
	} else {
		runs := make([]textRun, len(request.runs))
		for index, source := range request.runs {
			face, openErr := r.face(source.font)
			if openErr != nil {
				return result
			}
			runs[index] = textRun{face: face, text: source.text}
		}
		surf, _, err = renderLabelRuns(primary, runs, request.color, request.bold)
	}
	if err != nil {
		return result
	}
	defer surf.Free()
	return textResultFromSurface(request, result, surf)
}

func textResultFromSurface(request TextRequest, result TextResult, surf *sdl.Surface) TextResult {
	up := surf
	if surf.Format.Format != uint32(sdl.PIXELFORMAT_ARGB8888) {
		converted, err := surf.ConvertFormat(uint32(sdl.PIXELFORMAT_ARGB8888), 0)
		if err != nil {
			return result
		}
		defer converted.Free()
		up = converted
	}
	rowBytes := int(up.W) * textRasterBytesPerPixel
	size := rowBytes * int(up.H)
	if up.W <= 0 || up.H <= 0 || up.W > maxTextRasterDimension || up.H > maxTextRasterDimension || size > maxTextRasterBytes || up.Pitch < int32(rowBytes) {
		return result
	}
	source := up.Pixels()
	if len(source) < int(up.Pitch)*int(up.H) {
		return result
	}
	result.pixels = request.pool.get(size)
	for y := 0; y < int(up.H); y++ {
		copy(result.pixels[y*rowBytes:(y+1)*rowBytes], source[y*int(up.Pitch):y*int(up.Pitch)+rowBytes])
	}
	result.w, result.h, result.pitch = up.W, up.H, int32(rowBytes)
	result.inkTop, result.inkBottom, _ = inkRowsPixels(result.pixels, result.w, result.h, result.pitch)
	result.ok = true
	return result
}
