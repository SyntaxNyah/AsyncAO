package uikit

import (
	"math"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	hitCellSize       = 128
	hitRefsPerOp      = 4
	maxHitCells       = maxDrawOps
	maxHitBucketOps   = 256
	maxHitRefs        = maxDrawOps * hitRefsPerOp
	maxHitCoordinate  = 1 << 40
	hitFullOpacity    = 1
	hitNoClip         = -1
	hitInitialHitNode = -1
)

type hitCell struct {
	x, y int64
}

type hitBucket struct {
	ops []int32
}

type hitContext struct {
	rect      layout.Rect
	bounds    layout.Rect
	transform paintTransform
	clip      int32
	opacity   float32
	valid     bool
}

type hitClipNode struct {
	rect      layout.Rect
	transform paintTransform
	parent    int32
	valid     bool
}

func resizeDrawSlice[T any](values []T, size int) []T {
	var zero T
	for len(values) < size {
		values = append(values, zero)
	}
	return values[:size]
}

// rebuildHitIndex indexes static draw ops by their transformed bounds. Op indices are stable while layout only moves boxes.
func (l *DrawList) rebuildHitIndex() {
	l.hitValid = false
	l.hitAttempted = true
	l.boundsReady = false
	l.hitContexts = resizeDrawSlice(l.hitContexts, len(l.Ops))
	l.hitClips = resizeDrawSlice(l.hitClips, len(l.Ops))
	clear(l.hitContexts)
	clear(l.hitClips)
	l.hitRefs = 0
	for index := range l.hitBuckets {
		l.hitBuckets[index].ops = l.hitBuckets[index].ops[:0]
	}
	l.hitFree = l.hitFree[:0]
	for index := range l.hitBuckets {
		l.hitFree = append(l.hitFree, index)
	}
	if l.hitGrid == nil {
		l.hitGrid = make(map[hitCell]int)
	} else {
		clear(l.hitGrid)
	}
	l.nodeBounds = resizeDrawSlice(l.nodeBounds, len(l.values))
	l.nodeValid = resizeDrawSlice(l.nodeValid, len(l.values))
	clear(l.nodeValid)

	transform := identityPaintTransform()
	var transforms [maxPaintDepth]paintTransform
	transformDepth := 0
	clipHead := int32(hitNoClip)
	clipDepth := 0
	var opacities [maxPaintDepth]float32
	opacityDepth := 0
	opacity := float32(hitFullOpacity)
	for index := range l.Ops {
		op := &l.Ops[index]
		switch op.Kind {
		case DrawPushTransform:
			if transformDepth >= maxPaintDepth {
				return
			}
			transforms[transformDepth] = transform
			transformDepth++
			transform = pushPaintTransform(transform, *op)
		case DrawPopTransform:
			if transformDepth == 0 {
				return
			}
			transformDepth--
			transform = transforms[transformDepth]
		case DrawPushClip:
			if clipDepth >= maxPaintDepth {
				return
			}
			l.hitClips[index] = hitClipNode{rect: op.Rect, transform: transform, parent: clipHead, valid: true}
			clipHead = int32(index)
			clipDepth++
		case DrawPopClip:
			if clipHead == hitNoClip {
				return
			}
			clipHead = l.hitClips[clipHead].parent
			clipDepth--
		case DrawPushOpacity:
			if opacityDepth >= maxPaintDepth {
				return
			}
			opacities[opacityDepth] = opacity
			opacityDepth++
			opacity *= op.Opacity
		case DrawPopOpacity:
			if opacityDepth == 0 {
				return
			}
			opacityDepth--
			opacity = opacities[opacityDepth]
		case DrawFill, DrawRoundFill, DrawBorder, DrawImage, DrawNineSlice, DrawTiled, DrawText, DrawWidget, DrawGradient:
			if op.Node >= 0 && int(op.Node) < len(l.nodeBounds) && op.Rect.W > 0 && op.Rect.H > 0 {
				bounds := transformedHitRect(op.Rect, transform)
				l.addNodeBounds(op.Node, bounds)
			}
			if op.Rect.W <= 0 || op.Rect.H <= 0 {
				continue
			}
			bounds := transformedHitRect(op.Rect, transform)
			l.hitContexts[index] = hitContext{rect: op.Rect, bounds: bounds, transform: transform, clip: clipHead, opacity: opacity, valid: true}
			if !l.indexHitOp(int32(index), bounds) {
				return
			}
		}
	}
	l.hitValid = true
	l.boundsReady = true
}

