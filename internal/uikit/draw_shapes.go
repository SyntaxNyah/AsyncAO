package uikit

import (
	"github.com/SyntaxNyah/AsyncAO/internal/helper/value"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"golang.org/x/image/vector"
	"image"
	"math"
	"unsafe"
)

// shapeDiscPx is the disc mask's size; corners are drawn from its quadrants, so it is the sharpest radius drawn.
const shapeDiscPx = 128

// shapeIconPx is an icon mask's size; icons are drawn far smaller and scaled down with linear filtering.
const shapeIconPx = 96

// shapeStroke is an icon's line width in its own viewBox units, the mockup's 1.5.
const shapeStroke = 1.5

// shapeRoundSteps is how many segments flatten a circle or curve.
const shapeRoundSteps = 24

// shapeDiscSteps flattens the disc mask, which is drawn larger than the icons.
const shapeDiscSteps = 96

const shapeBytesPerPixel = 4

const shapeOpaque = 255

// shapePart is one run of points in an icon's viewBox: a line, or a closed outline, stroked, or filled.
type shapePart struct {
	pts    []vec2
	closed bool
	fill   bool
}

type vec2 struct{ x, y float64 }

// shapeIcon is an icon drawn in a viewBox vb units square.
type shapeIcon struct {
	vb    float64
	parts []shapePart
}

// Icon names a line icon Ctx.Draw.Icon draws.
type Icon int

// The icons; IconCount is how many there are.
const (
	IconFolder Icon = iota
	IconStar
	IconShield
	IconScales
	IconPerson
	IconHeart
	IconGrid
	IconList
	IconPencil
	IconCross
	IconPlus
	IconCheck
	IconSwap
	IconSearch
	IconArrowUp
	IconArrowDown
	IconGear
	IconChat
	IconNote
	IconDice
	IconLock
	IconUnlock
	IconGlobe
	IconDisk
	IconPage
	IconPicture
	IconMinus
	IconChevron
	IconHome
	IconHammer
	IconGag
	IconRefresh
	IconHelp
	IconShare
	IconShieldFull
	IconStarFull
	IconCount
)

var starPts = []vec2{{8, 1.8}, {9.9, 5.8}, {14.2, 6.2}, {11, 9.1}, {11.9, 13.4}, {8, 11.2}, {4.1, 13.4}, {5, 9.1}, {1.8, 6.2}, {6.1, 5.8}}

var shieldPts = concatPts(
	[]vec2{{8, 1.8}, {13, 3.6}, {13, 7.6}},
	cubicPts(vec2{13, 7.6}, vec2{13, 10.8}, vec2{10.8, 13}, vec2{8, 14.2}),
	cubicPts(vec2{8, 14.2}, vec2{5.2, 13}, vec2{3, 10.8}, vec2{3, 7.6}),
	[]vec2{{3, 3.6}},
)

