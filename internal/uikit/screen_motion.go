package uikit

import (
	"log"
	"math"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	motionDiscreteFlip   = 0.5
	maxRunningAnimations = 256
)

type motionState struct {
	base             style.Computed
	configs          style.MotionStyle
	previousBase     style.Computed
	baseValid        bool
	initialized      bool
	transitions      []transitionState
	animations       []animationState
	configScratch    []style.TransitionConfig
	allProperties    []string
	currentValues    []style.Value
	previousValues   []style.Value
	toValues         []style.Value
	interpolation    style.ValueScratch
	configGeneration uint64
	configValid      bool
	updateGeneration uint64
	updateValid      bool
	evaluatedAt      time.Time
	evaluatedValid   bool
}

type transitionState struct {
	config  style.TransitionConfig
	from    []style.Value
	to      []style.Value
	last    []style.Value
	scratch []style.Value
	start   time.Time
	active  bool
}

type animationState struct {
	config     style.AnimationConfig
	keyframes  []style.AnimationProperty
	values     []animationValueState
	start      time.Time
	pausedMS   float32
	pauseValid bool
	active     bool
	iterations uint64
}

type animationValueState struct {
	name     string
	frames   []style.ValueFrame
	last     []style.Value
	scratch  []style.Value
	changing bool
}

func (s *ScreenInstance) setMotionActive(active *bool, next bool) {
	if *active == next {
		return
	}
	if next {
		if s.motionSlots >= maxRunningAnimations {
			return
		}
		s.motionSlots++
	} else if s.motionSlots > 0 {
		s.motionSlots--
	}
	*active = next
}

func (s *ScreenInstance) clearNodeMotion(node *instanceNode) {
	if node.motion == nil {
		return
	}
	for index := range node.motion.transitions {
		s.setMotionActive(&node.motion.transitions[index].active, false)
	}
	for index := range node.motion.animations {
		s.setMotionActive(&node.motion.animations[index].active, false)
	}
}

func (s *ScreenInstance) motionCapNotice() {
	if s.motionCapNotified {
		return
	}
	s.motionCapNotified = true
	log.Printf("uikit: %d tweens are running; new tweens jump to their end values", maxRunningAnimations)
}

func (s *ScreenInstance) queueChangedNode(node *instanceNode) {
	if node.motionQueued {
		return
	}
	node.motionQueued = true
	s.changedNodes = append(s.changedNodes, node)
}

func (s *ScreenInstance) tickMotion(now time.Time) {
	for _, node := range s.motionNodes {
		if node.motion == nil || node.dirty || node.motionDirty || !s.hasActiveMotion(node) {
			continue
		}
		node.motionQueued = false
		if node.motion.evaluatedValid && now.Equal(node.motion.evaluatedAt) {
			continue
		}
		s.evaluateMotion(node, now)
	}
}

func (s *ScreenInstance) hasActiveMotion(node *instanceNode) bool {
	if node.motion == nil {
		return false
	}
	for index := range node.motion.transitions {
		if node.motion.transitions[index].active {
			return true
		}
	}
	for index := range node.motion.animations {
		if node.motion.animations[index].active {
			return true
		}
	}
	return false
}

func (s *ScreenInstance) hasMotionConfiguration(node *instanceNode) bool {
	return node.motion != nil && (len(node.motion.configs.Transitions) != 0 || len(node.motion.configs.Animations) != 0 || len(node.motion.transitions) != 0 || len(node.motion.animations) != 0)
}

func (s *ScreenInstance) resolveMotion(node *instanceNode, now time.Time) {
	if node.motion == nil {
		node.motion = &motionState{base: node.computed}
		s.motionNodes = append(s.motionNodes, node)
	}
	node.motionDirty = true
	if node.motion.updateValid && node.motion.updateGeneration == s.motionGeneration {
		if node.motion.evaluatedValid && now.Equal(node.motion.evaluatedAt) {
			node.motionDirty = false
			return
		}
		s.evaluateMotion(node, now)
		return
	}
	if !node.motion.configValid || node.motion.configGeneration != s.motionGeneration {
		s.template.sheet.ResolveMotion(node.info, &node.motion.base, &node.vars, &node.motion.configs)
		node.motion.configGeneration = s.motionGeneration
		node.motion.configValid = true
	}
	s.updateTransitions(node, now)
	s.updateAnimations(node, now)
	s.evaluateMotion(node, now)
	node.motion.updateGeneration = s.motionGeneration
	node.motion.updateValid = true
}