func (l *DrawList) addNodeBounds(node int32, rect layout.Rect) {
	if !l.nodeValid[node] {
		l.nodeBounds[node] = rect
		l.nodeValid[node] = true
		return
	}
	bounds := &l.nodeBounds[node]
	left, top := min(bounds.X, rect.X), min(bounds.Y, rect.Y)
	right := max(bounds.X+bounds.W, rect.X+rect.W)
	bottom := max(bounds.Y+bounds.H, rect.Y+rect.H)
	*bounds = layout.Rect{X: left, Y: top, W: right - left, H: bottom - top}
}

func (l *DrawList) indexHitOp(op int32, bounds layout.Rect) bool {
	x0, y0, x1, y1, ok := hitCellRange(bounds)
	if !ok {
		return false
	}
	for x := x0; x <= x1; x++ {
		for y := y0; y <= y1; y++ {
			key := hitCell{x: x, y: y}
			bucket, ok := l.hitGrid[key]
			if !ok {
				if len(l.hitFree) == 0 && len(l.hitBuckets) >= maxHitCells {
					return false
				}
				if len(l.hitFree) > 0 {
					last := len(l.hitFree) - 1
					bucket = l.hitFree[last]
					l.hitFree = l.hitFree[:last]
				} else {
					bucket = len(l.hitBuckets)
					l.hitBuckets = append(l.hitBuckets, hitBucket{})
				}
				l.hitGrid[key] = bucket
			}
			if l.hitRefs >= maxHitRefs || len(l.hitBuckets[bucket].ops) >= maxHitBucketOps {
				return false
			}
			l.hitBuckets[bucket].ops = append(l.hitBuckets[bucket].ops, op)
			l.hitRefs++
		}
	}
	return true
}

func hitCellRange(bounds layout.Rect) (int64, int64, int64, int64, bool) {
	if !finiteHitRect(bounds) {
		return 0, 0, 0, 0, false
	}
	x0, y0 := hitCellCoord(bounds.X), hitCellCoord(bounds.Y)
	x1 := hitCellCoord(bounds.X + bounds.W)
	y1 := hitCellCoord(bounds.Y + bounds.H)
	if x1-x0+1 > maxHitRefs || y1-y0+1 > maxHitRefs || (x1-x0+1)*(y1-y0+1) > maxHitRefs {
		return 0, 0, 0, 0, false
	}
	return x0, y0, x1, y1, true
}

func finiteHitRect(rect layout.Rect) bool {
	values := [...]float32{rect.X, rect.Y, rect.W, rect.H, rect.X + rect.W, rect.Y + rect.H}
	for _, value := range values {
		if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) || math.Abs(float64(value)) > maxHitCoordinate {
			return false
		}
	}
	return true
}

func hitCellCoord(value float32) int64 {
	return int64(math.Floor(float64(value) / hitCellSize))
}

// HitTest returns the last painted node under point, with the list's clips and transforms applied.
// The caller routes the result inside the phase U5 layer containing this screen.
func (l *DrawList) HitTest(point layout.Point) (int32, bool) {
	return l.hitTest(point, nil)
}