// shapeIcons are the mockup's SVG icons as outlines. Curves are flattened when the mask is built.
//
//nolint:mnd // a named outline table (rule 9)
var shapeIcons = [IconCount]shapeIcon{
	IconFolder: {16, []shapePart{{closed: true, pts: []vec2{{1.5, 4.5}, {2.5, 3.5}, {6.1, 3.5}, {7.5, 5.1}, {13.5, 5.1}, {14.5, 6.1}, {14.5, 12.5}, {13.5, 13.5}, {2.5, 13.5}, {1.5, 12.5}}}}},
	IconStar:   {16, []shapePart{{closed: true, pts: starPts}}},
	IconShield: {16, []shapePart{{closed: true, pts: shieldPts}}},
	IconScales: {16, []shapePart{
		{pts: []vec2{{8, 2.5}, {8, 13.5}}},
		{pts: []vec2{{5, 13.5}, {11, 13.5}}},
		{pts: []vec2{{3, 4.5}, {13, 4.5}}},
		{closed: true, pts: []vec2{{3, 4.5}, {1.3, 8.5}, {4.7, 8.5}}},
		{closed: true, pts: []vec2{{13, 4.5}, {11.3, 8.5}, {14.7, 8.5}}},
	}},
	IconPerson: {16, []shapePart{
		{closed: true, pts: circlePts(vec2{8, 5}, 2.6)},
		{pts: concatPts(cubicPts(vec2{3, 14}, vec2{3.6, 11.2}, vec2{5.6, 9.8}, vec2{8, 9.8}), cubicPts(vec2{8, 9.8}, vec2{10.4, 9.8}, vec2{12.4, 11.2}, vec2{13, 14}))},
	}},
	IconHeart: {16, []shapePart{{closed: true, pts: concatPts(
		cubicPts(vec2{8, 13.6}, vec2{8, 13.6}, vec2{2, 10.2}, vec2{2, 6.1}),
		arcPts(vec2{5, 5.35}, 3.09, math.Pi+0.24, 2*math.Pi-0.24),
		arcPts(vec2{11, 5.35}, 3.09, math.Pi+0.24, 2*math.Pi-0.24),
		cubicPts(vec2{14, 6.1}, vec2{14, 10.2}, vec2{8, 13.6}, vec2{8, 13.6}),
	)}}},
	IconGrid: {18, []shapePart{
		{closed: true, pts: []vec2{{2, 2}, {7.5, 2}, {7.5, 7.5}, {2, 7.5}}},
		{closed: true, pts: []vec2{{10.5, 2}, {16, 2}, {16, 7.5}, {10.5, 7.5}}},
		{closed: true, pts: []vec2{{2, 10.5}, {7.5, 10.5}, {7.5, 16}, {2, 16}}},
		{closed: true, pts: []vec2{{10.5, 10.5}, {16, 10.5}, {16, 16}, {10.5, 16}}},
	}},
	IconList: {18, []shapePart{
		{pts: []vec2{{6, 4}, {16, 4}}}, {pts: []vec2{{6, 9}, {16, 9}}}, {pts: []vec2{{6, 14}, {16, 14}}},
		{fill: true, pts: circlePts(vec2{2.6, 4}, 1.1)}, {fill: true, pts: circlePts(vec2{2.6, 9}, 1.1)}, {fill: true, pts: circlePts(vec2{2.6, 14}, 1.1)},
	}},
	IconPencil:  {12, []shapePart{{closed: true, pts: []vec2{{2, 10}, {2.6, 7.6}, {8, 2.2}, {9.8, 4}, {4.4, 9.4}}}}},
	IconCross:   {12, []shapePart{{pts: []vec2{{2.5, 2.5}, {9.5, 9.5}}}, {pts: []vec2{{9.5, 2.5}, {2.5, 9.5}}}}},
	IconPlus:    {14, []shapePart{{pts: []vec2{{7, 2}, {7, 12}}}, {pts: []vec2{{2, 7}, {12, 7}}}}},
	IconCheck:   {10, []shapePart{{pts: []vec2{{2, 5.2}, {4, 7.2}, {8, 2.8}}}}},
	IconSwap:    {10, []shapePart{{pts: []vec2{{1.5, 3.5}, {8, 3.5}, {6.3, 1.8}}}, {pts: []vec2{{8.5, 6.5}, {2, 6.5}, {3.7, 8.2}}}}},
	IconSearch:  {14, []shapePart{{closed: true, pts: circlePts(vec2{6, 6}, 4.2)}, {pts: []vec2{{9.2, 9.2}, {12.5, 12.5}}}}},
	IconArrowUp: {10, []shapePart{{pts: []vec2{{5, 8.5}, {5, 1.5}}}, {pts: []vec2{{2, 4.5}, {5, 1.5}, {8, 4.5}}}}},
	IconGear: {16, []shapePart{
		{closed: true, pts: circlePts(vec2{8, 8}, 4.1)}, {closed: true, pts: circlePts(vec2{8, 8}, 1.4)},
		{pts: []vec2{{8, 3.9}, {8, 1.8}}}, {pts: []vec2{{8, 12.1}, {8, 14.2}}}, {pts: []vec2{{3.9, 8}, {1.8, 8}}}, {pts: []vec2{{12.1, 8}, {14.2, 8}}},
		{pts: []vec2{{5.1, 5.1}, {3.6, 3.6}}}, {pts: []vec2{{10.9, 10.9}, {12.4, 12.4}}}, {pts: []vec2{{5.1, 10.9}, {3.6, 12.4}}}, {pts: []vec2{{10.9, 5.1}, {12.4, 3.6}}},
	}},
	IconChat: {16, []shapePart{{closed: true, pts: []vec2{{2.5, 3}, {13.5, 3}, {14.2, 3.7}, {14.2, 10.3}, {13.5, 11}, {7.8, 11}, {4.8, 13.8}, {4.8, 11}, {2.5, 11}, {1.8, 10.3}, {1.8, 3.7}}}}},
	IconNote: {16, []shapePart{
		{pts: []vec2{{6, 12}, {6, 3.6}, {13, 2.2}, {13, 10.6}}},
		{fill: true, pts: circlePts(vec2{4.3, 12}, 1.9)}, {fill: true, pts: circlePts(vec2{11.3, 10.6}, 1.9)},
	}},
	IconDice: {16, []shapePart{
		{closed: true, pts: []vec2{{3.2, 2.2}, {12.8, 2.2}, {13.8, 3.2}, {13.8, 12.8}, {12.8, 13.8}, {3.2, 13.8}, {2.2, 12.8}, {2.2, 3.2}}},
		{fill: true, pts: circlePts(vec2{5.3, 5.3}, 1.1)}, {fill: true, pts: circlePts(vec2{8, 8}, 1.1)}, {fill: true, pts: circlePts(vec2{10.7, 10.7}, 1.1)},
	}},
	IconLock: {16, []shapePart{
		{closed: true, pts: []vec2{{3.4, 7.2}, {12.6, 7.2}, {12.6, 13.8}, {3.4, 13.8}}},
		{pts: concatPts([]vec2{{5.2, 7.2}}, arcPts(vec2{8, 5}, 2.8, math.Pi, 2*math.Pi), []vec2{{10.8, 7.2}})},
	}},
	// The lock's body, with the shackle raised so its right end hangs free above the body.
	IconUnlock: {16, []shapePart{
		{closed: true, pts: []vec2{{3.4, 7.2}, {12.6, 7.2}, {12.6, 13.8}, {3.4, 13.8}}},
		{pts: concatPts([]vec2{{5.2, 7.2}}, arcPts(vec2{8, 3.6}, 2.8, math.Pi, 2*math.Pi))},
	}},
	IconGlobe: {16, []shapePart{
		{closed: true, pts: circlePts(vec2{8, 8}, 6)}, {pts: []vec2{{2, 8}, {14, 8}}},
		{pts: concatPts(cubicPts(vec2{8, 2}, vec2{4.6, 5}, vec2{4.6, 11}, vec2{8, 14}), cubicPts(vec2{8, 14}, vec2{11.4, 11}, vec2{11.4, 5}, vec2{8, 2}))},
	}},
	IconDisk: {16, []shapePart{
		{closed: true, pts: concatPts(cubicPts(vec2{2.8, 4}, vec2{2.8, 1.6}, vec2{13.2, 1.6}, vec2{13.2, 4}), cubicPts(vec2{13.2, 4}, vec2{13.2, 6.4}, vec2{2.8, 6.4}, vec2{2.8, 4}))},
		{pts: concatPts([]vec2{{2.8, 4}}, cubicPts(vec2{2.8, 12}, vec2{2.8, 14.4}, vec2{13.2, 14.4}, vec2{13.2, 12}), []vec2{{13.2, 4}})},
		{pts: cubicPts(vec2{2.8, 8}, vec2{2.8, 10.4}, vec2{13.2, 10.4}, vec2{13.2, 8})},
	}},
	IconPage: {16, []shapePart{
		{closed: true, pts: []vec2{{3.5, 1.8}, {9.4, 1.8}, {12.5, 4.9}, {12.5, 14.2}, {3.5, 14.2}}},
		{pts: []vec2{{6, 8}, {10, 8}}}, {pts: []vec2{{6, 11}, {10, 11}}},
	}},
	IconPicture: {16, []shapePart{
		{closed: true, pts: []vec2{{1.8, 2.8}, {14.2, 2.8}, {14.2, 13.2}, {1.8, 13.2}}},
		{pts: []vec2{{1.8, 11}, {5.6, 7.2}, {8.6, 10.2}, {10.8, 8}, {14.2, 11.4}}}, {closed: true, pts: circlePts(vec2{10.8, 5.6}, 1)},
	}},
	IconHome: {16, []shapePart{
		{pts: []vec2{{2, 7.5}, {8, 2.5}, {14, 7.5}}},
		{pts: []vec2{{3.8, 6.5}, {3.8, 13.5}, {12.2, 13.5}, {12.2, 6.5}}},
		{pts: []vec2{{6.5, 13.5}, {6.5, 9.5}, {9.5, 9.5}, {9.5, 13.5}}}}},
	IconHammer: {16, []shapePart{
		{closed: true, pts: []vec2{{3, 6.5}, {8, 2}, {11, 5}, {6, 9.5}}},
		{pts: []vec2{{8, 7.5}, {13.5, 13}}}}},
	IconGag: {16, []shapePart{
		{closed: true, pts: []vec2{{2, 6}, {4.5, 6}, {8, 3}, {8, 13}, {4.5, 10}, {2, 10}}},
		{pts: []vec2{{10.5, 6}, {14.5, 10}}}, {pts: []vec2{{14.5, 6}, {10.5, 10}}}}},
	IconRefresh: {16, []shapePart{
		{pts: arcPts(vec2{8, 8}, 5, 0.2, 2*math.Pi-0.9)},
		{pts: []vec2{{13, 1.8}, {13, 5.3}, {9.5, 5.3}}}}},
	IconHelp: {16, []shapePart{
		{closed: true, pts: circlePts(vec2{8, 8}, 6)},
		{pts: concatPts(arcPts(vec2{8, 6.6}, 1.8, math.Pi, 2*math.Pi+0.9), []vec2{{8, 9.3}})},
		{fill: true, pts: circlePts(vec2{8, 11.4}, 0.8)}}},
	IconShare: {16, []shapePart{
		{pts: []vec2{{5, 13}, {5, 3}}}, {pts: []vec2{{2.5, 5.5}, {5, 3}, {7.5, 5.5}}},
		{pts: []vec2{{11, 3}, {11, 13}}}, {pts: []vec2{{8.5, 10.5}, {11, 13}, {13.5, 10.5}}}}},
	IconShieldFull: {16, []shapePart{{fill: true, pts: shieldPts}, {closed: true, pts: shieldPts}}},
	IconStarFull:   {16, []shapePart{{fill: true, pts: starPts}, {closed: true, pts: starPts}}},
	IconChevron:    {10, []shapePart{{pts: []vec2{{2, 3.5}, {5, 6.5}, {8, 3.5}}}}},
	IconMinus:      {14, []shapePart{{pts: []vec2{{2, 7}, {12, 7}}}}},
	IconArrowDown:  {10, []shapePart{{pts: []vec2{{5, 1.5}, {5, 8.5}}}, {pts: []vec2{{2, 5.5}, {5, 8.5}, {8, 5.5}}}}},
}