func (s *ScreenInstance) evaluateMotion(node *instanceNode, now time.Time) {
	if s.hasMotionConfiguration(node) {
		if !node.motion.initialized {
			node.computed = style.Computed{}
			node.motion.initialized = true
		}
		style.CloneComputed(&node.computed, &node.motion.base)
		node.motion.interpolation.Reset()
	} else {
		node.computed = node.motion.base
		node.motion.initialized = false
	}
	for index := range node.motion.transitions {
		state := &node.motion.transitions[index]
		if state.active {
			s.evaluateTransition(node, state, now)
		}
	}
	for index := range node.motion.animations {
		state := &node.motion.animations[index]
		if !state.start.IsZero() && state.config.Name != "" && state.config.Name != "none" {
			s.evaluateAnimation(node, state, now)
		}
	}
	node.motionDirty = false
	node.motion.evaluatedAt = now
	node.motion.evaluatedValid = true
}

func (s *ScreenInstance) updateTransitions(node *instanceNode, now time.Time) {
	motion := node.motion
	if len(node.motion.configs.Transitions) == 0 && len(motion.transitions) == 0 {
		motion.baseValid = false
		return
	}
	configs := motion.configScratch[:0]
	for _, config := range node.motion.configs.Transitions {
		if config.Property != "all" {
			configs = append(configs, config)
			continue
		}
		motion.allProperties = style.AllAnimatableProperties(motion.allProperties[:0])
		for _, property := range motion.allProperties {
			config.Property = property
			configs = append(configs, config)
		}
	}
	motion.configScratch = configs
	if len(configs) == 0 {
		for index := range motion.transitions {
			s.setMotionActive(&motion.transitions[index].active, false)
		}
		motion.transitions = motion.transitions[:0]
		motion.baseValid = false
		return
	}
	for len(motion.transitions) < len(configs) {
		motion.transitions = append(motion.transitions, transitionState{})
	}
	for index := range motion.transitions {
		state := &motion.transitions[index]
		if index >= len(configs) {
			s.setMotionActive(&state.active, false)
			continue
		}
		config := configs[index]
		if state.config.Property != config.Property {
			s.resetTransition(state)
		}
		state.config = config
		previous := style.AppendPropertyValues(config.Property, &motion.previousBase, motion.previousValues[:0])
		motion.previousValues = previous
		next := style.AppendPropertyValues(config.Property, &node.motion.base, motion.toValues[:0])
		motion.toValues = next
		if !motion.baseValid || style.PropertyValuesEqual(previous, next) {
			continue
		}
		current := style.AppendPropertyValues(config.Property, &node.computed, motion.currentValues[:0])
		motion.currentValues = current
		s.setMotionActive(&state.active, false)
		state.from = style.CloneValues(state.from, current)
		state.to = style.CloneValues(state.to, next)
		state.last = style.CloneValues(state.last, state.from)
		state.start = now
		s.setMotionActive(&state.active, true)
		if !state.active {
			s.template.sheet.ApplyPropertyValue(config.Property, next, node.info, &node.vars, &node.computed)
			s.motionChanged(node, config.Property)
			s.motionCapNotice()
		}
	}
	style.CloneComputed(&motion.previousBase, &node.motion.base)
	motion.baseValid = true
}

func (s *ScreenInstance) resetTransition(state *transitionState) {
	s.setMotionActive(&state.active, false)
	state.config = style.TransitionConfig{}
	state.from = state.from[:0]
	state.to = state.to[:0]
	state.last = state.last[:0]
	state.scratch = state.scratch[:0]
	state.start = time.Time{}
}

