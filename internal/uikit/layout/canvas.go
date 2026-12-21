package layout

import (
	"iter"
	"maps"
	"math"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	percentDivisor     = 100
	canvasMinAvailable = 1
	canvasNativeMax    = 1.0
	canvasFontWeight   = 400
)

// PixelRect is a window-space box in whole pixels. It is an alias so the SDL rectangle type, with the same fields,
// takes it without a conversion.
type PixelRect = struct{ X, Y, W, H int32 }

// FitMode is how a design canvas is placed in a window.
type FitMode uint8

const (
	// FitStretch fills each axis on its own.
	FitStretch FitMode = iota
	// FitLetterbox scales both axes by the smaller factor, with bars.
	FitLetterbox
	// FitCrop scales both axes by the larger factor and overflows.
	FitCrop
	// FitCustom is the letterbox scale times a zoom, panned by a window fraction.
	FitCustom
	// FitNative never scales up: stock AO2 pixels, shrunk only to fit.
	FitNative
)

// Frame is where a canvas goes: the window, the band reserved above it, and the fit.
type Frame struct {
	W, H int32
	// Top is the height of the band above the canvas that no box may cover.
	Top  int32
	Fit  FitMode
	Zoom int
	// PanX and PanY are window percentages, used by FitCustom.
	PanX, PanY int
}

// CanvasBox is one box of a design canvas, in design pixels.
type CanvasBox struct {
	Key  string
	Rect PixelRect
	// Relative boxes are scaled only: their owner places them inside a parent box.
	Relative bool
}

// CanvasSpec is the design a Canvas lays out.
type CanvasSpec struct {
	DesignW, DesignH int32
	Boxes            []CanvasBox
	// KeepInside shifts window boxes into the canvas and hides the ones that miss it.
	KeepInside bool
	// MinPx hides window boxes scaled smaller than this on either side.
	MinPx int32
}

// Canvas lays a design-space canvas (absolute positions in design pixels, as AO2
// theme INIs declare them) into a window. The layout tree owns the design boxes;
// the one projection to window pixels happens in Build.
type Canvas struct {
	Valid            bool
	DesignW, DesignH int32
	ScaleX, ScaleY   float64
	// Area is the scaled canvas in the window.
	Area PixelRect
	// Clip is Area limited to the window below the band.
	Clip PixelRect

	// Frame is the window box the canvas was built for.
	Frame  Frame
	tree   Tree
	styles []style.Computed
	boxes  []CanvasBox
	placed map[string]PixelRect

	window     Tree
	winStyles  []style.Computed
	winBoxes   []WindowBox
	winDynamic bool
	winParent  []int32
	winOut     []PixelRect
	winShift   []bool
	winPrev    []PixelRect
}

// ClampMode is how a window box is held inside its parent.
type ClampMode uint8

const (
	// ClampNone leaves the box where it is laid out.
	ClampNone ClampMode = iota
	// ClampShift moves the box inside its parent and never resizes or hides it.
	ClampShift
	// ClampFit shrinks the box if larger and moves it inside its parent; a box that misses the parent stays put.
	ClampFit
)

// WindowBox is a box in window pixels: client chrome and re-homed widgets that are not part of the design. Window
// boxes are laid out after the design, in a tree rooted at the window.
type WindowBox struct {
	Key string
	// Parent is the key of another window box this one sits in; empty means the window.
	Parent string
	// Internal boxes only parent others and are not published.
	Internal bool
	// Rect is the offset in the parent and the size, in pixels. A Measure replaces the size.
	Rect PixelRect
	// Measure is the content size, asked again on every Refresh. A zero size hides the box.
	Measure func() (w, h int32)
	// Origin is the offset in the parent for a measured size, asked again on every Refresh. Shift holds the box
	// inside its parent (ClampShift) for that answer.
	Origin func(w, h int32) (x, y int32, shift bool)
	Clamp  ClampMode
}

type nullMeasurer struct{}

func (nullMeasurer) Measure(style.FontKey, string, float32) (w, h float32) { return 0, 0 }
func (nullMeasurer) MinContent(style.FontKey, string) float32              { return 0 }
func (nullMeasurer) LineHeight(style.FontKey) float32                      { return 0 }

// Current reports whether the canvas was built for frame.
func (c *Canvas) Current(frame Frame) bool { return c.Valid && c.Frame == frame }

// Invalidate makes the next Current report false.
func (c *Canvas) Invalidate() { c.Valid = false }

