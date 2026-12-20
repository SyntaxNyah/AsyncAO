package uikit

import (
	"math"
	"time"
	"unsafe"

	"github.com/SyntaxNyah/AsyncAO/internal/metrics"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	maxGradientTextures       = 64
	maxShadowTextures         = 128
	maxGradientCacheBytes     = 16 << 20
	maxShadowCacheBytes       = 64 << 20
	maxEffectTextureDimension = 4096
	effectBytesPerPixel       = 4
	effectBlurSigmaDivisor    = 2
	effectBlurKernelSigmas    = 3
	effectAntialiasPadding    = 1
	effectPixelCentre         = 0.5
	effectKernelSides         = 2
	gradientMinStops          = 2
	gradientGeometryMinPixels = 64
	shadowSliceCentreWidth    = 1
	shadowSliceVertexCount    = nineSliceParts * nineSliceParts * geometryQuadVertices
	shadowSliceIndexCount     = nineSliceParts * nineSliceParts * geometryQuadIndices
	maxPendingEffects         = 1024
	maxEffectUploadsPerFrame  = 2
	maxEffectUploadBytes      = 256 << 10
)

type effectKey struct {
	kind                 DrawKind
	gradient             string
	w, h                 int32
	radius, blur, spread int32
	offsetX, offsetY     int32
	tileW, tileH         int32
	originX, originY     int32
	extent               int32
	repeat               style.BackgroundRepeat
	scale                float32
	inset                bool
}

// EffectRequest is one immutable shadow or gradient raster job for the theme worker.
type EffectRequest struct {
	key      effectKey
	gradient *style.Gradient
	pool     *rasterPixelPool
}

// EffectResult is one finished effect pixel buffer awaiting a render-thread upload.
type EffectResult struct {
	key    effectKey
	pixels []byte
	pool   *rasterPixelPool
	ok     bool
}

// Release returns the pixel buffer to its bounded pool.
func (r *EffectResult) Release() {
	if r == nil {
		return
	}
	r.pool.put(r.pixels)
	r.pixels = nil
}

// RasterEffect runs one effect job on the theme worker.
func RasterEffect(request EffectRequest) EffectResult {
	result := EffectResult{key: request.key, pool: request.pool}
	size := int(request.key.w*request.key.h) * effectBytesPerPixel
	if !validEffectSize(request.key.w, request.key.h) || size <= 0 {
		return result
	}
	result.pixels = request.pool.get(size)
	switch request.key.kind {
	case DrawShadow:
		result.pixels = rasterShadowInto(request.key, result.pixels)
	case DrawGradient:
		result.pixels = rasterGradientInto(request.gradient, request.key, result.pixels)
	default:
		result.Release()
		return result
	}
	result.ok = len(result.pixels) == size
	return result
}

type effectEntry struct {
	key    effectKey
	tex    *sdl.Texture
	w, h   int32
	bytes  int
	used   uint64
	cached bool
}

type effectTextureCache struct {
	entries []effectEntry
	bytes   int
	cap     int
	budget  int
}

// EffectStats counts cache misses and CPU raster work in one paint pass.
type EffectStats struct {
	Misses      uint64
	Rasters     uint64
	RasterBytes uint64
}

type effectCache struct {
	ren         *sdl.Renderer
	gradients   effectTextureCache
	shadows     effectTextureCache
	clock       uint64
	counters    EffectStats
	worker      RasterWorker
	pending     map[effectKey]bool
	results     uint64
	pool        rasterPixelPool
	deferred    EffectResult
	hasDeferred bool
	uploads     int
	uploadBytes int
	steps       *metrics.FrameSteps
}

func (s EffectStats) delta(before EffectStats) EffectStats {
	return EffectStats{Misses: s.Misses - before.Misses, Rasters: s.Rasters - before.Rasters, RasterBytes: s.RasterBytes - before.RasterBytes}
}

func newEffectCache(ren *sdl.Renderer) *effectCache {
	return &effectCache{
		ren:       ren,
		gradients: effectTextureCache{cap: maxGradientTextures, budget: maxGradientCacheBytes},
		shadows:   effectTextureCache{cap: maxShadowTextures, budget: maxShadowCacheBytes},
		pending:   make(map[effectKey]bool, maxPendingEffects),
	}
}

func (c *effectCache) get(cache *effectTextureCache, key effectKey) *effectEntry {
	c.clock++
	for index := range cache.entries {
		entry := &cache.entries[index]
		if entry.key == key {
			entry.used = c.clock
			return entry
		}
	}
	return nil
}

func (c *effectCache) setWorker(worker RasterWorker) {
	if c.worker == worker {
		return
	}
	clear(c.pending)
	if c.hasDeferred {
		c.deferred.Release()
		c.deferred = EffectResult{}
		c.hasDeferred = false
	}
	c.worker = worker
}

func (c *effectCache) beginFrame() {
	c.uploads = 0
	c.uploadBytes = 0
}

func (c *effectCache) effect(cache *effectTextureCache, key effectKey, gradient *style.Gradient) *effectEntry {
	if entry := c.get(cache, key); entry != nil {
		return entry
	}
	c.counters.Misses++
	c.pollUploads()
	if entry := c.get(cache, key); entry != nil {
		return entry
	}
	if c.worker == nil {
		return c.effectSync(cache, key, gradient)
	}
	c.queue(key, gradient)
	c.pollUploads()
	return c.get(cache, key)
}