func concatPts(runs ...[]vec2) []vec2 {
	var out []vec2
	for _, r := range runs {
		out = append(out, r...)
	}
	return out
}

func cubicPts(p0, p1, p2, p3 vec2) []vec2 {
	out := make([]vec2, 0, shapeRoundSteps+1)
	for i := 0; i <= shapeRoundSteps; i++ {
		t := float64(i) / shapeRoundSteps
		u := 1 - t
		a, b, c, d := u*u*u, 3*u*u*t, 3*u*t*t, t*t*t
		out = append(out, vec2{a*p0.x + b*p1.x + c*p2.x + d*p3.x, a*p0.y + b*p1.y + c*p2.y + d*p3.y})
	}
	return out
}

// arcPts walks a circle from angle from to angle to (radians, y down) in shapeRoundSteps steps.
func arcPts(center vec2, r, from, to float64) []vec2 {
	out := make([]vec2, 0, shapeRoundSteps+1)
	for i := 0; i <= shapeRoundSteps; i++ {
		t := from + (to-from)*float64(i)/shapeRoundSteps
		out = append(out, vec2{center.x + r*math.Cos(t), center.y + r*math.Sin(t)})
	}
	return out
}

func circlePts(center vec2, r float64) []vec2 {
	return arcPts(center, r, 0, 2*math.Pi)[:shapeRoundSteps]
}