// hitTest is HitTest with nodes excluded by the screen's input router. Go-drawn elements with no declared
// events are paint-only, so the router can find the markup underneath them without a second draw list.
func (l *DrawList) hitTest(point layout.Point, skip []int32) (int32, bool) {
	if l == nil {
		return 0, false
	}
	if l.hasAnimatedValues() {
		return l.hitTestFull(point, skip)
	}
	if !l.hitValid && !l.hitAttempted {
		l.rebuildHitIndex()
	}
	if !l.hitValid {
		return l.hitTestFull(point, skip)
	}
	bucket, ok := l.hitGrid[hitCell{x: hitCellCoord(point.X), y: hitCellCoord(point.Y)}]
	if !ok {
		return 0, false
	}
	hit := int32(hitInitialHitNode)
	hitOp := hitInitialHitNode
	for _, opIndex := range l.hitBuckets[bucket].ops {
		context := &l.hitContexts[opIndex]
		op := &l.Ops[opIndex]
		if int(opIndex) <= hitOp || !context.valid || context.opacity <= 0 || hitNodeSkipped(op.Node, skip) ||
			!pointInTransformedRect(point, context.rect, context.transform) || !l.pointInHitClips(point, context.clip) {
			continue
		}
		hit = op.Node
		hitOp = int(opIndex)
	}
	return hit, hit >= 0
}

func (l *DrawList) pointInHitClips(point layout.Point, head int32) bool {
	for head != hitNoClip {
		if head < 0 || int(head) >= len(l.hitClips) {
			return false
		}
		clip := &l.hitClips[head]
		if !clip.valid || !pointInTransformedRect(point, clip.rect, clip.transform) {
			return false
		}
		head = clip.parent
	}
	return true
}

// hitTestFull is the allocation-free reference walk for animated values and invalid spatial indexes.
func (l *DrawList) hitTestFull(point layout.Point, skip []int32) (int32, bool) {
	transform := identityPaintTransform()
	var transforms [maxPaintDepth]paintTransform
	transformDepth := 0
	var clips [maxPaintDepth]hitClip
	clipDepth := 0
	var opacities [maxPaintDepth]float32
	opacityDepth := 0
	opacity := float32(hitFullOpacity)
	hit := int32(hitInitialHitNode)
	animatedValues := l.hasAnimatedValues()
	for index := range l.Ops {
		var animated DrawOp
		op := &l.Ops[index]
		if animatedValues {
			op = l.opAt(index, &animated)
		}
		switch op.Kind {
		case DrawPushTransform:
			if transformDepth >= maxPaintDepth {
				return 0, false
			}
			transforms[transformDepth] = transform
			transformDepth++
			transform = pushPaintTransform(transform, *op)
		case DrawPopTransform:
			if transformDepth == 0 {
				return 0, false
			}
			transformDepth--
			transform = transforms[transformDepth]
		case DrawPushClip:
			if clipDepth >= maxPaintDepth {
				return 0, false
			}
			clips[clipDepth] = hitClip{rect: op.Rect, transform: transform}
			clipDepth++
		case DrawPopClip:
			if clipDepth == 0 {
				return 0, false
			}
			clipDepth--
		case DrawPushOpacity:
			if opacityDepth >= maxPaintDepth {
				return 0, false
			}
			opacities[opacityDepth] = opacity
			opacityDepth++
			opacity *= op.Opacity
		case DrawPopOpacity:
			if opacityDepth == 0 {
				return 0, false
			}
			opacityDepth--
			opacity = opacities[opacityDepth]
		case DrawFill, DrawRoundFill, DrawBorder, DrawImage, DrawNineSlice, DrawTiled, DrawText, DrawWidget, DrawGradient:
			if opacity <= 0 || hitNodeSkipped(op.Node, skip) || !pointInTransformedRect(point, op.Rect, transform) || !pointInClips(point, clips[:clipDepth]) {
				continue
			}
			hit = op.Node
		}
	}
	return hit, hit >= 0
}

type hitClip struct {
	rect      layout.Rect
	transform paintTransform
}