// effectSync renders one missing effect on the render thread. A queued copy becomes harmless: its result is dropped
// because pending no longer contains the key.
func (c *effectCache) effectSync(cache *effectTextureCache, key effectKey, gradient *style.Gradient) *effectEntry {
	if entry := c.get(cache, key); entry != nil {
		return entry
	}
	delete(c.pending, key)
	request := EffectRequest{key: key, pool: &c.pool}
	if gradient != nil {
		clone := *gradient
		clone.Stops = append([]style.GradientStop(nil), gradient.Stops...)
		request.gradient = &clone
	}
	result := RasterEffect(request)
	defer result.Release()
	if !result.ok || len(result.pixels) == 0 {
		return nil
	}
	entry := c.upload(cache, key, result.pixels, key.w, key.h)
	if entry != nil {
		c.counters.Rasters++
		c.counters.RasterBytes += uint64(len(result.pixels))
	}
	return entry
}

func (c *effectCache) prepare(cache *effectTextureCache, key effectKey, gradient *style.Gradient) {
	if c.get(cache, key) == nil {
		c.queue(key, gradient)
	}
}

func (c *effectCache) queue(key effectKey, gradient *style.Gradient) {
	if c.worker == nil || c.pending[key] || len(c.pending) >= maxPendingEffects {
		return
	}
	request := EffectRequest{key: key, pool: &c.pool}
	if gradient != nil {
		clone := *gradient
		clone.Stops = append([]style.GradientStop(nil), gradient.Stops...)
		request.gradient = &clone
	}
	if c.worker.QueueEffect(request) {
		c.pending[key] = true
	}
}

func (c *effectCache) pollUploads() {
	started := time.Now()
	c.takeEffectUploads()
	if c.steps != nil {
		c.steps.EffectUpload += time.Since(started)
	}
}

func (c *effectCache) takeEffectUploads() {
	if c.worker == nil {
		return
	}
	for c.uploads < maxEffectUploadsPerFrame {
		var result EffectResult
		var ok bool
		if c.hasDeferred {
			result = c.deferred
			c.deferred = EffectResult{}
			c.hasDeferred = false
		} else {
			result, ok = c.worker.TakeEffect()
			if !ok {
				return
			}
			c.results++
		}
		if !result.ok || len(result.pixels) == 0 || !c.pending[result.key] {
			delete(c.pending, result.key)
			result.Release()
			continue
		}
		size := len(result.pixels)
		if c.uploads > 0 && c.uploadBytes+size > maxEffectUploadBytes {
			c.deferred = result
			c.hasDeferred = true
			return
		}
		cache := &c.gradients
		if result.key.kind == DrawShadow {
			cache = &c.shadows
		}
		if c.get(cache, result.key) == nil {
			c.upload(cache, result.key, result.pixels, result.key.w, result.key.h)
			c.counters.Rasters++
			c.counters.RasterBytes += uint64(size)
			c.uploads++
			c.uploadBytes += size
		}
		delete(c.pending, result.key)
		result.Release()
		if c.uploadBytes >= maxEffectUploadBytes {
			return
		}
	}
}

func (c *effectCache) put(cache *effectTextureCache, key effectKey, tex *sdl.Texture, w, h int32) *effectEntry {
	bytes := int(w*h) * effectBytesPerPixel
	for len(cache.entries) > 0 && (len(cache.entries) >= cache.cap || cache.bytes+bytes > cache.budget) {
		oldest := 0
		for index := 1; index < len(cache.entries); index++ {
			if cache.entries[index].used < cache.entries[oldest].used {
				oldest = index
			}
		}
		_ = cache.entries[oldest].tex.Destroy()
		cache.bytes -= cache.entries[oldest].bytes
		cache.entries = append(cache.entries[:oldest], cache.entries[oldest+1:]...)
	}
	c.clock++
	cache.entries = append(cache.entries, effectEntry{key: key, tex: tex, w: w, h: h, bytes: bytes, used: c.clock, cached: true})
	cache.bytes += bytes
	return &cache.entries[len(cache.entries)-1]
}

func (c *effectCache) Purge() {
	clear(c.pending)
	if c.hasDeferred {
		c.deferred.Release()
		c.deferred = EffectResult{}
		c.hasDeferred = false
	}
	c.uploads = 0
	c.uploadBytes = 0
	for _, cache := range []*effectTextureCache{&c.gradients, &c.shadows} {
		for index := range cache.entries {
			_ = cache.entries[index].tex.Destroy()
		}
		cache.entries = nil
		cache.bytes = 0
	}
}

func (p *Painter) effectScale() float32 {
	scale := p.scale * p.transformScale()
	if scale <= 0 {
		return 1
	}
	return scale
}

func effectDevice(value, scale float32) int32 {
	return int32(math.Round(float64(value * scale)))
}

func effectExtent(blur int32) int32 {
	return int32(math.Ceil(float64(blur)*effectBlurKernelSigmas/effectBlurSigmaDivisor)) + effectAntialiasPadding
}

func validEffectSize(w, h int32) bool {
	return w > 0 && h > 0 && w <= maxEffectTextureDimension && h <= maxEffectTextureDimension
}

func (c *effectCache) upload(cache *effectTextureCache, key effectKey, pixels []byte, w, h int32) *effectEntry {
	if !validEffectSize(w, h) || len(pixels) != int(w*h)*effectBytesPerPixel {
		return nil
	}
	tex, err := c.ren.CreateTexture(uint32(sdl.PIXELFORMAT_ABGR8888), sdl.TEXTUREACCESS_STATIC, w, h)
	if err != nil {
		return nil
	}
	if err = tex.Update(nil, unsafe.Pointer(&pixels[0]), int(w)*effectBytesPerPixel); err != nil {
		_ = tex.Destroy()
		return nil
	}
	_ = tex.SetBlendMode(sdl.BLENDMODE_BLEND)
	bytes := int(w*h) * effectBytesPerPixel
	if bytes > cache.budget {
		return &effectEntry{key: key, tex: tex, w: w, h: h, bytes: bytes}
	}
	return c.put(cache, key, tex, w, h)
}

