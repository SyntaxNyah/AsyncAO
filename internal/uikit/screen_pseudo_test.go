package uikit

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

const (
	pseudoTestInitialText = "[red]A!"
	pseudoTestBoundText   = "[New]A!"
	pseudoTestPointerX    = 5
	pseudoTestPointerY    = 5
	pseudoTestBlockSize   = 10
)

func TestScreenPseudoElementsAreParagraphContent(t *testing.T) {
	h := newScreenHarness(t, `<screen name="about"><div id="x" title="{label}">A</div></screen>`, `
		#x { width: 100px; height: 40px; }
		#x::before { content: "[" attr(title) "]"; color: #ff0000; }
		#x::after { content: "!"; }
	`, nil, paintMeasurer{})
	origin := h.node("x")
	if origin == nil || origin.box < 0 {
		t.Fatal("originating element has no box")
	}
	box := &h.instance.tree.Boxes[origin.box]
	if box.Text != pseudoTestInitialText {
		t.Fatalf("paragraph text = %q, want %q", box.Text, pseudoTestInitialText)
	}
	h.text = "New"
	h.begin()
	box = &h.instance.tree.Boxes[origin.box]
	if box.Text != pseudoTestBoundText {
		t.Errorf("bound attr() paragraph text = %q, want %q", box.Text, pseudoTestBoundText)
	}
}

func TestScreenPseudoElementHitRoutesToOrigin(t *testing.T) {
	h := newScreenHarness(t, `<screen name="about"><div id="x" on-click="outer()"><div>B</div></div></screen>`, `
		#x { width: 100px; height: 100px; background: #ffffff; }
		#x::before { content: "Before"; }
	`, nil, paintMeasurer{})
	var before *instanceNode
	for _, node := range h.instance.nodes {
		if node.template.pseudo == "before" {
			before = node
			break
		}
	}
	if before == nil || before.box < 0 {
		t.Fatal("before pseudo-element has no laid-out box")
	}
	rect := h.instance.nodeRect(before)
	x := rect.X + pseudoTestPointerX
	y := rect.Y + pseudoTestPointerY
	h.instance.HandleEvent(h.ctx, &sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: x, Y: y})
	h.instance.HandleEvent(h.ctx, &sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONDOWN, Button: sdl.BUTTON_LEFT, X: x, Y: y})
	h.instance.HandleEvent(h.ctx, &sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONUP, Button: sdl.BUTTON_LEFT, X: x, Y: y})
	if h.outerCalls != 1 {
		t.Errorf("origin click calls = %d, want 1", h.outerCalls)
	}
}

func TestScreenBlockPseudoElementGetsRealBox(t *testing.T) {
	h := newScreenHarness(t, `<screen name="about"><div id="x">A</div></screen>`, `
		#x::before { content: "B"; display: block; width: 10px; height: 10px; }
	`, nil, paintMeasurer{})
	var before *instanceNode
	for _, node := range h.instance.nodes {
		if node.template.pseudo == "before" && node.parent == h.node("x") {
			before = node
			break
		}
	}
	if before == nil || before.box < 0 {
		t.Fatal("block pseudo-element has no box")
	}
	box := &h.instance.tree.Boxes[before.box]
	if box.Out.W != pseudoTestBlockSize || box.Out.H != pseudoTestBlockSize || box.Text != "B" {
		t.Errorf("block pseudo box = %+v, text %q", box.Out, box.Text)
	}
}

func TestScreenPseudoElementCapsUseNamedNodeLimit(t *testing.T) {
	h := newScreenHarness(t, `<screen name="about"><div id="x">A</div></screen>`, `#x::before { content: "B"; }`, nil, paintMeasurer{})
	count := 0
	origin := h.node("x")
	for _, node := range h.instance.nodes {
		if node.template.pseudo != "" && node.parent == origin {
			count++
		}
	}
	if count != pseudoElementCount {
		t.Errorf("generated pseudo-elements = %d, want before and after nodes (%d)", count, pseudoElementCount)
	}
}