// polygon adds a closed outline to z in a fixed winding, so overlapping pieces add up instead of cancelling.
func polygon(z *vector.Rasterizer, pts []vec2) {
	const polygonMinPts = 3
	if len(pts) < polygonMinPts {
		return
	}
	area := 0.0
	for i := range pts {
		j := (i + 1) % len(pts)
		area += pts[i].x*pts[j].y - pts[j].x*pts[i].y
	}
	order := func(i int) vec2 { return pts[i] }
	if area < 0 {
		order = func(i int) vec2 { return pts[len(pts)-1-i] }
	}
	p := order(0)
	z.MoveTo(float32(p.x), float32(p.y))
	for i := 1; i < len(pts); i++ {
		p = order(i)
		z.LineTo(float32(p.x), float32(p.y))
	}
	z.ClosePath()
}

// stroke adds a line of width w through pts: a quad per segment and a round joint at every point.
func stroke(z *vector.Rasterizer, pts []vec2, closed bool, w float64) {
	half := w / 2
	n := len(pts)
	segs := n - 1
	if closed {
		segs = n
	}
	for i := 0; i < segs; i++ {
		a, b := pts[i], pts[(i+1)%n]
		dx, dy := b.x-a.x, b.y-a.y
		l := math.Hypot(dx, dy)
		if l == 0 {
			continue
		}
		nx, ny := -dy/l*half, dx/l*half
		polygon(z, []vec2{{a.x + nx, a.y + ny}, {b.x + nx, b.y + ny}, {b.x - nx, b.y - ny}, {a.x - nx, a.y - ny}})
	}
	for _, p := range pts {
		polygon(z, circlePts(p, half))
	}
}