func (p *Painter) drawEffect(entry *effectEntry, dst layout.Rect, color *style.Color) {
	if entry == nil || entry.tex == nil {
		return
	}
	if color != nil {
		_ = entry.tex.SetColorMod(color.R, color.G, color.B)
		_ = entry.tex.SetAlphaMod(color.A)
	}
	p.copy(entry.tex, sdl.Rect{W: entry.w, H: entry.h}, dst)
	if color != nil {
		_ = entry.tex.SetColorMod(alphaOpaque, alphaOpaque, alphaOpaque)
		_ = entry.tex.SetAlphaMod(alphaOpaque)
	}
	if !entry.cached {
		_ = entry.tex.Destroy()
	}
}

func makeShadowEffectKey(op DrawOp, scale float32) effectKey {
	key := effectKey{kind: DrawShadow, inset: op.Inset, scale: scale}
	key.radius = effectDevice(op.Radius, scale)
	key.blur = effectDevice(op.Blur, scale)
	key.spread = effectDevice(op.Spread, scale)
	key.offsetX = effectDevice(op.ShadowOffset.X, scale)
	key.offsetY = effectDevice(op.ShadowOffset.Y, scale)
	key.extent = effectExtent(key.blur)
	return key
}

func newShadowIndices() [shadowSliceIndexCount]int32 {
	var indices [shadowSliceIndexCount]int32
	for cell := 0; cell < nineSliceParts*nineSliceParts; cell++ {
		vertexBase := int32(cell * geometryQuadVertices)
		indexBase := cell * geometryQuadIndices
		for index, offset := range [geometryQuadIndices]int32{0, quadTopRight, quadBottomRight, 0, quadBottomRight, quadBottomLeft} {
			indices[indexBase+index] = vertexBase + offset
		}
	}
	return indices
}

type shadowSliceCorners struct {
	x, y         int32
	fullW, fullH int32
}

// shadowSliceKey returns a fixed-size rounded-rectangle tile and its device destination.
// Corners include the complete blur reach; the one-pixel centre is stretched along straight edges.
func (p *Painter) shadowSliceKey(op DrawOp, scale float32) (effectKey, sdl.Rect, shadowSliceCorners, bool) {
	shapeW := effectDevice(op.Rect.W, scale)
	shapeH := effectDevice(op.Rect.H, scale)
	key := makeShadowEffectKey(op, scale)
	if shapeW <= 0 || shapeH <= 0 || key.blur < 0 || key.extent <= 0 || p.transform.affine() || p.transform.matrix.A != p.transform.matrix.D || p.flip() != sdl.FLIP_NONE {
		return effectKey{}, sdl.Rect{}, shadowSliceCorners{}, false
	}
	radius := int64(key.radius)
	if radius < 0 {
		return effectKey{}, sdl.Rect{}, shadowSliceCorners{}, false
	}
	maxRadius := radius
	if op.Inset {
		innerRadius := radius - int64(key.spread)
		if innerRadius < 0 || int64(shapeW)-2*int64(key.spread) <= 0 || int64(shapeH)-2*int64(key.spread) <= 0 {
			return effectKey{}, sdl.Rect{}, shadowSliceCorners{}, false
		}
		maxRadius = max(maxRadius, innerRadius)
		spread := int64(key.spread)
		if spread < 0 {
			spread = -spread
		}
		maxRadius += spread
	}
	cornerX, cornerY := maxRadius+int64(key.extent), maxRadius+int64(key.extent)
	if op.Inset {
		offsetX, offsetY := int64(key.offsetX), int64(key.offsetY)
		if offsetX < 0 {
			offsetX = -offsetX
		}
		if offsetY < 0 {
			offsetY = -offsetY
		}
		cornerX += offsetX
		cornerY += offsetY
	}
	if cornerX <= 0 || cornerY <= 0 || cornerX > maxEffectTextureDimension || cornerY > maxEffectTextureDimension ||
		int64(shapeW) <= 2*cornerX || int64(shapeH) <= 2*cornerY {
		return effectKey{}, sdl.Rect{}, shadowSliceCorners{}, false
	}
	canonicalW := 2*cornerX + shadowSliceCentreWidth
	canonicalH := 2*cornerY + shadowSliceCentreWidth
	key.w = int32(canonicalW + 2*int64(key.extent))
	key.h = int32(canonicalH + 2*int64(key.extent))
	if !validEffectSize(key.w, key.h) {
		return effectKey{}, sdl.Rect{}, shadowSliceCorners{}, false
	}
	extent := float32(key.extent) / scale
	logical := op.Rect
	logical.X -= extent
	logical.Y -= extent
	logical.W += effectKernelSides * extent
	logical.H += effectKernelSides * extent
	dst := p.projectRect(logical, p.transform)
	if dst.W <= 0 || dst.H <= 0 {
		return effectKey{}, sdl.Rect{}, shadowSliceCorners{}, false
	}
	fullW := shapeW + effectKernelSides*key.extent
	fullH := shapeH + effectKernelSides*key.extent
	// Linear filtering did not change geometry's fractional inset sampling; keep those pixels exact.
	if op.Inset && (dst.W != fullW || dst.H != fullH) {
		return effectKey{}, sdl.Rect{}, shadowSliceCorners{}, false
	}
	return key, dst, shadowSliceCorners{x: int32(cornerX), y: int32(cornerY), fullW: fullW, fullH: fullH}, true
}

