package uikit

import (
	"testing"
	"time"
)

const (
	transitionAllMidOpacity      = 0.5
	transitionAllMidOutlineWidth = 4
	transitionAllEndOutlineWidth = 6
)

func TestTransitionAllAnimatesEveryChangedProperty(t *testing.T) {
	h := newScreenHarness(t, `<screen name="about"><div id="x">A</div></screen>`, `
		#x { color: #000000; opacity: 1; outline: 2px solid #000000; transition: all 100ms linear; }
		#x:hover { color: #ff0000; opacity: 0; outline-width: 6px; outline-color: #ff0000; }
	`, nil, paintMeasurer{})
	origin := h.node("x")
	start := time.Unix(0, 0)
	h.hoverAt(start)
	h.beginAt(start.Add(motionTestHalf))
	if origin.computed.Color.R < motionTestChannel-1 || origin.computed.Color.R > motionTestChannel+1 {
		t.Errorf("transition all midpoint red = %d, want 128", origin.computed.Color.R)
	}
	if origin.computed.Opacity != transitionAllMidOpacity {
		t.Errorf("transition all midpoint opacity = %v, want 0.5", origin.computed.Opacity)
	}
	if origin.computed.OutlineWidth.Value != transitionAllMidOutlineWidth || origin.computed.OutlineColor.R < motionTestChannel-1 || origin.computed.OutlineColor.R > motionTestChannel+1 {
		t.Errorf("transition all midpoint outline = width %v colour %+v", origin.computed.OutlineWidth, origin.computed.OutlineColor)
	}
	if got := h.instance.tree.Boxes[origin.box].OutlineWidth; got != transitionAllMidOutlineWidth {
		t.Errorf("transition all paint outline width = %v, want %v", got, transitionAllMidOutlineWidth)
	}
	h.beginAt(start.Add(motionTestDuration))
	if origin.computed.Color.R != alphaOpaque || origin.computed.Opacity != 0 || origin.computed.OutlineWidth.Value != transitionAllEndOutlineWidth || origin.computed.OutlineColor.R != alphaOpaque {
		t.Errorf("transition all end = colour %+v opacity %v outline %+v %+v", origin.computed.Color, origin.computed.Opacity, origin.computed.OutlineWidth, origin.computed.OutlineColor)
	}
}