// maskTexture uploads z's coverage as a white texture whose alpha is the mask, with linear filtering.
func (dr *Draw) maskTexture(z *vector.Rasterizer, size int) *sdl.Texture {
	alpha := image.NewAlpha(image.Rect(0, 0, size, size))
	z.Draw(alpha, alpha.Bounds(), image.Opaque, image.Point{})
	return dr.alphaTexture(alpha)
}

func (dr *Draw) alphaTexture(alpha *image.Alpha) *sdl.Texture {
	size := alpha.Bounds().Dx()
	pix := make([]byte, size*size*shapeBytesPerPixel)
	for i, a := range alpha.Pix {
		// ABGR8888 is R, G, B, A in memory: white, with the mask as alpha.
		o := i * shapeBytesPerPixel
		pix[o], pix[o+1], pix[o+2], pix[o+3] = shapeOpaque, shapeOpaque, shapeOpaque, a
	}
	tex, err := dr.ren.CreateTexture(uint32(sdl.PIXELFORMAT_ABGR8888), sdl.TEXTUREACCESS_STATIC, int32(size), int32(size))
	if err != nil {
		return nil
	}
	if tex.Update(nil, unsafe.Pointer(&pix[0]), size*shapeBytesPerPixel) != nil {
		_ = tex.Destroy()
		return nil
	}
	_ = tex.SetBlendMode(sdl.BLENDMODE_BLEND)
	_ = tex.SetScaleMode(sdl.ScaleModeLinear)
	return tex
}