func (p *Painter) shadow(op DrawOp) {
	const slicesEnabled = true
	if slicesEnabled {
		key, dst, corner, ok := p.shadowSliceKey(op, p.effectScale())
		if ok {
			cache := &p.ctx.Draw.effects.shadows
			entry := p.ctx.Draw.effects.effect(cache, key, nil)
			if entry == nil && p.allowSync(int64(key.w)*int64(key.h)*effectBytesPerPixel) {
				entry = p.ctx.Draw.effects.effectSync(cache, key, nil)
			}
			if entry != nil {
				p.drawShadowSlices(entry, key, dst, corner, &op.Color)
			} else {
				p.Missing++
			}
			return
		}
	}
	p.shadowFull(op)
}

func (p *Painter) drawShadowSlices(entry *effectEntry, key effectKey, dst sdl.Rect, corners shadowSliceCorners, color *style.Color) {
	borderX, borderY := key.extent+corners.x, key.extent+corners.y
	centralX, centralY := entry.w-2*borderX, entry.h-2*borderY
	sourceX := [nineSliceParts + 1]int32{0, borderX, borderX + centralX, entry.w}
	sourceY := [nineSliceParts + 1]int32{0, borderY, borderY + centralY, entry.h}
	scaleX, scaleY := float32(dst.W)/float32(corners.fullW), float32(dst.H)/float32(corners.fullH)
	roundedX := float32(roundPixel(float32(borderX) * scaleX))
	roundedY := float32(roundPixel(float32(borderY) * scaleY))
	destX := [nineSliceParts + 1]float32{
		float32(dst.X), float32(dst.X) + roundedX,
		float32(dst.X+dst.W) - roundedX, float32(dst.X + dst.W),
	}
	destY := [nineSliceParts + 1]float32{
		float32(dst.Y), float32(dst.Y) + roundedY,
		float32(dst.Y+dst.H) - roundedY, float32(dst.Y + dst.H),
	}
	tint := sdl.Color{R: alphaOpaque, G: alphaOpaque, B: alphaOpaque, A: alphaOpaque}
	if color != nil {
		tint = paintSDLColor(*color)
	}
	vertexColor := geometryColor(tint, p.ctx.Draw.opacity)
	// shadowSliceKey guarantees positive cells, so the index template stays fixed.
	for row := 0; row < nineSliceParts; row++ {
		for column := 0; column < nineSliceParts; column++ {
			cell := row*nineSliceParts + column
			vertexBase := cell * geometryQuadVertices
			src := sdl.Rect{X: sourceX[column], Y: sourceY[row], W: sourceX[column+1] - sourceX[column], H: sourceY[row+1] - sourceY[row]}
			left, right := destX[column], destX[column+1]
			top, bottom := destY[row], destY[row+1]
			// Half-texel UVs match SDL software Geometry sampling to RenderCopy at destination edges.
			u0, v0 := (float32(src.X)+effectPixelCentre)/float32(entry.w), (float32(src.Y)+effectPixelCentre)/float32(entry.h)
			u1, v1 := (float32(src.X+src.W)+effectPixelCentre)/float32(entry.w), (float32(src.Y+src.H)+effectPixelCentre)/float32(entry.h)
			positions := [geometryQuadVertices]sdl.FPoint{
				{X: left, Y: top}, {X: right, Y: top}, {X: right, Y: bottom}, {X: left, Y: bottom},
			}
			coords := [geometryQuadVertices]sdl.FPoint{{X: u0, Y: v0}, {X: u1, Y: v0}, {X: u1, Y: v1}, {X: u0, Y: v1}}
			for index := 0; index < geometryQuadVertices; index++ {
				p.shadowVertices[vertexBase+index] = sdl.Vertex{Position: positions[index], Color: vertexColor, TexCoord: coords[index]}
			}
		}
	}
	_ = p.ctx.Ren.Geometry(entry.tex, p.shadowVertices[:], p.shadowIndices[:])
	if !entry.cached {
		_ = entry.tex.Destroy()
	}
}

func fullShadowKey(op DrawOp, scale float32) (effectKey, bool) {
	key := makeShadowEffectKey(op, scale)
	shapeW := effectDevice(op.Rect.W, scale)
	shapeH := effectDevice(op.Rect.H, scale)
	key.w = shapeW + effectKernelSides*key.extent
	key.h = shapeH + effectKernelSides*key.extent
	return key, validEffectSize(key.w, key.h)
}

func (p *Painter) drawFullShadow(entry *effectEntry, key effectKey, op DrawOp, scale float32) {
	extent := float32(key.extent) / scale
	dst := op.Rect
	dst.X -= extent
	dst.Y -= extent
	dst.W += effectKernelSides * extent
	dst.H += effectKernelSides * extent
	p.drawEffect(entry, dst, &op.Color)
}

func (p *Painter) shadowFull(op DrawOp) {
	cache := &p.ctx.Draw.effects.shadows
	scale := p.effectScale()
	key, ok := fullShadowKey(op, scale)
	if !ok {
		return
	}
	entry := p.ctx.Draw.effects.effect(cache, key, nil)
	if entry == nil && p.allowSync(int64(key.w)*int64(key.h)*effectBytesPerPixel) {
		entry = p.ctx.Draw.effects.effectSync(cache, key, nil)
	}
	if entry == nil {
		p.Missing++
		return
	}
	p.drawFullShadow(entry, key, op, scale)
}

func rasterShadow(key effectKey) []byte {
	return rasterShadowInto(key, make([]byte, int(key.w*key.h)*effectBytesPerPixel))
}