func (s *ScreenInstance) evaluateTransition(node *instanceNode, state *transitionState, now time.Time) {
	elapsed := motionMilliseconds(now.Sub(state.start)) - state.config.Delay
	progress := float32(0)
	switch {
	case elapsed < 0:
		progress = 0
	case state.config.Duration <= 0 || elapsed >= state.config.Duration:
		progress = 1
		s.setMotionActive(&state.active, false)
	default:
		progress = state.config.Timing.Apply(elapsed / state.config.Duration)
	}
	values, ok := style.InterpolateProperty(state.config.Property, state.from, state.to, progress, state.scratch, &node.motion.interpolation)
	if !ok {
		values = discreteMotionValues(state.from, state.to, progress, state.scratch)
	}
	state.scratch = values
	changed := !style.PropertyValuesEqual(values, state.last)
	state.last = style.CloneValues(state.last, values)
	s.template.sheet.ApplyPropertyValue(state.config.Property, values, node.info, &node.vars, &node.computed)
	if changed {
		s.motionChanged(node, state.config.Property)
	}
}

func discreteMotionValues(from, to []style.Value, progress float32, dst []style.Value) []style.Value {
	if progress >= motionDiscreteFlip {
		return style.CloneValues(dst, to)
	}
	return style.CloneValues(dst, from)
}

func (s *ScreenInstance) updateAnimations(node *instanceNode, now time.Time) {
	motion := node.motion
	if len(node.motion.configs.Animations) == 0 {
		for index := range motion.animations {
			s.resetAnimation(&motion.animations[index])
		}
		motion.animations = motion.animations[:0]
		return
	}
	for len(motion.animations) < len(node.motion.configs.Animations) {
		motion.animations = append(motion.animations, animationState{})
	}
	for index := range motion.animations {
		state := &motion.animations[index]
		if index >= len(node.motion.configs.Animations) {
			s.resetAnimation(state)
			continue
		}
		config := node.motion.configs.Animations[index]
		if config.Name == "" || config.Name == "none" || config.Iterations <= 0 {
			s.resetAnimation(state)
			continue
		}
		if state.config.Name != config.Name {
			s.resetAnimation(state)
			state.start = now
			state.config = config
			s.buildAnimation(node, state, now)
		} else {
			state.config = config
		}
	}
}

func (s *ScreenInstance) resetAnimation(state *animationState) {
	s.setMotionActive(&state.active, false)
	state.config = style.AnimationConfig{}
	state.keyframes = state.keyframes[:0]
	state.values = state.values[:0]
	state.start = time.Time{}
	state.pausedMS = 0
	state.pauseValid = false
	state.iterations = 0
}

func (s *ScreenInstance) buildAnimation(node *instanceNode, state *animationState, now time.Time) {
	state.keyframes = s.template.sheet.KeyframeProperties(state.config.Name, node.info, &node.motion.base, &node.vars, state.keyframes[:0])
	for len(state.values) < len(state.keyframes) {
		state.values = append(state.values, animationValueState{})
	}
	needed := false
	for index := range state.values {
		value := &state.values[index]
		if index >= len(state.keyframes) {
			value.changing = false
			continue
		}
		property := &state.keyframes[index]
		value.name = property.Name
		value.frames = property.Frames
		value.last = value.last[:0]
		value.changing = animationValuesChange(property.Frames)
		base := style.AppendPropertyValues(property.Name, &node.motion.base, node.motion.currentValues[:0])
		node.motion.currentValues = base
		if value.changing || !animationFramesEqualBase(property.Frames, base) {
			needed = true
		}
	}
	s.setMotionActive(&state.active, needed)
	if needed && !state.active {
		s.finishAnimationAtCap(node, state, now)
	}
}

func (s *ScreenInstance) finishAnimationAtCap(node *instanceNode, state *animationState, now time.Time) {
	if !math.IsInf(float64(state.config.Iterations), 1) {
		length := state.config.Delay + state.config.Duration*state.config.Iterations
		state.start = now.Add(-time.Duration(length * float32(time.Millisecond)))
		s.evaluateAnimation(node, state, now)
	}
	s.motionCapNotice()
}

