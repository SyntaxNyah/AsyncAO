package uikit

import (
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
)

// scrollEntriesCap caps how many scrolling areas keep state at once.
const scrollEntriesCap = 256

// scrollEntry is one scrolling area's state: its easing, its last offset handed to a caller and its scrollbar drag.
type scrollEntry struct {
	motion    scrollMotion
	returned  int32   // the offset last handed back to a kit caller
	seen      bool    // false until the first Follow, which starts at its target without easing
	dragStart float32 // the offset when a scrollbar thumb drag began
	dragging  bool
}

// Scrolls is the one owner of scrolling state, keyed by widget id: the easing target and its end time, the drag start
// and the last offset handed out. Markup scrollers, kit scrollbars, text areas and the chat crawl all move through it.
type Scrolls struct {
	entries map[WidgetID]*scrollEntry
	order   []WidgetID
	clock   func() time.Time
	reduced func() bool
}

func newScrolls(clock func() time.Time, reduced func() bool) *Scrolls {
	return &Scrolls{entries: make(map[WidgetID]*scrollEntry, scrollEntriesCap), clock: clock, reduced: reduced}
}

func (sc *Scrolls) entry(id WidgetID) *scrollEntry {
	if e, ok := sc.entries[id]; ok {
		return e
	}
	if sc.entries == nil {
		sc.entries = make(map[WidgetID]*scrollEntry, scrollEntriesCap)
	}
	if len(sc.order) >= scrollEntriesCap {
		delete(sc.entries, sc.order[0])
		sc.order = sc.order[1:]
	}
	e := &scrollEntry{}
	sc.entries[id] = e
	sc.order = append(sc.order, id)
	return e
}

// smooth reports whether scrolling should ease: not under reduced motion.
func (sc *Scrolls) smooth() bool {
	return sc.reduced == nil || !sc.reduced()
}

// retarget moves id from current to target: at once, or by the shared ease-out.
func (sc *Scrolls) retarget(id WidgetID, current, target layout.Point, now time.Time, smooth bool) {
	e := sc.entry(id)
	if smooth && current != target {
		if e.motion.active && e.motion.target == target {
			return
		}
		e.motion.set(current, target, now, true)
		return
	}
	e.motion.set(current, target, now, false)
}

// target is where id is heading: its easing end while one runs, else current.
func (sc *Scrolls) target(id WidgetID, current layout.Point) layout.Point {
	if e, ok := sc.entries[id]; ok && e.motion.active {
		return e.motion.target
	}
	return current
}

// freeze stops id's easing and rests it at point.
func (sc *Scrolls) freeze(id WidgetID, point layout.Point) {
	sc.entry(id).motion = scrollMotion{target: point}
}

// Animating reports whether any area is still easing.
func (sc *Scrolls) Animating() bool {
	for _, e := range sc.entries {
		if e.motion.active {
			return true
		}
	}
	return false
}

// Follow returns the offset to draw id at while it heads for target: the caller keeps what it gets back and passes the
// next target; a target that differs from the offset last returned starts an ease-out from there. Reduced motion
// jumps.
func (sc *Scrolls) Follow(id WidgetID, target int32) int32 {
	return sc.follow(id, target, sc.smooth())
}

// Jump rests id at offset with no easing.
func (sc *Scrolls) Jump(id WidgetID, offset int32) {
	e := sc.entry(id)
	e.motion = scrollMotion{target: layout.Point{Y: float32(offset)}}
	e.returned = offset
	e.seen = true
}

func (sc *Scrolls) follow(id WidgetID, target int32, smooth bool) int32 {
	e := sc.entry(id)
	now := sc.clock()
	goal := layout.Point{Y: float32(target)}
	if !e.seen {
		e.seen = true
		e.motion = scrollMotion{target: goal}
		e.returned = target
		return target
	}
	if target != e.returned && !(e.motion.active && e.motion.target == goal) {
		e.motion.set(layout.Point{Y: float32(e.returned)}, goal, now, smooth)
	}
	point, _ := e.motion.at(now)
	e.returned = int32(point.Y + scrollRoundHalf)
	return e.returned
}

const scrollRoundHalf = 0.5