func rasterShadowInto(key effectKey, pixels []byte) []byte {
	w, h := int(key.w), int(key.h)
	if len(pixels) != w*h*effectBytesPerPixel {
		pixels = make([]byte, w*h*effectBytesPerPixel)
	}
	alpha := make([]float32, w*h)
	extent := key.extent
	shapeW := float32(key.w - effectKernelSides*extent)
	shapeH := float32(key.h - effectKernelSides*extent)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			px := float32(x) + effectPixelCentre - float32(extent)
			py := float32(y) + effectPixelCentre - float32(extent)
			coverage := roundedCoverage(px, py, 0, 0, shapeW, shapeH, float32(key.radius))
			if key.inset {
				cutX := px - float32(key.offsetX)
				cutY := py - float32(key.offsetY)
				spread := float32(key.spread)
				cut := roundedCoverage(cutX, cutY, spread, spread, shapeW-effectKernelSides*spread, shapeH-effectKernelSides*spread, float32(key.radius)-spread)
				coverage = 1 - cut
			}
			alpha[y*w+x] = coverage
		}
	}
	outside := float32(0)
	if key.inset {
		outside = 1
	}
	alpha = blurAlpha(alpha, key.w, key.h, float32(key.blur)/effectBlurSigmaDivisor, outside)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			index := y*w + x
			value := alpha[index]
			if key.inset {
				px := float32(x) + effectPixelCentre - float32(extent)
				py := float32(y) + effectPixelCentre - float32(extent)
				value *= roundedCoverage(px, py, 0, 0, shapeW, shapeH, float32(key.radius))
			}
			pixel := index * effectBytesPerPixel
			pixels[pixel] = alphaOpaque
			pixels[pixel+1] = alphaOpaque
			pixels[pixel+2] = alphaOpaque
			pixels[pixel+3] = uint8(max(0, min(alphaOpaque, float32(alphaOpaque)*value+effectPixelCentre)))
		}
	}
	return pixels
}

func roundedCoverage(px, py, x, y, w, h, radius float32) float32 {
	if w <= 0 || h <= 0 {
		return 0
	}
	radius = max(0, min(radius, min(w, h)/2))
	qx := math.Abs(float64(px-x-w/2)) - float64(w/2-radius)
	qy := math.Abs(float64(py-y-h/2)) - float64(h/2-radius)
	outside := 0.0
	if qx > 0 || qy > 0 {
		outside = math.Hypot(max(qx, 0), max(qy, 0))
	}
	distance := outside + min(max(qx, qy), 0) - float64(radius)
	return float32(max(0, min(1, effectPixelCentre-distance)))
}

func blurAlpha(source []float32, w, h int32, sigma, outside float32) []float32 {
	if sigma <= 0 {
		return source
	}
	radius := int32(math.Ceil(effectBlurKernelSigmas * float64(sigma)))
	weights := make([]float32, effectKernelSides*radius+1)
	sum := float32(0)
	for index := range weights {
		distance := float64(int32(index) - radius)
		weight := float32(math.Exp(-0.5 * distance * distance / (float64(sigma) * float64(sigma))))
		weights[index] = weight
		sum += weight
	}
	for index := range weights {
		weights[index] /= sum
	}
	horizontal := make([]float32, len(source))
	for y := int32(0); y < h; y++ {
		row := y * w
		for x := int32(0); x < w; x++ {
			value := float32(0)
			if x >= radius && x < w-radius {
				for offset := -radius; offset <= radius; offset++ {
					value += source[row+x+offset] * weights[offset+radius]
				}
			} else {
				for offset := -radius; offset <= radius; offset++ {
					sampleX := x + offset
					sample := outside
					if sampleX >= 0 && sampleX < w {
						sample = source[row+sampleX]
					}
					value += sample * weights[offset+radius]
				}
			}
			horizontal[row+x] = value
		}
	}
	out := make([]float32, len(source))
	for y := int32(0); y < h; y++ {
		for x := int32(0); x < w; x++ {
			value := float32(0)
			if y >= radius && y < h-radius {
				for offset := -radius; offset <= radius; offset++ {
					value += horizontal[(y+offset)*w+x] * weights[offset+radius]
				}
			} else {
				for offset := -radius; offset <= radius; offset++ {
					sampleY := y + offset
					sample := outside
					if sampleY >= 0 && sampleY < h {
						sample = horizontal[sampleY*w+x]
					}
					value += sample * weights[offset+radius]
				}
			}
			out[y*w+x] = value
		}
	}
	return out
}

func (p *Painter) gradient(op DrawOp) {
	if op.Gradient == nil {
		return
	}
	cache := &p.ctx.Draw.effects.gradients
	scale := p.effectScale()
	key, ok := makeGradientKey(op, scale)
	if !ok {
		return
	}
	if p.linearGradientGeometry(op, key) {
		return
	}
	entry := p.ctx.Draw.effects.effect(cache, key, op.Gradient)
	if entry == nil && p.allowSync(int64(key.w)*int64(key.h)*effectBytesPerPixel) {
		entry = p.ctx.Draw.effects.effectSync(cache, key, op.Gradient)
	}
	if entry == nil {
		p.Missing++
		return
	}
	p.drawEffect(entry, op.Rect, nil)
}

func makeGradientKey(op DrawOp, scale float32) (effectKey, bool) {
	key := effectKey{kind: DrawGradient, gradient: op.Gradient.Key, scale: scale, repeat: op.Repeat}
	key.w = effectDevice(op.Rect.W, scale)
	key.h = effectDevice(op.Rect.H, scale)
	key.radius = effectDevice(op.Radius, scale)
	tileW, tileH := op.BackgroundSize.X, op.BackgroundSize.Y
	if tileW < 0 {
		tileW = op.Rect.W
	}
	if tileH < 0 {
		tileH = op.Rect.H
	}
	if tileW <= 0 || tileH <= 0 {
		return effectKey{}, false
	}
	originX := offsetValue(op.BackgroundPosition[0], op.Rect.W-tileW)
	originY := offsetValue(op.BackgroundPosition[1], op.Rect.H-tileH)
	key.tileW = effectDevice(tileW, scale)
	key.tileH = effectDevice(tileH, scale)
	key.originX = effectDevice(originX, scale)
	key.originY = effectDevice(originY, scale)
	return key, validEffectSize(key.w, key.h) && key.tileW > 0 && key.tileH > 0
}

