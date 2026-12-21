package ui

import (
	"math"
	"math/rand"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
)

const (
	maxRoamingMayos     = 24
	roamerSize          = 72.0
	roamerMinSpeed      = 140.0
	roamerSpeedRange    = 220.0
	roamerMaxSpin       = 240.0
	roamerDtCap         = 60 * time.Millisecond
	roamerSpinFactor    = 2
	mascotPercent       = 100
	mascotScaleFallback = 1
)

type mayoRoamer struct {
	x, y   float64
	vx, vy float64
	angle  float64
	spin   float64
}

// mascotElement owns the loose Mayos. Positions are logical screen coordinates; the theme owns only its box.
type mascotElement struct {
	app       *App
	images    uikit.ImageSource
	themeName string
	now       func() render.PresentedTime
	random    func() float64
	roamers   []mayoRoamer
	lastAt    render.PresentedTime
	ready     bool // may request a frame; Draw clears it when the image or box is unavailable
}

func newMascotElement(app *App, images uikit.ImageSource, themeName string, now func() render.PresentedTime) *mascotElement {
	if now == nil {
		now = func() render.PresentedTime { return render.PresentedTime(time.Now()) }
	}
	return &mascotElement{
		app: app, images: images, themeName: themeName, now: now, random: rand.Float64,
		roamers: make([]mayoRoamer, 0, maxRoamingMayos),
	}
}

func (m *mascotElement) Measure(uikit.ElementAttrs, layout.Rect) (float32, float32) { return 0, 0 }
func (m *mascotElement) Input(*uikit.ElementInput, sdl.FRect, uikit.ElementAttrs) bool {
	return false
}

func (m *mascotElement) NextDue(now time.Time) (time.Time, bool) {
	if m == nil || !m.active() || !m.ready {
		return time.Time{}, false
	}
	return now, true
}

func (m *mascotElement) active() bool { return m != nil && len(m.roamers) != 0 }

func (m *mascotElement) clear() {
	if m == nil {
		return
	}
	m.roamers = m.roamers[:0]
	m.lastAt = render.PresentedTime{}
	m.ready = false
}

func (m *mascotElement) spawn(from sdl.Rect) {
	if m == nil {
		return
	}
	angle := m.random() * mayoFullTurn
	speed := roamerMinSpeed + m.random()*roamerSpeedRange
	roamer := mayoRoamer{
		x:    float64(from.X) + (float64(from.W)-roamerSize)/2,
		y:    float64(from.Y) + (float64(from.H)-roamerSize)/2,
		vx:   math.Cos(angle) * speed,
		vy:   math.Sin(angle) * speed,
		spin: (m.random()*roamerSpinFactor - 1) * roamerMaxSpin,
	}
	if len(m.roamers) == 0 {
		m.lastAt = m.now()
		m.ready = m.images != nil // one wake to try the image; a missing page clears this in Draw
	}
	if len(m.roamers) >= maxRoamingMayos {
		copy(m.roamers, m.roamers[1:])
		m.roamers[len(m.roamers)-1] = roamer
		return
	}
	m.roamers = append(m.roamers, roamer)
}

func mascotScale(c *uikit.Ctx) float64 {
	if c == nil || c.Scale == nil {
		return mascotScaleFallback
	}
	scale := float64(c.Scale.RenderPct()) / mascotPercent * float64(c.Scale.Device())
	if scale <= 0 {
		return mascotScaleFallback
	}
	return scale
}

func mascotBox(r sdl.FRect, scale float64) layout.Rect {
	return layout.Rect{
		X: float32(float64(r.X) / scale), Y: float32(float64(r.Y) / scale),
		W: float32(float64(r.W) / scale), H: float32(float64(r.H) / scale),
	}
}

func mascotRoamerSize(box layout.Rect) float64 {
	return math.Min(roamerSize, math.Min(float64(box.W), float64(box.H)))
}

func (m *mascotElement) advance(r sdl.FRect, now render.PresentedTime, scale float64) {
	box := mascotBox(r, scale)
	dt := time.Duration(0)
	if !m.lastAt.IsZero() {
		dt = now.Sub(m.lastAt)
	}
	if dt < 0 {
		dt = 0
	}
	if dt > roamerDtCap {
		dt = roamerDtCap
	}
	m.lastAt = now
	seconds := dt.Seconds()
	size := mascotRoamerSize(box)
	for index := range m.roamers {
		roamer := &m.roamers[index]
		roamer.x += roamer.vx * seconds
		roamer.y += roamer.vy * seconds
		roamer.angle += roamer.spin * seconds
		if box.W <= 0 || box.H <= 0 || size <= 0 {
			roamer.x, roamer.y = float64(box.X), float64(box.Y)
			continue
		}
		maxX := float64(box.X+box.W) - size
		maxY := float64(box.Y+box.H) - size
		if roamer.x < float64(box.X) {
			roamer.x, roamer.vx = float64(box.X), math.Abs(roamer.vx)
		} else if roamer.x > maxX {
			roamer.x, roamer.vx = maxX, -math.Abs(roamer.vx)
		}
		if roamer.y < float64(box.Y) {
			roamer.y, roamer.vy = float64(box.Y), math.Abs(roamer.vy)
		} else if roamer.y > maxY {
			roamer.y, roamer.vy = maxY, -math.Abs(roamer.vy)
		}
	}
}

func mascotClipRect(r sdl.FRect) sdl.Rect {
	x0 := int32(math.Floor(float64(r.X)))
	y0 := int32(math.Floor(float64(r.Y)))
	x1 := int32(math.Ceil(float64(r.X + r.W)))
	y1 := int32(math.Ceil(float64(r.Y + r.H)))
	return sdl.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

func (m *mascotElement) Draw(c *uikit.Ctx, r sdl.FRect, _ uikit.ElementAttrs) {
	if m == nil || c == nil || c.Draw == nil {
		return
	}
	now := m.now()
	m.ready = false
	if !m.active() {
		m.lastAt = now
		return
	}
	if m.images == nil {
		m.lastAt = now
		return
	}
	page := m.images.Page(uikit.PaintImage{Key: uikit.ThemeImageKey(m.themeName, mayoImagePath)})
	if page == nil || len(page.Frames) == 0 || page.Frames[0] == nil {
		m.lastAt = now
		return
	}
	scale := mascotScale(c)
	m.advance(r, now, scale)
	box := mascotBox(r, scale)
	size := mascotRoamerSize(box)
	if size <= 0 {
		return
	}
	m.ready = true
	clip := c.Draw.PushClip(mascotClipRect(r))
	defer c.Draw.PopClip(clip)
	for index := range m.roamers {
		roamer := &m.roamers[index]
		dst := sdl.Rect{
			X: int32(r.X + float32((roamer.x-float64(box.X))*scale)),
			Y: int32(r.Y + float32((roamer.y-float64(box.Y))*scale)),
			W: int32(size * scale), H: int32(size * scale),
		}
		c.Draw.TextureRotated(page.Frames[0], dst, roamer.angle)
	}
	if m.app != nil {
		m.app.NoteAnimating()
	}
}