// shapeDisc is the disc mask, built on first use.
func (dr *Draw) shapeDisc() *sdl.Texture {
	if dr.discTex == nil && dr.ren != nil {
		z := vector.NewRasterizer(shapeDiscPx, shapeDiscPx)
		pts := make([]vec2, shapeDiscSteps)
		for i := range pts {
			t := 2 * math.Pi * float64(i) / shapeDiscSteps
			pts[i] = vec2{shapeDiscPx/2 + shapeDiscPx/2*math.Cos(t), shapeDiscPx/2 + shapeDiscPx/2*math.Sin(t)}
		}
		polygon(z, pts)
		dr.discTex = dr.maskTexture(z, shapeDiscPx)
	}
	return dr.discTex
}

// shapeIconTex is icon k's mask, built on first use.
func (dr *Draw) shapeIconTex(k Icon) *sdl.Texture {
	if k < 0 || k >= IconCount || dr.ren == nil {
		return nil
	}
	if dr.iconTex[k] == nil {
		ic := shapeIcons[k]
		scale := shapeIconPx / ic.vb
		z := vector.NewRasterizer(shapeIconPx, shapeIconPx)
		for _, part := range ic.parts {
			pts := make([]vec2, len(part.pts))
			for i, p := range part.pts {
				pts[i] = vec2{p.x * scale, p.y * scale}
			}
			if part.fill {
				polygon(z, pts)
			} else {
				stroke(z, pts, part.closed, shapeStroke*scale)
			}
		}
		dr.iconTex[k] = dr.maskTexture(z, shapeIconPx)
	}
	return dr.iconTex[k]
}

// tinted copies tex (or its src part, when part) into dst, coloured col. The scratch rects keep the cgo pointers off
// the heap.
func (dr *Draw) tinted(tex *sdl.Texture, src sdl.Rect, part bool, dst sdl.Rect, col sdl.Color) {
	if tex == nil || dst.W <= 0 || dst.H <= 0 {
		return
	}
	if !dr.device {
		col = dr.fade(col)
	}
	_ = tex.SetColorMod(col.R, col.G, col.B)
	_ = tex.SetAlphaMod(col.A)
	dr.cgoRect = dst
	if !part {
		dr.copy(tex, nil, &dr.cgoRect)
		return
	}
	dr.cgoSrc = src
	dr.copy(tex, &dr.cgoSrc, &dr.cgoRect)
}

// Icon draws line icon k in r, coloured col.
func (dr *Draw) Icon(k Icon, r sdl.Rect, col sdl.Color) {
	dr.tinted(dr.shapeIconTex(k), sdl.Rect{}, false, r, col)
}

// Draw.FillRound fills r with corners of radius rad; a radius over half the short side makes a pill.
func (dr *Draw) FillRound(r sdl.Rect, rad int32, col sdl.Color) {
	rad = min(rad, r.W/2, r.H/2)
	disc := dr.shapeDisc()
	if rad <= 0 || disc == nil {
		dr.Fill(r, col)
		return
	}
	const q = shapeDiscPx / 2
	dr.tinted(disc, sdl.Rect{X: 0, Y: 0, W: q, H: q}, true, sdl.Rect{X: r.X, Y: r.Y, W: rad, H: rad}, col)
	dr.tinted(disc, sdl.Rect{X: q, Y: 0, W: q, H: q}, true, sdl.Rect{X: r.X + r.W - rad, Y: r.Y, W: rad, H: rad}, col)
	dr.tinted(disc, sdl.Rect{X: 0, Y: q, W: q, H: q}, true, sdl.Rect{X: r.X, Y: r.Y + r.H - rad, W: rad, H: rad}, col)
	dr.tinted(disc, sdl.Rect{X: q, Y: q, W: q, H: q}, true, sdl.Rect{X: r.X + r.W - rad, Y: r.Y + r.H - rad, W: rad, H: rad}, col)
	dr.Fill(sdl.Rect{X: r.X + rad, Y: r.Y, W: r.W - 2*rad, H: rad}, col)
	dr.Fill(sdl.Rect{X: r.X, Y: r.Y + rad, W: r.W, H: r.H - 2*rad}, col)
	dr.Fill(sdl.Rect{X: r.X + rad, Y: r.Y + r.H - rad, W: r.W - 2*rad, H: rad}, col)
}

