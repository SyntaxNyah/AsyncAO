package style_test

import (
	"math"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	motionTestTolerance  = 0.0001
	motionTestQuarter    = 0.25
	motionTestHalf       = 0.5
	motionTestDelayMS    = 20
	motionTestDurationMS = 100
	motionTestLongMS     = 200
	motionTestSecondMS   = 1000
	motionTestAnimMS     = 300
	motionTestAnimDelay  = 40
	motionTestIterations = 2
)

func TestMotionShorthandsAndTimingFunctions(t *testing.T) {
	sheet := mustCompile(t, `.a {
		transition: color 100ms cubic-bezier(0, 0, 1, 1) 20ms, opacity 200ms steps(2, jump-start) 1s;
		animation: fade 300ms ease-in 40ms 2 alternate-reverse both paused;
	}`)
	node := style.NodeInfo{Tag: "div", Classes: []string{"a"}}
	vars := &style.Vars{}
	var computed style.Computed
	sheet.Resolve(sheet.Candidates(node, nil), node, 0, nil, vars, &computed)
	var motion style.MotionStyle
	sheet.ResolveMotion(node, &computed, vars, &motion)
	if len(motion.Transitions) != 2 || len(motion.Animations) != 1 {
		t.Fatalf("motion configs = %d transitions, %d animations", len(motion.Transitions), len(motion.Animations))
	}
	first := motion.Transitions[0]
	if first.Property != "color" || first.Duration != motionTestDurationMS || first.Delay != motionTestDelayMS || first.Timing.Kind != style.TimingCubicBezier {
		t.Errorf("first transition = %+v", first)
	}
	if eased := first.Timing.Apply(motionTestQuarter); math.Abs(float64(eased-motionTestQuarter)) > motionTestTolerance {
		t.Errorf("identity cubic-bezier(0.25) = %v", eased)
	}
	second := motion.Transitions[1]
	if second.Duration != motionTestLongMS || second.Delay != motionTestSecondMS || second.Timing.Kind != style.TimingSteps || second.Timing.Steps != 2 || second.Timing.Jump != style.StepJumpStart {
		t.Errorf("second transition = %+v", second)
	}
	if got := second.Timing.Apply(0); got != motionTestHalf {
		t.Errorf("steps(2, jump-start) at zero = %v, want 0.5", got)
	}
	animation := motion.Animations[0]
	if animation.Name != "fade" || animation.Duration != motionTestAnimMS || animation.Delay != motionTestAnimDelay ||
		animation.Iterations != motionTestIterations || animation.Direction != style.AnimationAlternateReverse ||
		animation.Fill != style.AnimationFillBoth || animation.PlayState != style.AnimationPaused {
		t.Errorf("animation = %+v", animation)
	}
}

func TestStepTimingEndpoints(t *testing.T) {
	timing := style.TimingFunction{Kind: style.TimingSteps, Steps: 2, Jump: style.StepJumpEnd}
	for _, test := range []struct{ at, want float32 }{{0, 0}, {motionTestQuarter, 0}, {motionTestHalf, motionTestHalf}, {1, 1}} {
		if got := timing.Apply(test.at); got != test.want {
			t.Errorf("steps(2) at %v = %v, want %v", test.at, got, test.want)
		}
	}
}
