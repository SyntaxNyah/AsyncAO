package uikit

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

const hoverTestPointer = 5

func TestHoverTransformDoesNotRelayout(t *testing.T) {
	h := newScreenHarness(t, `<screen name="about"><div id="x">A</div></screen>`, `
		#x { width: 100px; height: 40px; background: #ffffff; }
		#x:hover { transform: translate(10px); opacity: 0.5; box-shadow: 1px 1px #000000; }
	`, nil, paintMeasurer{})
	origin := h.node("x")
	revision := origin.layoutRevision
	h.instance.HandleEvent(h.ctx, &sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: hoverTestPointer, Y: hoverTestPointer})
	h.begin()
	if origin.layoutRevision != revision {
		t.Errorf("hover transform changed layout revision from %d to %d", revision, origin.layoutRevision)
	}
	if origin.computed.Transform[0].Lengths[0].Value != 10 {
		t.Errorf("hover transform = %+v, want translate(10px)", origin.computed.Transform)
	}
}