const roundRingCacheSize = 8

type roundRingKey struct {
	radius, thickness int32
}

// Draw.RoundRect fills r rounded with an outline thick wide in border; a zero-alpha border draws none.
// A zero-alpha fill leaves the interior untouched, so the outline is a ring.
func (dr *Draw) RoundRect(r sdl.Rect, rad, thick int32, fill, border sdl.Color) {
	if border.A == 0 || thick <= 0 {
		if fill.A != 0 {
			dr.FillRound(r, rad, fill)
		}
		return
	}
	if fill.A == 0 {
		dr.strokeRound(r, rad, thick, border)
		return
	}
	dr.FillRound(r, rad, border)
	dr.FillRound(sdl.Rect{X: r.X + thick, Y: r.Y + thick, W: r.W - 2*thick, H: r.H - 2*thick}, max(rad-thick, 0), fill)
}

func (dr *Draw) strokeRound(r sdl.Rect, rad, thick int32, col sdl.Color) {
	rad = min(rad, r.W/2, r.H/2)
	thick = min(thick, r.W/2, r.H/2)
	if rad <= 0 || dr.ren == nil {
		dr.fillBorderRects(r, thick, col)
		return
	}
	ring := dr.roundRing(rad, thick)
	if ring == nil {
		dr.fillBorderRects(r, thick, col)
		return
	}
	const q = shapeDiscPx / 2
	dr.tinted(ring, sdl.Rect{X: 0, Y: 0, W: q, H: q}, true, sdl.Rect{X: r.X, Y: r.Y, W: rad, H: rad}, col)
	dr.tinted(ring, sdl.Rect{X: q, Y: 0, W: q, H: q}, true, sdl.Rect{X: r.X + r.W - rad, Y: r.Y, W: rad, H: rad}, col)
	dr.tinted(ring, sdl.Rect{X: 0, Y: q, W: q, H: q}, true, sdl.Rect{X: r.X, Y: r.Y + r.H - rad, W: rad, H: rad}, col)
	dr.tinted(ring, sdl.Rect{X: q, Y: q, W: q, H: q}, true, sdl.Rect{X: r.X + r.W - rad, Y: r.Y + r.H - rad, W: rad, H: rad}, col)
	dr.Fill(sdl.Rect{X: r.X + rad, Y: r.Y, W: r.W - 2*rad, H: thick}, col)
	dr.Fill(sdl.Rect{X: r.X + rad, Y: r.Y + r.H - thick, W: r.W - 2*rad, H: thick}, col)
	dr.Fill(sdl.Rect{X: r.X, Y: r.Y + rad, W: thick, H: r.H - 2*rad}, col)
	dr.Fill(sdl.Rect{X: r.X + r.W - thick, Y: r.Y + rad, W: thick, H: r.H - 2*rad}, col)
}

func (dr *Draw) fillBorderRects(r sdl.Rect, thick int32, col sdl.Color) {
	dr.Fill(sdl.Rect{X: r.X, Y: r.Y, W: r.W, H: thick}, col)
	dr.Fill(sdl.Rect{X: r.X, Y: r.Y + r.H - thick, W: r.W, H: thick}, col)
	dr.Fill(sdl.Rect{X: r.X, Y: r.Y + thick, W: thick, H: r.H - 2*thick}, col)
	dr.Fill(sdl.Rect{X: r.X + r.W - thick, Y: r.Y + thick, W: thick, H: r.H - 2*thick}, col)
}

