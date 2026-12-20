package uikit

import (
	"math"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/media"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	themeKeyPrefix  = "theme://"
	nineSliceParts  = 3
	nineSliceMiddle = 1
	minRepeatCount  = 1
	imageScaleNone  = 1
)

// ThemeImageKey returns the TextureStore key for one file in a theme.
func ThemeImageKey(theme, path string) string { return themeKeyPrefix + theme + "/" + path }

// TextureImages resolves resident pages and asks the media system for bound images that are absent.
type TextureImages struct {
	store *render.TextureStore
	media *media.Manager
}

// NewTextureImages connects painting to the texture uploader and the non-blocking media system.
func NewTextureImages(store *render.TextureStore, manager *media.Manager) *TextureImages {
	return &TextureImages{store: store, media: manager}
}

// Page returns a ready first frame, or nil. Media delivery and theme upload completion wake the frame loop.
func (s *TextureImages) Page(image PaintImage) *render.TexturePage {
	if s == nil {
		return nil
	}
	if s.store != nil && image.Key != "" {
		if page, ok := s.store.Get(image.Key); ok && firstTexture(page) != nil {
			return page
		}
	}
	if strings.HasPrefix(image.Key, themeKeyPrefix) {
		return nil
	}
	if s.media != nil && image.Bound && image.Key != "" {
		key := assets.ChainKey(image.Key, image.Type)
		if image.Exact {
			key = assets.ExactKey(image.Key, image.Type)
		}
		s.media.Get(key, media.Now, 0) // AssetType: from PaintImage
	}
	return nil
}

// ImageArrived wakes the frame loop after a theme image upload. It is safe from any goroutine.
func (s *TextureImages) ImageArrived() { PushWake() }

func firstTexture(page *render.TexturePage) *sdl.Texture {
	if page == nil || len(page.Frames) == 0 {
		return nil
	}
	return page.Frames[clampDocumentFrame(page.Frame, len(page.Frames))]
}

func clampDocumentFrame(frame, count int) int {
	if frame < 0 {
		return 0
	}
	if frame >= count {
		return count - 1
	}
	return frame
}

func (p *Painter) page(list *DrawList, op DrawOp) (*render.TexturePage, *PaintImage, *sdl.Texture) {
	if p.images == nil || op.Image < 0 || int(op.Image) >= len(list.Images) {
		return nil, nil, nil
	}
	image := &list.Images[op.Image]
	page := p.images.Page(*image)
	tex := firstTexture(page)
	if tex == nil {
		return nil, nil, nil
	}
	p.applyImageScaleMode(page, *image)
	return page, image, tex
}

func (p *Painter) applyImageScaleMode(page *render.TexturePage, image PaintImage) {
	mode := sdl.ScaleMode(sdl.ScaleModeLinear)
	if image.Rendering == style.ImageRenderingPixelated {
		mode = sdl.ScaleModeNearest
	}
	page.ApplyScaleMode(p.ctx.Ren, mode)
}

// prepareImages resolves image demand and scale modes before any screen draw flushes them mid-frame.
func (p *Painter) prepareImages(list *DrawList) bool {
	if p == nil || p.images == nil || list == nil {
		return true
	}
	ready := true
	for _, image := range list.Images {
		page := p.images.Page(image)
		if page == nil || firstTexture(page) == nil {
			ready = false
			continue
		}
		p.applyImageScaleMode(page, image)
	}
	return ready
}

func (p *Painter) image(list *DrawList, op DrawOp) {
	page, image, tex := p.page(list, op)
	if tex == nil {
		p.Missing++
		return
	}
	var r layout.Rect
	if image.Background {
		r = backgroundRect(op.Rect, page, *image)
	} else {
		r = fittedRect(op.Rect, page, *image)
	}
	p.copy(tex, sdl.Rect{W: page.W, H: page.H}, r)
}