// Rect is a usable window box: absent when the design hid it or it is empty.
func (c *Canvas) Rect(key string) (PixelRect, bool) {
	r, ok := c.placed[key]
	if !ok || r.W <= 0 || r.H <= 0 {
		return PixelRect{}, false
	}
	return r, true
}

// At is the placed box, or the zero rect when there is none.
func (c *Canvas) At(key string) PixelRect { return c.placed[key] }

// Boxes yields every placed box, in no order.
func (c *Canvas) Boxes() iter.Seq2[string, PixelRect] { return maps.All(c.placed) }

// Len is the number of placed boxes.
func (c *Canvas) Len() int { return len(c.placed) }

// Raw is the placed box without the usable check.
func (c *Canvas) Raw(key string) (PixelRect, bool) {
	r, ok := c.placed[key]
	return r, ok
}

// Design is a box's rect in design pixels.
func (c *Canvas) Design(key string) (PixelRect, bool) {
	for _, b := range c.boxes {
		if b.Key == key {
			return b.Rect, true
		}
	}
	return PixelRect{}, false
}

// Build fits the canvas into frame, lays the design boxes out and projects them to window pixels.
func (c *Canvas) Build(spec CanvasSpec, frame Frame) {
	*c = Canvas{Frame: frame, DesignW: spec.DesignW, DesignH: spec.DesignH, boxes: spec.Boxes}
	c.fit(frame)
	c.layoutDesign()
	c.project(spec, frame)
	c.Valid = true
}

func (c *Canvas) fit(frame Frame) {
	availH := max(frame.H-frame.Top, canvasMinAvailable)
	sx := float64(frame.W) / float64(c.DesignW)
	sy := float64(availH) / float64(c.DesignH)
	switch frame.Fit {
	case FitNative:
		s := math.Min(canvasNativeMax, math.Min(sx, sy))
		c.ScaleX, c.ScaleY = s, s
	case FitStretch:
		c.ScaleX, c.ScaleY = sx, sy
	case FitCrop:
		s := math.Max(sx, sy)
		c.ScaleX, c.ScaleY = s, s
	case FitCustom:
		s := math.Min(sx, sy) * float64(frame.Zoom) / percentDivisor
		c.ScaleX, c.ScaleY = s, s
	case FitLetterbox:
		s := math.Min(sx, sy)
		c.ScaleX, c.ScaleY = s, s
	}
	c.Area.W = int32(float64(c.DesignW) * c.ScaleX)
	c.Area.H = int32(float64(c.DesignH) * c.ScaleY)
	c.Area.X = (frame.W - c.Area.W) / 2
	c.Area.Y = frame.Top + (availH-c.Area.H)/2
	if frame.Fit == FitCustom {
		c.Area.X += int32(frame.PanX) * frame.W / percentDivisor
		c.Area.Y += int32(frame.PanY) * availH / percentDivisor
	}
	c.Clip = c.Area
	if c.Clip.Y < frame.Top {
		c.Clip.H -= frame.Top - c.Clip.Y
		c.Clip.Y = frame.Top
	}
	if c.Clip.X < 0 {
		c.Clip.W += c.Clip.X
		c.Clip.X = 0
	}
	if over := c.Clip.X + c.Clip.W - frame.W; over > 0 {
		c.Clip.W -= over
	}
	if over := c.Clip.Y + c.Clip.H - frame.H; over > 0 {
		c.Clip.H -= over
	}
	c.Clip.W = max(c.Clip.W, 0)
	c.Clip.H = max(c.Clip.H, 0)
}

func canvasStyle() style.Computed {
	s := style.Computed{
		Width:      style.Length{Unit: style.Auto},
		Height:     style.Length{Unit: style.Auto},
		MaxW:       style.Length{Unit: style.Auto},
		MaxH:       style.Length{Unit: style.Auto},
		Flex:       style.FlexStyle{Shrink: 1, Basis: style.Length{Unit: style.Auto}, Align: style.AlignStretch, AlignSelf: style.AlignAuto},
		LineHeight: style.Length{Unit: style.Auto},
		Grid:       style.GridStyle{AutoRows: style.Length{Unit: style.Auto}, AutoColumns: style.Length{Unit: style.Auto}},
		Opacity:    1,
		Scale:      [2]float32{1, 1},
		Font:       style.FontKey{Family: "sans-serif", Size: defaultRootFontSize, Weight: canvasFontWeight},
	}
	for side := range s.Inset {
		s.Inset[side] = style.Length{Unit: style.Auto}
	}
	return s
}

