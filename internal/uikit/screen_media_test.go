package uikit

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

func TestScreenReducedMotionMediaInvalidatesCandidates(t *testing.T) {
	h := newScreenHarness(t, `<screen name="about"><div id="box">Box</div></screen>`,
		`@media (prefers-reduced-motion: reduce) { #box { display: none; } }`, nil, paintMeasurer{})
	if got := h.node("box").computed.Display; got != style.DisplayBlock {
		t.Fatalf("initial display = %v, want block", got)
	}
	h.ctx.ReducedMotion = true
	h.begin()
	if got := h.node("box").computed.Display; got != style.DisplayNone {
		t.Fatalf("reduced-motion display = %v, want none", got)
	}
	h.ctx.ReducedMotion = false
	h.begin()
	if got := h.node("box").computed.Display; got != style.DisplayBlock {
		t.Fatalf("restored display = %v, want block", got)
	}
}
