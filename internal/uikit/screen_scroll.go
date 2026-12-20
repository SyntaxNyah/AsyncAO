package uikit

import (
	"math"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

type scrollDragState struct {
	id          WidgetID
	node        *instanceNode
	geometry    scrollbarGeometry
	startOffset float32
	vertical    bool
	thumb       bool
	active      bool
}

type scrollbarHit struct {
	node     *instanceNode
	geometry scrollbarGeometry
	vertical bool
	thumb    bool
}

func (s *ScreenInstance) syncScrollAnimations() {
	if len(s.scrollAnimations) == len(s.scroll) {
		return
	}
	s.scrollAnimations = s.scrollAnimations[:0]
	for range s.scroll {
		s.scrollAnimations = append(s.scrollAnimations, scrollMotion{})
	}
}

func (s *ScreenInstance) clampScrollPoint(node *instanceNode, next layout.Point) layout.Point {
	if node == nil || node.box < 0 || int(node.box) >= len(s.tree.Boxes) {
		return next
	}
	box := &s.tree.Boxes[node.box]
	next.X = min(max(next.X, 0), max(0, box.ScrollSize.X-box.Content.W))
	next.Y = min(max(next.Y, 0), max(0, box.ScrollSize.Y-box.Content.H))
	return next
}

func (s *ScreenInstance) scrollTarget(node *instanceNode) layout.Point {
	if node == nil || node.box < 0 || int(node.box) >= len(s.scroll) {
		return layout.Point{}
	}
	if int(node.box) < len(s.scrollAnimations) && s.scrollAnimations[node.box].active {
		return s.scrollAnimations[node.box].target
	}
	return s.scroll[node.box]
}

// scrollTo moves one box immediately or starts the shared ease-out. The caller chooses smooth for user input;
// SetScroll chooses it from scroll-behavior for programmatic scrolls.
func (s *ScreenInstance) scrollTo(node *instanceNode, next layout.Point, smooth bool) {
	if node == nil || node.box < 0 || int(node.box) >= len(s.scroll) || node.computed.Overflow == style.OverflowClip {
		return
	}
	s.syncScrollAnimations()
	next = s.clampScrollPoint(node, next)
	current := s.scroll[node.box]
	motion := &s.scrollAnimations[node.box]
	if smooth && current != next {
		if motion.active && motion.target == next {
			return
		}
		motion.set(current, next, s.scrollFrameNow, true)
		return
	}
	motion.set(current, next, s.scrollFrameNow, false)
	s.setScroll(node, next)
}

func (s *ScreenInstance) advanceScroll(now time.Time) {
	for index := range s.scrollAnimations {
		motion := &s.scrollAnimations[index]
		if !motion.active {
			continue
		}
		if index >= len(s.boxNodes) || index >= len(s.scroll) || s.boxNodes[index] == nil {
			motion.active = false
			continue
		}
		point, active := motion.at(now)
		motion.active = active
		if !active {
			motion.target = point
		}
		s.setScroll(s.boxNodes[index], point)
	}
}

func (s *ScreenInstance) scrollAnimating() bool {
	if s == nil {
		return false
	}
	for index := range s.scrollAnimations {
		if s.scrollAnimations[index].active {
			return true
		}
	}
	return false
}

// scrollableNode finds the innermost box that can consume wheel or keyboard scrolling. Auto boxes without
// overflow do not swallow a gesture intended for an ancestor.
func (s *ScreenInstance) scrollableNode(node *instanceNode) *instanceNode {
	for current := node; current != nil; current = current.parent {
		if current.box < 0 || int(current.box) >= len(s.tree.Boxes) {
			continue
		}
		box := &s.tree.Boxes[current.box]
		switch current.computed.Overflow {
		case style.OverflowScroll:
			return current
		case style.OverflowAuto:
			if box.ScrollSize.X > box.Content.W || box.ScrollSize.Y > box.Content.H {
				return current
			}
		}
	}
	return nil
}

func (s *ScreenInstance) scrollbarAt(point layout.Point) (scrollbarHit, bool) {
	for index := len(s.tree.Boxes) - 1; index >= 0; index-- {
		if index >= len(s.boxNodes) || index >= len(s.scroll) || s.boxNodes[index] == nil {
			continue
		}
		node := s.boxNodes[index]
		box := &s.tree.Boxes[index]
		if box.Style == nil || box.Style.Display == style.DisplayNone {
			continue
		}
		for _, vertical := range [...]bool{true, false} {
			track := scrollbarTrack(box, vertical)
			offset, content, visible := s.scroll[index].Y, box.ScrollSize.Y, box.Content.H
			if !vertical {
				offset, content, visible = s.scroll[index].X, box.ScrollSize.X, box.Content.W
			}
			geometry := makeScrollbarGeometry(track, offset, content, visible, box.Style.Overflow == style.OverflowScroll, vertical)
			if !geometry.visible || !scrollbarPointIn(point, scrollbarGrabRect(geometry.track, vertical)) {
				continue
			}
			return scrollbarHit{node: node, geometry: geometry, vertical: vertical, thumb: scrollbarPointIn(point, geometry.thumb)}, true
		}
	}
	return scrollbarHit{}, false
}

func scrollbarSDLRect(rect layout.Rect) sdl.Rect {
	x0 := int32(math.Floor(float64(rect.X)))
	y0 := int32(math.Floor(float64(rect.Y)))
	x1 := int32(math.Ceil(float64(rect.X + rect.W)))
	y1 := int32(math.Ceil(float64(rect.Y + rect.H)))
	return sdl.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

func (s *ScreenInstance) beginScrollbarPress(c *Ctx, point layout.Point) bool {
	hit, ok := s.scrollbarAt(point)
	if !ok {
		return false
	}
	id := scrollbarWidgetID(hit.node.capture, hit.vertical)
	c.Input.Pressable(id, scrollbarSDLRect(scrollbarGrabRect(hit.geometry.track, hit.vertical)), PressOpts{})
	if c.Input.capture != id {
		return false
	}
	offset := s.scroll[hit.node.box].Y
	if !hit.vertical {
		offset = s.scroll[hit.node.box].X
	}
	s.scrollDrag = scrollDragState{id: id, node: hit.node, geometry: hit.geometry, startOffset: offset, vertical: hit.vertical, thumb: hit.thumb, active: true}
	if hit.thumb {
		s.syncScrollAnimations()
		s.scrollAnimations[hit.node.box] = scrollMotion{target: s.scroll[hit.node.box]}
		return true
	}
	page := s.tree.Boxes[hit.node.box].Content.H
	position := point.Y
	thumbPosition := hit.geometry.thumb.Y
	if !hit.vertical {
		page = s.tree.Boxes[hit.node.box].Content.W
		position = point.X
		thumbPosition = hit.geometry.thumb.X
	}
	direction := float32(1)
	if position < thumbPosition {
		direction = -1
	}
	next := s.scrollTarget(hit.node)
	if hit.vertical {
		next.Y += direction * page
	} else {
		next.X += direction * page
	}
	s.scrollTo(hit.node, next, true)
	return true
}

func (s *ScreenInstance) dragScrollbar(c *Ctx) bool {
	drag := &s.scrollDrag
	if !drag.active {
		return false
	}
	if drag.node == nil || drag.node.box < 0 || int(drag.node.box) >= len(s.scroll) {
		s.scrollDrag = scrollDragState{}
		c.Input.Capture(NoWidget)
		return true
	}
	if !drag.thumb {
		return true
	}
	_, _, dx, dy, ok := c.Input.Drag(drag.id)
	if !ok || drag.geometry.span <= 0 {
		return true
	}
	movement := float32(dx)
	if drag.vertical {
		movement = float32(dy)
	}
	next := s.scroll[drag.node.box]
	offset := drag.startOffset + movement*drag.geometry.maxOffset/drag.geometry.span
	if drag.vertical {
		next.Y = offset
	} else {
		next.X = offset
	}
	next = s.clampScrollPoint(drag.node, next)
	if drag.node.box >= 0 && int(drag.node.box) < len(s.scrollAnimations) {
		s.scrollAnimations[drag.node.box] = scrollMotion{target: next}
	}
	s.setScroll(drag.node, next)
	return true
}

func (s *ScreenInstance) endScrollbarPress(c *Ctx) bool {
	if !s.scrollDrag.active {
		return false
	}
	drag := s.scrollDrag
	c.Input.Pressable(drag.id, scrollbarSDLRect(scrollbarGrabRect(drag.geometry.track, drag.vertical)), PressOpts{})
	s.scrollDrag = scrollDragState{}
	c.Input.Capture(NoWidget)
	return true
}

func (s *ScreenInstance) scrollKeyNode(c *Ctx) *instanceNode {
	focused := s.nodeByID(c.Focus.ID())
	if focused != nil && focused.element != nil {
		return nil
	}
	if focused != nil {
		if node := s.scrollableNode(focused); node != nil {
			return node
		}
	}
	if hit, ok := s.scrollbarAt(s.pointer(c)); ok {
		return hit.node
	}
	return s.scrollableNode(s.hitNode(s.pointer(c)))
}

func (s *ScreenInstance) handleScrollKey(c *Ctx, event *sdl.KeyboardEvent) bool {
	if event.Type != sdl.KEYDOWN {
		return false
	}
	node := s.scrollKeyNode(c)
	if node == nil {
		return false
	}
	box := &s.tree.Boxes[node.box]
	next := s.scrollTarget(node)
	switch event.Keysym.Sym {
	case sdl.K_UP:
		next.Y -= ScrollStepPx
	case sdl.K_DOWN:
		next.Y += ScrollStepPx
	case sdl.K_LEFT:
		next.X -= ScrollStepPx
	case sdl.K_RIGHT:
		next.X += ScrollStepPx
	case sdl.K_PAGEUP:
		next.Y -= box.Content.H
	case sdl.K_PAGEDOWN:
		next.Y += box.Content.H
	case sdl.K_HOME:
		next.Y = 0
	case sdl.K_END:
		next.Y = max(0, box.ScrollSize.Y-box.Content.H)
	default:
		return false
	}
	c.Input.TakeKey()
	s.scrollTo(node, next, true)
	return true
}