func (c *Canvas) layoutDesign() {
	c.styles = make([]style.Computed, 1+len(c.boxes))
	c.styles[0] = canvasStyle()
	c.styles[0].Width = style.Length{Value: float32(c.DesignW), Unit: style.Px}
	c.styles[0].Height = style.Length{Value: float32(c.DesignH), Unit: style.Px}
	kids := make([]int32, len(c.boxes))
	for i, b := range c.boxes {
		s := canvasStyle()
		s.Position = style.PositionAbsolute
		s.Inset[leftSide] = style.Length{Value: float32(b.Rect.X), Unit: style.Px}
		s.Inset[topSide] = style.Length{Value: float32(b.Rect.Y), Unit: style.Px}
		s.Width = style.Length{Value: float32(max(b.Rect.W, 0)), Unit: style.Px}
		s.Height = style.Length{Value: float32(max(b.Rect.H, 0)), Unit: style.Px}
		c.styles[1+i] = s
		kids[i] = int32(1 + i)
	}
	c.tree.Boxes = make([]Box, 1+len(c.boxes))
	c.tree.Boxes[0] = Box{Style: &c.styles[0], Kids: kids}
	for i := range c.boxes {
		c.tree.Boxes[1+i] = Box{Style: &c.styles[1+i]}
	}
	Layout(&c.tree, Rect{W: float32(c.DesignW), H: float32(c.DesignH)}, nullMeasurer{}, nil)
}

func (c *Canvas) project(spec CanvasSpec, frame Frame) {
	c.placed = make(map[string]PixelRect, len(c.boxes))
	bounds := c.Area
	if bounds.Y < frame.Top {
		bounds.H -= frame.Top - bounds.Y
		bounds.Y = frame.Top
	}
	for i, b := range c.boxes {
		if b.Rect.X > c.DesignW || b.Rect.Y > c.DesignH {
			continue
		}
		out := c.tree.Boxes[1+i].Out
		r := PixelRect{
			X: int32(float64(out.X) * c.ScaleX), Y: int32(float64(out.Y) * c.ScaleY),
			W: int32(float64(out.W) * c.ScaleX), H: int32(float64(out.H) * c.ScaleY),
		}
		if b.Relative {
			c.placed[b.Key] = r
			continue
		}
		r.X += c.Area.X
		r.Y += c.Area.Y
		if spec.KeepInside {
			var ok bool
			if r, ok = keepInside(r, bounds); !ok {
				continue
			}
		}
		if r.W < spec.MinPx || r.H < spec.MinPx {
			continue
		}
		c.placed[b.Key] = r
	}
}

// keepInside shifts r inside bounds, shrinking only when r is larger; false when r never touched bounds.
func keepInside(r, bounds PixelRect) (PixelRect, bool) {
	if r.W <= 0 || r.H <= 0 || bounds.W <= 0 || bounds.H <= 0 ||
		r.X >= bounds.X+bounds.W || r.X+r.W <= bounds.X || r.Y >= bounds.Y+bounds.H || r.Y+r.H <= bounds.Y {
		return PixelRect{}, false
	}
	r.W = min(r.W, bounds.W)
	r.H = min(r.H, bounds.H)
	r.X = max(r.X, bounds.X)
	r.Y = max(r.Y, bounds.Y)
	if r.X+r.W > bounds.X+bounds.W {
		r.X = bounds.X + bounds.W - r.W
	}
	if r.Y+r.H > bounds.Y+bounds.H {
		r.Y = bounds.Y + bounds.H - r.H
	}
	return r, true
}

