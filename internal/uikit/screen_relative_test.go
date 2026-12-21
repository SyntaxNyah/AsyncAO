package uikit

import (
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

func TestScreenHasBoundAttributeInvalidatesAncestor(t *testing.T) {
	h := newScreenHarness(t, `<screen name="about"><div id="parent"><span id="child" title="{label}">Child</span></div></screen>`,
		`#parent { color: #000000; } #parent:has([title="blue"]) { color: #ff0000; }`, nil, paintMeasurer{})
	black := style.Color{A: alphaOpaque}
	red := style.Color{R: alphaOpaque, A: alphaOpaque}
	if got := h.node("parent").computed.Color; got != black {
		t.Fatalf("initial parent colour = %+v, want black", got)
	}
	h.text = "blue"
	h.begin()
	if got := h.node("parent").computed.Color; got != red {
		t.Fatalf("changed descendant attribute parent colour = %+v, want red", got)
	}
	h.text = "red"
	h.begin()
	if got := h.node("parent").computed.Color; got != black {
		t.Fatalf("cleared descendant attribute parent colour = %+v, want black", got)
	}
}

func TestScreenHasDescendantHoverInvalidatesAncestor(t *testing.T) {
	h := newScreenHarness(t, `<screen name="about"><div id="parent"><button id="child">Child</button></div></screen>`,
		`#parent { width: 100px; height: 40px; color: #000000; } #child { width: 80px; height: 20px; } #parent:has(#child:hover) { color: #ff0000; }`, nil, paintMeasurer{})
	rect := h.instance.nodeRect(h.node("child"))
	h.instance.HandleEvent(h.ctx, &sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: rect.X + rect.W/2, Y: rect.Y + rect.H/2})
	h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
	red := style.Color{R: alphaOpaque, A: alphaOpaque}
	if got := h.node("parent").computed.Color; got != red {
		t.Fatalf("descendant hover parent colour = %+v, want red", got)
	}
	h.instance.HandleEvent(h.ctx, &sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: -1, Y: -1})
	h.instance.BeginFrame(h.ctx, screenTestViewport(), render.PresentedTime(time.Unix(0, 0)))
	black := style.Color{A: alphaOpaque}
	if got := h.node("parent").computed.Color; got != black {
		t.Fatalf("cleared descendant hover parent colour = %+v, want black", got)
	}
}

func TestScreenEmptyTracksBoundText(t *testing.T) {
	h := newScreenHarness(t, `<screen name="about"><div id="parent">{label}</div></screen>`,
		`#parent { color: #000000; } #parent:empty { color: #ff0000; }`, nil, paintMeasurer{})
	black := style.Color{A: alphaOpaque}
	if got := h.node("parent").computed.Color; got != black {
		t.Fatalf("non-empty colour = %+v, want black", got)
	}
	h.text = ""
	h.begin()
	red := style.Color{R: alphaOpaque, A: alphaOpaque}
	if got := h.node("parent").computed.Color; got != red {
		t.Fatalf("empty colour = %+v, want red", got)
	}
}
