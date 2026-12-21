package uikit

import (
	"math"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

// SmoothScrollDuration is the ease-out used by wheel, keyboard and programmatic smooth scrolls.
const SmoothScrollDuration = 120 * time.Millisecond

const scrollEasePower = 3

// scrollbarGeometry is the shared track/thumb calculation for kit and markup scrollbars.
type scrollbarGeometry struct {
	track     layout.Rect
	thumb     layout.Rect
	span      float32
	maxOffset float32
	visible   bool
}

func makeScrollbarGeometry(track layout.Rect, offset, content, visibleSize float32, always, vertical bool) scrollbarGeometry {
	geometry := scrollbarGeometry{track: track}
	length := track.H
	if !vertical {
		length = track.W
	}
	if length <= 0 || visibleSize <= 0 {
		return geometry
	}
	if content <= 0 {
		if !always {
			return geometry
		}
		content = visibleSize
	}
	geometry.maxOffset = max(0, content-visibleSize)
	if geometry.maxOffset == 0 && !always {
		return geometry
	}
	thumbLength := length * visibleSize / content
	thumbLength = min(max(thumbLength, float32(scrollThumbMinPx)), length)
	geometry.span = max(0, length-thumbLength)
	offset = min(max(offset, 0), geometry.maxOffset)
	position := float32(0)
	if geometry.maxOffset > 0 && geometry.span > 0 {
		position = offset * geometry.span / geometry.maxOffset
	}
	if vertical {
		geometry.thumb = layout.Rect{X: track.X, Y: track.Y + position, W: track.W, H: thumbLength}
	} else {
		geometry.thumb = layout.Rect{X: track.X + position, Y: track.Y, W: thumbLength, H: track.H}
	}
	geometry.visible = true
	return geometry
}

func scrollbarWidgetID(id WidgetID, vertical bool) WidgetID {
	if vertical {
		return id.With("scrollbar")
	}
	return id.With("scrollbar-horizontal")
}

func scrollbarTrack(box *layout.Box, vertical bool) layout.Rect {
	if vertical {
		return box.Scrollbar
	}
	return box.HorizontalScrollbar
}

func scrollbarPointIn(point layout.Point, rect layout.Rect) bool {
	return rect.W > 0 && rect.H > 0 && point.X >= rect.X && point.X < rect.X+rect.W && point.Y >= rect.Y && point.Y < rect.Y+rect.H
}

func scrollbarGrabRect(track layout.Rect, vertical bool) layout.Rect {
	if vertical {
		track.X -= scrollGrabSlopPx
		track.W += 2 * scrollGrabSlopPx
	} else {
		track.Y -= scrollGrabSlopPx
		track.H += 2 * scrollGrabSlopPx
	}
	return track
}

func scrollbarColors(colors style.ScrollbarColors, hover bool) (sdl.Color, sdl.Color) {
	track := ColPanel
	thumb := sliderIdleThumbColor()
	customThumb := false
	if colors.TrackSet {
		track = paintSDLColor(colors.Track)
	}
	if colors.ThumbSet {
		thumb = paintSDLColor(colors.Thumb)
		customThumb = true
	}
	if hover && !customThumb {
		thumb = ColAccent
	}
	return track, thumb
}

// scrollMotion is one box's current programmatic scroll animation. The current offset remains in layout.Scroll;
// target is retained while active so another wheel notch extends the same animation instead of restarting from zero.
type scrollMotion struct {
	from   layout.Point
	target layout.Point
	start  time.Time
	active bool
}

func (m *scrollMotion) set(from, target layout.Point, now time.Time, smooth bool) {
	if !smooth || from == target {
		*m = scrollMotion{target: target}
		return
	}
	*m = scrollMotion{from: from, target: target, start: now, active: true}
}

func (m *scrollMotion) at(now time.Time) (layout.Point, bool) {
	if !m.active {
		return m.target, false
	}
	elapsed := now.Sub(m.start)
	if elapsed <= 0 {
		return m.from, true
	}
	if elapsed >= SmoothScrollDuration {
		m.active = false
		return m.target, false
	}
	progress := float32(elapsed) / float32(SmoothScrollDuration)
	ease := float32(1 - math.Pow(float64(1-progress), scrollEasePower))
	return layout.Point{
		X: m.from.X + (m.target.X-m.from.X)*ease,
		Y: m.from.Y + (m.target.Y-m.from.Y)*ease,
	}, true
}

// thumbDragOffset is how far the content scrolls when a scrollbar thumb is dragged movement pixels along its track.
func thumbDragOffset(geometry scrollbarGeometry, movement float32) float32 {
	if geometry.span <= 0 {
		return 0
	}
	return movement * geometry.maxOffset / geometry.span
}

// scrollPageToward is the signed page distance a press at position on the bare track scrolls: toward it from the thumb.
func scrollPageToward(position, thumbStart float32, page int32) int32 {
	if position < thumbStart {
		return -page
	}
	return page
}
