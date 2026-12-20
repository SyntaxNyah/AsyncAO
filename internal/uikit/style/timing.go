package style

import (
	"math"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/theme"
)

const (
	millisecondsPerSecond = 1000
	bezierSolveSteps      = 16
	cubicArgumentCount    = 4
	defaultStepCount      = 1
)

// Apply maps linear progress to eased progress.
func (f TimingFunction) Apply(progress float32) float32 {
	if f.Kind == TimingSteps {
		return f.applySteps(progress)
	}
	if progress <= 0 {
		return 0
	}
	if progress >= 1 {
		return 1
	}
	if f.Kind == TimingLinear {
		return progress
	}
	x1, y1, x2, y2 := f.X1, f.Y1, f.X2, f.Y2
	switch f.Kind {
	case TimingEase:
		x1, y1, x2, y2 = 0.25, 0.1, 0.25, 1
	case TimingEaseIn:
		x1, y1, x2, y2 = 0.42, 0, 1, 1
	case TimingEaseOut:
		x1, y1, x2, y2 = 0, 0, 0.58, 1
	case TimingEaseInOut:
		x1, y1, x2, y2 = 0.42, 0, 0.58, 1
	}
	lower, upper := float32(0), float32(1)
	for range bezierSolveSteps {
		middle := (lower + upper) / 2
		if cubicCoordinate(middle, x1, x2) < progress {
			lower = middle
		} else {
			upper = middle
		}
	}
	parameter := (lower + upper) / 2
	return cubicCoordinate(parameter, y1, y2)
}

func cubicCoordinate(t, first, second float32) float32 {
	inverse := 1 - t
	return 3*inverse*inverse*t*first + 3*inverse*t*t*second + t*t*t
}

func (f TimingFunction) applySteps(progress float32) float32 {
	steps := max(defaultStepCount, f.Steps)
	n := float32(steps)
	if progress >= 1 {
		return 1
	}
	if progress < 0 {
		progress = 0
	}
	switch f.Jump {
	case StepJumpStart:
		return min(1, (float32(math.Floor(float64(progress*n)))+1)/n)
	case StepJumpNone:
		if steps <= 1 {
			return progress
		}
		return float32(math.Floor(float64(progress*(n-1)))) / (n - 1)
	case StepJumpBoth:
		return (float32(math.Floor(float64(progress*(n-1)))) + 1) / (n + 1)
	default:
		return float32(math.Floor(float64(progress*n))) / n
	}
}

func timingKeyword(value Value) (TimingFunction, bool) {
	if value.Kind == ValueTiming && value.Timing != nil {
		return *value.Timing, true
	}
	if value.Kind != ValueKeyword {
		return TimingFunction{}, false
	}
	switch strings.ToLower(value.Text) {
	case "linear":
		return TimingFunction{Kind: TimingLinear}, true
	case "ease":
		return TimingFunction{Kind: TimingEase}, true
	case "ease-in":
		return TimingFunction{Kind: TimingEaseIn}, true
	case "ease-out":
		return TimingFunction{Kind: TimingEaseOut}, true
	case "ease-in-out":
		return TimingFunction{Kind: TimingEaseInOut}, true
	case "step-start":
		return TimingFunction{Kind: TimingSteps, Steps: 1, Jump: StepJumpStart}, true
	case "step-end":
		return TimingFunction{Kind: TimingSteps, Steps: 1, Jump: StepJumpEnd}, true
	default:
		return TimingFunction{}, false
	}
}

func timeMilliseconds(value Value) (float32, bool) {
	if value.Kind != ValueTime {
		return 0, false
	}
	if strings.EqualFold(value.Text, "s") {
		return value.Number * millisecondsPerSecond, true
	}
	return value.Number, true
}

func (c *valueCompiler) compileCubicBezier(open theme.Token, inside []theme.Token) (int32, bool) {
	parts := splitTopLevel(inside, ",")
	if len(parts) != cubicArgumentCount {
		c.error(open.Pos, "cubic-bezier() needs four numbers")
		return noExpr, false
	}
	var numbers [cubicArgumentCount]float32
	for index, part := range parts {
		values, ok := c.staticValues(part)
		if !ok || len(values) != 1 || values[0].Kind != ValueNumber {
			c.error(open.Pos, "cubic-bezier() needs four numbers")
			return noExpr, false
		}
		numbers[index] = values[0].Number
	}
	if numbers[0] < 0 || numbers[0] > 1 || numbers[2] < 0 || numbers[2] > 1 {
		c.error(open.Pos, "cubic-bezier() x coordinates must be between zero and one")
		return noExpr, false
	}
	timing := TimingFunction{Kind: TimingCubicBezier, X1: numbers[0], Y1: numbers[1], X2: numbers[2], Y2: numbers[3]}
	return c.newExpr(exprNode{kind: exprLiteral, value: Value{Kind: ValueTiming, Timing: &timing}, pos: open.Pos}), true
}

func (c *valueCompiler) compileSteps(open theme.Token, inside []theme.Token) (int32, bool) {
	parts := splitTopLevel(inside, ",")
	if len(parts) == 0 || len(parts) > twoValues {
		c.error(open.Pos, "steps() needs a count and an optional jump term")
		return noExpr, false
	}
	values, ok := c.staticValues(parts[0])
	if !ok || len(values) != 1 || values[0].Kind != ValueNumber || values[0].Number < 1 || values[0].Number != float32(int32(values[0].Number)) {
		c.error(open.Pos, "steps() needs a positive integer count")
		return noExpr, false
	}
	timing := TimingFunction{Kind: TimingSteps, Steps: int32(values[0].Number), Jump: StepJumpEnd}
	if len(parts) == twoValues {
		jump, ok := c.staticValues(parts[1])
		if !ok || len(jump) != 1 || jump[0].Kind != ValueKeyword {
			c.error(open.Pos, "invalid steps() jump term")
			return noExpr, false
		}
		switch strings.ToLower(jump[0].Text) {
		case "jump-start":
			timing.Jump = StepJumpStart
		case "jump-end":
			timing.Jump = StepJumpEnd
		case "jump-none":
			timing.Jump = StepJumpNone
			if timing.Steps < 2 {
				c.error(open.Pos, "steps() jump-none needs at least two steps")
				return noExpr, false
			}
		case "jump-both":
			timing.Jump = StepJumpBoth
		default:
			c.error(open.Pos, "unknown steps() jump term "+jump[0].Text)
			return noExpr, false
		}
	}
	return c.newExpr(exprNode{kind: exprLiteral, value: Value{Kind: ValueTiming, Timing: &timing}, pos: open.Pos}), true
}