// LayoutWindow lays window boxes out under the window and publishes them, replacing design boxes of the same key.
// A parent comes before its children.
func (c *Canvas) LayoutWindow(boxes []WindowBox) {
	c.winBoxes = boxes
	c.winDynamic = false
	c.winStyles = make([]style.Computed, 1+len(boxes))
	c.winStyles[0] = canvasStyle()
	c.winStyles[0].Width = style.Length{Value: float32(c.Frame.W), Unit: style.Px}
	c.winStyles[0].Height = style.Length{Value: float32(c.Frame.H), Unit: style.Px}
	c.window.Boxes = make([]Box, 1+len(boxes))
	c.window.Boxes[0] = Box{Style: &c.winStyles[0]}
	index := make(map[string]int32, len(boxes))
	c.winParent = make([]int32, len(boxes))
	c.winOut = make([]PixelRect, len(boxes))
	c.winShift = make([]bool, len(boxes))
	c.winPrev = make([]PixelRect, len(boxes))
	for i, b := range boxes {
		s := canvasStyle()
		s.Position = style.PositionAbsolute
		s.Inset[leftSide] = style.Length{Value: float32(b.Rect.X), Unit: style.Px}
		s.Inset[topSide] = style.Length{Value: float32(b.Rect.Y), Unit: style.Px}
		if b.Measure == nil {
			s.Width = style.Length{Value: float32(max(b.Rect.W, 0)), Unit: style.Px}
			s.Height = style.Length{Value: float32(max(b.Rect.H, 0)), Unit: style.Px}
		} else {
			c.winDynamic = true
		}
		c.winStyles[1+i] = s
		box := Box{Style: &c.winStyles[1+i]}
		if b.Measure != nil {
			measure := b.Measure
			box.Measure = func(Rect) (float32, float32) {
				w, h := measure()
				return float32(w), float32(h)
			}
		}
		c.window.Boxes[1+i] = box
		if b.Origin != nil {
			c.winDynamic = true
		}
		parent := int32(0)
		if p, ok := index[b.Parent]; ok && b.Parent != "" {
			parent = p
		}
		c.winParent[i] = parent - 1
		c.window.Boxes[parent].Kids = append(c.window.Boxes[parent].Kids, int32(1+i))
		index[b.Key] = int32(1 + i)
	}
	c.publishWindow()
}

// Refresh asks every measured window box again and reports whether any published box moved or resized.
func (c *Canvas) Refresh() bool {
	if !c.Valid || !c.winDynamic {
		return false
	}
	copy(c.winPrev, c.winOut)
	c.publishWindow()
	for i, b := range c.winBoxes {
		if (b.Measure != nil || b.Origin != nil) && c.winPrev[i] != c.winOut[i] {
			return true
		}
	}
	return false
}

func clampTo(v, lo, hi int32) int32 {
	if hi < lo || v < lo {
		return lo
	}
	return min(v, hi)
}

func (c *Canvas) publishWindow() {
	viewport := Rect{W: float32(c.Frame.W), H: float32(c.Frame.H)}
	for i, b := range c.winBoxes {
		if b.Measure != nil {
			s := &c.winStyles[1+i]
			s.Width, s.Height = style.Length{Unit: style.Auto}, style.Length{Unit: style.Auto}
			s.Inset[leftSide] = style.Length{Value: float32(b.Rect.X), Unit: style.Px}
			s.Inset[topSide] = style.Length{Value: float32(b.Rect.Y), Unit: style.Px}
		}
	}
	Layout(&c.window, viewport, nullMeasurer{}, nil)
	moved := false
	for i, b := range c.winBoxes {
		if b.Origin == nil {
			continue
		}
		out := c.window.Boxes[1+i].Out
		x, y, shift := b.Origin(int32(out.W), int32(out.H))
		c.winShift[i] = shift
		s := &c.winStyles[1+i]
		s.Inset[leftSide] = style.Length{Value: float32(x), Unit: style.Px}
		s.Inset[topSide] = style.Length{Value: float32(y), Unit: style.Px}
		// The measured size is fixed for the second pass: a far offset would otherwise leave no room to shrink-to-fit.
		s.Width = style.Length{Value: out.W, Unit: style.Px}
		s.Height = style.Length{Value: out.H, Unit: style.Px}
		moved = true
	}
	if moved {
		Layout(&c.window, viewport, nullMeasurer{}, nil)
	}
	if c.placed == nil {
		c.placed = make(map[string]PixelRect, len(c.winBoxes))
	}
	for i, b := range c.winBoxes {
		out := c.window.Boxes[1+i].Out
		r := PixelRect{X: int32(out.X), Y: int32(out.Y), W: int32(out.W), H: int32(out.H)}
		parent := PixelRect{W: c.Frame.W, H: c.Frame.H}
		if p := c.winParent[i]; p >= 0 {
			parent = c.winOut[p]
		}
		mode := b.Clamp
		if b.Origin != nil && c.winShift[i] {
			mode = ClampShift
		}
		switch mode {
		case ClampShift:
			r.X = clampTo(r.X, parent.X, max(parent.X+parent.W-r.W, parent.X))
			r.Y = clampTo(r.Y, parent.Y, max(parent.Y+parent.H-r.H, parent.Y))
		case ClampFit:
			if fit, ok := keepInside(r, parent); ok {
				r = fit
			}
		}
		c.winOut[i] = r
		switch {
		case b.Internal:
		case r.W <= 0 || r.H <= 0:
			delete(c.placed, b.Key)
		default:
			c.placed[b.Key] = r
		}
	}
}
