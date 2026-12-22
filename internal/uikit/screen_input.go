package uikit

import (
	"math"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

// HandleEvent routes one event through the current laid-out tree and reports whether the screen consumed it.
func (s *ScreenInstance) HandleEvent(c *Ctx, ev sdl.Event) bool {
	if s == nil || c == nil || c.Input == nil || ev == nil || !s.initialized {
		return false
	}
	c.Input.HandleEvent(ev)
	switch event := ev.(type) {
	case *sdl.MouseMotionEvent:
		if s.scrollDrag.active {
			return s.dragScrollbar(c)
		}
		s.updateHover(c)
		return false
	case *sdl.MouseButtonEvent:
		switch event.Button {
		case sdl.BUTTON_LEFT:
			return s.handleLeft(c, event)
		case sdl.BUTTON_RIGHT:
			if event.Type == sdl.MOUSEBUTTONUP {
				return s.handleRight(c, event)
			}
		}
	case *sdl.MouseWheelEvent:
		return s.handleWheel(c, event)
	case *sdl.KeyboardEvent:
		return s.handleKeyboard(c, event)
	}
	return false
}

func (s *ScreenInstance) pointer(c *Ctx) layout.Point {
	x, y := c.Input.Mouse()
	return layout.Point{X: float32(x), Y: float32(y)}
}

func (s *ScreenInstance) hitNode(point layout.Point) *instanceNode {
	s.hitSkip = s.hitSkip[:0]
	box, ok := s.draw.HitTest(point)
	if ok && box >= 0 && int(box) < len(s.boxNodes) {
		node := inputNode(s.boxNodes[box])
		if !inputPassThrough(node) {
			return node
		}
		s.hitSkip = append(s.hitSkip, box)
	}
	for {
		box, ok = s.draw.hitTest(point, s.hitSkip)
		if !ok || box < 0 || int(box) >= len(s.boxNodes) {
			return nil
		}
		node := inputNode(s.boxNodes[box])
		if !inputPassThrough(node) {
			return node
		}
		s.hitSkip = append(s.hitSkip, box)
	}
}

func inputNode(node *instanceNode) *instanceNode {
	for node != nil && node.template.pseudo != "" {
		node = node.parent
	}
	return node
}

// inputPassThrough reports a paint-only Go element. Such an element has no events to receive, so it must not
// hide the markup below it from clicks, hover or wheel scrolling.
func inputPassThrough(node *instanceNode) bool {
	return node != nil && node.element != nil && len(node.template.element.spec.Events) == 0
}

func (s *ScreenInstance) handleLeft(c *Ctx, event *sdl.MouseButtonEvent) bool {
	point := s.pointer(c)
	if event.Type == sdl.MOUSEBUTTONDOWN && s.beginScrollbarPress(c, point) {
		return true
	}
	if event.Type == sdl.MOUSEBUTTONUP && s.endScrollbarPress(c) {
		return true
	}
	hit := s.hitNode(point)
	target := routeNode(hit, "click")
	if event.Type == sdl.MOUSEBUTTONDOWN {
		if target != nil && target.element != nil && s.inputElement(c, target, event, point, true) {
			return true
		}
		if target != nil && hasAction(target, "click") {
			result := c.Input.Pressable(target.capture, s.nodeRect(target), PressOpts{})
			if result.Pressed {
				s.pressedID = target.capture
				s.setActive(target, true)
				s.setFocus(c, target)
				return true
			}
		}
		if hit != nil && focusable(hit) {
			s.setFocus(c, hit)
		}
		return false
	}
	if event.Type != sdl.MOUSEBUTTONUP || s.pressedID == NoWidget {
		if target != nil && target.element != nil {
			return s.inputElement(c, target, event, point, true)
		}
		return false
	}
	node := s.nodeByID(s.pressedID)
	if node == nil {
		s.pressedID = NoWidget
		return false
	}
	result := c.Input.Pressable(node.capture, s.nodeRect(node), PressOpts{})
	consumed := false
	if node.element != nil {
		consumed = s.inputElement(c, node, event, point, target == node)
	}
	s.clearPressed(c)
	if consumed {
		return true
	}
	if result.Clicked && target == node {
		return s.runAction(node, "click")
	}
	return true
}

func (s *ScreenInstance) handleRight(c *Ctx, event *sdl.MouseButtonEvent) bool {
	point := s.pointer(c)
	target := routeNode(s.hitNode(point), "right-click")
	if target == nil {
		return false
	}
	consumed := false
	if target.element != nil {
		consumed = s.inputElement(c, target, event, point, true)
	}
	if !consumed {
		consumed = s.runAction(target, "right-click")
	}
	if consumed {
		c.Input.TakeRightClick()
	}
	return consumed
}

func (s *ScreenInstance) handleWheel(c *Ctx, event *sdl.MouseWheelEvent) bool {
	point := s.pointer(c)
	hit := s.hitNode(point)
	target := routeNode(hit, "wheel")
	if target != nil {
		delta, ok := c.Input.takeWheelDelta(s.nodeRect(target))
		if !ok || delta.x == 0 && delta.y == 0 {
			return false
		}
		consumed := false
		if target.element != nil {
			consumed = s.inputElement(c, target, event, point, true)
		}
		if !consumed {
			consumed = s.runAction(target, "wheel")
		}
		return consumed
	}
	scroll := s.scrollableNode(hit)
	if bar, ok := s.scrollbarAt(point); ok {
		scroll = bar.node
	}
	if scroll == nil || scroll.box < 0 || int(scroll.box) >= len(s.scroll) {
		return false
	}
	delta, ok := c.Input.takeWheelDelta(s.nodeRect(scroll))
	if !ok || delta.x == 0 && delta.y == 0 {
		return false
	}
	next := s.scrollTarget(scroll)
	if delta.precise {
		next = s.scroll[scroll.box]
	}
	next.X -= delta.x
	next.Y -= delta.y
	if !delta.precise && scroll.template.id != "" && scroll.computed.ScrollBehavior == style.ScrollBehaviorSmooth {
		s.SetScroll(scroll.template.id, next)
	} else {
		s.scrollTo(scroll, next, !delta.precise)
	}
	return true
}

// ScrollForID returns the logical scroll offset of the element with id.
func (s *ScreenInstance) ScrollForID(id string) (layout.Point, bool) {
	if s == nil {
		return layout.Point{}, false
	}
	for _, node := range s.nodes {
		if node.template.pseudo == "" && node.template.id == id && node.box >= 0 && int(node.box) < len(s.scroll) {
			return s.scroll[node.box], true
		}
	}
	return layout.Point{}, false
}

// HoveredRowRect returns the hovered repeat row and its logical rectangle.
func (s *ScreenInstance) HoveredRowRect() (RowSource, int, sdl.Rect, bool) {
	if s == nil || len(s.hovered) == 0 {
		return nil, -1, sdl.Rect{}, false
	}
	return s.rowRect(s.hovered[0])
}

// PointerRowRect returns the repeat row under the pointer and its logical rectangle, also while a press holds hover on
// another row: a drop target is where the pointer is.
func (s *ScreenInstance) PointerRowRect(c *Ctx) (RowSource, int, sdl.Rect, bool) {
	if s == nil {
		return nil, -1, sdl.Rect{}, false
	}
	hit := s.hitNode(s.pointer(c))
	if hit == nil {
		return nil, -1, sdl.Rect{}, false
	}
	return s.rowRect(hit)
}

// PressedRowRect returns the pressed repeat row whose click action has name, its logical rectangle and the widget
// holding the press.
func (s *ScreenInstance) PressedRowRect(name string) (RowSource, int, sdl.Rect, WidgetID, bool) {
	if s == nil || s.pressedID == NoWidget {
		return nil, -1, sdl.Rect{}, NoWidget, false
	}
	node := s.nodeByID(s.pressedID)
	if node == nil || !s.hasActionNamed(node, "click", name) {
		return nil, -1, sdl.Rect{}, NoWidget, false
	}
	source, row, rect, ok := s.rowRect(node)
	return source, row, rect, s.pressedID, ok
}

func (s *ScreenInstance) hasActionNamed(node *instanceNode, event, name string) bool {
	for _, registered := range node.template.actions {
		if registered.event != event || registered.action == nil || registered.action.builtin != actionFeature ||
			registered.action.binding < 0 || registered.action.binding >= len(s.bindings.list) {
			continue
		}
		if s.bindings.list[registered.action.binding].name == name {
			return true
		}
	}
	return false
}

func (s *ScreenInstance) rowRect(node *instanceNode) (RowSource, int, sdl.Rect, bool) {
	var row *instanceNode
	for current := node; current != nil; current = current.parent {
		if current.row == nil {
			continue
		}
		if current.repeatHidden || current.box < 0 {
			return nil, -1, sdl.Rect{}, false
		}
		row = current
	}
	if row == nil {
		return nil, -1, sdl.Rect{}, false
	}
	rect := s.nodeRect(row)
	if rect.W <= 0 || rect.H <= 0 {
		return nil, -1, sdl.Rect{}, false
	}
	return row.row.source, row.row.row, rect, true
}

// SetScroll sets the logical scroll offset of the element with id and reports whether that element exists.
func (s *ScreenInstance) SetScroll(id string, offset layout.Point) bool {
	if s == nil {
		return false
	}
	for _, node := range s.nodes {
		if node.template.pseudo == "" && node.template.id == id && node.box >= 0 && int(node.box) < len(s.scroll) {
			s.scrollTo(node, offset, node.computed.ScrollBehavior == style.ScrollBehaviorSmooth)
			return true
		}
	}
	return false
}

func (s *ScreenInstance) setScroll(node *instanceNode, next layout.Point) {
	box := &s.tree.Boxes[node.box]
	next.X = min(max(next.X, 0), max(0, box.ScrollSize.X-box.Content.W))
	next.Y = min(max(next.Y, 0), max(0, box.ScrollSize.Y-box.Content.H))
	old := s.scroll[node.box]
	delta := layout.Point{X: next.X - old.X, Y: next.Y - old.Y}
	if delta == (layout.Point{}) {
		return
	}
	s.scroll[node.box] = next
	s.scrollMoved = true
	if s.virtualRepeatScrolls(node) {
		// Visible-row spacers change with the offset, so lay the subtree out from its unshifted boxes once.
		s.layoutNeeded = true
		s.paintNeeded = true
		s.boxesNeeded = true
		s.tree.InvalidateLayoutCaches()
		return
	}
	if !s.draw.OffsetChildren(&s.tree, node.box, layout.Point{X: -delta.X, Y: -delta.Y}) {
		s.draw.Build(&s.tree, s.paintNodes)
	}
}

func (s *ScreenInstance) handleKeyboard(c *Ctx, event *sdl.KeyboardEvent) bool {
	if event.Type != sdl.KEYDOWN {
		return false
	}
	if s.handleScrollKey(c, event) {
		return true
	}
	switch event.Keysym.Sym {
	case sdl.K_TAB:
		_, back := c.Input.Tab()
		c.Input.TakeTab()
		s.moveFocus(c, back)
		return true
	case sdl.K_RETURN, sdl.K_KP_ENTER:
		node := s.nodeByID(c.Focus.ID())
		if node == nil {
			return false
		}
		point := s.pointer(c)
		consumed := false
		if node.element != nil {
			consumed = s.inputElement(c, node, event, point, false)
		}
		if !consumed {
			consumed = s.runAction(node, "submit")
		}
		if consumed {
			c.Input.TakeEnter()
		}
		return consumed
	case sdl.K_ESCAPE:
		node := s.nodeByID(c.Focus.ID())
		if node == nil || node.element == nil {
			return false
		}
		consumed := s.inputElement(c, node, event, s.pointer(c), false)
		if consumed {
			c.Input.TakeEsc()
		}
		return consumed
	default:
		node := s.nodeByID(c.Focus.ID())
		if node == nil || node.element == nil {
			return false
		}
		return s.inputElement(c, node, event, s.pointer(c), false)
	}
}

func routeNode(node *instanceNode, event string) *instanceNode {
	for current := node; current != nil; current = current.parent {
		if current.element != nil || hasAction(current, event) {
			return current
		}
	}
	return nil
}

func hasAction(node *instanceNode, event string) bool {
	for _, action := range node.template.actions {
		if action.event == event {
			return true
		}
	}
	return false
}

func (s *ScreenInstance) runAction(node *instanceNode, event string) bool {
	for index, registered := range node.template.actions {
		if registered.event != event {
			continue
		}
		action := registered.action
		args := node.actionArgs[index]
		for argIndex, source := range action.args {
			if source.binding {
				args[argIndex] = s.evalRef(source.ref, node)
			} else {
				args[argIndex] = source.literal
			}
		}
		if action.builtin == actionScreen {
			if s.navigate != nil && len(args) == 1 {
				s.navigate(valueString(args[0]))
			}
			return true
		}
		if action.binding < 0 || action.binding >= len(s.bindings.list) {
			return true
		}
		binding := &s.bindings.list[action.binding]
		if binding.action != nil {
			binding.action(args)
		}
		return true
	}
	return false
}

func (s *ScreenInstance) inputElement(c *Ctx, node *instanceNode, event sdl.Event, point layout.Point, inside bool) bool {
	if node.element == nil {
		return false
	}
	scale := float32(c.Scale.RenderPct()) / percent * c.Scale.Device()
	if scale <= 0 {
		scale = 1
	}
	rect := s.nodeRectFRect(node)
	rect.X *= scale
	rect.Y *= scale
	rect.W *= scale
	rect.H *= scale
	input := ElementInput{Event: event, Point: layout.Point{X: point.X * scale, Y: point.Y * scale}, Inside: inside,
		Focused: c.Focus.ID() == node.capture}
	return node.element.Input(&input, rect, node.attrs)
}

func (s *ScreenInstance) nodeRect(node *instanceNode) sdl.Rect {
	rect, ok := s.draw.NodeRect(node.box)
	if !ok && node.box >= 0 && int(node.box) < len(s.tree.Boxes) {
		rect = s.tree.Boxes[node.box].Out
	}
	return sdl.Rect{
		X: int32(math.Floor(float64(rect.X))), Y: int32(math.Floor(float64(rect.Y))),
		W: int32(math.Ceil(float64(rect.W))), H: int32(math.Ceil(float64(rect.H))),
	}
}

func (s *ScreenInstance) nodeRectFRect(node *instanceNode) sdl.FRect {
	rect, ok := s.draw.NodeRect(node.box)
	if !ok && node.box >= 0 && int(node.box) < len(s.tree.Boxes) {
		rect = s.tree.Boxes[node.box].Out
	}
	return sdl.FRect{X: rect.X, Y: rect.Y, W: rect.W, H: rect.H}
}

func (s *ScreenInstance) nodeByID(id WidgetID) *instanceNode {
	if id == NoWidget {
		return nil
	}
	for _, node := range s.nodes {
		if node.capture == id {
			return node
		}
	}
	return nil
}

func (s *ScreenInstance) setActive(node *instanceNode, active bool) {
	if node == nil {
		return
	}
	old := node.state
	if active {
		node.state |= style.StateActive
	} else {
		node.state &^= style.StateActive
	}
	if old != node.state {
		s.invalidateState(node, style.StateActive)
	}
}

func (s *ScreenInstance) clearPressed(c *Ctx) {
	if node := s.nodeByID(s.pressedID); node != nil {
		s.setActive(node, false)
	}
	s.pressedID = NoWidget
	c.Input.Capture(NoWidget)
}

func (s *ScreenInstance) setFocus(c *Ctx, node *instanceNode) {
	if node == nil || c.Focus.ID() == node.capture {
		return
	}
	old := s.nodeByID(c.Focus.ID())
	c.Focus.Set(node.capture)
	if old != nil {
		s.invalidateState(old, style.StateFocus)
	}
	s.invalidateState(node, style.StateFocus)
}

func (s *ScreenInstance) moveFocus(c *Ctx, back bool) {
	if len(s.nodes) == 0 {
		return
	}
	current := c.Focus.ID()
	start := -1
	for index, node := range s.nodes {
		if node.capture == current {
			start = index
			break
		}
	}
	if start < 0 && back {
		start = 0
	}
	for step := 1; step <= len(s.nodes); step++ {
		index := start + step
		if back {
			index = start - step
		}
		index %= len(s.nodes)
		if index < 0 {
			index += len(s.nodes)
		}
		node := s.nodes[index]
		if !focusable(node) || node.computed.Display == style.DisplayNone || node.info.State&style.StateDisabled != 0 {
			continue
		}
		s.setFocus(c, node)
		return
	}
}

func focusable(node *instanceNode) bool {
	if node == nil || node.template.tag == "" {
		return false
	}
	if node.element != nil {
		return len(node.template.element.spec.Events) > 0
	}
	if hasAction(node, "click") || hasAction(node, "submit") {
		return true
	}
	if node.computed.Overflow == style.OverflowScroll || node.computed.Overflow == style.OverflowAuto {
		return true
	}
	switch node.template.tag {
	case "button", "input", "textarea", "select":
		return true
	default:
		return false
	}
}

func (s *ScreenInstance) updateHover(c *Ctx) {
	var hit *instanceNode
	if s.pressedID != NoWidget && c.Input.MouseDown() {
		hit = s.nodeByID(s.pressedID)
	} else {
		hit = s.hitNode(s.pointer(c))
	}
	s.setHover(hit)
}

func (s *ScreenInstance) setHover(hit *instanceNode) {
	next := s.hoverScratch[:0]
	for current := hit; current != nil; current = current.parent {
		next = append(next, current)
	}
	if sameNodeChain(s.hovered, next) {
		return
	}
	common := commonNodeChainSuffix(s.hovered, next)
	for _, node := range s.hovered[:len(s.hovered)-common] {
		node.state &^= style.StateHover
		s.invalidateState(node, style.StateHover)
	}
	for _, node := range next[:len(next)-common] {
		node.state |= style.StateHover
		s.invalidateState(node, style.StateHover)
	}
	s.hovered, s.hoverScratch = next, s.hovered
}

func commonNodeChainSuffix(a, b []*instanceNode) int {
	common := 0
	for left, right := len(a)-1, len(b)-1; left >= 0 && right >= 0 && a[left] == b[right]; left, right = left-1, right-1 {
		common++
	}
	return common
}

func sameNodeChain(a, b []*instanceNode) bool {
	if len(a) != len(b) {
		return false
	}
	for index := range a {
		if a[index] != b[index] {
			return false
		}
	}
	return true
}