func hitNodeSkipped(node int32, skip []int32) bool {
	for _, excluded := range skip {
		if node == excluded {
			return true
		}
	}
	return false
}

func pointInClips(point layout.Point, clips []hitClip) bool {
	for _, clip := range clips {
		if !pointInTransformedRect(point, clip.rect, clip.transform) {
			return false
		}
	}
	return true
}

func pointInTransformedRect(point layout.Point, rect layout.Rect, transform paintTransform) bool {
	if transform.matrix == style.IdentityMatrix() {
		return pointInHitRect(point, rect)
	}
	inverse, ok := transform.matrix.Invert()
	if !ok {
		return false
	}
	x, y := inverse.Apply(point.X, point.Y)
	return pointInHitRect(layout.Point{X: x, Y: y}, rect)
}

func pointInHitRect(point layout.Point, r layout.Rect) bool {
	return r.W > 0 && r.H > 0 && point.X >= r.X && point.Y >= r.Y && point.X < r.X+r.W && point.Y < r.Y+r.H
}

// NodeRect returns the transformed bounding box of one node's painted ops.
func (l *DrawList) NodeRect(node int32) (layout.Rect, bool) {
	if l == nil {
		return layout.Rect{}, false
	}
	if !l.hasAnimatedValues() {
		if !l.boundsReady && !l.hitAttempted {
			l.rebuildHitIndex()
		}
		if l.boundsReady {
			if node < 0 || int(node) >= len(l.nodeValid) || !l.nodeValid[node] {
				return layout.Rect{}, false
			}
			return l.nodeBounds[node], true
		}
	}
	return l.nodeRectFull(node)
}

func (l *DrawList) nodeRectFull(node int32) (layout.Rect, bool) {
	transform := identityPaintTransform()
	var stack [maxPaintDepth]paintTransform
	depth := 0
	var bounds layout.Rect
	found := false
	animatedValues := l.hasAnimatedValues()
	for index := range l.Ops {
		var animated DrawOp
		op := &l.Ops[index]
		if animatedValues {
			op = l.opAt(index, &animated)
		}
		switch op.Kind {
		case DrawPushTransform:
			if depth >= maxPaintDepth {
				return layout.Rect{}, false
			}
			stack[depth] = transform
			depth++
			transform = pushPaintTransform(transform, *op)
		case DrawPopTransform:
			if depth == 0 {
				return layout.Rect{}, false
			}
			depth--
			transform = stack[depth]
		case DrawFill, DrawRoundFill, DrawBorder, DrawImage, DrawNineSlice, DrawTiled, DrawText, DrawWidget, DrawGradient:
			if op.Node != node || op.Rect.W <= 0 || op.Rect.H <= 0 {
				continue
			}
			rect := transformedHitRect(op.Rect, transform)
			if !found {
				bounds, found = rect, true
			} else {
				left, top := min(bounds.X, rect.X), min(bounds.Y, rect.Y)
				right := max(bounds.X+bounds.W, rect.X+rect.W)
				bottom := max(bounds.Y+bounds.H, rect.Y+rect.H)
				bounds = layout.Rect{X: left, Y: top, W: right - left, H: bottom - top}
			}
		}
	}
	return bounds, found
}

func transformedHitRect(rect layout.Rect, transform paintTransform) layout.Rect {
	points := [geometryQuadVertices]layout.Point{
		{X: rect.X, Y: rect.Y}, {X: rect.X + rect.W, Y: rect.Y},
		{X: rect.X + rect.W, Y: rect.Y + rect.H}, {X: rect.X, Y: rect.Y + rect.H},
	}
	left, top := transform.point(points[0].X, points[0].Y)
	right, bottom := left, top
	for _, point := range points[1:] {
		x, y := transform.point(point.X, point.Y)
		left, right = min(left, x), max(right, x)
		top, bottom = min(top, y), max(bottom, y)
	}
	return layout.Rect{X: left, Y: top, W: right - left, H: bottom - top}
}
