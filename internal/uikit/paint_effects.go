package uikit

import (
	"math"
	"unsafe"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	maxGradientTextures       = 32
	maxShadowTextures         = 32
	maxGradientCacheBytes     = 8 << 20
	maxShadowCacheBytes       = 8 << 20
	maxEffectTextureDimension = 4096
	effectBytesPerPixel       = 4
	effectBlurSigmaDivisor    = 2
	effectBlurKernelSigmas    = 3
	effectAntialiasPadding    = 1
	effectPixelCentre         = 0.5
	effectKernelSides         = 2
	gradientMinStops          = 2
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

type effectCache struct {
	ren       *sdl.Renderer
	gradients effectTextureCache
	shadows   effectTextureCache
	clock     uint64
}

func newEffectCache(ren *sdl.Renderer) *effectCache {
	return &effectCache{
		ren:       ren,
		gradients: effectTextureCache{cap: maxGradientTextures, budget: maxGradientCacheBytes},
		shadows:   effectTextureCache{cap: maxShadowTextures, budget: maxShadowCacheBytes},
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

func (p *Painter) uploadEffect(cache *effectTextureCache, key effectKey, pixels []byte, w, h int32) *effectEntry {
	if !validEffectSize(w, h) || len(pixels) != int(w*h)*effectBytesPerPixel {
		return nil
	}
	tex, err := p.ctx.Ren.CreateTexture(uint32(sdl.PIXELFORMAT_ABGR8888), sdl.TEXTUREACCESS_STATIC, w, h)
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
	return p.ctx.Draw.effects.put(cache, key, tex, w, h)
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

func (p *Painter) shadow(op DrawOp) {
	cache := &p.ctx.Draw.effects.shadows
	scale := p.effectScale()
	key := effectKey{kind: DrawShadow, inset: op.Inset, scale: scale}
	key.radius = effectDevice(op.Radius, scale)
	key.blur = effectDevice(op.Blur, scale)
	key.spread = effectDevice(op.Spread, scale)
	key.offsetX = effectDevice(op.ShadowOffset.X, scale)
	key.offsetY = effectDevice(op.ShadowOffset.Y, scale)
	key.extent = effectExtent(key.blur)
	shapeW := effectDevice(op.Rect.W, scale)
	shapeH := effectDevice(op.Rect.H, scale)
	key.w = shapeW + effectKernelSides*key.extent
	key.h = shapeH + effectKernelSides*key.extent
	if !validEffectSize(key.w, key.h) {
		return
	}
	entry := p.ctx.Draw.effects.get(cache, key)
	if entry == nil {
		pixels := rasterShadow(key)
		entry = p.uploadEffect(cache, key, pixels, key.w, key.h)
	}
	extent := float32(key.extent) / scale
	dst := op.Rect
	dst.X -= extent
	dst.Y -= extent
	dst.W += effectKernelSides * extent
	dst.H += effectKernelSides * extent
	p.drawEffect(entry, dst, &op.Color)
}

func rasterShadow(key effectKey) []byte {
	w, h := int(key.w), int(key.h)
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
	pixels := make([]byte, w*h*effectBytesPerPixel)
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
	outside := math.Hypot(max(qx, 0), max(qy, 0))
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
		for x := int32(0); x < w; x++ {
			value := float32(0)
			for offset := -radius; offset <= radius; offset++ {
				sampleX := x + offset
				sample := outside
				if sampleX >= 0 && sampleX < w {
					sample = source[int(y*w+sampleX)]
				}
				value += sample * weights[offset+radius]
			}
			horizontal[int(y*w+x)] = value
		}
	}
	out := make([]float32, len(source))
	for y := int32(0); y < h; y++ {
		for x := int32(0); x < w; x++ {
			value := float32(0)
			for offset := -radius; offset <= radius; offset++ {
				sampleY := y + offset
				sample := outside
				if sampleY >= 0 && sampleY < h {
					sample = horizontal[int(sampleY*w+x)]
				}
				value += sample * weights[offset+radius]
			}
			out[int(y*w+x)] = value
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
	entry := p.ctx.Draw.effects.get(cache, key)
	if entry == nil {
		pixels := rasterGradient(op.Gradient, key)
		entry = p.uploadEffect(cache, key, pixels, key.w, key.h)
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

func rasterGradient(gradient *style.Gradient, key effectKey) []byte {
	w, h := int(key.w), int(key.h)
	pixels := make([]byte, w*h*effectBytesPerPixel)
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
	return raster
}

func (r *gradientRaster) colorAt(x, y, w, h, scale float32) (style.Color, bool) {
	if len(r.stops) < gradientMinStops {
		return style.Color{}, false
	}
	t, rayLength, ok := gradientCoordinate(r.gradient, x, y, w, h, scale)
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