func (dr *Draw) roundRing(rad, thick int32) *sdl.Texture {
	key := roundRingKey{radius: rad, thickness: thick}
	for index, candidate := range dr.ringKeys {
		if candidate == key {
			return dr.ringTex[index]
		}
	}
	index := dr.ringNext
	dr.ringNext = (dr.ringNext + 1) % len(dr.ringTex)
	if dr.ringTex[index] != nil {
		_ = dr.ringTex[index].Destroy()
	}
	dr.ringKeys[index] = key
	dr.ringTex[index] = dr.makeRoundRing(rad, thick)
	return dr.ringTex[index]
}

func (dr *Draw) makeRoundRing(rad, thick int32) *sdl.Texture {
	alpha := image.NewAlpha(image.Rect(0, 0, shapeDiscPx, shapeDiscPx))
	outerRadius := float64(shapeDiscPx) / 2
	innerRadius := outerRadius * float64(max(rad-thick, 0)) / float64(rad)
	centre := outerRadius
	for y := 0; y < shapeDiscPx; y++ {
		for x := 0; x < shapeDiscPx; x++ {
			dx := float64(x) + pixelCentre - centre
			dy := float64(y) + pixelCentre - centre
			distance := math.Hypot(dx, dy)
			outer := value.Clamp(outerRadius+pixelCentre-distance, 0, 1)
			inner := value.Clamp(innerRadius+pixelCentre-distance, 0, 1)
			alpha.Pix[y*alpha.Stride+x] = uint8((outer - inner) * shapeOpaque)
		}
	}
	return dr.alphaTexture(alpha)
}

// Check / Draw.CrossMark draw a tick / cross as strokes because the embedded font lacks the glyphs.
func (dr *Draw) Check(x, y, s int32, col sdl.Color) {
	_ = dr.ren.SetDrawColor(col.R, col.G, col.B, col.A)
	// The tick's three points, in percent of s.
	const ax0, ay0, bx0, by0, cx0, cy0 = 15, 55, 40, 80, 85, 20
	ax, ay := x+s*ax0/percent, y+s*ay0/percent
	bx, by := x+s*bx0/percent, y+s*by0/percent
	cx, cy := x+s*cx0/percent, y+s*cy0/percent
	for d := int32(0); d < strokePasses; d++ { // a few offset passes = a readable stroke width
		_ = dr.ren.DrawLine(ax, ay+d, bx, by+d)
		_ = dr.ren.DrawLine(bx, by+d, cx, cy+d)
	}
}

func (dr *Draw) CrossMark(x, y, s int32, col sdl.Color) {
	_ = dr.ren.SetDrawColor(col.R, col.G, col.B, col.A)
	// The cross spans lo..hi percent of s on both axes.
	const lo, hi = 20, 80
	x0, y0, x1, y1 := x+s*lo/percent, y+s*lo/percent, x+s*hi/percent, y+s*hi/percent
	for d := int32(0); d < strokePasses; d++ {
		_ = dr.ren.DrawLine(x0, y0+d, x1, y1+d)
		_ = dr.ren.DrawLine(x1, y0+d, x0, y1+d)
	}
}

// strokePasses is how many one-pixel offset passes draw a tick or cross: a readable stroke width.
const strokePasses = 3

// PointIn is a raw hit test that ignores layer blocking.
func PointIn(x, y int32, r sdl.Rect) bool {
	return x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H
}

// UnionRect is the smallest rect covering both; a zero-area rect contributes nothing.
func UnionRect(a, b sdl.Rect) sdl.Rect {
	if a.W <= 0 || a.H <= 0 {
		return b
	}
	if b.W <= 0 || b.H <= 0 {
		return a
	}
	x0, y0 := min(a.X, b.X), min(a.Y, b.Y)
	x1, y1 := max(a.X+a.W, b.X+b.W), max(a.Y+a.H, b.Y+b.H)
	return sdl.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}