func fittedRect(box layout.Rect, page *render.TexturePage, image PaintImage) layout.Rect {
	w, h := float32(page.W), float32(page.H)
	if w <= 0 || h <= 0 {
		return layout.Rect{}
	}
	switch image.Fit {
	case style.ObjectFitContain:
		factor := min(box.W/w, box.H/h)
		w, h = w*factor, h*factor
	case style.ObjectFitCover:
		factor := max(box.W/w, box.H/h)
		w, h = w*factor, h*factor
	case style.ObjectFitNone:
	case style.ObjectFitScaleDown:
		factor := min(imageScaleNone, min(box.W/w, box.H/h))
		w, h = w*factor, h*factor
	default:
		w, h = box.W, box.H
	}
	return layout.Rect{
		X: box.X + offsetValue(image.Position[0], box.W-w),
		Y: box.Y + offsetValue(image.Position[1], box.H-h),
		W: w, H: h,
	}
}

func backgroundRect(box layout.Rect, page *render.TexturePage, image PaintImage) layout.Rect {
	w, h := image.Size.X, image.Size.Y
	nativeW, nativeH := float32(page.W), float32(page.H)
	if w < 0 && h < 0 {
		w, h = nativeW, nativeH
	} else if w < 0 && nativeH > 0 {
		w = h * nativeW / nativeH
	} else if h < 0 && nativeW > 0 {
		h = w * nativeH / nativeW
	}
	return layout.Rect{
		X: box.X + offsetValue(image.Position[0], box.W-w),
		Y: box.Y + offsetValue(image.Position[1], box.H-h),
		W: w, H: h,
	}
}

func offsetValue(offset layout.Offset, leftover float32) float32 {
	if offset.Fraction {
		return leftover * offset.Value
	}
	return offset.Value
}

func (p *Painter) copy(tex *sdl.Texture, src sdl.Rect, dst layout.Rect) {
	if p.transform.affine() {
		var state sdl.TextureState
		tex.State(&state)
		p.geometryQuad(tex, src, dst, state.W, state.H,
			sdl.Color{R: alphaOpaque, G: alphaOpaque, B: alphaOpaque, A: alphaOpaque}, p.opacity)
		return
	}
	device := p.projectRect(dst, p.transform)
	if device.W <= 0 || device.H <= 0 || src.W <= 0 || src.H <= 0 {
		return
	}
	dr := p.ctx.Draw
	dr.cgoSrc, dr.cgoRect = src, device
	dr.copyFlip(tex, &dr.cgoSrc, &dr.cgoRect, p.flip())
}

func (p *Painter) tiled(list *DrawList, op DrawOp) {
	page, image, tex := p.page(list, op)
	if tex == nil {
		p.Missing++
		return
	}
	tile := backgroundRect(op.Rect, page, *image)
	if tile.W <= 0 || tile.H <= 0 {
		return
	}
	dr := p.ctx.Draw
	token := dr.PushClip(p.projectRect(op.Rect, p.transform))
	p.tiles(tex, sdl.Rect{W: page.W, H: page.H}, tile, op.Rect, image.Repeat)
	dr.PopClip(token)
}

func (p *Painter) tiles(tex *sdl.Texture, src sdl.Rect, tile, clip layout.Rect, repeat style.BackgroundRepeat) {
	horizontal := repeat == style.BackgroundRepeatBoth || repeat == style.BackgroundRepeatX
	vertical := repeat == style.BackgroundRepeatBoth || repeat == style.BackgroundRepeatY
	firstX, lastX := int64(0), int64(0)
	firstY, lastY := int64(0), int64(0)
	if horizontal {
		firstX = int64(math.Floor(float64((clip.X - tile.X) / tile.W)))
		lastX = int64(math.Floor(float64((clip.X + clip.W - tile.X) / tile.W)))
	}
	if vertical {
		firstY = int64(math.Floor(float64((clip.Y - tile.Y) / tile.H)))
		lastY = int64(math.Floor(float64((clip.Y + clip.H - tile.Y) / tile.H)))
	}
	drawn := 0
	for y := firstY; y <= lastY; y++ {
		for x := firstX; x <= lastX; x++ {
			if drawn >= maxPaintTiles {
				return
			}
			r := layout.Rect{X: tile.X + float32(x)*tile.W, Y: tile.Y + float32(y)*tile.H, W: tile.W, H: tile.H}
			p.copy(tex, src, r)
			drawn++
		}
	}
}