func animationValuesChange(frames []style.ValueFrame) bool {
	for index := 1; index < len(frames); index++ {
		if !style.PropertyValuesEqual(frames[index-1].Values, frames[index].Values) {
			return true
		}
	}
	return false
}

func animationFramesEqualBase(frames []style.ValueFrame, base []style.Value) bool {
	for _, frame := range frames {
		if !style.PropertyValuesEqual(frame.Values, base) {
			return false
		}
	}
	return true
}

func (s *ScreenInstance) evaluateAnimation(node *instanceNode, state *animationState, now time.Time) {
	elapsed := motionMilliseconds(now.Sub(state.start))
	hiddenInfinite := node.computed.Display == style.DisplayNone && math.IsInf(float64(state.config.Iterations), 1)
	if state.config.PlayState == style.AnimationPaused || hiddenInfinite {
		if !state.pauseValid {
			state.pausedMS = elapsed
			state.pauseValid = true
		}
		elapsed = state.pausedMS
	} else if state.pauseValid {
		state.start = now.Add(-time.Duration(state.pausedMS * float32(time.Millisecond)))
		state.pauseValid = false
		elapsed = motionMilliseconds(now.Sub(state.start))
	}
	elapsed -= state.config.Delay
	if state.config.Duration > 0 && elapsed >= 0 {
		iteration := uint64(elapsed / state.config.Duration)
		if iteration > state.iterations {
			state.iterations = iteration
		}
	}
	progress, apply, finished := animationProgress(state.config, elapsed)
	if !apply {
		return
	}
	for index := range state.values {
		value := &state.values[index]
		if index >= len(state.keyframes) {
			continue
		}
		s.evaluateAnimationValue(node, state, value, progress)
	}
	if finished {
		s.setMotionActive(&state.active, false)
	}
}

func animationProgress(config style.AnimationConfig, elapsed float32) (float32, bool, bool) {
	if elapsed < 0 {
		if config.Fill == style.AnimationFillBackwards || config.Fill == style.AnimationFillBoth {
			return directionProgress(config.Direction, 0, 0), true, false
		}
		return 0, false, false
	}
	if config.Duration <= 0 {
		return 1, true, true
	}
	iteration := elapsed / config.Duration
	infinite := math.IsInf(float64(config.Iterations), 1)
	if !infinite && iteration >= config.Iterations {
		if config.Fill != style.AnimationFillForwards && config.Fill != style.AnimationFillBoth {
			return 0, false, true
		}
		current := float32(math.Floor(float64(config.Iterations)))
		fraction := config.Iterations - current
		if fraction == 0 {
			current--
			fraction = 1
		}
		return directionProgress(config.Direction, current, fraction), true, true
	}
	current := float32(math.Floor(float64(iteration)))
	return directionProgress(config.Direction, current, iteration-current), true, false
}

func directionProgress(direction style.AnimationDirection, iteration, fraction float32) float32 {
	odd := int64(iteration)%2 != 0
	switch direction {
	case style.AnimationReverse:
		return 1 - fraction
	case style.AnimationAlternate:
		if odd {
			return 1 - fraction
		}
	case style.AnimationAlternateReverse:
		if !odd {
			return 1 - fraction
		}
	}
	return fraction
}

func (s *ScreenInstance) evaluateAnimationValue(node *instanceNode, state *animationState, value *animationValueState, progress float32) {
	frames := value.frames
	if len(frames) == 0 {
		return
	}
	left := frames[0]
	right := frames[len(frames)-1]
	local := float32(0)
	switch {
	case progress <= left.Offset:
		right = left
	case progress >= right.Offset:
		left = right
	default:
		for index := 0; index+1 < len(frames); index++ {
			if progress > frames[index+1].Offset {
				continue
			}
			left, right = frames[index], frames[index+1]
			local = (progress - left.Offset) / (right.Offset - left.Offset)
			break
		}
	}
	if left.Offset != right.Offset && progress > left.Offset && progress < right.Offset {
		local = state.config.Timing.Apply(local)
	}
	leftValues, rightValues := left.Values, right.Values
	values, ok := style.InterpolateProperty(value.name, leftValues, rightValues, local, value.scratch, &node.motion.interpolation)
	if !ok {
		values = discreteMotionValues(leftValues, rightValues, local, value.scratch)
	}
	value.scratch = values
	changed := !style.PropertyValuesEqual(values, value.last)
	value.last = style.CloneValues(value.last, values)
	s.template.sheet.ApplyPropertyValue(value.name, values, node.info, &node.vars, &node.computed)
	if changed {
		s.motionChanged(node, value.name)
	}
}

