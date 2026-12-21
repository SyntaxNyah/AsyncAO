package text

import (
	"unsafe"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// Caps on the glyph atlas of one renderer: pages of atlasPageSize square pixels, at most atlasMaxPages of them
// (atlasMaxPages * atlasPageSize^2 * bytesPerPixel bytes of texture, and the same again in the pages' CPU copies).
const (
	atlasPageSize   = 512
	atlasMaxPages   = 8
	atlasMaxEntries = 16384
	atlasGlyphPad   = 1
	bytesPerPixel   = 4
	// quadVertices and quadIndices are what one glyph adds to a geometry call.
	quadVertices = 4
	// the vertex order appendQuad writes.
	quadTopLeft     = 0
	quadTopRight    = 1
	quadBottomLeft  = 2
	quadBottomRight = 3
	quadIndices     = 6
)

type atlasEntry struct {
	page           *atlasPage // nil for a glyph with no image, such as a space
	colour         bool
	u0, v0, u1, v1 float32
	w, h           int32
}

type atlasPage struct {
	index            int
	tex              *sdl.Texture
	pixels           []byte
	dirty            sdl.Rect // W == 0 when nothing waits for upload
	penX, penY, rowH int32
	used             uint64
}

// atlas packs the glyphs of one renderer into a few textures. Only the thread that draws touches it.
type atlas struct {
	sys        *System
	ren        *sdl.Renderer
	pages      []*atlasPage
	entries    map[glyphKey]*atlasEntry
	generation uint64
	tick       uint64
	wanted     map[glyphKey]struct{}
	missing    []glyphKey
	vertices   []sdl.Vertex
	indices    []int32
}

// atlasFor returns the atlas of ren, made on first use.
func (s *System) atlasFor(ren *sdl.Renderer) *atlas {
	s.atlasMu.Lock()
	defer s.atlasMu.Unlock()
	a := s.atlases[ren]
	if a == nil {
		a = &atlas{sys: s, ren: ren, entries: map[glyphKey]*atlasEntry{}, wanted: map[glyphKey]struct{}{}}
		s.atlases[ren] = a
	}
	return a
}

// ReleaseRenderer destroys the atlas textures of ren. Call it before destroying the renderer.
func (s *System) ReleaseRenderer(ren *sdl.Renderer) {
	if s == nil {
		return
	}
	s.atlasMu.Lock()
	a := s.atlases[ren]
	delete(s.atlases, ren)
	s.atlasMu.Unlock()
	if a == nil {
		return
	}
	for _, p := range a.pages {
		_ = p.tex.Destroy()
	}
}

// ensure puts every glyph of run in the atlas and points the run at them; false when it cannot draw.
func (a *atlas) ensure(run *Run) bool {
	if run.atlas == a && run.generation == a.generation && run.entries != nil {
		a.touch(run)
		return true
	}
	a.tick++
	a.fill(run)
	a.flush()
	run.atlas, run.generation = a, a.generation
	run.entries = slicesGrow(run.entries, len(run.glyphs))
	run.pages = 0
	for i := range run.glyphs {
		e := a.entries[run.glyphs[i].key]
		if e == nil {
			run.entries = nil
			return false
		}
		run.entries[i] = e
		if e.page != nil {
			run.pages |= 1 << e.page.index
		}
	}
	a.touch(run)
	return true
}

func slicesGrow(entries []*atlasEntry, n int) []*atlasEntry {
	if cap(entries) < n {
		return make([]*atlasEntry, n)
	}
	return entries[:n]
}

func (a *atlas) touch(run *Run) {
	a.tick++
	for _, p := range a.pages {
		if run.pages&(1<<p.index) != 0 {
			p.used = a.tick
		}
	}
}

// fill rasterises the glyphs of run the atlas lacks and places them.
func (a *atlas) fill(run *Run) {
	if len(a.entries)+len(run.glyphs) > atlasMaxEntries {
		a.reset()
	}
	a.missing = a.missing[:0]
	clear(a.wanted)
	for i := range run.glyphs {
		key := run.glyphs[i].key
		if e := a.entries[key]; e != nil {
			if e.page != nil {
				e.page.used = a.tick // not a victim while this run needs it
			}
			continue
		}
		if _, dup := a.wanted[key]; dup {
			continue
		}
		a.wanted[key] = struct{}{}
		a.missing = append(a.missing, key)
	}
	if len(a.missing) == 0 {
		return
	}
	req := requests.Get().(*request)
	req.kind, req.keys = kindRaster, append([]glyphKey(nil), a.missing...)
	for _, r := range a.sys.ask(req).images {
		a.place(r)
	}
}

// reset empties every page.
func (a *atlas) reset() {
	for _, p := range a.pages {
		a.clearPage(p)
	}
	clear(a.entries)
	a.generation++
}

func (a *atlas) clearPage(p *atlasPage) {
	clear(p.pixels)
	p.penX, p.penY, p.rowH = 0, 0, 0
	p.dirty = sdl.Rect{W: atlasPageSize, H: atlasPageSize}
}

func (a *atlas) place(r rasterised) {
	img := r.image
	e := &atlasEntry{w: img.w, h: img.h}
	a.entries[r.key] = e
	if img.w <= 0 || img.h <= 0 || img.w > atlasPageSize || img.h > atlasPageSize || len(img.pixels) < int(img.w*img.h)*bytesPerPixel {
		return
	}
	page, x, y := a.spot(img.w, img.h)
	if page == nil {
		delete(a.entries, r.key)
		return
	}
	rowBytes := int(img.w) * bytesPerPixel
	for row := range int(img.h) {
		dst := ((int(y)+row)*atlasPageSize + int(x)) * bytesPerPixel
		copyBGRA(page.pixels[dst:dst+rowBytes], img.pixels[row*rowBytes:])
	}
	page.dirty = page.dirty.Union(&sdl.Rect{X: x, Y: y, W: img.w, H: img.h})
	page.used = a.tick
	const size = float32(atlasPageSize)
	e.page, e.colour = page, img.colour
	e.u0, e.v0 = float32(x)/size, float32(y)/size
	e.u1, e.v1 = float32(x+img.w)/size, float32(y+img.h)/size
}

// spot finds room for a w by h glyph: in the newest page, then a new page, then the page used longest ago.
func (a *atlas) spot(w, h int32) (*atlasPage, int32, int32) {
	if n := len(a.pages); n > 0 {
		if x, y, ok := a.pages[n-1].fit(w, h); ok {
			return a.pages[n-1], x, y
		}
	}
	if len(a.pages) < atlasMaxPages {
		page := a.newPage()
		if page == nil {
			return nil, 0, 0
		}
		x, y, _ := page.fit(w, h)
		return page, x, y
	}
	var victim *atlasPage
	for _, p := range a.pages {
		if p.used != a.tick && (victim == nil || p.used < victim.used) {
			victim = p
		}
	}
	if victim == nil {
		return nil, 0, 0
	}
	for key, e := range a.entries {
		if e.page == victim {
			delete(a.entries, key)
		}
	}
	a.clearPage(victim)
	a.generation++
	// A page that was last in use is not the newest any more: move it to the end so the next glyphs fill it.
	for i, p := range a.pages {
		if p == victim {
			copy(a.pages[i:], a.pages[i+1:])
			a.pages[len(a.pages)-1] = victim
			break
		}
	}
	for i, p := range a.pages {
		p.index = i
	}
	x, y, _ := victim.fit(w, h)
	return victim, x, y
}

func (a *atlas) newPage() *atlasPage {
	tex, err := a.ren.CreateTexture(sdl.PIXELFORMAT_ARGB8888, sdl.TEXTUREACCESS_STATIC, atlasPageSize, atlasPageSize)
	if err != nil {
		return nil
	}
	_ = tex.SetBlendMode(sdl.BLENDMODE_BLEND)
	_ = tex.SetScaleMode(sdl.ScaleModeNearest)
	p := &atlasPage{index: len(a.pages), tex: tex, pixels: make([]byte, atlasPageSize*atlasPageSize*bytesPerPixel)}
	a.pages = append(a.pages, p)
	return p
}

// fit reserves a w by h box on the page's current row or the next one.
func (p *atlasPage) fit(w, h int32) (x, y int32, ok bool) {
	if p.penX+w+atlasGlyphPad > atlasPageSize {
		p.penX, p.penY, p.rowH = 0, p.penY+p.rowH+atlasGlyphPad, 0
	}
	if p.penY+h > atlasPageSize {
		return 0, 0, false
	}
	x, y = p.penX, p.penY
	p.penX += w + atlasGlyphPad
	p.rowH = max(p.rowH, h)
	return x, y, true
}

// flush uploads what each page gained since the last flush: one update per page.
func (a *atlas) flush() {
	for _, p := range a.pages {
		if p.dirty.W <= 0 || p.dirty.H <= 0 {
			continue
		}
		offset := (int(p.dirty.Y)*atlasPageSize + int(p.dirty.X)) * bytesPerPixel
		_ = p.tex.Update(&p.dirty, unsafe.Pointer(&p.pixels[offset]), atlasPageSize*bytesPerPixel)
		p.dirty = sdl.Rect{}
	}
}

// copyBGRA copies RGBA pixels into the page's ARGB8888 order (bytes B, G, R, A on little-endian machines), the format
// SDL's software renderer blits fastest.
func copyBGRA(dst, src []byte) {
	for i := 0; i+bytesPerPixel <= len(dst); i += bytesPerPixel {
		dst[i], dst[i+1], dst[i+2], dst[i+3] = src[i+2], src[i+1], src[i], src[i+3]
	}
}