// linearGradientGeometry uses SDL interpolation only where it is the same affine colour function as the raster path.
func (p *Painter) linearGradientGeometry(op DrawOp, key effectKey) bool {
	gradient := op.Gradient
	if gradient == nil || gradient.Kind != style.GradientLinear || gradient.Repeating || len(gradient.Stops) != gradientMinStops ||
		key.radius != 0 || key.tileW != key.w || key.tileH != key.h || key.originX != 0 || key.originY != 0 ||
		key.w*key.h < gradientGeometryMinPixels || p.transform.affine() || p.transform.matrix.A != p.transform.matrix.D || p.flip() != sdl.FLIP_NONE {
		return false
	}
	for _, stop := range gradient.Stops {
		if stop.Color.A != alphaOpaque {
			return false
		}
	}
	first, last := gradient.Stops[0], gradient.Stops[1]
	if first.HasPosition && (!first.Percent || first.Position != 0) || last.HasPosition && (!last.Percent || last.Position != 1) {
		return false
	}
	if !first.HasPosition && first.Position != 0 {
		return false
	}
	projected := p.projectFRect(op.Rect, p.transform)
	device := p.projectRect(op.Rect, p.transform)
	if projected.X != float32(device.X) || projected.Y != float32(device.Y) ||
		projected.X+projected.W != float32(device.X+device.W) || projected.Y+projected.H != float32(device.Y+device.H) ||
		device.W != key.w || device.H != key.h {
		return false
	}
	w, h := float32(key.w), float32(key.h)
	corners := [geometryQuadVertices][2]float32{{0, 0}, {w, 0}, {w, h}, {0, h}}
	var colors [geometryQuadVertices]style.Color
	for index, corner := range corners {
		color, ok := twoStopGradientColor(gradient, corner[0], corner[1], w, h, key.scale)
		if !ok {
			return false
		}
		colors[index] = color
	}
	p.gradientGeometry(op.Rect, colors)
	return true
}

// twoStopGradientColor is the allocation-free two-stop case of gradientRaster.colorAt.
func twoStopGradientColor(gradient *style.Gradient, x, y, w, h, scale float32) (style.Color, bool) {
	t, rayLength, ok := gradientCoordinate(gradient, x, y, w, h, scale)
	if !ok || rayLength <= 0 {
		return style.Color{}, false
	}
	first, last := gradient.Stops[0], gradient.Stops[1]
	firstPosition, lastPosition := first.Position, float32(1)
	if first.HasPosition && !first.Percent {
		firstPosition = first.Position * scale / rayLength
	}
	if last.HasPosition {
		lastPosition = last.Position
		if !last.Percent {
			lastPosition = last.Position * scale / rayLength
		}
	}
	lastPosition = max(lastPosition, firstPosition)
	if t <= firstPosition {
		return first.Color, true
	}
	if t >= lastPosition {
		return last.Color, true
	}
	fraction := float32(0)
	if lastPosition > firstPosition {
		fraction = (t - firstPosition) / (lastPosition - firstPosition)
	}
	return mixGradientColors(first.Color, last.Color, fraction), true
}

func rasterGradient(gradient *style.Gradient, key effectKey) []byte {
	return rasterGradientInto(gradient, key, make([]byte, int(key.w*key.h)*effectBytesPerPixel))
}

func rasterGradientInto(gradient *style.Gradient, key effectKey, pixels []byte) []byte {
	w, h := int(key.w), int(key.h)
	if len(pixels) != w*h*effectBytesPerPixel {
		pixels = make([]byte, w*h*effectBytesPerPixel)
	}
	clear(pixels)
	raster := newGradientRaster(gradient)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			coverage := roundedCoverage(float32(x)+effectPixelCentre, float32(y)+effectPixelCentre, 0, 0, float32(key.w), float32(key.h), float32(key.radius))
			if coverage <= 0 {
				continue
			}
			localX, okX := effectTileCoordinate(float32(x)+effectPixelCentre, key.originX, key.tileW, key.repeat == style.BackgroundRepeatBoth || key.repeat == style.BackgroundRepeatX)
			localY, okY := effectTileCoordinate(float32(y)+effectPixelCentre, key.originY, key.tileH, key.repeat == style.BackgroundRepeatBoth || key.repeat == style.BackgroundRepeatY)
			if !okX || !okY {
				continue
			}
			color, ok := raster.colorAt(localX, localY, float32(key.tileW), float32(key.tileH), key.scale)
			if !ok {
				continue
			}
			color.A = uint8(float32(color.A)*coverage + effectPixelCentre)
			pixel := (y*w + x) * effectBytesPerPixel
			pixels[pixel], pixels[pixel+1], pixels[pixel+2], pixels[pixel+3] = color.R, color.G, color.B, color.A
		}
	}
	return pixels
}

func effectTileCoordinate(value float32, origin, tile int32, repeat bool) (float32, bool) {
	coordinate := value - float32(origin)
	_size := float32(tile)
	if repeat {
		coordinate = float32(math.Mod(float64(coordinate), float64(_size)))
		if coordinate < 0 {
			coordinate += _size
		}
		return coordinate, true
	}
	return coordinate, coordinate >= 0 && coordinate < _size
}

type gradientRasterStop struct {
	stop       style.GradientStop
	auto       bool
	prev, next int
	fraction   float32
}