func (s *ScreenInstance) motionChanged(node *instanceNode, property string) {
	s.queueChangedNode(node)
	s.markParagraphDirty(node)
	s.paintNeeded = true
	if style.PropertyChangesLayout(property) {
		s.layoutNeeded = true
		s.invalidateLayout(node)
		return
	}
	if node.box >= 0 {
		layout.RefreshPaint(&s.tree, node.box)
	}
}

func motionMilliseconds(duration time.Duration) float32 {
	return float32(duration) / float32(time.Millisecond)
}

// MotionStatus reports active, configured and infinite motion across the screen.
func (s *ScreenInstance) MotionStatus() (active, configured, infinite bool) {
	if s == nil {
		return false, false, false
	}
	for _, node := range s.motionNodes {
		if node.motion == nil {
			continue
		}
		configured = configured || len(node.motion.configs.Transitions) != 0 || len(node.motion.configs.Animations) != 0
		for index := range node.motion.transitions {
			active = active || node.motion.transitions[index].active
		}
		for index := range node.motion.animations {
			state := &node.motion.animations[index]
			active = active || state.active
			infinite = infinite || math.IsInf(float64(state.config.Iterations), 1)
		}
	}
	return active, configured, infinite
}

// MotionRepeats counts completed iterations of infinite animations.
func (s *ScreenInstance) MotionRepeats() uint64 {
	var repeats uint64
	if s == nil {
		return 0
	}
	for _, node := range s.motionNodes {
		if node.motion == nil {
			continue
		}
		for index := range node.motion.animations {
			state := &node.motion.animations[index]
			if math.IsInf(float64(state.config.Iterations), 1) {
				repeats += state.iterations
			}
		}
	}
	return repeats
}

func (s *ScreenInstance) motionNextDue(node *instanceNode, now time.Time) (time.Time, bool) {
	if node.motion == nil {
		return time.Time{}, false
	}
	var earliest time.Time
	found := false
	offer := func(due time.Time) {
		if !found || due.Before(earliest) {
			earliest, found = due, true
		}
	}
	for index := range node.motion.transitions {
		state := &node.motion.transitions[index]
		if !state.active {
			continue
		}
		start := state.start.Add(time.Duration(state.config.Delay * float32(time.Millisecond)))
		if now.Before(start) {
			offer(start)
		} else {
			offer(now)
		}
	}
	for index := range node.motion.animations {
		state := &node.motion.animations[index]
		if node.computed.Display == style.DisplayNone && math.IsInf(float64(state.config.Iterations), 1) {
			continue
		}
		if !state.active || state.config.PlayState == style.AnimationPaused {
			continue
		}
		start := state.start.Add(time.Duration(state.config.Delay * float32(time.Millisecond)))
		if now.Before(start) {
			if (state.config.Fill == style.AnimationFillBackwards || state.config.Fill == style.AnimationFillBoth) && animationChanging(state) {
				offer(now)
			} else {
				offer(start)
			}
			continue
		}
		if animationChanging(state) {
			offer(now)
			continue
		}
		if !math.IsInf(float64(state.config.Iterations), 1) && state.config.Duration > 0 {
			end := start.Add(time.Duration(state.config.Duration * state.config.Iterations * float32(time.Millisecond)))
			if now.Before(end) {
				offer(end)
			}
		}
	}
	return earliest, found
}

func animationChanging(state *animationState) bool {
	for index := range state.values {
		if state.values[index].changing {
			return true
		}
	}
	return false
}
