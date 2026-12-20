package style

import (
	"math"
	"strings"
)

const defaultIterationCount = 1

func defaultTransition() TransitionConfig {
	return TransitionConfig{Timing: TimingFunction{Kind: TimingEase}}
}

func defaultAnimation() AnimationConfig {
	return AnimationConfig{Timing: TimingFunction{Kind: TimingEase}, Iterations: defaultIterationCount, PlayState: AnimationRunning}
}

func resizeTransitions(out *MotionStyle, count int) {
	for len(out.Transitions) < count {
		out.Transitions = append(out.Transitions, defaultTransition())
	}
	out.Transitions = out.Transitions[:count]
}

func resizeAnimations(out *MotionStyle, count int) {
	for len(out.Animations) < count {
		out.Animations = append(out.Animations, defaultAnimation())
	}
	out.Animations = out.Animations[:count]
}

func applyMotionProperty(name string, values []Value, context *evalContext) {
	motion := context.motion
	if motion == nil {
		return
	}
	if strings.HasPrefix(name, "transition") {
		applyTransitionProperty(name, values, context, motion)
		return
	}
	applyAnimationProperty(name, values, context, motion)
}

func applyTransitionProperty(name string, values []Value, context *evalContext, out *MotionStyle) {
	parts := context.vars.splitValues(values)
	if name == "transition" {
		out.Transitions = out.Transitions[:0]
		for _, part := range parts {
			out.Transitions = append(out.Transitions, parseTransition(part))
		}
		return
	}
	if name == "transition-property" {
		resizeTransitions(out, len(parts))
		for index, part := range parts {
			if len(part) == 1 && part[0].Kind == ValueKeyword {
				out.Transitions[index].Property = canonicalProperty(part[0].Text)
			}
		}
		return
	}
	if len(out.Transitions) < len(parts) {
		resizeTransitions(out, len(parts))
	}
	for index := range out.Transitions {
		part := parts[index%len(parts)]
		switch name {
		case "transition-duration":
			if len(part) == 1 {
				out.Transitions[index].Duration, _ = timeMilliseconds(part[0])
			}
		case "transition-delay":
			if len(part) == 1 {
				out.Transitions[index].Delay, _ = timeMilliseconds(part[0])
			}
		case "transition-timing-function":
			if len(part) == 1 {
				if timing, ok := timingKeyword(part[0]); ok {
					out.Transitions[index].Timing = timing
				}
			}
		}
	}
}

func parseTransition(values []Value) TransitionConfig {
	transition := defaultTransition()
	timeIndex := 0
	for _, value := range values {
		if timing, ok := timingKeyword(value); ok {
			transition.Timing = timing
			continue
		}
		if milliseconds, ok := timeMilliseconds(value); ok {
			if timeIndex == 0 {
				transition.Duration = milliseconds
			} else {
				transition.Delay = milliseconds
			}
			timeIndex++
			continue
		}
		if value.Kind == ValueKeyword {
			transition.Property = canonicalProperty(value.Text)
		}
	}
	return transition
}

func applyAnimationProperty(name string, values []Value, context *evalContext, out *MotionStyle) {
	parts := context.vars.splitValues(values)
	if name == "animation" {
		out.Animations = out.Animations[:0]
		for _, part := range parts {
			out.Animations = append(out.Animations, parseAnimation(part))
		}
		return
	}
	if name == "animation-name" {
		resizeAnimations(out, len(parts))
		for index, part := range parts {
			if len(part) == 1 && part[0].Kind == ValueKeyword {
				out.Animations[index].Name = part[0].Text
			}
		}
		return
	}
	if len(out.Animations) < len(parts) {
		resizeAnimations(out, len(parts))
	}
	for index := range out.Animations {
		part := parts[index%len(parts)]
		if len(part) != 1 {
			continue
		}
		value := part[0]
		animation := &out.Animations[index]
		switch name {
		case "animation-duration":
			animation.Duration, _ = timeMilliseconds(value)
		case "animation-delay":
			animation.Delay, _ = timeMilliseconds(value)
		case "animation-timing-function":
			if timing, ok := timingKeyword(value); ok {
				animation.Timing = timing
			}
		case "animation-iteration-count":
			animation.Iterations = iterationCount(value)
		case "animation-direction":
			animation.Direction = animationDirection(value)
		case "animation-fill-mode":
			animation.Fill = animationFill(value)
		case "animation-play-state":
			animation.PlayState = animationPlayState(value)
		}
	}
}

func parseAnimation(values []Value) AnimationConfig {
	animation := defaultAnimation()
	timeIndex := 0
	for _, value := range values {
		if timing, ok := timingKeyword(value); ok {
			animation.Timing = timing
			continue
		}
		if milliseconds, ok := timeMilliseconds(value); ok {
			if timeIndex == 0 {
				animation.Duration = milliseconds
			} else {
				animation.Delay = milliseconds
			}
			timeIndex++
			continue
		}
		if value.Kind == ValueNumber {
			animation.Iterations = value.Number
			continue
		}
		if value.Kind != ValueKeyword {
			continue
		}
		switch strings.ToLower(value.Text) {
		case "infinite":
			animation.Iterations = float32(math.Inf(1))
		case "normal":
			animation.Direction = AnimationNormal
		case "reverse":
			animation.Direction = AnimationReverse
		case "alternate":
			animation.Direction = AnimationAlternate
		case "alternate-reverse":
			animation.Direction = AnimationAlternateReverse
		case "none":
			animation.Fill = AnimationFillNone
			animation.Name = "none"
		case "forwards":
			animation.Fill = AnimationFillForwards
		case "backwards":
			animation.Fill = AnimationFillBackwards
		case "both":
			animation.Fill = AnimationFillBoth
		case "running":
			animation.PlayState = AnimationRunning
		case "paused":
			animation.PlayState = AnimationPaused
		default:
			animation.Name = value.Text
		}
	}
	return animation
}

func iterationCount(value Value) float32 {
	if value.Kind == ValueNumber {
		return value.Number
	}
	if value.Kind == ValueKeyword && strings.EqualFold(value.Text, "infinite") {
		return float32(math.Inf(1))
	}
	return defaultIterationCount
}

func animationDirection(value Value) AnimationDirection {
	if value.Kind != ValueKeyword {
		return AnimationNormal
	}
	switch strings.ToLower(value.Text) {
	case "reverse":
		return AnimationReverse
	case "alternate":
		return AnimationAlternate
	case "alternate-reverse":
		return AnimationAlternateReverse
	default:
		return AnimationNormal
	}
}

func animationFill(value Value) AnimationFillMode {
	if value.Kind != ValueKeyword {
		return AnimationFillNone
	}
	switch strings.ToLower(value.Text) {
	case "forwards":
		return AnimationFillForwards
	case "backwards":
		return AnimationFillBackwards
	case "both":
		return AnimationFillBoth
	default:
		return AnimationFillNone
	}
}

func animationPlayState(value Value) AnimationPlayState {
	if value.Kind == ValueKeyword && strings.EqualFold(value.Text, "paused") {
		return AnimationPaused
	}
	return AnimationRunning
}

func motionProperty(name string) bool {
	return strings.HasPrefix(name, "transition") || strings.HasPrefix(name, "animation")
}

func canonicalProperty(name string) string {
	if strings.EqualFold(name, "background") {
		return "background-color"
	}
	return strings.ToLower(name)
}