type gradientRaster struct {
	gradient  *style.Gradient
	stops     []gradientRasterStop
	positions []float32

	coordinateValid bool
	coordinateW     float32
	coordinateH     float32
	coordinateScale float32
	centerX         float32
	centerY         float32
	radiusX         float32
	radiusY         float32
	radialOK        bool
	directionX      float32
	directionY      float32
	lineLength      float32
	linearOK        bool
	percentOnly     bool
}

func newGradientRaster(gradient *style.Gradient) *gradientRaster {
	raster := &gradientRaster{gradient: gradient, stops: make([]gradientRasterStop, len(gradient.Stops)), positions: make([]float32, len(gradient.Stops))}
	for index, stop := range gradient.Stops {
		raster.stops[index].stop = stop
	}
	if len(raster.stops) == 0 {
		return raster
	}
	if !raster.stops[0].stop.HasPosition {
		raster.stops[0].stop.HasPosition = true
		raster.stops[0].stop.Percent = true
	}
	last := len(raster.stops) - 1
	if !raster.stops[last].stop.HasPosition {
		raster.stops[last].stop.HasPosition = true
		raster.stops[last].stop.Position = 1
		raster.stops[last].stop.Percent = true
	}
	for index := 1; index < last; {
		if raster.stops[index].stop.HasPosition {
			index++
			continue
		}
		start := index
		for index < last && !raster.stops[index].stop.HasPosition {
			index++
		}
		previous := start - 1
		for auto := start; auto < index; auto++ {
			raster.stops[auto].auto = true
			raster.stops[auto].prev = previous
			raster.stops[auto].next = index
			raster.stops[auto].fraction = float32(auto-previous) / float32(index-previous)
		}
	}
	raster.percentOnly = true
	for index := range raster.stops {
		if raster.stops[index].stop.HasPosition && !raster.stops[index].stop.Percent {
			raster.percentOnly = false
			break
		}
	}
	return raster
}

func (r *gradientRaster) coordinate(x, y, w, h, scale float32) (float32, float32, bool) {
	if !r.coordinateValid || r.coordinateW != w || r.coordinateH != h || r.coordinateScale != scale {
		r.coordinateValid = true
		r.coordinateW, r.coordinateH, r.coordinateScale = w, h, scale
		if r.gradient.Kind == style.GradientRadial {
			r.centerX = gradientLength(r.gradient.Position[0], w, scale)
			r.centerY = gradientLength(r.gradient.Position[1], h, scale)
			r.radiusX, r.radiusY, r.radialOK = radialRadii(r.gradient, r.centerX, r.centerY, w, h)
			if r.gradient.Shape == style.GradientCircle {
				r.radiusY = r.radiusX
			}
		} else {
			dx, dy := r.gradient.Direction[0], r.gradient.Direction[1]
			if r.gradient.Direction != [2]float32{} {
				if r.gradient.Corner {
					dx *= h
					dy *= w
				}
			} else {
				dx = float32(math.Sin(float64(r.gradient.Angle)))
				dy = -float32(math.Cos(float64(r.gradient.Angle)))
			}
			length := float32(math.Hypot(float64(dx), float64(dy)))
			r.linearOK = length > 0
			if r.linearOK {
				r.directionX, r.directionY = dx/length, dy/length
				r.lineLength = float32(math.Abs(float64(w*r.directionX)) + math.Abs(float64(h*r.directionY)))
				r.linearOK = r.lineLength > 0
			}
		}
	}
	if r.gradient.Kind == style.GradientRadial {
		if !r.radialOK {
			return 0, 0, false
		}
		dx, dy := x-r.centerX, y-r.centerY
		t := float32(math.Sqrt(float64(dx/r.radiusX)*float64(dx/r.radiusX) + float64(dy/r.radiusY)*float64(dy/r.radiusY)))
		if !(t >= 0) {
			return 0, 0, false
		}
		if r.percentOnly {
			return t, 1, true
		}
		distance := float32(math.Hypot(float64(dx), float64(dy)))
		rayLength := max(r.radiusX, r.radiusY)
		if t > 0 {
			rayLength = distance / t
		}
		return t, rayLength, rayLength > 0
	}
	if !r.linearOK {
		return 0, 0, false
	}
	t := ((x-w/2)*r.directionX + (y-h/2)*r.directionY) / r.lineLength
	return t + effectPixelCentre, r.lineLength, true
}

func (r *gradientRaster) colorAt(x, y, w, h, scale float32) (style.Color, bool) {
	if len(r.stops) < gradientMinStops {
		return style.Color{}, false
	}
	t, rayLength, ok := r.coordinate(x, y, w, h, scale)
	if !ok || rayLength <= 0 {
		return style.Color{}, false
	}
	for index := range r.stops {
		stop := &r.stops[index]
		if stop.auto {
			continue
		}
		if stop.stop.Percent {
			r.positions[index] = stop.stop.Position
		} else {
			r.positions[index] = stop.stop.Position * scale / rayLength
		}
	}
	for index := range r.stops {
		stop := &r.stops[index]
		if stop.auto {
			r.positions[index] = r.positions[stop.prev] + (r.positions[stop.next]-r.positions[stop.prev])*stop.fraction
		}
		if index > 0 {
			r.positions[index] = max(r.positions[index], r.positions[index-1])
		}
	}
	first := r.positions[0]
	last := r.positions[len(r.positions)-1]
	if r.gradient.Repeating {
		period := last - first
		if period > 0 {
			t = first + positiveMod(t-first, period)
		} else {
			return r.stops[len(r.stops)-1].stop.Color, true
		}
	}
	if t <= first {
		return r.stops[0].stop.Color, true
	}
	if t >= last {
		return r.stops[len(r.stops)-1].stop.Color, true
	}
	for index := 0; index+1 < len(r.stops); index++ {
		left, right := r.positions[index], r.positions[index+1]
		if t > right {
			continue
		}
		fraction := float32(0)
		if right > left {
			fraction = (t - left) / (right - left)
		}
		return mixGradientColors(r.stops[index].stop.Color, r.stops[index+1].stop.Color, fraction), true
	}
	return r.stops[len(r.stops)-1].stop.Color, true
}