func (p *Painter) nineSlice(list *DrawList, op DrawOp) {
	page, image, tex := p.page(list, op)
	if tex == nil {
		p.Missing++
		return
	}
	xs := sliceEdges(op.Rect.X, op.Rect.W, image.Width.Left, image.Width.Right, image.Slice.Left, image.Slice.Right)
	ys := sliceEdges(op.Rect.Y, op.Rect.H, image.Width.Top, image.Width.Bottom, image.Slice.Top, image.Slice.Bottom)
	sourceX := sourceEdges(page.W, image.Slice.Left, image.Slice.Right)
	sourceY := sourceEdges(page.H, image.Slice.Top, image.Slice.Bottom)
	for row := 0; row < nineSliceParts; row++ {
		for column := 0; column < nineSliceParts; column++ {
			if row == nineSliceMiddle && column == nineSliceMiddle && !image.Fill {
				continue
			}
			src := sdl.Rect{
				X: sourceX[column], Y: sourceY[row],
				W: sourceX[column+1] - sourceX[column], H: sourceY[row+1] - sourceY[row],
			}
			dst := layout.Rect{X: xs[column], Y: ys[row], W: xs[column+1] - xs[column], H: ys[row+1] - ys[row]}
			if src.W <= 0 || src.H <= 0 || dst.W <= 0 || dst.H <= 0 {
				continue
			}
			horizontal := column == nineSliceMiddle
			vertical := row == nineSliceMiddle
			if row != nineSliceMiddle && column != nineSliceMiddle {
				horizontal, vertical = false, false
			}
			p.repeatCell(tex, src, dst, image.SliceRepeat, horizontal, vertical)
		}
	}
}

func sliceEdges(start, length, before, after, sourceBefore, sourceAfter float32) [nineSliceParts + 1]float32 {
	if before < 0 {
		before = sourceBefore
	}
	if after < 0 {
		after = sourceAfter
	}
	before, after = clampSlicePair(length, before, after)
	return [nineSliceParts + 1]float32{start, start + before, start + length - after, start + length}
}

func sourceEdges(length int32, before, after float32) [nineSliceParts + 1]int32 {
	b, a := clampSlicePair(float32(length), before, after)
	return [nineSliceParts + 1]int32{0, roundPixel(b), roundPixel(float32(length) - a), length}
}

func clampSlicePair(length, before, after float32) (float32, float32) {
	before, after = max(0, before), max(0, after)
	if before+after > length && before+after > 0 {
		factor := length / (before + after)
		before, after = before*factor, after*factor
	}
	return before, after
}

func roundPixel(value float32) int32 { return int32(math.Round(float64(value))) }

func (p *Painter) repeatCell(tex *sdl.Texture, src sdl.Rect, dst layout.Rect, repeat style.NineSliceRepeat, horizontal, vertical bool) {
	if repeat == style.NineSliceStretch || !horizontal && !vertical {
		p.copy(tex, src, dst)
		return
	}
	countX, countY := int32(minRepeatCount), int32(minRepeatCount)
	tileW, tileH := dst.W, dst.H
	if repeat == style.NineSliceRound {
		if horizontal {
			countX = max(minRepeatCount, int32(math.Round(float64(dst.W/float32(src.W)))))
			tileW = dst.W / float32(countX)
		}
		if vertical {
			countY = max(minRepeatCount, int32(math.Round(float64(dst.H/float32(src.H)))))
			tileH = dst.H / float32(countY)
		}
	} else {
		if horizontal && !vertical && src.H > 0 {
			tileW = float32(src.W) * dst.H / float32(src.H)
		}
		if vertical && !horizontal && src.W > 0 {
			tileH = float32(src.H) * dst.W / float32(src.W)
		}
		if horizontal && vertical {
			tileW, tileH = float32(src.W), float32(src.H)
		}
		if horizontal {
			countX = max(minRepeatCount, int32(math.Ceil(float64(dst.W/tileW))))
		}
		if vertical {
			countY = max(minRepeatCount, int32(math.Ceil(float64(dst.H/tileH))))
		}
	}
	dr := p.ctx.Draw
	token := dr.PushClip(p.projectRect(dst, p.transform))
	drawn := 0
	for y := int32(0); y < countY; y++ {
		for x := int32(0); x < countX; x++ {
			if drawn >= maxPaintTiles {
				dr.PopClip(token)
				return
			}
			r := layout.Rect{X: dst.X + float32(x)*tileW, Y: dst.Y + float32(y)*tileH, W: tileW, H: tileH}
			p.copy(tex, src, r)
			drawn++
		}
	}
	dr.PopClip(token)
}