func positiveMod(value, modulus float32) float32 {
	result := float32(math.Mod(float64(value), float64(modulus)))
	if result < 0 {
		result += modulus
	}
	return result
}

func mixGradientColors(a, b style.Color, fraction float32) style.Color {
	alphaA := float32(a.A) / alphaOpaque
	alphaB := float32(b.A) / alphaOpaque
	alpha := alphaA + (alphaB-alphaA)*fraction
	if alpha <= 0 {
		return style.Color{}
	}
	channel := func(x, y uint8) uint8 {
		premultipliedA := float32(x) / alphaOpaque * alphaA
		premultipliedB := float32(y) / alphaOpaque * alphaB
		value := (premultipliedA + (premultipliedB-premultipliedA)*fraction) / alpha
		return uint8(max(0, min(alphaOpaque, value*alphaOpaque+effectPixelCentre)))
	}
	return style.Color{R: channel(a.R, b.R), G: channel(a.G, b.G), B: channel(a.B, b.B), A: uint8(alpha*alphaOpaque + effectPixelCentre)}
}

func gradientCoordinate(gradient *style.Gradient, x, y, w, h, scale float32) (float32, float32, bool) {
	if gradient.Kind == style.GradientRadial {
		return radialCoordinate(gradient, x, y, w, h, scale)
	}
	dx, dy := gradient.Direction[0], gradient.Direction[1]
	if gradient.Direction != [2]float32{} {
		if gradient.Corner {
			dx *= h
			dy *= w
		}
	} else {
		dx = float32(math.Sin(float64(gradient.Angle)))
		dy = -float32(math.Cos(float64(gradient.Angle)))
	}
	length := float32(math.Hypot(float64(dx), float64(dy)))
	if length <= 0 {
		return 0, 0, false
	}
	dx, dy = dx/length, dy/length
	lineLength := float32(math.Abs(float64(w*dx)) + math.Abs(float64(h*dy)))
	if lineLength <= 0 {
		return 0, 0, false
	}
	t := ((x-w/2)*dx + (y-h/2)*dy) / lineLength
	return t + effectPixelCentre, lineLength, true
}

func radialCoordinate(gradient *style.Gradient, x, y, w, h, scale float32) (float32, float32, bool) {
	cx := gradientLength(gradient.Position[0], w, scale)
	cy := gradientLength(gradient.Position[1], h, scale)
	rx, ry, ok := radialRadii(gradient, cx, cy, w, h)
	if !ok {
		return 0, 0, false
	}
	dx, dy := x-cx, y-cy
	if gradient.Shape == style.GradientCircle {
		ry = rx
	}
	t := float32(math.Sqrt(float64(dx/rx)*float64(dx/rx) + float64(dy/ry)*float64(dy/ry)))
	distance := float32(math.Hypot(float64(dx), float64(dy)))
	rayLength := max(rx, ry)
	if t > 0 {
		rayLength = distance / t
	}
	return t, rayLength, rayLength > 0
}

func gradientLength(length style.Length, base, scale float32) float32 {
	if length.Unit == style.Percent {
		return length.Value * base / percent
	}
	return length.Value * scale
}

func radialRadii(gradient *style.Gradient, cx, cy, w, h float32) (float32, float32, bool) {
	left, right := float32(math.Abs(float64(cx))), float32(math.Abs(float64(w-cx)))
	top, bottom := float32(math.Abs(float64(cy))), float32(math.Abs(float64(h-cy)))
	if gradient.Shape == style.GradientCircle {
		radius := min(left, right, top, bottom)
		switch gradient.Size {
		case style.GradientFarthestSide:
			radius = max(left, right, top, bottom)
		case style.GradientClosestCorner, style.GradientFarthestCorner:
			radius = cornerDistance(cx, cy, w, h, gradient.Size == style.GradientFarthestCorner)
		}
		return radius, radius, radius > 0
	}
	closeX, closeY := min(left, right), min(top, bottom)
	farX, farY := max(left, right), max(top, bottom)
	if gradient.Size == style.GradientClosestSide {
		return closeX, closeY, closeX > 0 && closeY > 0
	}
	if gradient.Size == style.GradientFarthestSide {
		return farX, farY, farX > 0 && farY > 0
	}
	rx, ry := farX, farY
	farthest := gradient.Size == style.GradientFarthestCorner
	if !farthest {
		rx, ry = closeX, closeY
	}
	if rx <= 0 || ry <= 0 {
		return 0, 0, false
	}
	corners := [4][2]float32{{cx, cy}, {w - cx, cy}, {cx, h - cy}, {w - cx, h - cy}}
	scale := float32(0)
	for index, corner := range corners {
		value := float32(math.Sqrt(float64(corner[0]/rx)*float64(corner[0]/rx) + float64(corner[1]/ry)*float64(corner[1]/ry)))
		if index == 0 || farthest && value > scale || !farthest && value < scale {
			scale = value
		}
	}
	return rx * scale, ry * scale, scale > 0
}

func cornerDistance(cx, cy, w, h float32, farthest bool) float32 {
	corners := [4][2]float32{{cx, cy}, {w - cx, cy}, {cx, h - cy}, {w - cx, h - cy}}
	result := float32(0)
	for index, corner := range corners {
		distance := float32(math.Hypot(float64(corner[0]), float64(corner[1])))
		if index == 0 || farthest && distance > result || !farthest && distance < result {
			result = distance
		}
	}
	return result
}
